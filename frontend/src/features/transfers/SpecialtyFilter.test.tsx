import { useState } from 'react'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { Specialty } from '../../api/types'
import i18n from '../../i18n'
import { SpecialtyFilter } from './marketUi'

function Harness({ initial = [] as Specialty[] }) {
  const [value, setValue] = useState<Specialty[]>(initial)
  return (
    <>
      <SpecialtyFilter value={value} onChange={setValue} />
      <output data-testid="selection">{value.join(',')}</output>
    </>
  )
}

beforeEach(async () => {
  await i18n.changeLanguage('en')
})
afterEach(cleanup)

describe('SpecialtyFilter', () => {
  it('offers the eight specialties as toggle buttons, none pressed at first', () => {
    render(<Harness />)
    const buttons = screen.getAllByRole('button')
    expect(buttons).toHaveLength(8)
    expect(buttons.every((b) => b.getAttribute('aria-pressed') === 'false')).toBe(true)
  })

  it('selects two, deselects one, and is off again with none selected', () => {
    render(<Harness />)
    fireEvent.click(screen.getByRole('button', { name: 'Aerial' }))
    fireEvent.click(screen.getByRole('button', { name: 'Speedster' }))
    expect(screen.getByTestId('selection').textContent).toBe('1,3')
    expect(screen.getByRole('button', { name: 'Aerial' }).getAttribute('aria-pressed')).toBe('true')

    fireEvent.click(screen.getByRole('button', { name: 'Aerial' }))
    expect(screen.getByTestId('selection').textContent).toBe('3')

    fireEvent.click(screen.getByRole('button', { name: 'Speedster' }))
    expect(screen.getByTestId('selection').textContent).toBe('')
  })

  it('is labelled by its group legend, in the viewer language', async () => {
    await i18n.changeLanguage('es')
    render(<Harness initial={[6]} />)
    expect(screen.getByRole('group', { name: 'Especialidad' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Organizador' }).getAttribute('aria-pressed')).toBe('true')
  })
})
