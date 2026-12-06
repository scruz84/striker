import { describe, expect, it } from 'vitest'
import { matchesExperienceLeadership } from './experienceFilter'

describe('matchesExperienceLeadership', () => {
  it('lets everyone through when no minimum is set', () => {
    expect(matchesExperienceLeadership({ experience: 0, leadership: 0 }, '', '')).toBe(true)
    expect(matchesExperienceLeadership({}, '', '')).toBe(true)
  })

  it('compares each minimum inclusively', () => {
    expect(matchesExperienceLeadership({ experience: 60, leadership: 40 }, '60', '40')).toBe(true)
    expect(matchesExperienceLeadership({ experience: 59, leadership: 40 }, '60', '')).toBe(false)
    expect(matchesExperienceLeadership({ experience: 60, leadership: 39 }, '', '40')).toBe(false)
  })

  it('never passes a hidden leadership (0) against a minimum above 0', () => {
    expect(matchesExperienceLeadership({ experience: 90, leadership: 0 }, '', '1')).toBe(false)
    expect(matchesExperienceLeadership({ experience: 90 }, '', '1')).toBe(false)
  })
})
