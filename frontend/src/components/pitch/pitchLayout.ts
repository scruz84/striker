import {
  POSITION_DEFENSE,
  POSITION_GOALKEEPER,
  POSITION_LATERAL_DEFENSE_LEFT,
  POSITION_LATERAL_DEFENSE_RIGHT,
  POSITION_LATERAL_MIDFIELD_LEFT,
  POSITION_LATERAL_MIDFIELD_RIGHT,
  POSITION_LATERAL_STRIKER_LEFT,
  POSITION_LATERAL_STRIKER_RIGHT,
  POSITION_MIDFIELD,
  POSITION_STRIKER,
} from '../../api/types'

export const PITCH_WIDTH = 300

export const PITCH_HEIGHT = 460

// A full pitch has a lot of empty opponent-half space above the strikers (nothing is ever drawn
// there - a lineup only ever occupies the own half plus a bit past the halfway line). The
// interactive lineup editor uses this shorter "half pitch" instead, showing just that occupied
// half so the same formation takes noticeably less vertical space - see PitchField's `half` prop
// and layoutPitchSlots' `half` option below. Read-only lineup views (match details) keep using
// the full-height layout, unaffected by any of this.
export const PITCH_HEIGHT_HALF = 260

// The interactive lineup editor draws the same own-half layout taller, so that on a 360px phone a
// player chip (44px avatar + name label) has room above and below it and neighbouring rows do not
// overlap - the goalkeeper in particular used to sit 42px from the defensive row. Not used by the
// read-only match views.
export const PITCH_HEIGHT_EDITOR = 350

// Row depth (y) per position, own goal at the bottom (like the classic formation-sheet view).
// The goalkeeper sits closer to its neighboring row than the other rows do to theirs, on
// purpose - it's meant to hug the goal line - but not so close that a slot's chip (avatar +
// name label below it) has no room left before the pitch's bottom edge.
const ROW_Y: Record<number, number> = {
  [POSITION_GOALKEEPER]: 415,
  [POSITION_DEFENSE]: 350,
  [POSITION_LATERAL_DEFENSE_LEFT]: 350,
  [POSITION_LATERAL_DEFENSE_RIGHT]: 350,
  [POSITION_MIDFIELD]: 240,
  [POSITION_LATERAL_MIDFIELD_LEFT]: 240,
  [POSITION_LATERAL_MIDFIELD_RIGHT]: 240,
  [POSITION_STRIKER]: 110,
  [POSITION_LATERAL_STRIKER_LEFT]: 110,
  [POSITION_LATERAL_STRIKER_RIGHT]: 110,
}

// Same rows, compressed into PITCH_HEIGHT_HALF for the half-pitch layout.
const ROW_Y_HALF: Record<number, number> = {
  [POSITION_GOALKEEPER]: 220,
  [POSITION_DEFENSE]: 178,
  [POSITION_LATERAL_DEFENSE_LEFT]: 178,
  [POSITION_LATERAL_DEFENSE_RIGHT]: 178,
  [POSITION_MIDFIELD]: 112,
  [POSITION_LATERAL_MIDFIELD_LEFT]: 112,
  [POSITION_LATERAL_MIDFIELD_RIGHT]: 112,
  [POSITION_STRIKER]: 45,
  [POSITION_LATERAL_STRIKER_LEFT]: 45,
  [POSITION_LATERAL_STRIKER_RIGHT]: 45,
}

// Editor rows: at least 70px apart, and the goalkeeper keeps clear of the goal line.
const ROW_Y_EDITOR: Record<number, number> = {
  [POSITION_GOALKEEPER]: 306,
  [POSITION_DEFENSE]: 236,
  [POSITION_LATERAL_DEFENSE_LEFT]: 236,
  [POSITION_LATERAL_DEFENSE_RIGHT]: 236,
  [POSITION_MIDFIELD]: 148,
  [POSITION_LATERAL_MIDFIELD_LEFT]: 148,
  [POSITION_LATERAL_MIDFIELD_RIGHT]: 148,
  [POSITION_STRIKER]: 62,
  [POSITION_LATERAL_STRIKER_LEFT]: 62,
  [POSITION_LATERAL_STRIKER_RIGHT]: 62,
}

