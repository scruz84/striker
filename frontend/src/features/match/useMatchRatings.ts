import { useMemo } from 'react'
import type { Lineup, MatchEvent, MatchInstant, PlayerRating } from '../../api/types'
import { computePlayerRatings, startingLineup } from '../../utils/liveMatchRatings'
import { timelineMinute, type MatchMinute } from '../../utils/matchMinute'

/** Every player's rating as the match stood at timeline step `step` (see utils/liveMatchRatings), plus the
 * XIs both sides kicked off with. At the timeline's end (`atNow`) the backend's stored final ratings win
 * when there are any - the same numbers, but the stored ones are the record. Shared by the ratings panel
 * and the live pitch, so both read the same figures for the same minute. */
export function useMatchRatings({
  homeId,
  awayId,
  homeLineup,
  awayLineup,
  events,
  instants,
  timeline,
  step,
  atNow,
  finalRatings,
}: {
  homeId: number
  awayId: number
  homeLineup: Lineup | null
  awayLineup: Lineup | null
  events: MatchEvent[]
  instants: MatchInstant[]
  timeline: MatchMinute[]
  step: number
  atNow: boolean
  finalRatings?: PlayerRating[]
}) {
  const at = timelineMinute(timeline, step)
  // Both lineups as they kicked off: a finished league match's lineup comes back with its
  // substitutions already replayed onto it, and the fallback for a match without contributions
  // needs to know who started.
  const homeStart = useMemo(() => startingLineup(homeLineup, events), [homeLineup, events])
  const awayStart = useMemo(() => startingLineup(awayLineup, events), [awayLineup, events])
  const ratings = useMemo(() => {
    if (atNow && finalRatings) {
      return finalRatings
    }
    return computePlayerRatings(homeId, awayId, homeStart, awayStart, instants, events, at) ?? []
  }, [atNow, finalRatings, homeId, awayId, homeStart, awayStart, instants, events, at])
  return { at, homeStart, awayStart, ratings }
}

/** The pitch chips' rating ring: player id -> rating, only for players who have one (an unrated player
 * keeps his shirt number). */
export function ratingsById(ratings: PlayerRating[]): Record<string, number> {
  const byId: Record<string, number> = {}
  for (const rating of ratings) {
    if (rating.rated) {
      byId[String(rating.playerId)] = rating.rating
    }
  }
  return byId
}
