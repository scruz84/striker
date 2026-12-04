import type { Player, PlayerUnavailability } from '../../api/types'
import { CONTRACT_EXPIRY_WARNING_YEARS } from './pendingItems'

/** Form (0-99, 50 neutral) from which a player counts as in form, and up to which as out of form.
 * Wide enough that a squad of players who all sit around 50 lists nobody. */
export const FORM_HIGH = 60
export const FORM_LOW = 40

/** What the dashboard's "Squad status" card lists from the owner's squad: who cannot play (the
 * longest absences first), whose contract is in its last season (by name), and who is hot or cold
 * (the most extreme first). Each list is cut to `limit` entries, and the `*Total` counts say how
 * many there are in all so the card can show "+N more". */
export function buildSquadStatus(players: Player[], unavailability: PlayerUnavailability[], limit: number) {
  const byId = new Map(players.map((player) => [player.id, player]))
  const unavailable = unavailability
    .flatMap((entry) => {
      const player = byId.get(entry.playerId)
      return player ? [{ player, unavailability: entry }] : []
    })
    .sort((a, b) => b.unavailability.matchesRemaining - a.unavailability.matchesRemaining || a.player.lastName.localeCompare(b.player.lastName))
  const expiring = players
    .filter((player) => player.contractYearsRemaining <= CONTRACT_EXPIRY_WARNING_YEARS)
    .sort((a, b) => a.lastName.localeCompare(b.lastName))
  const inForm = players.filter((player) => player.form >= FORM_HIGH).sort((a, b) => b.form - a.form || a.lastName.localeCompare(b.lastName))
  const outOfForm = players.filter((player) => player.form <= FORM_LOW).sort((a, b) => a.form - b.form || a.lastName.localeCompare(b.lastName))

  return {
    unavailable: unavailable.slice(0, limit),
    unavailableTotal: unavailable.length,
    expiring: expiring.slice(0, limit),
    expiringTotal: expiring.length,
    inForm: inForm.slice(0, limit),
    inFormTotal: inForm.length,
    outOfForm: outOfForm.slice(0, limit),
    outOfFormTotal: outOfForm.length,
  }
}

export type SquadStatusSummary = ReturnType<typeof buildSquadStatus>

export function isSquadStatusEmpty(status: SquadStatusSummary): boolean {
  return status.unavailableTotal + status.expiringTotal + status.inFormTotal + status.outOfFormTotal === 0
}
