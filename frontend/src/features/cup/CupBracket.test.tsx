import { cleanup, render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { CupTie } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { CupBracket } from './CupPage'

// The desktop bracket tree (domestic and international cups): each tie shows both teams on their
// own line with their goals, the side that went through in bold, and the user's own tie marked.

vi.mock('../../api/hooks', () => ({
  useUserTeam: () => ({ data: { team: { id: 1 } } }),
}))

const tie = (tieId: number, round: number, home: [number, string, number], away: [number, string, number], played = true, pens = false): CupTie => ({
  tieId,
  cupId: 9,
  round,
  slotNumber: tieId,
  homeTeamId: home[0],
  homeTeamName: home[1],
  awayTeamId: away[0],
  awayTeamName: away[1],
  matchDate: played ? '2020-01-01T19:00:00Z' : '2099-01-01T19:00:00Z',
  played,
  homeGoals: home[2],
  awayGoals: away[2],
  wentToPenalties: pens,
  winnerTeamId: played ? (home[2] > away[2] || (pens && home[2] === away[2]) ? home[0] : away[0]) : null,
})

const ties = [
  tie(1, 1, [1, 'Mi Club', 2], [2, 'Sporting Lisboa Velha', 0]),
  tie(2, 1, [3, 'AC Torino Vecchio', 1], [4, 'Olympique Nord', 1], true, true),
  tie(3, 2, [1, 'Mi Club', 0], [3, 'AC Torino Vecchio', 0], false),
]

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('CupBracket on desktop', () => {
  it('shows each team on its own line with its goals, the side that went through in bold', () => {
    stubViewportWidth(1440)
    render(
      <MemoryRouter>
        <CupBracket ties={ties} />
      </MemoryRouter>,
    )
    const boxes = screen.getAllByTestId('bracket-tie')
    expect(boxes).toHaveLength(3)
    const shootout = within(boxes[1])
    expect(shootout.getByText('AC Torino Vecchio').closest('p')).toHaveStyle({ fontWeight: '700' })
    expect(shootout.getByText('Olympique Nord').closest('p')).not.toHaveStyle({ fontWeight: '700' })
    expect(boxes[1].textContent).toContain(i18n.t('cup.pens'))
    // Not played yet: no goals, the kickoff instead.
    expect(boxes[2].textContent).not.toMatch(/\b0\b.*\b0\b/)
  })

  it("marks the user's own ties", () => {
    stubViewportWidth(1440)
    render(
      <MemoryRouter>
        <CupBracket ties={ties} />
      </MemoryRouter>,
    )
    const [mine, other, alsoMine] = screen.getAllByTestId('bracket-tie')
    expect(getComputedStyle(mine).borderWidth).toBe('2px')
    expect(getComputedStyle(other).borderWidth).not.toBe('2px')
    expect(getComputedStyle(alsoMine).borderWidth).toBe('2px')
  })
})
