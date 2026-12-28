import { useEffect, useRef, useState } from 'react'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Checkbox from '@mui/material/Checkbox'
import Chip from '@mui/material/Chip'
import Divider from '@mui/material/Divider'
import FormControl from '@mui/material/FormControl'
import FormControlLabel from '@mui/material/FormControlLabel'
import FormGroup from '@mui/material/FormGroup'
import FormHelperText from '@mui/material/FormHelperText'
import FormLabel from '@mui/material/FormLabel'
import Grid from '@mui/material/Grid'
import LinearProgress from '@mui/material/LinearProgress'
import Radio from '@mui/material/Radio'
import RadioGroup from '@mui/material/RadioGroup'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import { useTranslation } from 'react-i18next'
import {
  fetchMaintenanceFixtures,
  useAdminMaintenance,
  useAdminStorage,
  useCancelMaintenanceTask,
  useEndMaintenance,
  useQueueMaintenanceTask,
  useSetMaintenanceEnd,
  useStartMaintenance,
} from '../../api/hooks'
import type { AdminMaintenance, CleanupMatches, MaintenanceTask, StorageCategory, StorageInfo } from '../../api/types'
import { useConfirm } from '../../components/confirmDialogContext'
import { useNotify } from '../../components/notifyContext'
import { formatBytes } from '../../utils/formatBytes'
import { formatNumber } from '../../utils/formatCurrency'
import { formatDateTime } from '../../utils/formatDate'
import { useMaintenanceTimeLeft } from '../maintenance/useMaintenanceTimeLeft'
import { AdminSection } from './components/AdminSection'
import { SettingCard } from './components/SettingCard'
import { useAdminFeedback } from './useAdminFeedback'

const MIN_MINUTES = 5
const MAX_MINUTES = 180
const DEFAULT_MINUTES = 30
const MAX_KEEP_SEASONS = 10
// From this much on, compacting is worth it (common.CompactMinRecoverableBytes).
const WORTH_COMPACTING_BYTES = 8 * 1024 * 1024
// The sessions' table is never compacted, so that nobody's request waits for it.
const COMPACTABLE: StorageCategory[] = ['instants', 'matches', 'players', 'notifications', 'other']

// common.CleanupMatches.
const CLEANUP_MATCHES: CleanupMatches[] = ['league', 'playoffs', 'domestic_cups', 'international_cups', 'world_cup', 'national_friendlies', 'club_friendlies']

/** Storage, maintenance mode and its tasks (openspec/specs/maintenance-mode), in the order they are
 * needed: is it time, close the game, clean up. */
export function MaintenanceTab() {
  const { data: maintenance, dataUpdatedAt } = useAdminMaintenance()
  const storage = useAdminStorage()

  // A finished task changed the sizes: measure again.
  const finished = maintenance?.tasks.filter((task) => task.finishedAt).length
  const lastFinishedId = maintenance?.tasks.find((task) => task.finishedAt)?.id
  const finishedKey = maintenance && `${finished}-${lastFinishedId}`
  const seen = useRef(finishedKey)
  const { refetch } = storage
  useEffect(() => {
    if (seen.current !== undefined && seen.current !== finishedKey) {
      void refetch()
    }
    seen.current = finishedKey
  }, [finishedKey, refetch])

  return (
    <>
      <StorageSection storage={storage.data} failed={storage.isError} measuring={storage.isFetching} onRefresh={() => void refetch()} />
      {maintenance ? (
        <>
          <ModeSection maintenance={maintenance} readAt={dataUpdatedAt} />
          <TasksSection maintenance={maintenance} storage={storage.data} />
          <HistorySection windows={maintenance.windows} />
        </>
      ) : (
        <Skeleton variant="rectangular" height={200} />
      )}
    </>
  )
}

interface StorageSectionProps {
  storage?: StorageInfo
  failed: boolean
  measuring: boolean
  onRefresh: () => void
}

