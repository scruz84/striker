import Chip from '@mui/material/Chip'
import Tooltip from '@mui/material/Tooltip'
import { useTranslation } from 'react-i18next'
import type { Specialty } from '../api/types'
import { specialtyKey } from '../utils/specialties'
import { SpecialtyDetails, SpecialtyGlyph } from './SpecialtyIcon'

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
        icon={<SpecialtyGlyph specialtyKey={key} />}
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
