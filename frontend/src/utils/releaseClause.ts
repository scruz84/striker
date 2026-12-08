
/** Why another club's player's release clause can or cannot be paid right now
 * (openspec/specs/release-clauses "Paying a clause"). */
export type ClausePayability =
  | { state: 'payable' }
  | { state: 'lockedIn'; until: string }
  | { state: 'windowClosed' }
  | { state: 'onLoan' }

/** The state of a player's clause for a viewer who is not his owner, or null when he has none.
 * The 14-day lock-in comes from the server (`releaseClausePayableAt`); an unknown window counts as
 * open, since the server is the one that settles it when the clause is paid. */
export interface ClausePlayer {
  releaseClause?: number
  releaseClausePayableAt?: string
  onLoanFromTeamId?: number
}

export function clausePayability(
  player: ClausePlayer,
  windowOpen: boolean | undefined,
  now: number = Date.now(),
): ClausePayability | null {
  if (player.releaseClause === undefined) return null
  if (player.releaseClausePayableAt) {
    const payableAt = new Date(player.releaseClausePayableAt).getTime()
    if (payableAt > now) return { state: 'lockedIn', until: player.releaseClausePayableAt }
  }
  if (player.onLoanFromTeamId) return { state: 'onLoan' }
  if (windowOpen === false) return { state: 'windowClosed' }
  return { state: 'payable' }
}
