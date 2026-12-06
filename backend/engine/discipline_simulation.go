package engine

import (
	"github.com/scruz84/striker/common"
	"math/rand"
	"time"
)

const ProbCardIncident = 0.03

// The per-minute card probability of a match between rivals (see openspec match-simulation
// "Discipline").
const ProbCardIncidentRival = 0.036
const ProbCardIncidentClasico = 0.042

// cardIncidentProbability is the per-minute chance of a card at rivalryLevel.
func cardIncidentProbability(rivalryLevel int) float32 {
	switch rivalryLevel {
	case common.RIVALRY_CLASICO:
		return ProbCardIncidentClasico
	case common.RIVALRY_RIVAL:
		return ProbCardIncidentRival
	default:
		return ProbCardIncident
	}
}

const ProbStraightRed = 0.06
const StraightRedSuspensionMatches = 2
const SecondYellowSuspensionMatches = 1

// DisciplineSimulation generates yellow/red card events. A red card - straight, or a second
// yellow - sends the player off: they're removed from their team's active position groups,
// so every subsequent minute's quality calculation (see InitialSimulation) reflects the team
// playing a man down for the rest of the match. Goalkeepers are excluded from the card pool -
// this codebase has no substitution model, so sending one off with no replacement would leave
// GOALKEEPER position lookups (e.g. in ScorerSimulation) with nothing to index.
type DisciplineSimulation struct {
	r *rand.Rand
}

func NewDisciplineSimulation() *DisciplineSimulation {
	return &DisciplineSimulation{r: rand.New(rand.NewSource(time.Now().UnixMilli()))}
}

func (s DisciplineSimulation) Apply(dbCtx *common.DatabaseContext, match *common.MatchSimulation) {
	if s.r.Float32() >= cardIncidentProbability(match.RivalryLevel) {
		return
	}

	isHome := s.r.Float32() < 0.5
	teamId := match.Away
	otherTeam := match.Home
	playersByPosition := match.AwayPlayersByPosition
	if isHome {
		teamId = match.Home
		otherTeam = match.Away
		playersByPosition = match.HomePlayersByPosition
	}

	players := match.AwayPlayers
	if isHome {
		players = match.HomePlayers
	}
	player, position := pickOutfieldPlayerWeighted(s.r, playersByPosition, cardWeight(players))
	if player == -1 {
		// no eligible outfield player left on this team
		return
	}
	if captainCancelsCard(s.r, sideRoles(match, teamId), playersByPosition, players, player) {
		return
	}

	eventType := common.YELLOW_CARD
	wasSecondYellow := match.YellowCards[player]
	isStraightRed := !wasSecondYellow && s.r.Float32() < ProbStraightRed
	if wasSecondYellow || isStraightRed {
		eventType = common.RED_CARD
		match.SentOff[player] = true
		removePlayerFromPosition(playersByPosition, position, player)

		// A red card in a friendly carries no suspension at all - not into other friendlies
		// (already excluded by GetUnavailablePlayerIdsForFriendly) and not into league/cup
		// matches either, since a friendly has no competitive stakes to sanction.
		if !match.IsFriendly {
			suspensionMatches := SecondYellowSuspensionMatches
			if isStraightRed {
				suspensionMatches = StraightRedSuspensionMatches
			}
			match.PendingUnavailabilities = append(match.PendingUnavailabilities, common.PendingUnavailability{
				PlayerId: player,
				Reason:   common.UNAVAILABLE_SUSPENSION,
				Matches:  suspensionMatches,
			})
		}
	} else {
		match.YellowCards[player] = true
	}

	playerName, _ := GetPlayerFullName(dbCtx, player)

	*match.Events = append(*match.Events, common.Event{
		EventType:             eventType,
		Minute:                match.Minute,
		TeamOwner:             teamId,
		TeamOwnerPlayers:      []int64{player},
		TeamOwnerPlayersNames: []string{playerName},
		OtherTeam:             otherTeam,
		HomeGoals:             match.HomeGoals,
		AwayGoals:             match.AwayGoals,
	})
}

