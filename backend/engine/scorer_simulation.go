package engine

import (
	"github.com/scruz84/striker/common"
	"math"
	"math/rand"
	"time"
)

const ProbChance = 0.13
const ProbChanceDominanceBonus = 0.03 // extra per-minute chance probability at maximum midfield dominance
const ProbCenterChance = 0.50
const ProbLateralChance = 0.25

// Per-chance conversion is a logistic curve rather than a plain attack/(attack+defense) ratio,
// so it's centered on a realistic baseline and saturates instead of scaling linearly with the
// stat gap - a real shot conversion rate rarely leaves roughly this 5%-65% band even for a huge
// mismatch, whereas the old ratio could approach 0% or 100% for a large enough gap.
const ConversionBaseline = 0.28 // average real-world conversion rate for a team of even strength
const ConversionMin = 0.05
const ConversionMax = 0.65
const ConversionSteepness = 2.0

// conversionLogitOffset shifts the logistic so that an even matchup (diff == 0) lands exactly on
// ConversionBaseline instead of the curve's natural midpoint between ConversionMin/ConversionMax.
var conversionLogitOffset = math.Log((float64(ConversionBaseline) - float64(ConversionMin)) / (float64(ConversionMax) - float64(ConversionBaseline)))

// Possession/chance share is likewise bounded: PossessionMaxShare is the curve's asymptote, and a
// side with all the midfield strength gets 0.5 + 0.25 x tanh(1.2) = 71% of the chances. Close to an
// even midfield the share moves by (PossessionMaxShare-0.5) x PossessionSteepness, which is what
// midfield-heavy formations live on: it is balanced against the counter-attacks below, which favour
// five at the back. Change one and re-run the "Formation balance" and "Squad fit" calibrations.
const PossessionMaxShare = 0.75
const PossessionSteepness = 1.2

// Counter-attacks (openspec match-simulation "Counter-attacks"): a missed open-play chance turns into
// a chance for the side that was defending, against a back line that is still getting back: only part
// of it counts, the goalkeeper in full. The more a side is attacked and the better it defends, the
// more counters it gets, so giving up the midfield is a way to play rather than only a weakness.
const ProbCounterAttack = 0.08
const CounterAttackDefenseFactor = float32(0.7)

// Most attacking chances are half-chances rather than clean looks at goal; only a minority are
// clear-cut. Modeling that separately from the base conversion rate keeps outcomes swingy for the
// right reason (which specific chance a team gets) instead of every chance sharing identical odds.
const ProbClearCutChance = 0.20
const ProbClearCutEdgeBonus = 0.15 // extra clear-cut chance probability at maximum attack-vs-defense edge
const ClearCutQualityMultiplier = float32(1.6)
const HalfChanceQualityMultiplier = float32(0.7)

// Set pieces are carved out of the chances the simulator already generates (a share of each side's
// chances is a penalty or a direct free kick instead of an open-play chance), so the number of
// chances - and with it the goals per match - barely moves, and the side that dominates midfield
// also wins more penalties and free kicks, as in real football. Real-world reference: 0.24-0.41
// penalties per match (~78% long-run conversion), ~0.85 direct free-kick shots per match
// (~5-6% conversion). At ~11.7 chances per even match (counter-attacks aside, which are always open
// play): 11.7 x 0.022 = 0.26 penalties and 11.7 x 0.065 = 0.76 free kicks.
const ProbPenaltyPerChance = 0.022
const ProbDirectFreeKickPerChance = 0.065

// Penalty conversion is a clamped line, not a logistic: real penalty rates sit in a narrow band, so
// 0.78 + 0.30 x (taker Shot - keeper GoalKeeper)/99 bounded to [0.60, 0.92] is easy to tune.
const PenaltyConversionBaseline = 0.78
const PenaltySkillWeight = 0.30
const PenaltyConversionMin = 0.60
const PenaltyConversionMax = 0.92

// Direct free-kick conversion, same shape: 0.06 + 0.10 x (taker value - keeper GoalKeeper)/99
// bounded to [0.02, 0.15], where the taker value blends Shot and Pass.
const FreeKickConversionBaseline = 0.06
const FreeKickSkillWeight = 0.10
const FreeKickConversionMin = 0.02
const FreeKickConversionMax = 0.15
const FreeKickShotWeight = 0.6
const FreeKickPassWeight = 0.4

