import { useMemo } from 'react'
import { keepPreviousData, useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getApiEndpoint } from '../config'
import { api, ApiError, CLIENT_HEADER, CLIENT_HEADER_VALUE, isUnauthorized, isMaintenance } from './client'
import { subscribeToPush, unsubscribeFromPush } from '../pushNotifications'
import type { SupportedLanguage } from '../i18n'
import type {
  AcademyOverview,
  AccountInfo,
  AdminLeagueInfo,
  AdminMaintenance,
  AdminOverview,
  AdminUserSummary,
  BestLineup,
  BestXi,
  ClubCrest,
  ClubRecords,
  ContractRenewalOffer,
  CountryInfo,
  CountryLeadersCategory,
  CountryLeagueDirectory,
  CountryOverview,
  CountryPlayerLine,
  CountryStatus,
  CupDetails,
  CupTieDetails,
  CurrentWorldCup,
  DevUser,
  DivisionDetails,
  FinancesResponse,
  FinishStuckMatchesResult,
  FreeAgentListing,
  FreeAgentSigningResult,
  FriendlyChallenge,
  FriendlyMatch,
  FriendlySchedule,
  Group,
  GroupDetails,
  HeadToHead,
  LeadersCategory,
  LeagueLeaders,
  LeagueLiveScore,
  LeagueRecords,
  LeagueSeasonTable,
  LeagueSeasons,
  LeagueTransfer,
  Lineup,
  LineupOrder,
  LineupPosition,
  LineupRating,
  LineupRatingContext,
  LineupRoles,
  LineupSubstitution,
  LiveMatchesOverview,
  LoanListing,
  LoggedUser,
  MaintenanceStatus,
  MaintenanceTaskRequest,
  MatchSchedule,
  NationalMatch,
  NationalTeamResultsPage,
  NotificationPreferences,
  NotificationsResponse,
  OpponentPreview,
  PlayerDetails,
  PlayerProfile,
  PreContractMarketEntry,
  PreContractOffer,
  PreContractOfferResult,
  RateLineupRequest,
  ReleaseClauseResult,
  ScorerStanding,
  SearchResults,
  SeasonHistoryEntry,
  Stadium,
  StorageInfo,
  TeamDetails,
  TeamMatchSummary,
  TeamPlayerEvolution,
  TeamRivalry,
  TeamSeasonStats,
  TierConfig,
  Trainer,
  TransferComparablesResult,
  TransferListing,
  TransferMarketStats,
  TransferOffer,
  TransferOfferResult,
  WatchlistEntry,
  WeekMatch,
  WorldCup,
} from './types'
import { MENTALITY_BALANCED } from './types'
import type { Crest } from '../utils/crest'

export const queryKeys = {
  me: ['me'] as const,
  account: ['account'] as const,
  userTeam: ['userTeam'] as const,
  clubCrests: ['clubCrests'] as const,
  onlineTeams: ['onlineTeams'] as const,
  team: (id: string) => ['team', id] as const,
  teamHistory: (id: string) => ['teamHistory', id] as const,
  player: (id: string) => ['player', id] as const,
  transferComparables: (id: string) => ['transferComparables', id] as const,
  teamEvolutions: (logIds: string) => ['teamEvolutions', logIds] as const,
  headToHead: (teamAId: number, teamBId: number) => ['headToHead', teamAId, teamBId] as const,
  // Every opponent preview - invalidated whenever a lineup is saved, since the projection rates it.
  opponentPreviews: ['opponentPreview'] as const,
  opponentPreview: (kind: string, id: string) => ['opponentPreview', kind, id] as const,
  // Every lineup rating - invalidated alongside the opponent previews, since availability and the
  // expected crowd behind a rating move with the same events.
  lineupRatings: ['lineupRating'] as const,
  lineupRating: (request: RateLineupRequest) => ['lineupRating', request] as const,
  division: (id: string) => ['division', id] as const,
  // season is undefined for the league's current season.
  leagueWeek: (leagueId: string, week: number, season?: number) => ['leagueWeek', leagueId, week, season ?? 'current'] as const,
  leagueSeasons: (leagueId: string) => ['leagueSeasons', leagueId] as const,
  leagueSeasonTable: (leagueId: string, season: number) => ['leagueSeasonTable', leagueId, season] as const,
  topScorers: (leagueId: string) => ['topScorers', leagueId] as const,
  // season is undefined for the league's current season.
  leagueLeaders: (leagueId: string, category: string, season?: number) => ['leagueLeaders', leagueId, category, season ?? 'current'] as const,
  leagueRecords: (leagueId: string) => ['leagueRecords', leagueId] as const,
  // week undefined is the latest matchday with one; season undefined the current season.
  bestXi: (leagueId: string, season?: number, week?: number) => ['bestXi', leagueId, season ?? 'current', week ?? 'latest'] as const,
  teamSeasonStats: (teamId: string, season?: number) => ['teamSeasonStats', teamId, season ?? 'latest'] as const,
  teamRecords: (teamId: string) => ['teamRecords', teamId] as const,
  recentLeagueTransfers: (leagueId: string) => ['recentLeagueTransfers', leagueId] as const,
  leagueDirectory: ['leagueDirectory'] as const,
  countryOverview: (code: string) => ['countryOverview', code] as const,
  countryLeaders: (code: string, category: string) => ['countryLeaders', code, category] as const,
  countryNationals: (code: string) => ['countryNationals', code] as const,
  countryTransfers: (code: string) => ['countryTransfers', code] as const,
  match: (id: string) => ['match', id] as const,
  lineup: ['lineup'] as const,
  friendlyDefaultLineup: ['friendlyDefaultLineup'] as const,
  finances: ['finances'] as const,
  transfers: ['transfers'] as const,
  transferWindow: ['transferWindow'] as const,
  transferMarketStats: ['transferMarketStats'] as const,
  offersReceived: ['offersReceived'] as const,
  preContractsReceived: ['preContractsReceived'] as const,
  preContractsSent: ['preContractsSent'] as const,
  preContractMarket: ['preContractMarket'] as const,
  offersSent: ['offersSent'] as const,
  friendlyChallengesReceived: ['friendlyChallengesReceived'] as const,
  friendlyChallengesSent: ['friendlyChallengesSent'] as const,
  upcomingFriendlies: ['upcomingFriendlies'] as const,
  recentFriendlies: ['recentFriendlies'] as const,
  nationalTeamRound: ['nationalTeamRound'] as const,
  nationalTeamResults: (country: string) => ['nationalTeamResults', country] as const,
  worldCupHistory: ['worldCupHistory'] as const,
  currentWorldCup: ['currentWorldCup'] as const,
  friendlySchedule: ['friendlySchedule'] as const,
  friendlyMatch: (id: string) => ['friendlyMatch', id] as const,
  friendlyLineup: (id: string) => ['friendlyLineup', id] as const,
  myGroups: ['myGroups'] as const,
  group: (id: string) => ['group', id] as const,
  loans: ['loans'] as const,
  watchlist: ['watchlist'] as const,
  teamRivalries: (id: string) => ['teamRivalries', id] as const,
  freeAgents: ['freeAgents'] as const,
  academy: ['academy'] as const,
  availableTrainers: ['availableTrainers'] as const,
  teamTrainer: ['teamTrainer'] as const,
  latestCup: (country: string) => ['latestCup', country] as const,
  latestDivisionCup: (leagueId: number) => ['latestDivisionCup', leagueId] as const,
  latestInternationalCup: (region: string) => ['latestInternationalCup', region] as const,
  cup: (id: string) => ['cup', id] as const,
  cupTie: (id: string) => ['cupTie', id] as const,
  cupTieLineup: (id: string) => ['cupTieLineup', id] as const,
  teamMatches: (teamId: string) => ['teamMatches', teamId] as const,
  matchLineup: (id: string) => ['matchLineup', id] as const,
  notifications: ['notifications'] as const,
  notificationPreferences: ['notificationPreferences'] as const,
  adminOverview: ['adminOverview'] as const,
  adminStorage: ['adminStorage'] as const,
  adminMaintenance: ['adminMaintenance'] as const,
  maintenance: ['maintenance'] as const,
  adminUsers: ['adminUsers'] as const,
  adminWorldConfig: ['adminWorldConfig'] as const,
  adminCountries: ['adminCountries'] as const,
  onboardingCountries: ['onboardingCountries'] as const,
  adminLeagues: ['adminLeagues'] as const,
  devLoginUsers: ['devLoginUsers'] as const,
  liveMatchesOverview: ['liveMatchesOverview'] as const,
  divisionLiveScores: (id: number | string) => ['divisionLiveScores', String(id)] as const,
  search: (query: string) => ['search', query] as const,
}

