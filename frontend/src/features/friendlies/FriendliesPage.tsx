import { useRef, useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import Grid from '@mui/material/Grid'
import Paper from '@mui/material/Paper'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import ToggleButton from '@mui/material/ToggleButton'
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup'
import Typography from '@mui/material/Typography'
import HandshakeOutlinedIcon from '@mui/icons-material/HandshakeOutlined'
import Collapse from '@mui/material/Collapse'
import { useTranslation } from 'react-i18next'
import { Link as RouterLink } from 'react-router-dom'
import { mightStillBeLive } from '../../api/useLiveMatch'
import { useConfirm } from '../../components/confirmDialogContext'
import { EmptyState } from '../../components/EmptyState'
import { PageHeader } from '../../components/PageHeader'
import { TeamAutocomplete } from '../../components/TeamAutocomplete'
import { NestedTeamNameLink, TeamNameLink } from '../../components/TeamNameLink'
import {
  useAcceptFriendlyChallenge,
  useChallengeToFriendly,
  useFriendlyChallengesReceived,
  useFriendlyChallengesSent,
  useFriendlySchedule,
  useMe,
  useRecentFriendlies,
  useRejectFriendlyChallenge,
  useUpcomingFriendlies,
  useUserTeam,
  useWithdrawFriendlyChallenge,
} from '../../api/hooks'
import type { FriendlyChallenge, FriendlyMatch, TeamSearchResult } from '../../api/types'
import {
  defaultKickoffValue,
  KICKOFF_STEP_SECONDS,
  kickoffErrorKey,
  kickoffHelperKey,
  MIN_KICKOFF_LEAD_MINUTES,
  toDateTimeLocalValue,
} from '../../utils/friendlyKickoff'
import { formatDateTime } from '../../utils/formatDate'
import { useIsDesktop } from '../../components/RowList'

export function FriendliesPage() {
  const { t } = useTranslation()
  const { data: loggedUser } = useMe()
  const { data: userTeam } = useUserTeam(!!loggedUser)
  const enabled = !!loggedUser

  const { data: received, isLoading: receivedLoading } = useFriendlyChallengesReceived(enabled)
  const { data: sent, isLoading: sentLoading } = useFriendlyChallengesSent(enabled)
  const { data: upcoming, isLoading: upcomingLoading } = useUpcomingFriendlies(enabled)
  const { data: recent, isLoading: recentLoading } = useRecentFriendlies(enabled)

  const { data: schedule } = useFriendlySchedule(enabled)
  const challenge = useChallengeToFriendly()
  const [opponent, setOpponent] = useState<TeamSearchResult | null>(null)
  const opponentInputRef = useRef<HTMLInputElement>(null)
  const [proposedKickoff, setProposedKickoff] = useState('')
  const [challengerIsHome, setChallengerIsHome] = useState(true)

  const proposedKickoffError = kickoffErrorKey(schedule, proposedKickoff)
  const proposedKickoffAllowed = proposedKickoffError === null
  const proposedKickoffHelp = kickoffHelperKey(schedule, proposedKickoff)

  const handleChallenge = (event: FormEvent) => {
    event.preventDefault()
    if (!opponent) return
    if (proposedKickoff && !proposedKickoffAllowed) return
    challenge.mutate(
      {
        opponentTeamId: opponent.id,
        proposedKickoff: proposedKickoff ? new Date(proposedKickoff).toISOString() : undefined,
        challengerIsHome,
      },
      {
        onSuccess: () => {
          setOpponent(null)
          setProposedKickoff('')
          setChallengerIsHome(true)
        },
      },
    )
  }

  const myTeamId = userTeam?.team.id
  const [helpOpen, setHelpOpen] = useState(false)
  // On desktop the challenge form is one row - opponent, kickoff, side and the button - instead of
  // four full-width controls stacked; a phone keeps the stack.
  const desktop = useIsDesktop()

  const nothingToShow =
    !receivedLoading &&
    !sentLoading &&
    !upcomingLoading &&
    !recentLoading &&
    !received?.length &&
    !sent?.length &&
    !upcoming?.length &&
    !recent?.length

  const opponentField = (
    <TeamAutocomplete
      label={t('friendlies.challenge.opponent')}
      value={opponent}
      onChange={setOpponent}
      excludeTeamId={myTeamId}
      inputRef={opponentInputRef}
    />
  )
  const kickoffField = (
    <TextField
      type="datetime-local"
      label={t('friendlies.challenge.proposedKickoff')}
      value={proposedKickoff}
      onChange={(e) => setProposedKickoff(e.target.value)}
      error={!proposedKickoffAllowed}
      helperText={proposedKickoffHelp ? t(proposedKickoffHelp) : undefined}
      slotProps={{ inputLabel: { shrink: true }, htmlInput: { min: defaultKickoffValue(MIN_KICKOFF_LEAD_MINUTES), step: KICKOFF_STEP_SECONDS } }}
      fullWidth
    />
  )
  const sideToggle = (
    <ToggleButtonGroup
      exclusive
      fullWidth
      value={challengerIsHome}
      aria-label={t('friendlies.challenge.side')}
      onChange={(_event, value: boolean | null) => {
        if (value !== null) setChallengerIsHome(value)
      }}
    >
      <ToggleButton value={true}>{t('friendlies.challenge.home')}</ToggleButton>
      <ToggleButton value={false}>{t('friendlies.challenge.away')}</ToggleButton>
    </ToggleButtonGroup>
  )
  const sendButton = (
    <Button
      type="submit"
      variant="contained"
      disabled={!opponent || challenge.isPending || (!!proposedKickoff && !proposedKickoffAllowed)}
    >
      {t('friendlies.challenge.button')}
    </Button>
  )

  return (
    <Box>
      <PageHeader title={t('friendlies.title')} />
      <Collapse in={helpOpen} unmountOnExit>
        <Alert severity="info" sx={{ mb: 2 }} onClose={() => setHelpOpen(false)}>
          {t('friendlies.subtitle')}
        </Alert>
      </Collapse>
      {!helpOpen && (
        <Button size="small" onClick={() => setHelpOpen(true)} sx={{ mb: 1 }}>
          {t('friendlies.howItWorks')}
        </Button>
      )}

      <Paper sx={{ p: 2, mb: 3 }} component="form" onSubmit={handleChallenge}>
        <Typography variant="subtitle1" gutterBottom>
          {t('friendlies.challenge.title')}
        </Typography>
        {desktop ? (
          <Stack direction="row" spacing={2} sx={{ alignItems: 'flex-start' }} data-testid="challenge-form-row">
            <Box sx={{ flex: 1, minWidth: 0 }}>
              {opponentField}
              {!opponent && (
                <Typography variant="caption" color="text.secondary" component="div" sx={{ mt: 0.5, ml: 1.75 }}>
                  {t('friendlies.challenge.opponentHelper')}
                </Typography>
              )}
            </Box>
            <Box sx={{ width: 260, flexShrink: 0 }}>{kickoffField}</Box>
            <Box sx={{ width: 220, flexShrink: 0 }}>{sideToggle}</Box>
            <Box sx={{ flexShrink: 0, pt: 0.5 }}>{sendButton}</Box>
          </Stack>
        ) : (
          <Stack spacing={2}>
            {opponentField}
            {kickoffField}
            {sideToggle}
            {sendButton}
            {!opponent && (
              <Typography variant="caption" color="text.secondary">
                {t('friendlies.challenge.opponentHelper')}
              </Typography>
            )}
          </Stack>
        )}
        {challenge.isSuccess && <Alert severity="success" sx={{ mt: 1 }}>{t('friendlies.challenge.success')}</Alert>}
        {challenge.isError && <Alert severity="error" sx={{ mt: 1 }}>{t('friendlies.challenge.error')}</Alert>}
      </Paper>

      {nothingToShow ? (
        <EmptyState
          icon={<HandshakeOutlinedIcon fontSize="inherit" />}
          title={t('friendlies.challenge.emptyTitle')}
          text={t('friendlies.challenge.emptyText')}
          action={
            <Button
              variant="contained"
              onClick={() => {
                opponentInputRef.current?.scrollIntoView({ block: 'center', behavior: 'smooth' })
                opponentInputRef.current?.focus()
              }}
            >
              {t('friendlies.challenge.emptyCta')}
            </Button>
          }
        />
      ) : (
        <>
          {(isLoadingOrHas(received, receivedLoading) || isLoadingOrHas(sent, sentLoading)) && (
            <Grid container spacing={2} sx={{ mb: 2 }}>
              {isLoadingOrHas(received, receivedLoading) && (
                <Grid size={{ xs: 12, sm: 6 }}>
                  <ChallengesReceived challenges={received} isLoading={receivedLoading} />
                </Grid>
              )}
              {isLoadingOrHas(sent, sentLoading) && (
                <Grid size={{ xs: 12, sm: 6 }}>
                  <ChallengesSent challenges={sent} isLoading={sentLoading} />
                </Grid>
              )}
            </Grid>
          )}

          <Grid container spacing={2}>
            {isLoadingOrHas(upcoming, upcomingLoading) && (
              <Grid size={{ xs: 12, sm: 6 }}>
                <MatchList
                  title={t('friendlies.upcoming.title')}
                  emptyLabel={t('friendlies.upcoming.empty')}
                  matches={upcoming}
                  isLoading={upcomingLoading}
                  myTeamId={myTeamId}
                  showResult={false}
                />
              </Grid>
            )}
            {isLoadingOrHas(recent, recentLoading) && (
              <Grid size={{ xs: 12, sm: 6 }}>
                <MatchList
                  title={t('friendlies.recent.title')}
                  emptyLabel={t('friendlies.recent.empty')}
                  matches={recent}
                  isLoading={recentLoading}
                  myTeamId={myTeamId}
                  showResult
                />
              </Grid>
            )}
          </Grid>
        </>
      )}
    </Box>
  )
}

// A section is only worth its own card while it loads or has something to show - four stacked "no
// hay..." cards are a screenful of nothing on a phone.
function isLoadingOrHas(items: unknown[] | undefined, isLoading: boolean): boolean {
  return isLoading || !items || items.length > 0
}

function ChallengesReceived({ challenges, isLoading }: { challenges?: FriendlyChallenge[]; isLoading: boolean }) {
  const { t } = useTranslation()
  const acceptChallenge = useAcceptFriendlyChallenge()
  const rejectChallenge = useRejectFriendlyChallenge()
  const confirm = useConfirm()
  const { data: schedule } = useFriendlySchedule(true)
  const [pickingId, setPickingId] = useState<number | null>(null)
  const [kickoff, setKickoff] = useState('')

  const startPicking = (challenge: FriendlyChallenge) => {
    setPickingId(challenge.challengeId)
    setKickoff(
      challenge.proposedKickoff ? toDateTimeLocalValue(new Date(challenge.proposedKickoff)) : defaultKickoffValue(MIN_KICKOFF_LEAD_MINUTES * 2),
    )
  }

  const kickoffError = kickoffErrorKey(schedule, kickoff)
  const kickoffAllowed = kickoffError === null
  const kickoffHelp = kickoffHelperKey(schedule, kickoff)

  const handleReject = async (challenge: FriendlyChallenge) => {
    const ok = await confirm({
      message: t('friendlies.received.confirmReject', { team: challenge.challengerTeamName }),
      confirmLabel: t('friendlies.received.reject'),
      destructive: true,
    })
    if (ok) {
      rejectChallenge.mutate(challenge.challengeId)
    }
  }

  const handleConfirm = (challengeId: number) => {
    if (!kickoff || !kickoffAllowed) return
    acceptChallenge.mutate(
      { challengeId, kickoff: new Date(kickoff).toISOString() },
      { onSuccess: () => setPickingId(null) },
    )
  }

  return (
    <Paper sx={{ p: 2 }}>
      <Typography variant="subtitle1" gutterBottom>
        {t('friendlies.received.title')}
      </Typography>
      {isLoading || !challenges ? (
        <Skeleton variant="rectangular" height={80} />
      ) : challenges.length === 0 ? (
        <Typography variant="body2" color="text.secondary">
          {t('friendlies.received.empty')}
        </Typography>
      ) : (
        <Stack spacing={1.5}>
          {challenges.map((c) => (
            <Stack key={c.challengeId} spacing={1}>
              <Stack direction="row" spacing={1} sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
                <Stack>
                  <Typography variant="body2" sx={{ fontWeight: 600 }}>
                    <TeamNameLink teamId={c.challengerTeamId}>{c.challengerTeamName}</TeamNameLink>
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    {c.challengerIsHome ? t('friendlies.received.youPlayAway') : t('friendlies.received.youPlayHome')}
                  </Typography>
                  {c.proposedKickoff && pickingId !== c.challengeId && (
                    <Typography variant="caption" color="text.secondary">
                      {t('friendlies.received.proposedKickoff', { date: formatDateTime(c.proposedKickoff) })}
                    </Typography>
                  )}
                </Stack>
                {pickingId !== c.challengeId && (
                  <Stack direction="row" spacing={1}>
                    <Button size="small" variant="contained" onClick={() => startPicking(c)}>
                      {t('friendlies.received.accept')}
                    </Button>
                    <Button
                      size="small"
                      color="secondary"
                      onClick={() => handleReject(c)}
                      disabled={rejectChallenge.isPending}
                    >
                      {t('friendlies.received.reject')}
                    </Button>
                  </Stack>
                )}
              </Stack>
              {pickingId === c.challengeId && (
                <Stack direction="row" spacing={1} sx={{ alignItems: 'flex-start', flexWrap: 'wrap' }}>
                  <TextField
                    size="small"
                    type="datetime-local"
                    label={t('friendlies.received.kickoff')}
                    value={kickoff}
                    onChange={(e) => setKickoff(e.target.value)}
                    error={!kickoffAllowed}
                    helperText={kickoffHelp ? t(kickoffHelp) : ' '}
                    slotProps={{ inputLabel: { shrink: true }, htmlInput: { min: defaultKickoffValue(MIN_KICKOFF_LEAD_MINUTES), step: KICKOFF_STEP_SECONDS } }}
                  />
                  <Button
                    size="small"
                    variant="contained"
                    onClick={() => handleConfirm(c.challengeId)}
                    disabled={acceptChallenge.isPending || !kickoff || !kickoffAllowed}
                  >
                    {t('friendlies.received.confirmKickoff')}
                  </Button>
                  <Button size="small" onClick={() => setPickingId(null)}>
                    {t('friendlies.received.cancel')}
                  </Button>
                </Stack>
              )}
            </Stack>
          ))}
        </Stack>
      )}
      {acceptChallenge.isError && <Alert severity="error" sx={{ mt: 1 }}>{t('friendlies.received.acceptError')}</Alert>}
    </Paper>
  )
}

function ChallengesSent({ challenges, isLoading }: { challenges?: FriendlyChallenge[]; isLoading: boolean }) {
  const { t } = useTranslation()
  const withdrawChallenge = useWithdrawFriendlyChallenge()
  const confirm = useConfirm()

  const handleWithdraw = async (challenge: FriendlyChallenge) => {
    const ok = await confirm({
      message: t('friendlies.sent.confirmWithdraw', { team: challenge.opponentTeamName }),
      confirmLabel: t('friendlies.sent.withdraw'),
      destructive: true,
    })
    if (ok) {
      withdrawChallenge.mutate(challenge.challengeId)
    }
  }

  return (
    <Paper sx={{ p: 2 }}>
      <Typography variant="subtitle1" gutterBottom>
        {t('friendlies.sent.title')}
      </Typography>
      {isLoading || !challenges ? (
        <Skeleton variant="rectangular" height={80} />
      ) : challenges.length === 0 ? (
        <Typography variant="body2" color="text.secondary">
          {t('friendlies.sent.empty')}
        </Typography>
      ) : (
        <Stack spacing={1}>
          {challenges.map((c) => (
            <Stack key={c.challengeId} direction="row" spacing={1} sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
              <Stack>
                <Typography variant="body2" sx={{ fontWeight: 600 }}>
                    <TeamNameLink teamId={c.opponentTeamId}>{c.opponentTeamName}</TeamNameLink>
                  </Typography>
                <Typography variant="caption" color="text.secondary">
                  {c.challengerIsHome ? t('friendlies.sent.youPlayHome') : t('friendlies.sent.youPlayAway')}
                </Typography>
              </Stack>
              <Button
                size="small"
                color="secondary"
                onClick={() => handleWithdraw(c)}
                disabled={withdrawChallenge.isPending}
              >
                {t('friendlies.sent.withdraw')}
              </Button>
            </Stack>
          ))}
        </Stack>
      )}
    </Paper>
  )
}

function MatchList({
  title,
  emptyLabel,
  matches,
  isLoading,
  myTeamId,
  showResult,
}: {
  title: string
  emptyLabel: string
  matches?: FriendlyMatch[]
  isLoading: boolean
  myTeamId?: number
  showResult: boolean
}) {
  const { t } = useTranslation()
  return (
    <Paper sx={{ p: 2 }}>
      <Typography variant="subtitle1" gutterBottom>
        {title}
      </Typography>
      {isLoading || !matches ? (
        <Skeleton variant="rectangular" height={80} />
      ) : matches.length === 0 ? (
        <Typography variant="body2" color="text.secondary">
          {emptyLabel}
        </Typography>
      ) : (
        <Stack spacing={1}>
          {matches.map((m) => {
            const isHome = m.homeTeamId === myTeamId
            // See DivisionDetailsPage's identical mightStillBeLive check - played flips true well
            // before the match's result finishes broadcasting live.
            const stillLive = showResult && m.played && mightStillBeLive(m.matchDate)
            return (
              <Stack
                key={m.matchId}
                component={RouterLink}
                to={`/friendlies/${m.matchId}`}
                direction="row"
                spacing={1}
                sx={{ alignItems: 'center', textDecoration: 'none', color: 'inherit', '&:hover': { opacity: 0.8 } }}
              >
                <Typography variant="body2" sx={{ flex: 1, fontWeight: isHome ? 600 : 400 }}>
                  <NestedTeamNameLink teamId={m.homeTeamId}>{m.homeTeamName}</NestedTeamNameLink>
                </Typography>
                {stillLive ? (
                  <Chip label={t('match.live')} color="error" size="small" sx={{ fontWeight: 700 }} />
                ) : (
                  <Typography variant="body2" sx={{ minWidth: 90, textAlign: 'center' }}>
                    {showResult ? `${m.homeGoals} - ${m.awayGoals}` : formatDateTime(m.matchDate)}
                  </Typography>
                )}
                <Typography variant="body2" sx={{ flex: 1, textAlign: 'right', fontWeight: !isHome ? 600 : 400 }}>
                  <NestedTeamNameLink teamId={m.awayTeamId}>{m.awayTeamName}</NestedTeamNameLink>
                </Typography>
              </Stack>
            )
          })}
        </Stack>
      )}
    </Paper>
  )
}
