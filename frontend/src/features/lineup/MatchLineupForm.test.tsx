import { act, fireEvent, render as baseRender, screen } from '@testing-library/react'
import { createTheme, ThemeProvider } from '@mui/material/styles'
import type { ReactElement } from 'react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  FORMATION_BALANCED,
  POSITION_DEFENSE,
  POSITION_GOALKEEPER,
  POSITION_LATERAL_DEFENSE_LEFT,
  POSITION_LATERAL_DEFENSE_RIGHT,
  POSITION_LATERAL_MIDFIELD_LEFT,
  POSITION_LATERAL_MIDFIELD_RIGHT,
  POSITION_MIDFIELD,
  POSITION_STRIKER,
  type Lineup,
  type Player,
  type RateLineupRequest,
} from '../../api/types'
import i18n from '../../i18n'
import { lightTheme } from '../../theme'
import { TOUCH } from '../../touchMedia'
import { stubViewportWidth } from '../../testUtils/viewport'
import { MatchLineupForm } from './MatchLineupForm'

const testTheme = createTheme({ palette: { rating: ['#ccc', '#bbb', '#aaa', '#999', '#888'] } })
const render = (ui: ReactElement) => baseRender(<ThemeProvider theme={testTheme}>{ui}</ThemeProvider>)

const guard = vi.hoisted(() => ({ dirty: [] as boolean[] }))
// Every request the live rating made (null = disabled); the fake server rates any draft fielding
// player 12 at 69.5 and the rest at 68.3.
const rated = vi.hoisted(() => ({ requests: [] as (RateLineupRequest | null)[] }))

// The fake server's best XI, and what it was asked for.
const best = vi.hoisted(() => ({ requests: [] as unknown[], answer: { formation: 0, positions: [] as { position: number; playerId: number }[] } }))

vi.mock('../../api/hooks', () => ({
  useBestLineup: () => ({
    isPending: false,
    isError: false,
    mutate: (request: unknown, { onSuccess }: { onSuccess: (answer: typeof best.answer) => void }) => {
      best.requests.push(request)
      onSuccess(best.answer)
    },
  }),
  useMe: () => ({ data: { id: 1 } }),
  useUserTeam: () => ({ data: { team: { id: 7, name: 'Test FC' }, players: [] } }),
  useTeamMatches: () => ({ data: [] }),
  useMatchDetails: () => ({ data: undefined, isFetching: false, isError: false }),
  useLineupRating: (request: RateLineupRequest | null) => {
    rated.requests.push(request)
    const overall = request?.positions.some((p) => p.playerId === 12) ? 69.5 : 68.3
    const data = request
      ? { overall, goalkeeper: 50, defense: 50, midfield: 50, attack: 50, zones: {}, replaced: 0, homeAdvantage: 1 }
      : undefined
    return { data, isFetching: false, isError: false, isPlaceholderData: false }
  },
}))
vi.mock('./useUnsavedChangesGuard', () => ({
  useUnsavedChangesGuard: (dirty: boolean) => {
    guard.dirty.push(dirty)
  },
}))

const slots = [
  POSITION_GOALKEEPER,
  POSITION_DEFENSE,
  POSITION_DEFENSE,
  POSITION_LATERAL_DEFENSE_LEFT,
  POSITION_LATERAL_DEFENSE_RIGHT,
  POSITION_MIDFIELD,
  POSITION_MIDFIELD,
  POSITION_LATERAL_MIDFIELD_LEFT,
  POSITION_LATERAL_MIDFIELD_RIGHT,
  POSITION_STRIKER,
  POSITION_STRIKER,
]
const players = slots.map((_, i) => ({ id: i + 1, firstName: 'P', lastName: String(i + 1), shirtNumber: i + 1, goalKeeper: 50, defense: 50, lateral: 50, pass: 50, midfield: 50, dribbling: 50, shot: 50 }) as Player)
const lineup: Lineup = {
  matchId: 0,
  teamId: 7,
  formation: FORMATION_BALANCED,
  positions: slots.map((position, i) => ({ position, playerId: i + 1 })),
  substitutions: [],
  mentality: 0,
}