// How often a session check that failed outright (network error, 5xx - never a 401, which is a
// definite "signed out") is retried in the background until the server answers again.
const ME_ERROR_RETRY_INTERVAL_MS = 15_000

// `data` is the signed-in user, `null` when the server says there is no session (401/403), and
// `undefined` while that is still unknown - loading, or the server unreachable. Only `null` means
// signed out: a phone resuming the installed app often has no network for the first request, and
// treating that failure as a sign-out would show the guest UI to a user whose session is fine.
export function useMe() {
  return useQuery({
    queryKey: queryKeys.me,
    queryFn: async (): Promise<LoggedUser | null> => {
      try {
        return await api.get<LoggedUser>('/v1/auth/me')
      } catch (error) {
        if (isUnauthorized(error)) {
          return null
        }
        throw error
      }
    },
    retry: (failures, error) => !isMaintenance(error) && failures < 3,
    staleTime: 60_000,
    refetchOnWindowFocus: true,
    refetchInterval: (query) =>
      query.state.status === 'error' && query.state.data === undefined ? ME_ERROR_RETRY_INTERVAL_MS : false,
  })
}

// Both login mutations resolve with the freshly-fetched LoggedUser (not just the bare JWT the
// login endpoint itself returns) so the caller can route a first-time sign-in straight to the
// onboarding country picker (loggedUser.pendingCountrySelection) instead of the dashboard -
// see LoginPage.
export function useLogin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (jwt: string) => {
      await api.post('/v1/login', { jwt, provider: 'google' })
      const loggedUser = await api.get<LoggedUser>('/v1/auth/me')
      queryClient.setQueryData(queryKeys.me, loggedUser)
      return loggedUser
    },
  })
}

// useDevLoginUsers lists the dev-login roster - always an empty array unless the backend has
// DEV_LOGIN_ENABLED set, so callers can just check for a non-empty list rather than a separate
// "is dev login on" flag.
export function useDevLoginUsers() {
  return useQuery({
    queryKey: queryKeys.devLoginUsers,
    queryFn: () => api.get<DevUser[]>('/v1/dev-login/users'),
    staleTime: Infinity,
  })
}

export function useDevLogin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (email: string) => {
      await api.post('/v1/login', { devEmail: email, provider: 'dev' })
      const loggedUser = await api.get<LoggedUser>('/v1/auth/me')
      queryClient.setQueryData(queryKeys.me, loggedUser)
      return loggedUser
    },
  })
}

// The countries a newly signed-in, not-yet-assigned user can start their team in - only the
// ones a world has actually been generated for (see backend's GetActiveCountries), not the
// full admin-facing KnownCountries list.
export function useOnboardingCountries() {
  return useQuery({
    queryKey: queryKeys.onboardingCountries,
    queryFn: () => api.get<CountryInfo[]>('/v1/auth/onboarding/countries'),
    staleTime: Infinity,
  })
}

export function useSelectCountry() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (country: string) => api.post<LoggedUser>('/v1/auth/onboarding/country', { country }),
    onSuccess: (loggedUser) => {
      queryClient.setQueryData(queryKeys.me, loggedUser)
      // The club just claimed was given a new crest.
      void queryClient.invalidateQueries({ queryKey: queryKeys.clubCrests })
    },
  })
}

// The Account page's data (profile and inactivity rule thresholds).
export function useAccount(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.account,
    queryFn: () => api.get<AccountInfo>('/v1/user/account'),
    enabled,
  })
}

// Records acceptance of the current Privacy Policy and Terms plus the minimum-age confirmation;
// the response is the refreshed user, which opens the gate in Layout.
export function useAcceptTerms() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ version, ageConfirmed }: { version: number; ageConfirmed: boolean }) =>
      api.post<LoggedUser>('/v1/auth/accept-terms', { version, ageConfirmed }),
    onSuccess: (loggedUser) => {
      queryClient.setQueryData(queryKeys.me, loggedUser)
    },
  })
}

// Self-service account deletion: `confirm` is the club's name (or DELETE/BORRAR with no club). The
// server clears the session cookie, so everything cached about the user is dropped here too.
export function useDeleteAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (confirm: string) => api.delete('/v1/user/account', { confirm }),
    onSuccess: () => {
      queryClient.clear()
      queryClient.setQueryData(queryKeys.me, null)
    },
  })
}

// Downloads everything stored about the user as striker-my-data.json (right of access).
export async function downloadMyData(): Promise<void> {
  const response = await fetch(getApiEndpoint('/v1/user/account/export'), {
    credentials: 'include',
    headers: { [CLIENT_HEADER]: CLIENT_HEADER_VALUE },
  })
  if (!response.ok) {
    throw new ApiError(response.status, `GET /v1/user/account/export failed with status ${response.status}`)
  }
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = 'striker-my-data.json'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/auth/logout'),
    onSuccess: () => {
      queryClient.setQueryData(queryKeys.me, null)
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
    },
  })
}

export function useUserTeam(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.userTeam,
    queryFn: () => api.get<TeamDetails>('/v1/user/team'),
    enabled,
  })
}

export function useRenameTeam() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => api.put('/v1/user/team/name', { name }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
    },
  })
}

// How often the green "manager online" dots are brought up to date while a page shows them.
const ONLINE_TEAMS_POLL_MS = 30_000

/** The clubs whose manager is online, without the signed-in user's own (openspec user-accounts "Online
 * managers"). Being online needs no request of its own: any request counts, and every open page asks
 * for its notifications twice a minute while it is on screen. */
export function useOnlineTeams(): ReadonlySet<number> {
  const { data } = useQuery({
    queryKey: queryKeys.onlineTeams,
    queryFn: () => api.get<number[]>('/v1/teams/online'),
    refetchInterval: ONLINE_TEAMS_POLL_MS,
    refetchOnWindowFocus: true,
    staleTime: ONLINE_TEAMS_POLL_MS / 2,
  })
  return useMemo(() => new Set(Array.isArray(data) ? data : []), [data])
}

// The crests seen last time, so a reload draws every badge right from the start instead of showing the
// basic crests until the list arrives.
const CLUB_CRESTS_STORAGE_KEY = 'clubCrests'

function storedClubCrests(): ClubCrest[] | undefined {
  try {
    const crests: unknown = JSON.parse(localStorage.getItem(CLUB_CRESTS_STORAGE_KEY) ?? 'null')
    return Array.isArray(crests) ? (crests as ClubCrest[]) : undefined
  } catch {
    return undefined
  }
}

async function fetchClubCrests(): Promise<ClubCrest[]> {
  const crests = await api.get<ClubCrest[]>('/v1/teams/crests')
  try {
    localStorage.setItem(CLUB_CRESTS_STORAGE_KEY, JSON.stringify(crests))
  } catch {
    // Storage blocked or full: the next reload just starts without them.
  }
  return crests
}

/** The crest of every club that has one. Refreshed when the window gets the focus back after a while, so
 * a rival's new crest turns up without a reload. */
export function useClubCrests(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.clubCrests,
    queryFn: fetchClubCrests,
    enabled,
    // Shown at once, and always checked against the server.
    initialData: storedClubCrests,
    initialDataUpdatedAt: 0,
    staleTime: 5 * 60_000,
    refetchOnWindowFocus: true,
  })
}

/** Saves the crest of the user's own club; null goes back to the basic one. */
export function useSetCrest() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (crest: Crest | null) => (crest ? api.put('/v1/user/team/crest', crest) : api.delete('/v1/user/team/crest')),
    // Awaited, so the editor closes once every badge already shows the new crest.
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.clubCrests }),
  })
}

export function useTeamDetails(teamId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.team(teamId ?? ''),
    queryFn: () => api.get<TeamDetails>(`/v1/teams/team/${teamId}/`),
    enabled: !!teamId,
  })
}

export function useTeamHistory(teamId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.teamHistory(teamId ?? ''),
    queryFn: () => api.get<SeasonHistoryEntry[]>(`/v1/teams/team/${teamId}/history`),
    enabled: !!teamId,
  })
}

export function usePlayerDetails(playerId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.player(playerId ?? ''),
    queryFn: () => api.get<PlayerDetails>(`/v1/teams/player/${playerId}/`),
    enabled: !!playerId,
  })
}

// The player page's profile: an active player's PlayerDetails, or a retired player's record (see
// isRetiredProfile). Same query as usePlayerDetails.
export function usePlayerProfile(playerId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.player(playerId ?? ''),
    queryFn: () => api.get<PlayerProfile>(`/v1/teams/player/${playerId}/`),
    enabled: !!playerId,
  })
}

