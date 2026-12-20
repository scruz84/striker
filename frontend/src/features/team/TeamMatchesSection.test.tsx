import { cleanup, render, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { RIVALRY_CLASICO, type TeamMatchSummary } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { MatchesList } from './TeamMatchesSection'

// The Matches page on desktop (from md): one line per match in aligned columns under a header,
// each a link to the match; a phone - and the team page's recent-matches card - keep the two-line rows.

const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

const match = (matchId: number, overrides: Partial<TeamMatchSummary> = {}): TeamMatchSummary => ({
  kind: 'league',
  matchId,
  opponentId: 9,
  opponentName: `Rival ${matchId}`,
  isHome: true,
  matchDate: '2020-01-0' + matchId + 'T18:00:00Z',
  played: true,
  homeGoals: 2,
  awayGoals: 1,
  ...overrides,
})

const renderList = (desktopRows: boolean) =>
  render(
    <ThemeProvider theme={testTheme}>
      <MemoryRouter>
        <MatchesList matches={[match(1, { rivalry: RIVALRY_CLASICO }), match(2, { kind: 'cup', isHome: false, homeGoals: 0 })]} emptyKey="team.matches.noPlayed" desktopRows={desktopRows} />
      </MemoryRouter>
    </ThemeProvider>,
  )

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('MatchesList on desktop', () => {
  it('shows one line per match under a header, each a link to its match', () => {
    stubViewportWidth(1440)
    renderList(true)
    expect(screen.getByTestId('listing-header').textContent).toBe('DateCompetitionOpponentResult')
    const rows = screen.getAllByTestId('match-row')
    expect(rows).toHaveLength(2)
    expect(rows[0].getAttribute('href')).toBe('/match/1')
    expect(rows[0].textContent).toContain('Clásico')
    expect(rows[0].textContent).toContain('Rival 1')
    expect(rows[0].textContent).toContain('W')
    expect(rows[0].textContent).toContain('2 - 1')
    expect(rows[1].textContent).toContain('Cup')
    expect(rows[1].textContent).toContain('0 - 1')
  })

  it('keeps the two-line rows on a phone and outside the Matches page', () => {
    stubViewportWidth(390)
    renderList(true)
    expect(screen.queryByTestId('match-row')).toBeNull()
    cleanup()
    stubViewportWidth(1440)
    renderList(false)
    expect(screen.queryByTestId('match-row')).toBeNull()
    expect(screen.getByText('Rival 1')).toBeTruthy()
  })
})
