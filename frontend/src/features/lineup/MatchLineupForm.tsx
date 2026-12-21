import { useEffect, useMemo, useRef, useState } from 'react'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Collapse from '@mui/material/Collapse'
import FormControl from '@mui/material/FormControl'
import Grid from '@mui/material/Grid'
import InputLabel from '@mui/material/InputLabel'
import MenuItem from '@mui/material/MenuItem'
import Paper from '@mui/material/Paper'
import Select, { type SelectChangeEvent } from '@mui/material/Select'
import Stack from '@mui/material/Stack'
import ToggleButton from '@mui/material/ToggleButton'
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup'
import Typography from '@mui/material/Typography'
import AutoFixHighIcon from '@mui/icons-material/AutoFixHighOutlined'
import ContentCopyIcon from '@mui/icons-material/ContentCopy'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import { useTranslation } from 'react-i18next'
import { useBestLineup } from '../../api/hooks'
import {
  FORMATION_LABEL_KEYS,
  MENTALITY_ATTACKING,
  MENTALITY_BALANCED,
  MENTALITY_DEFENSIVE,
  MENTALITY_KEYS,
  ORDER_ACTION_SUBSTITUTION,
  POSITION_GOALKEEPER,
  type Lineup,
  type LineupOrder,
  type LineupPosition,
  type LineupRatingContext,
  type LineupRoles,
  type LineupSubstitution,
  type Player,
} from '../../api/types'
import { bestCorePosition, slotValue } from '../../utils/playerRating'
import { useIsDesktop } from '../../components/RowList'
import { LineupRatingCard, LineupRatingSummary } from './LineupRatingCard'
import { LineupSaveBar } from './LineupSaveBar'
import { LoadPreviousLineupControl } from './LoadPreviousLineupControl'
import { OrdersEditor } from './OrdersEditor'
import { PlayerBench } from './PlayerBench'
import { LINEUP_ROLES, SelectedPlayerPanel, type LineupRole } from './SelectedPlayerPanel'
import { TOUCH } from '../../touchMedia'
import { SoccerPitch } from './SoccerPitch'
import { SubstitutionsEditor } from './SubstitutionsEditor'
import { useLineupSelections } from './useLineupSelections'
import { lineupRatingKey, useLiveLineupRating } from './useLiveLineupRating'
import { useOrderDrafts } from './useOrderDrafts'
import { useSubstitutionDrafts } from './useSubstitutionDrafts'
import { UnavailableStartersWarning } from './UnavailableStartersWarning'
import { useSquadUnavailability } from './useSquadUnavailability'
import { useSquadTransferListed } from './useSquadTransferListed'
import { useUnsavedChangesGuard } from './useUnsavedChangesGuard'

export interface MatchLineupFormProps {
  // i18n key rendered as the form's title, e.g. "friendlies.lineup.title" - interpolated with
  // titleValues (typically just { teamName }).
  titleKey: string
  titleValues?: Record<string, unknown>
  // The team this lineup belongs to - lets the form offer LoadPreviousLineupControl (copy a past
  // league match's lineup straight in). Every per-match caller (MatchDetailsPage,
  // CupTieDetailsPage, FriendlyMatchPage) already has the team loaded to pass here.
  teamId: number
  players: Player[]
  lineup: Lineup
  onSave: (
    formation: number,
    positions: LineupPosition[],
    substitutions: LineupSubstitution[],
    mentality: number,
    orders: LineupOrder[],
    roles: LineupRoles,
  ) => void
  isSaving: boolean
  isError: boolean
  isSuccess: boolean
  // Shows the planned-substitutions section below the pitch/bench editor. Set by every caller:
  // the per-match forms (MatchDetailsPage, CupTieDetailsPage, FriendlyMatchPage), which schedule up
  // to MAX_SCHEDULED_SUBSTITUTIONS for that specific match, and both standing-default editors
  // (LineupEditorPage's league/cup and friendly tabs, each with its own independent set). A match
  // that schedules none falls back to the substitutions of the lineup it plays (see backend
  // common.GetSubstitutionsForMatch/GetSubstitutionsForCupTie and common.GetLineupsForFriendly: a
  // friendly falls back to the friendly default's own set, never the league/cup one).
  substitutionsEnabled?: boolean
  // Shows the conditional-orders section (see OrdersEditor) - every lineup that can schedule
  // substitutions except the friendly default, which carries no orders.
  ordersEnabled?: boolean
  // A red-card suspension carries no sanction into a friendly (see useSquadUnavailability) - set
  // this for FriendlyMatchPage's caller so a suspended-only player isn't wrongly flagged/blocked.
  isFriendly?: boolean
  // Set by LineupEditorPage's friendly-default form: a team's standing default lineup is
  // general-purpose rather than scoped to one matchday's squad, so an unavailable starter is shown
  // as informational only and never blocks saving (mirrors LineupForm's league/cup default -
  // see useLineupSelections' enforceAvailability). Per-match forms (FriendlyMatchPage,
  // MatchDetailsPage, CupTieDetailsPage) leave this off and keep the hard block.
  isDefaultLineup?: boolean
  // Render without the outlined card and heading - for a form that already sits directly on its
  // page (the standing-lineup editor), where a wrapping card only costs the pitch ~30px of width.
  embedded?: boolean
  // What the live team rating (openspec lineup-rating) rates this lineup for: the fixture, or the
  // standing default it edits. Every caller sets it; without it no rating is shown.
  ratingContext?: LineupRatingContext
}

