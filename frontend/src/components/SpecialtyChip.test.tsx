import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import i18n from '../i18n'
import { SPECIALTIES, SPECIALTY_KEYS } from '../utils/specialties'
import { SpecialtyChip } from './SpecialtyChip'

describe('SpecialtyChip', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it('shows the name of the specialty', () => {
    render(<SpecialtyChip specialty={6} />)

    expect(screen.getByTestId('specialty-chip')).toHaveTextContent('Playmaker')
  })

  it('names it in Spanish', async () => {
    await i18n.changeLanguage('es')
    render(<SpecialtyChip specialty={6} />)

    expect(screen.getByTestId('specialty-chip')).toHaveTextContent('Organizador')
  })

  it.each([[0], [undefined]])('shows nothing, not even a placeholder, for %s', (specialty) => {
    const { container } = render(<SpecialtyChip specialty={specialty as 0 | undefined} />)

    expect(container).toBeEmptyDOMElement()
  })

  it('lists the good side and the cost in a tooltip on hover', async () => {
    render(<SpecialtyChip specialty={6} />)

    fireEvent.mouseOver(screen.getByTestId('specialty-chip'))

    const tooltip = await screen.findByRole('tooltip')
    expect(tooltip).toHaveTextContent('Good side: +8% Pass and Midfield')
    expect(tooltip).toHaveTextContent('Cost: -20% Defense.')
    expect(tooltip).not.toHaveTextContent('Counter:')
  })

  it('states the counter of a specialty that has one', async () => {
    render(<SpecialtyChip specialty={2} />)

    fireEvent.mouseOver(screen.getByTestId('specialty-chip'))

    expect(await screen.findByRole('tooltip')).toHaveTextContent('Counter: The bonus halves while the rival has a Speedster central defender')
  })

  it.each(['en', 'es'])('has a name and a good side for every specialty in %s', async (language) => {
    await i18n.changeLanguage(language)
    for (const specialty of SPECIALTIES) {
      const key = SPECIALTY_KEYS[specialty]
      expect(i18n.exists(`specialties.${key}.name`), `${language} ${key} name`).toBe(true)
      expect(i18n.exists(`specialties.${key}.good`), `${language} ${key} good`).toBe(true)
    }
  })
})
