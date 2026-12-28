import { intlLocale } from './locale'

const UNITS = ['B', 'kB', 'MB', 'GB', 'TB']

/** A size with at most one decimal: "557 MB", "1,3 GB". */
export function formatBytes(bytes: number): string {
  let value = bytes
  let unit = 0
  while (Math.abs(value) >= 1024 && unit < UNITS.length - 1) {
    value /= 1024
    unit++
  }
  const digits = Math.abs(value) < 10 && unit > 1 ? 1 : 0
  return `${new Intl.NumberFormat(intlLocale(), { maximumFractionDigits: digits }).format(value)} ${UNITS[unit]}`
}
