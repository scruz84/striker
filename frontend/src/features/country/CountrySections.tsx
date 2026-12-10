import { useState, type ReactNode } from 'react'
import EmojiEventsOutlinedIcon from '@mui/icons-material/EmojiEventsOutlined'
import FlagOutlinedIcon from '@mui/icons-material/FlagOutlined'
import GroupsOutlinedIcon from '@mui/icons-material/GroupsOutlined'
import HistoryEduOutlinedIcon from '@mui/icons-material/HistoryEduOutlined'
import LeaderboardOutlinedIcon from '@mui/icons-material/LeaderboardOutlined'
import MilitaryTechOutlinedIcon from '@mui/icons-material/MilitaryTechOutlined'
import PersonOutlineIcon from '@mui/icons-material/PersonOutlined'
import TableRowsOutlinedIcon from '@mui/icons-material/TableRowsOutlined'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import Link from '@mui/material/Link'
import Paper from '@mui/material/Paper'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import Tab from '@mui/material/Tab'
import Tabs from '@mui/material/Tabs'
import ToggleButton from '@mui/material/ToggleButton'
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup'
import Typography from '@mui/material/Typography'
import { Link as RouterLink } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useCountryLeaders, useCountryNationals, useCountryTransfers, useDivisionDetails, useUserTeam } from '../../api/hooks'
import {
  AWARD_GOLDEN_BOOT,
  type CountryLeadersCategory,
  type CountryNationalTeam,
  type CountryOverview,
  type CountryPlayerLine,
  type LeagueDirectoryEntry,
} from '../../api/types'
import { CountryFlag } from '../../components/CountryFlag'
import { EmptyState } from '../../components/EmptyState'
import { PlayerNameLink } from '../../components/PlayerNameLink'
import { TeamNameLink } from '../../components/TeamNameLink'
import { formatDivisionName } from '../../utils/divisionName'
import { formatCurrency } from '../../utils/formatCurrency'
import { ClassificationTable, hideStillLiveResults } from '../division/DivisionDetailsPage'
import { zoneFor, zonesLegend } from '../division/zones'
import { RecentTransfersPanel } from '../leagues/RecentLeagueTransfers'
import { NationalMatchRow } from '../nationalteams/NationalMatchRow'
import { BestXiCard } from '../stats/BestXiCard'
import { leaguesByTier, worldCupStageKey } from './countryPage'

const RANK_COLORS = ['#D4AF37', '#A8A9AD', '#B08D57'] as const
const LIST_PREVIEW = 5

/** The card every country page section sits in: an icon, a title and an optional link. */
function SectionCard({ icon, title, action, children }: { icon: ReactNode; title: string; action?: ReactNode; children: ReactNode }) {
  return (
    <Paper variant="outlined" component="section" aria-label={title}>
      <Stack direction="row" spacing={1} sx={{ alignItems: 'center', px: 2, pt: 1.5, pb: 1, minHeight: 44 }}>
        <Box sx={{ color: 'primary.main', display: 'inline-flex' }}>{icon}</Box>
        <Typography variant="subtitle1" component="h2" sx={{ fontWeight: 700, flexGrow: 1, minWidth: 0 }} noWrap>
          {title}
        </Typography>
        {action}
      </Stack>
      {children}
    </Paper>
  )
}

function CardLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link
      component={RouterLink}
      to={to}
      underline="hover"
      variant="body2"
      sx={{ flexShrink: 0, display: 'inline-flex', alignItems: 'center', minHeight: 44, px: 0.5 }}
    >
      {children}
    </Link>
  )
}

function SubHeading({ children }: { children: ReactNode }) {
  return (
    <Typography variant="overline" component="h3" color="text.secondary" sx={{ display: 'block', px: 2, pt: 1, lineHeight: 2 }}>
      {children}
    </Typography>
  )
}

function RankBadge({ index }: { index: number }) {
  const rankColor = RANK_COLORS[index]
  return (
    <Box
      sx={{
        width: 22,
        height: 22,
        flexShrink: 0,
        borderRadius: '50%',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        typography: 'chipLabel',
        fontWeight: 700,
        bgcolor: rankColor ?? 'action.selected',
        color: rankColor ? '#fff' : 'text.secondary',
      }}
    >
      {index + 1}
    </Box>
  )
}

const rowDivider = <Box sx={{ borderBottom: '1px solid', borderColor: 'divider' }} />

