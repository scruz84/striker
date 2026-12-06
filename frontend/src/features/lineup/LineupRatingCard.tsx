import { useState } from 'react'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import Collapse from '@mui/material/Collapse'
import IconButton from '@mui/material/IconButton'
import Paper from '@mui/material/Paper'
import Stack from '@mui/material/Stack'
import Tooltip from '@mui/material/Tooltip'
import Typography from '@mui/material/Typography'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import { useTranslation } from 'react-i18next'
import type { LineupZoneRatings } from '../../api/types'
import { formatRating, ratingDifference } from './lineupRatingFormat'
import type { LiveLineupRating } from './useLiveLineupRating'

const LINES = ['goalkeeper', 'defense', 'midfield', 'attack'] as const

// The nine zones laid out as the pitch is seen from the own goal: attack on top.
const ZONE_ROWS: { line: 'attack' | 'midfield' | 'defense'; zones: (keyof LineupZoneRatings)[] }[] = [
  { line: 'attack', zones: ['leftAttack', 'attack', 'rightAttack'] },
  { line: 'midfield', zones: ['leftMidfield', 'midfield', 'rightMidfield'] },
  { line: 'defense', zones: ['leftDefense', 'defense', 'rightDefense'] },
]

/** The live team rating of the lineup on screen (openspec lineup-rating): the overall number, its
 * difference from the saved lineup, the four lines and, on demand, the nine zones. */
export function LineupRatingCard({ live }: { live: LiveLineupRating }) {
  const { t } = useTranslation()
  const [showZones, setShowZones] = useState(false)
  const { rating, saved, empty, changed, loading, error } = live
  const diff = changed ? ratingDifference(rating, saved) : null
  const ground =
    rating && rating.homeAdvantage > 1 ? t('lineup.rating.home', { factor: rating.homeAdvantage.toFixed(3) }) : t('lineup.rating.neutral')

  return (
    <Paper variant="outlined" sx={{ p: { xs: 1.5, sm: 2 }, mb: 1.5 }} aria-label={t('lineup.rating.title')} data-testid="lineup-rating-card">
      <Stack direction="row" sx={{ alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
        <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
          {t('lineup.rating.title')}
        </Typography>
        <Tooltip title={t('lineup.rating.info', { ground })} enterTouchDelay={0}>
          <IconButton size="small" aria-label={t('lineup.rating.info', { ground })}>
            <InfoOutlinedIcon fontSize="small" />
          </IconButton>
        </Tooltip>
        <Box sx={{ flex: 1 }} />
        <Typography
          variant="h5"
          component="span"
          sx={{ fontWeight: 700, fontVariantNumeric: 'tabular-nums', opacity: loading && !empty ? 0.6 : 1, transition: 'opacity 150ms' }}
          data-testid="lineup-rating-overall"
        >
          {empty ? t('lineup.rating.none') : formatRating(rating?.overall)}
        </Typography>
        {diff && !empty && (
          <Chip
            size="small"
            color={diff.startsWith('+') ? 'success' : 'error'}
            label={t('lineup.rating.versusSaved', { diff })}
            aria-label={t('lineup.rating.versusSavedAria', { diff })}
            data-testid="lineup-rating-diff"
          />
        )}
      </Stack>

      <Stack direction="row" sx={{ mt: 1, gap: 0.75, flexWrap: 'wrap', alignItems: 'center' }}>
        {LINES.map((line) => (
          <Chip
            key={line}
            size="small"
            variant="outlined"
            label={`${t(`lineup.rating.lines.${line}`)} ${empty ? '-' : formatRating(rating?.[line])}`}
            title={t(`lineup.rating.linesLong.${line}`)}
            sx={{ fontVariantNumeric: 'tabular-nums' }}
          />
        ))}
        <Button size="small" onClick={() => setShowZones((open) => !open)} aria-expanded={showZones} disabled={empty || !rating} sx={{ ml: 'auto' }}>
          {t(showZones ? 'lineup.rating.hideZones' : 'lineup.rating.showZones')}
        </Button>
      </Stack>

      {!empty && rating && rating.replaced > 0 && (
        <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0.75, mb: 0 }}>
          {t('lineup.rating.replaced', { count: rating.replaced })}
        </Typography>
      )}
      {error && (
        <Typography variant="caption" color="error" component="p" sx={{ mt: 0.75, mb: 0 }} role="status">
          {t('lineup.rating.error')}
        </Typography>
      )}

      <Collapse in={showZones && !empty && !!rating} unmountOnExit>
        {rating && <ZoneGrid zones={rating.zones} />}
      </Collapse>
    </Paper>
  )
}

function ZoneGrid({ zones }: { zones: LineupZoneRatings }) {
  const { t } = useTranslation()
  return (
    <Box
      role="table"
      aria-label={t('lineup.rating.title')}
      data-testid="lineup-rating-zones"
      sx={{ mt: 1, maxWidth: 480, display: 'grid', gridTemplateColumns: 'auto repeat(3, minmax(0, 1fr))', gap: 0.5, alignItems: 'center' }}
    >
      <Box role="row" sx={{ display: 'contents' }}>
        <span />
        {(['left', 'centre', 'right'] as const).map((side) => (
          <Typography key={side} role="columnheader" variant="caption" color="text.secondary" sx={{ textAlign: 'center' }}>
            {t(`lineup.rating.zones.${side}`)}
          </Typography>
        ))}
      </Box>
      {ZONE_ROWS.map(({ line, zones: row }) => (
        <Box key={line} role="row" sx={{ display: 'contents' }}>
          <Typography role="rowheader" variant="caption" color="text.secondary" sx={{ pr: 1 }}>
            {t(`lineup.rating.linesLong.${line}`)}
          </Typography>
          {row.map((zone) => (
            <Box
              key={zone}
              role="cell"
              sx={{ textAlign: 'center', py: 0.5, borderRadius: 1, bgcolor: 'action.hover', fontVariantNumeric: 'tabular-nums', typography: 'body2', fontWeight: 600 }}
            >
              {formatRating(zones[zone])}
            </Box>
          ))}
        </Box>
      ))}
    </Box>
  )
}

/** The compact rating shown in the sticky save bar: "Rating 71.4 (+1.2)". */
export function LineupRatingSummary({ live }: { live: LiveLineupRating }) {
  const { t } = useTranslation()
  const { rating, saved, empty, changed } = live
  if (empty || !rating) return null
  const diff = changed ? ratingDifference(rating, saved) : null
  return (
    <Typography
      variant="caption"
      color="text.secondary"
      sx={{ fontVariantNumeric: 'tabular-nums', whiteSpace: 'nowrap' }}
      data-testid="lineup-rating-summary"
    >
      {t('lineup.rating.summary', { value: formatRating(rating.overall) })}
      {diff && (
        <Box component="span" sx={{ ml: 0.5, fontWeight: 700, color: diff.startsWith('+') ? 'success.main' : 'error.main' }}>
          ({diff})
        </Box>
      )}
    </Typography>
  )
}
