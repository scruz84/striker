import Box from '@mui/material/Box'
import Chip from '@mui/material/Chip'
import Paper from '@mui/material/Paper'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import { useTranslation } from 'react-i18next'
import { RivalryChip } from '../../components/RivalryChip'
import { SET_PIECE_DIRECT_FREE_KICK, SET_PIECE_PENALTY } from '../../api/types'
import { TeamBadge } from '../../components/TeamBadge'
import { TeamNameLink } from '../../components/TeamNameLink'
import type { ScorerLine } from '../../utils/matchGoals'
import { formatMatchMinute } from '../../utils/matchMinute'
import { PULSING_LIVE_SX } from '../../utils/liveChip'
import { useCompactMatch } from './matchLayout'

// Shared by the league match details page and the friendly match page - a live or played
// match's score header doesn't depend on anything competitive-match-specific.

export interface ScoreboardProps {
  homeId: number
  homeName: string
  awayId: number
  awayName: string
  homeGoals: number
  awayGoals: number
  status: 'scheduled' | 'live' | 'halftime' | 'connecting' | 'played'
  minute?: number
  // 1..N while the live clock is in a half's added time ("90+3'").
  addedMinute?: number
  subtitle?: string
  // The home team's stadium - shown as a caption next to the status chip when known (omitted
  // for a friendly, which doesn't track stadium flavor - see WeekMatch.homeStadiumName).
  stadiumName?: string
  // Each team's current league standing (see ClassificationPosition.position), shown as a small
  // chip under their name - only known for a league match (WeekMatch.divisionId), so undefined
  // for a friendly or cup tie simply omits it rather than showing something misleading.
  homePosition?: number
  awayPosition?: number
  // Each side's scorers (see utils/matchGoals.goalScorers), listed under the score so the goals are
  // visible without scrolling down to the report. Omitted (or both empty) renders nothing.
  homeScorers?: ScorerLine[]
  awayScorers?: ScorerLine[]
  // The match's rivalry level (RIVALRY_*) - a Rival or Clásico chip next to the status.
  rivalry?: number
}

function ScorerList({ scorers, align }: { scorers: ScorerLine[]; align: 'left' | 'right' }) {
  const { t } = useTranslation()
  // "16'" for an open-play goal, "16' (pen.)" / "16' (f.k.)" for a penalty / direct free kick,
  // "45+2'" for a goal in added time.
  const goalLabel = (goal: ScorerLine['goals'][number]) => {
    const minute = formatMatchMinute(goal.minute, goal.addedMinute)
    if (goal.setPiece === SET_PIECE_PENALTY) {
      return `${minute} (${t('match.setPiece.penaltyShort')})`
    }
    if (goal.setPiece === SET_PIECE_DIRECT_FREE_KICK) {
      return `${minute} (${t('match.setPiece.freeKickShort')})`
    }
    return minute
  }
  return (
    <Stack spacing={0.25} sx={{ flex: 1, minWidth: 0, textAlign: align }}>
      {scorers.map((scorer) => (
        <Typography key={scorer.name} variant="caption" color="text.secondary" sx={{ lineHeight: 1.3 }}>
          {scorer.name} {scorer.goals.map(goalLabel).join(' ')}
        </Typography>
      ))}
    </Stack>
  )
}

function StatusChips({ status }: { status: ScoreboardProps['status'] }) {
  const { t } = useTranslation()
  return (
    <>
      {status === 'live' && (
        <Chip
          size="small"
          color="error"
          label={t('match.live')}
          sx={PULSING_LIVE_SX}
        />
      )}
      {status === 'halftime' && <Chip size="small" variant="outlined" color="warning" label={t('match.halftime')} />}
      {status === 'connecting' && <Chip size="small" label={t('match.connecting')} />}
      {status === 'scheduled' && <Chip size="small" variant="outlined" label={t('match.scheduled')} />}
      {status === 'played' && <Chip size="small" variant="outlined" label={t('match.fullTime')} />}
    </>
  )
}