// How a missed chance ends (openspec match-simulation "Outcome of a missed chance"): saved, off the
// woodwork or, the rest, off target. It is drawn once the chance has already been missed, so it
// changes nothing but the report and the shots on target. With 28% of open-play chances scored, about
// 6 in 10 end on target - these are chances, not every shot a side takes. A missed penalty is mostly a
// saved one; a missed direct free kick often hits the wall or flies over.
type missShares struct{ saved, post float32 }

var openPlayMiss = missShares{saved: 0.45, post: 0.07}
var penaltyMiss = missShares{saved: 0.75, post: 0.10}
var freeKickMiss = missShares{saved: 0.40, post: 0.08}

// missOutcome draws how a missed chance of kind (SET_PIECE_*) ends.
func missOutcome(r *rand.Rand, kind int) int {
	shares := openPlayMiss
	switch kind {
	case common.SET_PIECE_PENALTY:
		shares = penaltyMiss
	case common.SET_PIECE_DIRECT_FREE_KICK:
		shares = freeKickMiss
	}
	switch v := r.Float32(); {
	case v < shares.saved:
		return common.SHOT_SAVED
	case v < shares.saved+shares.post:
		return common.SHOT_POST
	default:
		return common.SHOT_OFF_TARGET
	}
}

// ScorerSimulation calculates initial weights based on players.
type ScorerSimulation struct {
	r *rand.Rand
}

func NewScorerSimulation() *ScorerSimulation {
	return &ScorerSimulation{r: rand.New(rand.NewSource(time.Now().UnixMilli()))}
}

func (s ScorerSimulation) Apply(dbCtx *common.DatabaseContext, match *common.MatchSimulation) {
	if s.r.Float32() < chanceProbability(match) {
		teamChance := getTeamChance(s, match)
		processChance(s, dbCtx, match, teamChance)
	}
}

// chanceProbability returns the probability of an attacking chance occurring this minute.
// A more lopsided midfield battle raises the odds, so a dominant team generates more chances
// over the course of a match rather than just converting a fixed share of chances more often.
func chanceProbability(match *common.MatchSimulation) float32 {
	// Each Attacking side opens the match up by common.MentalityChanceShift and each Defensive side
	// closes it down by as much (an Attacking side against a Defensive one cancels out).
	shift := float32(common.MentalityChanceShift * float64(match.HomeMentality+match.AwayMentality))
	totalMidfield := match.HomeQua.Midfield + match.AwayQua.Midfield
	if totalMidfield <= 0 {
		return ProbChance + shift
	}
	dominance := (match.HomeQua.Midfield - match.AwayQua.Midfield) / totalMidfield
	if dominance < 0 {
		dominance = -dominance
	}
	return ProbChance + dominance*ProbChanceDominanceBonus + shift
}

// FlankMidfieldSupportWeight is how much a flank's midfield battle nudges that same flank's
// attacking value for a left/right chance in processChance - modest support, not a replacement
// for the flank's own attack rating. Crossed the same way attack-vs-defense already is: a team's
// own left flank is physically the same strip of pitch as the opponent's right flank, since the
// two sides attack in opposite directions (see ZoneComparisonRows.tsx's doc comment on the
// frontend side of this), so the attacking side's left-midfield battle is fought against the
// defending side's right-midfield, not their left.
const FlankMidfieldSupportWeight = 0.2

// flankMidfieldSupport is the crossed midfield edge (attacking side's own flank vs the defending
// side's mirrored flank) that processChance adds into a left/right chance's attack value.
func flankMidfieldSupport(attackerFlankMidfield float32, defenderCrossedFlankMidfield float32) float32 {
	return FlankMidfieldSupportWeight * (attackerFlankMidfield - defenderCrossedFlankMidfield)
}

// processChance resolves a chance of teamChance: a set piece, or an open-play chance that, when
// missed, may be followed by a counter-attack of the other side in the same minute.
func processChance(s ScorerSimulation, dbCtx *common.DatabaseContext, match *common.MatchSimulation, teamChance int64) {
	if kind := classifyChance(s.r); kind != common.SET_PIECE_NONE {
		processSetPiece(s, dbCtx, match, teamChance, kind)
		return
	}
	missed, otherTeam := processOpenPlayChance(s, dbCtx, match, teamChance, false)
	if missed && s.r.Float32() < ProbCounterAttack {
		processOpenPlayChance(s, dbCtx, match, otherTeam, true)
	}
}