// A league season's leaders in one category (openspec player-stats "League leaders").
export function useLeagueLeaders(leagueId: string | undefined, category: LeadersCategory, season?: number) {
  return useQuery({
    queryKey: queryKeys.leagueLeaders(leagueId ?? '', category, season),
    queryFn: () =>
      api.get<LeagueLeaders>(`/v1/teams/division/${leagueId}/leaders?category=${category}${season !== undefined ? `&season=${season}` : ''}`),
    enabled: !!leagueId,
    placeholderData: keepPreviousData,
  })
}

export function useLeagueRecords(leagueId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.leagueRecords(leagueId ?? ''),
    queryFn: () => api.get<LeagueRecords>(`/v1/teams/division/${leagueId}/records`),
    enabled: !!leagueId,
  })
}

// A league's team of the week (week >= 1, the latest by default) or of the season (week 0).
export function useBestXi(leagueId: string | undefined, season?: number, week?: number) {
  const params = new URLSearchParams()
  if (season !== undefined) params.set('season', String(season))
  if (week !== undefined) params.set('week', String(week))
  const query = params.toString()
  return useQuery({
    queryKey: queryKeys.bestXi(leagueId ?? '', season, week),
    queryFn: () => api.get<BestXi>(`/v1/teams/division/${leagueId}/best-xi${query ? `?${query}` : ''}`),
    enabled: !!leagueId,
    placeholderData: keepPreviousData,
  })
}

export function useTeamSeasonStats(teamId: string | undefined, season?: number, enabled = true) {
  return useQuery({
    queryKey: queryKeys.teamSeasonStats(teamId ?? '', season),
    queryFn: () => api.get<TeamSeasonStats>(`/v1/teams/team/${teamId}/stats${season !== undefined ? `?season=${season}` : ''}`),
    enabled: !!teamId && enabled,
    placeholderData: keepPreviousData,
  })
}

export function useTeamRecords(teamId: string | undefined, enabled = true) {
  return useQuery({
    queryKey: queryKeys.teamRecords(teamId ?? ''),
    queryFn: () => api.get<ClubRecords>(`/v1/teams/team/${teamId}/records`),
    enabled: !!teamId && enabled,
  })
}

// Recent sales of players similar to the target, for the transfer offer dialog. Only fetched while
// the dialog is open (`enabled`); the figures move slowly, so a minute of staleness is fine.
export function useTransferComparables(playerId: number | undefined, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.transferComparables(String(playerId ?? '')),
    queryFn: () => api.get<TransferComparablesResult>(`/v1/teams/player/${playerId}/transfer-comparables`),
    enabled: enabled && playerId !== undefined,
    staleTime: 60_000,
  })
}

// The caller's own squad's progression results - the page a NOTIFICATION_PROGRESSION notification
// links to. logIds, when given (from that notification's own link - see
// engine.updateTeamPlayersAfterMatch), scopes this to exactly the players who evolved after that
// one specific match; omitted, it falls back to every current squad player's own all-time latest
// progression run.
export function useTeamLatestEvolutions(enabled: boolean, logIds?: string) {
  return useQuery({
    queryKey: queryKeys.teamEvolutions(logIds ?? ''),
    queryFn: () =>
      api.get<TeamPlayerEvolution[]>(
        logIds ? `/v1/teams/team/evolutions?logIds=${encodeURIComponent(logIds)}` : '/v1/teams/team/evolutions'
      ),
    enabled,
  })
}

// Order-independent - the backend reports wins/goals from whichever id you pass as teamAId, so
// passing (a,b) vs (b,a) just flips which side of the result is "yours."
export function useHeadToHead(teamAId: number | undefined, teamBId: number | undefined) {
  return useQuery({
    queryKey: queryKeys.headToHead(teamAId ?? 0, teamBId ?? 0),
    queryFn: () => api.get<HeadToHead>(`/v1/teams/head-to-head/${teamAId}/${teamBId}`),
    enabled: !!teamAId && !!teamBId && teamAId !== teamBId,
  })
}

export function useDivisionDetails(divisionId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.division(divisionId ?? ''),
    queryFn: () => api.get<DivisionDetails>(`/v1/teams/division/${divisionId}/`),
    enabled: !!divisionId,
  })
}

// One matchday of a league's current season, or of a past `season`. `seed` is a matchday division
// details already carried (its previous/next week) - handed over as initial data, stamped with the
// division query's own fetch time, so the default pair never costs a /weeks/ request. staleTime
// matches the backend's 1-minute cache, so a seeded entry isn't refetched on mount.
export function useLeagueWeekMatches(
  leagueId: string | undefined,
  week: number,
  seed?: { matches: WeekMatch[]; updatedAt: number },
  season?: number,
) {
  return useQuery({
    queryKey: queryKeys.leagueWeek(leagueId ?? '', week, season),
    queryFn: () =>
      api.get<WeekMatch[]>(`/v1/teams/division/${leagueId}/weeks/${week}${season === undefined ? '' : `?season=${season}`}`),
    enabled: !!leagueId && week >= 1,
    staleTime: 60_000,
    initialData: seed?.matches,
    initialDataUpdatedAt: seed?.updatedAt,
    placeholderData: keepPreviousData,
  })
}

// The league page's season picker: the current season and the past ones.
export function useLeagueSeasons(leagueId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.leagueSeasons(leagueId ?? ''),
    queryFn: () => api.get<LeagueSeasons>(`/v1/teams/division/${leagueId}/seasons`),
    enabled: !!leagueId,
  })
}

// A past season's final table. It never changes, so it is never refetched once loaded.
export function useLeagueSeasonTable(leagueId: string | undefined, season: number | undefined) {
  return useQuery({
    queryKey: queryKeys.leagueSeasonTable(leagueId ?? '', season ?? 0),
    queryFn: () => api.get<LeagueSeasonTable>(`/v1/teams/division/${leagueId}/seasons/${season}`),
    enabled: !!leagueId && season !== undefined,
    staleTime: Infinity,
  })
}

export function useTopScorers(leagueId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.topScorers(leagueId ?? ''),
    queryFn: () => api.get<ScorerStanding[]>(`/v1/teams/division/${leagueId}/top-scorers`),
    enabled: !!leagueId,
  })
}

export function useRecentLeagueTransfers(leagueId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.recentLeagueTransfers(leagueId ?? ''),
    queryFn: () => api.get<LeagueTransfer[]>(`/v1/teams/division/${leagueId}/recent-transfers`),
    enabled: !!leagueId,
  })
}

// Every league in the game world, grouped by country - lets a user browse into one they don't
// play in (see CountryIndexPage) via the same DivisionDetails page their own division link uses.
export function useLeagueDirectory() {
  return useQuery({
    queryKey: queryKeys.leagueDirectory,
    queryFn: () => api.get<CountryLeagueDirectory[]>('/v1/teams/leagues'),
  })
}

// The country page (openspec country-page): the summary, players of the year, best national players
// and recent transfers of one country. The backend caches the first three for up to 5 minutes.
export function useCountryOverview(code: string | undefined) {
  return useQuery({
    queryKey: queryKeys.countryOverview(code ?? ''),
    queryFn: () => api.get<CountryOverview>(`/v1/countries/${code}`),
    enabled: !!code,
    retry: false,
  })
}

export function useCountryLeaders(code: string | undefined, category: CountryLeadersCategory) {
  return useQuery({
    queryKey: queryKeys.countryLeaders(code ?? '', category),
    queryFn: () => api.get<CountryPlayerLine[]>(`/v1/countries/${code}/leaders?category=${category}`),
    enabled: !!code,
  })
}

export function useCountryNationals(code: string | undefined) {
  return useQuery({
    queryKey: queryKeys.countryNationals(code ?? ''),
    queryFn: () => api.get<CountryPlayerLine[]>(`/v1/countries/${code}/nationals`),
    enabled: !!code,
  })
}

export function useCountryTransfers(code: string | undefined) {
  return useQuery({
    queryKey: queryKeys.countryTransfers(code ?? ''),
    queryFn: () => api.get<LeagueTransfer[]>(`/v1/countries/${code}/transfers`),
    enabled: !!code,
  })
}

// Powers the global search page - teams/players/coaches/stadiums by (partial) name. Disabled for
// a blank/whitespace-only query so the page doesn't fire a request before the user has typed
// anything worth searching for.
export function useSearch(query: string) {
  const trimmed = query.trim()
  return useQuery({
    queryKey: queryKeys.search(trimmed),
    queryFn: () => api.get<SearchResults>(`/v1/teams/search?q=${encodeURIComponent(trimmed)}`),
    enabled: trimmed.length > 0,
  })
}

