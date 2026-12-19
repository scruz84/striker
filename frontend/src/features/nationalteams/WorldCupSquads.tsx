import Accordion from '@mui/material/Accordion'
import AccordionDetails from '@mui/material/AccordionDetails'
import AccordionSummary from '@mui/material/AccordionSummary'
import Box from '@mui/material/Box'
import Chip from '@mui/material/Chip'
import Stack from '@mui/material/Stack'
import Tooltip from '@mui/material/Tooltip'
import Typography from '@mui/material/Typography'
import ExpandMoreIcon from '@mui/icons-material/ExpandMore'
import LocalHospitalIcon from '@mui/icons-material/LocalHospital'
import { useTranslation } from 'react-i18next'
import {
  POSITION_DEFENSE,
  POSITION_GOALKEEPER,
  POSITION_MIDFIELD,
  POSITION_STRIKER,
  type WorldCupSquad,
  type WorldCupSquadPlayer,
} from '../../api/types'
import { PlayerNameLink } from '../../components/PlayerNameLink'
import { TeamNameLink } from '../../components/TeamNameLink'
import { TeamNameWithFlag } from '../../components/TeamNameWithFlag'
import { localizedTeamName } from '../../utils/nationalTeamName'

/** How many players each national team calls up for a World Cup - backend common.WorldCupSquadSize. */
const WORLD_CUP_SQUAD_SIZE = 23

const POSITION_GROUPS = [
  { position: POSITION_GOALKEEPER, labelKey: 'nationalTeams.worldCup.squads.goalkeepers' },
  { position: POSITION_DEFENSE, labelKey: 'nationalTeams.worldCup.squads.defenders' },
  { position: POSITION_MIDFIELD, labelKey: 'nationalTeams.worldCup.squads.midfielders' },
  { position: POSITION_STRIKER, labelKey: 'nationalTeams.worldCup.squads.forwards' },
] as const

/** Every national team's squad for the World Cup (named once, when it starts - see backend
 * common.CallUpWorldCupSquad), one collapsible card each: squads with the viewer's own players
 * first, then by localized country name. Renders nothing for a World Cup with no squads. */
export function WorldCupSquads({ squads }: { squads: WorldCupSquad[] }) {
  const { t } = useTranslation()
  if (squads.length === 0) return null

  const myCount = (squad: WorldCupSquad) => squad.players.filter((p) => p.myPlayer).length
  const sorted = [...squads].sort((a, b) => {
    const mine = Number(myCount(b) > 0) - Number(myCount(a) > 0)
    return mine !== 0 ? mine : localizedTeamName(t, a.teamName).localeCompare(localizedTeamName(t, b.teamName))
  })

  return (
    <Stack spacing={1}>
      <Typography variant="subtitle1" component="h3">
        {t('nationalTeams.worldCup.squads.title')}
      </Typography>
      <Typography variant="body2" color="text.secondary">
        {t('nationalTeams.worldCup.squads.note', { size: WORLD_CUP_SQUAD_SIZE })}
      </Typography>
      <Box>
        {sorted.map((squad) => (
          <SquadCard key={squad.teamId} squad={squad} myPlayers={myCount(squad)} />
        ))}
      </Box>
    </Stack>
  )
}

function SquadCard({ squad, myPlayers }: { squad: WorldCupSquad; myPlayers: number }) {
  const { t } = useTranslation()
  return (
    <Accordion variant="outlined" disableGutters data-testid="world-cup-squad" slotProps={{ transition: { unmountOnExit: true } }}>
      <AccordionSummary expandIcon={<ExpandMoreIcon />}>
        <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flexWrap: 'wrap', rowGap: 0.5, minWidth: 0 }}>
          <Typography variant="body2" component="span" sx={{ fontWeight: 700 }}>
            <TeamNameWithFlag rawName={squad.teamName} />
          </Typography>
          <Typography variant="caption" color="text.secondary">
            {t('nationalTeams.worldCup.squads.players', { count: squad.players.length })}
          </Typography>
          {myPlayers > 0 && <Chip size="small" color="primary" label={t('nationalTeams.worldCup.squads.myPlayers', { count: myPlayers })} />}
        </Stack>
      </AccordionSummary>
      <AccordionDetails sx={{ pt: 0 }}>
        <Stack spacing={1.5}>
          {POSITION_GROUPS.map(({ position, labelKey }) => {
            const players = squad.players.filter((p) => p.bestPosition === position)
            if (players.length === 0) return null
            return (
              <Box key={position}>
                <Typography variant="overline" color="text.secondary" sx={{ lineHeight: 1.6 }}>
                  {t(labelKey)}
                </Typography>
                <Stack component="ul" sx={{ listStyle: 'none', m: 0, p: 0 }}>
                  {players.map((player) => (
                    <SquadPlayerRow key={player.playerId} player={player} />
                  ))}
                </Stack>
              </Box>
            )
          })}
        </Stack>
      </AccordionDetails>
    </Accordion>
  )
}

function SquadPlayerRow({ player }: { player: WorldCupSquadPlayer }) {
  const { t } = useTranslation()
  return (
    <Stack
      component="li"
      direction="row"
      spacing={1}
      data-testid="world-cup-squad-player"
      sx={{
        alignItems: 'center',
        minHeight: 32,
        pl: 1,
        borderLeft: 3,
        borderLeftColor: player.myPlayer ? 'primary.main' : 'transparent',
      }}
    >
      <Box sx={{ flex: 1, minWidth: 0, display: 'flex', alignItems: 'center', gap: 0.5 }}>
        <PlayerNameLink playerId={player.playerId} variant="body2" noWrap sx={{ fontWeight: player.myPlayer ? 700 : 400 }}>
          {player.firstName} {player.lastName}
        </PlayerNameLink>
        {player.injured && (
          <Tooltip title={t('nationalTeams.worldCup.squads.injured')}>
            <Box role="img" aria-label={t('nationalTeams.worldCup.squads.injured')} sx={{ display: 'inline-flex', flexShrink: 0 }}>
              <LocalHospitalIcon color="error" sx={{ fontSize: 16 }} />
            </Box>
          </Tooltip>
        )}
      </Box>
      {player.clubTeamId > 0 && (
        <TeamNameLink teamId={player.clubTeamId} variant="caption" color="text.secondary" noWrap sx={{ maxWidth: '45%' }}>
          {player.clubName}
        </TeamNameLink>
      )}
    </Stack>
  )
}