function StorageSection({ storage, failed, measuring, onRefresh }: StorageSectionProps) {
  const { t } = useTranslation()
  if (!storage) {
    return (
      <AdminSection title={t('admin.storage.title')}>
        {failed ? <Alert severity="error">{t('admin.storage.error')}</Alert> : <Skeleton variant="rectangular" height={160} />}
      </AdminSection>
    )
  }
  const share = (bytes: number) => (storage.databaseBytes > 0 ? (100 * bytes) / storage.databaseBytes : 0)
  const instants = storage.categories.find((c) => c.category === 'instants')
  const worthIt = storage.recommended >= WORTH_COMPACTING_BYTES
  return (
    <AdminSection title={t('admin.storage.title')} description={t('admin.storage.description')}>
      <Stack direction="row" sx={{ flexWrap: 'wrap', columnGap: 4, rowGap: 1.5, mb: 2 }}>
        <Figure label={t('admin.storage.total')} value={formatBytes(storage.databaseBytes)} />
        <Figure
          label={t('admin.storage.growth')}
          value={storage.growthPerDay === null ? t('admin.storage.growthUnknown') : t('admin.storage.perDay', { size: formatBytes(storage.growthPerDay) })}
        />
        <Figure label={t('admin.storage.instantsShare')} value={`${Math.round(share(instants?.bytes ?? 0))} %`} />
        <Figure label={t('admin.storage.recoverable')} value={formatBytes(storage.recommended)} />
      </Stack>
      <Alert severity={worthIt ? 'info' : 'success'} sx={{ mb: 2 }}>
        {worthIt ? t('admin.storage.worthCompacting', { size: formatBytes(storage.recommended) }) : t('admin.storage.nothingToCompact')}
      </Alert>
      <Stack component="ul" spacing={1.5} sx={{ m: 0, p: 0, listStyle: 'none' }}>
        {storage.categories.map((c) => (
          <Box component="li" key={c.category}>
            <Stack direction="row" sx={{ justifyContent: 'space-between', flexWrap: 'wrap', columnGap: 2 }}>
              <Typography variant="body2">{t(`admin.storage.categories.${c.category}`)}</Typography>
              <Typography variant="body2" color="text.secondary">
                {formatBytes(c.bytes)}
                {c.recoverable >= WORTH_COMPACTING_BYTES && ` · ${t('admin.storage.categoryRecoverable', { size: formatBytes(c.recoverable) })}`}
              </Typography>
            </Stack>
            <LinearProgress
              variant="determinate"
              value={Math.min(100, share(c.bytes))}
              aria-label={t(`admin.storage.categories.${c.category}`)}
              sx={{ mt: 0.5, height: 6, borderRadius: 3 }}
            />
          </Box>
        ))}
      </Stack>
      <Stack direction="row" spacing={2} sx={{ mt: 2, alignItems: 'center' }}>
        <Button size="small" onClick={onRefresh} disabled={measuring}>
          {t('admin.storage.refresh')}
        </Button>
        <Typography variant="caption" color="text.secondary">
          {t('admin.storage.measuredAt', { date: formatDateTime(storage.measuredAt) })}
        </Typography>
      </Stack>
    </AdminSection>
  )
}

function Figure({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <Typography variant="caption" color="text.secondary" component="p">
        {label}
      </Typography>
      <Typography variant="h6" component="p">
        {value}
      </Typography>
    </div>
  )
}

