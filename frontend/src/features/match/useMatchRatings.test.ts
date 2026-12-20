import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { POSITION_STRIKER, type PlayerRating } from '../../api/types'
import { ratingsById, useMatchRatings } from './useMatchRatings'

const rating = (playerId: number, value: number, rated = true): PlayerRating => ({
  playerId, teamId: 1, rated, rating: value, minutes: rated ? 90 : 5, position: POSITION_STRIKER, zone: 0, goals: 0, cards: 0, injury: 0, result: 0,
})

describe('ratingsById', () => {
  it('maps each rated player to his rating and leaves unrated players out, so they keep their shirt number', () => {
    expect(ratingsById([rating(10, 7.2), rating(11, 6, false), rating(12, 5.5)])).toEqual({ '10': 7.2, '12': 5.5 })
  })
})

describe('useMatchRatings', () => {
  const input = { homeId: 1, awayId: 2, homeLineup: null, awayLineup: null, events: [], instants: [], timeline: [] }

  it('hands back the stored final ratings at the end of the timeline', () => {
    const stored = [rating(10, 8)]
    const { result } = renderHook(() => useMatchRatings({ ...input, step: 0, atNow: true, finalRatings: stored }))
    expect(result.current.ratings).toBe(stored)
  })

  it('has no ratings without lineups to rebuild them from', () => {
    const { result } = renderHook(() => useMatchRatings({ ...input, step: 0, atNow: false }))
    expect(result.current.ratings).toEqual([])
  })
})
