import { describe, expect, it } from 'vitest'
import {
  ALL_POSITIONS,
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
  type Player,
} from '../api/types'
import { bestCorePosition, positionValue, ratingTier, slotValue } from './playerRating'

function player(overrides: Partial<Player>): Player {
  return {
    id: 1,
    teamId: 1,
    firstName: 'P',
    lastName: '1',
    birthDay: '2000-01-01',
    goalKeeper: 0,
    defense: 0,
    lateral: 0,
    pass: 0,
    midfield: 0,
    dribbling: 0,
    shot: 0,
    specialty: 0,
    leadership: 0,
    experience: 0,
    wage: 0,
    age: 25,
    contractYearsRemaining: 1,
    stamina: 50,
    form: 50,
    ...overrides,
  }
}

describe('bestCorePosition', () => {
  it('picks Striker for a finisher with weak Pass, mirroring the backend\'s slot weights', () => {
    // Shot/Dribbling clearly say "striker" (value 57 against his Goalkeeper 55, central midfield 53
    // and central defense 51) - see backend common.SlotWeights, which this mirrors by hand.
    const finisher = player({ goalKeeper: 55, defense: 50, shot: 64, dribbling: 60, pass: 34, midfield: 58 })

    expect(bestCorePosition(finisher)).toBe(POSITION_STRIKER)
  })

  it('still picks Goalkeeper when no outfield position value beats it', () => {
    const keeper = player({ goalKeeper: 70, defense: 40, shot: 30, dribbling: 30, pass: 30, midfield: 30 })

    expect(bestCorePosition(keeper)).toBe(POSITION_GOALKEEPER)
  })
})

describe('positionValue', () => {
  it('matches backend common.PositionValue at every slot (TestPositionValue_EverySlot)', () => {
    const p = player({ goalKeeper: 30, defense: 70, lateral: 60, pass: 40, midfield: 50, dribbling: 45, shot: 80 })

    expect(ALL_POSITIONS.map((position) => [position, positionValue(p, position)])).toEqual(
      ALL_POSITIONS.map((position) => [position, EVERY_SLOT[position]]),
    )
    expect(positionValue(p, -1)).toBe(0)
  })
})

const EVERY_SLOT: Record<number, number> = {
  [POSITION_GOALKEEPER]: 30,
  [POSITION_DEFENSE]: 68,
  [POSITION_LATERAL_DEFENSE_LEFT]: 62,
  [POSITION_LATERAL_DEFENSE_RIGHT]: 62,
  [POSITION_MIDFIELD]: 54,
  [POSITION_LATERAL_MIDFIELD_LEFT]: 60,
  [POSITION_LATERAL_MIDFIELD_RIGHT]: 60,
  [POSITION_STRIKER]: 68,
  [POSITION_LATERAL_STRIKER_LEFT]: 67,
  [POSITION_LATERAL_STRIKER_RIGHT]: 67,
}

describe('slotValue', () => {
  it("prefers the server's figure and falls back to the skills alone", () => {
    const keeper = player({ goalKeeper: 58, defense: 33 })
    expect(slotValue(keeper, POSITION_GOALKEEPER)).toBe(58)
    expect(slotValue({ ...keeper, slotValues: { [POSITION_GOALKEEPER]: 60 } }, POSITION_GOALKEEPER)).toBe(60)
  })
})

describe('ratingTier', () => {
  it('maps a 0-99 rating onto five ascending tiers', () => {
    expect([0, 34, 35, 49, 50, 64, 65, 79, 80, 99].map(ratingTier)).toEqual([0, 0, 1, 1, 2, 2, 3, 3, 4, 4])
  })
})
