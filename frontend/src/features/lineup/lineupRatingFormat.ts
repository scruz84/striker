import type { LineupRating } from '../../api/types'

/** A rating on the 0-99 scale with one decimal, or "-". */
export function formatRating(value: number | null | undefined): string {
  return value === null || value === undefined ? '-' : value.toFixed(1)
}

/** The signed difference between two ratings with one decimal ("+1.2", "-0.4"), or null when it
 * rounds to 0.0. */
export function ratingDifference(current: LineupRating | undefined, saved: LineupRating | undefined): string | null {
  if (!current || !saved) return null
  const diff = Math.round((current.overall - saved.overall) * 10) / 10
  if (diff === 0) return null
  return `${diff > 0 ? '+' : '-'}${Math.abs(diff).toFixed(1)}`
}
