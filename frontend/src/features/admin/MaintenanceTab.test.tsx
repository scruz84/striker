import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AdminMaintenance, MaintenanceTask, StorageInfo } from '../../api/types'
import { ConfirmContext, type ConfirmOptions } from '../../components/confirmDialogContext'
import { NotifyContext } from '../../components/notifyContext'
import i18n from '../../i18n'
import en from '../../i18n/locales/en.json'
import es from '../../i18n/locales/es.json'
import { formatNumber } from '../../utils/formatCurrency'
import { MaintenanceTab } from './MaintenanceTab'

const MB = 1024 * 1024
const state = vi.hoisted(() => ({
  maintenance: undefined as AdminMaintenance | undefined,
  storage: undefined as StorageInfo | undefined,
  refetch: vi.fn(),
  start: vi.fn(),
  setEnd: vi.fn(),
  end: vi.fn(),
  queue: vi.fn(),
  cancel: vi.fn(),
  fixtures: vi.fn(),
}))
vi.mock('../../api/hooks', () => ({
  useAdminMaintenance: () => ({ data: state.maintenance, dataUpdatedAt: Date.now() }),
  useAdminStorage: () => ({ data: state.storage, isError: false, isFetching: false, refetch: state.refetch }),
  useStartMaintenance: () => ({ mutate: state.start, isPending: false }),
  useSetMaintenanceEnd: () => ({ mutate: state.setEnd, isPending: false }),
  useEndMaintenance: () => ({ mutate: state.end, isPending: false }),
  useQueueMaintenanceTask: () => ({ mutate: state.queue, isPending: false }),
  useCancelMaintenanceTask: () => ({ mutate: state.cancel, isPending: false }),
  fetchMaintenanceFixtures: state.fixtures,
}))

const confirm = vi.fn<(options: ConfirmOptions) => Promise<boolean>>()
const tab = () => (
  <NotifyContext.Provider value={{ success: vi.fn(), error: vi.fn() }}>
    <ConfirmContext.Provider value={confirm}>
      <MaintenanceTab />
    </ConfirmContext.Provider>
  </NotifyContext.Provider>
)
const t = i18n.t
const click = (key: string) => fireEvent.click(screen.getByRole('button', { name: t(key) }))
const confirmText = () => {
  const { container } = render(<>{confirm.mock.calls[0][0].message}</>)
  return container.textContent
}

const task = (over: Partial<MaintenanceTask>): MaintenanceTask => ({
  id: 1, kind: 'cleanup', status: 'done', progress: {}, error: null, cancelRequested: false, createdAt: '2026-01-01T10:00:00Z', finishedAt: null, ...over,
})
const closed: AdminMaintenance = { active: false, endsAt: null, secondsLeft: 0, overdue: false, tasks: [], windows: [] }
const open: AdminMaintenance = { ...closed, active: true, endsAt: '2026-01-01T10:30:00Z', secondsLeft: 1200 }

const ALL_MATCHES = ['league', 'playoffs', 'domestic_cups', 'international_cups', 'world_cup', 'national_friendlies', 'club_friendlies']

