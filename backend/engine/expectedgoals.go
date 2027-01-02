package engine

import (
	"math"

	"github.com/scruz84/striker/common"
)

// ExpectedGoals is both sides' expected open-play goals over 90 minutes as the simulation would
// produce them from the minute-1 zone ratings of ProjectZoneDuel: chance rate from midfield
// dominance (chanceProbability), each side's share (homeChanceShare), and per chance the
// center/left/right split, the 70/20/10 striker/midfielder/defender shooter mix and the
// clear-cut/half-chance mixture of chanceSuccessProbability, plus the counter-attacks that follow the
// other side's misses - the engine's own formulas, without the randomness. Fatigue, mentality, cards, injuries and set pieces are left out; they move both
// sides alike or are a fixed share of chances, so they rarely change which of two XIs is better.
type ExpectedGoals struct {
	Own      float64
	Opponent float64
}

// ProjectExpectedGoals rates two XIs (see ProjectZoneDuel for the sides and home advantage). Pure.
func ProjectExpectedGoals(own ZoneDuelSide, opponent ZoneDuelSide, homeAdvantage float32, ownIsHome bool) ExpectedGoals {
	duel := ProjectZoneDuel(own, opponent, homeAdvantage, ownIsHome)
	// Shooters are judged as the match sees them at kickoff: with their experience and specialty applied.
	ownPlayers := applyFatigue(playersToMapById(&own.Squad), nil, 0)
	opponentPlayers := applyFatigue(playersToMapById(&opponent.Squad), nil, 0)
	return expectedGoalsFromZones(
		zoneSide{qua: duel.Own, keeper: duel.OwnGoalkeeper, lineup: own.Lineup, players: ownPlayers},
		zoneSide{qua: duel.Opponent, keeper: duel.OpponentGoalkeeper, lineup: opponent.Lineup, players: opponentPlayers},
	)
}

// zoneSide is one side of an expected-goals projection: its nine zone ratings, its keeper's
// goalkeeping, its XI, the players its shooters' values are read from and its mentality.
type zoneSide struct {
	qua       common.TeamQualification
	keeper    float32
	lineup    *common.Lineup
	players   *map[int64]common.Player
	mentality int
}

// expectedGoalsFromZones is both sides' expected open-play goals over 90 minutes from their zone
// ratings, with the engine's own formulas (chanceProbability's rate, mentality shift included,
// homeChanceShare, processChance's conversion and counter-attacks), without the randomness. Pure.
func expectedGoalsFromZones(own zoneSide, opponent zoneSide) ExpectedGoals {
	totalMidfield := own.qua.Midfield + opponent.qua.Midfield
	chance := float64(ProbChance) + common.MentalityChanceShift*float64(own.mentality+opponent.mentality)
	ownShare := 0.5
	if totalMidfield > 0 {
		dominance := math.Abs(float64((own.qua.Midfield - opponent.qua.Midfield) / totalMidfield))
		chance += dominance * ProbChanceDominanceBonus
		t := math.Tanh(float64(PossessionSteepness * (own.qua.Midfield - opponent.qua.Midfield) / totalMidfield))
		ownShare = 0.5 + (PossessionMaxShare-0.5)*t
	}
	openPlay := 1 - ProbPenaltyPerChance - ProbDirectFreeKickPerChance
	perMinute := chance * openPlay * 90
	ownChances, opponentChances := perMinute*ownShare, perMinute*(1-ownShare)
	ownGoals := ownChances * expectedConversion(own.qua, opponent.qua, opponent.keeper, own.lineup, own.players, opponent.lineup, opponent.players)
	opponentGoals := opponentChances * expectedConversion(opponent.qua, own.qua, own.keeper, opponent.lineup, opponent.players, own.lineup, own.players)
	// Each side also gets a counter-attack from a share of the chances the other one misses.
	ownCounters := (opponentChances - opponentGoals) * ProbCounterAttack
	opponentCounters := (ownChances - ownGoals) * ProbCounterAttack
	return ExpectedGoals{
		Own:      ownGoals + ownCounters*expectedConversion(own.qua, caughtOnTheCounter(opponent.qua), opponent.keeper, own.lineup, own.players, opponent.lineup, opponent.players),
		Opponent: opponentGoals + opponentCounters*expectedConversion(opponent.qua, caughtOnTheCounter(own.qua), own.keeper, opponent.lineup, opponent.players, own.lineup, own.players),
	}
}

// caughtOnTheCounter is a side's zone ratings while it defends a counter-attack: its three defenses
// count for CounterAttackDefenseFactor (see processOpenPlayChance).
func caughtOnTheCounter(defender common.TeamQualification) common.TeamQualification {
	defender.Defense *= CounterAttackDefenseFactor
	defender.LeftDefense *= CounterAttackDefenseFactor
	defender.RightDefense *= CounterAttackDefenseFactor
	return defender
}

