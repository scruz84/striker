package common

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// The country page (openspec/specs/country-page): a summary of a country's football for its current
// season - counts, leagues, national team, history, record signing and human-managed clubs - plus
// three lists served apart (players of the year, best national players, recent transfers). Every
// query leaves out what is still on air (LiveBroadcastCutoff), so a cached answer is only ever late.
// No cup data is read: that is a later iteration.

// CountryPageCacheTTL is how long a country summary, leaders list or nationals list is reused.
const CountryPageCacheTTL = 5 * time.Minute

// Sizes of the country page lists.
const (
	CountryListLimit       = 10
	CountryRecentResults   = 5
	CountryMostCaps        = 5
	CountryChampionSeasons = 10
	CountryMostTitles      = 5
	CountryAwardSeasons    = 5
)

// LeadersMvp ranks by the Player of the Season score: 3 x goals - yellows - 3 x reds.
const LeadersMvp = "mvp"

// World Cup finish stages, best first (see WorldCupFinishStage).
const (
	WorldCupStageChampion     = "champion"
	WorldCupStageFinal        = "final"
	WorldCupStageSemiFinal    = "semiFinal"
	WorldCupStageQuarterFinal = "quarterFinal"
	WorldCupStageRoundOf16    = "roundOf16"
	WorldCupStageKnockout     = "knockout"
	WorldCupStageGroupStage   = "groupStage"
)

var worldCupStageRank = map[string]int{
	WorldCupStageChampion:     0,
	WorldCupStageFinal:        1,
	WorldCupStageSemiFinal:    2,
	WorldCupStageQuarterFinal: 3,
	WorldCupStageRoundOf16:    4,
	WorldCupStageKnockout:     5,
	WorldCupStageGroupStage:   6,
}

// ErrCountryNotActive is returned for a known country that has not been activated.
var ErrCountryNotActive = errors.New("country not active")

// CountryCounts are the header figures of the country page.
type CountryCounts struct {
	Divisions  int `json:"divisions"`
	Clubs      int `json:"clubs"`
	HumanClubs int `json:"humanClubs"`
	Players    int `json:"players"`
}

// CountryChampion is one tier-1 group's champion of a finished season.
type CountryChampion struct {
	Season      int    `json:"season"`
	LeagueId    int64  `json:"leagueId"`
	LeagueName  string `json:"leagueName"`
	GroupNumber int    `json:"groupNumber"`
	TeamId      int64  `json:"teamId"`
	TeamName    string `json:"teamName"`
	Points      *int   `json:"points,omitempty"`
}

// CountryAward is a Golden Boot (award 1) or Player of the Season (award 2) of a tier-1 league.
type CountryAward struct {
	Season       int    `json:"season"`
	Award        int    `json:"award"`
	LeagueId     int64  `json:"leagueId"`
	LeagueName   string `json:"leagueName"`
	PlayerId     int64  `json:"playerId"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	BirthCountry string `json:"birthCountry,omitempty"`
	Retired      bool   `json:"retired,omitempty"`
	Value        int    `json:"value"`
}

// CountryRecordTransfer is the biggest fee a club of the country ever paid.
type CountryRecordTransfer struct {
	PlayerId       int64     `json:"playerId"`
	PlayerName     string    `json:"playerName"`
	Fee            int64     `json:"fee"`
	BuyerTeamId    int64     `json:"buyerTeamId"`
	BuyerTeamName  string    `json:"buyerTeamName"`
	SellerTeamId   *int64    `json:"sellerTeamId,omitempty"`
	SellerTeamName string    `json:"sellerTeamName"`
	OccurredAt     time.Time `json:"occurredAt"`
}

// CountryHumanClub is a club of the country with an owner. No user field is ever read.
type CountryHumanClub struct {
	TeamId      int64  `json:"teamId"`
	TeamName    string `json:"teamName"`
	LeagueId    int64  `json:"leagueId"`
	LeagueName  string `json:"leagueName"`
	Tier        int    `json:"tier"`
	GroupNumber int    `json:"groupNumber"`
	Position    *int   `json:"position,omitempty"`
}

// CountryWorldCupFinish is a national team's best World Cup.
type CountryWorldCupFinish struct {
	Stage      string `json:"stage"`
	WorldCupId int64  `json:"worldCupId"`
	Name       string `json:"name"`
	Season     int    `json:"season"`
}

// CountryCapLeader is a player of the national team's most-capped list.
type CountryCapLeader struct {
	PlayerId     int64  `json:"playerId"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	BirthCountry string `json:"birthCountry,omitempty"`
	Retired      bool   `json:"retired,omitempty"`
	Caps         int    `json:"caps"`
}