export function Scoreboard({
  homeId,
  homeName,
  awayId,
  awayName,
  homeGoals,
  awayGoals,
  status,
  minute,
  addedMinute,
  subtitle,
  stadiumName,
  homePosition,
  awayPosition,
  homeScorers = [],
  awayScorers = [],
  rivalry,
}: ScoreboardProps) {
  const { t } = useTranslation()
  const theme = useTheme()
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'))
  const compact = useCompactMatch()
  const badgeSize = isMobile ? 40 : 56

  if (compact) {
    return (
      <CompactScoreboard
        homeId={homeId}
        homeName={homeName}
        awayId={awayId}
        awayName={awayName}
        homeGoals={homeGoals}
        awayGoals={awayGoals}
        status={status}
        minute={minute}
        addedMinute={addedMinute}
        subtitle={subtitle}
        stadiumName={stadiumName}
        homePosition={homePosition}
        awayPosition={awayPosition}
        homeScorers={homeScorers}
        awayScorers={awayScorers}
        rivalry={rivalry}
      />
    )
  }

  return (
    <Paper variant="outlined" sx={{ overflow: 'hidden', mb: 2 }}>
      <Box
        sx={{
          height: 4,
          background: `linear-gradient(90deg, ${theme.palette.primary.main}, ${theme.palette.primary.light})`,
        }}
      />
      <Box sx={{ p: { xs: 1.5, sm: 3 } }}>
        {stadiumName && (
          <Typography variant="caption" color="text.secondary" align="center" sx={{ display: 'block', mb: 1 }}>
            {t('match.venue', { name: stadiumName })}
          </Typography>
        )}
        <Stack direction="row" spacing={1} sx={{ justifyContent: 'center', mb: 1.5 }}>
          <StatusChips status={status} />
          <RivalryChip level={rivalry} />
        </Stack>
        {/* Flexbox rather than a 12-column Grid split - the center score needs a
            width that fits "88 - 3" without wrapping (see issue report: a fractional
            Grid column was too narrow on a phone screen and wrapped the score onto two
            lines), so it gets a fixed min-width and the two team columns share whatever
            space is left instead of a fixed fraction each. */}
        <Stack direction="row" spacing={{ xs: 0.5, sm: 2 }} sx={{ alignItems: 'center' }}>
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Stack spacing={0.5} sx={{ alignItems: 'center', textAlign: 'center' }}>
              <TeamBadge teamId={homeId} teamName={homeName} size={badgeSize} />
              <Typography
                variant="subtitle1"
                noWrap
                sx={{ fontWeight: 600, maxWidth: '100%', fontSize: { xs: '0.75rem', sm: '1rem' } }}
              >
                <TeamNameLink teamId={homeId}>{homeName}</TeamNameLink>
              </Typography>
              {typeof homePosition === 'number' && (
                <Chip size="small" variant="outlined" label={t('match.leaguePosition', { position: homePosition })} />
              )}
            </Stack>
          </Box>
          <Box sx={{ flex: '0 0 auto', minWidth: { xs: 64, sm: 96 }, textAlign: 'center' }}>
            <Typography sx={{ fontWeight: 700, fontSize: { xs: '1.5rem', sm: '3rem' }, whiteSpace: 'nowrap' }}>
              {status === 'scheduled' ? t('match.versus') : `${homeGoals} - ${awayGoals}`}
            </Typography>
            {typeof minute === 'number' && minute > 0 && (
              <Typography variant="body2" align="center" color="text.secondary">
                {formatMatchMinute(minute, addedMinute)}
              </Typography>
            )}
          </Box>
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Stack spacing={0.5} sx={{ alignItems: 'center', textAlign: 'center' }}>
              <TeamBadge teamId={awayId} teamName={awayName} size={badgeSize} />
              <Typography
                variant="subtitle1"
                noWrap
                sx={{ fontWeight: 600, maxWidth: '100%', fontSize: { xs: '0.75rem', sm: '1rem' } }}
              >
                <TeamNameLink teamId={awayId}>{awayName}</TeamNameLink>
              </Typography>
              {typeof awayPosition === 'number' && (
                <Chip size="small" variant="outlined" label={t('match.leaguePosition', { position: awayPosition })} />
              )}
            </Stack>
          </Box>
        </Stack>
        {(homeScorers.length > 0 || awayScorers.length > 0) && (
          <Stack direction="row" spacing={2} sx={{ mt: 1.5 }}>
            <ScorerList scorers={homeScorers} align="right" />
            <ScorerList scorers={awayScorers} align="left" />
          </Stack>
        )}
        {subtitle && (
          <Typography variant="caption" color="text.secondary" align="center" sx={{ display: 'block', mt: 1.5 }}>
            {subtitle}
          </Typography>
        )}
      </Box>
    </Paper>
  )
}

