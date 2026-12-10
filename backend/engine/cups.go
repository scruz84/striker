package engine

import (
	"context"
	"fmt"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
	"math/rand"
	"sort"
	"sync"
	"time"
)

// CupTier is the league tier a cup draws its entrants from (1 = top division).
const CupTier = 1

// WorldCupCycleCadence is how often, in real time, StartWorldCupIfDue claims a new international
// cycle (season.international_cup_season); a World Cup starts every WorldCupFrequencySeasons
// cycles. Regional club cups no longer follow this clock - see StartRegionalCupsIfDue.
const WorldCupCycleCadence = common.InternationalCupCycle

// StartWorldCupIfDue claims the next international cycle once WorldCupCycleCadence has passed
// since the last one (see common.ClaimInternationalCupSeason, a single atomic statement so only
// one replica claims it) and starts a World Cup when that cycle is due one (see
// StartWorldCupForNewSeason). The job polling it (see StartInternationalCupScheduler) ticks daily.
func StartWorldCupIfDue(dbCtx *common.DatabaseContext) {
	cycle, claimed, err := common.ClaimInternationalCupSeason(dbCtx, WorldCupCycleCadence)
	if err != nil {
		log.Errorf("error claiming the next international cycle: %s", err)
		return
	}
	if !claimed {
		// Not due yet, or another replica claimed this cycle at the same instant.
		return
	}
	StartWorldCupForNewSeason(dbCtx, cycle)
}

// StartCupsForNewSeason starts every country's domestic cups (its national cup and any division
// cups, see startCupForCountry) and draws their first rounds. Used for the
// every-country-at-once case (a freshly initialized world - see handlers.InitializeGame); a
// single country's own rollover calls StartCupForCountry directly instead (see
// advanceCountrySeasonIfComplete).
func StartCupsForNewSeason(dbCtx *common.DatabaseContext, season int) {
	leagues, err := common.GetLeaguesWithTier(dbCtx)
	if err != nil {
		log.Errorf("error listing leagues to start season cups: %s", err)
		return
	}

	countries := make(map[string]bool)
	for _, league := range leagues {
		if league.Tier == CupTier {
			countries[league.Country] = true
		}
	}

	for country := range countries {
		if err := startCupForCountry(dbCtx, country, season); err != nil {
			log.Errorf("error starting cup for %s season %d: %s", country, season, err)
		}
	}
}

// StartCupForCountry starts this season's cup for exactly one country - used when a country is
// activated mid-season (see handlers.AdminAddCountryHandler), where calling
// StartCupsForNewSeason again would duplicate every other country's already-started cup (cups
// has no unique constraint on (country, season) to stop that).
func StartCupForCountry(dbCtx *common.DatabaseContext, country string, season int) error {
	return startCupForCountry(dbCtx, country, season)
}

// classificationPointsForSeeding fetches each of teamIds' current league classification points,
// for BuildFirstRoundPairings/BuildNextRoundPairings to use as their "which entrant(s) get the
// bye" tiebreak - a real tournament hands a walkover to its higher seeds rather than drawing one
// at random. common.GetTeamClassificationPoints already maps a team with no classification row
// (a national team, in a World Cup knockout bracket - see startWorldCupKnockout) to 0 rather than
// an error, so this never needs to special-case that itself; a cup whose every entrant is a
// national team (the normal case there) just ends up with an all-zero map, which
// splitByeCandidates/pairSequentially already treat the same as no seeding data at all.
func classificationPointsForSeeding(dbCtx *common.DatabaseContext, teamIds []int64) map[int64]int {
	points := make(map[int64]int, len(teamIds))
	for _, teamId := range teamIds {
		p, err := common.GetTeamClassificationPoints(dbCtx, teamId)
		if err != nil {
			log.Errorf("error reading classification points for team %d, seeding without it: %s", teamId, err)
			continue
		}
		points[teamId] = p
	}
	return points
}

// InternationalCupTier is the league tier whose top two represent a country in its region's
// international cup (issue #64, see StartRegionalCupsIfDue) - same tier the domestic cup draws its
// entrants from.
const InternationalCupTier = CupTier

// internationalCupNames gives each region's cup a name distinct from any country's domestic
// "Cup" - falls back to a generic name for a region with no dedicated one.
var internationalCupNames = map[string]string{
	"europe":   "European Cup",
	"americas": "Copa America",
	"asia":     "Asian Cup",
	"africa":   "African Cup",
}

func internationalCupName(region string) string {
	if name, ok := internationalCupNames[region]; ok {
		return name
	}
	return "International Cup"
}

// MinRegionalCupCountries is how many countries of a region must have a new champion for an
// edition of its cup to start.
const MinRegionalCupCountries = 2

// RegionalCupMaxUnusedChampions: once one country of a region has this many champions that have
// not played the cup, the region stops waiting for its slower countries (see regionalCupEntrants).
const RegionalCupMaxUnusedChampions = 2