// expectedConversion is the average chance of a goal from one open-play chance of attacker
// against defender (see processChance), shooters' specialties included (openspec player-specialties):
// an Aerial's flank and central factors, a Dribbler's clear-cut bonus, a Speedster's breakaways and a
// Maverick's forced quality, each with the counters the defending lineup holds on the pitch.
func expectedConversion(attacker common.TeamQualification, defender common.TeamQualification, keeper float32,
	lineup *common.Lineup, players *map[int64]common.Player, defendingLineup *common.Lineup, defenders *map[int64]common.Player) float64 {
	shooters := shooterMix(lineup)
	if len(shooters) == 0 {
		return 0
	}
	defenderAerial := lineupHasSpecialty(defendingLineup, defenders, common.SpecialtyAerial, centralDefenderPositions)
	centralSpeedster := lineupHasSpecialty(defendingLineup, defenders, common.SpecialtySpeedster, centralDefenderPositions)
	anySpeedster := lineupHasSpecialty(defendingLineup, defenders, common.SpecialtySpeedster, defenderPositions)
	zones := []struct {
		weight          float64
		attack, defense float32
		lateral         bool
	}{
		{ProbCenterChance, attacker.Attack, defender.Defense, false},
		{ProbLateralChance, attacker.RightAttach + flankMidfieldSupport(attacker.RightMidfield, defender.LeftMidfield), defender.LeftDefense, true},
		{1 - ProbCenterChance - ProbLateralChance, attacker.LeftAttack + flankMidfieldSupport(attacker.LeftMidfield, defender.RightMidfield), defender.RightDefense, true},
	}
	total := 0.0
	for _, z := range zones {
		for _, s := range shooters {
			shooter := (*players)[s.id]
			attackValue := z.attack + getPlayerScorerValue(z.lateral, shooter)
			bonus := float32(0)
			if shooter.Specialty != common.SpecialtyNone {
				attackValue *= aerialAttackFactor(shooter.Specialty, z.lateral, shooter.Specialty == common.SpecialtyAerial && defenderAerial)
				bonus = dribblerClearCutBonus(shooter.Specialty, shooter.Specialty == common.SpecialtyDribbler && centralSpeedster)
			}
			p := shotConversion(attackValue, z.defense+keeper, shooter.Specialty, bonus)
			if shooter.Specialty == common.SpecialtySpeedster {
				breakaway := float64(common.SpeedsterBreakawayProb)
				if anySpeedster {
					breakaway = common.SpeedsterBreakawayProbVsSpeedster
				}
				p = (1-breakaway)*p + breakaway*shotConversion(attackValue, breakawayDefenseValue(z.defense, keeper), shooter.Specialty, bonus)
			}
			total += z.weight * s.weight * p
		}
	}
	return total
}

// shotConversion is the chance a shot of attackValue against defenseValue scores, over the
// clear-cut/half-chance mixture of shotQuality: a Maverick's shot is forced clear-cut or half-chance
// with their fixed probabilities and rolled as anyone else's otherwise; bonus is the Dribbler's.
func shotConversion(attackValue float32, defenseValue float32, specialty common.Specialty, bonus float32) float64 {
	edge := float32(0)
	if sum := attackValue + defenseValue; sum > 0 {
		edge = (attackValue - defenseValue) / sum
	}
	clearCut := float64(clampProbability(ProbClearCutChance+edge*ProbClearCutEdgeBonus+bonus, 0.05, 0.5))
	clearP := float64(chanceSuccessProbability(attackValue*ClearCutQualityMultiplier, defenseValue))
	halfP := float64(chanceSuccessProbability(attackValue*HalfChanceQualityMultiplier, defenseValue))
	rolled := clearCut*clearP + (1-clearCut)*halfP
	if specialty != common.SpecialtyMaverick {
		return rolled
	}
	rest := 1 - common.MaverickClearCutProb - common.MaverickHalfChanceProb
	return common.MaverickClearCutProb*clearP + common.MaverickHalfChanceProb*halfP + rest*rolled
}

// lineupHasSpecialty reports whether lineup fields a player with specialty in one of positions.
func lineupHasSpecialty(lineup *common.Lineup, players *map[int64]common.Player, specialty common.Specialty, positions []int) bool {
	if lineup == nil || players == nil {
		return false
	}
	for _, p := range lineup.Positions {
		for _, position := range positions {
			if p.Position == position && (*players)[p.PlayerId].Specialty == specialty {
				return true
			}
		}
	}
	return false
}

type weightedShooter struct {
	id     int64
	weight float64
}

// shooterMix is who takes an open-play chance and how often (see getPlayerForChance): 70% the
// striker pool, 20% the midfield pool, 10% the defense pool, each pool's share spread evenly over
// its players (wide ones included) and an empty pool's share falling back to the striker,
// midfield, then defense pools.
func shooterMix(lineup *common.Lineup) []weightedShooter {
	poolOf := map[int]int{}
	for _, pool := range [][]int{strikerPool, midfieldPool, defensePool} {
		for _, position := range pool {
			poolOf[position] = pool[0]
		}
	}
	byLine := map[int][]int64{}
	for _, p := range lineup.Positions {
		if line, ok := poolOf[p.Position]; ok {
			byLine[line] = append(byLine[line], p.PlayerId)
		}
	}
	fallback := func() int {
		for _, line := range []int{common.STRIKER, common.MIDFIELD, common.DEFENSE} {
			if len(byLine[line]) > 0 {
				return line
			}
		}
		return -1
	}
	shares := map[int]float64{}
	for line, share := range map[int]float64{common.STRIKER: 0.70, common.MIDFIELD: 0.20, common.DEFENSE: 0.10} {
		if len(byLine[line]) > 0 {
			shares[line] += share
		} else if f := fallback(); f >= 0 {
			shares[f] += share
		}
	}
	mix := make([]weightedShooter, 0, len(lineup.Positions))
	for line, share := range shares {
		for _, id := range byLine[line] {
			mix = append(mix, weightedShooter{id: id, weight: share / float64(len(byLine[line]))})
		}
	}
	return mix
}