// The desktop scoreboard (from `md`): one row - home's name, position and scorers beside its badge, the
// score and status in the middle, away mirrored - with the venue and the competition on a single caption
// line, instead of the phone's stacked badge / name / chip columns.
function CompactScoreboard({
  homeId,
  homeName,
  awayId,
  awayName,
  homeGoals,
  awayGoals,
  status,
  minute,
  addedMinute,
  subtitle,
  stadiumName,
  homePosition,
  awayPosition,
  homeScorers = [],
  awayScorers = [],
  rivalry,
}: ScoreboardProps) {
  const { t } = useTranslation()
  const theme = useTheme()
  const caption = [stadiumName ? t('match.venue', { name: stadiumName }) : '', subtitle].filter(Boolean).join(' · ')

  return (
    <Paper variant="outlined" sx={{ overflow: 'hidden', mb: 2 }}>
      <Box sx={{ height: 4, background: `linear-gradient(90deg, ${theme.palette.primary.main}, ${theme.palette.primary.light})` }} />
      <Box sx={{ px: 3, py: 1.5 }}>
        <Stack direction="row" spacing={3} sx={{ alignItems: 'flex-start' }}>
          <CompactSide align="right" teamId={homeId} name={homeName} position={homePosition} scorers={homeScorers} />
          <Box sx={{ flex: '0 0 auto', minWidth: 140, textAlign: 'center' }}>
            <Stack direction="row" spacing={1} sx={{ justifyContent: 'center', minHeight: 24 }}>
              <StatusChips status={status} />
              <RivalryChip level={rivalry} />
            </Stack>
            <Typography sx={{ fontWeight: 700, fontSize: '2.5rem', lineHeight: 1.15, whiteSpace: 'nowrap' }}>
              {status === 'scheduled' ? t('match.versus') : `${homeGoals} - ${awayGoals}`}
            </Typography>
            {typeof minute === 'number' && minute > 0 && (
              <Typography variant="body2" color="text.secondary">
                {formatMatchMinute(minute, addedMinute)}
              </Typography>
            )}
          </Box>
          <CompactSide align="left" teamId={awayId} name={awayName} position={awayPosition} scorers={awayScorers} />
        </Stack>
        {caption && (
          <Typography variant="caption" color="text.secondary" align="center" sx={{ display: 'block', mt: 0.5 }}>
            {caption}
          </Typography>
        )}
      </Box>
    </Paper>
  )
}

// One team of the compact scoreboard: the badge on the outer side, its name, standing and scorers
// on the inner one (right-aligned for home, left-aligned for away).
function CompactSide({
  align,
  teamId,
  name,
  position,
  scorers,
}: {
  align: 'left' | 'right'
  teamId: number
  name: string
  position?: number
  scorers: ScorerLine[]
}) {
  const { t } = useTranslation()
  const right = align === 'right'
  return (
    <Stack direction={right ? 'row' : 'row-reverse'} spacing={1.5} sx={{ flex: 1, minWidth: 0, justifyContent: 'flex-end', alignItems: 'flex-start' }}>
      <Stack spacing={0.5} sx={{ minWidth: 0, flex: 1, alignItems: right ? 'flex-end' : 'flex-start' }}>
        <Stack direction="row" spacing={1} sx={{ alignItems: 'center', maxWidth: '100%', minHeight: 32 }}>
          <Typography variant="subtitle1" noWrap sx={{ fontWeight: 600 }}>
            <TeamNameLink teamId={teamId}>{name}</TeamNameLink>
          </Typography>
          {typeof position === 'number' && <Chip size="small" variant="outlined" label={t('match.leaguePosition', { position })} />}
        </Stack>
        {scorers.length > 0 && <ScorerList scorers={scorers} align={align} />}
      </Stack>
      <TeamBadge teamId={teamId} teamName={name} size={48} />
    </Stack>
  )
}
