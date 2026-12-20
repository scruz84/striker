import { cleanup, render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { FriendliesPage } from './FriendliesPage'

// The challenge form: one row on desktop (opponent, kickoff, side, send), the stacked fields on a phone.

const mutation = { mutate: vi.fn(), isPending: false, isError: false, isSuccess: false }
vi.mock('../../api/hooks', () => ({
  useMe: () => ({ data: { id: 1 } }),
  useUserTeam: () => ({ data: { team: { id: 1 } } }),
  useFriendlyChallengesReceived: () => ({ isLoading: false, data: [] }),
  useFriendlyChallengesSent: () => ({ isLoading: false, data: [] }),
  useUpcomingFriendlies: () => ({ isLoading: false, data: [] }),
  useRecentFriendlies: () => ({ isLoading: false, data: [] }),
  useFriendlySchedule: () => ({ data: { weekdaysMask: 127 } }),
  useChallengeToFriendly: () => mutation,
  useAcceptFriendlyChallenge: () => mutation,
  useRejectFriendlyChallenge: () => mutation,
  useWithdrawFriendlyChallenge: () => mutation,
  useSearch: () => ({ data: undefined, isFetching: false }),
}))
vi.mock('../../components/confirmDialogContext', () => ({ useConfirm: () => vi.fn() }))

const renderPage = () =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter>
        <FriendliesPage />
      </MemoryRouter>
    </QueryClientProvider>,
  )

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('FriendliesPage challenge form', () => {
  it('puts opponent, kickoff, side and the send button on one row on desktop', () => {
    stubViewportWidth(1440)
    renderPage()
    const row = screen.getByTestId('challenge-form-row')
    expect(row.textContent).toContain(i18n.t('friendlies.challenge.opponent'))
    expect(row.textContent).toContain(i18n.t('friendlies.challenge.proposedKickoff'))
    expect(row.textContent).toContain(i18n.t('friendlies.challenge.home'))
    expect(row.textContent).toContain(i18n.t('friendlies.challenge.button'))
  })

  it('keeps the stacked fields on a phone', () => {
    stubViewportWidth(390)
    renderPage()
    expect(screen.queryByTestId('challenge-form-row')).toBeNull()
    expect(screen.getByRole('button', { name: i18n.t('friendlies.challenge.button') })).toBeInTheDocument()
  })
})
