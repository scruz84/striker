package common

import "math"

// Player experience (openspec/specs/player-experience). A player earns experience points as he plays,
// more for official and international matches than for friendlies; the 0-99 level the game shows and
// uses in a match is worked out from the points with diminishing returns, so the first seasons teach
// the most. Points only ever rise.

// GameRand is the randomness the rolls of a new player need (specialty, leadership, starting
// experience); *rand.Rand satisfies it, and GlobalRand wraps the package-level generator the player
// generators already use.
type GameRand = SpecialtyRand

// GlobalRand draws from math/rand's shared generator.
var GlobalRand GameRand = GlobalSpecialtyRand

const (
	// ExperienceCurveScale is the point total at which the level reaches 1 - 1/e of 99 (63).
	ExperienceCurveScale = 150.0
	// ExperienceMaxBonus is the factor added to every effective skill at level 99.
	ExperienceMaxBonus = 0.05
	// ExperienceStartPointsPerYear and ExperienceStartAge give a new player the experience of the years
	// he has already played: 12 points for every year past 17, scaled by a factor of 0.5 to 1.5.
	ExperienceStartPointsPerYear = 12.0
	ExperienceStartAge           = 17
)

// experienceWeights are the points a full 90 minutes earns in each competition (StatsCompetition*).
var experienceWeights = map[int]float64{
	StatsCompetitionLeague:           1,
	StatsCompetitionDomesticCup:      1,
	StatsCompetitionPlayoff:          1,
	StatsCompetitionInternationalCup: 1.5,
	StatsCompetitionWorldCup:         2,
	StatsCompetitionClubFriendly:     0.25,
	StatsCompetitionNationalFriendly: 1.25,
}

// ExperienceWeight is the points a full match of competition earns; 0 for a competition it does not know.
func ExperienceWeight(competition int) float64 { return experienceWeights[competition] }

// ExperiencePointsFor is the points a player earns for minutes played in a match of competition:
// min(minutes, 90) / 90 x the competition's weight.
func ExperiencePointsFor(competition int, minutes int) float64 {
	if minutes <= 0 {
		return 0
	}
	if minutes > 90 {
		minutes = 90
	}
	return float64(minutes) / 90 * ExperienceWeight(competition)
}

// ExperienceLevel is the 0-99 level of a player with points: round(99 x (1 - e^(-points / 150))).
// Points below 0 (the "not rolled yet" marker) read as level 0.
func ExperienceLevel(points float64) int {
	if points <= 0 {
		return 0
	}
	return int(math.Round(99 * (1 - math.Exp(-points/ExperienceCurveScale))))
}

// ExperienceBonusFactor is the factor a level multiplies every effective skill by in a match:
// 1 + ExperienceMaxBonus x level / 99.
func ExperienceBonusFactor(level int) float64 {
	if level < 0 {
		level = 0
	}
	if level > 99 {
		level = 99
	}
	return 1 + ExperienceMaxBonus*float64(level)/99
}

// StartingExperiencePoints is the experience a player of age starts with: 12 x (age - 17) x f, f drawn
// uniformly from 0.5 to 1.5, and 0 at 17 or younger.
func StartingExperiencePoints(r GameRand, age int) float64 {
	years := age - ExperienceStartAge
	if years <= 0 {
		return 0
	}
	return ExperienceStartPointsPerYear * float64(years) * (0.5 + r.Float64())
}
