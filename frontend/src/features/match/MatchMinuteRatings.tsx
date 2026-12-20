import { useState } from 'react'
import Grid from '@mui/material/Grid'
import IconButton from '@mui/material/IconButton'
import Paper from '@mui/material/Paper'
import Stack from '@mui/material/Stack'
import ToggleButton from '@mui/material/ToggleButton'
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import Typography from '@mui/material/Typography'
import RestoreIcon from '@mui/icons-material/Restore'
import { useTranslation } from 'react-i18next'
import type { Lineup, MatchEvent, MatchInstant, Player, PlayerRating } from '../../api/types'
import { matchMinuteText, timelineMinute, type MatchMinute } from '../../utils/matchMinute'
import { useMinuteScrub, type MinuteScrub } from '../../utils/useMinuteScrub'
import { MinuteScrubBar } from './MinuteScrubBar'
import { TeamRatingsColumn } from './TeamRatingsColumn'
import { useMatchRatings } from './useMatchRatings'

export interface MatchMinuteRatingsProps {
  homeId: number
  homeName: string
  awayId: number
  awayName: string
  homeLineup: Lineup | null
  awayLineup: Lineup | null
  homePlayers: Record<string, Player>
  awayPlayers: Record<string, Player>
  events: MatchEvent[]
  // The per-minute instants so far (live) or of the whole match (finished) - their
  // playerContributions feed each player's zone component (see utils/liveMatchRatings).
  instants: MatchInstant[]
  // The minutes a viewer can scrub through, in match order, added minutes included (see
  // utils/matchMinute.matchTimeline): its last one is the broadcast's current minute for a live
  // match, or the final whistle's for a played one.
  timeline: MatchMinute[]
  // True for a still-broadcasting match - only affects the title/copy shown at the current minute.
  live?: boolean
  // The backend's stored final ratings, shown once the scrubber is at the timeline's end - the same
  // numbers utils/liveMatchRatings rebuilds there, but the stored ones are the record. Omitted for
  // a still-live match, which has no "final" yet.
  finalRatings?: PlayerRating[]
  // Lets a caller share this panel's scrub position with other panels on the same page (e.g. the
  // lineup pitch's per-player ratings). Omitted, this owns its own scrub position exactly as
  // before.
  scrub?: MinuteScrub
}

/** Player ratings for one match minute, with a slider (plus step buttons) to scrub back through
 * every earlier minute - shared by both the live view (MatchDetailsPage) and a finished match's
 * "Calificaciones" tab (MatchRatingsTab), the two moments a viewer might want ratings "as of an
 * exact minute" rather than only ever the latest/final ones. */
export function MatchMinuteRatings({
  homeId,
  homeName,
  awayId,
  awayName,
  homeLineup,
  awayLineup,
  homePlayers,
  awayPlayers,
  events,
  instants,
  timeline,
  live = false,
  finalRatings,
  scrub,
}: MatchMinuteRatingsProps) {
  const { t } = useTranslation()
  // The scrubber moves in timeline steps (see useMinuteScrub): the last step is "now".
  const lastStep = timeline.length
  const ownScrub = useMinuteScrub(lastStep)
  const { minute: step, atNow, goToMinute } = scrub ?? ownScrub
  const at = timelineMinute(timeline, step)
  // On a phone the list opens ranked by rating (the quickest answer to "who played well"); on a
  // wider screen it keeps the lineup's positional order. Either way the viewer can switch.
  const isMobile = useMediaQuery(useTheme().breakpoints.down('sm'))
  const [sortChoice, setSortChoice] = useState<'rating' | 'position' | null>(null)
  const sortByRating = (sortChoice ?? (isMobile ? 'rating' : 'position')) === 'rating'

  const { homeStart, awayStart, ratings } = useMatchRatings({
    homeId,
    awayId,
    homeLineup,
    awayLineup,
    events,
    instants,
    timeline,
    step,
    atNow,
    finalRatings,
  })
  const homeRatings = ratings.filter((rating) => rating.teamId === homeId)
  const awayRatings = ratings.filter((rating) => rating.teamId === awayId)

  const title = atNow
    ? t(live ? 'match.ratings.liveTitle' : 'match.ratings.title')
    : t('match.ratings.atMinute', { minute: matchMinuteText(at.minute, at.addedMinute) })

  return (
    <Paper variant="outlined" sx={{ p: 2, mb: 2 }}>
      <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 1, mb: 1 }}>
        <Typography variant="subtitle2">{title}</Typography>
        <ToggleButtonGroup
          size="small"
          exclusive
          value={sortByRating ? 'rating' : 'position'}
          onChange={(_event, value: 'rating' | 'position' | null) => value && setSortChoice(value)}
          aria-label={t('match.ratings.sortLabel')}
        >
          <ToggleButton value="rating">{t('match.ratings.sortByRating')}</ToggleButton>
          <ToggleButton value="position">{t('match.ratings.sortByPosition')}</ToggleButton>
        </ToggleButtonGroup>
        {!atNow && (
          <IconButton size="small" aria-label={t('match.ratings.jumpToNow')} title={t('match.ratings.jumpToNow')} onClick={() => goToMinute(lastStep)}>
            <RestoreIcon fontSize="small" />
          </IconButton>
        )}
      </Stack>
      <MinuteScrubBar step={step} atNow={atNow} timeline={timeline} goToMinute={goToMinute} />
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1.5 }}>
        {t('match.ratings.help')}
      </Typography>
      <Grid container spacing={3}>
        <Grid size={{ xs: 12, sm: 6 }}>
          <TeamRatingsColumn
            teamId={homeId}
            title={homeName}
            startingLineup={homeStart}
            players={homePlayers}
            ratings={homeRatings}
            sortByRating={sortByRating}
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6 }}>
          <TeamRatingsColumn
            teamId={awayId}
            title={awayName}
            startingLineup={awayStart}
            players={awayPlayers}
            ratings={awayRatings}
            sortByRating={sortByRating}
          />
        </Grid>
      </Grid>
    </Paper>
  )
}