describe('MatchLineupForm mentality', () => {
  beforeEach(async () => {
    guard.dirty.length = 0
    await i18n.changeLanguage('en')
  })

  it('starts from the saved mentality, marks the lineup dirty when changed and sends it on save', () => {
    const onSave = vi.fn()
    render(
      <MemoryRouter>
        <MatchLineupForm titleKey="lineup.title" teamId={7} players={players} lineup={lineup} onSave={onSave} isSaving={false} isError={false} isSuccess={false} />
      </MemoryRouter>,
    )
    expect(screen.getByRole('button', { name: 'Balanced' })).toHaveAttribute('aria-pressed', 'true')
    expect(guard.dirty.at(-1)).toBe(false)

    fireEvent.click(screen.getByRole('button', { name: 'Attacking' }))
    expect(screen.getByRole('button', { name: 'Attacking' })).toHaveAttribute('aria-pressed', 'true')
    expect(guard.dirty.at(-1)).toBe(true)

    fireEvent.click(screen.getByRole('button', { name: 'Save lineup' }))
    expect(onSave).toHaveBeenCalledWith(FORMATION_BALANCED, lineup.positions, [], 1, [], {})
  })

  // ui-theme "Compact mentality picker": the app theme draws it as M3 segmented buttons while the
  // picker keeps its own compact height (32px with a pointer, 36px on touch screens).
  it('keeps its compact height with the app theme and takes the segmented-button colours', () => {
    baseRender(
      <ThemeProvider theme={lightTheme}>
        <MemoryRouter>
          <MatchLineupForm titleKey="lineup.title" teamId={7} players={players} lineup={lineup} onSave={vi.fn()} isSaving={false} isError={false} isSuccess={false} />
        </MemoryRouter>
      </ThemeProvider>,
    )
    const balanced = screen.getByRole('button', { name: 'Balanced' })
    const style = getComputedStyle(balanced)
    expect(style.minHeight).toBe('32px')
    expect(style.backgroundColor).toBe('rgb(213, 232, 207)')
    expect(getComputedStyle(screen.getByRole('button', { name: 'Defensive' })).borderTopLeftRadius).toBe('9999px')
    const touchMinHeights = Array.from(document.styleSheets)
      .flatMap((sheet) => Array.from(sheet.cssRules))
      .filter((rule): rule is CSSMediaRule => rule instanceof CSSMediaRule && `@media ${rule.conditionText}` === TOUCH)
      .flatMap((rule) => Array.from(rule.cssRules))
      .filter((rule): rule is CSSStyleRule => rule instanceof CSSStyleRule && balanced.matches(rule.selectorText))
      .filter((rule) => rule.style.getPropertyValue('min-height'))
      // The winning declaration: highest specificity (class count, enough for emotion's
      // class-only selectors), then the later rule.
      .map((rule, index) => ({ value: rule.style.getPropertyValue('min-height'), classes: rule.selectorText.split('.').length, index }))
      .sort((a, b) => a.classes - b.classes || a.index - b.index)
    expect(touchMinHeights.at(-1)?.value).toBe('44px')
  })

  it('shows a lineup saved as Defensive as Defensive', () => {
    render(
      <MemoryRouter>
        <MatchLineupForm
          titleKey="lineup.title"
          teamId={7}
          players={players}
          lineup={{ ...lineup, mentality: -1 }}
          onSave={vi.fn()}
          isSaving={false}
          isError={false}
          isSuccess={false}
        />
      </MemoryRouter>,
    )
    expect(screen.getByRole('button', { name: 'Defensive' })).toHaveAttribute('aria-pressed', 'true')
  })
})