// regionalCupEntrants decides, from one region's country states (see
// common.GetRegionalCupCountryStates), whether a new edition of its cup is due and returns its
// entrants - every fresh country, with its latest champion (and runner-up, see regionalCupTeams) -
// or nil when it is not due. An edition is due once at least MinRegionalCupCountries countries are
// fresh and either every country of the region is, or one has RegionalCupMaxUnusedChampions unused
// champions: a slow (weekly schedule, just activated or stuck) country never holds the others back
// by more than one season of the fastest one. Pure, so the rule is unit-tested without a database.
func regionalCupEntrants(states []common.RegionalCupCountryState) []common.RegionalCupCountryState {
	fresh := make([]common.RegionalCupCountryState, 0, len(states))
	overdue := false
	for _, s := range states {
		if !s.Fresh() {
			continue
		}
		fresh = append(fresh, s)
		if s.UnusedChampions >= RegionalCupMaxUnusedChampions {
			overdue = true
		}
	}
	if len(fresh) < MinRegionalCupCountries {
		return nil
	}
	if len(fresh) < len(states) && !overdue {
		return nil
	}
	return fresh
}

// RegionalCupEntrantsPerCountry is how many teams a fresh country sends to its region's cup: the
// champion and the runner-up of its latest tier-1 season (see regionalCupTeams).
const RegionalCupEntrantsPerCountry = 2

// regionalCupTeams expands the fresh countries regionalCupEntrants picked into the teams they send:
// each one's latest tier-1 champion and, up to RegionalCupEntrantsPerCountry, that season's
// runner-up when one is recorded (a country without one enters with its champion alone).
func regionalCupTeams(entrants []common.RegionalCupCountryState) []common.RegionalCupEntrant {
	teams := make([]common.RegionalCupEntrant, 0, len(entrants)*RegionalCupEntrantsPerCountry)
	for _, e := range entrants {
		teams = append(teams, common.RegionalCupEntrant{Country: e.Country, Season: e.ChampionSeason, TeamId: e.ChampionTeamId, FinalPosition: 1})
		if e.RunnerUpTeamId != 0 {
			teams = append(teams, common.RegionalCupEntrant{Country: e.Country, Season: e.ChampionSeason, TeamId: e.RunnerUpTeamId, FinalPosition: 2})
		}
	}
	return teams
}

