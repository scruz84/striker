import type { ReactNode } from 'react'
import Box from '@mui/material/Box'
import Tooltip from '@mui/material/Tooltip'
import { useTranslation } from 'react-i18next'

/** A club's crest (`children`) with a green dot on its corner while the club's manager is online. */
export function OnlineBadge({ online, size, children }: { online: boolean; size: number; children: ReactNode }) {
  const { t } = useTranslation()
  // In proportion to the crest, but never too small to notice on a 22px one. 2px on each side are border.
  const dot = Math.max(14, Math.round(size / 3))
  return (
    <Box sx={{ position: 'relative', flexShrink: 0, lineHeight: 0 }}>
      {children}
      {online && (
        <Tooltip title={t('team.managerOnline')}>
          <Box
            role="img"
            aria-label={t('team.managerOnline')}
            sx={{
              position: 'absolute',
              right: -4,
              bottom: -4,
              width: dot,
              height: dot,
              boxSizing: 'border-box',
              borderRadius: '50%',
              bgcolor: 'success.main',
              // Sets the dot apart from a green crest.
              border: 2,
              borderColor: 'background.paper',
            }}
          />
        </Tooltip>
      )}
    </Box>
  )
}
