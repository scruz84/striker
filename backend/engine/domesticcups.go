package engine

import (
	"math"
	"math/bits"
	"math/rand"
	"sort"
	"time"

	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// NationalCupMatchdaysPerRound is how many league matchdays apart two rounds of a national or
// division cup are planned: round 1 on the first eligible matchday's date, round 2 this many
// eligible matchdays later, and so on (see planCupRoundKickoffs). It sets how many rounds fit
// before the last league matchday, and so how many tiers enter the national cup
// (openspec/specs/domestic-cups "National cup entrants").
const NationalCupMatchdaysPerRound = 3

// The names a domestic cup is stored with; the frontend translates them (see translateCupName).
const (
	NationalCupName = "Cup"
	DivisionCupName = "Division Cup"
)

// nationalCupTierSeedWeight puts every team of a higher tier ahead of every team of a lower one
// when the national cup hands out its round-1 byes (see nationalCupSeedPoints): no team has
// anywhere near this many league points.
const nationalCupTierSeedWeight = 1_000_000

// cupRoundsFor is how many rounds a single-elimination cup of n entrants plays (see
// BuildFirstRoundPairings: round 1 trims the field to a power of two): 4 for 10 teams, 9 for 310.
func cupRoundsFor(n int) int {
	if n < 2 {
		return 0
	}
	return bits.Len(uint(n - 1))
}

// planCupRoundKickoffs plans the rounds of a country's domestic cups on its league calendar.
// matchdays are the league's matchday kickoffs; a cup day is the date of one of them, in loc, with
// its 17:00 local kickoff at least cupMinimumLead after now and its date strictly before
// deadline's date (the last league matchday). Round 1 is the first cup day and every next round
// gap cup days later. Pure, so it is unit-tested without a database.
func planCupRoundKickoffs(loc *time.Location, matchdays []time.Time, deadline time.Time, now time.Time, gap int) []time.Time {
	if gap < 1 {
		gap = 1
	}
	sorted := append([]time.Time(nil), matchdays...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Before(sorted[j]) })
	dy, dm, dd := deadline.In(loc).Date()
	deadlineDay := time.Date(dy, dm, dd, 0, 0, 0, 0, loc)
	earliest := now.Add(cupMinimumLead)

	days := make([]time.Time, 0, len(sorted))
	for _, matchday := range sorted {
		y, m, d := matchday.In(loc).Date()
		if !time.Date(y, m, d, 0, 0, 0, 0, loc).Before(deadlineDay) {
			break
		}
		kickoff := time.Date(y, m, d, common.NationalCupKickoffHour, common.NationalCupKickoffMinute, 0, 0, loc)
		if kickoff.Before(earliest) || (len(days) > 0 && !kickoff.After(days[len(days)-1])) {
			continue
		}
		days = append(days, kickoff)
	}

	kickoffs := make([]time.Time, 0, len(days)/gap+1)
	for i := 0; i < len(days); i += gap {
		kickoffs = append(kickoffs, days[i])
	}
	return kickoffs
}

// nationalCupTierCount returns how many tiers, from the top, enter the national cup: whole tiers
// while their teams fit in the 2^rounds a cup of that many rounds can hold. Tier 1 always enters,
// even when it does not fit (the cup then runs on past its planned rounds, see createRoundTies).
// tierSizes[i] is the number of teams of tier i+1. Pure.
func nationalCupTierCount(tierSizes []int, rounds int) int {
	capacity := math.MaxInt
	if rounds < 62 {
		capacity = 1 << rounds
	}
	count, total := 0, 0
	for _, size := range tierSizes {
		if count > 0 && total+size > capacity {
			break
		}
		total += size
		count++
	}
	return count
}

// nationalCupSeedPoints ranks the national cup's entrants for its round-1 byes: by tier first
// (tier 1 best), then by league points. Pure.
func nationalCupSeedPoints(points map[int64]int, tiers map[int64]int, maxTier int) map[int64]int {
	seeds := make(map[int64]int, len(tiers))
	for teamId, tier := range tiers {
		seeds[teamId] = (maxTier-tier+1)*nationalCupTierSeedWeight + points[teamId]
	}
	return seeds
}

