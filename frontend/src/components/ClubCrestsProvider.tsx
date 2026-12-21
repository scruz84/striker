import { useMemo, type ReactNode } from 'react'
import { useClubCrests, useMe } from '../api/hooks'
import { isKnownCrest, type Crest } from '../utils/crest'
import { ClubCrestsContext } from './clubCrests'

/** Reads every owner-designed crest once and hands them to each TeamBadge, so no endpoint that names
 * a club has to carry its crest too. */
export function ClubCrestsProvider({ children }: { children: ReactNode }) {
  const { data: loggedUser } = useMe()
  const { data } = useClubCrests(!!loggedUser)
  const crests = useMemo(() => {
    const byTeam = new Map<number, Crest>()
    for (const { teamId, ...crest } of data ?? []) {
      if (isKnownCrest(crest)) byTeam.set(teamId, crest)
    }
    return byTeam
  }, [data])
  return <ClubCrestsContext.Provider value={crests}>{children}</ClubCrestsContext.Provider>
}
