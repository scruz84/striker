import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FreeAgentListing, LoanListing, Player, TransferListing } from '../../api/types'
import i18n from '../../i18n'
import { TransferMarketPage } from './TransferMarketPage'

// openspec player-specialties "Market search by specialty". The market tabs load their whole list
// and filter it in the client, so the hooks are stubbed with a few players of different
// specialties and positions and the filter is driven through the page URL, as a reload would.
const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

const data = vi.hoisted(() => ({
  transfers: [] as TransferListing[],
  loans: [] as LoanListing[],
  freeAgents: [] as FreeAgentListing[],
}))
vi.mock('../../api/hooks', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../api/hooks')>()),
  useMe: () => ({ data: { id: 1 } }),
  useTransferWindowStatus: () => ({ data: { open: true } }),
  useUserTeam: () => ({ isLoading: false, data: { team: { id: 1 }, players: [] } }),
  useTransferListings: () => ({ isLoading: false, data: data.transfers }),
  useLoanListings: () => ({ isLoading: false, data: data.loans }),
  useFreeAgents: () => ({ isLoading: false, data: data.freeAgents }),
  useTransferMarketStats: () => ({ data: undefined }),
}))
vi.mock('../../components/WatchToggle', () => ({ WatchToggle: () => null }))
vi.mock('../../components/confirmDialogContext', () => ({ useConfirm: () => vi.fn() }))

// A striker-like player (Shot 80) or a keeper-like one, so the position filter has something to tell apart.
function player(id: number, lastName: string, specialty: number, striker = true): Player {
  return {
    id, teamId: 2, firstName: 'Leo', lastName, age: 25, wage: 1000, birthCountry: 'es', averageSkill: 50, specialty,
    contractYearsRemaining: 3, goalKeeper: striker ? 10 : 80, defense: 10, lateral: 10, pass: 10, midfield: 10,
    dribbling: striker ? 80 : 10, shot: striker ? 80 : 10, stamina: 70, form: 50,
  } as Player
}

const players = [player(1, 'Header', 1), player(2, 'Quick', 3), player(3, 'Maker', 6), player(4, 'Plain', 0), player(5, 'Keeper', 3, false)]

function Where() {
  const location = useLocation()
  return <div data-testid="where">{location.search}</div>
}

function renderMarket(search: string) {
  return render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <ThemeProvider theme={testTheme}>
        <MemoryRouter initialEntries={[`/transfers${search}`]}>
          <TransferMarketPage />
          <Where />
        </MemoryRouter>
      </ThemeProvider>
    </QueryClientProvider>,
  )
}

const shown = () => ['Header', 'Quick', 'Maker', 'Plain', 'Keeper'].filter((name) => screen.queryByText(new RegExp(`Leo ${name}`)))

beforeEach(async () => {
  await i18n.changeLanguage('en')
  data.transfers = players.map((p) => ({ listingId: p.id, player: p, sellingTeamId: 2, sellingTeamName: 'Rival', askingPrice: 100000, listedAt: '2026-01-01T00:00:00Z', caps: 0 }))
  data.loans = players.map((p) => ({ listingId: p.id, player: p, lendingTeamId: 2, lendingTeamName: 'Rival', durationSeasons: 1, loanFee: 0, wageContributionPercent: 0, buyOptionFee: 0, listedAt: '2026-01-01T00:00:00Z', caps: 0 }))
  data.freeAgents = players.map((p) => ({ ...p, teamId: 0, caps: 0 }) as FreeAgentListing)
})
afterEach(cleanup)

const TABS = [
  ['transfers', 'tab=transfers', 'tSpec'],
  ['loans', 'tab=loans', 'lSpec'],
  ['free agents', 'tab=freeAgents', 'faSpec'],
] as const

describe.each(TABS)('market search by specialty: %s tab', (_name, tabParam, key) => {
  it('lists everyone when no specialty is selected', () => {
    renderMarket(`?${tabParam}`)
    expect(shown()).toEqual(['Header', 'Quick', 'Maker', 'Plain', 'Keeper'])
  })

  it('keeps only players with one of the selected specialties, and hides the rest', () => {
    renderMarket(`?${tabParam}&${key}=1,3`)
    expect(shown()).toEqual(['Header', 'Quick', 'Keeper'])
  })

  it('shows a removable chip per selected specialty, restored from the URL', () => {
    renderMarket(`?${tabParam}&${key}=1,3`)
    const chips = screen.getAllByRole('button').filter((b) => ['Aerial', 'Speedster'].includes(b.textContent ?? ''))
    expect(chips.map((c) => c.textContent).sort()).toEqual(['Aerial', 'Speedster'])
  })

  it('combines with the position filter', () => {
    renderMarket(`?${tabParam}&${key}=3&${tabParam.includes('transfers') ? 't' : tabParam.includes('loans') ? 'l' : 'fa'}Position=${7}`)
    // Only the striker-like Speedster is left; the keeper-like one is another position.
    expect(shown()).toEqual(['Quick'])
  })

  it('lists everyone again once the chips are removed', () => {
    renderMarket(`?${tabParam}&${key}=1,3`)
    for (const label of ['Aerial', 'Speedster']) {
      const chip = screen.getAllByText(label).find((el) => el.closest('.MuiChip-root'))!.closest('.MuiChip-root')!
      fireEvent.click(chip.querySelector('.MuiChip-deleteIcon')!)
    }
    expect(screen.getByTestId('where').textContent).not.toContain(key)
    expect(shown()).toEqual(['Header', 'Quick', 'Maker', 'Plain', 'Keeper'])
  })
})
