import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LoggedUser, MaintenanceStatus } from '../api/types'
import i18n from '../i18n'
import { stubViewportWidth } from '../testUtils/viewport'
import { Layout } from './Layout'

const me = vi.hoisted(() => ({ data: undefined as Partial<LoggedUser> | null | undefined, isError: false }))
const maintenance = vi.hoisted(() => ({ data: undefined as MaintenanceStatus | undefined }))

vi.mock('../api/hooks', () => ({
  useMaintenance: () => ({ data: maintenance.data, dataUpdatedAt: Date.now() }),
  useMe: () => ({ data: me.data, isError: me.isError, isFetching: false, refetch: vi.fn() }),
  useUserTeam: () => ({ data: undefined }),
  useDevLoginUsers: () => ({ data: [] }),
}))
vi.mock('./Header', () => ({ Header: () => null }))
vi.mock('./NavDrawer', () => ({ NavDrawer: ({ variant }: { variant: string }) => <div>nav drawer {variant}</div> }))
vi.mock('./NavRail', () => ({ NavRail: () => <div>nav rail</div> }))
vi.mock('./BottomNav', () => ({ BottomNav: () => <div>bottom nav</div>, BOTTOM_NAV_HEIGHT: 80 }))
vi.mock('./Subheader', () => ({ Subheader: () => null }))
vi.mock('./DetailBackBar', () => ({ DetailBackBar: () => null }))

function renderAt(path: string, user: Partial<LoggedUser> | null | undefined) {
  me.data = user
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/dashboard" element={<div>dashboard page</div>} />
          <Route path="/accept-terms" element={<div>accept terms page</div>} />
          <Route path="/onboarding" element={<div>onboarding page</div>} />
          <Route path="/privacy" element={<div>privacy page</div>} />
          <Route path="/login" element={<div>login page</div>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )
}

describe('Layout terms gate', () => {
  it('sends a user who has not accepted the terms to /accept-terms before anything else', () => {
    renderAt('/dashboard', { id: '1', termsAccepted: false, pendingCountrySelection: false })
    expect(screen.getByText('accept terms page')).toBeInTheDocument()
  })

  it('puts accepting the terms before onboarding for a brand-new sign-in', () => {
    renderAt('/dashboard', { id: '1', termsAccepted: false, pendingCountrySelection: true })
    expect(screen.getByText('accept terms page')).toBeInTheDocument()
    expect(screen.queryByText('onboarding page')).not.toBeInTheDocument()
  })

  it('still sends an accepted but club-less user to onboarding', () => {
    renderAt('/dashboard', { id: '1', termsAccepted: true, pendingCountrySelection: true })
    expect(screen.getByText('onboarding page')).toBeInTheDocument()
  })

  it('does not bounce a brand-new sign-in between the terms and onboarding gates', () => {
    renderAt('/accept-terms', { id: '1', termsAccepted: false, pendingCountrySelection: true })
    expect(screen.getByText('accept terms page')).toBeInTheDocument()
  })

  it('lets a club-less user read the legal texts', () => {
    renderAt('/privacy', { id: '1', termsAccepted: true, pendingCountrySelection: true })
    expect(screen.getByText('privacy page')).toBeInTheDocument()
  })

  it('lets the legal texts be read before accepting', () => {
    renderAt('/privacy', { id: '1', termsAccepted: false, pendingCountrySelection: false })
    expect(screen.getByText('privacy page')).toBeInTheDocument()
  })

  it('does not interfere for a user who accepted, or for a visitor', () => {
    renderAt('/dashboard', { id: '1', termsAccepted: true, pendingCountrySelection: false })
    expect(screen.getByText('dashboard page')).toBeInTheDocument()
  })

  it('leaves visitors alone', () => {
    renderAt('/privacy', null)
    expect(screen.getByText('privacy page')).toBeInTheDocument()
  })
})