// regionalCupWildcards fills teams (the guaranteed entrants, see regionalCupTeams) up towards the
// next power of two with wildcards taken from candidates, so fewer teams skip round 1 for a bye
// (openspec/specs/international-cup "Regional cup wildcards"). Only a country's 3rd place
// (common.RegionalCupWildcardPosition) can be a wildcard, and a country sends one at most, so the
// candidates are ranked by points alone (current league points, see
// classificationPointsForSeeding), ties in random order. With fewer candidates than places it
// returns all of them and the draw gives the byes that remain. Pure, so it is unit-tested without a
// database.
func regionalCupWildcards(teams, candidates []common.RegionalCupEntrant, points map[int64]int, r *rand.Rand) []common.RegionalCupEntrant {
	need := smallestPowerOfTwoAtLeast(len(teams)) - len(teams)
	if need <= 0 || len(candidates) == 0 {
		return nil
	}
	entered := make(map[int64]bool, len(teams))
	sent := make(map[string]bool, len(teams))
	for _, t := range teams {
		entered[t.TeamId] = true
	}
	pool := make([]common.RegionalCupEntrant, 0, len(candidates))
	for _, c := range candidates {
		if c.FinalPosition == common.RegionalCupWildcardPosition && !entered[c.TeamId] {
			pool = append(pool, c)
		}
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	sort.SliceStable(pool, func(i, j int) bool { return points[pool[i].TeamId] > points[pool[j].TeamId] })
	wildcards := make([]common.RegionalCupEntrant, 0, need)
	for _, c := range pool {
		if len(wildcards) == need {
			break
		}
		if !sent[c.Country] {
			sent[c.Country] = true
			wildcards = append(wildcards, c)
		}
	}
	return wildcards
}

// StartRegionalCupsIfDue starts a new edition of every region's international club cup that is
// due (see regionalCupEntrants and openspec/specs/international-cup). Runs every few minutes (see
// StartRegionalCupScheduler) under one global advisory lock taken without waiting: a replica that
// loses it skips the tick, and the winner re-reads every region's state inside the lock, so each
// edition is created once however many replicas tick together.
func StartRegionalCupsIfDue(dbCtx *common.DatabaseContext) {
	startRegionalCups(dbCtx, func() (map[string][]string, error) {
		countries, err := common.GetActiveCountries(dbCtx)
		if err != nil {
			return nil, err
		}
		byRegion := make(map[string][]string)
		for _, country := range countries {
			region := common.RegionForCountry(country)
			byRegion[region] = append(byRegion[region], country)
		}
		return byRegion, nil
	})
}

// startRegionalCups is StartRegionalCupsIfDue with the region-to-countries grouping injected, so
// tests can run it against regions of their own. regions is called inside the lock.
func startRegionalCups(dbCtx *common.DatabaseContext, regions func() (map[string][]string, error)) {
	key := common.NamespacedLockKey(common.LockNamespaceRegionalCupStart, 0)
	if _, err := common.TryWithSessionAdvisoryLock(dbCtx, key, func() error {
		byRegion, err := regions()
		if err != nil {
			return err
		}
		for region, regionCountries := range byRegion {
			if err := startRegionalCupIfDue(dbCtx, region, regionCountries); err != nil {
				log.Errorf("error starting the %s international cup: %s", region, err)
			}
		}
		return nil
	}); err != nil {
		log.Errorf("error checking regional international cups: %s", err)
	}
}

// startRegionalCupIfDue starts region's next edition from its countries when one is due. The
// caller holds the regional cup start lock.
func startRegionalCupIfDue(dbCtx *common.DatabaseContext, region string, countries []string) error {
	active, err := common.HasActiveRegionalCup(dbCtx, region)
	if err != nil || active {
		return err
	}
	states, err := common.GetRegionalCupCountryStates(dbCtx, InternationalCupTier, countries)
	if err != nil {
		return err
	}
	entrants := regionalCupEntrants(states)
	if entrants == nil {
		return nil
	}

	teams := regionalCupTeams(entrants)
	now := time.Now()
	r := rand.New(rand.NewSource(now.UnixNano()))

	// Fill the field up to a power of two with wildcards so nobody gets a bye (see
	// regionalCupWildcards). The candidates are only read, and ranked, when the field needs them.
	var candidates []common.RegionalCupEntrant
	if smallestPowerOfTwoAtLeast(len(teams)) != len(teams) {
		countries := make([]string, len(entrants))
		for i, e := range entrants {
			countries[i] = e.Country
		}
		if candidates, err = common.GetRegionalCupWildcardCandidates(dbCtx, InternationalCupTier, countries); err != nil {
			return err
		}
	}
	teamIds := make([]int64, 0, len(teams)+len(candidates))
	for _, e := range teams {
		teamIds = append(teamIds, e.TeamId)
	}
	for _, e := range candidates {
		teamIds = append(teamIds, e.TeamId)
	}
	points := classificationPointsForSeeding(dbCtx, teamIds)
	guaranteed := len(teams)
	teams = append(teams, regionalCupWildcards(teams, candidates, points, r)...)
	teamCountry := make(map[int64]string, len(teams))
	for _, e := range teams {
		teamCountry[e.TeamId] = e.Country
	}

	regionalCup := &common.Cup{Region: region}
	pairs := regionalCupFirstRound(teams, points, r)
	ties := make([]common.RegionalCupTieSeed, 0, len(pairs))
	for _, pair := range pairs {
		// A bye is always the second side (see regionalCupFirstRound).
		ties = append(ties, common.RegionalCupTieSeed{
			HomeTeamId: pair[0],
			AwayTeamId: asTeamIdPtr(pair[1]),
			MatchDate:  cupTieKickoff(regionalCup, teamCountry[pair[0]], now),
		})
	}

	cupId, edition, err := common.CreateRegionalCup(dbCtx, region, internationalCupName(region), teams, ties)
	if err != nil {
		return err
	}
	log.Infof("%s edition %d (cup %d) started with %d teams (%d wildcards) from %d countries", internationalCupName(region), edition, cupId, len(teams), len(teams)-guaranteed, len(entrants))
	notifyRegionalCupEntrants(dbCtx, region, cupId, edition, teams, pairs)
	return nil
}

// regionalCupEntryMessage is the notification a regional cup entrant's owner gets when its edition
// starts: it says the team is in (as a wildcard when it is one), and who it plays in round 1 - or
// that it has a bye. opponent is "" for a bye. Pure, so the four wordings are unit-tested.
func regionalCupEntryMessage(team string, edition int, wildcard bool, opponent string) common.NotificationMessage {
	params := map[string]any{"team": team, "edition": edition}
	var text, key string
	switch {
	case wildcard && opponent == "":
		text = fmt.Sprintf("%s got a wildcard for international cup edition %d and has a bye in round 1.", team, edition)
		key = "notifications.messages.regionalCupWildcardBye"
	case wildcard:
		text = fmt.Sprintf("%s got a wildcard for international cup edition %d and plays %s in round 1.", team, edition, opponent)
		key = "notifications.messages.regionalCupWildcard"
	case opponent == "":
		text = fmt.Sprintf("%s qualified for international cup edition %d and has a bye in round 1.", team, edition)
		key = "notifications.messages.regionalCupQualifiedBye"
	default:
		text = fmt.Sprintf("%s qualified for international cup edition %d and plays %s in round 1.", team, edition, opponent)
		key = "notifications.messages.regionalCupQualified"
	}
	if opponent != "" {
		params["opponent"] = opponent
	}
	return common.NotificationMessage{Text: text, Key: key, Params: params}
}

// notifyRegionalCupEntrants tells the owner of every entrant of a freshly created edition that its
// team is in, linking to that edition's page. Best-effort and run once, by the replica that created
// the edition under the regional cup start lock: a CPU team has no owner and gets nothing, and a
// failure is only logged - the edition already exists.
func notifyRegionalCupEntrants(dbCtx *common.DatabaseContext, region string, cupId int64, edition int, teams []common.RegionalCupEntrant, pairs [][2]int64) {
	opponent := make(map[int64]int64, len(pairs)*2)
	for _, pair := range pairs {
		opponent[pair[0]] = pair[1]
		if pair[1] != ByeTeamId {
			opponent[pair[1]] = pair[0]
		}
	}
	names := make(map[int64]string, len(teams))
	teamName := func(teamId int64) string {
		if name, ok := names[teamId]; ok {
			return name
		}
		team, err := common.GetTeamById(teamId, dbCtx)
		if err != nil {
			log.Errorf("error getting team %d for its international cup notification: %s", teamId, err)
			return ""
		}
		names[teamId] = team.TeamName
		return team.TeamName
	}
	link := fmt.Sprintf("/international-cup?region=%s&cup=%d", region, cupId)
	for _, e := range teams {
		name := teamName(e.TeamId)
		if name == "" {
			continue
		}
		rival := ""
		if opponentId := opponent[e.TeamId]; opponentId != ByeTeamId {
			if rival = teamName(opponentId); rival == "" {
				continue
			}
		}
		msg := regionalCupEntryMessage(name, edition, e.FinalPosition >= common.RegionalCupWildcardPosition, rival)
		if err := common.NotifyTeamOwnerWithLink(dbCtx, e.TeamId, common.NOTIFICATION_CUP, msg, link); err != nil {
			log.Errorf("error notifying team %d of international cup %d: %s", e.TeamId, cupId, err)
		}
	}
}

// cupRoundGap is how far ahead of "now" a World Cup knockout round's ties are scheduled - for a
// fresh bracket's first round and for each next round AdvanceCups generates once the previous one
// resolves. A round only counts as "resolved" once every tie is simulated and out of its live
// broadcast (see IsCupRoundResolved), so a full day comfortably clears that window and spreads
// rounds across different days rather than back-to-back (issue #55). Domestic and regional cup
// ties kick off at a fixed local time instead - see cupTieKickoff.
const cupRoundGap = 24 * time.Hour

// cupMinimumLead is the least notice a domestic or regional cup tie gets: it kicks off at the
// first local cup kick-off time (see common.NationalCupKickoffHour and
// common.InternationalCupKickoffHour) at least this far after its round is created. Twelve hours
// leaves owners time to set a lineup while keeping one round a day: the next round is created
// about two hours after the previous one's kick-off (its live broadcast, see IsCupRoundResolved),
// so it lands on the following day's slot.
const cupMinimumLead = 12 * time.Hour

// worldCupRegion is the cups.region of a World Cup's knockout bracket (see startWorldCupKnockout).
const worldCupRegion = "world"

// cupTieKickoff dates one real tie of cup: a domestic cup (Country set) at 17:00 in that country,
// a regional cup at 20:45 in homeCountry (the home side's country), each the first such local
// time at least cupMinimumLead after now. A World Cup knockout tie keeps cupRoundGap.
func cupTieKickoff(cup *common.Cup, homeCountry string, now time.Time) time.Time {
	switch {
	case cup.Country != "":
		return common.NextLocalKickoffAfter(cup.Country, common.NationalCupKickoffHour, common.NationalCupKickoffMinute, now.Add(cupMinimumLead))
	case cup.Region != "" && cup.Region != worldCupRegion:
		return common.NextLocalKickoffAfter(homeCountry, common.InternationalCupKickoffHour, common.InternationalCupKickoffMinute, now.Add(cupMinimumLead))
	default:
		return now.Add(cupRoundGap)
	}
}

// createRoundTies persists one round's pairings as cup_ties. A pairing with a bye (one side is
// ByeTeamId) is recorded as already resolved, with no match_date - see common.CreateCupTie; a
// real tie is dated by cupTieKickoff. For a real tie, any side that turns out to be a national
// team (true only for a World Cup's knockout bracket - see engine.startWorldCupKnockout)
// immediately gets its lineup auto-selected, the same way SetNationalTeamLineup does for a weekly
// friendly - a national team has no manager to set one otherwise, and this covers every round a
// World Cup's knockout stage generates, not just its first.
func createRoundTies(dbCtx *common.DatabaseContext, cupId int64, round int, pairs [][2]int64) error {
	cup, err := common.GetCup(dbCtx, cupId)
	if err != nil {
		return err
	}
	now := time.Now()
	// A national or division cup planned this round on its league calendar (see
	// planCupRoundKickoffs); the plan holds unless it no longer leaves cupMinimumLead.
	var planned *time.Time
	if cup.IsDomesticCup() {
		if planned, err = common.GetCupRoundKickoff(dbCtx, cupId, round); err != nil {
			return err
		}
		if planned != nil && planned.Before(now.Add(cupMinimumLead)) {
			planned = nil
		}
	}
	for i, pair := range pairs {
		home, away := asTeamIdPtr(pair[0]), asTeamIdPtr(pair[1])
		var scheduledAt *time.Time
		if home != nil && away != nil {
			homeCountry := ""
			if cup.Region != "" && cup.Region != worldCupRegion {
				if homeCountry, err = common.GetTeamCountry(dbCtx, *home); err != nil {
					return err
				}
			}
			matchDate := cupTieKickoff(cup, homeCountry, now)
			if planned != nil {
				matchDate = *planned
			}
			scheduledAt = &matchDate
		}
		tieId, err := common.CreateCupTie(dbCtx, cupId, round, i+1, home, away, scheduledAt)
		if err != nil {
			return err
		}
		if home != nil && away != nil {
			setNationalTeamLineupForTieIfNeeded(dbCtx, tieId, *home)
			setNationalTeamLineupForTieIfNeeded(dbCtx, tieId, *away)
		}
	}
	return nil
}

// setNationalTeamLineupForTieIfNeeded is createRoundTies' per-side hook: a no-op for every club
// team (the overwhelming majority of cup ties), and otherwise sets teamId's lineup for tieId via
// common.SetNationalTeamCupTieLineup.
func setNationalTeamLineupForTieIfNeeded(dbCtx *common.DatabaseContext, tieId int64, teamId int64) {
	country, isNationalTeam, err := common.GetNationalTeamCountry(dbCtx, teamId)
	if err != nil {
		log.Errorf("error checking whether team %d is a national team for tie %d: %s", teamId, tieId, err)
		return
	}
	if !isNationalTeam {
		return
	}
	if err := common.SetNationalTeamCupTieLineup(dbCtx, tieId, teamId, country); err != nil {
		log.Errorf("error setting national-team lineup for team %d tie %d: %s", teamId, tieId, err)
	}
}

func asTeamIdPtr(teamId int64) *int64 {
	if teamId == ByeTeamId {
		return nil
	}
	return &teamId
}

// AdvanceCups checks every active cup: if its current round is fully resolved (played, or
// byes), it either generates the next round's ties or, if that was the final, crowns the
// champion and marks the cup complete.
func AdvanceCups(dbCtx *common.DatabaseContext) {
	cups, err := common.GetActiveCups(dbCtx)
	if err != nil {
		log.Errorf("error listing active cups: %s", err)
		return
	}

	for _, cup := range cups {
		if err := advanceCup(dbCtx, cup); err != nil {
			log.Errorf("error advancing cup %d: %s", cup.CupId, err)
		}
	}
}

// advanceCup checks whether cupId's current round is fully resolved and, if so, either completes
// the cup (a single winner left) or creates the next round's ties - a multi-step check-then-act
// with no transaction of its own, since its steps (GetCupRoundWinners, SetCupCompleted,
// createRoundTies, ...) each run their own separate statements against dbCtx.Db. Two --engine
// replicas (a real, supported deployment shape - see docker-compose.yml) both running CupJob's
// per-minute tick could otherwise both see the round resolved and both create a duplicate round
// (or both complete the cup and double-award/double-notify its champion) before either one's
// writes are visible to the other. Guarded by a non-blocking, session-level advisory lock on a
// dedicated connection (same shape common.EnsureSchema's cross-process migration lock uses,
// pg_try_ rather than blocking since a losing replica should just skip this tick, not wait) held
// for the whole function body - unlike the single-transaction pg_try_advisory_xact_lock pattern
// used elsewhere (see generateMatchesForOneLeague, common.SetDefaultLineup), this critical
// section spans several independent statements/implicit transactions, so the lock needs to
// outlive any one of them. Keyed on cupId alone, the same shared single-int-key convention
// common.SetDefaultLineup (teamId) and generateMatchesForOneLeague (leagueId) already use.
func advanceCup(dbCtx *common.DatabaseContext, cup common.Cup) error {
	cupId := cup.CupId
	ctx := context.Background()
	conn, err := dbCtx.Db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	var acquired bool
	if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", cupId).Scan(&acquired); err != nil {
		return err
	}
	if !acquired {
		// Another replica is already advancing this cup this tick - whatever it leaves behind,
		// the next tick picks up correctly.
		return nil
	}
	defer func() {
		if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_unlock($1)", cupId); err != nil {
			log.Errorf("error releasing cup advance lock for cup %d: %s", cupId, err)
		}
	}()

	round, err := common.GetMaxCupRound(dbCtx, cupId)
	if err != nil || round == 0 {
		return err
	}

	resolved, err := common.IsCupRoundResolved(dbCtx, cupId, round)
	if err != nil || !resolved {
		return err
	}

	winners, err := common.GetCupRoundWinners(dbCtx, cupId, round)
	if err != nil {
		return err
	}

	if len(winners) == 1 {
		log.Infof("cup %d complete, champion is team %d", cupId, winners[0])
		if err := common.SetCupCompleted(dbCtx, cupId, winners[0]); err != nil {
			return err
		}
		awardCupChampionBonus(dbCtx, cup, winners[0])
		recordCupTitle(dbCtx, cup, winners[0])
		if team, err := common.GetTeamById(winners[0], dbCtx); err == nil {
			msg := common.NotificationMessage{
				Text:   team.TeamName + " won the cup!",
				Key:    "notifications.messages.cupChampion",
				Params: map[string]any{"team": team.TeamName},
			}
			if cup.IsDivisionCup() {
				msg.Text = team.TeamName + " won the division cup!"
				msg.Key = "notifications.messages.divisionCupChampion"
			}
			if err := common.NotifyTeamOwner(dbCtx, winners[0], common.NOTIFICATION_CUP, msg); err != nil {
				log.Errorf("error notifying cup champion team %d: %s", winners[0], err)
			}
		}
		return nil
	}

	pairs := BuildNextRoundPairings(winners, classificationPointsForSeeding(dbCtx, winners))
	if cup.IsDomesticCup() && !cup.IsDivisionCup() {
		// The national cup mixes tiers: the lower-division side plays at home (see orientCupPairs).
		if tiers, err := common.GetTeamTiers(dbCtx, winners); err != nil {
			log.Errorf("error reading the tiers of cup %d's round %d, keeping the draw's home sides: %s", cupId, round+1, err)
		} else {
			orientCupPairs(pairs, tiers)
		}
	}
	return createRoundTies(dbCtx, cupId, round+1, pairs)
}