function ModeSection({ maintenance, readAt }: { maintenance: AdminMaintenance; readAt: number }) {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const feedback = useAdminFeedback()
  const start = useStartMaintenance()
  const setEnd = useSetMaintenanceEnd()
  const end = useEndMaintenance()
  const [minutes, setMinutes] = useState(String(DEFAULT_MINUTES))
  const [checking, setChecking] = useState(false)
  const minutesLeft = useMaintenanceTimeLeft(maintenance, readAt)
  const value = Number(minutes)
  const invalid = !Number.isInteger(value) || value < MIN_MINUTES || value > MAX_MINUTES
  const pending = checking || start.isPending || setEnd.isPending || end.isPending

  const handleStart = async () => {
    setChecking(true)
    const fixtures = await fetchMaintenanceFixtures(value).catch(() => undefined)
    setChecking(false)
    const matches = fixtures === undefined ? t('admin.maintenance.matchesUnknown') : t('admin.maintenance.matchesDelayed', { count: fixtures })
    const ok = await confirm({
      title: t('admin.maintenance.confirmStartTitle'),
      message: `${t('admin.maintenance.confirmStart', { count: value })} ${matches}`,
      confirmLabel: t('admin.maintenance.start'),
      destructive: true,
    })
    if (ok) {
      start.mutate(value, feedback('admin.maintenance.started', 'admin.maintenance.startError'))
    }
  }

  const handleEnd = async () => {
    const running = maintenance.tasks.some((task) => task.status === 'running' || task.status === 'queued')
    const ok = await confirm({
      title: t('admin.maintenance.confirmEndTitle'),
      message: t(running ? 'admin.maintenance.confirmEndWithTasks' : 'admin.maintenance.confirmEnd'),
      confirmLabel: t('admin.maintenance.end'),
      destructive: running,
    })
    if (ok) {
      end.mutate(undefined, feedback('admin.maintenance.ended'))
    }
  }

  return (
    <Box sx={{ mb: 2 }}>
      <SettingCard
        title={t('admin.maintenance.title')}
        description={t('admin.maintenance.description')}
        submitLabel={t(maintenance.active ? 'admin.maintenance.setEnd' : 'admin.maintenance.start')}
        onSubmit={maintenance.active ? () => setEnd.mutate(value, feedback('admin.maintenance.endMoved')) : () => void handleStart()}
        pending={pending}
        invalid={invalid}
        errorText={invalid ? t('admin.maintenance.minutesError', { min: MIN_MINUTES, max: MAX_MINUTES }) : undefined}
        color={maintenance.active ? 'primary' : 'warning'}
      >
        {maintenance.active && (
          <Alert
            severity="warning"
            sx={{ width: '100%' }}
            action={
              <Button color="inherit" size="small" onClick={() => void handleEnd()} disabled={pending}>
                {t('admin.maintenance.end')}
              </Button>
            }
          >
            {maintenance.overdue
              ? t('admin.maintenance.overdue')
              : t('admin.maintenance.active', { count: minutesLeft, date: formatDateTime(maintenance.endsAt ?? '') })}
          </Alert>
        )}
        <TextField
          label={t(maintenance.active ? 'admin.maintenance.newMinutes' : 'admin.maintenance.minutes')}
          type="number"
          size="small"
          value={minutes}
          onChange={(event) => setMinutes(event.target.value)}
          error={invalid}
          slotProps={{ htmlInput: { min: MIN_MINUTES, max: MAX_MINUTES } }}
          sx={{ width: { xs: '100%', sm: 220 } }}
        />
      </SettingCard>
    </Box>
  )
}

function TasksSection({ maintenance, storage }: { maintenance: AdminMaintenance; storage?: StorageInfo }) {
  const { t } = useTranslation()
  // Why nothing can be queued now. Each card says it next to its button: on a phone the two do not fit
  // on one screen, and a disabled button with no reason in sight looks broken.
  const blocked = maintenance.overdue ? t('admin.maintenanceTasks.overdue') : maintenance.active ? undefined : t('admin.maintenanceTasks.closed')
  return (
    <AdminSection title={t('admin.maintenanceTasks.title')} description={t('admin.maintenanceTasks.description')}>
      <Grid container spacing={2}>
        <Grid size={{ xs: 12, md: 6 }}>
          <CleanupForm blocked={blocked} />
        </Grid>
        <Grid size={{ xs: 12, md: 6 }}>
          <CompactForm blocked={blocked} storage={storage} />
        </Grid>
      </Grid>
      {maintenance.tasks.length > 0 && (
        <>
          <Typography variant="subtitle2" sx={{ mt: 3, mb: 1 }}>
            {t('admin.maintenanceTasks.list')}
          </Typography>
          <Stack component="ul" divider={<Divider component="li" aria-hidden />} spacing={1.5} sx={{ m: 0, p: 0, listStyle: 'none' }}>
            {maintenance.tasks.map((task) => (
              <TaskRow key={task.id} task={task} />
            ))}
          </Stack>
        </>
      )}
    </AdminSection>
  )
}

type CleanupInstants = '' | 'seasons' | 'all'

interface CheckListProps<T extends string> {
  options: T[]
  chosen: T[]
  onChange: (chosen: T[]) => void
  label: (option: T) => string
}

function CheckList<T extends string>({ options, chosen, onChange, label }: CheckListProps<T>) {
  return options.map((option) => (
    <FormControlLabel
      key={option}
      control={
        <Checkbox
          size="small"
          checked={chosen.includes(option)}
          onChange={(event) => onChange(options.filter((o) => (o === option ? event.target.checked : chosen.includes(o))))}
        />
      }
      label={label(option)}
    />
  ))
}

