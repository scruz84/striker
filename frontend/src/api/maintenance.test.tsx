import { QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { queryClient } from '../app/queryClient'
import { ApiError, api, isMaintenance } from './client'
import { queryKeys, useMaintenance, useMe } from './hooks'

const refusal = { code: 'maintenance', endsAt: '2026-01-01T10:30:00Z', secondsLeft: 600, overdue: false }
const active = { active: true, endsAt: refusal.endsAt, secondsLeft: 600, overdue: false }
const over = { active: false, endsAt: null, secondsLeft: 0, overdue: false }
const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status })
const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>

let answers: Record<string, () => Response>
const fetchMock = vi.fn(async (url: string | URL | Request) => {
  const path = Object.keys(answers).find((p) => String(url).endsWith(p))
  return path ? answers[path]() : json(404, {})
})
const calls = (path: string) => fetchMock.mock.calls.filter(([url]) => String(url).endsWith(path)).length

describe('maintenance', () => {
  beforeEach(() => {
    queryClient.clear()
    fetchMock.mockClear()
    vi.stubGlobal('fetch', fetchMock)
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('learns about it from any refused request, at once', async () => {
    answers = { '/v1/user/team': () => json(503, refusal) }
    const error = await api.get('/v1/user/team').catch((e: unknown) => e)
    expect(isMaintenance(error)).toBe(true)
    expect(queryClient.getQueryData(queryKeys.maintenance)).toEqual(active)
  })

  it('does not take another 503 for maintenance', async () => {
    answers = { '/v1/user/team': () => json(503, { Message: 'down' }) }
    const error = await api.get('/v1/user/team').catch((e: unknown) => e)
    expect(error).toBeInstanceOf(ApiError)
    expect(isMaintenance(error)).toBe(false)
    expect(queryClient.getQueryData(queryKeys.maintenance)).toBeUndefined()
  })

  it('reopens the game by itself within 40 seconds, loading the session again', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    let status: object = active
    answers = { '/v1/maintenance': () => json(200, status), '/v1/auth/me': () => ('active' in status && status.active ? json(503, refusal) : json(200, { id: '1' })) }
    const { result } = renderHook(() => ({ me: useMe(), maintenance: useMaintenance(false) }), { wrapper })
    await waitFor(() => expect(result.current.me.isError).toBe(true))
    expect(calls('/v1/auth/me')).toBe(1)
    status = over
    await act(() => vi.advanceTimersByTimeAsync(32_000))
    await waitFor(() => expect(result.current.me.data).toEqual({ id: '1' }))
    expect(result.current.maintenance.data?.active).toBe(false)
  })

  it('does not keep asking a player while there is none', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    answers = { '/v1/maintenance': () => json(200, over) }
    const { result } = renderHook(() => useMaintenance(false), { wrapper })
    await waitFor(() => expect(result.current.data).toEqual(over))
    await act(() => vi.advanceTimersByTimeAsync(300_000))
    expect(calls('/v1/maintenance')).toBe(1)
  })
})
