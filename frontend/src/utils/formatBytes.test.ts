import { expect, it } from 'vitest'
import { formatBytes } from './formatBytes'

it('formats sizes with the largest unit that fits', () => {
  expect(formatBytes(0)).toBe('0 B')
  expect(formatBytes(512 * 1024)).toBe('512 kB')
  expect(formatBytes(557 * 1024 ** 2)).toBe('557 MB')
  expect(formatBytes(3 * 1024 ** 2)).toBe('3 MB')
  expect(formatBytes(1.5 * 1024 ** 3)).toMatch(/^1[.,]5 GB$/)
})