/** Top-flight standings: one tab per tier-1 group, each with the division page's table and its
 * team of the week (openspec country-page "Top-flight standings"). */
export function TopFlightSection({ leagues }: { leagues: LeagueDirectoryEntry[] }) {
  const { t } = useTranslation()
  const [selected, setSelected] = useState(0)
  if (leagues.length === 0) {
    return (
      <SectionCard icon={<TableRowsOutlinedIcon fontSize="small" />} title={t('country.standings.title')}>
        <EmptyState compact title={t('country.standings.empty')} />
      </SectionCard>
    )
  }
  const league = leagues[Math.min(selected, leagues.length - 1)]
  return (
    <Stack spacing={2}>
      <SectionCard
        icon={<TableRowsOutlinedIcon fontSize="small" />}
        title={t('country.standings.title')}
        action={<CardLink to={`/division/${league.leagueId}`}>{t('country.standings.viewDivision')}</CardLink>}
      >
        {leagues.length > 1 && (
          <Tabs
            value={league.leagueId}
            onChange={(_event, value: number) => setSelected(leagues.findIndex((l) => l.leagueId === value))}
            variant="scrollable"
            scrollButtons="auto"
            sx={{ px: 1, borderBottom: 1, borderColor: 'divider' }}
          >
            {leagues.map((l) => (
              <Tab key={l.leagueId} value={l.leagueId} label={formatDivisionName(t, l.name)} sx={{ minHeight: 44 }} />
            ))}
          </Tabs>
        )}
        <Box sx={{ p: { xs: 1, sm: 2 } }}>
          <TopFlightTable leagueId={String(league.leagueId)} />
        </Box>
      </SectionCard>
      <BestXiCard key={league.leagueId} leagueId={String(league.leagueId)} />
    </Stack>
  )
}

function TopFlightTable({ leagueId }: { leagueId: string }) {
  const { data: division, isLoading } = useDivisionDetails(leagueId)
  const { data: userTeam } = useUserTeam(true)
  if (isLoading || !division) {
    return <Skeleton variant="rectangular" height={240} sx={{ borderRadius: 1 }} />
  }
  // Results still on air are reverted, exactly as on the division page.
  const positions = hideStillLiveResults(division.classification.positions, division.previousWeekMatches)
  const rowCount = positions.filter((row) => row.teamId !== 0).length
  return (
    <ClassificationTable
      positions={positions}
      myTeamId={userTeam?.team.id}
      zoneOf={(row) => zoneFor(row.position, rowCount, division.zones)}
      legend={zonesLegend(division.zones)}
    />
  )
}

/** A player row of the players-of-the-year and national-players lists. */
function PlayerLineRow({ index, line, value, extra }: { index: number; line: CountryPlayerLine; value: string; extra?: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', px: 2, py: 1 }}>
      <RankBadge index={index} />
      <Box sx={{ flexGrow: 1, minWidth: 0 }}>
        <Typography variant="body2" noWrap sx={{ fontWeight: 600 }}>
          <CountryFlag code={line.birthCountry} height={14} marginRight={0.5} />
          <PlayerNameLink playerId={line.playerId}>
            {line.firstName} {line.lastName}
          </PlayerNameLink>
          {extra}
        </Typography>
        <Typography variant="caption" color="text.secondary" noWrap sx={{ display: 'block' }}>
          <TeamNameLink teamId={line.teamId}>{line.teamName}</TeamNameLink>
          {' · '}
          {formatDivisionName(t, line.leagueName, { short: true })}
          {' · '}
          {t('stats.leaders.appearances', { count: line.appearances })}
        </Typography>
      </Box>
      <Typography variant="body2" sx={{ fontWeight: 700, whiteSpace: 'nowrap' }}>
        {value}
      </Typography>
    </Stack>
  )
}

function ExpandableList<T>({ items, render }: { items: T[]; render: (item: T, index: number) => ReactNode }) {
  const { t } = useTranslation()
  const [showAll, setShowAll] = useState(false)
  const visible = showAll ? items : items.slice(0, LIST_PREVIEW)
  return (
    <>
      <Stack divider={rowDivider}>{visible.map(render)}</Stack>
      {items.length > LIST_PREVIEW && (
        <Box sx={{ p: 1, textAlign: 'center' }}>
          <Button onClick={() => setShowAll((current) => !current)}>
            {showAll ? t('common.viewLess') : t('division.topScorers.viewAll', { count: items.length })}
          </Button>
        </Box>
      )}
    </>
  )
}

