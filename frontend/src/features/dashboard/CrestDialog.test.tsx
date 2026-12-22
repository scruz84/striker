import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ClubCrestsContext } from '../../components/clubCrests'
import i18n from '../../i18n'
import type { Crest } from '../../utils/crest'
import { CrestDialog } from './CrestDialog'

const mocks = vi.hoisted(() => ({ mutate: vi.fn(), isError: false }))
vi.mock('../../api/hooks', () => ({ useSetCrest: () => ({ mutate: mocks.mutate, isPending: false, isError: mocks.isError }) }))

const current: Crest = { shape: 'round', pattern: 'plain', primary: 'red', secondary: 'white' }

function open(crest?: Crest) {
  const onClose = vi.fn()
  render(
    <ClubCrestsContext.Provider value={new Map(crest ? [[7, crest]] : [])}>
      <CrestDialog teamId={7} teamName="Real Norte" onClose={onClose} />
    </ClubCrestsContext.Provider>,
  )
  return onClose
}

const choose = (group: string, option: string) => fireEvent.click(within(screen.getByRole('group', { name: group })).getByRole('button', { name: option }))

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(() => {
  cleanup()
  mocks.mutate.mockReset()
  mocks.isError = false
})

// openspec club-identity "Crest design".
describe('CrestDialog', () => {
  it('starts from the crest in use and saves the changes', () => {
    const onClose = open(current)
    expect(within(screen.getByRole('group', { name: 'Shape' })).getByRole('button', { name: 'Round' })).toHaveAttribute('aria-pressed', 'true')
    choose('Shape', 'Hexagon')
    choose('Pattern', 'Sash')
    choose('Second colour', 'Black')
    fireEvent.click(screen.getByRole('button', { name: 'Save crest' }))
    expect(mocks.mutate.mock.calls[0][0]).toEqual({ shape: 'hexagon', pattern: 'sash', primary: 'red', secondary: 'black' })
    mocks.mutate.mock.calls[0][1].onSuccess()
    expect(onClose).toHaveBeenCalled()
  })

  it('swaps the colours when both would be the same', () => {
    open(current)
    choose('Main colour', 'White')
    fireEvent.click(screen.getByRole('button', { name: 'Save crest' }))
    expect(mocks.mutate.mock.calls[0][0]).toMatchObject({ primary: 'white', secondary: 'red' })
  })

  it('offers the automatic crest only to a club that left it', () => {
    open(current)
    fireEvent.click(screen.getByRole('button', { name: 'Use the automatic one' }))
    expect(mocks.mutate.mock.calls[0][0]).toBeNull()
    cleanup()
    open()
    expect(screen.queryByRole('button', { name: 'Use the automatic one' })).toBeNull()
  })

  it('says when the crest could not be saved', () => {
    mocks.isError = true
    open()
    expect(screen.getByRole('alert')).toHaveTextContent('Could not save the crest')
  })
})
