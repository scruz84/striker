import { describe, expect, it } from 'vitest'
import { UNAVAILABLE_INJURY, UNAVAILABLE_SUSPENSION, type Player, type PlayerUnavailability } from '../../api/types'
import { buildSquadStatus, FORM_HIGH, FORM_LOW, isSquadStatusEmpty } from './squadStatus'

const player = (id: number, lastName: string, overrides: Partial<Player> = {}): Player =>
  ({ id, firstName: 'A', lastName, form: 50, contractYearsRemaining: 3, ...overrides }) as Player

describe('buildSquadStatus', () => {
  it('lists the unavailable players longest absence first, ignoring ids outside the squad', () => {
    const players = [player(1, 'Alba'), player(2, 'Bravo'), player(3, 'Cruz')]
    const unavailability: PlayerUnavailability[] = [
      { playerId: 1, reason: UNAVAILABLE_SUSPENSION, matchesRemaining: 1 },
      { playerId: 3, reason: UNAVAILABLE_INJURY, matchesRemaining: 4 },
      { playerId: 99, reason: UNAVAILABLE_INJURY, matchesRemaining: 9 },
    ]

    const status = buildSquadStatus(players, unavailability, 5)

    expect(status.unavailable.map((u) => u.player.id)).toEqual([3, 1])
    expect(status.unavailableTotal).toBe(2)
  })

  it('flags contracts in their last season and sorts them by name', () => {
    const players = [player(1, 'Zubi', { contractYearsRemaining: 1 }), player(2, 'Alba', { contractYearsRemaining: 0 }), player(3, 'Cruz')]

    const status = buildSquadStatus(players, [], 5)

    expect(status.expiring.map((p) => p.id)).toEqual([2, 1])
  })

  it('separates players in and out of form, the most extreme first, and ignores the neutral middle', () => {
    const players = [
      player(1, 'Alba', { form: FORM_HIGH }),
      player(2, 'Bravo', { form: 90 }),
      player(3, 'Cruz', { form: FORM_LOW }),
      player(4, 'Dato', { form: 10 }),
      player(5, 'Eme', { form: FORM_HIGH - 1 }),
      player(6, 'Fe', { form: FORM_LOW + 1 }),
    ]

    const status = buildSquadStatus(players, [], 5)

    expect(status.inForm.map((p) => p.id)).toEqual([2, 1])
    expect(status.outOfForm.map((p) => p.id)).toEqual([4, 3])
  })

  it('cuts each list to the limit but keeps the full totals', () => {
    const players = Array.from({ length: 6 }, (_, i) => player(i + 1, `P${i}`, { form: 80 + i }))

    const status = buildSquadStatus(players, [], 3)

    expect(status.inForm).toHaveLength(3)
    expect(status.inFormTotal).toBe(6)
  })

  it('is empty for a squad with nothing to report', () => {
    expect(isSquadStatusEmpty(buildSquadStatus([player(1, 'Alba')], [], 3))).toBe(true)
    expect(isSquadStatusEmpty(buildSquadStatus([player(1, 'Alba', { form: 70 })], [], 3))).toBe(false)
  })
})
