import { render, screen, within } from '@testing-library/react'
import { ThemeProvider } from '@mui/material/styles'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { api } from '../../api/client'
import type { ClassificationPosition, DivisionDetails } from '../../api/types'
import i18n from '../../i18n'
import { lightTheme } from '../../theme'
import { MiniStandingsCard } from '../dashboard/MiniStandingsCard'
import { ClassificationTable } from '../division/DivisionDetailsPage'
import { TeamDetailsPage } from './TeamDetailsPage'

// openspec user-accounts "Online managers".

vi.mock('../../api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../api/client')>()),
  api: { get: vi.fn(), put: vi.fn(), delete: vi.fn(), post: vi.fn() },
}))

const ONLINE = 9
const OFFLINE = 8

beforeEach(async () => {
  await i18n.changeLanguage('en')
  vi.mocked(api.get).mockImplementation((path: string) => {
    if (path === '/v1/teams/online') return Promise.resolve([ONLINE])
    if (path === '/v1/auth/me') return Promise.resolve({ id: 1 })
    if (path === '/v1/user/team') return Promise.resolve({ team: { id: 7, name: 'Mine', country: 'es' }, players: [] })
    const team = /^\/v1\/teams\/team\/(\d+)\/$/.exec(path)
    if (team) {
      return Promise.resolve({
        team: { id: Number(team[1]), ownerId: 3, country: 'es', name: `Team ${team[1]}`, divisionId: 1, divisionName: 'ES 1', classificationPosition: 2, nameChanged: false },
        players: [],
        lastMatches: [],
        nextMatches: [],
        fanbase: 50,
      })
    }
    return Promise.resolve([])
  })
})

function renderApp(ui: React.ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={client}>
      <ThemeProvider theme={lightTheme}>{ui}</ThemeProvider>
    </QueryClientProvider>,
  )
}

function renderTeam(id: number) {
  renderApp(
    <MemoryRouter initialEntries={[`/team/${id}`]}>
      <Routes>
        <Route path="/team/:id" element={<TeamDetailsPage />} />
      </Routes>
    </MemoryRouter>,
  )
}

const row = (position: number, teamId: number): ClassificationPosition => ({
  position,
  teamId,
  teamName: `Team ${teamId}`,
  points: 0,
  matches: 0,
  wins: 0,
  draws: 0,
  losses: 0,
  goalsScored: 0,
  goalsReceived: 0,
})
const positions = [row(1, OFFLINE), row(2, ONLINE), row(3, 7)]

async function expectOnlyOnlineRowMarked() {
  const dot = await screen.findByRole('img', { name: 'Manager online' })
  expect(screen.getAllByRole('img', { name: 'Manager online' })).toHaveLength(1)
  expect(within(dot.closest('tr')!).getByRole('link', { name: `Team ${ONLINE}` })).toBeInTheDocument()
}

describe('the "manager online" mark', () => {
  it('is on the page of a club whose manager is online', async () => {
    renderTeam(ONLINE)
    expect(await screen.findByRole('img', { name: 'Manager online' })).toBeInTheDocument()
    expect(screen.getByText('Manager online')).toBeInTheDocument()
  })

  it('is not on the page of any other club', async () => {
    renderTeam(OFFLINE)
    expect(await screen.findByRole('heading', { name: `Team ${OFFLINE}` })).toBeInTheDocument()
    await vi.waitFor(() => expect(api.get).toHaveBeenCalledWith('/v1/teams/online'))
    expect(screen.queryByText('Manager online')).not.toBeInTheDocument()
    expect(screen.queryByRole('img', { name: 'Manager online' })).not.toBeInTheDocument()
  })

  it('is on the online clubs of the standings, and in their legend', async () => {
    renderApp(
      <MemoryRouter>
        <ClassificationTable
          positions={positions}
          myTeamId={7}
          zoneOf={() => undefined}
          legend={{ promotion: false, relegation: false }}
          onlineTeams={new Set([ONLINE])}
        />
      </MemoryRouter>,
    )
    await expectOnlyOnlineRowMarked()
    expect(within(screen.getByLabelText('Legend')).getByText('Manager online')).toBeInTheDocument()
  })

  it('is on the online clubs of the dashboard standings', async () => {
    const division = { id: 1, classification: { positions }, previousWeekMatches: [], nextWeekMatches: [] } as unknown as DivisionDetails
    renderApp(
      <MemoryRouter>
        <MiniStandingsCard division={division} teamId={7} />
      </MemoryRouter>,
    )
    await expectOnlyOnlineRowMarked()
  })
})
