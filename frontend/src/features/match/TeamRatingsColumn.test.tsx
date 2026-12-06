import { cleanup, render, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import { POSITION_STRIKER, type Player, type PlayerRating } from '../../api/types'
import { TeamRatingsColumn } from './TeamRatingsColumn'

const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

const players: Record<string, Player> = {
  '1': { id: 1, firstName: 'Leo', lastName: 'Fast', age: 24, birthCountry: 'es', specialty: 3 } as Player,
  '2': { id: 2, firstName: 'Leo', lastName: 'Plain', age: 24, birthCountry: 'es', specialty: 0 } as Player,
}
const rating = (playerId: number): PlayerRating => ({
  playerId, teamId: 1, rated: true, rating: 7, minutes: 90, position: POSITION_STRIKER, zone: 0, goals: 0, cards: 0, injury: 0, result: 0,
})

describe('TeamRatingsColumn specialty icon', () => {
  afterEach(cleanup)

  it("shows a player's specialty beside his name, and nothing for a player without one", () => {
    render(
      <ThemeProvider theme={testTheme}>
        <MemoryRouter>
          <TeamRatingsColumn teamId={1} title="Home" startingLineup={null} players={players} ratings={[rating(1), rating(2)]} />
        </MemoryRouter>
      </ThemeProvider>,
    )

    expect(screen.getAllByTestId('specialty-icon')).toHaveLength(1)
    expect(screen.getByRole('img', { name: 'Speedster' })).toBeInTheDocument()
  })
})