export function useMatchDetails(matchId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.match(matchId ?? ''),
    queryFn: () => api.get<WeekMatch>(`/v1/teams/match/${matchId}/`),
    enabled: !!matchId,
    // Backstops the live WebSocket (useLiveMatch): if it never delivers a "complete" message -
    // dropped connection, a missed reconnect, anything - this still notices the match finished
    // and flips MatchDetailsPage over to the played view within one poll, instead of leaving the
    // page stuck on a frozen "LIVE" scoreboard forever. Stops polling once played, and while a
    // played match's data is already in hand there's nothing left that could change.
    refetchInterval: (query) => (query.state.data?.played ? false : 5000),
  })
}

export function useLineup(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.lineup,
    queryFn: () => api.get<Lineup>('/v1/user/team/lineup'),
    enabled,
  })
}

export function useSetLineup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      formation,
      positions,
      substitutions,
      mentality = MENTALITY_BALANCED,
      orders = [],
      roles = {},
    }: {
      formation: number
      positions: LineupPosition[]
      substitutions: LineupSubstitution[]
      mentality?: number
      orders?: LineupOrder[]
      roles?: LineupRoles
    }) => api.put('/v1/user/team/lineup', { formation, positions, substitutions, mentality, orders, ...roles }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.lineup })
      void queryClient.invalidateQueries({ queryKey: queryKeys.opponentPreviews })
      void queryClient.invalidateQueries({ queryKey: queryKeys.lineupRatings })
    },
  })
}

export function useFriendlyDefaultLineup(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.friendlyDefaultLineup,
    queryFn: () => api.get<Lineup>('/v1/user/team/lineup/friendly'),
    enabled,
  })
}

export function useSetFriendlyDefaultLineup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      formation,
      positions,
      substitutions,
      mentality = MENTALITY_BALANCED,
      orders = [],
      roles = {},
    }: {
      formation: number
      positions: LineupPosition[]
      substitutions: LineupSubstitution[]
      mentality?: number
      orders?: LineupOrder[]
      roles?: LineupRoles
    }) => api.put('/v1/user/team/lineup/friendly', { formation, positions, substitutions, mentality, orders, ...roles }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.friendlyDefaultLineup })
      void queryClient.invalidateQueries({ queryKey: queryKeys.opponentPreviews })
      void queryClient.invalidateQueries({ queryKey: queryKeys.lineupRatings })
    },
  })
}

export function useFinances(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.finances,
    queryFn: () => api.get<FinancesResponse>('/v1/user/team/finances'),
    enabled,
  })
}

export function useSetTicketPrice() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (price: number) => api.put('/v1/user/team/stadium/ticket-price', { price }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

export function useRenameStadium() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => api.put('/v1/user/team/stadium/name', { name }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

export function useSetSponsorDeal() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (deal: number) => api.put('/v1/user/team/sponsor-deal', { deal }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

export function useUpgradeStadium() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (seats: number) => api.post<Stadium>('/v1/user/team/stadium/upgrade', { seats }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

// The market lists are the heaviest responses the API sends (every open listing, ~1 MB of JSON),
// and the tabs unmount/remount as the user switches between them - without a staleTime each
// switch refetched the whole list. Every mutation that changes a list invalidates its key, so a
// fresh fetch still happens as soon as anything the user did could have changed it.
const MARKET_LIST_STALE_MS = 30_000

export function useTransferListings(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.transfers,
    queryFn: () => api.get<TransferListing[]>('/v1/transfers'),
    staleTime: MARKET_LIST_STALE_MS,
    enabled,
  })
}

export function useListPlayer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ playerId, askingPrice }: { playerId: number; askingPrice: number }) =>
      api.post(`/v1/user/team/players/${playerId}/list`, { askingPrice }),
    onSuccess: (_data, { playerId }) => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.transfers })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.player(String(playerId)) })
    },
  })
}

export function useUnlistPlayer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.delete(`/v1/user/team/players/${playerId}/list`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.transfers })
    },
  })
}

export function useBuyListing() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (listingId: number) => api.post(`/v1/transfers/${listingId}/buy`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.transfers })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

export function useLoanListings(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.loans,
    queryFn: () => api.get<LoanListing[]>('/v1/loans'),
    staleTime: MARKET_LIST_STALE_MS,
    enabled,
  })
}

export function useListPlayerForLoan() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      playerId,
      durationSeasons,
      loanFee,
      wageContributionPercent,
      buyOptionFee,
    }: {
      playerId: number
      durationSeasons: number
      loanFee?: number
      wageContributionPercent?: number
      buyOptionFee?: number
    }) =>
      api.post(`/v1/user/team/players/${playerId}/loan-list`, {
        durationSeasons,
        loanFee: loanFee ?? 0,
        wageContributionPercent: wageContributionPercent ?? 0,
        buyOptionFee: buyOptionFee ?? 0,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.loans })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
    },
  })
}

// Lets the caller's team make permanent a loaned-in player's move by paying the loan's
// buy-option fee (see player.onLoanBuyOptionFee) - same money movement as buying a listed
// player, so it refreshes the same queries useBuyListing does.
export function useExerciseLoanBuyOption() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.post(`/v1/user/team/players/${playerId}/exercise-loan-buy-option`),
    onSuccess: (_data, playerId) => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
      void queryClient.invalidateQueries({ queryKey: queryKeys.player(String(playerId)) })
    },
  })
}

export function useUnlistPlayerForLoan() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.delete(`/v1/user/team/players/${playerId}/loan-list`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.loans })
    },
  })
}

export function useAcceptLoan() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (listingId: number) => api.post(`/v1/loans/${listingId}/accept`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.loans })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
    },
  })
}

export function useFreeAgents(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.freeAgents,
    queryFn: () => api.get<FreeAgentListing[]>('/v1/free-agents'),
    staleTime: MARKET_LIST_STALE_MS,
    enabled,
  })
}

// The player evaluates the offered wage/years immediately (see backend's SignFreeAgent) and the
// response always carries a verdict, accepted or not - a decline isn't a mutation error, it's a
// normal 200 with accepted: false, so the caller can show the player's actual expectations and
// let the team retry with different terms. A transfer premium (if any) is included when accepted.
export function useSignFreeAgent() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ playerId, wage, years, releaseClause }: { playerId: number; wage: number; years: number; releaseClause?: number }) =>
      api.post<FreeAgentSigningResult>(`/v1/free-agents/${playerId}/sign`, { wage, years, releaseClause }),
    onSuccess: (result) => {
      if (result.accepted) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.freeAgents })
        void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      }
    },
  })
}

// The player evaluates the offer immediately (see backend's MakeContractRenewalOffer) and the
// response always carries a verdict, accepted or not - a decline isn't a mutation error, it's a
// normal 200 with accepted: false, so the caller can show the player's actual expectations and
// let the team retry with different terms.
export function useRenewContract() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ playerId, wage, years, releaseClause }: { playerId: number; wage: number; years: number; releaseClause?: number }) =>
      api.post<ContractRenewalOffer>(`/v1/user/team/players/${playerId}/renew-contract`, { wage, years, releaseClause }),
    onSuccess: (offer) => {
      if (offer.accepted) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
        // A renewal cancels the pending pre-contract offers on him.
        void queryClient.invalidateQueries({ queryKey: queryKeys.preContractsReceived })
      }
    },
  })
}

export function useReleasePlayer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.post(`/v1/user/team/players/${playerId}/release`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
      void queryClient.invalidateQueries({ queryKey: queryKeys.freeAgents })
    },
  })
}

// The caller's own team's youth academy ("cantera") pool - a manager may promote at most one
// prospect per real calendar week (see usePromoteFromAcademy and backend common.PromoteFromAcademy).
export function useAcademy() {
  return useQuery({
    queryKey: queryKeys.academy,
    queryFn: () => api.get<AcademyOverview>('/v1/user/team/academy'),
  })
}

export function usePromoteFromAcademy() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.post(`/v1/user/team/academy/${playerId}/promote`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.academy })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

export function useAvailableTrainers(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.availableTrainers,
    queryFn: () => api.get<Trainer[]>('/v1/trainers'),
    enabled,
  })
}

export function useTeamTrainer(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.teamTrainer,
    queryFn: () => api.get<Trainer | null>('/v1/trainers/mine'),
    enabled,
  })
}