// Editor wide slots sit further in from the touchlines (a chip is ~56px wide), and the central
// bands run the full width between them, so even the densest row - a 5-across midfield - keeps
// ~58px between chip centres.
const WIDE_X_EDITOR: Record<number, number> = {
  [POSITION_LATERAL_DEFENSE_LEFT]: 36,
  [POSITION_LATERAL_DEFENSE_RIGHT]: 264,
  [POSITION_LATERAL_MIDFIELD_LEFT]: 34,
  [POSITION_LATERAL_MIDFIELD_RIGHT]: 266,
  [POSITION_LATERAL_STRIKER_LEFT]: 60,
  [POSITION_LATERAL_STRIKER_RIGHT]: 240,
}

const CENTRAL_BAND_EDITOR: Record<number, [number, number]> = {
  [POSITION_GOALKEEPER]: [150, 150],
  [POSITION_DEFENSE]: [36, 264],
  [POSITION_MIDFIELD]: [34, 266],
  [POSITION_STRIKER]: [60, 240],
}

// Fixed x for the wide (touchline-hugging) slots - always exactly one of each per formation.
const WIDE_X: Record<number, number> = {
  [POSITION_LATERAL_DEFENSE_LEFT]: 30,
  [POSITION_LATERAL_DEFENSE_RIGHT]: 270,
  [POSITION_LATERAL_MIDFIELD_LEFT]: 22,
  [POSITION_LATERAL_MIDFIELD_RIGHT]: 278,
  [POSITION_LATERAL_STRIKER_LEFT]: 55,
  [POSITION_LATERAL_STRIKER_RIGHT]: 245,
}

// Horizontal band the central (count-variable) slots at each row spread across, evenly spaced.
// Widened for defense/midfield so a row's densest case (3 central players, e.g. 3-5-2's central
// midfield trio) still gets real separation between neighboring chips instead of stacking them
// almost on top of each other - while staying clear of that row's wide slots (see WIDE_X above).
const CENTRAL_BAND: Record<number, [number, number]> = {
  [POSITION_GOALKEEPER]: [150, 150],
  [POSITION_DEFENSE]: [70, 230],
  [POSITION_MIDFIELD]: [60, 240],
  [POSITION_STRIKER]: [55, 245],
}

function spreadX(count: number, [left, right]: [number, number]): number[] {
  const step = (right - left) / (count + 1)
  return Array.from({ length: count }, (_, i) => left + step * (i + 1))
}

/** The CSS max-width of a slot's name label, which may grow past its chip into the free space beside it
 * (openspec player-specialties: a long surname with an icon would otherwise be cut short). The room is
 * the distance to the nearest chip in the same row, and to the touchline twice over (the label is centred
 * on its chip), as a share of the pitch's own width: `cqw` units, so it holds on any phone, and only where
 * the pitch is a size container (PitchField). It never goes below `floorPx` (the chip's own width, so a
 * crowded row keeps today's label) nor above `capPx`; 4px is left between neighbours. `slots` are one team's. */
export function labelMaxWidth(slots: PitchSlot[], slot: PitchSlot, floorPx: number, capPx: number): string {
  let room = 2 * Math.min(slot.x, PITCH_WIDTH - slot.x)
  for (const other of slots) {
    if (other !== slot && Math.abs(other.y - slot.y) < 1) {
      room = Math.min(room, Math.abs(other.x - slot.x))
    }
  }
  const share = ((room / PITCH_WIDTH) * 100).toFixed(2)
  return `max(${floorPx}px, min(${capPx}px, calc(${share}cqw - 4px)))`
}

export interface PitchSlot {
  position: number
  slotIndex: number
  x: number
  y: number
}

/** Computes a pitch coordinate for every slot a formation's position counts call for. Pass
 * `half: true` to lay out against PITCH_HEIGHT_HALF instead (see its comment above), or
 * `editor: true` for the taller, more widely spaced lineup-editor layout (PITCH_HEIGHT_EDITOR). */
