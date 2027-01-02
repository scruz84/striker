import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Card from '@mui/material/Card'
import CardActions from '@mui/material/CardActions'
import CardContent from '@mui/material/CardContent'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableRow from '@mui/material/TableRow'
import Typography from '@mui/material/Typography'
import { alpha, useTheme } from '@mui/material/styles'
import LeaderboardOutlinedIcon from '@mui/icons-material/LeaderboardOutlined'
import { Link as RouterLink } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useOnlineTeams } from '../../api/hooks'
import type { DivisionDetails } from '../../api/types'
import { OnlineBadge } from '../../components/OnlineBadge'
import { TeamBadge } from '../../components/TeamBadge'
import { TeamNameLink } from '../../components/TeamNameLink'
import { hideStillLiveResults } from '../division/DivisionDetailsPage'
import { standingsWindow } from './standingsWindow'

/** How many table rows the dashboard shows: the owner's club and its neighbours. */
export const MINI_STANDINGS_ROWS = 5

/** The league table around the owner's club - points and goal difference for the few rows that
 * matter to it - with a link to the full table. Uses the division page's own "don't spoil a match
 * still on air" reversion (hideStillLiveResults), so the rows never run ahead of the broadcasts. */
export function MiniStandingsCard({ division, teamId }: { division: DivisionDetails | undefined; teamId: number }) {
  const { t } = useTranslation()
  const theme = useTheme()
  const onlineTeams = useOnlineTeams()

  if (!division) {
    return <Skeleton variant="rectangular" height={232} sx={{ borderRadius: 2 }} />
  }
  const rows = standingsWindow(hideStillLiveResults(division.classification.positions, division.previousWeekMatches), teamId, MINI_STANDINGS_ROWS)

  return (
    <Card variant="outlined" component="section" aria-label={t('dashboard.standings.title')}>
      <CardContent sx={{ pb: 0.5 }}>
        <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 1 }}>
          <LeaderboardOutlinedIcon color="primary" fontSize="small" />
          <Typography variant="overline" color="text.secondary" sx={{ lineHeight: 1 }}>
            {t('dashboard.standings.title')}
          </Typography>
        </Stack>
        <Table size="small" sx={{ '& td': { px: 0.5, py: 0.75, borderBottom: 0 } }}>
          <TableBody>
            {rows.map((row) => {
              const mine = row.teamId === teamId
              const goalDiff = row.goalsScored - row.goalsReceived
              return (
                <TableRow key={row.teamId} sx={mine ? { bgcolor: alpha(theme.palette.primary.main, 0.08) } : undefined}>
                  <TableCell sx={{ width: 28, color: 'text.secondary', fontVariantNumeric: 'tabular-nums' }}>{row.position}</TableCell>
                  <TableCell sx={{ maxWidth: 0, width: '100%' }}>
                    <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                      <OnlineBadge online={onlineTeams.has(row.teamId)} size={22}>
                        <TeamBadge teamId={row.teamId} teamName={row.teamName} size={22} />
                      </OnlineBadge>
                      <Box sx={{ minWidth: 0 }}>
                        <TeamNameLink teamId={row.teamId} variant="body2" noWrap sx={{ fontWeight: mine ? 700 : 400 }}>
                          {row.teamName}
                        </TeamNameLink>
                      </Box>
                    </Stack>
                  </TableCell>
                  <TableCell
                    align="right"
                    title={t('division.table.goalDifferenceLong')}
                    sx={{
                      color: goalDiff > 0 ? 'success.main' : goalDiff < 0 ? 'error.main' : 'text.secondary',
                      fontVariantNumeric: 'tabular-nums',
                    }}
                  >
                    {goalDiff > 0 ? `+${goalDiff}` : goalDiff}
                  </TableCell>
                  <TableCell align="right" title={t('division.table.pointsLong')} sx={{ width: 36, fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>
                    {row.points}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </CardContent>
      <CardActions>
        <Button size="small" component={RouterLink} to={`/division/${division.id}`}>
          {t('dashboard.standings.viewTable')}
        </Button>
      </CardActions>
    </Card>
  )
}
