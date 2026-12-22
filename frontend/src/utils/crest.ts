// The crest an owner can design for their club (openspec club-identity). The keys are the backend's
// (backend/common/crest.go, checked against this file by TestCrestKeys_MatchTheFrontend); how each one
// looks is decided here.

export const CREST_SHAPES = ['shield', 'pointed', 'round', 'hexagon', 'square'] as const
export const CREST_PATTERNS = ['plain', 'halves', 'stripes', 'hoops', 'sash'] as const
export const CREST_COLOR_KEYS = [
  'red', 'maroon', 'pink', 'orange', 'yellow', 'lime', 'green', 'teal',
  'sky', 'blue', 'navy', 'purple', 'brown', 'black', 'grey', 'white',
] as const

export type CrestShape = (typeof CREST_SHAPES)[number]
export type CrestPattern = (typeof CREST_PATTERNS)[number]
export type CrestColor = (typeof CREST_COLOR_KEYS)[number]

export interface Crest {
  shape: CrestShape
  pattern: CrestPattern
  primary: CrestColor
  secondary: CrestColor
}

export const CREST_COLORS: Record<CrestColor, string> = {
  red: '#D32F2F',
  maroon: '#7B1E3A',
  pink: '#EC407A',
  orange: '#F57C00',
  yellow: '#FDD835',
  lime: '#8BC34A',
  green: '#2E7D32',
  teal: '#00897B',
  sky: '#4FC3F7',
  blue: '#1976D2',
  navy: '#1A237E',
  purple: '#7B1FA2',
  brown: '#6D4C41',
  black: '#212121',
  grey: '#90A4AE',
  white: '#FFFFFF',
}

const LIGHT_INK = '#FFFFFF'
const DARK_INK = '#1B1B1B'

/** Whether a stored crest only uses keys this version of the app can draw. */
export function isKnownCrest(crest: { shape: string; pattern: string; primary: string; secondary: string }): crest is Crest {
  return (
    (CREST_SHAPES as readonly string[]).includes(crest.shape) &&
    (CREST_PATTERNS as readonly string[]).includes(crest.pattern) &&
    crest.primary in CREST_COLORS &&
    crest.secondary in CREST_COLORS
  )
}

function channels(hex: string): number[] {
  return [1, 3, 5].map((start) => parseInt(hex.slice(start, start + 2), 16))
}

// WCAG 2.x relative luminance.
function luminance(hex: string): number {
  const [r, g, b] = channels(hex).map((value) => {
    const c = value / 255
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

export function contrastRatio(a: string, b: string): number {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (light + 0.05) / (dark + 0.05)
}

/** The colour of the initials on a crest: white or near-black, whichever reads better. */
export function crestInk(color: CrestColor): string {
  const field = CREST_COLORS[color]
  return contrastRatio(LIGHT_INK, field) >= contrastRatio(DARK_INK, field) ? LIGHT_INK : DARK_INK
}

function mix(from: string, to: string, share: number): string {
  const target = channels(to)
  return `#${channels(from)
    .map((value, i) => Math.round(value + (target[i] - value) * share).toString(16).padStart(2, '0'))
    .join('')}`.toUpperCase()
}

// Between these luminances a colour keeps about 3:1 against both the light and the dark surfaces.
const MIN_ACCENT_LUMINANCE = 0.14
const MAX_ACCENT_LUMINANCE = 0.27

/** A crest colour as a chart bar or dot, darkened or lightened until it shows on both themes. */
export function crestAccent(color: CrestColor): string {
  const hex = CREST_COLORS[color]
  for (let share = 0; share <= 1; share += 0.02) {
    const toward = luminance(hex) > MAX_ACCENT_LUMINANCE ? '#000000' : '#FFFFFF'
    const accent = mix(hex, toward, share)
    const l = luminance(accent)
    if (l >= MIN_ACCENT_LUMINANCE && l <= MAX_ACCENT_LUMINANCE) return accent
  }
  return hex
}

const NEUTRALS: readonly CrestColor[] = ['black', 'grey', 'white']

/** A crest's colours in charts, best first: a club in white and red is told apart by its red. */
export function crestAccents(crest: Crest): string[] {
  const colors = [crest.primary, crest.secondary]
  return [...colors.filter((c) => !NEUTRALS.includes(c)), ...colors.filter((c) => NEUTRALS.includes(c))].map(crestAccent)
}

/** How far apart two #rrggbb colours are, 0 to 441. */
export function colorDistance(a: string, b: string): number {
  const other = channels(b)
  return Math.hypot(...channels(a).map((value, i) => value - other[i]))
}

/** The two letters a club wears on its crest. */
export function initialsFor(teamName: string): string {
  const words = teamName.trim().split(/\s+/).filter(Boolean)
  if (words.length === 0) return '?'
  if (words.length === 1) return words[0].slice(0, 2).toUpperCase()
  return (words[0][0] + words[words.length - 1][0]).toUpperCase()
}
