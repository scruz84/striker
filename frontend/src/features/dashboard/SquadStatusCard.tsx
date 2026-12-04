import type { ReactNode } from 'react'
import Button from '@mui/material/Button'
import Card from '@mui/material/Card'
import CardActions from '@mui/material/CardActions'
import CardContent from '@mui/material/CardContent'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import CheckCircleOutlinedIcon from '@mui/icons-material/CheckCircleOutlined'
import MonitorHeartOutlinedIcon from '@mui/icons-material/MonitorHeartOutlined'
import { Link as RouterLink } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { UNAVAILABLE_INJURY, type Player, type PlayerUnavailability } from '../../api/types'
import { PlayerNameLink } from '../../components/PlayerNameLink'
import { UnavailabilityBadge } from '../lineup/UnavailabilityBadge'
import { buildSquadStatus, isSquadStatusEmpty } from './squadStatus'

/** How many players each list of the card names before "+N more". */
export const SQUAD_STATUS_ROWS = 3

/** The squad at a glance, with names: who cannot play (injured or suspended, for how long), whose
 * contract is in its last season, and who is in or out of form - the things the pending alerts only
 * count. Lists with nobody in them are left out; a squad with nothing to report says so. */
export function SquadStatusCard({
  players,
  unavailability,
  teamId,
}: {
  players: Player[]
  unavailability: PlayerUnavailability[]
  teamId: number
}) {
  const { t } = useTranslation()
  const status = buildSquadStatus(players, unavailability, SQUAD_STATUS_ROWS)

  return (
    <Card variant="outlined" component="section" aria-label={t('dashboard.squadStatus.title')}>
      <CardContent>
        <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 1.5 }}>
          <MonitorHeartOutlinedIcon color="primary" fontSize="small" />
          <Typography variant="overline" color="text.secondary" sx={{ lineHeight: 1 }}>
            {t('dashboard.squadStatus.title')}
          </Typography>
        </Stack>
        {isSquadStatusEmpty(status) ? (
          <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
            <CheckCircleOutlinedIcon color="success" fontSize="small" />
            <Typography variant="body2" color="text.secondary">
              {t('dashboard.squadStatus.allGood')}
            </Typography>
          </Stack>
        ) : (
          <Stack spacing={1.5}>
            {status.unavailableTotal > 0 && (
              <Section title={t('dashboard.squadStatus.unavailable')} total={status.unavailableTotal} shown={status.unavailable.length}>
                {status.unavailable.map(({ player, unavailability: entry }) => (
                  <Row
                    key={player.id}
                    player={player}
                    leading={<UnavailabilityBadge unavailability={entry} size={20} />}
                    detail={t(entry.reason === UNAVAILABLE_INJURY ? 'dashboard.squadStatus.injured' : 'dashboard.squadStatus.suspended', {
                      count: entry.matchesRemaining,
                    })}
                  />
                ))}
              </Section>
            )}
            {status.expiringTotal > 0 && (
              <Section title={t('dashboard.squadStatus.expiring')} total={status.expiringTotal} shown={status.expiring.length}>
                {status.expiring.map((player) => (
                  <Row key={player.id} player={player} detail={t('dashboard.squadStatus.lastSeason')} />
                ))}
              </Section>
            )}
            {status.inFormTotal > 0 && (
              <Section title={t('dashboard.squadStatus.inForm')} total={status.inFormTotal} shown={status.inForm.length}>
                {status.inForm.map((player) => (
                  <Row key={player.id} player={player} detail={<FormValue value={player.form} up />} />
                ))}
              </Section>
            )}
            {status.outOfFormTotal > 0 && (
              <Section title={t('dashboard.squadStatus.outOfForm')} total={status.outOfFormTotal} shown={status.outOfForm.length}>
                {status.outOfForm.map((player) => (
                  <Row key={player.id} player={player} detail={<FormValue value={player.form} up={false} />} />
                ))}
              </Section>
            )}
          </Stack>
        )}
      </CardContent>
      <CardActions>
        <Button size="small" component={RouterLink} to={`/team/${teamId}`}>
          {t('dashboard.squadStatus.viewSquad')}
        </Button>
      </CardActions>
    </Card>
  )
}

function Section({ title, total, shown, children }: { title: string; total: number; shown: number; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Stack spacing={0.25}>
      <Typography variant="caption" color="text.secondary" sx={{ fontWeight: 700, letterSpacing: 0.4, textTransform: 'uppercase' }}>
        {title}
      </Typography>
      {children}
      {total > shown && (
        <Typography variant="caption" color="text.secondary">
          {t('dashboard.squadStatus.more', { count: total - shown })}
        </Typography>
      )}
    </Stack>
  )
}

function Row({ player, leading, detail }: { player: Player; leading?: ReactNode; detail: ReactNode }) {
  return (
    <Stack direction="row" spacing={1} sx={{ alignItems: 'center', justifyContent: 'space-between', minHeight: 32 }}>
      <Stack direction="row" spacing={1} sx={{ alignItems: 'center', minWidth: 0 }}>
        {leading}
        <PlayerNameLink playerId={player.id} variant="body2" noWrap sx={{ fontWeight: 600, minWidth: 0 }}>
          {`${player.firstName} ${player.lastName}`}
        </PlayerNameLink>
      </Stack>
      <Typography variant="body2" color="text.secondary" component="div" sx={{ flexShrink: 0 }}>
        {detail}
      </Typography>
    </Stack>
  )
}

// The arrow and the number carry the meaning, the colour only backs them up.
function FormValue({ value, up }: { value: number; up: boolean }) {
  return (
    <Typography component="span" variant="body2" sx={{ fontWeight: 700, color: up ? 'success.main' : 'error.main', fontVariantNumeric: 'tabular-nums' }}>
      {up ? '▲' : '▼'} {value}
    </Typography>
  )
}
