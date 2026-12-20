import { fireEvent, render as baseRender, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import type { ReactElement } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { UNAVAILABLE_INJURY, type Player, type PlayerUnavailability } from '../../api/types'
import i18n from '../../i18n'
import { PlayerChip } from './PlayerChip'

// The chip colours its rating from the app theme's rating scale (src/theme.ts, which pulls in a
// colour library that doesn't load under jsdom), so the test supplies a plain scale of its own.
const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })
const render = (ui: ReactElement) => baseRender(<ThemeProvider theme={testTheme}>{ui}</ThemeProvider>)

function player(id: number, lastName: string): Player {
  return {
    id,
    teamId: 1,
    firstName: 'P',
    lastName,
    birthDay: '2000-01-01',
    goalKeeper: 50,
    defense: 50,
    lateral: 50,
    pass: 50,
    midfield: 50,
    dribbling: 50,
    shot: 50,
    specialty: 0,
    leadership: 0,
    experience: 0,
    stamina: 70,
    form: 50,
    wage: 0,
    age: 25,
    contractYearsRemaining: 1,
  }
}

const injured: PlayerUnavailability = { playerId: 1, reason: UNAVAILABLE_INJURY, matchesRemaining: 3 }

describe('PlayerChip on the pitch', () => {
  it('says who replaces an unavailable starter', () => {
    render(<PlayerChip player={player(1, 'Injured')} variant="field" unavailability={injured} replacedBy={player(2, 'Garcia')} />)

    expect(screen.getByText(i18n.t('lineup.replacedBy', { name: 'Garcia' }))).toBeInTheDocument()
    expect(screen.getByRole('img')).toHaveAttribute(
      'aria-label',
      `${i18n.t('playerPage.status.injured', { count: 3 })} · ${i18n.t('lineup.replacedBy', { name: 'P Garcia' })}`,
    )
  })

  it('shows no replacement for an available starter', () => {
    render(<PlayerChip player={player(1, 'Fit')} variant="field" replacedBy={player(2, 'Garcia')} />)

    expect(screen.queryByText(i18n.t('lineup.replacedBy', { name: 'Garcia' }))).not.toBeInTheDocument()
  })

  it('shows no replacement line when none is known', () => {
    render(<PlayerChip player={player(1, 'Injured')} variant="field" unavailability={injured} />)

    expect(screen.queryByText(/Replaced by|Le sustituye/)).not.toBeInTheDocument()
  })
})

describe('PlayerChip specialty icon', () => {
  const speedster = { ...player(1, 'Quick'), specialty: 3 as const }

  it('sits beside the name of a player on the pitch and is part of the chip label', () => {
    render(<PlayerChip player={speedster} variant="field" />)

    expect(screen.getByRole('img', { name: 'Speedster' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'P Quick (25), Speedster' })).toBeInTheDocument()
  })

  it('sits beside the name of a bench player', () => {
    render(<PlayerChip player={speedster} variant="bench" />)

    expect(screen.getByRole('img', { name: 'Speedster' })).toBeInTheDocument()
  })

  it.each([['field'], ['bench']] as const)('shows nothing for a player without a specialty (%s)', (variant) => {
    render(<PlayerChip player={player(1, 'Plain')} variant={variant} />)

    expect(screen.queryByTestId('specialty-icon')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'P Plain (25)' })).toBeInTheDocument()
  })
})

describe('PlayerChip specialty tooltip', () => {
  const maker = { ...player(1, 'Maker'), specialty: 6 as const }

  it.each([['field'], ['bench']] as const)('opens the specialty details when the icon is hovered (%s)', async (variant) => {
    render(<PlayerChip player={maker} variant={variant} />)

    fireEvent.mouseOver(screen.getByTestId('specialty-icon'))

    const tooltip = await screen.findByRole('tooltip')
    expect(tooltip).toHaveTextContent('Playmaker')
    expect(tooltip).toHaveTextContent('Good side: +8% Pass and Midfield')
    expect(tooltip).toHaveTextContent('Cost: -20% Defense.')
  })

  it('does not select the player just by hovering the icon', () => {
    let selected = 0
    render(<PlayerChip player={maker} variant="field" onSelect={() => selected++} />)

    fireEvent.mouseOver(screen.getByTestId('specialty-icon'))

    expect(selected).toBe(0)
  })
})

describe('PlayerChip name label width', () => {
  const styles = () => Array.from(document.querySelectorAll('style')).map((el) => el.textContent ?? '').join('\n')

  it('stays inside the 60px chip unless the slot says it has room', () => {
    render(<PlayerChip player={player(1, 'Hernandez')} variant="field" />)

    expect(styles()).not.toContain('max-content')
  })

  it('grows up to the width the slot allows, where container query units exist', () => {
    render(<PlayerChip player={player(1, 'Hernandez')} variant="field" nameMaxWidth="max(60px, min(76px, calc(25cqw - 4px)))" />)

    expect(styles()).toContain('@supports (width: 1cqw)')
    expect(styles()).toContain('max(60px, min(76px, calc(25cqw - 4px)))')
  })
})

// The dense bench row of a wide desktop window: everything on one line, still one tap target.
describe('PlayerChip dense bench row', () => {
  it('shows name, position, age, form and rating in one button that selects the player', () => {
    const onSelect = vi.fn()
    render(<PlayerChip player={{ ...player(1, 'Dense'), form: 61 }} variant="bench" dense onSelect={onSelect} />)
    const button = screen.getByRole('button', { name: /P Dense \(25\)/ })
    expect(button.textContent).toContain('P Dense')
    expect(button.textContent).toContain(i18n.t('lineup.ageShort', { age: 25 }))
    expect(button.textContent).toContain('61')
    expect(button.textContent).toContain('50')
    fireEvent.click(button)
    expect(onSelect).toHaveBeenCalled()
    // The skills still fold away behind the chevron.
    expect(screen.getByRole('button', { name: i18n.t('lineup.showSkills') })).toBeInTheDocument()
  })
})
