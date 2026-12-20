import type { ReactNode } from 'react'
import Box from '@mui/material/Box'
import Drawer from '@mui/material/Drawer'
import IconButton from '@mui/material/IconButton'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import CloseIcon from '@mui/icons-material/Close'
import { useTranslation } from 'react-i18next'

interface SideSheetProps {
  open: boolean
  onClose: () => void
  /** Shown with a close button at the top of the sheet. */
  title?: string
  /** Fixed at the bottom (buttons). */
  footer?: ReactNode
  children: ReactNode
}

/** M3 modal side sheet: slides in from the right edge on surfaceContainerLow, 16px corners on its
 * leading edge, 400px wide (at most the window) and the full window tall, with the body scrolling
 * between the title and the footer (see the ui-theme spec). The desktop counterpart of
 * BottomSheet: the backdrop, Escape and the close button dismiss it. */
export function SideSheet({ open, onClose, title, footer, children }: SideSheetProps) {
  const { t } = useTranslation()
  return (
    <Drawer
      anchor="right"
      open={open}
      onClose={onClose}
      slotProps={{
        paper: {
          sx: {
            bgcolor: 'surfaceContainerLow',
            borderTopLeftRadius: 16,
            borderBottomLeftRadius: 16,
            width: 400,
            maxWidth: '100%',
            display: 'flex',
            flexDirection: 'column',
          },
        },
      }}
    >
      {title && (
        <Stack direction="row" sx={{ alignItems: 'center', px: 3, pt: 2, pb: 1 }}>
          <Typography variant="subtitle1" component="h2" sx={{ fontWeight: 600, flex: 1 }}>
            {title}
          </Typography>
          <IconButton onClick={onClose} aria-label={t('common.close')} edge="end">
            <CloseIcon />
          </IconButton>
        </Stack>
      )}
      <Box sx={{ overflowY: 'auto', flex: 1, px: 3, pb: 2 }}>{children}</Box>
      {footer && (
        <Stack direction="row" spacing={1} sx={{ px: 3, py: 2, borderTop: 1, borderColor: 'outlineVariant' }}>
          {footer}
        </Stack>
      )}
    </Drawer>
  )
}
