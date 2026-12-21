import { describe, expect, it } from 'vitest'
import { darkTheme, lightTheme } from '../theme'
import { CREST_COLORS, CREST_COLOR_KEYS, contrastRatio, crestAccent, crestAccents, crestInk, isKnownCrest } from './crest'

// openspec club-identity "Legible crests".
describe('crest colours', () => {
  it.each(CREST_COLOR_KEYS)('has readable initials on %s', (color) => {
    // 3:1 is WCAG's minimum for large or bold text and for graphics.
    expect(contrastRatio(crestInk(color), CREST_COLORS[color])).toBeGreaterThanOrEqual(3)
  })

  it.each(CREST_COLOR_KEYS)('shows %s as a bar on light and dark surfaces', (color) => {
    const accent = crestAccent(color)
    for (const theme of [lightTheme, darkTheme]) {
      expect(contrastRatio(accent, theme.palette.background.paper.slice(0, 7))).toBeGreaterThanOrEqual(2.9)
    }
  })

  it('puts a real colour before black, grey and white', () => {
    const accents = crestAccents({ shape: 'round', pattern: 'stripes', primary: 'white', secondary: 'red' })
    expect(accents[0]).toBe(crestAccent('red'))
    expect(accents).toHaveLength(2)
  })

  it('rejects a key it cannot draw', () => {
    const crest = { shape: 'round', pattern: 'plain', primary: 'red', secondary: 'white' }
    expect(isKnownCrest(crest)).toBe(true)
    expect(isKnownCrest({ ...crest, shape: 'star' })).toBe(false)
    expect(isKnownCrest({ ...crest, primary: 'gold' })).toBe(false)
  })
})
