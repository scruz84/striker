package common

import (
	"database/sql"
	"errors"
	"sort"

	log "github.com/sirupsen/logrus"
)

// WorldCupSquadSize is how many players a national team calls up for a whole World Cup (see
// openspec/specs/world-cup "World Cup squad"): the squad is named once, when the tournament
// starts, and every lineup the side plays in it comes from the squad's fit players.
const WorldCupSquadSize = 23

// worldCupSquadKeepers is how many goalkeepers a full squad carries when the pool has them.
const worldCupSquadKeepers = 3

// worldCupSquadNotificationLink is where a World Cup call-up notification leads: the World Cup tab,
// which lists every squad.
const worldCupSquadNotificationLink = "/national-teams?tab=world-cup"

// planWorldCupSquad picks a World Cup squad from a country's fit pool (strongest first, as
// GetPlayersByBirthCountry orders it): the XI a Director would field (see planNationalCallUp), then
// the best XI of everyone left, so every position has cover, then players up to WorldCupSquadSize -
// the best remaining goalkeeper while the squad has fewer than worldCupSquadKeepers, otherwise the
// strongest remaining player. A pool of WorldCupSquadSize or fewer is called up whole. Pure.
func planWorldCupSquad(fit []*Player) []*Player {
	if len(fit) <= WorldCupSquadSize {
		return append([]*Player(nil), fit...)
	}

	chosen := make(map[int64]bool, WorldCupSquadSize)
	squad := make([]*Player, 0, WorldCupSquadSize)
	byId := make(map[int64]*Player, len(fit))
	for _, p := range fit {
		byId[p.Id] = p
	}
	add := func(p *Player) {
		chosen[p.Id] = true
		squad = append(squad, p)
	}

	for xi := 0; xi < 2; xi++ {
		rest := playersWithout(fit, chosen)
		if len(rest) == 0 {
			break
		}
		_, lineup := SelectBestFormationAndLineup(rest, AiLevelDirector, nil)
		for _, position := range orderedLineupPositions(lineup) {
			if p, ok := byId[position.PlayerId]; ok && !chosen[p.Id] && len(squad) < WorldCupSquadSize {
				add(p)
			}
		}
	}

	for len(squad) < WorldCupSquadSize {
		rest := playersWithout(fit, chosen)
		if len(rest) == 0 {
			break
		}
		pick := rest[0]
		if countKeepers(squad) < worldCupSquadKeepers {
			if keeper := bestKeeper(rest); keeper != nil {
				pick = keeper
			}
		}
		add(pick)
	}
	return squad
}

// isKeeper reports whether p is a goalkeeper by trade: the position he rates best at.
func isKeeper(p *Player) bool {
	return BestCorePosition(*p) == GOALKEEPER
}

func countKeepers(players []*Player) int {
	n := 0
	for _, p := range players {
		if isKeeper(p) {
			n++
		}
	}
	return n
}

// bestKeeper is the goalkeeper by trade in players with the highest goalkeeping, or nil if there is
// none.
func bestKeeper(players []*Player) *Player {
	var best *Player
	for _, p := range players {
		if isKeeper(p) && (best == nil || p.GoalKeeper > best.GoalKeeper) {
			best = p
		}
	}
	return best
}

// fitPlayers drops every currently injured player from players (see GetInjuredPlayerIds), keeping
// the order. A club suspension does not bar a player from his national team.
func fitPlayers(dbCtx *DatabaseContext, players []*Player) ([]*Player, error) {
	ids := make([]int64, len(players))
	for i, p := range players {
		ids[i] = p.Id
	}
	injured, err := GetInjuredPlayerIds(dbCtx, ids)
	if err != nil {
		return nil, err
	}
	fit := make([]*Player, 0, len(players))
	for _, p := range players {
		if !injured[p.Id] {
			fit = append(fit, p)
		}
	}
	return fit, nil
}

const getActiveWorldCupIdForTeamStmtSql = "SELECT wc.world_cup_id FROM world_cups wc " +
	"JOIN world_cup_groups g ON g.world_cup_id = wc.world_cup_id " +
	"JOIN world_cup_group_teams gt ON gt.group_id = g.group_id " +
	"WHERE gt.team_id = $1 AND wc.completed = false " +
	"ORDER BY wc.world_cup_id DESC LIMIT 1"

// GetActiveWorldCupIdForTeam returns the running World Cup national team teamId entered, if any -
// while it runs, every lineup the side gets is picked from that World Cup's squad (see
// selectNationalLineup).
func GetActiveWorldCupIdForTeam(dbCtx *DatabaseContext, teamId int64) (int64, bool, error) {
	var worldCupId int64
	err := dbCtx.Db.QueryRow(getActiveWorldCupIdForTeamStmtSql, teamId).Scan(&worldCupId)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return worldCupId, true, nil
}

