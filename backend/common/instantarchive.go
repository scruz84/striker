package common

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

// The instant archive (openspec/specs/match-data-retention): an optional, admin-enabled pass that
// deletes the per-minute instants of fixtures older than the seasons kept, so the three instants
// tables stop growing without bound. Every other piece of a match - result, events, ratings,
// lineups, flavor - stays. Each archived fixture is flagged instants_archived (see
// init118_instant_archive.sql), so no later pass looks at it again. Friendlies also expire on their
// own after a number of days, archive on or off (see ArchiveExpiredFriendlyInstants).

// InstantArchiveMaxKeepSeasons bounds the seasons kept (0 archives everything but the current
// season).
const InstantArchiveMaxKeepSeasons = 10

// InstantArchiveBatch is how many fixtures one archive statement handles, so each statement's
// transaction stays short.
const InstantArchiveBatch = 200

var ErrInvalidInstantArchiveKeepSeasons = errors.New("seasons kept must be between 0 and 10")

// FriendlyInstantMaxKeepDays bounds the days a friendly keeps its instants (0 keeps them for good).
const FriendlyInstantMaxKeepDays = 365

var ErrInvalidFriendlyInstantKeepDays = errors.New("days kept must be between 0 and 365")

// InstantArchiveSettings is the global archive setting: whether the daily pass runs, and how many
// finished seasons keep their instants.
type InstantArchiveSettings struct {
	Enabled     bool `json:"enabled"`
	KeepSeasons int  `json:"keepSeasons"`
}

const GetInstantArchiveSettingsStmtSql = "SELECT archive_instants_enabled, archive_keep_seasons FROM season"
const SetInstantArchiveSettingsStmtSql = "UPDATE season SET archive_instants_enabled = $1, archive_keep_seasons = $2"

func GetInstantArchiveSettings(dbCtx *DatabaseContext) (InstantArchiveSettings, error) {
	var s InstantArchiveSettings
	err := dbCtx.Db.QueryRow(GetInstantArchiveSettingsStmtSql).Scan(&s.Enabled, &s.KeepSeasons)
	return s, err
}

// SetInstantArchiveSettings saves the setting. Turning it off only stops future passes: instants
// already deleted are not restored.
func SetInstantArchiveSettings(dbCtx *DatabaseContext, s InstantArchiveSettings) error {
	if s.KeepSeasons < 0 || s.KeepSeasons > InstantArchiveMaxKeepSeasons {
		return ErrInvalidInstantArchiveKeepSeasons
	}
	_, err := dbCtx.Db.Exec(SetInstantArchiveSettingsStmtSql, s.Enabled, s.KeepSeasons)
	return err
}

// Club friendlies keep their instants for a number of days (FriendlyInstantKeepDays, 7 by
// default), whether the season archive is on or not: they are the most numerous fixtures and nobody
// replays their minute-by-minute detail once they are a few days old. 0 keeps them for good.
// National-team friendlies are few, so they follow the season archive like league matches and cups.

const GetFriendlyInstantKeepDaysStmtSql = "SELECT friendly_instants_keep_days FROM season"
const SetFriendlyInstantKeepDaysStmtSql = "UPDATE season SET friendly_instants_keep_days = $1"

func GetFriendlyInstantKeepDays(dbCtx *DatabaseContext) (int, error) {
	var days int
	err := dbCtx.Db.QueryRow(GetFriendlyInstantKeepDaysStmtSql).Scan(&days)
	return days, err
}

// SetFriendlyInstantKeepDays saves the days kept. Raising it only affects future passes: instants
// already deleted are not restored.
func SetFriendlyInstantKeepDays(dbCtx *DatabaseContext, days int) error {
	if days < 0 || days > FriendlyInstantMaxKeepDays {
		return ErrInvalidFriendlyInstantKeepDays
	}
	_, err := dbCtx.Db.Exec(SetFriendlyInstantKeepDaysStmtSql, days)
	return err
}

// notShownLiveSql is true for a fixture whose instants nothing needs any more: its live replay is over
// and its post-match effects, which are worked out from the match, are not pending.
func notShownLiveSql(kind, date, id string) string {
	return fmt.Sprintf("(%s IS NULL OR %s < now() - interval '%d minutes') AND NOT EXISTS (SELECT 1 FROM pending_post_match_effects e "+
		"WHERE e.kind = '%s' AND e.match_id = %s)", date, date, int(LiveBroadcastWindow/time.Minute), kind, id)
}