// recordCupTitle writes a completed cup's title into its champion's history (see
// openspec/specs/team-history): a national or division cup under its own season (the country's league season),
// a regional cup under the league season the champion's country is playing now - never under
// cups.season, which for a regional cup is the edition number. The World Cup knockout (national
// teams) has its own roll of honour and writes nothing. Best-effort, like the notification.
func recordCupTitle(dbCtx *common.DatabaseContext, cup common.Cup, championTeamId int64) {
	switch {
	case cup.Country != "":
		result := common.CupResultChampion
		if cup.IsDivisionCup() {
			result = common.CupResultDivisionChampion
		}
		if err := common.RecordSeasonHistoryCupResult(dbCtx, championTeamId, cup.Season, result); err != nil {
			log.Errorf("error recording cup champion history for team %d season %d: %s", championTeamId, cup.Season, err)
		}
	case cup.Region == worldCupRegion:
		return
	default:
		season, err := common.GetCurrentSeasonForTeam(dbCtx, championTeamId)
		if err != nil {
			log.Errorf("error reading the season of international cup %d champion %d: %s", cup.CupId, championTeamId, err)
			return
		}
		if err := common.RecordSeasonHistoryInternationalCup(dbCtx, championTeamId, season, cup.CupId); err != nil {
			log.Errorf("error recording international cup %d title for team %d season %d: %s", cup.CupId, championTeamId, season, err)
		}
	}
}

