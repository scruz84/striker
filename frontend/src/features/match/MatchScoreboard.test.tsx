import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SET_PIECE_PENALTY } from '../../api/types'
import i18n from '../../i18n'
import { stubViewportWidth } from '../../testUtils/viewport'
import { Scoreboard, type ScoreboardProps } from './MatchScoreboard'

const base: ScoreboardProps = {
  homeId: 1,
  homeName: 'Real Norte',
  awayId: 2,
  awayName: 'Atlético Sur',
  homeGoals: 1,
  awayGoals: 0,
  status: 'live',
}

function renderScoreboard(props: Partial<ScoreboardProps>) {
  return render(
    <MemoryRouter>
      <Scoreboard {...base} {...props} />
    </MemoryRouter>,
  )
}

// openspec/specs/match-viewer "Minute labels with added time".
describe('Scoreboard added time', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  it('marks a goal in first-half added time, with its set piece', () => {
    renderScoreboard({ homeScorers: [{ name: 'Berlana', goals: [{ minute: 45, addedMinute: 2, setPiece: SET_PIECE_PENALTY }] }] })
    expect(screen.getByText("Berlana 45+2' (pen.)")).toBeInTheDocument()
  })

  it('shows the live clock in added time', () => {
    renderScoreboard({ minute: 90, addedMinute: 3 })
    expect(screen.getByText("90+3'")).toBeInTheDocument()
  })

  it('reads an old match exactly as before', () => {
    renderScoreboard({ minute: 63, homeScorers: [{ name: 'Berlana', goals: [{ minute: 16, addedMinute: 0, setPiece: 0 }] }] })
    expect(screen.getByText("63'")).toBeInTheDocument()
    expect(screen.getByText("Berlana 16'")).toBeInTheDocument()
  })
})

describe('Scoreboard before kickoff', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })
  afterEach(() => vi.unstubAllGlobals())

  it.each([[390], [1280]])('shows no score for a scheduled match at %ipx', (width) => {
    stubViewportWidth(width)
    renderScoreboard({ status: 'scheduled', homeGoals: 0, awayGoals: 0 })
    expect(screen.getByText('vs')).toBeInTheDocument()
    expect(screen.queryByText('0 - 0')).not.toBeInTheDocument()
  })

  it('shows 0 - 0 once it is being played', () => {
    renderScoreboard({ status: 'live', homeGoals: 0, awayGoals: 0 })
    expect(screen.getByText('0 - 0')).toBeInTheDocument()
  })
})

// openspec/specs/match-viewer "Desktop layout": from 900px the scoreboard is one row.
describe('Scoreboard on a desktop window', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })
  afterEach(() => vi.unstubAllGlobals())

  const extras: Partial<ScoreboardProps> = {
    stadiumName: 'Estadio Norte',
    subtitle: 'Matchday 3 of 38',
    homePosition: 4,
    homeScorers: [{ name: 'Berlana', goals: [{ minute: 12, addedMinute: 0, setPiece: 0 }] }],
  }

  it('puts the venue and the competition on one caption line', () => {
    stubViewportWidth(1200)
    renderScoreboard(extras)
    expect(screen.getByText(`${i18n.t('match.venue', { name: 'Estadio Norte' })} · Matchday 3 of 38`)).toBeInTheDocument()
  })

  it('still shows the score, the minute, the standing and the scorers', () => {
    stubViewportWidth(1200)
    renderScoreboard({ ...extras, minute: 61 })
    expect(screen.getByText('1 - 0')).toBeInTheDocument()
    expect(screen.getByText("61'")).toBeInTheDocument()
    expect(screen.getByText(i18n.t('match.leaguePosition', { position: 4 }))).toBeInTheDocument()
    expect(screen.getByText("Berlana 12'")).toBeInTheDocument()
  })

  it('keeps the venue and the subtitle apart on a phone', () => {
    stubViewportWidth(390)
    renderScoreboard(extras)
    expect(screen.getByText('Matchday 3 of 38')).toBeInTheDocument()
    expect(screen.getByText(i18n.t('match.venue', { name: 'Estadio Norte' }))).toBeInTheDocument()
  })
})
