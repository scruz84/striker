import { describe, expect, it } from 'vitest'
import { countryTab, foldForSearch, groupCountriesByRegion, leaguesByTier, topFlight } from './countryPage'

const NAMES: Record<string, string> = { es: 'España', de: 'Alemania', be: 'Bélgica', ma: 'Marruecos', jp: 'Japón', br: 'Brasil' }
const name = (code: string) => NAMES[code]

describe('groupCountriesByRegion', () => {
  it('groups by region in index order, keeping the given order inside each', () => {
    const groups = groupCountriesByRegion(['de', 'br', 'be', 'es', 'jp', 'ma'], name, '')
    expect(groups).toEqual([
      { region: 'europe', codes: ['de', 'be', 'es'] },
      { region: 'africa', codes: ['ma'] },
      { region: 'asia', codes: ['jp'] },
      { region: 'americas', codes: ['br'] },
    ])
  })

  it('searches accent- and case-insensitively and hides empty regions', () => {
    expect(groupCountriesByRegion(['de', 'be', 'es', 'br'], name, 'ESPA')).toEqual([{ region: 'europe', codes: ['es'] }])
    expect(groupCountriesByRegion(['de', 'be', 'es', 'br'], name, 'belg')).toEqual([{ region: 'europe', codes: ['be'] }])
    expect(groupCountriesByRegion(['de', 'be'], name, 'zzz')).toEqual([])
  })

  it('folds accents', () => {
    expect(foldForSearch('Japón')).toBe('japon')
  })
})

describe('leagues by tier', () => {
  const leagues = [
    { leagueId: 3, name: 'II.2', tier: 2, groupNumber: 2 },
    { leagueId: 2, name: 'I.2', tier: 1, groupNumber: 2 },
    { leagueId: 1, name: 'I.1', tier: 1, groupNumber: 1 },
    { leagueId: 4, name: 'II.1', tier: 2, groupNumber: 1 },
  ]

  it('orders tiers and groups', () => {
    expect(leaguesByTier(leagues).map((g) => [g.tier, g.leagues.map((l) => l.leagueId)])).toEqual([
      [1, [1, 2]],
      [2, [4, 3]],
    ])
  })

  it('finds every tier-1 group (openspec country-page "Two tier-1 groups")', () => {
    expect(topFlight(leagues).map((l) => l.leagueId)).toEqual([1, 2])
    expect(topFlight([])).toEqual([])
  })
})

describe('countryTab', () => {
  it('reads a known tab and falls back to the summary', () => {
    expect(countryTab('players')).toBe('players')
    expect(countryTab('cups')).toBe('summary')
    expect(countryTab(null)).toBe('summary')
  })
})