const LEADER_CATEGORIES: CountryLeadersCategory[] = ['goals', 'rating', 'mvp']

function leaderValue(category: CountryLeadersCategory, line: CountryPlayerLine): string {
  if (category === 'rating') return line.averageRating !== undefined ? line.averageRating.toFixed(2) : '-'
  if (category === 'mvp') return String(line.mvpScore)
  return String(line.goals)
}

/** Players of the year across every division of the country (openspec country-page). */
export function CountryLeadersSection({ code }: { code: string }) {
  const { t } = useTranslation()
  const [category, setCategory] = useState<CountryLeadersCategory>('goals')
  const { data, isLoading } = useCountryLeaders(code, category)
  const leaders = Array.isArray(data) ? data : undefined

  return (
    <SectionCard icon={<LeaderboardOutlinedIcon fontSize="small" />} title={t('country.leaders.title')}>
      <Box sx={{ px: 2, pb: 1 }}>
        <ToggleButtonGroup
          exclusive
          size="small"
          fullWidth
          value={category}
          onChange={(_event, value: CountryLeadersCategory | null) => value && setCategory(value)}
          aria-label={t('country.leaders.title')}
        >
          {LEADER_CATEGORIES.map((value) => (
            <ToggleButton key={value} value={value} sx={{ px: 0.5, minHeight: 44 }}>
              {t(`country.leaders.categories.${value}`)}
            </ToggleButton>
          ))}
        </ToggleButtonGroup>
      </Box>
      {isLoading || !leaders ? (
        <Skeleton variant="rectangular" height={100} sx={{ m: 2, borderRadius: 1 }} />
      ) : leaders.length === 0 ? (
        <EmptyState compact title={t(`country.leaders.empty.${category}`)} />
      ) : (
        <ExpandableList
          items={leaders}
          render={(line, index) => <PlayerLineRow key={line.playerId} index={index} line={line} value={leaderValue(category, line)} />}
        />
      )}
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', px: 2, pb: 1.5 }}>
        {t(`country.leaders.notes.${category}`)}
      </Typography>
    </SectionCard>
  )
}

/** The country's best players by this season's league form, wherever they play. */
export function NationalPlayersSection({ code }: { code: string }) {
  const { t } = useTranslation()
  const { data, isLoading } = useCountryNationals(code)
  const nationals = Array.isArray(data) ? data : undefined

  return (
    <SectionCard icon={<PersonOutlineIcon fontSize="small" />} title={t('country.nationals.title')}>
      {isLoading || !nationals ? (
        <Skeleton variant="rectangular" height={100} sx={{ m: 2, borderRadius: 1 }} />
      ) : nationals.length === 0 ? (
        <EmptyState compact title={t('country.nationals.empty')} />
      ) : (
        <ExpandableList
          items={nationals}
          render={(line, index) => (
            <PlayerLineRow
              key={line.playerId}
              index={index}
              line={line}
              value={line.averageRating !== undefined ? line.averageRating.toFixed(2) : '-'}
              extra={
                line.teamCountry && line.teamCountry !== code ? (
                  <Chip
                    size="small"
                    variant="outlined"
                    icon={<CountryFlag code={line.teamCountry} height={10} decorative />}
                    label={t('country.nationals.abroad')}
                    sx={{ ml: 1, height: 18, fontSize: '0.6875rem', '& .MuiChip-icon': { ml: 0.5 } }}
                  />
                ) : null
              }
            />
          )}
        />
      )}
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', px: 2, pb: 1.5 }}>
        {t('country.nationals.note')}
      </Typography>
    </SectionCard>
  )
}

