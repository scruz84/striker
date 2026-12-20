import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FreeAgentListing, LoanListing, Player, Trainer, TransferListing, TransferOffer } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { TransferMarketPage } from './TransferMarketPage'

// openspec player-specialties "Market search by specialty". The market tabs load their whole list
// and filter it in the client, so the hooks are stubbed with a few players of different
// specialties and positions and the filter is driven through the page URL, as a reload would.
const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

const data = vi.hoisted(() => ({
  transfers: [] as TransferListing[],
  loans: [] as LoanListing[],
  freeAgents: [] as FreeAgentListing[],
  received: [] as TransferOffer[],
  sent: [] as TransferOffer[],
  trainer: undefined as Trainer | undefined,
  trainers: [] as Trainer[],
}))
const mutation = { mutate: vi.fn(), isPending: false, isError: false, reset: vi.fn() }
vi.mock('../../api/hooks', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../api/hooks')>()),
  useMe: () => ({ data: { id: 1 } }),
  useTransferWindowStatus: () => ({ data: { open: true } }),
  useUserTeam: () => ({ isLoading: false, data: { team: { id: 1 }, players: [] } }),
  useTransferListings: () => ({ isLoading: false, data: data.transfers }),
  useLoanListings: () => ({ isLoading: false, data: data.loans }),
  useFreeAgents: () => ({ isLoading: false, data: data.freeAgents }),
  useTransferMarketStats: () => ({ data: undefined }),
  useOffersReceived: () => ({ isLoading: false, data: data.received }),
  useOffersSent: () => ({ isLoading: false, data: data.sent }),
  usePreContractsReceived: () => ({ data: [] }),
  usePreContractsSent: () => ({ data: [] }),
  useWithdrawPreContractOffer: () => mutation,
  useAcceptOffer: () => mutation,
  useRejectOffer: () => mutation,
  useWithdrawOffer: () => mutation,
  useAcceptCounterOffer: () => mutation,
  useDeclineCounterOffer: () => mutation,
  useCounterOffer: () => mutation,
  useTeamTrainer: () => ({ isLoading: false, data: data.trainer }),
  useAvailableTrainers: () => ({ isLoading: false, data: data.trainers }),
  useHireTrainer: () => mutation,
  useFireTrainer: () => mutation,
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

function loadMarket(list: Player[]) {
  data.transfers = list.map((p) => ({ listingId: p.id, player: p, sellingTeamId: 2, sellingTeamName: 'Rival', askingPrice: 100000, listedAt: '2026-01-01T00:00:00Z', caps: 0 }))
  data.loans = list.map((p) => ({ listingId: p.id, player: p, lendingTeamId: 2, lendingTeamName: 'Rival', durationSeasons: 1, loanFee: 0, wageContributionPercent: 0, buyOptionFee: 0, listedAt: '2026-01-01T00:00:00Z', caps: 0 }))
  data.freeAgents = list.map((p) => ({ ...p, teamId: 0, caps: 0 }) as FreeAgentListing)
}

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

// openspec player-experience / player-leadership "Market search": minimum experience and minimum
// leadership. A leadership of 0 is a hidden one and never passes a minimum above 0.
describe.each([
  ['transfers', 'tab=transfers', 'tMinExp', 'tMinLead'],
  ['loans', 'tab=loans', 'lMinExp', 'lMinLead'],
  ['free agents', 'tab=freeAgents', 'faMinExp', 'faMinLead'],
] as const)('market search by experience and leadership: %s tab', (_name, tabParam, expKey, leadKey) => {
  beforeEach(() => {
    const withStats = (p: Player, experience: number, leadership: number) => ({ ...p, experience, leadership }) as Player
    loadMarket([
      withStats(player(1, 'Header', 1), 80, 70),
      withStats(player(2, 'Quick', 3), 30, 90),
      withStats(player(3, 'Maker', 6), 85, 0),
      withStats(player(4, 'Plain', 0), 10, 20),
      withStats(player(5, 'Keeper', 3, false), 60, 55),
    ])
  })

  it('lists everyone when neither minimum is set', () => {
    renderMarket(`?${tabParam}`)
    expect(shown()).toEqual(['Header', 'Quick', 'Maker', 'Plain', 'Keeper'])
  })

  it('keeps players at or above the minimum experience', () => {
    renderMarket(`?${tabParam}&${expKey}=60`)
    expect(shown()).toEqual(['Header', 'Maker', 'Keeper'])
  })

  it('keeps players at or above the minimum leadership, and never one whose leadership is hidden', () => {
    renderMarket(`?${tabParam}&${leadKey}=1`)
    expect(shown()).toEqual(['Header', 'Quick', 'Plain', 'Keeper'])
  })

  it('combines both minimums', () => {
    renderMarket(`?${tabParam}&${expKey}=60&${leadKey}=60`)
    expect(shown()).toEqual(['Header'])
  })

  it('shows a removable chip for each minimum, restored from the URL', () => {
    renderMarket(`?${tabParam}&${expKey}=60&${leadKey}=60`)
    expect(screen.getByText('Experience ≥ 60')).toBeInTheDocument()
    expect(screen.getByText('Leadership ≥ 60')).toBeInTheDocument()
  })

  it('lists everyone again once the chips are removed', () => {
    renderMarket(`?${tabParam}&${expKey}=60&${leadKey}=60`)
    for (const label of ['Experience ≥ 60', 'Leadership ≥ 60']) {
      fireEvent.click(screen.getByText(label).closest('.MuiChip-root')!.querySelector('.MuiChip-deleteIcon')!)
    }
    expect(screen.getByTestId('where').textContent).not.toContain(expKey)
    expect(screen.getByTestId('where').textContent).not.toContain(leadKey)
    expect(shown()).toEqual(['Header', 'Quick', 'Maker', 'Plain', 'Keeper'])
  })
})

// Desktop layout (from md, 900px): one outlined list of compact rows under a header whose column
// labels sort the list; a phone keeps one card per player.
describe.each([
  ['transfers', 'tab=transfers', 'Price', 'tSort', 'tDir'],
  ['loans', 'tab=loans', 'Duration', 'lSort', 'lDir'],
  ['free agents', 'tab=freeAgents', 'Wage', 'faSort', 'faDir'],
] as const)('desktop market list: %s tab', (_name, tabParam, priceHeader, sortKey, dirKey) => {
  afterEach(() => vi.unstubAllGlobals())

  it('keeps the stacked cards on a phone', () => {
    stubViewportWidth(390)
    renderMarket(`?${tabParam}`)
    expect(screen.queryByTestId('listing-header')).not.toBeInTheDocument()
    expect(screen.queryAllByTestId('listing-row')).toHaveLength(0)
    expect(shown()).toEqual(['Header', 'Quick', 'Maker', 'Plain', 'Keeper'])
  })

  it('shows one compact row per player under a header, with the result count', () => {
    stubViewportWidth(1440)
    renderMarket(`?${tabParam}`)
    expect(screen.getByTestId('listing-header')).toBeInTheDocument()
    expect(screen.getAllByTestId('listing-row')).toHaveLength(5)
    expect(shown()).toEqual(['Header', 'Quick', 'Maker', 'Plain', 'Keeper'])
    expect(screen.getByText('5 players')).toBeInTheDocument()
  })

  it('sorts by a column header, and flips the direction on a second click', () => {
    stubViewportWidth(1440)
    renderMarket(`?${tabParam}`)
    const header = () => within(screen.getByTestId('listing-header')).getByRole('button', { name: new RegExp(priceHeader) })
    fireEvent.click(within(screen.getByTestId('listing-header')).getByRole('button', { name: /Age/ }))
    expect(screen.getByTestId('where').textContent).toContain(`${sortKey}=age`)
    fireEvent.click(header())
    const where = screen.getByTestId('where').textContent ?? ''
    // The free agents' default order is the wage, which leaves the URL; any other is written to it.
    expect(where.includes(`${sortKey}=age`)).toBe(false)
    fireEvent.click(header())
    expect(screen.getByTestId('where').textContent).toContain(`${dirKey}=asc`)
  })

  it('orders the rows by the clicked column', () => {
    stubViewportWidth(1440)
    renderMarket(`?${tabParam}&${sortKey}=skill&${dirKey}=asc`)
    const names = screen.getAllByTestId('listing-row').map((row) => row.querySelector('a')?.textContent)
    // The keeper-like player has the lowest average of the seven skills.
    expect(names[0]).toBe('Leo Keeper')
  })
})

// Offers and Coaches tabs on desktop: compact rows instead of a card each.
describe('desktop offers and coaches', () => {
  afterEach(() => vi.unstubAllGlobals())
  const offer = (offerId: number, lastName: string, fromTeamName: string, amount: number): TransferOffer => ({
    offerId, player: player(offerId, lastName, 0), fromTeamId: 10 + offerId, fromTeamName, toTeamId: 1, toTeamName: 'Home FC',
    amount, offeredWage: 1500, offeredYears: 2, createdAt: '2026-10-01T10:00:00Z', acceptableAt: '2026-10-01T12:00:00Z',
  })

  beforeEach(() => {
    data.received = [offer(1, 'Vega', 'Low FC', 500000), offer(2, 'Vega', 'High FC', 900000), offer(3, 'Ruiz', 'Other FC', 300000)]
    data.received[1].player = data.received[0].player
    data.sent = [offer(4, 'Target', 'Home FC', 700000)]
    data.trainer = { id: 1, firstName: 'Ana', lastName: 'Coach', skill: 60, wage: 2000 }
    data.trainers = [
      { id: 2, firstName: 'Low', lastName: 'Level', skill: 40, wage: 900 },
      { id: 3, firstName: 'Top', lastName: 'Level', skill: 80, wage: 3000 },
    ]
  })

  it('lists received offers under a row per player, the best first, and sent offers as rows', () => {
    stubViewportWidth(1440)
    renderMarket('?tab=offers')
    expect(screen.getAllByTestId('listing-group').map((g) => g.textContent)).toEqual(['Leo Vega2 competing offers', 'Leo Ruiz'])
    const rows = screen.getAllByTestId('offer-row').map((r) => r.textContent ?? '')
    expect(rows).toHaveLength(4)
    expect(rows[0]).toContain('High FC')
    expect(rows[0]).toContain('Best offer')
    expect(rows[1]).toContain('Low FC')
    expect(rows[3]).toContain('Leo Target')
  })

  it('keeps the offer cards on a phone', () => {
    stubViewportWidth(390)
    renderMarket('?tab=offers')
    expect(screen.queryByTestId('offer-row')).toBeNull()
    expect(screen.getByText('High FC')).toBeInTheDocument()
  })

  it('shows the coach in post on one line and the market as sortable rows', () => {
    stubViewportWidth(1440)
    renderMarket('?tab=coaching')
    expect(screen.getByTestId('current-coach').textContent).toContain('Ana Coach')
    const names = () => screen.getAllByTestId('coach-row').map((r) => r.querySelector('p')?.textContent)
    expect(names()).toEqual(['Top Level', 'Low Level'])
    const header = within(screen.getByTestId('listing-header'))
    fireEvent.click(header.getByRole('button', { name: /Skill/ }))
    expect(names()).toEqual(['Low Level', 'Top Level'])
    fireEvent.click(header.getByRole('button', { name: /Wage/ }))
    expect(screen.getAllByTestId('coach-row')).toHaveLength(2)
    // Sorting lives in the header on desktop, so the sort dropdown is gone.
    expect(screen.queryByLabelText('Sort by')).toBeNull()
  })

  it('keeps the coach cards and the sort dropdown on a phone', () => {
    stubViewportWidth(390)
    renderMarket('?tab=coaching')
    expect(screen.queryByTestId('coach-row')).toBeNull()
    expect(screen.queryByTestId('current-coach')).toBeNull()
    expect(screen.getByText('Top Level')).toBeInTheDocument()
  })
})
