import Alert from '@mui/material/Alert'
import { useTranslation } from 'react-i18next'
import { useDevLoginUsers } from '../api/hooks'

// A thin strip across the top of the app whenever the backend has dev login on (it lists a
// non-empty roster only then). Dev login signs anyone in as any dev user, admin included, with
// no credentials - easy to leave on by mistake, so it is made impossible to miss.
export function DevLoginWarning() {
  const { t } = useTranslation()
  const { data: devUsers } = useDevLoginUsers()
  if (!devUsers || devUsers.length === 0) return null
  return (
    <Alert severity="warning" variant="filled" square role="alert" sx={{
        py: 0,
        borderRadius: 0,
        // Compact on a phone, where three lines of warning would cost a sixth of the screen.
        '& .MuiAlert-message': { py: { xs: 0.5, md: 1 }, fontSize: { xs: '0.75rem', md: '0.875rem' }, lineHeight: { xs: 1.3, md: 1.43 } },
        '& .MuiAlert-icon': { py: { xs: 0.75, md: 1.25 }, mr: { xs: 1, md: 1.5 } },
      }}>
      {t('devLogin.warningStrip')}
    </Alert>
  )
}