// pickOutfieldPlayer picks a random player from any non-goalkeeper position group that still
// has someone in it, and returns their id and the position group they were picked from. It
// returns (-1, 0) if no eligible player is left.
func pickOutfieldPlayer(r *rand.Rand, playersByPosition *map[int][]int64) (int64, int) {
	return pickOutfieldPlayerWeighted(r, playersByPosition, nil)
}

// pickOutfieldPlayerWeighted is pickOutfieldPlayer with a weight per player (weightOf returns 1 for an
// ordinary player, nil means everyone weighs 1): the position group is still drawn uniformly, then the
// player within it in proportion to his weight - so a specialty that makes a card likelier (Enforcer)
// or an injury rarer (Ironman) changes his odds against his own position's players, and no
// position's share of cards or injuries moves. When every player of the drawn group weighs 1 the draw
// is the same single r.Intn it always was, so a squad without such specialties is unchanged.
func pickOutfieldPlayerWeighted(r *rand.Rand, playersByPosition *map[int][]int64, weightOf func(id int64) float64) (int64, int) {
	eligiblePositions := make([]int, 0, len(common.ALL_OUTFIELD_POSITIONS))
	for _, position := range common.ALL_OUTFIELD_POSITIONS {
		if len((*playersByPosition)[position]) > 0 {
			eligiblePositions = append(eligiblePositions, position)
		}
	}
	if len(eligiblePositions) == 0 {
		return -1, 0
	}

	position := eligiblePositions[r.Intn(len(eligiblePositions))]
	players := (*playersByPosition)[position]
	if weightOf != nil {
		total, uniform := 0.0, true
		for _, id := range players {
			w := weightOf(id)
			total += w
			if w != 1 {
				uniform = false
			}
		}
		if !uniform && total > 0 {
			pick := r.Float64() * total
			for _, id := range players {
				pick -= weightOf(id)
				if pick < 0 {
					return id, position
				}
			}
			return players[len(players)-1], position
		}
	}
	return players[r.Intn(len(players))], position
}

// cardWeight is a player's weight in the card draw: an Enforcer is 1.6 times as likely as a teammate.
func cardWeight(players *map[int64]common.Player) func(id int64) float64 {
	return func(id int64) float64 {
		if (*players)[id].Specialty == common.SpecialtyEnforcer {
			return common.EnforcerCardWeight
		}
		return 1
	}
}

// injuryWeight is a player's weight in the injury draw: an Ironman is 0.3 times as likely as a teammate.
func injuryWeight(players *map[int64]common.Player) func(id int64) float64 {
	return func(id int64) float64 {
		if (*players)[id].Specialty == common.SpecialtyIronman {
			return common.IronmanInjuryWeight
		}
		return 1
	}
}

func removePlayerFromPosition(playersByPosition *map[int][]int64, position int, playerId int64) {
	players := (*playersByPosition)[position]
	for i, id := range players {
		if id == playerId {
			(*playersByPosition)[position] = append(players[:i], players[i+1:]...)
			return
		}
	}
}

// captainCancelsCard reports whether the side's captain steadies a team-mate about to be booked
// (see openspec match-simulation "Captain's calming effect"): only while the captain is on the
// pitch (goalkeeper included), never for the captain himself, with probability
// common.CaptainCardCancelChance of the captain's leadership (2% to 18%, 10% at 50). A side without a captain
// on the pitch draws nothing, so its
// random stream - and its cards - are exactly as before.
func captainCancelsCard(r *rand.Rand, roles common.LineupRoles, playersByPosition *map[int][]int64, players *map[int64]common.Player, player int64) bool {
	if roles.CaptainId == nil || *roles.CaptainId == player || !isOnPitch(playersByPosition, *roles.CaptainId) {
		return false
	}
	return r.Float64() < common.CaptainCardCancelChance((*players)[*roles.CaptainId].Leadership)
}

// isOnPitch reports whether playerId currently holds any position slot, goalkeeper included.
func isOnPitch(playersByPosition *map[int][]int64, playerId int64) bool {
	for _, ids := range *playersByPosition {
		for _, id := range ids {
			if id == playerId {
				return true
			}
		}
	}
	return false
}
