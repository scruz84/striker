import type { ComponentType } from 'react'
import AutoFixHighOutlinedIcon from '@mui/icons-material/AutoFixHighOutlined'
import BoltOutlinedIcon from '@mui/icons-material/BoltOutlined'
import Box from '@mui/material/Box'
import CasinoOutlinedIcon from '@mui/icons-material/CasinoOutlined'
import FitnessCenterOutlinedIcon from '@mui/icons-material/FitnessCenterOutlined'
import FlightOutlinedIcon from '@mui/icons-material/FlightOutlined'
import HubOutlinedIcon from '@mui/icons-material/HubOutlined'
import ShieldOutlinedIcon from '@mui/icons-material/ShieldOutlined'
import SportsScoreOutlinedIcon from '@mui/icons-material/SportsScoreOutlined'
import Stack from '@mui/material/Stack'
import type { SvgIconProps } from '@mui/material/SvgIcon'
import Tooltip from '@mui/material/Tooltip'
import Typography from '@mui/material/Typography'
import { useTranslation } from 'react-i18next'
import type { Specialty } from '../api/types'
import { specialtyKey } from '../utils/specialties'

const ICONS: Record<string, ComponentType<SvgIconProps>> = {
  aerial: FlightOutlinedIcon,
  dribbler: AutoFixHighOutlinedIcon,
  speedster: BoltOutlinedIcon,
  enforcer: ShieldOutlinedIcon,
  maverick: CasinoOutlinedIcon,
  playmaker: HubOutlinedIcon,
  ironman: FitnessCenterOutlinedIcon,
  setPiece: SportsScoreOutlinedIcon,
}

/** The glyph of a specialty by its locale key. A parent that clones its icon (an MUI Chip) adds its
 * own class, so that is passed on; `fontSize="inherit"` sizes it by the font size of its parent. */
export function SpecialtyGlyph({ specialtyKey: key, className, fontSize }: { specialtyKey: string; className?: string; fontSize?: SvgIconProps['fontSize'] }) {
  const Icon = ICONS[key]
  return Icon ? <Icon className={className} fontSize={fontSize} /> : null
}

/** The text of a specialty's tooltip: what it gives, what it costs and what counters it. A line a
 * specialty has no text for is left out; `showName` adds the specialty's name on top, for the
 * icon-only form that has no label of its own. */
export function SpecialtyDetails({ specialtyKey: key, showName = false }: { specialtyKey: string; showName?: boolean }) {
  const { t, i18n } = useTranslation()
  const lines = (['good', 'cost', 'counter'] as const)
    .filter((line) => i18n.exists(`specialties.${key}.${line}`))
    .map((line) => ({ line, text: t(`specialties.${key}.${line}`) }))
  return (
    <Stack spacing={0.5}>
      {showName && (
        <Typography variant="caption" sx={{ display: 'block', fontWeight: 700 }}>
          {t(`specialties.${key}.name`)}
        </Typography>
      )}
      {lines.map(({ line, text }) => (
        <Typography key={line} variant="caption" sx={{ display: 'block' }}>
          <strong>{t(`specialties.lines.${line}`)}:</strong> {text}
        </Typography>
      ))}
    </Stack>
  )
}

/** A player's specialty as a bare icon, to sit beside his face or name where a labelled chip would
 * not fit (the lineup editor, the match lineup, the ratings). It carries the specialty's name as its
 * accessible label and, unless `tooltip` is off, the same details as the chip on hover or tap.
 * Nothing for a player without one. `tooltip={false}` is for an icon inside another tap target (a
 * pitch slot that selects the player), where a second hover/tap behaviour would get in the way. */
export function SpecialtyIcon({
  specialty,
  size = 16,
  color,
  tooltip = true,
}: {
  specialty?: Specialty
  size?: number
  color?: string
  tooltip?: boolean
}) {
  const { t } = useTranslation()
  const key = specialtyKey(specialty)
  if (!key) {
    return null
  }
  const icon = (
    <Box
      component="span"
      role="img"
      aria-label={t(`specialties.${key}.name`)}
      data-testid="specialty-icon"
      sx={{ display: 'inline-flex', flexShrink: 0, lineHeight: 0, verticalAlign: 'middle', fontSize: size, color: color ?? 'primary.main' }}
    >
      <SpecialtyGlyph specialtyKey={key} fontSize="inherit" />
    </Box>
  )
  if (!tooltip) {
    return icon
  }
  return (
    <Tooltip title={<SpecialtyDetails specialtyKey={key} showName />} enterTouchDelay={0} leaveTouchDelay={6000} arrow>
      {icon}
    </Tooltip>
  )
}
