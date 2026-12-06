import { describe, expect, it } from 'vitest'
import { formatSpecialtyFilter, matchesSpecialtyFilter, parseSpecialtyFilter, specialtyKey } from './specialties'

describe('specialty filter URL form', () => {
  it('reads the selected specialties in ascending order, dropping anything that is not one', () => {
    expect(parseSpecialtyFilter('3,1')).toEqual([1, 3])
    expect(parseSpecialtyFilter('1,1,9,0,x,')).toEqual([1])
    expect(parseSpecialtyFilter('')).toEqual([])
  })

  it('writes a selection back as a sorted comma list, and nothing for no selection', () => {
    expect(formatSpecialtyFilter([6, 2, 6])).toBe('2,6')
    expect(formatSpecialtyFilter([])).toBe('')
  })
})

describe('matchesSpecialtyFilter', () => {
  it('lets everyone through with nothing selected, players without a specialty included', () => {
    expect(matchesSpecialtyFilter({ specialty: 0 }, [])).toBe(true)
    expect(matchesSpecialtyFilter({}, [])).toBe(true)
  })

  it('keeps a player whose specialty is any of those selected', () => {
    expect(matchesSpecialtyFilter({ specialty: 3 }, [1, 3])).toBe(true)
    expect(matchesSpecialtyFilter({ specialty: 6 }, [1, 3])).toBe(false)
    expect(matchesSpecialtyFilter({ specialty: 0 }, [1, 3])).toBe(false)
    expect(matchesSpecialtyFilter({}, [1, 3])).toBe(false)
  })
})

describe('specialtyKey', () => {
  it('names the eight and nothing for none', () => {
    expect(specialtyKey(8)).toBe('setPiece')
    expect(specialtyKey(0)).toBeNull()
    expect(specialtyKey(undefined)).toBeNull()
  })
})
