import { useState } from 'react'
import Box from '@mui/material/Box'
import ButtonBase from '@mui/material/ButtonBase'
import Tooltip from '@mui/material/Tooltip'
import EditOutlinedIcon from '@mui/icons-material/EditOutlined'
import { useTranslation } from 'react-i18next'
import { CrestDialog } from './CrestDialog'
import { TeamBadge } from './TeamBadge'

/** The user's own crest as a button that opens its editor, marked with a small pencil. Only for the
 * user's own club: anywhere else a crest is a plain TeamBadge. */
export function EditableTeamBadge({ teamId, teamName, size = 40 }: { teamId: number; teamName: string; size?: number }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const pencil = Math.max(16, Math.round(size * 0.36))

  return (
    <>
      <Tooltip title={t('dashboard.crest.edit')}>
        <ButtonBase
          onClick={() => setOpen(true)}
          aria-label={t('dashboard.crest.edit')}
          // A 44px touch target, whatever the size of the crest.
          sx={{ minWidth: 44, minHeight: 44, flexShrink: 0, borderRadius: 2 }}
        >
          <Box sx={{ position: 'relative', display: 'flex' }}>
            <TeamBadge teamId={teamId} teamName={teamName} size={size} />
            <Box
              sx={{
                position: 'absolute',
                right: -pencil / 3,
                bottom: -pencil / 3,
                width: pencil,
                height: pencil,
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                bgcolor: 'primary.main',
                color: 'primary.contrastText',
              }}
            >
              <EditOutlinedIcon sx={{ fontSize: pencil * 0.7 }} />
            </Box>
          </Box>
        </ButtonBase>
      </Tooltip>
      {open && <CrestDialog teamId={teamId} teamName={teamName} onClose={() => setOpen(false)} />}
    </>
  )
}