// processOpenPlayChance resolves one open-play chance of teamChance and records its event. counter
// marks a counter-attack: the defending line counts for CounterAttackDefenseFactor of its rating, and
// the chance can't start another counter (processChance only rolls for one after an ordinary chance).
// It returns whether the chance was missed - false as well when it was discarded because nobody is
// left to take it, so nothing follows it - and the defending team.
func processOpenPlayChance(s ScorerSimulation, dbCtx *common.DatabaseContext, match *common.MatchSimulation, teamChance int64, counter bool) (bool, int64) {
	isRight := false
	isLeft := false
	//decide if is right, left or center chance
	randValue := s.r.Float32()
	if randValue > ProbCenterChance {
		if randValue < (ProbLateralChance + ProbCenterChance) {
			isRight = true
		} else {
			isLeft = true
		}
	}
	var otherTeam int64
	//get the attack and defense values
	var attack float32
	var defense float32
	var goalKeeperValue int
	// The defending goalkeeper whose rating defends this chance - recorded on the event too, the
	// same way processSetPiece does (openspec match-simulation "Defending keeper on every chance").
	var goalKeeperId int64 = -1
	var attackPlayers *map[int][]int64
	var players *map[int64]common.Player
	// The defending side's players on the pitch, whose specialties counter the shooter's.
	var defendPlayers *map[int][]int64
	var defendEffective *map[int64]common.Player
	if teamChance == match.Home {
		players = match.EffectiveHomePlayers
		attackPlayers = match.HomePlayersByPosition
		defendPlayers = match.AwayPlayersByPosition
		defendEffective = match.EffectiveAwayPlayers
		otherTeam = match.Away
		goalKeeperId = (*match.AwayPlayersByPosition)[common.GOALKEEPER][0]
		goalKeeperValue = (*match.EffectiveAwayPlayers)[goalKeeperId].GoalKeeper
		if isRight {
			attack = match.HomeQua.RightAttach + flankMidfieldSupport(match.HomeQua.RightMidfield, match.AwayQua.LeftMidfield)
			defense = match.AwayQua.LeftDefense
		} else if isLeft {
			attack = match.HomeQua.LeftAttack + flankMidfieldSupport(match.HomeQua.LeftMidfield, match.AwayQua.RightMidfield)
			defense = match.AwayQua.RightDefense
		} else {
			attack = match.HomeQua.Attack
			defense = match.AwayQua.Defense
		}
	} else {
		players = match.EffectiveAwayPlayers
		attackPlayers = match.AwayPlayersByPosition
		defendPlayers = match.HomePlayersByPosition
		defendEffective = match.EffectiveHomePlayers
		otherTeam = match.Home
		goalKeeperId = (*match.HomePlayersByPosition)[common.GOALKEEPER][0]
		goalKeeperValue = (*match.EffectiveHomePlayers)[goalKeeperId].GoalKeeper
		if isRight {
			attack = match.AwayQua.RightAttach + flankMidfieldSupport(match.AwayQua.RightMidfield, match.HomeQua.LeftMidfield)
			defense = match.HomeQua.LeftDefense
		} else if isLeft {
			attack = match.AwayQua.LeftAttack + flankMidfieldSupport(match.AwayQua.LeftMidfield, match.HomeQua.RightMidfield)
			defense = match.HomeQua.RightDefense
		} else {
			attack = match.AwayQua.Attack
			defense = match.HomeQua.Defense
		}
	}
	if counter {
		defense *= CounterAttackDefenseFactor
	}
	//probability of success chance
	attackPlayer := getPlayerForChance(s.r, attackPlayers)
	if attackPlayer == -1 {
		// no eligible outfield player left on this team (heavily reduced by red cards)
		return false, otherTeam
	}
	attackPlayerValue := getPlayerScorerValue(isLeft || isRight, (*players)[attackPlayer])
	attackValue := attack + attackPlayerValue
	defenseValue := defense + float32(goalKeeperValue)

	// Specialties (openspec player-specialties): the shooter's own, and the counters the defending
	// side has on the pitch. None of this runs, or draws a random number, for a shooter without one.
	shooter := (*players)[attackPlayer].Specialty
	if shooter != common.SpecialtyNone {
		attackValue *= aerialAttackFactor(shooter, isLeft || isRight,
			shooter == common.SpecialtyAerial && onPitchSpecialty(defendPlayers, defendEffective, common.SpecialtyAerial, centralDefenderPositions))
		if speedsterBreakaway(s.r, shooter,
			shooter == common.SpecialtySpeedster && onPitchSpecialty(defendPlayers, defendEffective, common.SpecialtySpeedster, defenderPositions)) {
			defenseValue = breakawayDefenseValue(defense, float32(goalKeeperValue))
		}
	}
	quality := shotQuality(s.r, attackValue, defenseValue, shooter,
		dribblerClearCutBonus(shooter, shooter == common.SpecialtyDribbler && onPitchSpecialty(defendPlayers, defendEffective, common.SpecialtySpeedster, centralDefenderPositions)))
	probSuccess := chanceSuccessProbability(attackValue*quality, defenseValue)
	//calculates if the chance was a success!
	successfullyChance := s.r.Float32() < probSuccess

	var eventType, shotOutcome int
	if successfullyChance {
		eventType = common.GOAL
		if teamChance == match.Home {
			match.HomeGoals++
		} else {
			match.AwayGoals++
		}
	} else {
		eventType = common.NO_GOAL
		shotOutcome = missOutcome(s.r, common.SET_PIECE_NONE)
	}

	attackPlayerName, _ := GetPlayerFullName(dbCtx, attackPlayer)
	var keeperIds []int64
	var keeperNames []string
	if goalKeeperId > 0 {
		keeperName, _ := GetPlayerFullName(dbCtx, goalKeeperId)
		keeperIds = []int64{goalKeeperId}
		keeperNames = []string{keeperName}
	}

	*match.Events = append(*match.Events, common.Event{
		EventType:             eventType,
		Minute:                match.Minute,
		TeamOwner:             teamChance,
		TeamOwnerPlayers:      []int64{attackPlayer},
		TeamOwnerPlayersNames: []string{attackPlayerName},
		OtherTeam:             otherTeam,
		OtherTeamPlayers:      keeperIds,
		OtherTeamPlayersNames: keeperNames,
		HomeGoals:             match.HomeGoals,
		AwayGoals:             match.AwayGoals,
		ShotOutcome:           shotOutcome,
		CounterAttack:         counter,
	})
	return !successfullyChance, otherTeam
}

