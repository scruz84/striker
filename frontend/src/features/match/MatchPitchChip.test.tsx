import { cleanup, render, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import type { Player } from '../../api/types'
import { MatchPitchChip } from './MatchPitchChip'

const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

function chip(player: Partial<Player>, rating?: number) {
  const full = { id: 1, firstName: 'Leo', lastName: 'Vega', age: 24, shirtNumber: 9, ...player } as Player
  return render(
    <ThemeProvider theme={testTheme}>
      <MemoryRouter>
        <MatchPitchChip player={full} rating={rating} />
      </MemoryRouter>
    </ThemeProvider>,
  )
}

describe('MatchPitchChip specialty icon', () => {
  afterEach(cleanup)

  it('sits beside the surname', () => {
    chip({ specialty: 1 })

    expect(screen.getByRole('img', { name: 'Aerial' })).toBeInTheDocument()
    expect(screen.getByText('Vega')).toBeInTheDocument()
  })

  it('shows nothing for a player without a specialty', () => {
    chip({ specialty: 0 })

    expect(screen.queryByTestId('specialty-icon')).not.toBeInTheDocument()
  })
})
