import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import type { LineupRating } from '../../api/types'
import i18n from '../../i18n'
import { LineupRatingCard, LineupRatingSummary } from './LineupRatingCard'
import { ratingDifference } from './lineupRatingFormat'
import type { LiveLineupRating } from './useLiveLineupRating'

function rating(overall: number, extra: Partial<LineupRating> = {}): LineupRating {
  return {
    overall,
    goalkeeper: 74,
    defense: 69.8,
    midfield: 72.1,
    attack: 70.5,
    zones: {
      leftDefense: 66,
      defense: 71.2,
      rightDefense: 70.1,
      leftMidfield: 70.4,
      midfield: 73,
      rightMidfield: 71.9,
      leftAttack: 69.5,
      attack: 71.8,
      rightAttack: null,
    },
    replaced: 0,
    homeAdvantage: 1,
    ...extra,
  }
}

function live(overrides: Partial<LiveLineupRating>): LiveLineupRating {
  return { empty: false, changed: false, loading: false, error: false, ...overrides }
}

describe('LineupRatingCard', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en')
  })

  it('shows "-" and no lines for an empty pitch', () => {
    render(<LineupRatingCard live={live({ empty: true })} />)
    expect(screen.getByTestId('lineup-rating-overall').textContent).toBe('-')
    expect(screen.getByText('DEF -')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Show zones' })).toBeDisabled()
  })

  it('shows the overall, the four lines and the difference from the saved lineup', () => {
    render(<LineupRatingCard live={live({ rating: rating(69.5), saved: rating(68.3), changed: true })} />)
    expect(screen.getByTestId('lineup-rating-overall').textContent).toBe('69.5')
    expect(screen.getByTestId('lineup-rating-diff').textContent).toBe('+1.2 vs saved')
    for (const line of ['GK 74.0', 'DEF 69.8', 'MID 72.1', 'ATT 70.5']) {
      expect(screen.getByText(line)).toBeInTheDocument()
    }
  })

  it('shows no difference once the draft is saved', () => {
    render(<LineupRatingCard live={live({ rating: rating(69.5), saved: rating(69.5), changed: false })} />)
    expect(screen.getByTestId('lineup-rating-overall').textContent).toBe('69.5')
    expect(screen.queryByTestId('lineup-rating-diff')).toBeNull()
  })

  it('opens the nine zones laid out like the pitch, with "-" for a zone the formation does not rate', () => {
    render(<LineupRatingCard live={live({ rating: rating(70) })} />)
    fireEvent.click(screen.getByRole('button', { name: 'Show zones' }))
    const cells = screen.getAllByRole('cell').map((c) => c.textContent)
    // attack row first (left, centre, right), then midfield, then defense
    expect(cells).toEqual(['69.5', '71.8', '-', '70.4', '73.0', '71.9', '66.0', '71.2', '70.1'])
  })

  it('says how many starters were rated with their replacements', () => {
    render(<LineupRatingCard live={live({ rating: rating(70, { replaced: 2 }) })} />)
    expect(screen.getByText('2 unavailable starters rated with their replacements')).toBeInTheDocument()
  })

  it('keeps the last rating and says so when the update failed', () => {
    render(<LineupRatingCard live={live({ rating: rating(70), error: true })} />)
    expect(screen.getByTestId('lineup-rating-overall').textContent).toBe('70.0')
    expect(screen.getByRole('status').textContent).toBe('The rating could not be updated')
  })

  it('tells where the match is rated in its info', () => {
    render(<LineupRatingCard live={live({ rating: rating(70, { homeAdvantage: 1.075 }) })} />)
    expect(screen.getByRole('button', { name: /home advantage \(x1\.075\)/ })).toBeInTheDocument()
  })
})

describe('LineupRatingSummary', () => {
  it('shows the overall and the signed difference', () => {
    render(<LineupRatingSummary live={live({ rating: rating(68), saved: rating(68.4), changed: true })} />)
    expect(screen.getByTestId('lineup-rating-summary').textContent).toBe('Rating 68.0(-0.4)')
  })

  it('renders nothing for an empty pitch', () => {
    const { container } = render(<LineupRatingSummary live={live({ empty: true, rating: rating(68) })} />)
    expect(container).toBeEmptyDOMElement()
  })
})

describe('ratingDifference', () => {
  it('rounds to one decimal and hides a zero difference', () => {
    expect(ratingDifference(rating(70.3), rating(70.1))).toBe('+0.2')
    expect(ratingDifference(rating(70.1), rating(70.3))).toBe('-0.2')
    expect(ratingDifference(rating(70.1), rating(70.1))).toBeNull()
    expect(ratingDifference(undefined, rating(70))).toBeNull()
  })
})