/** Next match, last results, World Cup record and most caps of the national team. */
export function NationalTeamSection({ nationalTeam }: { nationalTeam: CountryNationalTeam | undefined }) {
  const { t } = useTranslation()
  if (!nationalTeam) {
    return (
      <SectionCard icon={<FlagOutlinedIcon fontSize="small" />} title={t('country.nationalTeam.title')}>
        <EmptyState compact title={t('country.nationalTeam.none')} />
      </SectionCard>
    )
  }
  const best = nationalTeam.bestWorldCupFinish
  return (
    <SectionCard
      icon={<FlagOutlinedIcon fontSize="small" />}
      title={t('country.nationalTeam.title')}
      action={<CardLink to={`/team/${nationalTeam.teamId}`}>{t('country.nationalTeam.open')}</CardLink>}
    >
      <SubHeading>{t('country.nationalTeam.next')}</SubHeading>
      <Box sx={{ px: 1 }}>
        {nationalTeam.nextMatch ? (
          <NationalMatchRow match={nationalTeam.nextMatch} />
        ) : (
          <Typography variant="body2" color="text.secondary" sx={{ px: 1, py: 1 }}>
            {t('country.nationalTeam.noNext')}
          </Typography>
        )}
      </Box>
      <SubHeading>{t('country.nationalTeam.recent')}</SubHeading>
      <Box sx={{ px: 1 }}>
        {nationalTeam.recentResults.length === 0 ? (
          <Typography variant="body2" color="text.secondary" sx={{ px: 1, py: 1 }}>
            {t('country.nationalTeam.noResults')}
          </Typography>
        ) : (
          nationalTeam.recentResults.map((match) => <NationalMatchRow key={`${match.kind}-${match.id}`} match={match} />)
        )}
      </Box>
      <SubHeading>{t('country.nationalTeam.worldCups')}</SubHeading>
      <Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 1, px: 2, pb: 1 }}>
        <Figure label={t('country.nationalTeam.appearances')} value={String(nationalTeam.worldCupAppearances)} />
        <Figure label={t('country.nationalTeam.titles')} value={String(nationalTeam.worldCupTitles)} />
        <Figure
          label={t('country.nationalTeam.bestFinish')}
          value={best ? t(worldCupStageKey(best.stage)) : '-'}
          caption={best ? best.name : undefined}
        />
      </Box>
      <SubHeading>{t('country.nationalTeam.mostCaps')}</SubHeading>
      {nationalTeam.mostCaps.length === 0 ? (
        <Typography variant="body2" color="text.secondary" sx={{ px: 2, pb: 1.5 }}>
          {t('country.nationalTeam.noCaps')}
        </Typography>
      ) : (
        <Stack divider={rowDivider} sx={{ pb: 0.5 }}>
          {nationalTeam.mostCaps.map((player, index) => (
            <Stack key={player.playerId} direction="row" spacing={1.5} sx={{ alignItems: 'center', px: 2, py: 0.75 }}>
              <RankBadge index={index} />
              <Typography variant="body2" noWrap sx={{ flexGrow: 1, minWidth: 0, fontWeight: 600 }}>
                <PlayerNameLink playerId={player.playerId}>
                  {player.firstName} {player.lastName}
                </PlayerNameLink>
              </Typography>
              <Typography variant="body2" sx={{ fontWeight: 700, whiteSpace: 'nowrap' }}>
                {t('country.nationalTeam.caps', { count: player.caps })}
              </Typography>
            </Stack>
          ))}
        </Stack>
      )}
    </SectionCard>
  )
}

function Figure({ label, value, caption }: { label: string; value: string; caption?: string }) {
  return (
    <Box sx={{ minWidth: 0 }}>
      <Typography variant="caption" color="text.secondary" noWrap component="div">
        {label}
      </Typography>
      <Typography variant="body1" sx={{ fontWeight: 700 }} noWrap>
        {value}
      </Typography>
      {caption && (
        <Typography variant="caption" color="text.secondary" noWrap component="div" title={caption}>
          {caption}
        </Typography>
      )}
    </Box>
  )
}

