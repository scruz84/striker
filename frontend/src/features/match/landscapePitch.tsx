import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import { TeamNameLink } from '../../components/TeamNameLink'
import { MentalityLabel } from './MentalityLabel'

/** True from `sm` (600px) up: the head-to-head pitch lies on its side there (goals left and right, home
 * on the left) instead of the tall portrait one a phone needs. */
export function useLandscapePitch(): boolean {
  return useMediaQuery(useTheme().breakpoints.up('sm'))
}

/** The team names above a landscape pitch: home over its own goal (left), away over theirs (right). */
export function LandscapePitchHeader({
  homeId,
  homeName,
  homeMentality,
  awayId,
  awayName,
  awayMentality,
}: {
  homeId: number
  homeName: string
  homeMentality?: number
  awayId: number
  awayName: string
  awayMentality?: number
}) {
  return (
    <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center', mb: 1, gap: 2 }}>
      <Typography variant="subtitle1" noWrap>
        <TeamNameLink teamId={homeId}>{homeName}</TeamNameLink>
        <MentalityLabel mentality={homeMentality} />
      </Typography>
      <Typography variant="subtitle1" noWrap sx={{ textAlign: 'right' }}>
        <TeamNameLink teamId={awayId}>{awayName}</TeamNameLink>
        <MentalityLabel mentality={awayMentality} />
      </Typography>
    </Stack>
  )
}
