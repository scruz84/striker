import { createRng, pick } from '../components/avatar/random'
import { colorDistance, crestAccents, type Crest } from './crest'

const BADGE_COLORS = ['#4CAF50', '#2196F3', '#FF9800', '#E91E63', '#9C27B0', '#00BCD4', '#795548', '#3F51B5'] as const

// Closer than this, two bars side by side read as the same colour. Every pair of BADGE_COLORS is
// further apart.
const MIN_COLOR_DISTANCE = 55

/** The automatic badge color for a team id, for a club without a crest of its own. */
export function teamColor(teamId: number): string {
  return pick(createRng(teamId), BADGE_COLORS)
}

/** Colors for a home/away pair, as in charts that pit two teams against each other: each club's crest
 * color, or its automatic badge color. If both look alike the away side takes its crest's other
 * color or, failing that, the next palette entry. Components use useMatchTeamColors. */
export function matchTeamColors(homeId: number, awayId: number, homeCrest?: Crest, awayCrest?: Crest): { home: string; away: string } {
  const home = homeCrest ? crestAccents(homeCrest)[0] : teamColor(homeId)
  const fallback = teamColor(awayId)
  const next = BADGE_COLORS.indexOf(fallback as (typeof BADGE_COLORS)[number]) + 1
  const options = [
    ...(awayCrest ? crestAccents(awayCrest) : [fallback]),
    ...BADGE_COLORS.map((_, i) => BADGE_COLORS[(next + i) % BADGE_COLORS.length]),
  ]
  return { home, away: options.find((color) => colorDistance(home, color) >= MIN_COLOR_DISTANCE) ?? options[0] }
}