var (
	leagueMatchNotLiveSql = notShownLiveSql(SimulationKindLeague, "m.match_date", "m.match_id")
	cupTieNotLiveSql      = notShownLiveSql(SimulationKindCup, "ct.match_date", "ct.tie_id")
	friendlyNotLiveSql    = notShownLiveSql(SimulationKindFriendly, "f.match_date", "f.match_id")
)

// The kinds of match whose instants a cleanup can delete on their own.
const (
	CleanupMatchesLeague             = "league"
	CleanupMatchesPlayoffs           = "playoffs"
	CleanupMatchesDomesticCups       = "domestic_cups"
	CleanupMatchesInternationalCups  = "international_cups"
	CleanupMatchesWorldCup           = "world_cup"
	CleanupMatchesNationalFriendlies = "national_friendlies"
	CleanupMatchesClubFriendlies     = "club_friendlies"
)

// CleanupMatches lists every kind.
var CleanupMatches = []string{CleanupMatchesLeague, CleanupMatchesPlayoffs, CleanupMatchesDomesticCups, CleanupMatchesInternationalCups,
	CleanupMatchesWorldCup, CleanupMatchesNationalFriendlies, CleanupMatchesClubFriendlies}

// archivedFixtures is one table of fixtures with its instants, for the statements that archive them.
// A World Cup is in two: its group matches are friendlies and its knockout a cup (region "world").
type archivedFixtures struct {
	instants instantsTable
	table    string
	alias    string
	notLive  string
	kinds    []string
	// kind is the kind of match of a row, not needed when the table only has one.
	kind string
}

var (
	leagueFixtures = archivedFixtures{instants: leagueInstants, table: "matches", alias: "m", notLive: leagueMatchNotLiveSql,
		kinds: []string{CleanupMatchesLeague}}
	cupTieFixtures = archivedFixtures{instants: cupTieInstants, table: "cup_ties", alias: "ct", notLive: cupTieNotLiveSql,
		kinds: []string{CleanupMatchesPlayoffs, CleanupMatchesDomesticCups, CleanupMatchesInternationalCups, CleanupMatchesWorldCup},
		kind: "(SELECT CASE WHEN k.kind = 'playoff' THEN '" + CleanupMatchesPlayoffs + "' WHEN k.country IS NOT NULL THEN '" + CleanupMatchesDomesticCups + "' " +
			"WHEN k.region = 'world' THEN '" + CleanupMatchesWorldCup + "' ELSE '" + CleanupMatchesInternationalCups + "' END FROM cups k WHERE k.cup_id = ct.cup_id)"}
	friendlyFixtures = archivedFixtures{instants: friendlyInstants, table: "friendly_matches", alias: "f", notLive: friendlyNotLiveSql,
		kinds: []string{CleanupMatchesWorldCup, CleanupMatchesNationalFriendlies, CleanupMatchesClubFriendlies},
		kind: "(CASE WHEN EXISTS (SELECT 1 FROM world_cup_group_matches g WHERE g.match_id = f.match_id) THEN '" + CleanupMatchesWorldCup + "' " +
			"WHEN (SELECT h.is_national_team FROM teams h WHERE h.team_id = f.home_team_id) THEN '" + CleanupMatchesNationalFriendlies + "' " +
			"ELSE '" + CleanupMatchesClubFriendlies + "' END)"}
)

// only returns the condition that leaves just the chosen kinds of match, empty when the table has no
// other, and whether the table has any of them. No kind chosen means all.
func (f archivedFixtures) only(chosen []string) (condition string, any bool) {
	if len(chosen) == 0 {
		return "", true
	}
	var here []string
	for _, kind := range f.kinds {
		if slices.Contains(chosen, kind) {
			here = append(here, "'"+kind+"'")
		}
	}
	if len(here) == len(f.kinds) {
		return "", true
	}
	return " AND " + f.kind + " IN (" + strings.Join(here, ", ") + ")", len(here) > 0
}

// finishedSql is true for a fixture whose instants a cleanup of every finished match deletes.
func (f archivedFixtures) finishedSql(only string) string {
	return fmt.Sprintf("%[1]s.played AND NOT %[1]s.instants_archived AND %[2]s%[3]s", f.alias, f.notLive, only)
}

// Each archive statement flags a batch of eligible fixtures archived and deletes their instants in
// one statement, returning how many fixtures it flagged. Rows
// another replica holds are skipped, so concurrent passes split the work. In the league and cup
// statements $1 is the seasons kept and $2 the batch size. only is archivedFixtures.only's condition.

