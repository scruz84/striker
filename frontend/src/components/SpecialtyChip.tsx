import type { ReactElement } from 'react'
import AutoFixHighOutlinedIcon from '@mui/icons-material/AutoFixHighOutlined'
import BoltOutlinedIcon from '@mui/icons-material/BoltOutlined'
import CasinoOutlinedIcon from '@mui/icons-material/CasinoOutlined'
import Chip from '@mui/material/Chip'
import FitnessCenterOutlinedIcon from '@mui/icons-material/FitnessCenterOutlined'
import FlightOutlinedIcon from '@mui/icons-material/FlightOutlined'
import HubOutlinedIcon from '@mui/icons-material/HubOutlined'
import ShieldOutlinedIcon from '@mui/icons-material/ShieldOutlined'
import SportsScoreOutlinedIcon from '@mui/icons-material/SportsScoreOutlined'
import Stack from '@mui/material/Stack'
import Tooltip from '@mui/material/Tooltip'
import Typography from '@mui/material/Typography'
import { useTranslation } from 'react-i18next'
import type { Specialty } from '../api/types'
import { specialtyKey } from '../utils/specialties'

const ICONS: Record<string, ReactElement> = {
  aerial: <FlightOutlinedIcon />,
  dribbler: <AutoFixHighOutlinedIcon />,
  speedster: <BoltOutlinedIcon />,
  enforcer: <ShieldOutlinedIcon />,
  maverick: <CasinoOutlinedIcon />,
  playmaker: <HubOutlinedIcon />,
  ironman: <FitnessCenterOutlinedIcon />,
  setPiece: <SportsScoreOutlinedIcon />,
}

/** The text of a specialty's tooltip: what it gives, what it costs and what counters it. A line a
 * specialty has no text for is left out. */
function SpecialtyDetails({ specialtyKey: key }: { specialtyKey: string }) {
  const { t, i18n } = useTranslation()
  const lines = (['good', 'cost', 'counter'] as const)
    .filter((line) => i18n.exists(`specialties.${key}.${line}`))
    .map((line) => ({ line, text: t(`specialties.${key}.${line}`) }))
  return (
    <Stack spacing={0.5}>
      {lines.map(({ line, text }) => (
        <Typography key={line} variant="caption" sx={{ display: 'block' }}>
          <strong>{t(`specialties.lines.${line}`)}:</strong> {text}
        </Typography>
      ))}
    </Stack>
  )
}

/** A player's specialty as a chip with a tooltip on hover or tap (openspec player-specialties
 * "Specialty display"). Nothing for a player without one - no placeholder. */
export function SpecialtyChip({ specialty, size = 'small', dense = false }: { specialty?: Specialty; size?: 'small' | 'medium'; dense?: boolean }) {
  const { t } = useTranslation()
  const key = specialtyKey(specialty)
  if (!key) {
    return null
  }
  return (
    <Tooltip title={<SpecialtyDetails specialtyKey={key} />} enterTouchDelay={0} leaveTouchDelay={6000} arrow>
      <Chip
        icon={ICONS[key]}
        label={t(`specialties.${key}.name`)}
        size={size}
        variant="outlined"
        color="primary"
        sx={dense ? { height: 18, fontSize: '0.6875rem', '& .MuiChip-icon': { fontSize: '0.875rem' } } : undefined}
        data-testid="specialty-chip"
      />
    </Tooltip>
  )
}
