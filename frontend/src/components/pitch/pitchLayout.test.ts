import { describe, expect, it } from 'vitest'
import {
  FORMATION_BALANCED,
  FORMATION_POSITION_COUNTS,
  FORMATION_THREE_FIVE_TWO,
  POSITION_DEFENSE,
  POSITION_GOALKEEPER,
  POSITION_LATERAL_DEFENSE_LEFT,
  POSITION_MIDFIELD,
  POSITION_STRIKER,
} from '../../api/types'
import { labelMaxWidth, layoutHeadToHeadSlotsLandscape, layoutPitchSlots, PITCH_HEIGHT_LANDSCAPE, PITCH_WIDTH, PITCH_WIDTH_LANDSCAPE } from './pitchLayout'

const slotsOf = (formation: number) => layoutPitchSlots(FORMATION_POSITION_COUNTS[formation], true, true)
const find = (slots: ReturnType<typeof slotsOf>, position: number, slotIndex = 0) => slots.find((s) => s.position === position && s.slotIndex === slotIndex)!
/** The share of the pitch width (cqw) a label's calc() allows. */
const share = (css: string) => Number(/calc\(([\d.]+)cqw/.exec(css)![1])

describe('labelMaxWidth', () => {
  it('is bounded below by the chip and above by the cap, as a CSS expression in cqw', () => {
    const slots = slotsOf(FORMATION_BALANCED)
    expect(labelMaxWidth(slots, find(slots, POSITION_GOALKEEPER), 60, 76)).toMatch(/^max\(60px, min\(76px, calc\([\d.]+cqw - 4px\)\)\)$/)
  })

  it('allows a lone goalkeeper as much room as the pitch gives it, never past the touchlines', () => {
    const slots = slotsOf(FORMATION_BALANCED)
    const gk = find(slots, POSITION_GOALKEEPER)
    expect(share(labelMaxWidth(slots, gk, 60, 76))).toBeCloseTo(((2 * Math.min(gk.x, PITCH_WIDTH - gk.x)) / PITCH_WIDTH) * 100, 1)
  })

  it('shrinks with the distance to the neighbouring chip of the same row', () => {
    const f442 = slotsOf(FORMATION_BALANCED)
    const f352 = slotsOf(FORMATION_THREE_FIVE_TWO)
    // Midfield: 4 across in a 4-4-2, 5 across in a 3-5-2.
    expect(share(labelMaxWidth(f352, find(f352, POSITION_MIDFIELD), 60, 76))).toBeLessThan(share(labelMaxWidth(f442, find(f442, POSITION_MIDFIELD), 60, 76)))
  })

  it('is limited by the neighbour for two strikers side by side', () => {
    const slots = slotsOf(FORMATION_BALANCED)
    const a = find(slots, POSITION_STRIKER, 0)
    const b = find(slots, POSITION_STRIKER, 1)
    expect(share(labelMaxWidth(slots, a, 60, 76))).toBeCloseTo((Math.abs(a.x - b.x) / PITCH_WIDTH) * 100, 1)
  })

  it('keeps a wide slot inside its touchline', () => {
    const slots = slotsOf(FORMATION_BALANCED)
    const wide = find(slots, POSITION_LATERAL_DEFENSE_LEFT)
    expect(share(labelMaxWidth(slots, wide, 60, 76))).toBeLessThanOrEqual(((2 * wide.x) / PITCH_WIDTH) * 100 + 0.01)
  })

  it('does not compare slots of other rows', () => {
    const slots = slotsOf(FORMATION_BALANCED)
    const centre = find(slots, POSITION_DEFENSE, 0)
    const others = slots.filter((s) => Math.abs(s.y - centre.y) >= 1)
    expect(others.length).toBeGreaterThan(0)
    expect(labelMaxWidth(slots, centre, 60, 76)).toBe(labelMaxWidth(slots.filter((s) => Math.abs(s.y - centre.y) < 1), centre, 60, 76))
  })
})

describe('layoutHeadToHeadSlotsLandscape', () => {
  const counts = FORMATION_POSITION_COUNTS[FORMATION_THREE_FIVE_TWO]
  const { home, away } = layoutHeadToHeadSlotsLandscape(counts, counts)

  it('keeps every slot inside the canvas', () => {
    for (const slot of [...home, ...away]) {
      expect(slot.x).toBeGreaterThan(0)
      expect(slot.x).toBeLessThan(PITCH_WIDTH_LANDSCAPE)
      expect(slot.y).toBeGreaterThan(0)
      expect(slot.y).toBeLessThan(PITCH_HEIGHT_LANDSCAPE)
    }
  })

  it('puts home on the left half with its goalkeeper nearest its own goal, and away mirrored on the right', () => {
    expect(home.every((slot) => slot.x < PITCH_WIDTH_LANDSCAPE / 2)).toBe(true)
    expect(away.every((slot) => slot.x > PITCH_WIDTH_LANDSCAPE / 2)).toBe(true)
    expect(Math.min(...home.map((s) => s.x))).toBe(find(home, POSITION_GOALKEEPER).x)
    expect(Math.max(...away.map((s) => s.x))).toBe(find(away, POSITION_GOALKEEPER).x)
  })

  it('lines the rows up goalkeeper, defense, midfield, strikers away from the own goal', () => {
    const [gk, defense, midfield, striker] = [POSITION_GOALKEEPER, POSITION_DEFENSE, POSITION_MIDFIELD, POSITION_STRIKER].map((p) => find(home, p).x)
    expect(gk).toBeLessThan(defense)
    expect(defense).toBeLessThan(midfield)
    expect(midfield).toBeLessThan(striker)
  })
})