// SimulateCupTies simulates every cup tie whose match_date has arrived.
func SimulateCupTies(dbCtx *common.DatabaseContext) {
	ties, err := common.GetSimulableCupTies(dbCtx)
	if err != nil {
		log.Errorf("error getting simulable cup ties: %s", err)
		return
	}
	simulateCupTiesNow(dbCtx, ties)
}

// FinishStuckCupTies simulates every due cup tie that is past its retry backoff right away, for the
// admin action - a cup tie has no claim to get stuck on, but a failed one waits out the backoff,
// and this is what moves it along on demand. Returns how many of them ended up played.
func FinishStuckCupTies(dbCtx *common.DatabaseContext) int {
	ties, err := common.GetSimulableCupTies(dbCtx)
	if err != nil {
		log.Errorf("error getting simulable cup ties: %s", err)
		return 0
	}
	simulateCupTiesNow(dbCtx, ties)
	ids := make([]int64, len(ties))
	for i, tie := range ties {
		ids[i] = tie.TieId
	}
	return countPlayed(dbCtx, common.SimulationKindCup, ids)
}

func simulateCupTiesNow(dbCtx *common.DatabaseContext, ties []common.CupTie) {
	// Same bounded-concurrency + panic-recovery approach as SimulateMatches (engine.go) - a
	// bracket round produces far fewer simultaneous ties than a league's matchday, but the
	// failure mode (an unbounded goroutine burst, or one panic taking down the whole process)
	// is identical, so it gets the same guard.
	sem := make(chan struct{}, maxConcurrentSimulations)
	var wg sync.WaitGroup
	for _, tie := range ties {
		log.Infof("simulating cup tie %d", tie.TieId)
		wg.Add(1)
		sem <- struct{}{}
		go func(tie common.CupTie) {
			defer wg.Done()
			defer func() { <-sem }()
			runClaimedSimulation(dbCtx, common.SimulationKindCup, tie.TieId, func() error {
				return simulateCupTieOnce(dbCtx, &tie)
			})
		}(tie)
	}
	wg.Wait()
}

