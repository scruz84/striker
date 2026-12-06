import { cleanup, render, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { Player } from '../api/types'
import i18n from '../i18n'
import { PlayerConditionPanel } from './PlayerConditionPanel'

const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

function panel(player: Partial<Player>) {
  return render(
    <ThemeProvider theme={testTheme}>
      <PlayerConditionPanel player={{ stamina: 70, form: 55, ...player } as Player} />
    </ThemeProvider>,
  )
}

describe('PlayerConditionPanel experience and leadership', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })
  afterEach(cleanup)

  it('shows both bars with their values', () => {
    panel({ experience: 63, leadership: 82 })

    expect(screen.getByText('Experience')).toBeInTheDocument()
    expect(screen.getByText('63')).toBeInTheDocument()
    expect(screen.getByText('Leadership')).toBeInTheDocument()
    expect(screen.getByText('82')).toBeInTheDocument()
  })

  it("shows the experience of another club's player but no leadership bar when it is hidden", () => {
    panel({ experience: 40, leadership: 0 })

    expect(screen.getByText('Experience')).toBeInTheDocument()
    expect(screen.queryByText('Leadership')).not.toBeInTheDocument()
  })

  it('labels them in Spanish', async () => {
    await i18n.changeLanguage('es')
    panel({ experience: 12, leadership: 55 })

    expect(screen.getByText('Experiencia')).toBeInTheDocument()
    expect(screen.getByText('Liderazgo')).toBeInTheDocument()
  })
})
