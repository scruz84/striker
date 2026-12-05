import type { Specialty } from '../api/types'

/** The eight specialties, in the backend's numbering (common.Specialty*); 0 is none. */
export const SPECIALTIES = [1, 2, 3, 4, 5, 6, 7, 8] as const

/** Locale key of each specialty (`specialties.<key>.*`). */
export const SPECIALTY_KEYS: Record<Exclude<Specialty, 0>, string> = {
  1: 'aerial',
  2: 'dribbler',
  3: 'speedster',
  4: 'enforcer',
  5: 'maverick',
  6: 'playmaker',
  7: 'ironman',
  8: 'setPiece',
}

/** The locale key of a player's specialty, or null for a player without one. */
export function specialtyKey(specialty: Specialty | undefined): string | null {
  return specialty ? (SPECIALTY_KEYS[specialty] ?? null) : null
}