// archiveLeagueMatchInstantsSql: played league matches of season <= the country's current
// season - 1 - kept.
func archiveLeagueMatchInstantsSql(only string) string {
	return "WITH batch AS (" +
		"UPDATE matches SET instants_archived = true WHERE match_id IN (" +
		"SELECT m.match_id FROM matches m JOIN leagues l ON l.league_id = m.league_id JOIN countries c ON c.name = l.country " +
		"WHERE m.played AND NOT m.instants_archived AND m.season <= c.current_season - 1 - $1 AND " + leagueMatchNotLiveSql + only + " " +
		"ORDER BY m.match_id LIMIT $2 FOR UPDATE OF m SKIP LOCKED) RETURNING match_id), " +
		"del AS (DELETE FROM match_instants WHERE match_id IN (SELECT match_id FROM batch)) " +
		"SELECT count(*) FROM batch"
}

// archiveCupTieInstantsSql: played ties of completed cups. A domestic cup or playoff counts
// its country's season, a regional or international cup its edition against its region's newest.
func archiveCupTieInstantsSql(only string) string {
	return "WITH batch AS (" +
		"UPDATE cup_ties SET instants_archived = true WHERE tie_id IN (" +
		"SELECT ct.tie_id FROM cup_ties ct JOIN cups cu ON cu.cup_id = ct.cup_id LEFT JOIN countries c ON c.name = cu.country " +
		"WHERE ct.played AND NOT ct.instants_archived AND cu.completed AND (" +
		"(cu.country IS NOT NULL AND cu.season <= c.current_season - 1 - $1) OR " +
		"(cu.region IS NOT NULL AND cu.season <= (SELECT max(r.season) FROM cups r WHERE r.region = cu.region) - 1 - $1)) AND " + cupTieNotLiveSql + only + " " +
		"ORDER BY ct.tie_id LIMIT $2 FOR UPDATE OF ct SKIP LOCKED) RETURNING tie_id), " +
		"del AS (DELETE FROM cup_tie_instants WHERE tie_id IN (SELECT tie_id FROM batch)) " +
		"SELECT count(*) FROM batch"
}

// FriendlyArchiveCutoffsStmtSql is, per country, the first league kickoff of its oldest kept
// season (current season - kept): a friendly its clubs hosted before it is archived. A country
// with no league match in that season has no cutoff, so none of its friendlies is archived.
const FriendlyArchiveCutoffsStmtSql = "SELECT l.country, min(m.match_date) FROM matches m " +
	"JOIN leagues l ON l.league_id = m.league_id JOIN countries c ON c.name = l.country " +
	"WHERE m.season = c.current_season - $1 GROUP BY l.country"

// archiveFriendlyInstantsSql: played friendlies whose home team's country has a cutoff ($2
// countries, $3 cutoffs, paired by position) later than their kickoff. $1 is the batch size: the
// seasons kept are already in the cutoffs.
func archiveFriendlyInstantsSql(only string) string {
	return "WITH batch AS (" +
		"UPDATE friendly_matches SET instants_archived = true WHERE match_id IN (" +
		"SELECT f.match_id FROM friendly_matches f JOIN teams t ON t.team_id = f.home_team_id " +
		"JOIN unnest($2::varchar[], $3::timestamptz[]) AS cut(country, start_at) ON cut.country = t.country " +
		"WHERE f.played AND NOT f.instants_archived AND f.match_date < cut.start_at AND " + friendlyNotLiveSql + only + " " +
		"ORDER BY f.match_id LIMIT $1 FOR UPDATE OF f SKIP LOCKED) RETURNING match_id), " +
		"del AS (DELETE FROM friendly_instants WHERE match_id IN (SELECT match_id FROM batch)) " +
		"SELECT count(*) FROM batch"
}

// ArchiveExpiredFriendlyInstantsStmtSql: played club friendlies that kicked off more than $1 days
// ago. National-team friendlies and World Cup group matches (a national team at home) are few and
// left to the season archive. $2 is the batch size. Ordered by kickoff so it walks
// friendly_matches_instants_to_archive.
const ArchiveExpiredFriendlyInstantsStmtSql = "WITH batch AS (" +
	"UPDATE friendly_matches SET instants_archived = true WHERE match_id IN (" +
	"SELECT f.match_id FROM friendly_matches f JOIN teams t ON t.team_id = f.home_team_id " +
	"WHERE f.played AND NOT f.instants_archived AND f.match_date < now() - make_interval(days => $1::int) " +
	"AND NOT t.is_national_team " +
	"ORDER BY f.match_date LIMIT $2 FOR UPDATE OF f SKIP LOCKED) RETURNING match_id), " +
	"del AS (DELETE FROM friendly_instants WHERE match_id IN (SELECT match_id FROM batch)) " +
	"SELECT count(*) FROM batch"

