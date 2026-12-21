import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { CREST_COLORS, type Crest } from '../utils/crest'
import { ClubCrestsContext } from './clubCrests'
import { TeamBadge } from './TeamBadge'

const crest: Crest = { shape: 'round', pattern: 'stripes', primary: 'white', secondary: 'red' }

afterEach(cleanup)

// openspec club-identity "Crest shown everywhere".
describe('TeamBadge', () => {
  it('draws the designed crest of a club, whatever color it is asked for', () => {
    const { container } = render(
      <ClubCrestsContext.Provider value={new Map([[7, crest]])}>
        <TeamBadge teamId={7} teamName="Real Norte" color="#123456" />
      </ClubCrestsContext.Provider>,
    )
    expect(container.querySelector('svg')).not.toBeNull()
    expect(container.textContent).toBe('RN')
    expect(container.innerHTML).toContain(CREST_COLORS.red)
    expect(container.innerHTML).not.toContain('#123456')
  })

  it('keeps the automatic crest for every other club', () => {
    const { container } = render(
      <ClubCrestsContext.Provider value={new Map([[7, crest]])}>
        <TeamBadge teamId={8} teamName="Sur" />
      </ClubCrestsContext.Provider>,
    )
    expect(container.querySelector('svg')).toBeNull()
    expect(container.textContent).toBe('SU')
  })
})
