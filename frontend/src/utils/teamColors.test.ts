import { describe, expect, it } from 'vitest'
import type { Crest } from './crest'
import { crestAccent } from './crest'
import { matchTeamColors, teamColor } from './teamColors'

const crest = (primary: Crest['primary'], secondary: Crest['secondary']): Crest => ({ shape: 'shield', pattern: 'plain', primary, secondary })

// openspec club-identity "Club colours in comparisons".
describe('matchTeamColors', () => {
  it('keeps both automatic colours when they differ, and always tells the sides apart', () => {
    for (let home = 1; home <= 40; home++) {
      for (let away = 1; away <= 40; away++) {
        const colors = matchTeamColors(home, away)
        expect(colors.home).toBe(teamColor(home))
        expect(colors.away).not.toBe(colors.home)
        if (teamColor(away) !== teamColor(home)) expect(colors.away).toBe(teamColor(away))
      }
    }
  })

  it('uses the colours of a crest', () => {
    expect(matchTeamColors(1, 2, crest('red', 'white'), crest('white', 'blue'))).toEqual({ home: crestAccent('red'), away: crestAccent('blue') })
  })

  it('gives the away side its second colour when both clubs look alike', () => {
    expect(matchTeamColors(1, 2, crest('red', 'white'), crest('red', 'navy')).away).toBe(crestAccent('navy'))
  })

  it('falls back to the palette when both crests are the same', () => {
    const { home, away } = matchTeamColors(1, 2, crest('black', 'white'), crest('white', 'black'))
    expect(away).not.toBe(home)
  })
})
