import { useCallback, useEffect, useRef, useState, type ComponentType, type MouseEvent as ReactMouseEvent, type PointerEvent as ReactPointerEvent } from 'react'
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

/** How long (ms) a tapped icon keeps its tooltip open. */
const PINNED_MS = 5000

/** A player's specialty as a bare icon, to sit beside his face or name where a labelled chip would
 * not fit (the lineup editor, the match lineup, the ratings). It carries the specialty's name as its
 * accessible label and, unless `tooltip` is off, the details of the chip's tooltip: on hover or focus
 * with a mouse, and on a touch by tapping it, which keeps them open for a few seconds or until a tap
 * elsewhere. (MUI's own touch handling is off: inside a button a tap is followed by the browser's mouse
 * events, which closed the tooltip again at once. A tap on the icon does not reach the button, so it
 * does not select the player.) Nothing for a player without one. `tooltip={false}` is for an icon that
 * already sits under a tooltip of its parent (the match pitch chip), where a second one would open on
 * top of it. */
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
  const [open, setOpen] = useState(false)
  const [pinned, setPinned] = useState(false)
  const unpinTimer = useRef<number | undefined>(undefined)
  const key = specialtyKey(specialty)

  const close = useCallback(() => {
    window.clearTimeout(unpinTimer.current)
    setPinned(false)
    setOpen(false)
  }, [])

  // A tap anywhere else closes a pinned tooltip.
  useEffect(() => {
    if (!pinned) return
    const away = (event: PointerEvent) => {
      if (!(event.target as Element | null)?.closest?.('[data-testid="specialty-icon"]')) close()
    }
    document.addEventListener('pointerdown', away, true)
    return () => document.removeEventListener('pointerdown', away, true)
  }, [pinned, close])
  useEffect(() => () => window.clearTimeout(unpinTimer.current), [])

  if (!key) {
    return null
  }
  const pin = (event: ReactPointerEvent<HTMLElement>) => {
    if (event.pointerType !== 'touch') return
    window.clearTimeout(unpinTimer.current)
    setPinned(true)
    setOpen(true)
    unpinTimer.current = window.setTimeout(close, PINNED_MS)
  }
  const icon = (
    <Box
      component="span"
      role="img"
      aria-label={t(`specialties.${key}.name`)}
      data-testid="specialty-icon"
      onPointerUp={tooltip ? pin : undefined}
      // The tap that pinned the tooltip is not a tap on the button around the icon.
      onClick={tooltip ? (event: ReactMouseEvent<HTMLElement>) => pinned && event.stopPropagation() : undefined}
      sx={{ display: 'inline-flex', flexShrink: 0, lineHeight: 0, verticalAlign: 'middle', fontSize: size, color: color ?? 'primary.main' }}
    >
      <SpecialtyGlyph specialtyKey={key} fontSize="inherit" />
    </Box>
  )
  if (!tooltip) {
    return icon
  }
  return (
    <Tooltip
      title={<SpecialtyDetails specialtyKey={key} showName />}
      open={open}
      onOpen={() => setOpen(true)}
      onClose={() => !pinned && setOpen(false)}
      disableTouchListener
      arrow
    >
      {icon}
    </Tooltip>
  )
}
