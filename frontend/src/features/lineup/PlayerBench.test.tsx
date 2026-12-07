import { fireEvent, render as baseRender, screen, within } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import type { ReactElement } from 'react'
import { describe, expect, it } from 'vitest'
import type { Player } from '../../api/types'
import i18n from '../../i18n'
import { PlayerBench } from './PlayerBench'

// PlayerChip colours its rating from the app theme's rating scale, which doesn't load under jsdom.
const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })
const render = (ui: ReactElement) => baseRender(<ThemeProvider theme={testTheme}>{ui}</ThemeProvider>)

function player(id: number, lastName: string, experience: number, leadership: number): Player {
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
    leadership,
    experience,
    stamina: 70,
    form: 50,
    wage: 0,
    age: 25,
    contractYearsRemaining: 1,
  }
}

const players = [player(1, 'Alpha', 10, 80), player(2, 'Bravo', 60, 20), player(3, 'Charlie', 35, 50)]

function renderBench() {
  render(
    <PlayerBench
      players={players}
      selectedPlayerId={null}
      onSelectPlayer={() => {}}
      onBenchAreaClick={() => {}}
      unavailability={new Map()}
      transferListed={new Set()}
    />,
  )
}

function sortBy(label: string) {
  fireEvent.mouseDown(screen.getByRole('combobox', { name: i18n.t('lineup.sortBy') }))
  fireEvent.click(within(screen.getByRole('listbox')).getByRole('option', { name: label }))
}

/** The bench players' last names, top to bottom. */
function benchOrder(): string[] {
  const names = ['Alpha', 'Bravo', 'Charlie']
  const nodes = names.map((name) => screen.getByText(new RegExp(name)))
  return [...nodes]
    .sort((a, b) => (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1))
    .map((node) => names.find((name) => node.textContent?.includes(name)) ?? '')
}

describe('PlayerBench sort', () => {
  it('sorts by experience, highest first', () => {
    renderBench()
    sortBy(i18n.t('playerCard.skills.experience'))
    expect(benchOrder()).toEqual(['Bravo', 'Charlie', 'Alpha'])
  })

  it('sorts by leadership, highest first, and flips with the arrow', () => {
    renderBench()
    sortBy(i18n.t('playerCard.skills.leadership'))
    expect(benchOrder()).toEqual(['Alpha', 'Charlie', 'Bravo'])

    fireEvent.click(screen.getByRole('button', { name: i18n.t('lineup.sortDescending') }))
    expect(benchOrder()).toEqual(['Bravo', 'Charlie', 'Alpha'])
  })
})
