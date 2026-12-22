import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import i18n from '../i18n'
import { EditableTeamBadge } from './EditableTeamBadge'

vi.mock('../api/hooks', () => ({ useSetCrest: () => ({ mutate: vi.fn(), isPending: false, isError: false }) }))

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(cleanup)

// openspec club-identity "Crest editor within reach".
it('opens the crest editor when the crest is pressed', () => {
  render(<EditableTeamBadge teamId={7} teamName="Real Norte" />)
  expect(screen.queryByRole('dialog')).toBeNull()
  fireEvent.click(screen.getByRole('button', { name: 'Edit crest and colours' }))
  expect(screen.getByRole('dialog')).toHaveTextContent('Crest and colours')
})