// archiveFinishedSql flags a batch ($1) of finished fixtures of any season archived and deletes their
// instants, like the statements above.
func (f archivedFixtures) archiveFinishedSql(only string) string {
	id := f.instants.idColumn
	return "WITH batch AS (" +
		"UPDATE " + f.table + " SET instants_archived = true WHERE " + id + " IN (" +
		"SELECT " + f.alias + "." + id + " FROM " + f.table + " " + f.alias + " WHERE " + f.finishedSql(only) + " " +
		"ORDER BY " + f.alias + "." + id + " LIMIT $1 FOR UPDATE OF " + f.alias + " SKIP LOCKED) RETURNING " + id + "), " +
		"del AS (DELETE FROM " + f.instants.name + " WHERE " + id + " IN (SELECT " + id + " FROM batch)) " +
		"SELECT count(*) FROM batch"
}

// InstantArchiveResult counts the fixtures of each kind one pass archived.
type InstantArchiveResult struct {
	LeagueMatches int64 `json:"leagueMatches"`
	CupTies       int64 `json:"cupTies"`
	Friendlies    int64 `json:"friendlies"`
}

// archiveBatches runs one archive statement until a batch flags no fixture, adding to the total.
// onBatch, when set, runs after each batch and stops the pass by returning an error.
func archiveBatches(dbCtx *DatabaseContext, stmt string, fixtures *int64, onBatch func() error, args ...any) error {
	for {
		var flagged int64
		if err := dbCtx.Db.QueryRow(stmt, args...).Scan(&flagged); err != nil {
			return err
		}
		*fixtures += flagged
		if flagged == 0 {
			return nil
		}
		if onBatch != nil {
			if err := onBatch(); err != nil {
				return err
			}
		}
	}
}

// friendlyArchiveCutoffs reads FriendlyArchiveCutoffsStmtSql as two parallel slices.
func friendlyArchiveCutoffs(dbCtx *DatabaseContext, keepSeasons int) ([]string, []time.Time, error) {
	rows, err := dbCtx.Db.Query(FriendlyArchiveCutoffsStmtSql, keepSeasons)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var countries []string
	var cutoffs []time.Time
	for rows.Next() {
		var country string
		var cutoff time.Time
		if err := rows.Scan(&country, &cutoff); err != nil {
			return nil, nil, err
		}
		countries = append(countries, country)
		cutoffs = append(cutoffs, cutoff)
	}
	return countries, cutoffs, rows.Err()
}

// ArchiveOldInstants is one archive pass with keepSeasons finished seasons kept: league matches,
// then cup ties, then friendlies, each batch by batch until nothing is left. Safe to run on
// several replicas at once. It returns what it archived, even when it stops on an error.
func ArchiveOldInstants(dbCtx *DatabaseContext, keepSeasons int) (InstantArchiveResult, error) {
	return ArchiveOldInstantsOf(dbCtx, keepSeasons, nil, nil)
}

// ArchiveOldInstantsOf is ArchiveOldInstants for the chosen kinds of match only (none means all). It
// calls onBatch, when set, with the totals so far after every batch; an error from it stops the pass.
func ArchiveOldInstantsOf(dbCtx *DatabaseContext, keepSeasons int, kinds []string, onBatch func(InstantArchiveResult) error) (InstantArchiveResult, error) {
	var res InstantArchiveResult
	after := res.reportTo(onBatch)
	if keepSeasons < 0 || keepSeasons > InstantArchiveMaxKeepSeasons {
		return res, ErrInvalidInstantArchiveKeepSeasons
	}
	if only, any := leagueFixtures.only(kinds); any {
		if err := archiveBatches(dbCtx, archiveLeagueMatchInstantsSql(only), &res.LeagueMatches, after, keepSeasons, InstantArchiveBatch); err != nil {
			return res, err
		}
	}
	if only, any := cupTieFixtures.only(kinds); any {
		if err := archiveBatches(dbCtx, archiveCupTieInstantsSql(only), &res.CupTies, after, keepSeasons, InstantArchiveBatch); err != nil {
			return res, err
		}
	}
	only, any := friendlyFixtures.only(kinds)
	if !any {
		return res, nil
	}
	countries, cutoffs, err := friendlyArchiveCutoffs(dbCtx, keepSeasons)
	if err != nil || len(countries) == 0 {
		return res, err
	}
	err = archiveBatches(dbCtx, archiveFriendlyInstantsSql(only), &res.Friendlies, after, InstantArchiveBatch, countries, cutoffs)
	return res, err
}