export function useHireTrainer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (trainerId: number) => api.post(`/v1/trainers/${trainerId}/hire`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.availableTrainers })
      void queryClient.invalidateQueries({ queryKey: queryKeys.teamTrainer })
    },
  })
}

export function useFireTrainer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (trainerId: number) => api.post(`/v1/trainers/${trainerId}/fire`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.availableTrainers })
      void queryClient.invalidateQueries({ queryKey: queryKeys.teamTrainer })
    },
  })
}

export function useLatestCupId(country: string | undefined) {
  return useQuery({
    queryKey: queryKeys.latestCup(country ?? ''),
    queryFn: () => api.get<{ cupId: number }>(`/v1/cups/latest/${country}`),
    enabled: !!country,
  })
}

// The latest division cup of a league (openspec/specs/domestic-cups): a league whose tier did not
// fit in the national cup plays one. 404 (no data) for a league that never had one.
export function useLatestDivisionCupId(leagueId: number | undefined) {
  return useQuery({
    queryKey: queryKeys.latestDivisionCup(leagueId ?? 0),
    queryFn: () => api.get<{ cupId: number }>(`/v1/cups/latest-division/${leagueId}`),
    enabled: !!leagueId,
    retry: false,
  })
}

// LatestCupId's international-cup counterpart (issue #64) - region comes from regionForCountry
// (see components/avatar/traits.ts), applied to the logged-in user's own country.
export function useLatestInternationalCupId(region: string | undefined) {
  return useQuery({
    queryKey: queryKeys.latestInternationalCup(region ?? ''),
    queryFn: () => api.get<{ cupId: number }>(`/v1/cups/latest-international/${region}`),
    enabled: !!region,
  })
}

export function useCupDetails(cupId: number | undefined) {
  return useQuery({
    queryKey: queryKeys.cup(String(cupId ?? '')),
    queryFn: () => api.get<CupDetails>(`/v1/cups/${cupId}`),
    enabled: cupId !== undefined,
  })
}

export function useCupTieDetails(tieId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.cupTie(tieId ?? ''),
    queryFn: () => api.get<CupTieDetails>(`/v1/cups/ties/${tieId}`),
    enabled: !!tieId,
    // Same backstop reasoning as useMatchDetails - stop polling once played.
    refetchInterval: (query) => (query.state.data?.played ? false : 5000),
  })
}

export function useCupTieLineup(tieId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.cupTieLineup(tieId ?? ''),
    queryFn: () => api.get<Lineup>(`/v1/cups/ties/${tieId}/lineup`),
    enabled: enabled && !!tieId,
  })
}

export function useSetCupTieLineup(tieId: string | undefined) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      formation,
      positions,
      substitutions,
      mentality = MENTALITY_BALANCED,
      orders = [],
      roles = {},
    }: {
      formation: number
      positions: LineupPosition[]
      substitutions: LineupSubstitution[]
      mentality?: number
      orders?: LineupOrder[]
      roles?: LineupRoles
    }) => api.put(`/v1/cups/ties/${tieId}/lineup`, { formation, positions, substitutions, mentality, orders, ...roles }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.cupTieLineup(tieId ?? '') })
      void queryClient.invalidateQueries({ queryKey: queryKeys.opponentPreviews })
      void queryClient.invalidateQueries({ queryKey: queryKeys.lineupRatings })
    },
  })
}

// useTeamMatches lists a team's full fixture/results history across league, cup, and friendly
// matches, marked by kind - see backend/common.GetTeamMatches.
export function useTeamMatches(teamId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.teamMatches(teamId ?? ''),
    queryFn: () => api.get<TeamMatchSummary[]>(`/v1/teams/team/${teamId}/matches`),
    enabled: !!teamId,
  })
}

// useOpponentPreview loads the preview of one upcoming fixture of the logged-in owner's club -
// see backend handlers.OpponentPreviewHandler. kind is league, cup or friendly. Refused (403/409)
// for a fixture the owner does not play or whose lineup lock has started, so callers only enable
// it for a fixture they know is still open.
export function useOpponentPreview(kind: TeamMatchSummary['kind'], id: string | undefined, enabled = true) {
  return useQuery({
    queryKey: queryKeys.opponentPreview(kind, id ?? ''),
    queryFn: () => api.get<OpponentPreview>(`/v1/teams/preview/${kind}/${id}`),
    enabled: enabled && !!id,
    retry: false,
  })
}

// useLineupRating rates a lineup draft of the logged-in owner's squad (openspec lineup-rating) -
// see backend handlers.RateLineupHandler. Pass null (an empty XI) to skip the request. Positions
// are sorted for the cache key, so the same XI in a different slot order is one cache entry, and
// the previous rating stays on screen while the next one loads.
export function useLineupRating(request: RateLineupRequest | null) {
  const normalized = request && {
    ...request,
    positions: [...request.positions].sort((a, b) => a.position - b.position || a.playerId - b.playerId),
  }
  return useQuery({
    queryKey: queryKeys.lineupRating(normalized ?? { formation: 0, mentality: 0, positions: [], context: { kind: 'default' } }),
    queryFn: () => api.post<LineupRating>('/v1/user/team/lineup/rating', normalized),
    enabled: !!normalized && normalized.positions.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 60_000,
    retry: false,
  })
}

// useBestLineup asks for the best XI of the user's squad in a formation, for a fixture or a default
// lineup (openspec team-lineups "Best XI button") - see backend handlers.BestLineupHandler. It saves
// nothing: the editor puts the answer on the pitch.
export function useBestLineup() {
  return useMutation({
    mutationFn: (request: { formation: number; context: LineupRatingContext }) => api.post<BestLineup>('/v1/user/team/lineup/best', request),
  })
}

// useLiveMatchesOverview polls how many matches are live across the whole world right now, plus
// a suggested one to watch (prioritized toward the top divisions) - see backend
// common.GetLiveMatchesOverview. The 5s refetch interval doubles as the dashboard's auto-rotation
// through suggested matches (each poll asks the backend for a fresh random pick, same as the
// shuffle button) and keeps the suggested match's minute/score-as-of-minute reasonably current.
export function useLiveMatchesOverview(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.liveMatchesOverview,
    queryFn: () => api.get<LiveMatchesOverview>('/v1/teams/matches/live'),
    enabled,
    refetchInterval: 5000,
  })
}

// How often the division live scores refresh while at least one match is not over yet.
export const DIVISION_LIVE_SCORES_POLL_MS = 15_000

// divisionLiveScoresRefetchInterval polls while any entry is not finished, and stops once the list is
// empty or every match has reported full time (openspec division-live-scores "Client polling").
export function divisionLiveScoresRefetchInterval(data: LeagueLiveScore[] | undefined): number | false {
  if (!data || data.length === 0 || data.every((entry) => entry.status === 'finished')) return false
  return DIVISION_LIVE_SCORES_POLL_MS
}

// useDivisionLiveScores loads the broadcast score, minute and state of every league match of a
// division inside its live window - see backend common.GetLeagueLiveScores. Views treat an error as
// "no live scores" and keep what they show without them.
export function useDivisionLiveScores(leagueId: number | string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.divisionLiveScores(leagueId ?? ''),
    queryFn: () => api.get<LeagueLiveScore[]>(`/v1/teams/division/${leagueId}/live`),
    enabled: enabled && !!leagueId,
    refetchInterval: (query) => divisionLiveScoresRefetchInterval(query.state.data),
  })
}

export function useMatchLineup(matchId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.matchLineup(matchId ?? ''),
    queryFn: () => api.get<Lineup>(`/v1/teams/match/${matchId}/lineup`),
    enabled: enabled && !!matchId,
  })
}

export function useSetMatchLineup(matchId: string | undefined) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      formation,
      positions,
      substitutions,
      mentality = MENTALITY_BALANCED,
      orders = [],
      roles = {},
    }: {
      formation: number
      positions: LineupPosition[]
      substitutions: LineupSubstitution[]
      mentality?: number
      orders?: LineupOrder[]
      roles?: LineupRoles
    }) => api.put(`/v1/teams/match/${matchId}/lineup`, { formation, positions, substitutions, mentality, orders, ...roles }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.matchLineup(matchId ?? '') })
      void queryClient.invalidateQueries({ queryKey: queryKeys.opponentPreviews })
      void queryClient.invalidateQueries({ queryKey: queryKeys.lineupRatings })
    },
  })
}

// Polled rather than pushed - there's no live match/event stream yet, so this is the simplest
// way to keep the unread badge reasonably fresh while a user is on the page.
const NOTIFICATIONS_POLL_INTERVAL_MS = 30_000