// classifyChance decides whether a chance is a penalty, a direct free kick or open play, with one
// uniform roll: [0, ProbPenaltyPerChance) penalty, the next ProbDirectFreeKickPerChance direct
// free kick, the rest open play.
func classifyChance(r *rand.Rand) int {
	v := r.Float32()
	if v < ProbPenaltyPerChance {
		return common.SET_PIECE_PENALTY
	}
	if v < ProbPenaltyPerChance+ProbDirectFreeKickPerChance {
		return common.SET_PIECE_DIRECT_FREE_KICK
	}
	return common.SET_PIECE_NONE
}

// bestOnPitchOutfielder returns the on-pitch outfield player with the highest score (ties go to
// the lowest player id), or -1 when no outfield player is left. The goalkeeper is excluded; players
// sent off, injured off or substituted are no longer in byPosition, so they're skipped by
// construction.
func bestOnPitchOutfielder(players *map[int64]common.Player, byPosition *map[int][]int64, score func(common.Player) float32) int64 {
	best := int64(-1)
	var bestScore float32
	for position, ids := range *byPosition {
		if position == common.GOALKEEPER {
			continue
		}
		for _, id := range ids {
			v := score((*players)[id])
			if best == -1 || v > bestScore || (v == bestScore && id < best) {
				best = id
				bestScore = v
			}
		}
	}
	return best
}

// namedOnPitchOutfielder returns the named player (a lineup role) when he is on the pitch in an
// outfield position, or -1 when no one is named or he isn't there.
func namedOnPitchOutfielder(byPosition *map[int][]int64, named *int64) int64 {
	if named == nil {
		return -1
	}
	for position, ids := range *byPosition {
		if position == common.GOALKEEPER {
			continue
		}
		for _, id := range ids {
			if id == *named {
				return id
			}
		}
	}
	return -1
}

