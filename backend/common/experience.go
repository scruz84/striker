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

// ExperienceBackfillBatchSize is how many unrolled players one BackfillPlayerExperienceLeadershipBatch rolls.
const ExperienceBackfillBatchSize = 500

// GetUnrolledLeadershipPlayersForUpdateStmtSql locks a batch of players still marked "not rolled yet"; a
// replica that meets rows another one holds skips them, so no player is rolled twice.
const GetUnrolledLeadershipPlayersForUpdateStmtSql = "SELECT player_id, age FROM players WHERE leadership = -1 " +
	"ORDER BY player_id LIMIT $1 FOR UPDATE SKIP LOCKED"

const SetRolledLeadershipAndExperienceStmtSql = "UPDATE players SET leadership = $1, experience_xp = $2 " +
	"WHERE player_id = $3 AND leadership = -1"

// BackfillPlayerExperienceLeadershipBatch rolls the leadership and the starting experience of up to limit
// players that existed before this shipped (or that an older binary inserted since), in one transaction,
// and returns how many it rolled: 0 once none are left, or when every remaining one is locked by another
// replica's batch. The experience is the one a new player of his age would start with.
func BackfillPlayerExperienceLeadershipBatch(dbCtx *DatabaseContext, r GameRand, limit int) (int, error) {
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(GetUnrolledLeadershipPlayersForUpdateStmtSql, limit)
	if err != nil {
		return 0, err
	}
	type unrolled struct {
		id  int64
		age int
	}
	var batch []unrolled
	for rows.Next() {
		var u unrolled
		if err := rows.Scan(&u.id, &u.age); err != nil {
			rows.Close()
			return 0, err
		}
		batch = append(batch, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, u := range batch {
		if _, err := tx.Exec(SetRolledLeadershipAndExperienceStmtSql, RollLeadership(r), StartingExperiencePoints(r, u.age), u.id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(batch), nil
}

// GetFixtureCompetition is the competition (StatsCompetition*) of a stored fixture: the one its stats lines
// carry, so experience weighs a match as the stats count it.
func GetFixtureCompetition(dbCtx *DatabaseContext, kind string, id int64) (int, error) {
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	ctx, err := getStatsFixtureContextTx(tx, kind, id)
	if err != nil {
		return 0, err
	}
	return ctx.Competition, nil
}

const AddExperiencePointsStmtSql = "UPDATE players p SET experience_xp = p.experience_xp + v.pts " +
	"FROM unnest($1::bigint[], $2::real[]) AS v(id, pts) WHERE p.player_id = v.id AND p.experience_xp >= 0"

// AddExperiencePoints adds each player's points in one statement. A player still marked "not rolled yet"
// (experience_xp below 0) is left alone: the backfill will give him his starting points.
func AddExperiencePoints(dbCtx *DatabaseContext, points map[int64]float64) error {
	if len(points) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(points))
	amounts := make([]float64, 0, len(points))
	for id, p := range points {
		if p > 0 {
			ids = append(ids, id)
			amounts = append(amounts, p)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := dbCtx.Db.Exec(AddExperiencePointsStmtSql, ids, amounts)
	return err
}
