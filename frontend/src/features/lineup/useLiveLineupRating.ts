import { useMemo, useState } from 'react'
import { useLineupRating } from '../../api/hooks'
import type { LineupPosition, LineupRating, LineupRatingContext, RateLineupRequest } from '../../api/types'
import { useDebouncedValue } from '../../utils/useDebouncedValue'

/** How long the editor waits after the last change before asking for a new rating (openspec
 * lineup-rating "Live rating in the lineup editors"). */
export const LINEUP_RATING_DEBOUNCE_MS = 300

/** The rating request for what the editor shows: its formation, mentality and the filled slots. A
 * stable JSON string, so it can be compared, debounced and stored as a "saved" baseline without
 * re-rendering on every new object. */
export function lineupRatingKey(
  context: LineupRatingContext,
  formation: number,
  mentality: number,
  selections: { position: number; playerId: number | '' }[],
): string {
  const positions: LineupPosition[] = selections
    .filter((s): s is { position: number; playerId: number } => s.playerId !== '')
    .map((s) => ({ position: s.position, playerId: s.playerId }))
  const request: RateLineupRequest = { formation, mentality, positions, context }
  return JSON.stringify(request)
}

function parse(key: string | null): RateLineupRequest | null {
  if (!key) return null
  const request = JSON.parse(key) as RateLineupRequest
  return request.positions.length > 0 ? request : null
}

export interface LiveLineupRating {
  /** The rating of the lineup on screen (the last one received while a newer one loads). */
  rating?: LineupRating
  /** The rating of the saved lineup, for the difference. */
  saved?: LineupRating
  /** The XI on screen has no players: nothing to rate. */
  empty: boolean
  /** The lineup on screen differs from the saved one. */
  changed: boolean
  loading: boolean
  error: boolean
}

/** Rates the lineup on screen ~300 ms after it stops changing, and the saved one for comparison
 * (both through the same cached endpoint, so the saved one is usually a cache hit). A failed
 * request keeps showing the last rating it had. */
export function useLiveLineupRating(currentKey: string | null, savedKey: string | null): LiveLineupRating {
  const debouncedKey = useDebouncedValue(currentKey, LINEUP_RATING_DEBOUNCE_MS)
  const current = useMemo(() => parse(debouncedKey), [debouncedKey])
  const saved = useMemo(() => parse(savedKey), [savedKey])
  const currentQuery = useLineupRating(current)
  const savedQuery = useLineupRating(saved)

  // The last rating received, kept on screen when a later request fails.
  // Keyed by the draft, so storing it settles after one extra render.
  const [last, setLast] = useState<{ key: string; rating: LineupRating } | undefined>(undefined)
  const fresh = currentQuery.isPlaceholderData ? undefined : currentQuery.data
  if (fresh && debouncedKey && last?.key !== debouncedKey) {
    setLast({ key: debouncedKey, rating: fresh })
  }
  const empty = parse(currentKey) === null
  return {
    rating: empty ? undefined : (currentQuery.data ?? last?.rating),
    saved: savedQuery.data,
    empty,
    changed: currentKey !== savedKey,
    loading: currentKey !== debouncedKey || currentQuery.isFetching,
    error: currentQuery.isError,
  }
}