function BlockedNotice({ reason }: { reason?: string }) {
  return reason ? (
    <Alert severity="warning" sx={{ width: '100%' }}>
      {reason}
    </Alert>
  ) : null
}

function CleanupForm({ blocked }: { blocked?: string }) {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const feedback = useAdminFeedback()
  const queue = useQueueMaintenanceTask()
  const [instants, setInstants] = useState<CleanupInstants>('seasons')
  const [keepSeasons, setKeepSeasons] = useState('1')
  const [matches, setMatches] = useState(CLEANUP_MATCHES)
  const [notifications, setNotifications] = useState(true)
  const [sessions, setSessions] = useState(true)
  const keep = Number(keepSeasons)
  const badKeep = instants === 'seasons' && (keepSeasons === '' || !Number.isInteger(keep) || keep < 0 || keep > MAX_KEEP_SEASONS)

  const matchesLabel = (kind: CleanupMatches) => t(`admin.cleanup.matches.${kind}`)

  const handleSubmit = async () => {
    const parts = [
      instants === 'seasons' && t('admin.cleanup.confirmSeasons', { count: keep }),
      instants === 'all' && t('admin.cleanup.confirmAll'),
      instants !== '' && matches.length < CLEANUP_MATCHES.length && t('admin.cleanup.confirmMatches', { matches: matches.map(matchesLabel).join(', ') }),
      notifications && t('admin.cleanup.confirmNotifications'),
      sessions && t('admin.cleanup.confirmSessions'),
    ].filter((part): part is string => !!part)
    const ok = await confirm({
      title: t('admin.cleanup.confirmTitle'),
      message: (
        <>
          <Box component="ul" sx={{ mt: 0, pl: 2.5 }}>
            {parts.map((part) => (
              <li key={part}>{part}</li>
            ))}
          </Box>
          {t('admin.cleanup.confirmIrreversible')}
        </>
      ),
      confirmLabel: t('admin.cleanup.submit'),
      destructive: true,
    })
    if (ok) {
      queue.mutate(
        {
          kind: 'cleanup',
          instants,
          keepSeasons: instants === 'seasons' ? keep : undefined,
          matches: instants === '' ? undefined : matches,
          notifications,
          sessions,
        },
        feedback('admin.maintenanceTasks.queued', 'admin.maintenanceTasks.queueError'),
      )
    }
  }

  return (
    <SettingCard
      title={t('admin.cleanup.title')}
      description={t('admin.cleanup.description')}
      submitLabel={t('admin.cleanup.submit')}
      onSubmit={() => void handleSubmit()}
      pending={queue.isPending}
      invalid={!!blocked || badKeep || (instants !== '' && matches.length === 0) || (instants === '' && !notifications && !sessions)}
      errorText={badKeep ? t('admin.instantArchive.rangeError') : undefined}
      color="error"
    >
      <FormControl sx={{ width: '100%' }}>
        <FormLabel id="cleanup-instants">{t('admin.cleanup.instants')}</FormLabel>
        <RadioGroup aria-labelledby="cleanup-instants" value={instants} onChange={(event) => setInstants(event.target.value as CleanupInstants)}>
          <FormControlLabel value="seasons" control={<Radio size="small" />} label={t('admin.cleanup.instantsSeasons')} />
          <FormControlLabel value="all" control={<Radio size="small" />} label={t('admin.cleanup.instantsAll')} />
          <FormControlLabel value="" control={<Radio size="small" />} label={t('admin.cleanup.instantsNone')} />
        </RadioGroup>
      </FormControl>
      {instants === 'seasons' && (
        <TextField
          label={t('admin.instantArchive.keepSeasons')}
          type="number"
          size="small"
          value={keepSeasons}
          onChange={(event) => setKeepSeasons(event.target.value)}
          error={badKeep}
          slotProps={{ htmlInput: { min: 0, max: MAX_KEEP_SEASONS } }}
          sx={{ width: { xs: '100%', sm: 260 } }}
        />
      )}
      {instants !== '' && (
        <FormControl component="fieldset" sx={{ width: '100%' }} error={matches.length === 0}>
          <FormLabel component="legend">{t('admin.cleanup.matchesTitle')}</FormLabel>
          <FormGroup>
            <CheckList options={CLEANUP_MATCHES} chosen={matches} onChange={setMatches} label={matchesLabel} />
          </FormGroup>
          <FormHelperText sx={{ mx: 0 }}>
            {t(matches.length === 0 ? 'admin.cleanup.matchesNone' : instants === 'all' ? 'admin.cleanup.spaceNow' : 'admin.cleanup.spaceLater')}
          </FormHelperText>
        </FormControl>
      )}
      <FormGroup sx={{ width: '100%' }}>
        <FormControlLabel
          control={<Checkbox size="small" checked={notifications} onChange={(event) => setNotifications(event.target.checked)} />}
          label={t('admin.cleanup.notifications')}
        />
        <FormControlLabel
          control={<Checkbox size="small" checked={sessions} onChange={(event) => setSessions(event.target.checked)} />}
          label={t('admin.cleanup.sessions')}
        />
      </FormGroup>
      <BlockedNotice reason={blocked} />
    </SettingCard>
  )
}