// sideRoles are the lineup roles teamId kicked off with (none when its lineup is missing). The
// kickoff lineup is never updated mid-match, but each role is only ever used while its player is
// on the pitch, which *PlayersByPosition tracks.
func sideRoles(match *common.MatchSimulation, teamId int64) common.LineupRoles {
	lineup := match.AwayLineup
	if teamId == match.Home {
		lineup = match.HomeLineup
	}
	if lineup == nil {
		return common.LineupRoles{}
	}
	return lineup.LineupRoles
}

func clampProbability(v float32, min float32, max float32) float32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// penaltyConversionProbability is the chance a penalty is scored given the taker's Shot and the
// defending goalkeeper's GoalKeeper skill.
func penaltyConversionProbability(shot int, goalKeeper int) float32 {
	return penaltyConversionProbabilityWithBonus(shot, goalKeeper, 0)
}

// penaltyConversionProbabilityWithBonus is penaltyConversionProbability with bonus probability
// added before the bounds (a Set-piece specialist's, see setPieceBonus).
func penaltyConversionProbabilityWithBonus(shot int, goalKeeper int, bonus float32) float32 {
	p := PenaltyConversionBaseline + PenaltySkillWeight*float32(shot-goalKeeper)/99 + bonus
	return clampProbability(p, PenaltyConversionMin, PenaltyConversionMax)
}

// freeKickTakerValue is how good a player is from a direct free kick: mostly Shot, some Pass.
func freeKickTakerValue(player common.Player) float32 {
	return FreeKickShotWeight*float32(player.Shot) + FreeKickPassWeight*float32(player.Pass)
}

// penaltyTakerValue is the score the automatic rule ranks penalty takers by: Shot, and a Set-piece
// specialist counts SetPieceTakerPickBonus above it (the named taker, when on the pitch, still goes first).
func penaltyTakerValue(player common.Player) float32 {
	return float32(player.Shot) + setPiecePickBonus(player)
}

// freeKickTakerPickValue is freeKickTakerValue plus the same pick bonus, for the automatic rule only.
func freeKickTakerPickValue(player common.Player) float32 {
	return freeKickTakerValue(player) + setPiecePickBonus(player)
}

func setPiecePickBonus(player common.Player) float32 {
	if player.Specialty == common.SpecialtySetPiece {
		return common.SetPieceTakerPickBonus
	}
	return 0
}

// setPieceBonus is the probability a Set-piece specialist adds to a penalty (0.05) or a direct free
// kick (0.04) he takes; nobody else has one.
func setPieceBonus(taker common.Player, kind int) float32 {
	if taker.Specialty != common.SpecialtySetPiece {
		return 0
	}
	if kind == common.SET_PIECE_PENALTY {
		return common.SetPiecePenaltyBonus
	}
	return common.SetPieceFreeKickBonus
}

// freeKickConversionProbability is the chance a direct free kick is scored given the taker's
// freeKickTakerValue and the defending goalkeeper's GoalKeeper skill.
func freeKickConversionProbability(value float32, goalKeeper int) float32 {
	return freeKickConversionProbabilityWithBonus(value, goalKeeper, 0)
}

// freeKickConversionProbabilityWithBonus is freeKickConversionProbability with bonus probability
// added before the bounds (a Set-piece specialist's, see setPieceBonus).
func freeKickConversionProbabilityWithBonus(value float32, goalKeeper int, bonus float32) float32 {
	p := FreeKickConversionBaseline + FreeKickSkillWeight*(value-float32(goalKeeper))/99 + bonus
	return clampProbability(p, FreeKickConversionMin, FreeKickConversionMax)
}

