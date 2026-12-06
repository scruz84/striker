package engine

import (
	"math/rand"

	"github.com/scruz84/striker/common"
)

// Specialty effects on an open-play chance (openspec player-specialties). Each helper is a pure
// function of the shooter's specialty and what the defending side has on the pitch, so processChance
// only wires them in and the rules are unit tested on their own. The random rolls are drawn only
// for players that have the matching specialty, so a side without specialists consumes exactly the
// random numbers it did before they existed.

// centralDefenderPositions and defenderPositions are the on-pitch positions of the defending side
// the counters look at.
var centralDefenderPositions = []int{common.DEFENSE}
var defenderPositions = []int{common.DEFENSE, common.LATERAL_DEFENSE_LEFT, common.LATERAL_DEFENSE_RIGHT}

// onPitchSpecialty reports whether a player with specialty s is on the pitch in one of positions.
func onPitchSpecialty(byPosition *map[int][]int64, players *map[int64]common.Player, s common.Specialty, positions []int) bool {
	for _, position := range positions {
		for _, id := range (*byPosition)[position] {
			if (*players)[id].Specialty == s {
				return true
			}
		}
	}
	return false
}

// aerialAttackFactor multiplies the attack value of a chance an Aerial shoots: 1.08 on a flank (1.04
// while the rival has an Aerial central defender on the pitch) and 0.95 through the middle.
func aerialAttackFactor(shooter common.Specialty, isFlank bool, defenderAerial bool) float32 {
	if shooter != common.SpecialtyAerial {
		return 1
	}
	if !isFlank {
		return common.AerialCentralMultiplier
	}
	if defenderAerial {
		return common.AerialFlankMultiplierVsAerial
	}
	return common.AerialFlankMultiplier
}

// dribblerClearCutBonus is the probability points a Dribbler adds to the clear-cut roll: 0.10, or
// 0.05 while the rival has a Speedster central defender on the pitch.
func dribblerClearCutBonus(shooter common.Specialty, defenderSpeedster bool) float32 {
	if shooter != common.SpecialtyDribbler {
		return 0
	}
	if defenderSpeedster {
		return common.DribblerClearCutBonusVsSpeedster
	}
	return common.DribblerClearCutBonus
}

// speedsterBreakaway rolls whether a chance a Speedster shoots is a breakaway: 10%, or 5% while the
// rival has a Speedster central defender or full-back on the pitch. It draws a number only for a
// Speedster.
func speedsterBreakaway(r *rand.Rand, shooter common.Specialty, defenderSpeedster bool) bool {
	if shooter != common.SpecialtySpeedster {
		return false
	}
	probability := float32(common.SpeedsterBreakawayProb)
	if defenderSpeedster {
		probability = common.SpeedsterBreakawayProbVsSpeedster
	}
	return r.Float32() < probability
}

// breakawayDefenseValue is the defence of a breakaway: only 40% of the defending line still counts,
// the goalkeeper in full.
func breakawayDefenseValue(line float32, goalKeeper float32) float32 {
	return line*common.SpeedsterBreakawayLineFactor + goalKeeper
}

// shotQuality is the quality multiplier of an open-play shot: a Maverick's shot is forced clear-cut
// with probability 10% and forced half-chance with 10% (the same roll, so one random number), and
// anyone else's, and the rest of a Maverick's, is rolled as chanceQualityMultiplier does, with the
// Dribbler's bonus on the clear-cut probability.
func shotQuality(r *rand.Rand, attackValue float32, defenseValue float32, shooter common.Specialty, clearCutBonus float32) float32 {
	if shooter == common.SpecialtyMaverick {
		roll := r.Float32()
		if roll < common.MaverickClearCutProb {
			return ClearCutQualityMultiplier
		}
		if roll < common.MaverickClearCutProb+common.MaverickHalfChanceProb {
			return HalfChanceQualityMultiplier
		}
	}
	return chanceQualityMultiplierWithBonus(r, attackValue, defenseValue, clearCutBonus)
}
