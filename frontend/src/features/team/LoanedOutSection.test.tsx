import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LoanedOutPlayer, Player } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { LoanedOutSection } from './LoanedOutSection'

function loan(overrides: Partial<LoanedOutPlayer> & { id: number; lastName: string }): LoanedOutPlayer {
  const { id, lastName, ...rest } = overrides
  return {
    player: { id, firstName: 'Leo', lastName, age: 19, birthCountry: 'es' } as Player,
    borrowingTeamId: 90 + id,
    borrowingTeamName: `Borrower ${id}`,
    borrowingDivisionId: 5,
    borrowingDivisionName: '1B',
    borrowingCountry: 'it',
    borrowingCountrySeason: 4,
    returnSeason: 5,
    wageContributionPercent: 0,
    buyOptionFee: 0,
    goalsForBorrower: 2,
    ...rest,
  }
}

function renderIt(loanedOut: LoanedOutPlayer[]) {
  return render(
    <MemoryRouter>
      <LoanedOutSection loanedOut={loanedOut} isOwnTeam={false} />
    </MemoryRouter>,
  )
}

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(cleanup)

describe('LoanedOutSection', () => {
  it('renders nothing when nobody is out', () => {
    const { container } = renderIt([])
    expect(container.textContent).toBe('')
    expect(screen.queryByTestId('loaned-out-section')).toBeNull()
  })

  it('lists a loan without wage share or buy option: club link, division, return season in the borrower country, goals', () => {
    renderIt([loan({ id: 1, lastName: 'Vega' })])
    expect(screen.getByText('Loaned out (1)')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Leo Vega' }).getAttribute('href')).toBe('/player/1')
    expect(screen.getByRole('link', { name: 'Borrower 1' }).getAttribute('href')).toBe('/team/91')
    expect(screen.getByText('1B')).toBeTruthy()
    expect(screen.getByText("Returns in Italy's season 5 (now in season 4)")).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Italy' })).toBeTruthy()
    expect(screen.getByText('Goals: 2')).toBeTruthy()
    expect(screen.queryByText(/Wage share/)).toBeNull()
    expect(screen.queryByText(/Buy option/)).toBeNull()
  })

  it('shows the wage share and the buy option when the loan carries them', () => {
    renderIt([loan({ id: 2, lastName: 'Mora', wageContributionPercent: 50, buyOptionFee: 1200000 })])
    expect(screen.getByText('Wage share 50%')).toBeTruthy()
    expect(screen.getByText(/Buy option .*1.*200.*000/)).toBeTruthy()
  })

  it('counts and lists every player out', () => {
    renderIt([loan({ id: 3, lastName: 'Gil' }), loan({ id: 4, lastName: 'Ruiz' })])
    expect(screen.getByText('Loaned out (2)')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Leo Gil' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Leo Ruiz' })).toBeTruthy()
  })
})

describe('LoanedOutSection on desktop', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('shows one row per loan with where he is, when he returns and the terms', () => {
    stubViewportWidth(1440)
    renderIt([loan({ id: 1, lastName: 'Away', wageContributionPercent: 40 }), loan({ id: 2, lastName: 'Gone' })])
    const rows = screen.getAllByTestId('loaned-out-row')
    expect(rows).toHaveLength(2)
    expect(rows[0].textContent).toContain('Borrower 1')
    expect(rows[0].textContent).toContain('40')
    expect(rows[1].textContent).toContain('Borrower 2')
  })
})