export function layoutPitchSlots(counts: Partial<Record<number, number>>, half = false, editor = false): PitchSlot[] {
  const rowY = editor ? ROW_Y_EDITOR : half ? ROW_Y_HALF : ROW_Y
  const wideX = editor ? WIDE_X_EDITOR : WIDE_X
  const bands = editor ? CENTRAL_BAND_EDITOR : CENTRAL_BAND
  const fallbackY = (editor ? PITCH_HEIGHT_EDITOR : half ? PITCH_HEIGHT_HALF : PITCH_HEIGHT) / 2
  const slots: PitchSlot[] = []
  for (const [positionStr, count] of Object.entries(counts)) {
    const position = Number(positionStr)
    if (!count) continue
    const y = rowY[position] ?? fallbackY
    if (position in wideX) {
      slots.push({ position, slotIndex: 0, x: wideX[position], y })
      continue
    }
    const band = bands[position] ?? [90, 210]
    spreadX(count, band).forEach((x, slotIndex) => slots.push({ position, slotIndex, x, y }))
  }
  return slots
}

// Total canvas height for the head-to-head pitch - two occupied halves back to back, meeting at
// a shared halfway line (see layoutHeadToHeadSlots below). Each half is as tall as the lineup
// editor's pitch, so the goalkeeper and the defensive row (the pair that used to overlap) keep a
// full chip's height between them on a phone.
export const PITCH_HEIGHT_HEAD_TO_HEAD = PITCH_HEIGHT_EDITOR * 2

export interface HeadToHeadSlots {
  home: PitchSlot[]
  away: PitchSlot[]
}

/** Lays out both teams' formations on one shared pitch, facing each other, instead of each team
 * getting its own separate pitch - home occupies the bottom half (own goal at the bottom, same
 * orientation as layoutPitchSlots' `half` layout), away is mirrored into the top half (own goal
 * at the top, formation approaching the halfway line from the other side). Left/right x
 * coordinates are NOT mirrored between the two - a team's own left back is drawn on the same
 * side of the pitch for both teams, matching how broadcast head-to-head graphics do it, rather
 * than physically mirroring by pitch geometry (which would make "left vs left" battles harder
 * to read at a glance). */
export function layoutHeadToHeadSlots(
  homeCounts: Partial<Record<number, number>>,
  awayCounts: Partial<Record<number, number>>,
): HeadToHeadSlots {
  const home = layoutPitchSlots(homeCounts, false, true).map((slot) => ({ ...slot, y: PITCH_HEIGHT_EDITOR + slot.y }))
  const away = layoutPitchSlots(awayCounts, false, true).map((slot) => ({ ...slot, y: PITCH_HEIGHT_EDITOR - slot.y }))
  return { home, away }
}

// Landscape head-to-head canvas (desktop/tablet): the same two formations turned onto their side so a
// wide screen is not left with a 980px-tall portrait pitch and empty margins. 700 units along the
// pitch (home's goal on the left, away's on the right), 420 across - tall enough that the densest
// row (a 5-across midfield) keeps a chip's height between neighbours.
export const PITCH_WIDTH_LANDSCAPE = 700
export const PITCH_HEIGHT_LANDSCAPE = 420

/** layoutHeadToHeadSlots turned onto its side: the portrait layout's depth (y, 0..PITCH_HEIGHT_HEAD_TO_HEAD)
 * becomes the distance from the left goal line - home's own goal on the left, so its formation reads
 * left to right - and its width (x, 0..PITCH_WIDTH) is spread over the pitch's 400-unit height with a
 * team's own left on top, the same non-mirrored convention as the portrait view. */
export function layoutHeadToHeadSlotsLandscape(
  homeCounts: Partial<Record<number, number>>,
  awayCounts: Partial<Record<number, number>>,
): HeadToHeadSlots {
  const turn = (slot: PitchSlot): PitchSlot => ({
    ...slot,
    x: (1 - slot.y / PITCH_HEIGHT_HEAD_TO_HEAD) * PITCH_WIDTH_LANDSCAPE,
    y: (slot.x / PITCH_WIDTH) * PITCH_HEIGHT_LANDSCAPE,
  })
  const { home, away } = layoutHeadToHeadSlots(homeCounts, awayCounts)
  return { home: home.map(turn), away: away.map(turn) }
}