describe('MatchLineupForm conditional orders', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  function renderForm(onSave = vi.fn(), ordersEnabled = true) {
    render(
      <MemoryRouter>
        <MatchLineupForm
          titleKey="lineup.title"
          teamId={7}
          players={players}
          lineup={lineup}
          onSave={onSave}
          isSaving={false}
          isError={false}
          isSuccess={false}
          substitutionsEnabled
          ordersEnabled={ordersEnabled}
        />
      </MemoryRouter>,
    )
    return onSave
  }

  it('adds an order, rejects a from-minute outside 1-89 and sends the order on save', () => {
    const onSave = renderForm()
    fireEvent.click(screen.getByRole('button', { name: 'Add order' }))
    const minute = screen.getByLabelText('From minute')

    fireEvent.change(minute, { target: { value: '0' } })
    expect(screen.getByText('Between 1 and 89')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save lineup' })).toBeDisabled()
    // Above the range the field stops at 89.
    fireEvent.change(minute, { target: { value: '95' } })
    expect(minute).toHaveValue('89')

    fireEvent.change(minute, { target: { value: '70' } })
    expect(screen.queryByText('Between 1 and 89')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Save lineup' }))
    expect(onSave).toHaveBeenCalledWith(FORMATION_BALANCED, lineup.positions, [], 0, [{ fromMinute: 70, condition: 0, action: 0, mentality: 1 }], {})
  })

  it('allows at most 3 orders', () => {
    renderForm()
    const add = screen.getByRole('button', { name: 'Add order' })
    fireEvent.click(add)
    fireEvent.click(add)
    fireEvent.click(add)
    expect(screen.getAllByText(/^Order \d$/)).toHaveLength(3)
    expect(add).toBeDisabled()
  })

  it('has no orders section where orders are not enabled', () => {
    renderForm(vi.fn(), false)
    expect(screen.queryByRole('button', { name: 'Add order' })).not.toBeInTheDocument()
  })
})

describe('MatchLineupForm lineup roles', () => {
  beforeEach(async () => {
    guard.dirty.length = 0
    await i18n.changeLanguage('en')
  })

  function renderForm(onSave = vi.fn(), saved: Lineup = lineup) {
    render(
      <MemoryRouter>
        <MatchLineupForm titleKey="lineup.title" teamId={7} players={players} lineup={saved} onSave={onSave} isSaving={false} isError={false} isSuccess={false} />
      </MemoryRouter>,
    )
    return onSave
  }
  // Picks a player up on the pitch, which opens the selected-player panel with the role toggles.
  const pick = (lastName: string) => fireEvent.click(screen.getByRole('button', { name: `P ${lastName} (undefined)` }))
  const toggle = (name: string) => fireEvent.click(screen.getByRole('button', { name }))
  const summary = () => screen.getByTestId('lineup-roles-summary').textContent

  it('moves a role from one player to another, marks the lineup dirty and sends the roles on save', () => {
    const onSave = renderForm()
    expect(summary()).toBe('Captain: automatic · Penalties: automatic · Free kicks: automatic')

    pick('2')
    toggle('Captain')
    toggle('Penalties')
    expect(screen.getByRole('button', { name: 'Captain' })).toHaveAttribute('aria-pressed', 'true')
    expect(summary()).toBe('Captain: 2 · Penalties: 2 · Free kicks: automatic')
    expect(guard.dirty.at(-1)).toBe(true)

    // The armband moves: one holder per role. (Tapping another pitch player while one is picked up
    // would swap them, so drop the first one before picking the next.)
    fireEvent.click(screen.getByRole('button', { name: 'Drop player' }))
    pick('6')
    toggle('Captain')
    expect(summary()).toBe('Captain: 6 · Penalties: 2 · Free kicks: automatic')
    expect(screen.getAllByTestId('role-badge').map((b) => b.textContent)).toEqual(expect.arrayContaining(['P', 'C']))

    fireEvent.click(screen.getByRole('button', { name: 'Save lineup' }))
    expect(onSave).toHaveBeenCalledWith(FORMATION_BALANCED, lineup.positions, [], 0, [], { captainId: 6, penaltyTakerId: 2 })
  })

  it('never lets the goalkeeper take set pieces, but he may be captain', () => {
    renderForm()
    pick('1')
    expect(screen.getByRole('button', { name: 'Penalties' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Free kicks' })).toBeDisabled()
    toggle('Captain')
    expect(summary()).toBe('Captain: 1 · Penalties: automatic · Free kicks: automatic')
  })

  it('starts from the saved roles and drops one whose player left the squad', () => {
    renderForm(vi.fn(), { ...lineup, captainId: 3, freeKickTakerId: 99 })
    expect(summary()).toBe('Captain: 3 · Penalties: automatic · Free kicks: automatic')
    expect(guard.dirty.at(-1)).toBe(false)
  })
})

describe('MatchLineupForm live rating', () => {
  const bench = { id: 12, firstName: 'P', lastName: '12', shirtNumber: 12, goalKeeper: 50, defense: 50, lateral: 50, pass: 50, midfield: 50, dribbling: 50, shot: 50 } as Player
  const requestedDrafts = () => rated.requests.filter((r): r is RateLineupRequest => r !== null)
  const rates = (predicate: (r: RateLineupRequest) => boolean) => requestedDrafts().some(predicate)

  beforeEach(async () => {
    rated.requests.length = 0
    await i18n.changeLanguage('en')
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  function renderForm(onSave = vi.fn(), withRating = true) {
    render(
      <MemoryRouter>
        <MatchLineupForm
          titleKey="lineup.title"
          teamId={7}
          players={[...players, bench]}
          lineup={lineup}
          onSave={onSave}
          isSaving={false}
          isError={false}
          isSuccess={false}
          ratingContext={withRating ? { kind: 'default' } : undefined}
        />
      </MemoryRouter>,
    )
    return onSave
  }

  it('rates the saved lineup on open, with no difference', () => {
    renderForm()
    expect(screen.getByTestId('lineup-rating-overall').textContent).toBe('68.3')
    expect(screen.queryByTestId('lineup-rating-diff')).toBeNull()
    expect(requestedDrafts()[0]).toMatchObject({ formation: FORMATION_BALANCED, mentality: 0, context: { kind: 'default' } })
    expect(requestedDrafts()[0].positions).toHaveLength(11)
  })

  it('rates a swap 300 ms after it, without saving, and shows the difference', () => {
    const onSave = renderForm()
    fireEvent.click(screen.getByRole('button', { name: 'P 11 (undefined)' }))
    fireEvent.click(screen.getByRole('button', { name: 'P 12 (undefined)' }))
    expect(rates((r) => r.positions.some((p) => p.playerId === 12))).toBe(false)

    act(() => {
      vi.advanceTimersByTime(300)
    })
    expect(rates((r) => r.positions.some((p) => p.playerId === 12) && !r.positions.some((p) => p.playerId === 11))).toBe(true)
    expect(screen.getByTestId('lineup-rating-overall').textContent).toBe('69.5')
    expect(screen.getByTestId('lineup-rating-diff').textContent).toBe('+1.2 vs saved')
    expect(screen.getByTestId('lineup-rating-summary').textContent).toBe('Rating 69.5(+1.2)')
    expect(onSave).not.toHaveBeenCalled()
  })

  it('rates only the final draft of rapid mentality changes', () => {
    renderForm()
    for (const name of ['Attacking', 'Defensive', 'Balanced', 'Attacking', 'Defensive']) {
      fireEvent.click(screen.getByRole('button', { name }))
    }
    act(() => {
      vi.advanceTimersByTime(300)
    })
    const mentalities = new Set(requestedDrafts().map((r) => r.mentality))
    expect(mentalities).toEqual(new Set([0, -1]))
  })

  it('shows no rating without a rating context', () => {
    renderForm(vi.fn(), false)
    expect(screen.queryByTestId('lineup-rating-card')).toBeNull()
    expect(requestedDrafts()).toHaveLength(0)
  })
})

// Desktop (from md): formation, mentality and copy on one toolbar row and the team rating above the
// bench; from lg one-line bench rows; a change's fields side by side. A phone keeps its layout.
describe('MatchLineupForm on desktop', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })
  afterEach(() => vi.unstubAllGlobals())

  const renderForm = () =>
    render(
      <MemoryRouter>
        <MatchLineupForm
          titleKey="lineup.title"
          teamId={7}
          players={[...players, { ...players[0], id: 99, lastName: 'Sub' }]}
          lineup={lineup}
          onSave={vi.fn()}
          isSaving={false}
          isError={false}
          isSuccess={false}
          substitutionsEnabled
          ratingContext={{ kind: 'default' }}
        />
      </MemoryRouter>,
    )

  it('puts formation, mentality and copy on one toolbar row and the rating beside the pitch', () => {
    stubViewportWidth(1440)
    renderForm()
    const toolbar = screen.getByTestId('lineup-toolbar')
    expect(toolbar.textContent).toContain('Formation')
    expect(toolbar.textContent).toContain('Mentality')
    expect(toolbar.textContent).toContain('Copy')
    // The rating card sits in the bench column, before the bench heading.
    const card = screen.getByTestId('lineup-rating-card')
    const bench = screen.getByText('Bench')
    expect(card.compareDocumentPosition(bench) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(card.parentElement).toBe(bench.closest('.MuiGrid-root'))
  })

  it('keeps the phone layout below md', () => {
    stubViewportWidth(390)
    renderForm()
    expect(screen.queryByTestId('lineup-toolbar')).toBeNull()
    expect(screen.getByTestId('lineup-rating-card')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Balanced' })).toBeInTheDocument()
  })
})

// openspec team-lineups "Best XI button".
describe('MatchLineupForm best XI', () => {
  const reserve = { ...players[9], id: 12, lastName: 'Reserve', shot: 90 }
  const planned: Lineup = {
    ...lineup,
    substitutions: [
      { playerOutId: 1, playerInId: 12, minute: 60 },
      { playerOutId: 9, playerInId: 13, minute: 70 },
    ],
  }
  const squad = [...players, reserve, { ...players[8], id: 13, lastName: 'Other' }]
  const renderForm = (onSave = vi.fn()) => {
    render(
      <MemoryRouter>
        <MatchLineupForm
          titleKey="lineup.title" teamId={7} players={squad} lineup={planned} onSave={onSave} isSaving={false} isError={false} isSuccess={false}
          substitutionsEnabled ratingContext={{ kind: 'league', id: 5 }}
        />
      </MemoryRouter>,
    )
    return onSave
  }
  const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

  beforeEach(async () => {
    best.requests.length = 0
    guard.dirty.length = 0
    // Reserve (12) instead of player 11, a striker.
    best.answer = { formation: FORMATION_BALANCED, positions: lineup.positions.map((p) => (p.playerId === 11 ? { ...p, playerId: 12 } : p)) }
    await i18n.changeLanguage('en')
  })

  it('places it unsaved, for the formation on screen, dropping the planned changes it strands', () => {
    const onSave = renderForm()
    press('Best XI')
    expect(best.requests).toEqual([{ formation: FORMATION_BALANCED, context: { kind: 'league', id: 5 } }])
    expect(screen.getByText(/^This is your best XI for this formation.*1 planned change or order/)).toBeInTheDocument()
    expect(onSave).not.toHaveBeenCalled()
    expect(guard.dirty.at(-1)).toBe(true)

    press('Save lineup')
    expect(onSave).toHaveBeenCalledWith(FORMATION_BALANCED, best.answer.positions, [planned.substitutions![1]], 0, [], {})
  })

  it('undoes to the XI and the planned changes there were', () => {
    renderForm()
    press('Best XI')
    press('Undo')
    expect(guard.dirty.at(-1)).toBe(false)
    expect(screen.queryByText(/This is your best XI/)).not.toBeInTheDocument()
  })

  it('takes the notice away once the manager changes the XI', () => {
    renderForm()
    press('Best XI')
    fireEvent.click(screen.getByRole('button', { name: /^P Reserve/ }))
    fireEvent.click(screen.getByRole('button', { name: /^P 11/ }))
    expect(screen.queryByText(/This is your best XI/)).not.toBeInTheDocument()
  })

  it('leaves an XI worth as much alone', () => {
    // Players 2 and 3 swap slots of the same kind: the same total.
    best.answer = { formation: FORMATION_BALANCED, positions: lineup.positions.map((p) => ({ ...p, playerId: p.playerId === 2 ? 3 : p.playerId === 3 ? 2 : p.playerId })) }
    renderForm()
    press('Best XI')
    expect(screen.getByText('You already have your best XI for this formation.')).toBeInTheDocument()
    expect(guard.dirty.at(-1)).toBe(false)
  })
})

// openspec team-lineups "Ratings by slot".
describe('MatchLineupForm slot ratings', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  it("rates the bench at a selected starter's slot, and the starter at every slot", () => {
    const keeper = { ...players[0], id: 12, lastName: 'Keeper', goalKeeper: 77, shot: 20 }
    render(
      <MemoryRouter>
        <MatchLineupForm titleKey="lineup.title" teamId={7} players={[...players, keeper]} lineup={lineup} onSave={vi.fn()} isSaving={false} isError={false} isSuccess={false} />
      </MemoryRouter>,
    )
    const bench = () => screen.getByRole('button', { name: /^P Keeper/ })
    expect(bench()).toHaveTextContent('77')
    expect(screen.getByText('At his natural position')).toBeInTheDocument()

    // Player 11, a striker: 0.05 x 50 + 0.1 x 50 + 0.2 x 50 + 0.65 x 20 = 30.5 for the keeper there.
    fireEvent.click(screen.getByRole('button', { name: /^P 11/ }))
    expect(screen.getByText('Rated as Striker')).toBeInTheDocument()
    expect(bench()).toHaveTextContent('31')
    expect(screen.getByRole('group', { name: 'Rating by position' }).querySelector('[aria-current]')).toHaveTextContent(/50$/)
  })
})