// CountryNationalTeam is the national team block of the country page.
type CountryNationalTeam struct {
	TeamId              int64                  `json:"teamId"`
	NextMatch           *NationalMatch         `json:"nextMatch,omitempty"`
	RecentResults       []NationalMatch        `json:"recentResults"`
	WorldCupAppearances int                    `json:"worldCupAppearances"`
	WorldCupTitles      int                    `json:"worldCupTitles"`
	BestWorldCupFinish  *CountryWorldCupFinish `json:"bestWorldCupFinish,omitempty"`
	MostCaps            []CountryCapLeader     `json:"mostCaps"`
}

// CountryOverview is the summary served by GET /v1/countries/:code.
type CountryOverview struct {
	Country       string                 `json:"country"`
	Season        int                    `json:"season"`
	Counts        CountryCounts          `json:"counts"`
	Leagues       []LeagueDirectoryEntry `json:"leagues"`
	NationalTeam  *CountryNationalTeam   `json:"nationalTeam,omitempty"`
	Champions     []CountryChampion      `json:"champions"`
	MostTitles    []LeagueTitleCount     `json:"mostTitles"`
	Awards        []CountryAward         `json:"awards"`
	RecordSigning *CountryRecordTransfer `json:"recordSigning,omitempty"`
	HumanClubs    []CountryHumanClub     `json:"humanClubs"`
}

