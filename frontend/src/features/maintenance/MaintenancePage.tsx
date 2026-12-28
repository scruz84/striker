import BuildOutlinedIcon from '@mui/icons-material/BuildOutlined'
import Container from '@mui/material/Container'
import Link from '@mui/material/Link'
import Paper from '@mui/material/Paper'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'
import type { MaintenanceStatus } from '../../api/types'
import { LegalLinks } from '../legal/LegalLinks'
import { useMaintenanceTimeLeft } from './useMaintenanceTimeLeft'

/** What everyone but an admin sees instead of the game during maintenance. It goes away by itself:
 * Layout stops rendering it once useMaintenance reads that maintenance is over. */
export function MaintenancePage({ status, readAt }: { status: MaintenanceStatus; readAt: number }) {
  const { t } = useTranslation()
  const minutes = useMaintenanceTimeLeft(status, readAt)
  return (
    <Container component="main" maxWidth="xs" sx={{ py: { xs: 6, sm: 10 } }}>
      <Paper variant="outlined" sx={{ p: 4 }}>
        <Stack spacing={2} sx={{ alignItems: 'center', textAlign: 'center' }}>
          <BuildOutlinedIcon color="primary" sx={{ fontSize: 40 }} />
          <Typography variant="h6" component="h1" sx={{ fontWeight: 600 }}>
            {t('maintenance.title')}
          </Typography>
          <Typography role="status">{minutes > 0 ? t('maintenance.timeLeft', { count: minutes }) : t('maintenance.overdue')}</Typography>
          <Typography variant="body2" color="text.secondary">
            {t('maintenance.body')}
          </Typography>
          <Link component={RouterLink} to="/login" variant="body2" underline="hover">
            {t('maintenance.adminSignIn')}
          </Link>
          <LegalLinks sx={{ justifyContent: 'center' }} />
        </Stack>
      </Paper>
    </Container>
  )
}
