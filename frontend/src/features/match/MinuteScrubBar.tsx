import Box from '@mui/material/Box'
import IconButton from '@mui/material/IconButton'
import Slider from '@mui/material/Slider'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import type { SxProps, Theme } from '@mui/material/styles'
import ChevronLeftIcon from '@mui/icons-material/ChevronLeft'
import ChevronRightIcon from '@mui/icons-material/ChevronRight'
import RestoreIcon from '@mui/icons-material/Restore'
import { useTranslation } from 'react-i18next'
import { formatMatchMinute, timelineMinute, type MatchMinute } from '../../utils/matchMinute'

/** The "previous minute / slider / next minute / minute label" row shared by every minute-scrubbable
 * panel (zone duel, ratings, and the live pitch on desktop). `step` is a position on the timeline (see
 * useMinuteScrub): 0 is before kickoff, `timeline.length` is "now". Renders nothing before the first
 * minute. Pass `showJumpToNow` to add the "back to now" button at the end of the row (the panels that have
 * it in their header leave it out). */
export function MinuteScrubBar({
  step,
  atNow,
  timeline,
  goToMinute,
  showJumpToNow = false,
  sx,
}: {
  step: number
  atNow: boolean
  timeline: MatchMinute[]
  goToMinute: (value: number) => void
  showJumpToNow?: boolean
  sx?: SxProps<Theme>
}) {
  const { t } = useTranslation()
  const lastStep = timeline.length
  if (lastStep <= 0) {
    return null
  }
  const at = timelineMinute(timeline, step)
  return (
    <Stack direction="row" spacing={1} sx={[{ alignItems: 'center', mb: 2 }, ...(Array.isArray(sx) ? sx : [sx])]}>
      <IconButton size="small" aria-label={t('match.ratings.previousMinute')} disabled={step <= 0} onClick={() => goToMinute(step - 1)}>
        <ChevronLeftIcon fontSize="small" />
      </IconButton>
      <Slider
        size="small"
        value={step}
        min={0}
        max={lastStep}
        step={1}
        valueLabelDisplay="auto"
        valueLabelFormat={(value) => {
          const label = timelineMinute(timeline, value)
          return formatMatchMinute(label.minute, label.addedMinute)
        }}
        onChange={(_event, value) => goToMinute(Array.isArray(value) ? value[0] : value)}
        sx={{ flex: 1 }}
      />
      <IconButton size="small" aria-label={t('match.ratings.nextMinute')} disabled={step >= lastStep} onClick={() => goToMinute(step + 1)}>
        <ChevronRightIcon fontSize="small" />
      </IconButton>
      <Box sx={{ minWidth: 40, textAlign: 'right' }}>
        <Typography variant="body2" color="text.secondary">
          {formatMatchMinute(at.minute, at.addedMinute)}
        </Typography>
      </Box>
      {showJumpToNow && !atNow && (
        <IconButton size="small" aria-label={t('match.ratings.jumpToNow')} title={t('match.ratings.jumpToNow')} onClick={() => goToMinute(lastStep)}>
          <RestoreIcon fontSize="small" />
        </IconButton>
      )}
    </Stack>
  )
}