/** Recent tier-1 champions, most titles and recent awards. */
export function CountryHistorySection({ overview }: { overview: CountryOverview }) {
  const { t } = useTranslation()
  const severalGroups = new Set(overview.champions.map((c) => c.leagueId)).size > 1
  const empty = overview.champions.length === 0 && overview.awards.length === 0

  return (
    <SectionCard icon={<HistoryEduOutlinedIcon fontSize="small" />} title={t('country.history.title')}>
      {empty ? (
        <EmptyState compact title={t('country.history.empty')} />
      ) : (
        <>
          {overview.champions.length > 0 && (
            <>
              <SubHeading>{t('country.history.champions')}</SubHeading>
              <Stack divider={rowDivider}>
                {overview.champions.map((champion) => (
                  <Stack key={`${champion.season}-${champion.leagueId}`} direction="row" spacing={1.5} sx={{ alignItems: 'center', px: 2, py: 0.75 }}>
                    <Typography variant="body2" color="text.secondary" sx={{ width: 40, flexShrink: 0 }}>
                      {t('country.history.season', { season: champion.season })}
                    </Typography>
                    <EmojiEventsOutlinedIcon fontSize="small" sx={{ color: RANK_COLORS[0], flexShrink: 0 }} />
                    <Typography variant="body2" noWrap sx={{ flexGrow: 1, minWidth: 0, fontWeight: 600 }}>
                      <TeamNameLink teamId={champion.teamId}>{champion.teamName}</TeamNameLink>
                      {severalGroups && (
                        <Typography component="span" variant="caption" color="text.secondary">
                          {' · '}
                          {formatDivisionName(t, champion.leagueName)}
                        </Typography>
                      )}
                    </Typography>
                    {champion.points !== undefined && (
                      <Typography variant="body2" color="text.secondary" sx={{ whiteSpace: 'nowrap' }}>
                        {t('country.history.points', { points: champion.points })}
                      </Typography>
                    )}
                  </Stack>
                ))}
              </Stack>
            </>
          )}
          {overview.mostTitles.length > 0 && (
            <>
              <SubHeading>{t('country.history.mostTitles')}</SubHeading>
              <Stack divider={rowDivider}>
                {overview.mostTitles.map((club, index) => (
                  <Stack key={club.teamId} direction="row" spacing={1.5} sx={{ alignItems: 'center', px: 2, py: 0.75 }}>
                    <RankBadge index={index} />
                    <Typography variant="body2" noWrap sx={{ flexGrow: 1, minWidth: 0, fontWeight: 600 }}>
                      <TeamNameLink teamId={club.teamId}>{club.teamName}</TeamNameLink>
                    </Typography>
                    <Typography variant="body2" sx={{ fontWeight: 700, whiteSpace: 'nowrap' }}>
                      {t('country.history.titles', { count: club.titles })}
                    </Typography>
                  </Stack>
                ))}
              </Stack>
            </>
          )}
          {overview.awards.length > 0 && (
            <>
              <SubHeading>{t('country.history.awards')}</SubHeading>
              <Stack divider={rowDivider} sx={{ pb: 0.5 }}>
                {overview.awards.map((award) => (
                  <Stack
                    key={`${award.season}-${award.leagueId}-${award.award}`}
                    direction="row"
                    spacing={1.5}
                    sx={{ alignItems: 'center', px: 2, py: 0.75 }}
                  >
                    <Typography variant="body2" color="text.secondary" sx={{ width: 40, flexShrink: 0 }}>
                      {t('country.history.season', { season: award.season })}
                    </Typography>
                    <MilitaryTechOutlinedIcon fontSize="small" color={award.award === AWARD_GOLDEN_BOOT ? 'warning' : 'primary'} sx={{ flexShrink: 0 }} />
                    <Box sx={{ flexGrow: 1, minWidth: 0 }}>
                      <Typography variant="body2" noWrap sx={{ fontWeight: 600 }}>
                        <CountryFlag code={award.birthCountry} height={14} marginRight={0.5} />
                        <PlayerNameLink playerId={award.playerId}>
                          {award.firstName} {award.lastName}
                        </PlayerNameLink>
                      </Typography>
                      <Typography variant="caption" color="text.secondary" noWrap component="div">
                        {t(award.award === AWARD_GOLDEN_BOOT ? 'country.history.goldenBoot' : 'country.history.playerOfSeason')}
                        {severalGroups ? ` · ${formatDivisionName(t, award.leagueName)}` : ''}
                      </Typography>
                    </Box>
                    {award.award === AWARD_GOLDEN_BOOT && (
                      <Typography variant="body2" sx={{ fontWeight: 700, whiteSpace: 'nowrap' }}>
                        {t('country.history.goals', { count: award.value })}
                      </Typography>
                    )}
                  </Stack>
                ))}
              </Stack>
            </>
          )}
        </>
      )}
    </SectionCard>
  )
}