export function useNotifications(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.notifications,
    queryFn: () => api.get<NotificationsResponse>('/v1/user/notifications'),
    enabled,
    refetchInterval: enabled ? NOTIFICATIONS_POLL_INTERVAL_MS : false,
  })
}

export function useMarkNotificationRead() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (notificationId: number) => api.post(`/v1/user/notifications/${notificationId}/read`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications })
    },
  })
}

export function useMarkAllNotificationsRead() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/user/notifications/read-all'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications })
    },
  })
}

export function useDeleteNotification() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (notificationId: number) => api.delete(`/v1/user/notifications/${notificationId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications })
    },
  })
}

export function useDeleteAllNotifications() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.delete('/v1/user/notifications'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications })
    },
  })
}

export function useNotificationPreferences(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.notificationPreferences,
    queryFn: () => api.get<NotificationPreferences>('/v1/user/notification-preferences'),
    enabled,
  })
}

export function useSetNotificationPreferences() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (prefs: NotificationPreferences) => api.put('/v1/user/notification-preferences', prefs),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.notificationPreferences })
    },
  })
}

// Syncs a logged-in user's chosen UI language to the backend (see LanguageSwitcher), so
// email/push notification delivery can render in that language too - see
// common.deliverExternalNotifications. Fire-and-forget: nothing client-side depends on the
// result, so failures aren't surfaced beyond the console.
export function useSetUserLanguage() {
  return useMutation({
    mutationFn: (language: SupportedLanguage) => api.put('/v1/user/language', { language }),
  })
}

// Requests notification permission and registers this browser for push (see
// pushNotifications.subscribeToPush) - the caller (NotificationBell) only flips the pushEnabled
// preference on once this resolves, so a denied permission or a subscribe failure leaves it off.
export function useSubscribeToPush() {
  return useMutation({
    mutationFn: async () => {
      const subscription = await subscribeToPush()
      return api.post('/v1/user/push-subscriptions', subscription)
    },
  })
}

// Unsubscribes this browser from push and tells the backend to drop it (see
// pushNotifications.unsubscribeFromPush) - a no-op, but not an error, if it was never subscribed
// in the first place.
export function useUnsubscribeFromPush() {
  return useMutation({
    mutationFn: async () => {
      const endpoint = await unsubscribeFromPush()
      if (!endpoint) {
        return
      }
      await api.delete('/v1/user/push-subscriptions', { endpoint })
    },
  })
}

export function useAdminOverview(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.adminOverview,
    queryFn: () => api.get<AdminOverview>('/v1/admin/overview'),
    enabled,
  })
}

export function useAdminUsers(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.adminUsers,
    queryFn: () => api.get<AdminUserSummary[]>('/v1/admin/users'),
    enabled,
  })
}

// An admin erases another user's account (an erasure request received outside the app).
export function useAdminDeleteUser() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (userId: number) => api.delete(`/v1/admin/users/${userId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminUsers })
    },
  })
}

export function useSetUserAdmin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ userId, isAdmin }: { userId: number; isAdmin: boolean }) =>
      api.put(`/v1/admin/users/${userId}/admin`, { isAdmin }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminUsers })
    },
  })
}

export function useAdminWorldConfig(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.adminWorldConfig,
    queryFn: () => api.get<{ tiers: TierConfig[] }>('/v1/admin/world-config'),
    enabled,
  })
}

// A structure save that would dissolve CPU teams answers 409 until it is sent again with
// confirmDissolve (see dissolveCountsOf).
export function useSetWorldConfig() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ tiers, confirmDissolve = false }: { tiers: TierConfig[]; confirmDissolve?: boolean }) =>
      api.put('/v1/admin/world-config', { tiers, confirmDissolve }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminWorldConfig })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

// Gives an active country its own structure (same 409 confirmation as useSetWorldConfig).
export function useAdminSetCountryStructure() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ code, tiers, confirmDissolve = false }: { code: string; tiers: TierConfig[]; confirmDissolve?: boolean }) =>
      api.put(`/v1/admin/countries/${code}/structure`, { tiers, confirmDissolve }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminCountries })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

// Puts an active country back on the global structure (same 409 confirmation).
export function useAdminClearCountryStructure() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ code, confirmDissolve = false }: { code: string; confirmDissolve?: boolean }) =>
      api.delete(`/v1/admin/countries/${code}/structure${confirmDissolve ? '?confirmDissolve=true' : ''}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminCountries })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

// dissolveCountsOf reads the CPU teams per country a refused structure save would dissolve (its
// 409 body), or null for any other error.
export function dissolveCountsOf(error: unknown): Record<string, number> | null {
  if (!(error instanceof ApiError) || error.status !== 409) {
    return null
  }
  const dissolve = (error.body as { dissolve?: Record<string, number> } | undefined)?.dissolve
  return dissolve && typeof dissolve === 'object' ? dissolve : null
}

export function useAdminRecreateLeagues() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/admin/recreate-leagues'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminUsers })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminCountries })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminLeagues })
    },
  })
}

export function useAdminCountries(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.adminCountries,
    queryFn: () => api.get<CountryStatus[]>('/v1/admin/countries'),
    enabled,
  })
}

export function useAdminAddCountry() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ code, kickoffHour, kickoffMinute }: { code: string; kickoffHour?: number; kickoffMinute?: number }) =>
      api.post('/v1/admin/countries', { code, kickoffHour, kickoffMinute }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminCountries })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminLeagues })
    },
  })
}

export function useAdminLeagues(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.adminLeagues,
    queryFn: () => api.get<AdminLeagueInfo[]>('/v1/admin/leagues'),
    enabled,
  })
}

// Adds one world-config tier's division to a country that's already active (issue #68) - either
// with this season's fixtures generated and backfilled to match the rest of the country
// (withMatches: true), or as teams only, joining at the next season rollover like every other
// league does (withMatches: false). See handlers.AdminAddDivisionHandler.
export function useAdminAddDivision() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ country, tier, withMatches }: { country: string; tier: number; withMatches: boolean }) =>
      api.post(`/v1/admin/countries/${country}/divisions`, { tier, withMatches }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminLeagues })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

// Re-dates one active country's unplayed league matches onto its leagues' effective schedules,
// starting from the next slot after now - for fixtures dated further out than they should be.
// See handlers.AdminRescheduleCountryHandler.
export function useAdminRescheduleCountry() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (country: string) => api.post(`/v1/admin/countries/${country}/reschedule`, {}),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminSetCountryKickoff() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ country, hour, minute }: { country: string; hour: number; minute: number }) =>
      api.put(`/v1/admin/countries/${country}/kickoff`, { hour, minute }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminCountries })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminLeagues })
    },
  })
}

export function useSetLeagueSchedule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ leagueId, schedule }: { leagueId: number; schedule: MatchSchedule }) =>
      api.put(`/v1/admin/leagues/${leagueId}/schedule`, schedule),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminLeagues })
    },
  })
}

export function useClearLeagueSchedule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (leagueId: number) => api.delete(`/v1/admin/leagues/${leagueId}/schedule`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminLeagues })
    },
  })
}

export function useAdminSimulateNow() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/admin/simulate'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminFinishStuckMatches() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () =>
      api.post<FinishStuckMatchesResult>('/v1/admin/finish-stuck-matches'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminAdvanceSeason() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/admin/advance-season'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminPayWagesNow() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/admin/pay-wages'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminInjectFreeAgentsNow() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/v1/admin/inject-free-agents'),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
      void queryClient.invalidateQueries({ queryKey: queryKeys.freeAgents })
    },
  })
}

export function useAdminAdjustBudget() {
  return useMutation({
    mutationFn: ({ teamId, amount, description }: { teamId: number; amount: number; description: string }) =>
      api.post(`/v1/admin/teams/${teamId}/budget`, { amount, description }),
  })
}

export function useAdminInjectAllTeamsBudget() {
  return useMutation({
    mutationFn: ({ amount, description }: { amount: number; description: string }) =>
      api.post<{ message: string; teamsAffected: number }>('/v1/admin/teams/inject-all', { amount, description }),
  })
}

export function useAdminSetAiLevel() {
  return useMutation({
    mutationFn: ({ teamId, aiLevel }: { teamId: number; aiLevel: number }) =>
      api.put(`/v1/admin/teams/${teamId}/ai-level`, { aiLevel }),
  })
}

export function useTransferWindowStatus(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.transferWindow,
    queryFn: () => api.get<{ open: boolean }>('/v1/transfers/window'),
    enabled,
  })
}

// The transfer market's activity panel (issue #72) - see backend common.GetTransferMarketStats.
export function useTransferMarketStats(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.transferMarketStats,
    queryFn: () => api.get<TransferMarketStats>('/v1/transfers/stats'),
    enabled,
    // The offers-in-the-last-hour/24h counters age out purely with the passage of time, not with
    // any action the viewer takes on this page - without a poll, a manager who parks on the
    // transfer market page would see a stale "1 last hour" long after that offer has aged out.
    refetchInterval: 60_000,
  })
}

export function useOffersReceived(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.offersReceived,
    queryFn: () => api.get<TransferOffer[]>('/v1/offers/received'),
    enabled,
  })
}

export function useOffersSent(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.offersSent,
    queryFn: () => api.get<TransferOffer[]>('/v1/offers/sent'),
    enabled,
  })
}

// The player evaluates the offered personal terms (wage/years) immediately, before the offer
// ever reaches the selling club (see backend's MakeTransferOffer) - a decline isn't a mutation
// error, it's a normal 200 with accepted: false, so the caller can show the player's actual
// expectations and let the buyer retry with better terms.
export function useMakeOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ playerId, amount, wage, years, releaseClause }: { playerId: number; amount: number; wage: number; years: number; releaseClause?: number }) =>
      api.post<TransferOfferResult>('/v1/offers', { playerId, amount, wage, years, releaseClause }),
    onSuccess: (result) => {
      if (result.accepted) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.offersSent })
      }
    },
  })
}

export function usePreContractsReceived(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.preContractsReceived,
    queryFn: () => api.get<PreContractOffer[]>('/v1/pre-contracts/received'),
    enabled,
  })
}

export function usePreContractMarket(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.preContractMarket,
    queryFn: () => api.get<PreContractMarketEntry[]>('/v1/pre-contracts/market'),
    enabled,
  })
}

export function usePreContractsSent(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.preContractsSent,
    queryFn: () => api.get<PreContractOffer[]>('/v1/pre-contracts/sent'),
    enabled,
  })
}

// Like useMakeOffer: the player judges the terms at once, and a refusal is a normal 200 with
// accepted: false carrying the wage he would accept to leave his club.
export function useMakePreContractOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ playerId, wage, years, releaseClause }: { playerId: number; wage: number; years: number; releaseClause?: number }) =>
      api.post<PreContractOfferResult>('/v1/pre-contracts', { playerId, wage, years, releaseClause }),
    onSuccess: (result) => {
      if (result.accepted) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.preContractsSent })
        void queryClient.invalidateQueries({ queryKey: queryKeys.preContractMarket })
      }
    },
  })
}

export function useWithdrawPreContractOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerId: number) => api.delete(`/v1/pre-contracts/${offerId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.preContractsSent })
    },
  })
}