// orientCupPairs puts the lower-division side at home in every real tie of a national cup round
// whose two sides play in different tiers; a tie between two teams of the same tier keeps the
// draw's order. Pure.
func orientCupPairs(pairs [][2]int64, tiers map[int64]int) {
	for i, pair := range pairs {
		if pair[1] == ByeTeamId {
			continue
		}
		if tiers[pair[1]] > tiers[pair[0]] {
			pairs[i] = [2]int64{pair[1], pair[0]}
		}
	}
}

// countryLeagueCalendar returns each of leagues' matchday kickoffs for season: read from its
// fixtures when it already has them (a country added mid-season), otherwise computed the way
// generateMatchesForLeagueIds will date them (a rollover starts the cups before the fixtures).
func countryLeagueCalendar(dbCtx *common.DatabaseContext, country string, season int, leagues []common.LeagueTierInfo, teams map[int64][]int64) (map[int64][]time.Time, error) {
	ids := make([]int64, len(leagues))
	for i, league := range leagues {
		ids[i] = league.LeagueId
	}
	calendar, err := common.GetLeagueMatchdayDates(dbCtx, ids, season)
	if err != nil {
		return nil, err
	}
	missing := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := calendar[id]; !ok && len(teams[id]) >= 2 {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return calendar, nil
	}
	defaultSchedule := common.GetMatchSchedule(dbCtx)
	schedules, err := common.GetEffectiveLeagueSchedules(dbCtx, missing)
	if err != nil {
		log.Errorf("error loading %s's league schedules for its cups, using the default: %s", country, err)
		schedules = nil
	}
	latestPrevious, err := common.GetLatestMatchDateBeforeSeason(dbCtx, country, season)
	if err != nil {
		return nil, err
	}
	from := FixtureStart(time.Now(), latestPrevious)
	for _, id := range missing {
		schedule := defaultSchedule
		if effective, ok := schedules[id]; ok {
			schedule = effective
		}
		calendar[id] = ComputeFixtureDates(from, schedule, 2*(len(teams[id])-1))
	}
	return calendar, nil
}

// startCupForCountry starts country's domestic cups for season (openspec/specs/domestic-cups): the
// national cup, which whole tiers enter from the top while they fit in the rounds its calendar
// allows, and one division cup for every league group of each tier left out. Every round is
// planned on the league calendar so the cups end before the last league matchday. A cup that
// already exists for season is left alone, so a rollover that stopped halfway can run it again.
func startCupForCountry(dbCtx *common.DatabaseContext, country string, season int) error {
	// Several callers may start the same country's cups at once (two engine replicas, an admin):
	// the loser waits, then finds every cup already there (see startDomesticCup).
	return common.WithSessionAdvisoryLock(dbCtx, common.NamespacedLockKey(common.LockNamespaceDomesticCupStart, common.CountryLockId(country)), func() error {
		return startCupsForCountryLocked(dbCtx, country, season)
	})
}

