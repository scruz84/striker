import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { CupTie } from '../../api/types'
import i18n from '../../i18n'
import { CupPage } from './CupPage'

// The user's team (id 1) plays in league 50 ("V.3"). Cup 10 is the National Cup, cup 20 the
// division cup of league 50.
let divisionCupId: number | undefined = 20

function tie(tieId: number, homeTeamId: number, awayTeamId: number | null): CupTie {
  return {
    tieId,
    cupId: 20,
    round: 1,
    slotNumber: tieId,
    homeTeamId,
    homeTeamName: `Team ${homeTeamId}`,
    awayTeamId,
    awayTeamName: awayTeamId ? `Team ${awayTeamId}` : '',
    matchDate: awayTeamId ? '2099-01-01T16:00:00Z' : null,
    played: awayTeamId === null,
    homeGoals: 0,
    awayGoals: 0,
    wentToPenalties: false,
    winnerTeamId: awayTeamId === null ? homeTeamId : null,
  }
}

const cups: Record<number, { cup: object; ties: CupTie[] }> = {
  10: {
    cup: { cupId: 10, country: 'es', region: '', season: 4, name: 'Cup', completed: false, championTeamId: null, championTeamName: '', leagueId: null, leagueName: '' },
    ties: [tie(1, 101, 102)],
  },
  20: {
    cup: { cupId: 20, country: 'es', region: '', season: 4, name: 'Division Cup', completed: false, championTeamId: null, championTeamName: '', leagueId: 50, leagueName: 'V.3' },
    // 2 ties and 6 byes, as in a 10-team division cup.
    ties: [tie(2, 1, 3), tie(3, 4, 5), ...[6, 7, 8, 9, 10, 11].map((id, i) => tie(10 + i, id, null))],
  },
}

vi.mock('../../api/hooks', () => ({
  useMe: () => ({ data: { country: 'es' } }),
  useUserTeam: () => ({ data: { team: { id: 1, divisionId: 50 } } }),
  useLatestCupId: () => ({ isLoading: false, data: { cupId: 10 } }),
  useLatestDivisionCupId: () => ({ isLoading: false, data: divisionCupId ? { cupId: divisionCupId } : undefined }),
  useCupDetails: (cupId: number | undefined) => ({ isLoading: false, data: cupId !== undefined ? cups[cupId] : undefined }),
}))

function renderPage() {
  return render(
    <MemoryRouter>
      <CupPage />
    </MemoryRouter>,
  )
}

describe('CupPage domestic cup tabs', () => {
  beforeEach(async () => {
    divisionCupId = 20
    await i18n.changeLanguage('es')
  })

  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it("opens on the user's division cup, with the National Cup a tab away", () => {
    renderPage()
    expect(screen.getByRole('tab', { name: 'Copa de División', selected: true })).toBeInTheDocument()
    expect(screen.getByText('Copa de División (5ª División · Grupo 3) - Temporada 4')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('tab', { name: 'Copa Nacional' }))
    expect(screen.getByText('Copa Nacional - Temporada 4')).toBeInTheDocument()
  })

  it('sums up many byes in one line', () => {
    renderPage()
    expect(screen.getByText('6 equipos pasan directamente a la siguiente ronda')).toBeInTheDocument()
    expect(screen.queryByText(/Team 6 descansa/)).toBeNull()
  })

  it('shows only the National Cup when the league plays in it', () => {
    divisionCupId = undefined
    renderPage()
    expect(screen.queryByRole('tab', { name: 'Copa de División' })).toBeNull()
    expect(screen.getByText('Copa Nacional - Temporada 4')).toBeInTheDocument()
  })
})