// Pays another club's player's release clause and signs him at once (backend PayReleaseClause): a
// refusal of the personal terms is a normal 200 with accepted: false and what he wants.
export function usePayReleaseClause() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ playerId, wage, years, releaseClause }: { playerId: number; wage: number; years: number; releaseClause?: number }) =>
      api.post<ReleaseClauseResult>('/v1/release-clauses', { playerId, wage, years, releaseClause }),
    onSuccess: (result) => {
      if (result.accepted) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      }
    },
  })
}

export function useWithdrawOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerId: number) => api.delete(`/v1/offers/${offerId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.offersSent })
    },
  })
}

export function useRejectOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerId: number) => api.post(`/v1/offers/${offerId}/reject`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.offersReceived })
    },
  })
}

export function useAcceptOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerId: number) => api.post(`/v1/offers/${offerId}/accept`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.offersReceived })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
      // Accepting an offer also drops the player's transfer/loan listing server-side.
      void queryClient.invalidateQueries({ queryKey: queryKeys.transfers })
      void queryClient.invalidateQueries({ queryKey: queryKeys.loans })
    },
  })
}

// One counter-offer round (openspec/specs/transfer-negotiation): the seller answers an offer with
// a higher fee, then the buyer accepts it (the transfer completes at that fee) or declines it.
export function useCounterOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ offerId, amount }: { offerId: number; amount: number }) => api.post(`/v1/offers/${offerId}/counter`, { amount }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.offersReceived })
    },
  })
}

export function useAcceptCounterOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerId: number) => api.post(`/v1/offers/${offerId}/accept-counter`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.offersSent })
      void queryClient.invalidateQueries({ queryKey: queryKeys.userTeam })
      void queryClient.invalidateQueries({ queryKey: queryKeys.finances })
    },
  })
}

export function useDeclineCounterOffer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerId: number) => api.post(`/v1/offers/${offerId}/decline-counter`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.offersSent })
    },
  })
}

export function useFriendlyChallengesReceived(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.friendlyChallengesReceived,
    queryFn: () => api.get<FriendlyChallenge[]>('/v1/friendlies/challenges/received'),
    enabled,
  })
}

export function useFriendlyChallengesSent(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.friendlyChallengesSent,
    queryFn: () => api.get<FriendlyChallenge[]>('/v1/friendlies/challenges/sent'),
    enabled,
  })
}

export function useUpcomingFriendlies(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.upcomingFriendlies,
    queryFn: () => api.get<FriendlyMatch[]>('/v1/friendlies/upcoming'),
    enabled,
  })
}

export function useRecentFriendlies(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.recentFriendlies,
    queryFn: () => api.get<FriendlyMatch[]>('/v1/friendlies/recent'),
    enabled,
  })
}

// The current international round (see backend common.GetNationalTeamRound): every national-team
// fixture still to play plus those of the last day, broadcast-safe. Polls every 30 s while a match
// is live or about to start, every 5 min otherwise.
export function useNationalTeamRound(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.nationalTeamRound,
    queryFn: () => api.get<NationalMatch[]>('/v1/national-teams/round'),
    enabled,
    refetchInterval: (query) => nationalRoundPollMs(query.state.data),
  })
}

const NATIONAL_ROUND_FAST_POLL_MS = 30_000
const NATIONAL_ROUND_SLOW_POLL_MS = 5 * 60_000
const NATIONAL_ROUND_DUE_SOON_MS = 15 * 60_000

export function nationalRoundPollMs(matches: NationalMatch[] | undefined, now = Date.now()): number {
  const busy = (matches ?? []).some(
    (m) => m.status === 'live' || (m.status === 'scheduled' && new Date(m.kickoff).getTime() - now < NATIONAL_ROUND_DUE_SOON_MS),
  )
  return busy ? NATIONAL_ROUND_FAST_POLL_MS : NATIONAL_ROUND_SLOW_POLL_MS
}

// Finished national-team results, newest first, one page of 25 at a time (see backend
// common.GetNationalTeamResults); country limits them to that country's national team.
export function useNationalTeamResults(country: string | undefined, enabled: boolean) {
  return useInfiniteQuery({
    queryKey: queryKeys.nationalTeamResults(country ?? ''),
    queryFn: ({ pageParam }) => {
      const params = new URLSearchParams({ page: String(pageParam) })
      if (country) params.set('country', country)
      return api.get<NationalTeamResultsPage>(`/v1/national-teams/results?${params.toString()}`)
    },
    initialPageParam: 0,
    getNextPageParam: (lastPage, allPages) => (lastPage.hasMore ? allPages.length : undefined),
    enabled,
  })
}

// Every World Cup with its champion, newest first - the roll of honour.
export function useWorldCupHistory(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.worldCupHistory,
    queryFn: () => api.get<WorldCup[]>('/v1/national-teams/world-cups'),
    enabled,
  })
}

// The most recently started World Cup - groups/standings/fixtures, plus (once the group stage is
// done) its knockout cup id, fetched separately via the existing useCupDetails(cupId).
export function useCurrentWorldCup(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.currentWorldCup,
    queryFn: () => api.get<CurrentWorldCup>('/v1/national-teams/world-cup/current'),
    enabled,
    retry: false,
  })
}

export function useChallengeToFriendly() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      opponentTeamId,
      proposedKickoff,
      challengerIsHome,
    }: {
      opponentTeamId: number
      proposedKickoff?: string
      challengerIsHome?: boolean
    }) => api.post('/v1/friendlies/challenges', { opponentTeamId, proposedKickoff, challengerIsHome }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.friendlyChallengesSent })
    },
  })
}

export function useAcceptFriendlyChallenge() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ challengeId, kickoff }: { challengeId: number; kickoff: string }) =>
      api.post(`/v1/friendlies/challenges/${challengeId}/accept`, { kickoff }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.friendlyChallengesReceived })
      void queryClient.invalidateQueries({ queryKey: queryKeys.upcomingFriendlies })
    },
  })
}

export function useFriendlySchedule(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.friendlySchedule,
    queryFn: () => api.get<FriendlySchedule>('/v1/friendlies/schedule'),
    enabled,
  })
}

export function useFriendlyMatch(id: string | undefined) {
  return useQuery({
    queryKey: queryKeys.friendlyMatch(id ?? ''),
    queryFn: () => api.get<FriendlyMatch>(`/v1/friendlies/${id}`),
    enabled: !!id,
  })
}

export function useFriendlyLineup(id: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.friendlyLineup(id ?? ''),
    queryFn: () => api.get<Lineup>(`/v1/friendlies/${id}/lineup`),
    enabled: enabled && !!id,
  })
}

export function useSetFriendlyLineup(id: string | undefined) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      formation,
      positions,
      substitutions,
      mentality = MENTALITY_BALANCED,
      orders = [],
      roles = {},
    }: {
      formation: number
      positions: LineupPosition[]
      substitutions: LineupSubstitution[]
      mentality?: number
      orders?: LineupOrder[]
      roles?: LineupRoles
    }) => api.put(`/v1/friendlies/${id}/lineup`, { formation, positions, substitutions, mentality, orders, ...roles }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.friendlyLineup(id ?? '') })
      void queryClient.invalidateQueries({ queryKey: queryKeys.opponentPreviews })
      void queryClient.invalidateQueries({ queryKey: queryKeys.lineupRatings })
    },
  })
}

export function useRejectFriendlyChallenge() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (challengeId: number) => api.post(`/v1/friendlies/challenges/${challengeId}/reject`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.friendlyChallengesReceived })
    },
  })
}

export function useWithdrawFriendlyChallenge() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (challengeId: number) => api.delete(`/v1/friendlies/challenges/${challengeId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.friendlyChallengesSent })
    },
  })
}