function CompactForm({ blocked, storage }: { blocked?: string; storage?: StorageInfo }) {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const feedback = useAdminFeedback()
  const queue = useQueueMaintenanceTask()
  const [what, setWhat] = useState<'all' | 'choose'>('all')
  const [chosen, setChosen] = useState<StorageCategory[]>([])

  const categories = what === 'all' ? COMPACTABLE : chosen
  // Each table is written again before the old copy goes, so the largest one says how much room it takes.
  const diskNeeded = Math.max(0, ...(storage?.categories ?? []).filter((c) => categories.includes(c.category)).map((c) => c.largestTable))

  const handleSubmit = async () => {
    const ok = await confirm({
      title: t('admin.compact.confirmTitle'),
      message: `${t('admin.compact.confirm')} ${diskNeeded > 0 ? t('admin.compact.diskNeeded', { size: formatBytes(diskNeeded) }) : ''}`,
      confirmLabel: t('admin.compact.submit'),
    })
    if (ok) {
      queue.mutate(
        { kind: 'compact', categories },
        feedback('admin.maintenanceTasks.queued', 'admin.maintenanceTasks.queueError'),
      )
    }
  }

  return (
    <SettingCard
      title={t('admin.compact.title')}
      description={t('admin.compact.description')}
      submitLabel={t('admin.compact.submit')}
      onSubmit={() => void handleSubmit()}
      pending={queue.isPending}
      invalid={!!blocked || (what === 'choose' && chosen.length === 0)}
    >
      <FormControl sx={{ width: '100%' }}>
        <FormLabel id="compact-what">{t('admin.compact.what')}</FormLabel>
        <RadioGroup aria-labelledby="compact-what" value={what} onChange={(event) => setWhat(event.target.value as typeof what)}>
          <FormControlLabel value="all" control={<Radio size="small" />} label={t('admin.compact.all')} />
          <FormControlLabel value="choose" control={<Radio size="small" />} label={t('admin.compact.choose')} />
        </RadioGroup>
      </FormControl>
      {what === 'choose' && (
        <FormGroup sx={{ width: '100%', pl: 3 }}>
          <CheckList options={COMPACTABLE} chosen={chosen} onChange={setChosen} label={(category) => t(`admin.storage.categories.${category}`)} />
        </FormGroup>
      )}
      {diskNeeded > 0 && (
        <Alert severity="info" sx={{ width: '100%' }}>
          {t('admin.compact.diskNeeded', { size: formatBytes(diskNeeded) })}
        </Alert>
      )}
      <BlockedNotice reason={blocked} />
    </SettingCard>
  )
}

const STATUS_COLOR = { queued: 'default', running: 'info', done: 'success', failed: 'error', cancelled: 'default' } as const
const TASK_ERRORS = ['disk_full', 'interrupted']