// processSetPiece resolves a penalty or direct free kick for the side that won the chance. The
// taker is picked from the on-pitch effective (fatigue-adjusted) players, the outcome is a normal
// GOAL / NO_GOAL event tagged with the set-piece kind and naming the defending goalkeeper.
func processSetPiece(s ScorerSimulation, dbCtx *common.DatabaseContext, match *common.MatchSimulation, teamChance int64, kind int) {
	var players *map[int64]common.Player
	var byPosition *map[int][]int64
	var otherTeam int64
	var goalKeeperId int64
	var goalKeeper common.Player
	if teamChance == match.Home {
		players = match.EffectiveHomePlayers
		byPosition = match.HomePlayersByPosition
		otherTeam = match.Away
		goalKeeperId = (*match.AwayPlayersByPosition)[common.GOALKEEPER][0]
		goalKeeper = (*match.EffectiveAwayPlayers)[goalKeeperId]
	} else {
		players = match.EffectiveAwayPlayers
		byPosition = match.AwayPlayersByPosition
		otherTeam = match.Home
		goalKeeperId = (*match.HomePlayersByPosition)[common.GOALKEEPER][0]
		goalKeeper = (*match.EffectiveHomePlayers)[goalKeeperId]
	}

	// A side's named taker takes the set piece whenever he is on the pitch (see
	// openspec match-simulation "Penalty resolution" / "Direct free-kick resolution"); otherwise -
	// on the bench, substituted, sent off, or none named - the automatic rule picks him.
	roles := sideRoles(match, teamChance)
	var taker int64
	var probSuccess float32
	if kind == common.SET_PIECE_PENALTY {
		taker = namedOnPitchOutfielder(byPosition, roles.PenaltyTakerId)
		if taker == -1 {
			taker = bestOnPitchOutfielder(players, byPosition, penaltyTakerValue)
		}
		if taker == -1 {
			return
		}
		probSuccess = penaltyConversionProbabilityWithBonus((*players)[taker].Shot, goalKeeper.GoalKeeper,
			setPieceBonus((*players)[taker], common.SET_PIECE_PENALTY))
	} else {
		taker = namedOnPitchOutfielder(byPosition, roles.FreeKickTakerId)
		if taker == -1 {
			taker = bestOnPitchOutfielder(players, byPosition, freeKickTakerPickValue)
		}
		if taker == -1 {
			return
		}
		probSuccess = freeKickConversionProbabilityWithBonus(freeKickTakerValue((*players)[taker]), goalKeeper.GoalKeeper,
			setPieceBonus((*players)[taker], common.SET_PIECE_DIRECT_FREE_KICK))
	}

	eventType, shotOutcome := common.NO_GOAL, 0
	if s.r.Float32() >= probSuccess {
		shotOutcome = missOutcome(s.r, kind)
	} else {
		eventType = common.GOAL
		if teamChance == match.Home {
			match.HomeGoals++
		} else {
			match.AwayGoals++
		}
	}

	takerName, _ := GetPlayerFullName(dbCtx, taker)
	goalKeeperName, _ := GetPlayerFullName(dbCtx, goalKeeperId)

	*match.Events = append(*match.Events, common.Event{
		EventType:             eventType,
		Minute:                match.Minute,
		TeamOwner:             teamChance,
		TeamOwnerPlayers:      []int64{taker},
		TeamOwnerPlayersNames: []string{takerName},
		OtherTeam:             otherTeam,
		OtherTeamPlayers:      []int64{goalKeeperId},
		OtherTeamPlayersNames: []string{goalKeeperName},
		HomeGoals:             match.HomeGoals,
		AwayGoals:             match.AwayGoals,
		SetPiece:              kind,
		ShotOutcome:           shotOutcome,
	})
}

func getTeamChance(s ScorerSimulation, match *common.MatchSimulation) int64 {
	if s.r.Float32() < homeChanceShare(match) {
		return match.Home
	}
	return match.Away
}

// homeChanceShare returns home's share of attacking chances, bounded within
// [1-PossessionMaxShare, PossessionMaxShare] via tanh instead of a raw proportional split -
// a team with almost all the midfield strength still shouldn't get almost all the chances.
func homeChanceShare(match *common.MatchSimulation) float32 {
	total := match.HomeQua.Midfield + match.AwayQua.Midfield
	if total <= 0 {
		return 0.5
	}
	diff := match.HomeQua.Midfield - match.AwayQua.Midfield
	t := float32(math.Tanh(float64(PossessionSteepness * diff / total)))
	return 0.5 + (PossessionMaxShare-0.5)*t
}