const getWorldCupSquadPlayerIdsStmtSql = "SELECT player_id FROM world_cup_squads WHERE world_cup_id = $1 AND team_id = $2 ORDER BY player_id"
const countWorldCupSquadStmtSql = "SELECT COUNT(*) FROM world_cup_squads WHERE world_cup_id = $1 AND team_id = $2"
const insertWorldCupSquadPlayerStmtSql = "INSERT INTO world_cup_squads (world_cup_id, team_id, player_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING"

// GetWorldCupSquadPlayerIds lists teamId's squad for worldCupId - empty if it has none.
func GetWorldCupSquadPlayerIds(dbCtx *DatabaseContext, worldCupId int64, teamId int64) ([]int64, error) {
	rows, err := dbCtx.Db.Query(getWorldCupSquadPlayerIdsStmtSql, worldCupId, teamId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]int64, 0, WorldCupSquadSize)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// CallUpWorldCupSquad names teamId's (country's) squad for worldCupId from its current fit pool
// (see planWorldCupSquad), unless it already has one, and, when notify is set, tells each called-up
// player's club - once, for the whole tournament. Called for every entrant when a World Cup starts
// (engine.startWorldCupGroup, notify set) and on first use for a World Cup started before squads
// existed (EnsureWorldCupSquad, notify unset: the tournament is already under way).
//
// Safe under concurrent callers (several engine replicas): the insert runs in a transaction holding
// a per-team advisory lock that re-checks the squad is still empty, so a squad is only ever saved,
// and notified, once.
func CallUpWorldCupSquad(dbCtx *DatabaseContext, worldCupId int64, teamId int64, country string, notify bool) error {
	pool, err := GetPlayersByBirthCountry(dbCtx, country)
	if err != nil {
		return err
	}
	fit, err := fitPlayers(dbCtx, pool)
	if err != nil {
		return err
	}
	squad := planWorldCupSquad(fit)

	saved, err := saveWorldCupSquad(dbCtx, worldCupId, teamId, squad)
	if err != nil || !saved {
		return err
	}
	if notify {
		notifyWorldCupSquad(dbCtx, squad, country)
	}
	return nil
}

