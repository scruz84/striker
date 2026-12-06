import { cleanup, render, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { Player } from '../api/types'
import i18n from '../i18n'
import { SkillChipsRow } from './SkillChipsRow'

const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })

function row(player: Partial<Player>) {
  const full = { goalKeeper: 10, defense: 50, lateral: 50, pass: 50, midfield: 50, dribbling: 50, shot: 50, stamina: 70, form: 55, ...player } as Player
  return render(
    <ThemeProvider theme={testTheme}>
      <SkillChipsRow player={full} />
    </ThemeProvider>,
  )
}

describe('SkillChipsRow experience and leadership', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })
  afterEach(cleanup)

  it('shows the experience and the leadership beside Stamina and Form', () => {
    const { container } = row({ experience: 63, leadership: 82 })

    expect(container.textContent).toContain('STA70')
    expect(container.textContent).toContain('FRM55')
    expect(container.textContent).toContain('EXP63')
    expect(container.textContent).toContain('LDR82')
  })

  it('shows no leadership for a player whose leadership is hidden, but still his experience', () => {
    const { container } = row({ experience: 40, leadership: 0 })

    expect(container.textContent).toContain('EXP40')
    expect(container.textContent).not.toContain('LDR')
  })

  it('labels them in Spanish', async () => {
    await i18n.changeLanguage('es')
    const { container } = row({ experience: 12, leadership: 55 })

    expect(container.textContent).toContain('EXP12')
    expect(container.textContent).toContain('LID55')
  })

  it('leaves a player without the new fields alone', () => {
    const { container } = row({})

    expect(container.textContent).not.toContain('EXP')
    expect(container.textContent).not.toContain('LDR')
  })
})