function TaskRow({ task }: { task: MaintenanceTask }) {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const notify = useNotify()
  const cancel = useCancelMaintenanceTask()
  const pending = task.status === 'queued' || task.status === 'running'

  const handleCancel = async () => {
    const ok = await confirm({
      title: t('admin.maintenanceTasks.confirmCancelTitle'),
      message: t(`admin.maintenanceTasks.confirmCancel.${task.kind}`),
      confirmLabel: t('admin.maintenanceTasks.cancel'),
      destructive: true,
    })
    if (ok) {
      cancel.mutate(task.id, { onError: () => notify.error(t('admin.genericError')) })
    }
  }

  return (
    <Box component="li">
      <Stack direction="row" spacing={1} useFlexGap sx={{ alignItems: 'center', flexWrap: 'wrap', rowGap: 0.5 }}>
        <Typography variant="body2" sx={{ fontWeight: 600 }}>
          {t(`admin.${task.kind}.title`)}
        </Typography>
        <Chip
          size="small"
          color={STATUS_COLOR[task.status]}
          label={t(pending && task.cancelRequested ? 'admin.maintenanceTasks.status.cancelling' : `admin.maintenanceTasks.status.${task.status}`)}
        />
        <Typography variant="caption" color="text.secondary">
          {formatDateTime(task.finishedAt ?? task.createdAt)}
        </Typography>
        {pending && !task.cancelRequested && (
          <Button size="small" color="error" onClick={() => void handleCancel()} disabled={cancel.isPending} sx={{ ml: 'auto' }}>
            {t('admin.maintenanceTasks.cancel')}
          </Button>
        )}
      </Stack>
      <TaskProgress task={task} />
      {task.status === 'failed' && (
        <Typography variant="body2" color="error">
          {t(`admin.maintenanceTasks.errors.${TASK_ERRORS.includes(task.error ?? '') ? task.error : 'error'}`)}
        </Typography>
      )}
    </Box>
  )
}

function TaskProgress({ task }: { task: MaintenanceTask }) {
  const { t } = useTranslation()
  const p = task.progress
  const lines: string[] = []
  if (task.kind === 'cleanup') {
    if (p.archived) {
      const matches = p.archived.leagueMatches + p.archived.cupTies + p.archived.friendlies
      lines.push(t('admin.cleanup.resultInstants', { matches: formatNumber(matches) }))
    }
    if (p.notifications) lines.push(t('admin.cleanup.resultNotifications', { rows: formatNumber(p.notifications) }))
    if (p.sessions) lines.push(t('admin.cleanup.resultSessions', { rows: formatNumber(p.sessions) }))
    if (task.status === 'done' && lines.length === 0) lines.push(t('admin.cleanup.resultNothing'))
  } else if (task.status !== 'queued') {
    const total = p.tablesTotal ?? 0
    if (task.status === 'running') {
      lines.push(total > 0 ? t('admin.compact.percent', { percent: p.percent ?? 0 }) : t('admin.compact.preparing'))
    }
    if (p.bytesBefore && p.bytesAfter && total > 0) {
      lines.push(
        t('admin.compact.result', {
          before: formatBytes(p.bytesBefore),
          after: formatBytes(p.bytesAfter),
          recovered: formatBytes(Math.max(0, p.bytesBefore - p.bytesAfter)),
        }),
      )
      lines.push(t('admin.compact.tables', { done: p.tablesDone ?? 0, total }))
    } else if (task.status === 'done') {
      lines.push(t('admin.compact.resultNothing'))
    }
    if (p.tablesSkipped) lines.push(t('admin.compact.skipped', { count: p.tablesSkipped }))
  }
  return (
    <>
      {lines.length > 0 && (
        <Typography variant="body2" color="text.secondary">
          {lines.join(' · ')}
        </Typography>
      )}
      {task.status === 'running' && (
        <LinearProgress
          aria-label={t('admin.maintenanceTasks.status.running')}
          sx={{ mt: 1 }}
          {...((p.tablesTotal ?? 0) > 0 && { variant: 'determinate' as const, value: p.percent ?? 0 })}
        />
      )}
    </>
  )
}

function HistorySection({ windows }: { windows: AdminMaintenance['windows'] }) {
  const { t } = useTranslation()
  const past = windows.filter((w) => w.endedAt)
  if (past.length === 0) return null
  return (
    <AdminSection title={t('admin.maintenance.history')}>
      <Stack component="ul" spacing={0.5} sx={{ m: 0, p: 0, listStyle: 'none' }}>
        {past.map((w) => (
          <Typography component="li" variant="body2" key={w.id}>
            {formatDateTime(w.startedAt)} – {formatDateTime(w.endedAt ?? '')} · {t(`admin.maintenance.endReason.${w.endReason ?? 'expired'}`)}
          </Typography>
        ))}
      </Stack>
    </AdminSection>
  )
}