// startCupsForCountryLocked is startCupForCountry under its lock.
func startCupsForCountryLocked(dbCtx *common.DatabaseContext, country string, season int) error {
	leagues, err := common.GetLeaguesWithTierForCountry(dbCtx, country)
	if err != nil {
		return err
	}
	if len(leagues) == 0 {
		return nil
	}
	teams := make(map[int64][]int64, len(leagues))
	tierOfTeam := make(map[int64]int)
	tierOrder := make([]int, 0)
	tierTeams := make(map[int][]int64)
	tierLeagues := make(map[int][]common.LeagueTierInfo)
	for _, league := range leagues {
		ids := common.GetDivisionTeams(dbCtx, league.LeagueId)
		teams[league.LeagueId] = ids
		if _, ok := tierTeams[league.Tier]; !ok {
			tierOrder = append(tierOrder, league.Tier)
		}
		tierTeams[league.Tier] = append(tierTeams[league.Tier], ids...)
		tierLeagues[league.Tier] = append(tierLeagues[league.Tier], league)
		for _, id := range ids {
			tierOfTeam[id] = league.Tier
		}
	}
	sort.Ints(tierOrder)
	if len(tierTeams[tierOrder[0]]) < 2 {
		return nil // not enough top-tier teams yet to run a cup
	}

	calendar, err := countryLeagueCalendar(dbCtx, country, season, leagues, teams)
	if err != nil {
		return err
	}
	primary := calendar[tierLeagues[tierOrder[0]][0].LeagueId]
	var deadline time.Time
	for _, dates := range calendar {
		if len(dates) == 0 {
			continue
		}
		last := dates[len(dates)-1]
		if deadline.IsZero() || last.Before(deadline) {
			deadline = last
		}
	}
	kickoffs := planCupRoundKickoffs(common.CountryLocation(country), primary, deadline, time.Now(), NationalCupMatchdaysPerRound)

	tierSizes := make([]int, len(tierOrder))
	for i, tier := range tierOrder {
		tierSizes[i] = len(tierTeams[tier])
	}
	nationalTiers := nationalCupTierCount(tierSizes, len(kickoffs))

	entrants := make([]int64, 0)
	entrantTiers := make(map[int64]int)
	for _, tier := range tierOrder[:nationalTiers] {
		for _, id := range tierTeams[tier] {
			entrants = append(entrants, id)
			entrantTiers[id] = tierOfTeam[id]
		}
	}
	if err := startDomesticCup(dbCtx, country, season, nil, NationalCupName, entrants, kickoffs, entrantTiers, tierOrder[len(tierOrder)-1]); err != nil {
		return err
	}
	log.Infof("%s season %d national cup: %d teams from %d of %d tiers, %d rounds planned", country, season, len(entrants), nationalTiers, len(tierOrder), len(kickoffs))

	for _, tier := range tierOrder[nationalTiers:] {
		for _, league := range tierLeagues[tier] {
			leagueTeams := teams[league.LeagueId]
			rounds := cupRoundsFor(len(leagueTeams))
			if rounds == 0 {
				continue
			}
			if rounds > len(kickoffs) {
				log.Warnf("%s season %d: no division cup for league %d, its %d rounds do not fit in the %d planned", country, season, league.LeagueId, rounds, len(kickoffs))
				continue
			}
			leagueId := league.LeagueId
			if err := startDomesticCup(dbCtx, country, season, &leagueId, DivisionCupName, leagueTeams, kickoffs, nil, 0); err != nil {
				log.Errorf("error starting the division cup of league %d for %s season %d: %s", leagueId, country, season, err)
			}
		}
	}
	return nil
}

// startDomesticCup creates one domestic cup (leagueId nil for the national cup), plans its rounds on
// kickoffs and draws its first round. tiers is set for the national cup only: its byes then go by
// tier before points, and the lower-division side of a tie plays at home.
func startDomesticCup(dbCtx *common.DatabaseContext, country string, season int, leagueId *int64, name string, teamIds []int64, kickoffs []time.Time, tiers map[int64]int, maxTier int) error {
	if len(teamIds) < 2 {
		return nil
	}
	existing, err := common.GetDomesticCupId(dbCtx, country, season, leagueId)
	if err != nil || existing != 0 {
		return err
	}
	cupId, created, err := common.CreateDomesticCup(dbCtx, country, season, leagueId, name)
	if err != nil || !created {
		return err
	}
	planned := kickoffs
	if rounds := cupRoundsFor(len(teamIds)); rounds < len(planned) {
		planned = planned[:rounds]
	}
	if err := common.SetCupRoundKickoffs(dbCtx, cupId, planned); err != nil {
		return err
	}

	seeds := classificationPointsForSeeding(dbCtx, teamIds)
	if tiers != nil {
		seeds = nationalCupSeedPoints(seeds, tiers, maxTier)
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	pairs := BuildFirstRoundPairings(teamIds, r, seeds)
	if tiers != nil {
		orientCupPairs(pairs, tiers)
	}
	return createRoundTies(dbCtx, cupId, 1, pairs)
}