// simulateCupTieOnce simulates tie unless another --engine replica is already simulating it or
// has already finished it. GetSimulableCupTies does not claim the ties it returns, and every
// replica runs CupJob at the same instant, so both used to simulate the same tie: two sets of
// events, double injuries and skill changes, and possibly two different winners. The tie is
// simulated under a session-level advisory lock keyed to it, and the claim of its attempt
// (common.ClaimCupTieAttempt) re-checks inside the lock that it is still unplayed, so the replica
// that loses the race skips it. A crash mid-simulation releases the lock with the session, so the
// next tick simulates the tie again instead of leaving it stuck. A simulation that returns an error
// is returned to the caller, which records the failure (see runClaimedSimulation).
func simulateCupTieOnce(dbCtx *common.DatabaseContext, tie *common.CupTie) error {
	var simulateErr error
	_, err := common.TryWithSessionAdvisoryLock(dbCtx, common.NamespacedLockKey(common.LockNamespaceCupTieSimulation, tie.TieId), func() error {
		// A cup tie has no in_simulation claim, so this is where its attempt is counted. Inside the
		// lock, it re-checks that the tie is still unplayed, has attempts left and is past its
		// backoff - the replica that waited for the lock may be acting on a stale selection.
		claimed, err := common.ClaimCupTieAttempt(dbCtx, tie.TieId)
		if err != nil || !claimed {
			return err
		}
		simulateErr = simulateCupTie(dbCtx, tie)
		return nil
	})
	// A failure to take or release the lock or to count the attempt is not a failed simulation: the
	// tie is simply tried again next tick, with no attempt used.
	if err != nil {
		log.Errorf("error claiming cup tie %d for simulation: %s", tie.TieId, err)
	}
	return simulateErr
}

