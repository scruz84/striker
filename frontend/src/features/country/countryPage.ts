import type { LeagueDirectoryEntry, WorldCupStage } from '../../api/types'
import { regionForCountry, type Region } from '../../components/avatar/traits'

/** The four game regions, in the order the country index lists them. */
export const INDEX_REGIONS: Region[] = ['europe', 'africa', 'asia', 'americas']

/** Phone tabs of the country page, kept in ?tab=. */
export type CountryTab = 'summary' | 'table' | 'players' | 'history'
export const COUNTRY_TABS: CountryTab[] = ['summary', 'table', 'players', 'history']

export function countryTab(param: string | null): CountryTab {
  return COUNTRY_TABS.includes(param as CountryTab) ? (param as CountryTab) : 'summary'
}

/** Lowercases and strips accents, so "espa" finds "España" and "BELG" finds "Bélgica". */
export function foldForSearch(text: string): string {
  return text.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()
}

/** Groups the (already sorted) country codes by game region, in INDEX_REGIONS order, keeping
 * only those whose localized name contains `query`. Empty regions are left out. */
export function groupCountriesByRegion(
  codes: string[],
  name: (code: string) => string,
  query: string,
): { region: Region; codes: string[] }[] {
  const needle = foldForSearch(query.trim())
  const kept = needle ? codes.filter((code) => foldForSearch(name(code)).includes(needle)) : codes
  return INDEX_REGIONS.map((region) => ({ region, codes: kept.filter((code) => regionForCountry(code) === region) })).filter(
    (group) => group.codes.length > 0,
  )
}

/** The country's leagues grouped by tier, tiers ascending and groups by number. */
export function leaguesByTier(leagues: LeagueDirectoryEntry[]): { tier: number; leagues: LeagueDirectoryEntry[] }[] {
  const tiers = new Map<number, LeagueDirectoryEntry[]>()
  for (const league of leagues) {
    tiers.set(league.tier, [...(tiers.get(league.tier) ?? []), league])
  }
  return Array.from(tiers.keys())
    .sort((a, b) => a - b)
    .map((tier) => ({ tier, leagues: [...(tiers.get(tier) ?? [])].sort((a, b) => a.groupNumber - b.groupNumber) }))
}

/** The tier-1 leagues (one per group), by group number. */
export function topFlight(leagues: LeagueDirectoryEntry[]): LeagueDirectoryEntry[] {
  return leaguesByTier(leagues).find((group) => group.tier === 1)?.leagues ?? []
}

/** The i18n key naming a World Cup finish. */
export function worldCupStageKey(stage: WorldCupStage): string {
  return `country.nationalTeam.stages.${stage}`
}