// maintenance-mode "Maintenance page".
describe('Layout during maintenance', () => {
  const player = { id: '1', termsAccepted: true, pendingCountrySelection: false }
  const title = () => screen.queryByText(i18n.t('maintenance.title'))
  beforeEach(() => {
    maintenance.data = { active: true, endsAt: '2026-01-01T10:30:00Z', secondsLeft: 600, overdue: false }
  })
  afterEach(() => {
    maintenance.data = undefined
    me.isError = false
  })

  it('shows players and visitors the maintenance page with the time left', () => {
    for (const user of [player, null]) {
      const { unmount } = renderAt('/dashboard', user)
      expect(title()).toBeInTheDocument()
      expect(screen.getByRole('status')).toHaveTextContent(i18n.t('maintenance.timeLeft', { count: 10 }))
      expect(screen.queryByText('dashboard page')).not.toBeInTheDocument()
      unmount()
    }
  })

  it('says it is taking longer once the time is up', () => {
    maintenance.data = { active: true, endsAt: '2026-01-01T10:30:00Z', secondsLeft: 0, overdue: true }
    renderAt('/dashboard', player)
    expect(screen.getByRole('status')).toHaveTextContent(i18n.t('maintenance.overdue'))
  })

  it('keeps the legal texts and the sign-in reachable', () => {
    const { unmount } = renderAt('/privacy', player)
    expect(screen.getByText('privacy page')).toBeInTheDocument()
    unmount()
    renderAt('/login', null)
    expect(screen.getByText('login page')).toBeInTheDocument()
  })

  it('lets an admin in, with a banner', () => {
    renderAt('/dashboard', { ...player, isAdmin: true })
    expect(screen.getByText('dashboard page')).toBeInTheDocument()
    expect(screen.getByText(i18n.t('maintenance.banner', { count: 10 }))).toBeInTheDocument()
  })

  it('waits for the session before shutting anyone out, unless it was refused', () => {
    const { unmount } = renderAt('/dashboard', undefined)
    expect(title()).not.toBeInTheDocument()
    unmount()
    me.isError = true
    renderAt('/dashboard', undefined)
    expect(title()).toBeInTheDocument()
  })

  it('shows nothing about it when there is none', () => {
    maintenance.data = { active: false, endsAt: null, secondsLeft: 0, overdue: false }
    renderAt('/dashboard', player)
    expect(screen.getByText('dashboard page')).toBeInTheDocument()
    expect(title()).not.toBeInTheDocument()
  })
})

// app-navigation "Navigation layout by window width".
describe('Layout navigation', () => {
  afterEach(() => vi.unstubAllGlobals())
  const player = { id: '1', termsAccepted: true, pendingCountrySelection: false }

  it('uses the navigation bar on a phone (Phone)', () => {
    stubViewportWidth(360)
    renderAt('/dashboard', player)
    expect(screen.getByText('bottom nav')).toBeInTheDocument()
    expect(screen.queryByText('nav rail')).not.toBeInTheDocument()
    expect(screen.getByText('nav drawer modal')).toBeInTheDocument()
  })

  it('uses the rail on a laptop (Laptop)', () => {
    stubViewportWidth(1024)
    renderAt('/dashboard', player)
    expect(screen.getByText('nav rail')).toBeInTheDocument()
    expect(screen.queryByText('bottom nav')).not.toBeInTheDocument()
    expect(screen.getByText('nav drawer modal')).toBeInTheDocument()
  })

  it('uses the standard drawer on a desktop (Desktop)', () => {
    stubViewportWidth(1280)
    renderAt('/dashboard', player)
    expect(screen.getByText('nav drawer standard')).toBeInTheDocument()
    expect(screen.queryByText('nav rail')).not.toBeInTheDocument()
    expect(screen.queryByText('bottom nav')).not.toBeInTheDocument()
  })

  it('shows no bar or rail to a user still choosing a country', () => {
    for (const width of [360, 1024]) {
      stubViewportWidth(width)
      renderAt('/onboarding', { ...player, pendingCountrySelection: true })
      expect(screen.queryByText('bottom nav')).not.toBeInTheDocument()
      expect(screen.queryByText('nav rail')).not.toBeInTheDocument()
    }
  })
})