// persistCupTieLineupSnapshot is persistResolvedLineupSnapshot's cup-tie equivalent, writing into
// cup_tie_lineup/cup_tie_lineup_positions (via common.SetCupTieLineup) instead of the league-match
// tables, since a tie's id space is its own (see SetCupTieLineup's doc comment).
func persistCupTieLineupSnapshot(dbCtx *common.DatabaseContext, tieId int64, teamId int64, lineup *common.Lineup, substitutions []common.LineupSubstitution, orders []common.LineupOrder) {
	if lineup == nil || len(lineup.Positions) == 0 {
		return
	}
	if err := common.SetCupTieLineup(dbCtx, tieId, teamId, lineup.Formation, lineup.Mentality, lineup.LineupRoles, lineup.Positions, substitutions, orders); err != nil {
		log.Errorf("error persisting resolved lineup snapshot for cup tie %d team %d: %s", tieId, teamId, err)
	}
}

func simulateCupTie(dbCtx *common.DatabaseContext, tie *common.CupTie) error {
	lineups, err := common.GetLineupsForCupTie(dbCtx, tie.TieId, []int64{*tie.HomeTeamId, *tie.AwayTeamId})
	if err != nil {
		return err
	}
	// A team's own per-tie lineup override can schedule its own substitutions (see
	// common.SetCupTieLineup/GetSubstitutionsForCupTie); a team without one still draws from its
	// team-wide default, same as it always has.
	homeSubstitutions, err := common.GetSubstitutionsForCupTie(dbCtx, tie.TieId, *tie.HomeTeamId)
	if err != nil {
		return err
	}
	awaySubstitutions, err := common.GetSubstitutionsForCupTie(dbCtx, tie.TieId, *tie.AwayTeamId)
	if err != nil {
		return err
	}
	// Freeze the XI that actually kicks off as this tie's own permanent override - see
	// persistResolvedLineupSnapshot's doc comment for why GetLineupsForCupTie's fallback alone
	// isn't enough to keep a played tie's lineup showing correctly forever.
	for _, teamId := range []int64{*tie.HomeTeamId, *tie.AwayTeamId} {
		orders, err := common.GetOrdersForCupTie(dbCtx, tie.TieId, teamId)
		if err != nil {
			return err
		}
		(*lineups)[teamId].Orders = orders
	}
	homeSubstitutions, awaySubstitutions = planAiKickoffs(dbCtx, kickoffCup, tie.TieId, *tie.HomeTeamId, *tie.AwayTeamId, lineups, homeSubstitutions, awaySubstitutions)
	snapshot := func(teamId int64, lineup *common.Lineup, substitutions []common.LineupSubstitution, orders []common.LineupOrder) {
		persistCupTieLineupSnapshot(dbCtx, tie.TieId, teamId, lineup, substitutions, orders)
	}
	// Weather and crowd are drawn before kickoff - see simulateMatch. A cup tie has no row in
	// matches, and its id could collide with an unrelated match's, so its form excludes nothing.
	// A World Cup knockout tie is played as neutral: it still draws a crowd for the gate and the
	// report, but gives the home side no advantage.
	// The rivalry level is fixed at kickoff - see simulateMatch.
	rivalryLevel := common.KickoffRivalryLevel(dbCtx, *tie.HomeTeamId, *tie.AwayTeamId)
	conditions := drawMatchdayConditions(dbCtx, *tie.HomeTeamId, matchdayContext{awayTeamId: *tie.AwayTeamId, cupRound: tie.Round, rivalryLevel: rivalryLevel})
	worldCup, err := common.IsWorldCupKnockoutCup(dbCtx, tie.CupId)
	if err != nil {
		return err
	}
	homeAdvantage := homeAdvantageFor(conditions.crowd, worldCup)
	matchSimulation, err := runMatchSimulation(dbCtx, tie.TieId, 0, *tie.HomeTeamId, *tie.AwayTeamId, lineups, homeSubstitutions, awaySubstitutions, false, rivalryLevel, homeAdvantage, snapshot)
	if err != nil {
		return err
	}

	winnerTeamId := *tie.HomeTeamId
	wentToPenalties := false
	switch {
	case matchSimulation.AwayGoals > matchSimulation.HomeGoals:
		winnerTeamId = *tie.AwayTeamId
	case matchSimulation.AwayGoals == matchSimulation.HomeGoals:
		// A knockout tie needs a winner - resolved by a penalty shootout, modeled here as a
		// straight coin flip rather than another simulated contest.
		wentToPenalties = true
		if rand.Float32() < 0.5 {
			winnerTeamId = *tie.AwayTeamId
		}
	}

	// The result, events, instants and pending post-match effects are stored in one transaction that
	// only applies while the tie is still unplayed - see simulateMatch.
	result := newMatchResult(matchSimulation, wentToPenalties)
	// A final is worth more to the pair's rivalry (see rivalryPointsForMatch).
	if final, err := common.IsCupFinal(dbCtx, tie.CupId, tie.Round); err != nil {
		log.Errorf("error checking whether cup tie %d is a final: %s", tie.TieId, err)
	} else if result.Effects != nil {
		result.Effects.CupFinal = final
	}
	if err := common.SaveCupTieResultTx(dbCtx, tie.TieId, wentToPenalties, winnerTeamId, result); err != nil {
		return err
	}

	UpdateTeamFinancesAfterMatch(dbCtx, matchSimulation, conditions.crowd)
	updateMatchReportFlavor(dbCtx, "cup tie", tie.TieId, conditions.crowd.Attendance, conditions.weather,
		func(weather string, attendance int, referee string, assistant1 string, assistant2 string) error {
			return common.UpdateCupTieFlavor(dbCtx, tie.TieId, weather, attendance, referee, assistant1, assistant2)
		})
	awardCupRoundPrize(dbCtx, tie.CupId, winnerTeamId, tie.Round)
	// UpdatePlayerAvailability and updateSkillsAfterPlayedMatch are deferred to onComplete, same
	// as simulateMatch - see its own comment. A tie is simulated and marked played up to 15
	// minutes before its advertised kickoff, so running these here would leak an injury or skill
	// jump before the tie has even nominally started.
	BroadcastMatchLive(dbCtx, common.CupTieChannel(matchSimulation.Id), matchSimulation, *tie.MatchDate, func() {
		completePostMatchEffects(dbCtx, common.SimulationKindCup, matchSimulation.Id)
	})
	common.RecordMatchSimulated(context.Background(), "cup", matchSimulation.HomeGoals, matchSimulation.AwayGoals)
	return nil
}

