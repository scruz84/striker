import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'
import type { MaintenanceStatus } from '../api/types'
import { useMaintenanceTimeLeft } from '../features/maintenance/useMaintenanceTimeLeft'

/** Reminds an admin, on every page, that the players are being kept out. */
export function MaintenanceBanner({ status, readAt }: { status: MaintenanceStatus; readAt: number }) {
  const { t } = useTranslation()
  const minutes = useMaintenanceTimeLeft(status, readAt)
  return (
    <Alert
      severity="warning"
      square
      sx={{ borderRadius: 0 }}
      action={
        <Button component={RouterLink} to="/admin?tab=maintenance" color="inherit" size="small">
          {t('maintenance.bannerAction')}
        </Button>
      }
    >
      {minutes > 0 ? t('maintenance.banner', { count: minutes }) : t('maintenance.bannerOverdue')}
    </Alert>
  )
}