// saveWorldCupSquad stores squad as teamId's squad for worldCupId, reporting false (and storing
// nothing) when the team already has one.
func saveWorldCupSquad(dbCtx *DatabaseContext, worldCupId int64, teamId int64, squad []*Player) (bool, error) {
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("SELECT pg_advisory_xact_lock($1)", NamespacedLockKey(LockNamespaceWorldCupSquad, teamId)); err != nil {
		return false, err
	}
	var existing int
	if err := tx.QueryRow(countWorldCupSquadStmtSql, worldCupId, teamId).Scan(&existing); err != nil {
		return false, err
	}
	if existing > 0 {
		return false, nil
	}
	for _, p := range squad {
		if _, err := tx.Exec(insertWorldCupSquadPlayerStmtSql, worldCupId, teamId, p.Id); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

// EnsureWorldCupSquad returns teamId's squad for worldCupId, calling it up first (without
// notifications) when it has none - the case of a World Cup started before squads existed.
func EnsureWorldCupSquad(dbCtx *DatabaseContext, worldCupId int64, teamId int64, country string) ([]int64, error) {
	ids, err := GetWorldCupSquadPlayerIds(dbCtx, worldCupId, teamId)
	if err != nil || len(ids) > 0 {
		return ids, err
	}
	if err := CallUpWorldCupSquad(dbCtx, worldCupId, teamId, country, false); err != nil {
		return nil, err
	}
	return GetWorldCupSquadPlayerIds(dbCtx, worldCupId, teamId)
}

// worldCupSquadFitPool is the pool a national side's World Cup lineup is picked from: its squad
// for worldCupId (see EnsureWorldCupSquad) minus whoever is injured now, strongest first.
func worldCupSquadFitPool(dbCtx *DatabaseContext, worldCupId int64, teamId int64, country string) ([]*Player, error) {
	ids, err := EnsureWorldCupSquad(dbCtx, worldCupId, teamId, country)
	if err != nil {
		return nil, err
	}
	players, err := GetPlayersByIds(dbCtx, ids)
	if err != nil {
		return nil, err
	}
	sortStrongestFirst(*players)
	return fitPlayers(dbCtx, *players)
}

// sortStrongestFirst orders players the way GetPlayersByBirthCountry does (by the sum of their
// skills, best first), breaking ties by id so the order never depends on how the rows came back.
func sortStrongestFirst(players []*Player) {
	sum := func(p *Player) int {
		return p.GoalKeeper + p.Defense + p.Lateral + p.Pass + p.Midfield + p.Dribbling + p.Shot
	}
	sort.SliceStable(players, func(i, j int) bool {
		si, sj := sum(players[i]), sum(players[j])
		if si != sj {
			return si > sj
		}
		return players[i].Id < players[j].Id
	})
}

// notifyWorldCupSquad tells each called-up player's club that he is in country's World Cup squad,
// linking to the World Cup tab - best-effort, like every other notification.
func notifyWorldCupSquad(dbCtx *DatabaseContext, squad []*Player, country string) {
	teamName := nationalTeamName(country)
	for _, player := range squad {
		playerName := player.FirstName + " " + player.LastName
		msg := NotificationMessage{
			Text:   playerName + " was called up to " + teamName + " for the World Cup",
			Key:    "notifications.messages.worldCupCalledUp",
			Params: map[string]any{"player": playerName, "team": teamName},
		}
		if err := NotifyTeamOwnerWithLink(dbCtx, player.TeamId, NOTIFICATION_CALL_UP, msg, worldCupSquadNotificationLink); err != nil {
			log.Errorf("error notifying team %d of World Cup call-up for player %d: %s", player.TeamId, player.Id, err)
		}
	}
}

// WorldCupSquadPlayer is one called-up player as the World Cup tab lists him.
type WorldCupSquadPlayer struct {
	PlayerId     int64  `json:"playerId"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	BestPosition int    `json:"bestPosition"`
	ClubTeamId   int64  `json:"clubTeamId"`
	ClubName     string `json:"clubName"`
	Injured      bool   `json:"injured"`
	MyPlayer     bool   `json:"myPlayer"`
}

// WorldCupSquad is one national team's squad for a World Cup.
type WorldCupSquad struct {
	TeamId   int64                 `json:"teamId"`
	TeamName string                `json:"teamName"`
	Players  []WorldCupSquadPlayer `json:"players"`
}

const getWorldCupSquadsStmtSql = "SELECT s.team_id, nt.name, p.player_id, p.first_name, p.last_name, " +
	"p.goal_keeper, p.defense, p.\"lateral\", p.pass, p.midfield, p.dribbling, p.shot, " +
	"COALESCE(p.team_id, 0), COALESCE(club.name, ''), " +
	"EXISTS (SELECT 1 FROM player_unavailability u WHERE u.player_id = p.player_id AND u.matches_remaining > 0 AND u.reason = $2) " +
	"FROM world_cup_squads s " +
	"JOIN teams nt ON nt.team_id = s.team_id " +
	"JOIN players p ON p.player_id = s.player_id " +
	"LEFT JOIN teams club ON club.team_id = p.team_id " +
	"WHERE s.world_cup_id = $1"

// GetWorldCupSquads lists every squad of worldCupId, teams by name, each squad by position
// (goalkeepers, defenders, midfielders, forwards) and then surname. myClubTeamId, when not 0, marks
// that club's players. Empty for a World Cup whose squads were never called up.
func GetWorldCupSquads(dbCtx *DatabaseContext, worldCupId int64, myClubTeamId int64) ([]WorldCupSquad, error) {
	rows, err := dbCtx.Db.Query(getWorldCupSquadsStmtSql, worldCupId, UNAVAILABLE_INJURY)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byTeam := make(map[int64]*WorldCupSquad)
	for rows.Next() {
		var teamId int64
		var teamName string
		var p Player
		var sp WorldCupSquadPlayer
		if err := rows.Scan(&teamId, &teamName, &sp.PlayerId, &sp.FirstName, &sp.LastName,
			&p.GoalKeeper, &p.Defense, &p.Lateral, &p.Pass, &p.Midfield, &p.Dribbling, &p.Shot,
			&sp.ClubTeamId, &sp.ClubName, &sp.Injured); err != nil {
			return nil, err
		}
		sp.BestPosition = BestCorePosition(p)
		sp.MyPlayer = myClubTeamId != 0 && sp.ClubTeamId == myClubTeamId
		squad, ok := byTeam[teamId]
		if !ok {
			squad = &WorldCupSquad{TeamId: teamId, TeamName: teamName, Players: make([]WorldCupSquadPlayer, 0, WorldCupSquadSize)}
			byTeam[teamId] = squad
		}
		squad.Players = append(squad.Players, sp)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	squads := make([]WorldCupSquad, 0, len(byTeam))
	for _, squad := range byTeam {
		sortWorldCupSquadPlayers(squad.Players)
		squads = append(squads, *squad)
	}
	sort.Slice(squads, func(i, j int) bool {
		if squads[i].TeamName != squads[j].TeamName {
			return squads[i].TeamName < squads[j].TeamName
		}
		return squads[i].TeamId < squads[j].TeamId
	})
	return squads, nil
}

// sortWorldCupSquadPlayers orders a squad by position (GOALKEEPER, DEFENSE, MIDFIELD, STRIKER are
// increasing constants), then surname, first name and id.
func sortWorldCupSquadPlayers(players []WorldCupSquadPlayer) {
	sort.Slice(players, func(i, j int) bool {
		a, b := players[i], players[j]
		if a.BestPosition != b.BestPosition {
			return a.BestPosition < b.BestPosition
		}
		if a.LastName != b.LastName {
			return a.LastName < b.LastName
		}
		if a.FirstName != b.FirstName {
			return a.FirstName < b.FirstName
		}
		return a.PlayerId < b.PlayerId
	})
}