// reportTo adapts onBatch to archiveBatches, passing it the totals at that moment.
func (res *InstantArchiveResult) reportTo(onBatch func(InstantArchiveResult) error) func() error {
	if onBatch == nil {
		return nil
	}
	return func() error { return onBatch(*res) }
}

// ArchiveFinishedInstants deletes the instants of every finished match of the chosen kinds (none means
// all), current season included, emptying each table (see emptyInstants) so its space goes back to the
// disk at once. A table that something else keeps busy is cleaned batch by batch instead, and has to be
// compacted. A match still being shown live keeps its instants. It works on conn, so that cancelling
// what conn is running stops it, and calls onBatch as ArchiveOldInstantsOf does.
func ArchiveFinishedInstants(ctx context.Context, dbCtx *DatabaseContext, conn *sql.Conn, kinds []string, onBatch func(InstantArchiveResult) error) (InstantArchiveResult, error) {
	var res InstantArchiveResult
	after := res.reportTo(onBatch)
	for _, step := range []struct {
		fixtures archivedFixtures
		archived *int64
	}{{leagueFixtures, &res.LeagueMatches}, {cupTieFixtures, &res.CupTies}, {friendlyFixtures, &res.Friendlies}} {
		only, any := step.fixtures.only(kinds)
		if !any {
			continue
		}
		err := retryWhileLocked(func() (err error) {
			*step.archived, err = step.fixtures.emptyInstants(ctx, conn, only)
			return err
		})
		if isPgError(err, pgLockNotAvailable) {
			log.Warnf("%s is busy: deleting its instants in batches", step.fixtures.instants.name)
			err = archiveBatches(dbCtx, step.fixtures.archiveFinishedSql(only), step.archived, after, InstantArchiveBatch)
		}
		if err != nil {
			return res, err
		}
		if after != nil {
			if err := after(); err != nil {
				return res, err
			}
		}
	}
	return res, nil
}

// emptyInstants flags the finished fixtures archived, empties their instants table and puts back the
// instants of the others: matches still being shown live and the kinds not chosen. All or nothing, and it
// returns how many fixtures it flagged. The table is locked first, so a match saved meanwhile is either
// seen and put back or stored afterwards.
func (f archivedFixtures) emptyInstants(ctx context.Context, conn *sql.Conn, only string) (int64, error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	name, id := f.instants.name, f.instants.idColumn
	var archived int64
	for _, stmt := range []string{
		fmt.Sprintf("SET LOCAL lock_timeout = %d", tableLockTimeout.Milliseconds()),
		"SET LOCAL statement_timeout = 0",
		"LOCK TABLE " + name + " IN ACCESS EXCLUSIVE MODE",
		"UPDATE " + f.table + " " + f.alias + " SET instants_archived = true WHERE " + f.finishedSql(only),
		"CREATE TEMP TABLE kept_instants ON COMMIT DROP AS SELECT i.* FROM " + name + " i JOIN " + f.table + " x USING (" + id + ") WHERE NOT x.instants_archived",
		"TRUNCATE " + name,
		"INSERT INTO " + name + " (" + id + ", instants) SELECT " + id + ", instants FROM kept_instants",
	} {
		res, err := tx.ExecContext(ctx, stmt)
		if err != nil {
			return 0, err
		}
		if strings.HasPrefix(stmt, "UPDATE") {
			if archived, err = res.RowsAffected(); err != nil {
				return 0, err
			}
		}
	}
	return archived, tx.Commit()
}

// ArchiveExpiredFriendlyInstants deletes the instants of every played club friendly (national
// teams aside) that kicked off more than keepDays days ago, batch by batch. keepDays 0 deletes
// nothing. Safe to run on several replicas at once. It returns the friendlies archived,
// even when it stops on an error.
func ArchiveExpiredFriendlyInstants(dbCtx *DatabaseContext, keepDays int) (InstantArchiveResult, error) {
	var res InstantArchiveResult
	if keepDays < 0 || keepDays > FriendlyInstantMaxKeepDays {
		return res, ErrInvalidFriendlyInstantKeepDays
	}
	if keepDays == 0 {
		return res, nil
	}
	err := archiveBatches(dbCtx, ArchiveExpiredFriendlyInstantsStmtSql, &res.Friendlies, nil, keepDays, InstantArchiveBatch)
	return res, err
}
