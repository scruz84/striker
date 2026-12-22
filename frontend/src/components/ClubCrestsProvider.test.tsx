import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { ClubCrestsProvider } from './ClubCrestsProvider'
import { useClubCrest } from './clubCrests'

const mocks = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('../api/client', async (original) => ({ ...(await original<typeof import('../api/client')>()), api: { get: mocks.get } }))

const crest = (primary: string) => ({ teamId: 7, shape: 'round', pattern: 'plain', primary, secondary: 'white' })

function Probe() {
  return <span>{useClubCrest(7)?.primary ?? 'basic'}</span>
}

function open() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={client}>
      <ClubCrestsProvider>
        <Probe />
      </ClubCrestsProvider>
    </QueryClientProvider>,
  )
}

let answer: (crests: unknown) => void
beforeEach(() => {
  localStorage.clear()
  mocks.get.mockImplementation((path: string) =>
    path === '/v1/teams/crests' ? new Promise((resolve) => (answer = resolve)) : Promise.resolve({ id: 1 }),
  )
})
afterEach(() => {
  cleanup()
  mocks.get.mockReset()
})

it('starts from the crests seen last time and then shows the current ones', async () => {
  localStorage.setItem('clubCrests', JSON.stringify([crest('red')]))
  open()
  expect(screen.getByText('red')).toBeInTheDocument()
  await waitFor(() => expect(mocks.get).toHaveBeenCalledWith('/v1/teams/crests'))
  answer([crest('blue')])
  expect(await screen.findByText('blue')).toBeInTheDocument()
  expect(localStorage.getItem('clubCrests')).toContain('blue')
})

it('starts from the basic crests with nothing, or something unreadable, stored', async () => {
  localStorage.setItem('clubCrests', '{oops')
  open()
  expect(screen.getByText('basic')).toBeInTheDocument()
  await waitFor(() => expect(mocks.get).toHaveBeenCalledWith('/v1/teams/crests'))
  answer([crest('blue')])
  expect(await screen.findByText('blue')).toBeInTheDocument()
})