describe('MaintenanceTab', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    confirm.mockResolvedValue(true)
    state.fixtures.mockResolvedValue(12)
    state.maintenance = closed
    state.storage = {
      databaseBytes: 557 * MB,
      categories: [
        { category: 'instants', bytes: 403 * MB, recoverable: 0, largestTable: 361 * MB },
        { category: 'players', bytes: 50 * MB, recoverable: 47 * MB, largestTable: 48 * MB },
      ],
      recommended: 47 * MB, growthPerDay: null, measuredAt: '2026-01-01T10:00:00Z',
    }
  })

  it('shows the sizes, the instants share and what compacting would recover', () => {
    render(tab())
    expect(screen.getByText('557 MB')).toBeInTheDocument()
    expect(screen.getByText('72 %')).toBeInTheDocument()
    expect(screen.getByText(t('admin.storage.growthUnknown'))).toBeInTheDocument()
    expect(screen.getByText(t('admin.storage.worthCompacting', { size: '47 MB' }))).toBeInTheDocument()
  })

  it('starts after confirming, naming the matches it delays', async () => {
    render(tab())
    click('admin.maintenance.start')
    await waitFor(() => expect(state.start).toHaveBeenCalledWith(30, expect.anything()))
    expect(state.fixtures).toHaveBeenCalledWith(30)
    expect(confirmText()).toContain(t('admin.maintenance.matchesDelayed', { count: 12 }))
  })

  it('does not start when the admin backs out or the time is out of range', async () => {
    confirm.mockResolvedValue(false)
    render(tab())
    click('admin.maintenance.start')
    await waitFor(() => expect(confirm).toHaveBeenCalled())
    expect(state.start).not.toHaveBeenCalled()
    fireEvent.change(screen.getByLabelText(t('admin.maintenance.minutes')), { target: { value: '181' } })
    expect(screen.getByRole('button', { name: t('admin.maintenance.start') })).toBeDisabled()
  })

  it('only queues tasks during maintenance, and says why next to each button', () => {
    render(tab())
    for (const kind of ['cleanup', 'compact']) {
      const submit = screen.getByRole('button', { name: t(`admin.${kind}.submit`) })
      expect(submit).toBeDisabled()
      expect(within(submit.closest('form')!).getByText(t('admin.maintenanceTasks.closed'))).toBeInTheDocument()
    }
  })

  it('warns before deleting the current season too, and queues it', async () => {
    state.maintenance = open
    render(tab())
    fireEvent.click(screen.getByLabelText(t('admin.cleanup.instantsAll')))
    click('admin.cleanup.submit')
    await waitFor(() => expect(state.queue).toHaveBeenCalled())
    expect(state.queue.mock.calls[0][0]).toEqual({
      kind: 'cleanup', instants: 'all', keepSeasons: undefined, matches: ALL_MATCHES, notifications: true, sessions: true,
    })
    expect(confirmText()).toContain(t('admin.cleanup.confirmAll'))
  })

  it('deletes the detail of the chosen kinds of match only', async () => {
    state.maintenance = open
    render(tab())
    const submit = screen.getByRole('button', { name: t('admin.cleanup.submit') })
    const kind = (key: string) => screen.getByRole('checkbox', { name: t(`admin.cleanup.matches.${key}`) })
    fireEvent.click(screen.getByLabelText(t('admin.cleanup.instantsAll')))
    ALL_MATCHES.forEach((key) => fireEvent.click(kind(key)))
    expect(submit).toBeDisabled()
    expect(screen.getByText(t('admin.cleanup.matchesNone'))).toBeInTheDocument()
    fireEvent.click(kind('national_friendlies'))
    fireEvent.click(kind('domestic_cups'))
    fireEvent.click(submit)
    await waitFor(() => expect(state.queue).toHaveBeenCalled())
    expect(state.queue.mock.calls[0][0]).toMatchObject({ instants: 'all', matches: ['domestic_cups', 'national_friendlies'] })
    expect(confirmText()).toContain(t('admin.cleanup.matches.domestic_cups'))
    fireEvent.click(screen.getByLabelText(t('admin.cleanup.instantsNone')))
    expect(screen.queryByText(t('admin.cleanup.matchesTitle'))).not.toBeInTheDocument()
  })

  it('shows how much of a compaction is done', () => {
    state.maintenance = { ...open, tasks: [task({ kind: 'compact', status: 'running' })] }
    const { rerender } = render(tab())
    const bar = () => screen.getByRole('progressbar', { name: t('admin.maintenanceTasks.status.running') })
    expect(screen.getByText(t('admin.compact.preparing'))).toBeInTheDocument()
    expect(bar()).not.toHaveAttribute('aria-valuenow')
    const progress = { percent: 42, tablesDone: 1, tablesTotal: 90, bytesBefore: 557 * MB, bytesAfter: 557 * MB }
    state.maintenance = { ...open, tasks: [task({ kind: 'compact', status: 'running', progress })] }
    rerender(tab())
    expect(screen.getByText(new RegExp(t('admin.compact.percent', { percent: 42 })))).toBeInTheDocument()
    expect(bar()).toHaveAttribute('aria-valuenow', '42')
  })

  it('compacts everything, or the chosen data, saying the disk it needs', async () => {
    state.maintenance = open
    render(tab())
    const submit = screen.getByRole('button', { name: t('admin.compact.submit') })
    expect(screen.getByLabelText(t('admin.compact.all'))).toBeChecked()
    expect(screen.queryByText(t('admin.maintenanceTasks.closed'))).not.toBeInTheDocument()
    expect(screen.getByText(t('admin.compact.diskNeeded', { size: '361 MB' }))).toBeInTheDocument()
    expect(submit).toBeEnabled()
    fireEvent.click(submit)
    const everything = ['instants', 'matches', 'players', 'notifications', 'other']
    await waitFor(() => expect(state.queue).toHaveBeenLastCalledWith({ kind: 'compact', categories: everything }, expect.anything()))
    fireEvent.click(screen.getByLabelText(t('admin.compact.choose')))
    expect(submit).toBeDisabled()
    fireEvent.click(screen.getByRole('checkbox', { name: t('admin.storage.categories.players') }))
    expect(screen.getByText(t('admin.compact.diskNeeded', { size: '48 MB' }))).toBeInTheDocument()
    fireEvent.click(submit)
    await waitFor(() => expect(state.queue).toHaveBeenLastCalledWith({ kind: 'compact', categories: ['players'] }, expect.anything()))
  })

  it('warns that time is up without cancelling, and takes no more tasks', () => {
    state.maintenance = { ...open, overdue: true, secondsLeft: 0, tasks: [task({ kind: 'compact', status: 'running' })] }
    render(tab())
    expect(screen.getByText(t('admin.maintenance.overdue'))).toBeInTheDocument()
    expect(screen.getByRole('button', { name: t('admin.compact.submit') })).toBeDisabled()
    expect(screen.getAllByText(t('admin.maintenanceTasks.overdue'))).toHaveLength(2)
    expect(state.cancel).not.toHaveBeenCalled()
  })

  it('confirms that ending cancels the running task', async () => {
    state.maintenance = { ...open, tasks: [task({ status: 'running' })] }
    render(tab())
    click('admin.maintenance.end')
    await waitFor(() => expect(state.end).toHaveBeenCalled())
    expect(confirmText()).toBe(t('admin.maintenance.confirmEndWithTasks'))
  })

  it('shows results and errors, and measures again when a task finishes', () => {
    state.maintenance = { ...open, tasks: [task({ kind: 'compact', status: 'running' })] }
    const { rerender } = render(tab())
    expect(state.refetch).not.toHaveBeenCalled()
    state.maintenance = {
      ...open,
      tasks: [
        task({ id: 3, progress: { archived: { leagueMatches: 2700, cupTies: 60, friendlies: 30 } }, finishedAt: '2026-01-01T10:07:00Z' }),
        task({ id: 2, status: 'failed', error: 'disk_full', finishedAt: '2026-01-01T10:06:00Z' }),
        task({ kind: 'compact', progress: { tablesDone: 2, tablesTotal: 3, tablesSkipped: 1, bytesBefore: 557 * MB, bytesAfter: 89 * MB }, finishedAt: '2026-01-01T10:05:00Z' }),
      ],
    }
    rerender(tab())
    expect(state.refetch).toHaveBeenCalledTimes(1)
    expect(screen.getByText(t('admin.cleanup.resultInstants', { matches: formatNumber(2790) }))).toBeInTheDocument()
    expect(screen.getByText(t('admin.maintenanceTasks.errors.disk_full'))).toBeInTheDocument()
    expect(screen.getByText(new RegExp(t('admin.compact.result', { before: '557 MB', after: '89 MB', recovered: '468 MB' })))).toBeInTheDocument()
    expect(screen.getByText(new RegExp(t('admin.compact.skipped', { count: 1 })))).toBeInTheDocument()
  })
})

// maintenance-mode "Compact database": the texts name no database product or command.
it('never names the database product', () => {
  expect(JSON.stringify([en, es])).not.toMatch(/vacuum|postgres/i)
})