// A formation/pitch/bench editor scoped to one specific match (league, cup tie, or friendly)
// rather than the team's standing default lineup - shared by MatchDetailsPage (league),
// CupTieDetailsPage (cup), and FriendlyMatchPage (friendly), which each save via their own
// per-kind endpoint (see useSetMatchLineup/useSetCupTieLineup/useSetFriendlyLineup).
export function MatchLineupForm({
  titleKey,
  titleValues,
  teamId,
  players,
  lineup,
  onSave,
  isSaving,
  isError,
  isSuccess,
  substitutionsEnabled,
  ordersEnabled,
  isFriendly,
  isDefaultLineup,
  embedded = false,
  ratingContext,
}: MatchLineupFormProps) {
  const { t } = useTranslation()
  const unavailability = useSquadUnavailability(isFriendly)
  const transferListed = useSquadTransferListed()
  const {
    formation,
    setFormation,
    loadLineup,
    counts,
    visibleSelections,
    usedPlayerIds,
    isComplete,
    unavailableStarters,
    benchPlayers,
    getPlayer,
    selectedPlayerId,
    selectedPosition,
    handleSlotClick,
    handleBenchPlayerClick,
    handleBenchAreaClick,
    clearSelection,
  } = useLineupSelections(players, lineup, unavailability, !isDefaultLineup)
  const {
    substitutionDrafts,
    usedSubOutIds,
    usedSubInIds,
    handleAddSubstitution,
    handleRemoveSubstitution,
    handleSubstitutionChange,
    resetSubstitutionDrafts,
    restoreSubstitutionDrafts,
    validSubstitutions,
  } = useSubstitutionDrafts(lineup, usedPlayerIds, unavailability)
  const {
    orderDrafts,
    handleAddOrder,
    handleRemoveOrder,
    handleOrderChange,
    resetOrderDrafts,
    restoreOrderDrafts,
    ordersValid,
    validOrders,
  } = useOrderDrafts(lineup, usedPlayerIds)

  const starters = players.filter((p) => usedPlayerIds.has(p.id))
  // How the side plays (openspec/specs/match-simulation "Team mentality"), saved with the lineup.
  const [mentality, setMentality] = useState(lineup.mentality ?? MENTALITY_BALANCED)
  // The optional captain and set-piece takers (openspec match-simulation "Lineup roles"), saved
  // with the lineup; a role whose player has left the squad reads automatic.
  const [roles, setRoles] = useState<LineupRoles>(() => squadRoles(lineup, players))

  // Who would take each unavailable starter's slot if the match kicked off now (computed by the
  // server for the saved lineup). Dropped once the manager has fielded the replacement himself.
  const replacements = useMemo(() => {
    const byStarter = new Map<number, Player>()
    for (const r of lineup.projectedReplacements ?? []) {
      const replacement = players.find((p) => p.id === r.playerInId)
      if (replacement && !usedPlayerIds.has(replacement.id)) {
        byStarter.set(r.playerOutId, replacement)
      }
    }
    return byStarter
  }, [lineup.projectedReplacements, players, usedPlayerIds])

  // See LineupEditorPage's identical handler: loading a different match's lineup can un-start a
  // player a planned substitution still names as playerOutId, so any in-progress drafts are
  // cleared alongside it rather than left stranded.
  const handleLoadPreviousLineup = (loaded: Lineup) => {
    loadLineup(loaded)
    resetSubstitutionDrafts()
    resetOrderDrafts()
    setMentality(loaded.mentality ?? MENTALITY_BALANCED)
    setRoles(squadRoles(loaded, players))
  }

  const handleFormationChange = (event: SelectChangeEvent<number>) => {
    setFormation(Number(event.target.value))
  }

  // A goalkeeper never takes set pieces: a taker who ends up in goal is dropped back to automatic
  // rather than blocking the save.
  const goalkeeperId = visibleSelections.find((s) => s.position === POSITION_GOALKEEPER)?.playerId ?? null
  const isGoalkeeper = (player: Player) =>
    player.id === goalkeeperId || (!usedPlayerIds.has(player.id) && bestCorePosition(player) === POSITION_GOALKEEPER)
  const savableRoles: LineupRoles = {
    captainId: roles.captainId,
    penaltyTakerId: takerOrAutomatic(roles.penaltyTakerId, players, isGoalkeeper),
    freeKickTakerId: takerOrAutomatic(roles.freeKickTakerId, players, isGoalkeeper),
  }
  const handleToggleRole = (role: LineupRole, playerId: number) =>
    setRoles((prev) => ({ ...prev, [role]: prev[role] === playerId ? undefined : playerId }))
  const roleBadges = new Map<number, string>()
  for (const { role, key } of LINEUP_ROLES) {
    const id = savableRoles[role]
    if (id !== undefined) {
      const label = t(`lineup.roles.badge.${key}`)
      roleBadges.set(id, roleBadges.has(id) ? `${roleBadges.get(id)} ${label}` : label)
    }
  }

  const canSave = isComplete && (!ordersEnabled || ordersValid)
  const handleSubmit = () => {
    if (!canSave) return
    const positions = visibleSelections.map((s) => ({ position: s.position, playerId: s.playerId as number }))
    onSave(formation, positions, substitutionsEnabled ? validSubstitutions : [], mentality, ordersEnabled ? validOrders : [], savableRoles)
  }

  // "Unsaved changes" = the editor differs from what was last saved (or loaded, before the first
  // save). The snapshot is taken when Save is pressed and promoted to the baseline once the save
  // reports success, so an edit made while the request is in flight still counts as unsaved.
  const currentKey = JSON.stringify({
    formation,
    mentality,
    roles: savableRoles,
    visibleSelections,
    drafts: substitutionsEnabled ? substitutionDrafts : [],
    orders: ordersEnabled ? orderDrafts : [],
  })
  const [initialKey] = useState(currentKey)
  const pendingKey = useRef<string | null>(null)
  const [savedKey, setSavedKey] = useState<string | null>(null)
  const dirty = currentKey !== (savedKey ?? initialKey)

  // The live team rating of what is on screen, and of the saved lineup it is compared with - the
  // latter promoted with the same save-success snapshot as the "unsaved changes" baseline.
  const ratingKey = ratingContext ? lineupRatingKey(ratingContext, formation, mentality, visibleSelections) : null
  const [savedRatingKey, setSavedRatingKey] = useState(ratingKey)
  const pendingRatingKey = useRef<string | null>(null)
  const liveRating = useLiveLineupRating(ratingKey, savedRatingKey)

  useEffect(() => {
    if (isSuccess && pendingKey.current !== null) {
      setSavedKey(pendingKey.current)
      pendingKey.current = null
      setSavedRatingKey(pendingRatingKey.current)
    }
  }, [isSuccess])
  useUnsavedChangesGuard(dirty)

  // "Best XI" (openspec team-lineups "Best XI button"): puts the server's best XI for the formation on
  // screen, unsaved. The notice about it, with its undo, goes as soon as the manager changes anything.
  const bestLineup = useBestLineup()
  const [bestNotice, setBestNotice] = useState<BestLineupNotice | null>(null)
  const xi = visibleSelections.filter((s): s is LineupPosition => s.playerId !== '')
  const xiKey = xiKeyOf(formation, xi)
  const handleBestLineup = () => {
    if (!ratingContext) return
    bestLineup.mutate(
      { formation, context: ratingContext },
      {
        onSuccess: (best) => {
          if (isComplete && unavailableStarters.length === 0 && xiValue(xi, players) >= xiValue(best.positions, players)) {
            setBestNotice({ key: xiKey, already: true })
            return
          }
          const starts = new Set(best.positions.map((p) => p.playerId))
          const fits = (d: { playerOutId: number | ''; playerInId: number | '' }) =>
            (d.playerOutId === '' || starts.has(d.playerOutId)) && (d.playerInId === '' || !starts.has(d.playerInId))
          const keptSubstitutions = substitutionDrafts.filter(fits)
          const keptOrders = orderDrafts.filter((o) => o.action !== ORDER_ACTION_SUBSTITUTION || fits(o))
          loadLineup({ ...lineup, ...best })
          restoreSubstitutionDrafts(keptSubstitutions)
          restoreOrderDrafts(keptOrders)
          setBestNotice({
            key: xiKeyOf(best.formation, best.positions),
            already: false,
            dropped: substitutionDrafts.length - keptSubstitutions.length + orderDrafts.length - keptOrders.length,
            undo: () => {
              loadLineup({ ...lineup, formation, positions: xi })
              restoreSubstitutionDrafts(substitutionDrafts)
              restoreOrderDrafts(orderDrafts)
              setBestNotice(null)
            },
          })
        },
      },
    )
  }

  const [copyOpen, setCopyOpen] = useState(false)
  // Desktop (from md): formation, mentality and copy share one toolbar row and the team rating sits
  // above the bench; from lg the pitch and the bench split the width and the bench rows are one
  // line each, so the whole squad sits beside the pitch. A phone keeps its own layout.
  const desktop = useIsDesktop()
  const theme = useTheme()
  const wide = useMediaQuery(theme.breakpoints.up('lg'), { noSsr: true })
  const selectedPlayer = selectedPlayerId === null ? undefined : players.find((p) => p.id === selectedPlayerId)

  const formationSelect = (
    <FormControl sx={{ flex: { sm: 1 }, minWidth: { xs: 0, md: 190 }, maxWidth: { sm: 280 } }}>
      <InputLabel id="match-formation-label">{t('lineup.formation')}</InputLabel>
      <Select labelId="match-formation-label" label={t('lineup.formation')} value={formation} onChange={handleFormationChange}>
        {Object.keys(FORMATION_LABEL_KEYS).map((value) => (
          <MenuItem key={value} value={Number(value)}>
            {t(FORMATION_LABEL_KEYS[Number(value)])}
          </MenuItem>
        ))}
      </Select>
    </FormControl>
  )
  const copyButton = (
    <Button
      variant={copyOpen ? 'contained' : 'outlined'}
      startIcon={<ContentCopyIcon />}
      onClick={() => setCopyOpen((open) => !open)}
      aria-expanded={copyOpen}
    >
      {t('lineup.copyFromMatch')}
    </Button>
  )
  const bestButton = ratingContext && (
    <Button variant="outlined" startIcon={<AutoFixHighIcon />} onClick={handleBestLineup} disabled={bestLineup.isPending}>
      {t('lineup.bestXi.button')}
    </Button>
  )
  const mentalityLabel = (
    <Typography variant="caption" color="text.secondary" component="div" id="match-mentality-label" sx={{ flexShrink: 0 }}>
      {t('lineup.mentality.label')}
    </Typography>
  )
  const mentalityToggle = (
    <ToggleButtonGroup
      value={mentality}
      exclusive
      size="small"
      fullWidth
      aria-labelledby="match-mentality-label"
      onChange={(_, value: number | null) => {
        if (value !== null) setMentality(value)
      }}
      sx={{ maxWidth: { sm: 360 }, '& .MuiToggleButton-root': { py: 0.25, px: 0.75, minHeight: 32, [TOUCH]: { minHeight: 44 }, textTransform: 'none', lineHeight: 1.2 } }}
    >
      {[MENTALITY_DEFENSIVE, MENTALITY_BALANCED, MENTALITY_ATTACKING].map((value) => (
        <ToggleButton key={value} value={value}>
          {t(`lineup.mentality.${MENTALITY_KEYS[value]}`)}
        </ToggleButton>
      ))}
    </ToggleButtonGroup>
  )
  const ratingCard = ratingContext && <LineupRatingCard live={liveRating} />

  const content = (
    <>
      {!embedded && (
        <Typography variant="h6" sx={{ mb: { xs: 1, sm: 2 } }}>
          {t(titleKey, titleValues)}
        </Typography>
      )}

      {desktop ? (
        <Stack direction="row" useFlexGap sx={{ mb: 1, alignItems: 'center', flexWrap: 'wrap', columnGap: 2, rowGap: 1 }} data-testid="lineup-toolbar">
          {formationSelect}
          <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flex: 1, minWidth: 290 }}>
            {mentalityLabel}
            {mentalityToggle}
          </Stack>
          {bestButton}
          {copyButton}
        </Stack>
      ) : (
        <>
          {/* A phone gives the selector the full width (its labels were cut to "Balanc…" beside the copy button). */}
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ mb: 1, alignItems: { xs: 'stretch', sm: 'center' } }}>
            {formationSelect}
            <Stack direction="row" spacing={1} sx={{ flexShrink: 0, '& > *': { flex: { xs: '1 1 auto', sm: 'none' }, px: { xs: 1.5, sm: 3 }, whiteSpace: 'nowrap' } }}>
              {bestButton}
              {copyButton}
            </Stack>
          </Stack>
          <Stack direction="row" spacing={1} sx={{ mb: 1, alignItems: 'center' }}>
            {mentalityLabel}
            {mentalityToggle}
          </Stack>
        </>
      )}
      <Collapse in={copyOpen} unmountOnExit>
        <LoadPreviousLineupControl
          teamId={teamId}
          onLoad={(loaded) => {
            handleLoadPreviousLineup(loaded)
            setCopyOpen(false)
          }}
        />
      </Collapse>

      <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 0, mb: 1.5 }}>
        {t('lineup.tapHint')}
      </Typography>

      {bestLineup.isError && (
        <Alert severity="error" sx={{ mb: { xs: 1, sm: 2 } }}>
          {t('lineup.bestXi.error')}
        </Alert>
      )}
      {bestNotice?.key === xiKey && (
        <Alert
          severity={bestNotice.already ? 'success' : 'info'}
          sx={{ mb: { xs: 1, sm: 2 } }}
          action={
            bestNotice.undo && (
              <Button color="inherit" size="small" onClick={bestNotice.undo}>
                {t('lineup.bestXi.undo')}
              </Button>
            )
          }
        >
          {t(bestNotice.already ? 'lineup.bestXi.already' : 'lineup.bestXi.placed')}
          {!!bestNotice.dropped && ` ${t('lineup.bestXi.dropped', { count: bestNotice.dropped })}`}
        </Alert>
      )}
      {unavailableStarters.length > 0 && (
        <UnavailableStartersWarning players={unavailableStarters} blocking={!isDefaultLineup} />
      )}
      {isError && (
        <Alert severity="error" sx={{ mb: { xs: 1, sm: 2 } }}>
          {t('lineup.saveError')}
        </Alert>
      )}

      {!desktop && ratingCard}

      <Grid container spacing={{ xs: 1, sm: 2 }}>
        <Grid size={{ xs: 12, md: 8, lg: 6 }}>
          <SoccerPitch
            counts={counts}
            getPlayer={getPlayer}
            selectedPlayerId={selectedPlayerId}
            onSlotClick={handleSlotClick}
            unavailability={unavailability}
            transferListed={transferListed}
            replacements={replacements}
            roleBadges={roleBadges}
          />
          {selectedPlayer && (
            <SelectedPlayerPanel
              player={selectedPlayer}
              position={selectedPosition}
              positions={Object.keys(counts).map(Number)}
              onClear={clearSelection}
              roles={savableRoles}
              onToggleRole={(role) => handleToggleRole(role, selectedPlayer.id)}
              isGoalkeeper={isGoalkeeper(selectedPlayer)}
            />
          )}
          <RolesSummary roles={savableRoles} players={players} />
        </Grid>
        <Grid size={{ xs: 12, md: 4, lg: 6 }}>
          {desktop && ratingCard}
          <PlayerBench
            dense={wide}
            slotPosition={selectedPosition}
            players={benchPlayers}
            selectedPlayerId={selectedPlayerId}
            onSelectPlayer={handleBenchPlayerClick}
            onBenchAreaClick={handleBenchAreaClick}
            unavailability={unavailability}
            transferListed={transferListed}
          />
        </Grid>
      </Grid>

      {/* Side by side from 1536px when both exist, so the page is not one long column. Below that each
          takes the full width, where a desktop change or order fits on one row with its names whole. */}
      <Box
        sx={{
          display: 'grid',
          columnGap: 2,
          gridTemplateColumns: { xs: '1fr', xl: substitutionsEnabled && ordersEnabled ? '1fr 1fr' : '1fr' },
          alignItems: 'start',
        }}
      >
        {substitutionsEnabled && (
          <SubstitutionsEditor
            starters={starters}
            benchPlayers={benchPlayers}
            unavailability={unavailability}
            drafts={substitutionDrafts}
            usedSubOutIds={usedSubOutIds}
            usedSubInIds={usedSubInIds}
            onAdd={handleAddSubstitution}
            onRemove={handleRemoveSubstitution}
            onChange={handleSubstitutionChange}
          />
        )}

        {ordersEnabled && (
          <OrdersEditor
            starters={starters}
            benchPlayers={benchPlayers}
            unavailability={unavailability}
            drafts={orderDrafts}
            onAdd={handleAddOrder}
            onRemove={handleRemoveOrder}
            onChange={handleOrderChange}
          />
        )}
      </Box>

      <LineupSaveBar
        dirty={dirty}
        canSave={canSave}
        saving={isSaving}
        saved={isSuccess && !dirty}
        hint={!isComplete && unavailableStarters.length === 0 ? t('lineup.cantSaveHint') : undefined}
        summary={ratingContext ? <LineupRatingSummary live={liveRating} /> : undefined}
        onSave={() => {
          pendingKey.current = currentKey
          pendingRatingKey.current = ratingKey
          handleSubmit()
        }}
      />
    </>
  )

  return embedded ? <Box>{content}</Box> : <Paper variant="outlined" sx={{ p: { xs: 1.5, sm: 2 } }}>{content}</Paper>
}