// chanceSuccessProbability converts an attack/defense stat gap into a goal probability using a
// logistic curve bounded to [ConversionMin, ConversionMax] and centered on ConversionBaseline for
// an even matchup, instead of a plain ratio that can approach 0% or 100% for a large stat gap.
func chanceSuccessProbability(attackValue float32, defenseValue float32) float32 {
	scale := (attackValue + defenseValue) / 2
	if scale <= 0 {
		return ConversionBaseline
	}
	diff := attackValue - defenseValue
	x := float64(ConversionSteepness*diff/scale) + conversionLogitOffset
	sigmoid := 1 / (1 + math.Exp(-x))
	return ConversionMin + (ConversionMax-ConversionMin)*float32(sigmoid)
}

// chanceQualityMultiplier models that most chances are half-chances and only a minority are
// clear-cut, with the clear-cut odds nudged (not dominated) by which side holds the attack/defense
// edge for this particular chance.
func chanceQualityMultiplier(r *rand.Rand, attackValue float32, defenseValue float32) float32 {
	return chanceQualityMultiplierWithBonus(r, attackValue, defenseValue, 0)
}

// chanceQualityMultiplierWithBonus is chanceQualityMultiplier with clearCutBonus probability points
// added to the clear-cut probability before its bounds (a Dribbler's bonus, see dribblerClearCutBonus).
func chanceQualityMultiplierWithBonus(r *rand.Rand, attackValue float32, defenseValue float32, clearCutBonus float32) float32 {
	total := attackValue + defenseValue
	edge := float32(0)
	if total > 0 {
		edge = (attackValue - defenseValue) / total
	}
	clearCutProb := ProbClearCutChance + edge*ProbClearCutEdgeBonus + clearCutBonus
	if clearCutProb < 0.05 {
		clearCutProb = 0.05
	}
	if clearCutProb > 0.5 {
		clearCutProb = 0.5
	}
	if r.Float32() < clearCutProb {
		return ClearCutQualityMultiplier
	}
	return HalfChanceQualityMultiplier
}

// Open-play shooter pools (match-simulation "Wide players shoot"): each line's share of chances is
// spread evenly over its central and wide players - lateral strikers shoot with the strikers,
// lateral midfielders with the midfielders and full-backs with the defenders.
var strikerPool = []int{common.STRIKER, common.LATERAL_STRIKER_LEFT, common.LATERAL_STRIKER_RIGHT}
var midfieldPool = []int{common.MIDFIELD, common.LATERAL_MIDFIELD_LEFT, common.LATERAL_MIDFIELD_RIGHT}
var defensePool = []int{common.DEFENSE, common.LATERAL_DEFENSE_LEFT, common.LATERAL_DEFENSE_RIGHT}

// shooterPool is every on-pitch player in the given positions, in the pool's position order.
func shooterPool(playersByPosition *map[int][]int64, positions []int) []int64 {
	pool := make([]int64, 0, 5)
	for _, position := range positions {
		pool = append(pool, (*playersByPosition)[position]...)
	}
	return pool
}

func getPlayerForChance(r *rand.Rand, playersByPosition *map[int][]int64) int64 {
	//70% striker
	//20% midfield
	//10% defense
	v := r.Float32()
	var playersToSelect []int64
	if v <= 0.70 {
		playersToSelect = shooterPool(playersByPosition, strikerPool)
	} else if v <= 0.90 {
		playersToSelect = shooterPool(playersByPosition, midfieldPool)
	} else {
		playersToSelect = shooterPool(playersByPosition, defensePool)
	}
	//Next fallbacks are for cases when there are no more players on the positions
	//(e.g. a red card emptied that group - see DisciplineSimulation).
	if len(playersToSelect) == 0 {
		playersToSelect = shooterPool(playersByPosition, strikerPool)
	}
	if len(playersToSelect) == 0 {
		playersToSelect = shooterPool(playersByPosition, midfieldPool)
	}
	if len(playersToSelect) == 0 {
		playersToSelect = shooterPool(playersByPosition, defensePool)
	}
	if len(playersToSelect) == 0 {
		return -1
	}
	return playersToSelect[r.Int()%len(playersToSelect)]
}

func getPlayerScorerValue(isLateral bool, player common.Player) float32 {
	if isLateral {
		return float32(player.Shot)*0.5 + float32(player.Lateral)*0.2 + float32(player.Pass)*0.15 + float32(player.Dribbling)*0.15
	}
	return float32(player.Shot)*0.7 + float32(player.Pass)*0.15 + float32(player.Dribbling)*0.15
}
