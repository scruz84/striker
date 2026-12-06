import { cleanup, fireEvent, render, screen } from '@testing-library/react'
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

  it('names the specialty in the link label and opens its details with the player line on hover', async () => {
    chip({ specialty: 1 }, 7.5)

    expect(screen.getByRole('link', { name: 'Leo Vega (24) - 7.5, Aerial' })).toBeInTheDocument()

    fireEvent.mouseOver(screen.getByRole('link'))

    const tooltip = await screen.findByRole('tooltip')
    expect(tooltip).toHaveTextContent('Leo Vega (24) - 7.5')
    expect(tooltip).toHaveTextContent('Aerial')
    expect(tooltip).toHaveTextContent('Good side: Finishes crosses')
    // One tooltip for the whole chip, not another one opened by the icon.
    expect(screen.getAllByRole('tooltip')).toHaveLength(1)
  })

  it('keeps the plain player line as the tooltip of a player without a specialty', async () => {
    chip({ specialty: 0 }, 6)

    fireEvent.mouseOver(screen.getByRole('link'))

    expect(await screen.findByRole('tooltip')).toHaveTextContent('Leo Vega (24) - 6.0')
    expect(screen.getByRole('link', { name: 'Leo Vega (24) - 6.0' })).toBeInTheDocument()
  })

  it('shows nothing for a player without a specialty', () => {
    chip({ specialty: 0 })

    expect(screen.queryByTestId('specialty-icon')).not.toBeInTheDocument()
  })
})