export function useAdminSetMaxFriendliesPerWeek() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (maxFriendliesPerWeek: number) => api.put('/v1/admin/max-friendlies-per-week', { maxFriendliesPerWeek }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminSetFreeAgentInjectionsPerWeek() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (freeAgentInjectionsPerWeek: number) => api.put('/v1/admin/free-agent-injections-per-week', { freeAgentInjectionsPerWeek }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminSetOfferNegotiationWindow() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (offerNegotiationWindowMinutes: number) => api.put('/v1/admin/offer-negotiation-window', { offerNegotiationWindowMinutes }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminSetInstantArchive() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (settings: { enabled: boolean; keepSeasons: number }) => api.put('/v1/admin/instant-archive', settings),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminSetFriendlyInstantRetention() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (keepDays: number) => api.put('/v1/admin/friendly-instant-retention', { keepDays }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useAdminSetFriendlySchedule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (weekdaysMask: number) => api.put('/v1/admin/friendly-schedule', { weekdaysMask }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useSetTransferWindow() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (open: boolean) => api.put('/v1/admin/transfer-window', { open }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.transferWindow })
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useSetMatchSchedule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (schedule: { weekdaysMask: number; hour: number; minute: number }) =>
      api.put('/v1/admin/match-schedule', schedule),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.adminOverview })
    },
  })
}

export function useMyGroups(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.myGroups,
    queryFn: () => api.get<Group[]>('/v1/groups/mine'),
    enabled,
  })
}

export function useGroupDetails(groupId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.group(groupId ?? ''),
    queryFn: () => api.get<GroupDetails>(`/v1/groups/${groupId}`),
    enabled: enabled && !!groupId,
  })
}

export function useCreateGroup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (name: string) => api.post<Group>('/v1/groups', { name }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.myGroups })
    },
  })
}

export function useJoinGroup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (inviteCode: string) => api.post<Group>('/v1/groups/join', { inviteCode }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.myGroups })
    },
  })
}

export function useLeaveGroup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (groupId: number) => api.post(`/v1/groups/${groupId}/leave`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.myGroups })
    },
  })
}

export function useDeleteGroup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (groupId: number) => api.delete(`/v1/groups/${groupId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.myGroups })
    },
  })
}

// The club's watchlist (openspec player-watchlist): loaded once and shared by every star toggle
// (see WatchToggle) and the transfer market's Watchlist tab.
export function useWatchlist(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.watchlist,
    queryFn: () => api.get<WatchlistEntry[]>('/v1/user/watchlist'),
    staleTime: MARKET_LIST_STALE_MS,
    enabled,
  })
}

export function useWatchPlayer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.put(`/v1/user/watchlist/${playerId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.watchlist })
    },
  })
}

export function useUnwatchPlayer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (playerId: number) => api.delete(`/v1/user/watchlist/${playerId}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.watchlist })
    },
  })
}

// A club's top rivals (openspec rivalries "Rivalry visibility") - pairs with a level, highest first.
export function useTeamRivalries(teamId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.teamRivalries(teamId ?? ''),
    queryFn: () => api.get<TeamRivalry[]>(`/v1/teams/team/${teamId}/rivalries`),
    enabled: !!teamId,
  })
}

const MAINTENANCE_POLL_MS = 20_000
const MAINTENANCE_ADMIN_POLL_MS = 60_000
// Players come back spread over this long, not all in the same second.
const MAINTENANCE_RETURN_SPREAD_MS = 10_000

// Whether the game is under maintenance. Read once on load; players then learn that one started from
// the first request it refuses (see app/queryClient.ts), admins by asking every minute. While it
// lasts it is asked every 20 seconds, and when it ends everything else is loaded again.
export function useMaintenance(isAdmin: boolean) {
  const queryClient = useQueryClient()
  return useQuery({
    queryKey: queryKeys.maintenance,
    queryFn: async (): Promise<MaintenanceStatus> => {
      const status = await api.get<MaintenanceStatus>('/v1/maintenance')
      const wasActive = queryClient.getQueryData<MaintenanceStatus>(queryKeys.maintenance)?.active
      if (wasActive && !status.active) {
        if (!isAdmin) {
          await new Promise((resolve) => setTimeout(resolve, Math.random() * MAINTENANCE_RETURN_SPREAD_MS))
        }
        void queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] !== queryKeys.maintenance[0] })
      }
      return status
    },
    retry: false,
    staleTime: MAINTENANCE_POLL_MS,
    refetchOnWindowFocus: true,
    refetchInterval: (query) => (query.state.data?.active ? MAINTENANCE_POLL_MS : isAdmin ? MAINTENANCE_ADMIN_POLL_MS : false),
  })
}

// The database's size. The first load may be a minute old; every later one measures again.
export function useAdminStorage() {
  const queryClient = useQueryClient()
  return useQuery({
    queryKey: queryKeys.adminStorage,
    queryFn: () => {
      const again = queryClient.getQueryData(queryKeys.adminStorage) !== undefined
      return api.get<StorageInfo>(`/v1/admin/storage${again ? '?fresh=true' : ''}`)
    },
  })
}

export function useAdminMaintenance() {
  return useQuery({
    queryKey: queryKeys.adminMaintenance,
    queryFn: () => api.get<AdminMaintenance>('/v1/admin/maintenance'),
    refetchInterval: (query) => (query.state.data?.active ? 3_000 : false),
  })
}

/** How many matches kick off within `minutes`: the ones a maintenance that long would delay. */
export function fetchMaintenanceFixtures(minutes: number): Promise<number> {
  return api.get<{ fixtures: number }>(`/v1/admin/maintenance/fixtures?minutes=${minutes}`).then((r) => r.fixtures)
}

// Starting, moving the end and ending all answer with the new status.
function useChangeMaintenance<Args>(mutationFn: (args: Args) => Promise<MaintenanceStatus>) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn,
    onSuccess: (status) => queryClient.setQueryData(queryKeys.maintenance, status),
    // Also after an error: another admin may have changed it meanwhile.
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.adminMaintenance }),
  })
}

export function useStartMaintenance() {
  return useChangeMaintenance((minutes: number) => api.post<MaintenanceStatus>('/v1/admin/maintenance', { minutes }))
}

export function useSetMaintenanceEnd() {
  return useChangeMaintenance((minutes: number) => api.put<MaintenanceStatus>('/v1/admin/maintenance', { minutes }))
}

export function useEndMaintenance() {
  return useChangeMaintenance<void>(() => api.delete<MaintenanceStatus>('/v1/admin/maintenance'))
}

export function useQueueMaintenanceTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (task: MaintenanceTaskRequest) => api.post('/v1/admin/maintenance/tasks', task),
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.adminMaintenance }),
  })
}

export function useCancelMaintenanceTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (taskId: number) => api.delete(`/v1/admin/maintenance/tasks/${taskId}`),
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.adminMaintenance }),
  })
}
