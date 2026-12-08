import { describe, expect, it } from 'vitest'
import { clausePayability } from './releaseClause'

const NOW = Date.parse('2026-12-08T12:00:00Z')

describe('clausePayability', () => {
  it('is null for a player without a clause', () => {
    expect(clausePayability({}, true, NOW)).toBeNull()
  })

  it('is payable once the lock-in has passed and the window is open', () => {
    expect(clausePayability({ releaseClause: 900_000, releaseClausePayableAt: '2026-12-01T00:00:00Z' }, true, NOW)).toEqual({ state: 'payable' })
  })

  it('is payable for an old clause with no lock-in date', () => {
    expect(clausePayability({ releaseClause: 900_000 }, true, NOW)).toEqual({ state: 'payable' })
    expect(clausePayability({ releaseClause: 900_000, releaseClausePayableAt: '0001-01-01T00:00:00Z' }, true, NOW)).toEqual({ state: 'payable' })
  })

  it('is locked in until the date while the contract is recent', () => {
    expect(clausePayability({ releaseClause: 900_000, releaseClausePayableAt: '2026-12-15T00:00:00Z' }, true, NOW)).toEqual({
      state: 'lockedIn',
      until: '2026-12-15T00:00:00Z',
    })
  })

  it('says the window is closed, but only when it is known to be', () => {
    const player = { releaseClause: 900_000, releaseClausePayableAt: '2026-12-01T00:00:00Z' }
    expect(clausePayability(player, false, NOW)).toEqual({ state: 'windowClosed' })
    expect(clausePayability(player, undefined, NOW)).toEqual({ state: 'payable' })
  })

  it('cannot be paid for a player on loan', () => {
    expect(clausePayability({ releaseClause: 900_000, onLoanFromTeamId: 7 }, true, NOW)).toEqual({ state: 'onLoan' })
  })

  it('reports the lock-in before the other reasons', () => {
    expect(clausePayability({ releaseClause: 1, releaseClausePayableAt: '2026-12-15T00:00:00Z', onLoanFromTeamId: 7 }, false, NOW)?.state).toBe('lockedIn')
  })
})