func notifyCupTieResult(dbCtx *common.DatabaseContext, match *common.MatchSimulation, wentToPenalties bool) {
	homeTeam, errHome := common.GetTeamById(match.Home, dbCtx)
	awayTeam, errAway := common.GetTeamById(match.Away, dbCtx)
	if errHome != nil || errAway != nil {
		log.Errorf("error getting team names for cup tie notification: %v / %v", errHome, errAway)
		return
	}
	message := fmt.Sprintf("Cup: %s %d - %d %s", homeTeam.TeamName, match.HomeGoals, match.AwayGoals, awayTeam.TeamName)
	key := "notifications.messages.cupTieResult"
	if wentToPenalties {
		message += " (penalties)"
		key = "notifications.messages.cupTieResultPenalties"
	}
	msg := common.NotificationMessage{
		Text: message,
		Key:  key,
		Params: map[string]any{
			"home": homeTeam.TeamName, "homeGoals": match.HomeGoals,
			"away": awayTeam.TeamName, "awayGoals": match.AwayGoals,
		},
	}
	if err := common.NotifyTeamOwner(dbCtx, match.Home, common.NOTIFICATION_CUP, msg); err != nil {
		log.Errorf("error notifying home team owner of cup tie result: %s", err)
	}
	if err := common.NotifyTeamOwner(dbCtx, match.Away, common.NOTIFICATION_CUP, msg); err != nil {
		log.Errorf("error notifying away team owner of cup tie result: %s", err)
	}
}
