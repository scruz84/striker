import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../api/client'
import type { CountryOverview, CountryPlayerLine } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { CountryPage } from './CountryPage'

const line = (over: Partial<CountryPlayerLine>): CountryPlayerLine => ({
  playerId: 1,
  firstName: 'Ana',
  lastName: 'Gol',
  birthCountry: 'es',
  teamId: 10,
  teamName: 'Club Uno',
  teamCountry: 'es',
  leagueId: 1,
  leagueName: 'I.1',
  leagueTier: 1,
  mvpScore: 11,
  appearances: 4,
  starts: 4,
  minutes: 360,
  goals: 4,
  penaltyGoals: 0,
  yellowCards: 1,
  redCards: 0,
  averageRating: 7,
  ratedMatches: 4,
  ...over,
})

const overview: CountryOverview = {
  country: 'es',
  season: 3,
  counts: { divisions: 2, clubs: 32, humanClubs: 1, players: 600 },
  leagues: [
    { leagueId: 1, name: 'I.1', tier: 1, groupNumber: 1 },
    { leagueId: 2, name: 'II.1', tier: 2, groupNumber: 1 },
  ],
  nationalTeam: {
    teamId: 99,
    recentResults: [],
    worldCupAppearances: 2,
    worldCupTitles: 0,
    bestWorldCupFinish: { stage: 'semiFinal', worldCupId: 1, name: 'World Cup 1', season: 1 },
    mostCaps: [{ playerId: 5, firstName: 'Iker', lastName: 'Capas', caps: 12 }],
  },
  champions: [{ season: 2, leagueId: 1, leagueName: 'I.1', groupNumber: 1, teamId: 10, teamName: 'Club Uno', points: 70 }],
  mostTitles: [{ teamId: 10, teamName: 'Club Uno', titles: 1, lastSeason: 2 }],
  awards: [{ season: 2, award: 1, leagueId: 1, leagueName: 'I.1', playerId: 1, firstName: 'Ana', lastName: 'Gol', value: 21 }],
  recordSigning: {
    playerId: 7,
    playerName: 'Caro Fichaje',
    fee: 900000,
    buyerTeamId: 10,
    buyerTeamName: 'Club Uno',
    sellerTeamId: 20,
    sellerTeamName: 'Club Fuera',
    occurredAt: '2026-11-01T10:00:00Z',
  },
  humanClubs: [{ teamId: 11, teamName: 'Club Humano', leagueId: 2, leagueName: 'II.1', tier: 2, groupNumber: 1, position: 3 }],
}

const mocks = vi.hoisted(() => ({ overview: undefined as unknown, isError: false, error: undefined as unknown, refetch: vi.fn() }))

vi.mock('../../api/hooks', () => ({
  useCountryOverview: (code: string | undefined) => ({
    data: code ? mocks.overview : undefined,
    isLoading: false,
    isError: mocks.isError,
    error: mocks.error,
    refetch: mocks.refetch,
  }),
  useCountryLeaders: () => ({ data: [line({}), line({ playerId: 2, firstName: 'Bea', goals: 3, leagueName: 'II.1', leagueTier: 2 })], isLoading: false }),
  useCountryNationals: () => ({
    data: [line({ playerId: 3, firstName: 'Fuera', teamName: 'Club Inglés', teamCountry: 'en', averageRating: 7.5 }), line({})],
    isLoading: false,
  }),
  useCountryTransfers: () => ({ data: [], isLoading: false }),
  useDivisionDetails: () => ({ data: undefined, isLoading: true }),
  useUserTeam: () => ({ data: undefined }),
  useBestXi: () => ({ data: undefined, isLoading: true }),
}))

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/country/:code" element={<CountryPage />} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('CountryPage (openspec country-page)', () => {
  beforeEach(async () => {
    mocks.overview = overview
    mocks.isError = false
    mocks.error = undefined
    mocks.refetch.mockReset()
    stubViewportWidth(360)
    await i18n.changeLanguage('es')
  })
  afterEach(async () => {
    cleanup()
    vi.unstubAllGlobals()
    await i18n.changeLanguage('en')
  })

  it('opens on the summary tab on a phone, with the header and the national team', () => {
    renderAt('/country/es')
    expect(screen.getByRole('heading', { level: 1, name: 'España' })).toBeInTheDocument()
    expect(screen.getByText('Europa · Temporada 3')).toBeInTheDocument()
    expect(screen.getByText('1 con mánager humano')).toBeInTheDocument()
    expect(screen.getAllByRole('tab').map((tab) => tab.textContent)).toEqual(['Resumen', 'Tabla', 'Jugadores', 'Historial'])
    expect(screen.getByRole('tab', { name: 'Resumen', selected: true })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ver selección' })).toHaveAttribute('href', '/team/99')
    expect(screen.getByText('Semifinal')).toBeInTheDocument()
    expect(screen.getByText('Club Humano')).toBeInTheDocument()
    expect(screen.getByText('3º')).toBeInTheDocument()
  })

  it('opens the tab named in the URL: players of the year and national players abroad', () => {
    renderAt('/country/es?tab=players')
    expect(screen.getByRole('tab', { name: 'Jugadores', selected: true })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Jugadores del año' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Mejores jugadores nacionales' })).toBeInTheDocument()
    expect(screen.getByText('Extranjero')).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'Selección nacional' })).not.toBeInTheDocument()
  })

  it('shows history and market, and no cup data', () => {
    renderAt('/country/es?tab=history')
    expect(screen.getByText('Campeones de liga')).toBeInTheDocument()
    expect(screen.getByText('21 goles')).toBeInTheDocument()
    expect(screen.getByText('Caro Fichaje')).toBeInTheDocument()
    expect(screen.queryByText(/copa/i)).not.toBeInTheDocument()
  })

  it('shows every section on one page from md up', () => {
    stubViewportWidth(1280)
    renderAt('/country/es')
    expect(screen.queryByRole('tab', { name: 'Resumen' })).not.toBeInTheDocument()
    for (const title of ['Primera división', 'Jugadores del año', 'Selección nacional', 'Historial', 'Divisiones']) {
      expect(screen.getByRole('region', { name: title })).toBeInTheDocument()
    }
  })

  it('says an unknown or inactive country was not found', () => {
    renderAt('/country/zz')
    expect(screen.getByText('País no encontrado')).toBeInTheDocument()
    cleanup()
    mocks.isError = true
    mocks.error = new ApiError(404, 'GET /v1/countries/jm failed with status 404')
    renderAt('/country/jm')
    expect(screen.getByText('País no encontrado')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Ver todos los países' })).toHaveAttribute('href', '/leagues')
  })

  it('does not call an active country missing when its page just failed to load', () => {
    mocks.isError = true
    mocks.error = new ApiError(500, 'GET /v1/countries/es failed with status 500')
    renderAt('/country/es')
    expect(screen.queryByText('País no encontrado')).not.toBeInTheDocument()
    expect(screen.getByText('No se pudo cargar el país')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Intentar de nuevo' }))
    expect(mocks.refetch).toHaveBeenCalledTimes(1)
  })
})
