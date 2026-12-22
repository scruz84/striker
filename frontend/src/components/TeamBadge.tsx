import Box from '@mui/material/Box'
import { useMemo } from 'react'
import { initialsFor } from '../utils/crest'
import { teamColor } from '../utils/teamColors'
import { CrestArt } from './CrestArt'
import { useClubCrest } from './clubCrests'

/** A club's crest wherever a team needs one: the one its owner designed (see CrestArt) or, for every
 * other club, a colored "shield" of its initials, deterministic per team id. Pass `color` to override
 * the automatic one's color, e.g. with useMatchTeamColors so two teams shown side by side never share
 * one; a designed crest is never recolored. */
export function TeamBadge({ teamId, teamName, size = 40, color: colorOverride }: { teamId: number; teamName: string; size?: number; color?: string }) {
  const defaultColor = useMemo(() => teamColor(teamId), [teamId])
  const color = colorOverride ?? defaultColor
  const initials = initialsFor(teamName)
  const crest = useClubCrest(teamId)

  if (crest) {
    return <CrestArt crest={crest} initials={initials} size={size} />
  }

  return (
    <Box
      sx={{
        width: size,
        height: size,
        flexShrink: 0,
        bgcolor: color,
        color: '#fff',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        fontWeight: 700,
        // Never below 11px, the app's minimum readable size (#272), however small the badge.
        fontSize: Math.max(11, size * 0.4),
        borderRadius: '18% 18% 50% 50%',
      }}
    >
      {initials}
    </Box>
  )
}
