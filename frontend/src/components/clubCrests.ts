import { createContext, useContext, useMemo } from 'react'
import type { Crest } from '../utils/crest'
import { matchTeamColors } from '../utils/teamColors'

/** The clubs' crests, by team id. Empty until loaded, and for anyone signed out: a club that is not
 * here shows its basic crest. Provided by ClubCrestsProvider. */
export const ClubCrestsContext = createContext<ReadonlyMap<number, Crest>>(new Map())

export function useClubCrest(teamId: number): Crest | undefined {
  return useContext(ClubCrestsContext).get(teamId)
}

/** The colours that stand for each side of a comparison (see matchTeamColors). */
export function useMatchTeamColors(homeId: number, awayId: number): { home: string; away: string } {
  const homeCrest = useClubCrest(homeId)
  const awayCrest = useClubCrest(awayId)
  return useMemo(() => matchTeamColors(homeId, awayId, homeCrest, awayCrest), [homeId, awayId, homeCrest, awayCrest])
}