interface BestLineupNotice {
  /** The XI it is about (see xiKeyOf): it shows while that XI is still the one on screen. */
  key: string
  already: boolean
  /** Planned changes and orders left out because their players no longer fit. */
  dropped?: number
  undo?: () => void
}

/** The same XI in the same slots always gives the same key, whatever the order of its positions. */
function xiKeyOf(formation: number, positions: LineupPosition[]): string {
  return [formation, ...positions.map((p) => `${p.position}:${p.playerId}`).sort()].join('|')
}

/** An XI's total slot value - what the best XI maximizes. */
function xiValue(positions: LineupPosition[], players: Player[]): number {
  return positions.reduce((total, { position, playerId }) => {
    const player = players.find((p) => p.id === playerId)
    return player ? total + slotValue(player, position) : total
  }, 0)
}

/** The lineup's roles, dropping any whose player is no longer in the squad. */
function squadRoles(lineup: Lineup, players: Player[]): LineupRoles {
  const inSquad = (id?: number) => (id !== undefined && players.some((p) => p.id === id) ? id : undefined)
  return { captainId: inSquad(lineup.captainId), penaltyTakerId: inSquad(lineup.penaltyTakerId), freeKickTakerId: inSquad(lineup.freeKickTakerId) }
}

function takerOrAutomatic(id: number | undefined, players: Player[], isGoalkeeper: (p: Player) => boolean): number | undefined {
  const player = id === undefined ? undefined : players.find((p) => p.id === id)
  return player && !isGoalkeeper(player) ? id : undefined
}

/** "Captain: Pérez · Penalties: automatic · Free kicks: Ruiz", under the pitch. */
function RolesSummary({ roles, players }: { roles: LineupRoles; players: Player[] }) {
  const { t } = useTranslation()
  const name = (id?: number) => {
    const player = id === undefined ? undefined : players.find((p) => p.id === id)
    return player ? player.lastName : t('lineup.roles.automatic')
  }
  return (
    <Typography variant="caption" color="text.secondary" component="p" sx={{ mt: 1, mb: 0 }} data-testid="lineup-roles-summary">
      {LINEUP_ROLES.map(({ role, key }) => `${t(`lineup.roles.${key}`)}: ${name(roles[role])}`).join(' · ')}
    </Typography>
  )
}
