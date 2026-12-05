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

/** The specialties selected in a market filter, read from the page URL's comma-separated list;
 * anything that is not one of the eight is dropped. */
export function parseSpecialtyFilter(value: string): Specialty[] {
  const selected = new Set<Specialty>()
  for (const part of value.split(',')) {
    const id = Number(part)
    if ((SPECIALTIES as readonly number[]).includes(id)) {
      selected.add(id as Specialty)
    }
  }
  return [...selected].sort((a, b) => a - b)
}

/** The URL form of a selection: ids in ascending order, or '' for none (which removes the filter). */
export function formatSpecialtyFilter(selected: readonly Specialty[]): string {
  return [...new Set(selected)].sort((a, b) => a - b).join(',')
}

/** Whether a player passes a specialty filter: any selected specialty matches; with none selected
 * the filter is off and everyone passes, players without a specialty included. */
export function matchesSpecialtyFilter(player: { specialty?: Specialty }, selected: readonly Specialty[]): boolean {
  return selected.length === 0 || selected.includes(player.specialty ?? 0)
}