// CountryPlayerLine is one row of the players-of-the-year or national-players lists: the player's
// league line and the team and league of his latest appearance.
type CountryPlayerLine struct {
	PlayerId     int64  `json:"playerId"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	BirthCountry string `json:"birthCountry,omitempty"`
	Retired      bool   `json:"retired,omitempty"`
	TeamId       int64  `json:"teamId"`
	TeamName     string `json:"teamName"`
	TeamCountry  string `json:"teamCountry"`
	LeagueId     int64  `json:"leagueId"`
	LeagueName   string `json:"leagueName"`
	LeagueTier   int    `json:"leagueTier"`
	// MvpScore is 3 x goals - yellows - 3 x reds.
	MvpScore int `json:"mvpScore"`
	StatLine
}

const isCountryActiveStmtSql = "SELECT EXISTS (SELECT 1 FROM countries WHERE name = $1)"

// CheckCountryActive returns ErrCountryNotActive unless country is an active country.
func CheckCountryActive(dbCtx *DatabaseContext, country string) error {
	var active bool
	if err := dbCtx.Db.QueryRow(isCountryActiveStmtSql, country).Scan(&active); err != nil {
		return err
	}
	if !active {
		return ErrCountryNotActive
	}
	return nil
}

// countryClubFilterSql keeps the playing clubs of the country $1 in a teams row aliased t.
const countryClubFilterSql = "t.country = $1 AND NOT t.is_national_team AND t.dissolved_season IS NULL AND t.league_id > 0"

const getCountryCountsStmtSql = "SELECT (SELECT COUNT(*) FROM leagues WHERE country = $1 AND archived_season IS NULL), " +
	"COUNT(*), COUNT(*) FILTER (WHERE t.owner_id IS NOT NULL), " +
	"(SELECT COUNT(*) FROM players p JOIN teams t ON t.team_id = p.team_id WHERE " + countryClubFilterSql + " AND NOT p.in_academy) " +
	"FROM teams t WHERE " + countryClubFilterSql

const getCountryLeaguesStmtSql = "SELECT league_id, name, tier, group_number FROM leagues " +
	"WHERE country = $1 AND archived_season IS NULL ORDER BY tier, group_number"

const getCountryChampionsStmtSql = "SELECT sh.season, l.league_id, COALESCE(sh.league_name, l.name, ''), l.group_number, sh.team_id, " +
	"COALESCE(t.name, ''), sh.points " +
	"FROM season_history sh JOIN leagues l ON l.league_id = sh.league_id LEFT JOIN teams t ON t.team_id = sh.team_id " +
	"WHERE l.country = $1 AND l.tier = 1 AND sh.final_position = 1 ORDER BY sh.season DESC, l.group_number, l.league_id"

const getCountryAwardsStmtSql = "SELECT a.season, a.award, a.league_id, l.name, a.player_id, " +
	"COALESCE(p.first_name, rp.first_name, ''), COALESCE(p.last_name, rp.last_name, ''), COALESCE(p.birth_country, rp.birth_country, ''), " +
	"p.player_id IS NULL AND rp.player_id IS NOT NULL, a.value " +
	"FROM player_season_awards a JOIN leagues l ON l.league_id = a.league_id " +
	"LEFT JOIN players p ON p.player_id = a.player_id LEFT JOIN retired_players rp ON rp.player_id = a.player_id " +
	"WHERE l.country = $1 AND l.tier = 1 ORDER BY a.season DESC, l.group_number, l.league_id, a.award"

var getCountryRecordSigningStmtSql = "SELECT pt.player_id, " +
	"TRIM(COALESCE(p.first_name, rp.first_name, '') || ' ' || COALESCE(p.last_name, rp.last_name, '')), pt.fee, " +
	"pt.to_team_id, t.name, pt.from_team_id, COALESCE(st.name, ''), pt.created_at " +
	"FROM player_transfers pt JOIN teams t ON t.team_id = pt.to_team_id " +
	"LEFT JOIN teams st ON st.team_id = pt.from_team_id " +
	"LEFT JOIN players p ON p.player_id = pt.player_id LEFT JOIN retired_players rp ON rp.player_id = pt.player_id " +
	"WHERE pt.kind IN (" + topTransferFeeKinds + ") AND pt.fee > 0 AND t.country = $1 AND NOT t.is_national_team " +
	"ORDER BY pt.fee DESC, pt.created_at, pt.transfer_id LIMIT 1"

// getCountryHumanClubsStmtSql ranks each owned club in its league's current classification the way
// the team page does (GetTeamClassificationPositionStmtSql).
const getCountryHumanClubsStmtSql = "SELECT t.team_id, t.name, l.league_id, l.name, l.tier, l.group_number, " +
	"(SELECT r.position FROM (SELECT c.team_id, ROW_NUMBER() OVER (ORDER BY " + standingsOrderSql + ") AS position " +
	"FROM classification c WHERE c.league_id = l.league_id AND c.season = co.current_season) r WHERE r.team_id = t.team_id) AS position " +
	"FROM teams t JOIN leagues l ON l.league_id = t.league_id JOIN countries co ON co.name = t.country " +
	"WHERE " + countryClubFilterSql + " AND t.owner_id IS NOT NULL " +
	"ORDER BY l.tier, l.group_number, position NULLS LAST, t.team_id"

// getNationalTeamNextMatchStmtSql is the national team $1's earliest fixture that is unplayed or
// still on air (kicked off after $2, the broadcast cutoff).
const getNationalTeamNextMatchStmtSql = nationalMatchColumnsSql + nationalMatchesSql +
	"WHERE (nm.home_team_id = $1 OR nm.away_team_id = $1) AND (nm.played = false OR nm.match_date > $2) " +
	"ORDER BY nm.match_date, nm.kind, nm.id LIMIT 1"

// getNationalTeamWorldCupsStmtSql lists every World Cup the national team $1 played a group in:
// whether its result is settled (completed, every knockout tie kicked off at or before $2), whether
// the team won it, and the first and last knockout round the team played against the bracket's
// round count (see nationalMatchesSql's total_rounds).
const getNationalTeamWorldCupsStmtSql = "SELECT wc.world_cup_id, wc.name, wc.season, " +
	"wc.completed AND wc.knockout_cup_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM cup_ties x WHERE x.cup_id = wc.knockout_cup_id " +
	"AND (x.match_date IS NULL OR x.match_date > $2)), " +
	"COALESCE(wc.champion_team_id = $1, false), " +
	"COALESCE((SELECT MIN(r.round) FROM cup_ties r WHERE r.cup_id = wc.knockout_cup_id), 0), " +
	"COALESCE((SELECT MAX(ct.round) FROM cup_ties ct WHERE ct.cup_id = wc.knockout_cup_id AND (ct.home_team_id = $1 OR ct.away_team_id = $1)), 0), " +
	"COALESCE((SELECT CEIL(LOG(2, GREATEST(COUNT(r1.home_team_id) + COUNT(r1.away_team_id), 2)))::int FROM cup_ties r1 " +
	"WHERE r1.cup_id = wc.knockout_cup_id AND r1.round = (SELECT MIN(r0.round) FROM cup_ties r0 WHERE r0.cup_id = wc.knockout_cup_id)), 0) " +
	"FROM world_cups wc WHERE EXISTS (SELECT 1 FROM world_cup_group_teams gt JOIN world_cup_groups g ON g.group_id = gt.group_id " +
	"WHERE g.world_cup_id = wc.world_cup_id AND gt.team_id = $1) ORDER BY wc.world_cup_id"

// getNationalTeamMostCapsStmtSql counts the starts of national team $1 in played friendlies and
// knockout ties kicked off at or before $2 - the same sources as a player's caps. A lineup slot
// whose player was deleted keeps a NULL player_id (ON DELETE SET NULL); those starts belong to
// nobody and are left out, or they would group into one NULL "player" that tops the list.
var getNationalTeamMostCapsStmtSql = "SELECT t.player_id, " + statsPlayerNameColumnsSql + ", t.caps FROM (" +
	"SELECT player_id, COUNT(*) AS caps FROM (" +
	"SELECT flp.player_id FROM friendly_lineup_positions flp JOIN friendly_lineup fl ON fl.lineup_id = flp.lineup_id " +
	"JOIN friendly_matches fm ON fm.match_id = fl.match_id WHERE fl.team_id = $1 AND flp.player_id IS NOT NULL AND fm.played AND fm.match_date <= $2 " +
	"UNION ALL " +
	"SELECT ctlp.player_id FROM cup_tie_lineup_positions ctlp JOIN cup_tie_lineup ctl ON ctl.lineup_id = ctlp.lineup_id " +
	"JOIN cup_ties ct ON ct.tie_id = ctl.tie_id WHERE ctl.team_id = $1 AND ctlp.player_id IS NOT NULL AND ct.played AND ct.match_date <= $2" +
	") x GROUP BY player_id) t " + statsPlayerNameJoinsSql +
	"ORDER BY t.caps DESC, t.player_id LIMIT " + fmt.Sprint(CountryMostCaps)

// WorldCupFinishStage names how far a team went in one World Cup: reachedRound is the last knockout
// round it played, counted from 1 for the bracket's first round (0 when it never reached the
// knockouts), totalRounds the bracket's round count. Pure so it is testable without a database.
func WorldCupFinishStage(champion bool, reachedRound int, totalRounds int) string {
	if champion {
		return WorldCupStageChampion
	}
	if reachedRound <= 0 || totalRounds <= 0 {
		return WorldCupStageGroupStage
	}
	switch totalRounds - reachedRound {
	case 0:
		return WorldCupStageFinal
	case 1:
		return WorldCupStageSemiFinal
	case 2:
		return WorldCupStageQuarterFinal
	case 3:
		return WorldCupStageRoundOf16
	default:
		return WorldCupStageKnockout
	}
}

// BetterWorldCupStage reports whether stage a is a better finish than b.
func BetterWorldCupStage(a, b string) bool {
	return worldCupStageRank[a] < worldCupStageRank[b]
}

// GetCountryOverview returns the country page summary (see CountryOverview). The country must be
// active (see CheckCountryActive).
func GetCountryOverview(dbCtx *DatabaseContext, country string) (*CountryOverview, error) {
	overview := &CountryOverview{Country: country, Leagues: []LeagueDirectoryEntry{}, Champions: []CountryChampion{},
		MostTitles: []LeagueTitleCount{}, Awards: []CountryAward{}, HumanClubs: []CountryHumanClub{}}
	err := cachedJSON(dbCtx, "country:"+country, CountryPageCacheTTL, overview, func() error {
		cutoff := LiveBroadcastCutoff()
		season, err := GetCurrentSeasonForCountry(dbCtx, country)
		if err != nil {
			return err
		}
		overview.Season = season
		c := &overview.Counts
		if err := dbCtx.Db.QueryRow(getCountryCountsStmtSql, country).Scan(&c.Divisions, &c.Clubs, &c.HumanClubs, &c.Players); err != nil {
			return err
		}
		if overview.Leagues, err = countryLeagues(dbCtx, country); err != nil {
			return err
		}
		if overview.NationalTeam, err = countryNationalTeam(dbCtx, country, cutoff); err != nil {
			return err
		}
		if err := countryHistory(dbCtx, country, overview); err != nil {
			return err
		}
		if overview.RecordSigning, err = countryRecordSigning(dbCtx, country); err != nil {
			return err
		}
		overview.HumanClubs, err = countryHumanClubs(dbCtx, country)
		return err
	})
	if err != nil {
		return nil, err
	}
	return overview, nil
}

func countryLeagues(dbCtx *DatabaseContext, country string) ([]LeagueDirectoryEntry, error) {
	rows, err := dbCtx.Db.Query(getCountryLeaguesStmtSql, country)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]LeagueDirectoryEntry, 0)
	for rows.Next() {
		var l LeagueDirectoryEntry
		if err := rows.Scan(&l.LeagueId, &l.Name, &l.Tier, &l.GroupNumber); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func countryNationalTeam(dbCtx *DatabaseContext, country string, cutoff time.Time) (*CountryNationalTeam, error) {
	teamId, err := GetNationalTeamId(dbCtx, country)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	nt := &CountryNationalTeam{TeamId: teamId, RecentResults: []NationalMatch{}, MostCaps: []CountryCapLeader{}}

	rows, err := dbCtx.Db.Query(getNationalTeamNextMatchStmtSql, teamId, cutoff)
	if err != nil {
		return nil, err
	}
	next, err := scanNationalMatches(dbCtx, rows)
	if err != nil {
		return nil, err
	}
	if len(next) > 0 {
		nt.NextMatch = &next[0]
	}

	results, err := GetNationalTeamResults(dbCtx, 0, teamId)
	if err != nil {
		return nil, err
	}
	nt.RecentResults = results.Matches
	if len(nt.RecentResults) > CountryRecentResults {
		nt.RecentResults = nt.RecentResults[:CountryRecentResults]
	}

	if err := nationalTeamWorldCups(dbCtx, teamId, cutoff, nt); err != nil {
		return nil, err
	}

	capRows, err := dbCtx.Db.Query(getNationalTeamMostCapsStmtSql, teamId, cutoff)
	if err != nil {
		return nil, err
	}
	defer capRows.Close()
	for capRows.Next() {
		var p CountryCapLeader
		if err := capRows.Scan(&p.PlayerId, &p.FirstName, &p.LastName, &p.BirthCountry, &p.Retired, &p.Caps); err != nil {
			return nil, err
		}
		nt.MostCaps = append(nt.MostCaps, p)
	}
	return nt, capRows.Err()
}

func nationalTeamWorldCups(dbCtx *DatabaseContext, teamId int64, cutoff time.Time, nt *CountryNationalTeam) error {
	rows, err := dbCtx.Db.Query(getNationalTeamWorldCupsStmtSql, teamId, cutoff)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var finish CountryWorldCupFinish
		var settled, champion bool
		var minRound, maxRound, totalRounds int
		if err := rows.Scan(&finish.WorldCupId, &finish.Name, &finish.Season, &settled, &champion, &minRound, &maxRound, &totalRounds); err != nil {
			return err
		}
		nt.WorldCupAppearances++
		if !settled {
			continue
		}
		if champion {
			nt.WorldCupTitles++
		}
		reached := 0
		if maxRound > 0 {
			reached = maxRound - minRound + 1
		}
		finish.Stage = WorldCupFinishStage(champion, reached, totalRounds)
		// Rows come oldest first, so a later World Cup only replaces a strictly better finish.
		if nt.BestWorldCupFinish == nil || BetterWorldCupStage(finish.Stage, nt.BestWorldCupFinish.Stage) {
			f := finish
			nt.BestWorldCupFinish = &f
		}
	}
	return rows.Err()
}

// countryHistory fills the champions of the newest CountryChampionSeasons seasons, the clubs with
// most tier-1 titles and the tier-1 awards of the newest CountryAwardSeasons seasons.
func countryHistory(dbCtx *DatabaseContext, country string, overview *CountryOverview) error {
	rows, err := dbCtx.Db.Query(getCountryChampionsStmtSql, country)
	if err != nil {
		return err
	}
	all := make([]LeagueChampion, 0)
	seasons := map[int]bool{}
	for rows.Next() {
		var c CountryChampion
		var points sql.NullInt64
		if err := rows.Scan(&c.Season, &c.LeagueId, &c.LeagueName, &c.GroupNumber, &c.TeamId, &c.TeamName, &points); err != nil {
			rows.Close()
			return err
		}
		if points.Valid {
			p := int(points.Int64)
			c.Points = &p
		}
		all = append(all, LeagueChampion{Season: c.Season, TeamId: c.TeamId, TeamName: c.TeamName})
		if seasons[c.Season] || len(seasons) < CountryChampionSeasons {
			seasons[c.Season] = true
			overview.Champions = append(overview.Champions, c)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	overview.MostTitles = LeagueTitleCounts(all)
	if len(overview.MostTitles) > CountryMostTitles {
		overview.MostTitles = overview.MostTitles[:CountryMostTitles]
	}

	awards, err := dbCtx.Db.Query(getCountryAwardsStmtSql, country)
	if err != nil {
		return err
	}
	defer awards.Close()
	awardSeasons := map[int]bool{}
	for awards.Next() {
		var a CountryAward
		if err := awards.Scan(&a.Season, &a.Award, &a.LeagueId, &a.LeagueName, &a.PlayerId, &a.FirstName, &a.LastName,
			&a.BirthCountry, &a.Retired, &a.Value); err != nil {
			return err
		}
		if !awardSeasons[a.Season] && len(awardSeasons) >= CountryAwardSeasons {
			break
		}
		awardSeasons[a.Season] = true
		overview.Awards = append(overview.Awards, a)
	}
	return awards.Err()
}

func countryRecordSigning(dbCtx *DatabaseContext, country string) (*CountryRecordTransfer, error) {
	var r CountryRecordTransfer
	var seller sql.NullInt64
	err := dbCtx.Db.QueryRow(getCountryRecordSigningStmtSql, country).Scan(&r.PlayerId, &r.PlayerName, &r.Fee, &r.BuyerTeamId,
		&r.BuyerTeamName, &seller, &r.SellerTeamName, &r.OccurredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if seller.Valid {
		id := seller.Int64
		r.SellerTeamId = &id
	}
	return &r, nil
}

func countryHumanClubs(dbCtx *DatabaseContext, country string) ([]CountryHumanClub, error) {
	rows, err := dbCtx.Db.Query(getCountryHumanClubsStmtSql, country)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CountryHumanClub, 0)
	for rows.Next() {
		var c CountryHumanClub
		var position sql.NullInt64
		if err := rows.Scan(&c.TeamId, &c.TeamName, &c.LeagueId, &c.LeagueName, &c.Tier, &c.GroupNumber, &position); err != nil {
			return nil, err
		}
		if position.Valid {
			p := int(position.Int64)
			c.Position = &p
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// countryLeagueLinesSql restricts player_match_stats s to the league lines of the current season of
// each line's league country, kicked off at or before $2. It joins leagues l and countries co.
const countryLeagueLinesSql = "FROM player_match_stats s JOIN leagues l ON l.league_id = s.competition_id " +
	"JOIN countries co ON co.name = l.country " +
	"WHERE s.competition = 1 AND s.season = co.current_season AND s.kickoff <= $2 "

// countryPlayerTotalsColumnsSql adds the team and league of the latest appearance to a statLine
// grouped by player.
const countryPlayerTotalsColumnsSql = "s.player_id, " + statLineColumnsSql + ", " +
	"(array_agg(s.team_id ORDER BY s.kickoff DESC, s.match_id DESC))[1], " +
	"(array_agg(s.competition_id ORDER BY s.kickoff DESC, s.match_id DESC))[1]"

const countryPlayerTotalsAliasSql = " AS t(" + statTotalsColumnsSql + ", team_id, league_id) "

const countryPlayerSelectSql = "SELECT t.player_id, " + statsPlayerNameColumnsSql + ", t.team_id, COALESCE(tm.name, ''), " +
	"COALESCE(tm.country, ''), t.league_id, COALESCE(lg.name, ''), COALESCE(lg.tier, 0), " + statTotalsSelectSql + " "

const countryPlayerJoinsSql = statsPlayerNameJoinsSql + "LEFT JOIN teams tm ON tm.team_id = t.team_id " +
	"LEFT JOIN leagues lg ON lg.league_id = t.league_id "

// countryLeaderOrderSql is each category's filter and order. $3 is the minimum minutes (0 but for
// the rating list), $4 the row limit.
var countryLeaderOrderSql = map[string]string{
	LeadersGoals:  "WHERE t.goals > 0 AND t.minutes >= $3 ORDER BY t.goals DESC, t.player_id",
	LeadersRating: "WHERE t.rated > 0 AND t.minutes >= $3 ORDER BY t.avg_rating DESC, t.minutes DESC, t.player_id",
	LeadersMvp: "WHERE 3 * t.goals - t.yellow - 3 * t.red > 0 AND t.minutes >= $3 " +
		"ORDER BY 3 * t.goals - t.yellow - 3 * t.red DESC, t.player_id",
}

func countryLeadersStmtSql(category string) string {
	return countryPlayerSelectSql + "FROM (SELECT " + countryPlayerTotalsColumnsSql + " " + countryLeagueLinesSql +
		"AND l.country = $1 GROUP BY s.player_id)" + countryPlayerTotalsAliasSql + countryPlayerJoinsSql +
		countryLeaderOrderSql[category] + " LIMIT $4"
}

const countryMostMatchesStmtSql = "SELECT COALESCE(MAX(n), 0) FROM (SELECT s.competition_id, s.team_id, COUNT(DISTINCT s.match_id) AS n " +
	countryLeagueLinesSql + "AND l.country = $1 GROUP BY s.competition_id, s.team_id) x"

// IsCountryLeadersCategory reports whether category is one GetCountryLeaders knows.
func IsCountryLeadersCategory(category string) bool {
	_, ok := countryLeaderOrderSql[category]
	return ok
}

// GetCountryLeaders ranks the league lines of every league of the country in its current season
// (openspec/specs/country-page "Players of the year"), top CountryListLimit.
func GetCountryLeaders(dbCtx *DatabaseContext, country string, category string) ([]CountryPlayerLine, error) {
	if !IsCountryLeadersCategory(category) {
		return nil, fmt.Errorf("unknown leaders category %q", category)
	}
	out := make([]CountryPlayerLine, 0)
	err := cachedJSON(dbCtx, "country:"+country+":leaders:"+category, CountryPageCacheTTL, &out, func() error {
		cutoff := LiveBroadcastCutoff()
		minMinutes := 0
		if category == LeadersRating {
			var mostMatches int
			if err := dbCtx.Db.QueryRow(countryMostMatchesStmtSql, country, cutoff).Scan(&mostMatches); err != nil {
				return err
			}
			minMinutes = RatingLeaderMinutesPerMatch * mostMatches
		}
		rows, err := dbCtx.Db.Query(countryLeadersStmtSql(category), country, cutoff, minMinutes, CountryListLimit)
		if err != nil {
			return err
		}
		out, err = scanCountryPlayerLines(rows)
		return err
	})
	return out, err
}

// getCountryNationalsStmtSql ranks the players born in $1 still in the game by their league lines
// (see countryLeagueLinesSql): eligible when rated matches x 2 reach the most matches any team of
// the league of his latest appearance has played. $3 is the row limit.
const getCountryNationalsStmtSql = "WITH lines AS (SELECT s.* " + countryLeagueLinesSql +
	"AND s.player_id IN (SELECT player_id FROM players WHERE birth_country = $1)), " +
	"most AS (SELECT x.competition_id, MAX(x.n) AS most FROM (SELECT s.competition_id, s.team_id, COUNT(DISTINCT s.match_id) AS n " +
	countryLeagueLinesSql + "AND s.competition_id IN (SELECT DISTINCT competition_id FROM lines) " +
	"GROUP BY s.competition_id, s.team_id) x GROUP BY x.competition_id) " +
	countryPlayerSelectSql + "FROM (SELECT " + countryPlayerTotalsColumnsSql + " FROM lines s GROUP BY s.player_id)" +
	countryPlayerTotalsAliasSql + "JOIN most m ON m.competition_id = t.league_id " + countryPlayerJoinsSql +
	"WHERE t.rated > 0 AND t.rated * 2 >= m.most ORDER BY t.avg_rating DESC, t.goals DESC, t.player_id LIMIT $3"

// GetCountryNationals returns the country's best national players by this season's league
// performance, wherever they play (openspec/specs/country-page "Best national players").
func GetCountryNationals(dbCtx *DatabaseContext, country string) ([]CountryPlayerLine, error) {
	out := make([]CountryPlayerLine, 0)
	err := cachedJSON(dbCtx, "country:"+country+":nationals", CountryPageCacheTTL, &out, func() error {
		rows, err := dbCtx.Db.Query(getCountryNationalsStmtSql, country, LiveBroadcastCutoff(), CountryListLimit)
		if err != nil {
			return err
		}
		out, err = scanCountryPlayerLines(rows)
		return err
	})
	return out, err
}

func scanCountryPlayerLines(rows *sql.Rows) ([]CountryPlayerLine, error) {
	defer rows.Close()
	out := make([]CountryPlayerLine, 0)
	for rows.Next() {
		var p CountryPlayerLine
		var avg sql.NullFloat64
		dest := append([]any{&p.PlayerId, &p.FirstName, &p.LastName, &p.BirthCountry, &p.Retired, &p.TeamId, &p.TeamName,
			&p.TeamCountry, &p.LeagueId, &p.LeagueName, &p.LeagueTier}, scanStatLineDest(&p.StatLine, &avg)...)
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		finishStatLine(&p.StatLine, avg)
		p.MvpScore = 3*p.Goals - p.YellowCards - 3*p.RedCards
		out = append(out, p)
	}
	return out, rows.Err()
}

// getRecentCountryTransfersStmtSql is getRecentLeagueTransfersStmtSql with a club of the country
// $1 on either side.
var getRecentCountryTransfersStmtSql = fmt.Sprintf("SELECT pt.player_id, pt.fee, pt.kind, pt.to_team_id, bt.name, pt.from_team_id, st.name, pt.created_at "+
	"FROM player_transfers pt "+
	"JOIN teams bt ON bt.team_id = pt.to_team_id "+
	"JOIN teams st ON st.team_id = pt.from_team_id "+
	"WHERE pt.kind IN (%d, %d, %d, %d, %d, %d) "+
	"AND ((bt.country = $1 AND NOT bt.is_national_team) OR (st.country = $1 AND NOT st.is_national_team)) "+
	"AND EXISTS (SELECT 1 FROM players p WHERE p.player_id = pt.player_id) "+
	"ORDER BY pt.created_at DESC, pt.transfer_id DESC LIMIT $2",
	PLAYER_TRANSFER_LISTING, PLAYER_TRANSFER_OFFER, PLAYER_TRANSFER_FREE_AGENT, PLAYER_TRANSFER_LOAN,
	PLAYER_TRANSFER_BUY_OPTION, PLAYER_TRANSFER_PERMANENT)

// GetRecentCountryTransfers returns the newest moves with a club of the country on either side.
func GetRecentCountryTransfers(dbCtx *DatabaseContext, country string, limit int) ([]LeagueTransfer, error) {
	return queryLeagueTransfers(dbCtx, getRecentCountryTransfersStmtSql, country, limit)
}