/** The record signing and the newest moves involving the country's clubs. */
export function CountryMarketSection({ code, overview }: { code: string; overview: CountryOverview }) {
  const { t } = useTranslation()
  const { data: transfers, isLoading } = useCountryTransfers(code)
  const record = overview.recordSigning
  return (
    <Stack spacing={2}>
      <SectionCard icon={<EmojiEventsOutlinedIcon fontSize="small" />} title={t('country.market.recordSigning')}>
        {record ? (
          <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', px: 2, pb: 1.5 }}>
            <Box sx={{ flexGrow: 1, minWidth: 0 }}>
              <Typography variant="body2" noWrap sx={{ fontWeight: 600 }}>
                <PlayerNameLink playerId={record.playerId}>{record.playerName}</PlayerNameLink>
              </Typography>
              <Typography variant="caption" color="text.secondary" noWrap component="div">
                <TeamNameLink teamId={record.buyerTeamId}>{record.buyerTeamName}</TeamNameLink>
                {record.sellerTeamId !== undefined && (
                  <>
                    {' '}
                    {t('recentTransfers.from')} <TeamNameLink teamId={record.sellerTeamId}>{record.sellerTeamName}</TeamNameLink>
                  </>
                )}
              </Typography>
            </Box>
            <Typography variant="body2" sx={{ fontWeight: 700, whiteSpace: 'nowrap' }}>
              {formatCurrency(record.fee)}
            </Typography>
          </Stack>
        ) : (
          <Typography variant="body2" color="text.secondary" sx={{ px: 2, pb: 1.5 }}>
            {t('country.market.noRecord')}
          </Typography>
        )}
      </SectionCard>
      <RecentTransfersPanel transfers={Array.isArray(transfers) ? transfers : undefined} isLoading={isLoading} />
    </Stack>
  )
}

/** Clubs of the country with a human manager - never the manager's name. */
export function HumanClubsSection({ clubs }: { clubs: CountryOverview['humanClubs'] }) {
  const { t } = useTranslation()
  return (
    <SectionCard icon={<GroupsOutlinedIcon fontSize="small" />} title={t('country.humanClubs.title')}>
      {clubs.length === 0 ? (
        <Typography variant="body2" color="text.secondary" sx={{ px: 2, pb: 1.5 }}>
          {t('country.humanClubs.empty')}
        </Typography>
      ) : (
        <Stack divider={rowDivider} sx={{ pb: 0.5 }}>
          {clubs.map((club) => (
            <Stack key={club.teamId} direction="row" spacing={1.5} sx={{ alignItems: 'center', px: 2, py: 0.75 }}>
              <Typography variant="body2" noWrap sx={{ flexGrow: 1, minWidth: 0, fontWeight: 600 }}>
                <TeamNameLink teamId={club.teamId}>{club.teamName}</TeamNameLink>
              </Typography>
              <Link component={RouterLink} to={`/division/${club.leagueId}`} variant="caption" underline="hover" noWrap sx={{ flexShrink: 0 }}>
                {formatDivisionName(t, club.leagueName)}
              </Link>
              {club.position !== undefined && (
                <Typography variant="body2" sx={{ fontWeight: 700, whiteSpace: 'nowrap', minWidth: 32, textAlign: 'right' }}>
                  {t('subheader.position', { count: club.position, ordinal: true })}
                </Typography>
              )}
            </Stack>
          ))}
        </Stack>
      )}
    </SectionCard>
  )
}

/** Every division of the country, by tier. */
export function DivisionsSection({ leagues }: { leagues: LeagueDirectoryEntry[] }) {
  const { t } = useTranslation()
  return (
    <SectionCard icon={<TableRowsOutlinedIcon fontSize="small" />} title={t('country.divisions.title')}>
      <Stack spacing={1.5} sx={{ px: 2, pb: 2 }}>
        {leaguesByTier(leagues).map(({ tier, leagues: tierLeagues }) => (
          <Box key={tier}>
            <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 1 }}>
              {tier === 1 && <EmojiEventsOutlinedIcon color="primary" fontSize="small" />}
              <Typography variant="subtitle2" component="h3" sx={{ fontWeight: 700 }}>
                {t('leagues.tier', { tier })}
              </Typography>
            </Stack>
            <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 1 }}>
              {tierLeagues.map((league) => (
                <Chip
                  key={league.leagueId}
                  label={formatDivisionName(t, league.name)}
                  component={RouterLink}
                  to={`/division/${league.leagueId}`}
                  clickable
                  variant="outlined"
                />
              ))}
            </Stack>
          </Box>
        ))}
      </Stack>
    </SectionCard>
  )
}
