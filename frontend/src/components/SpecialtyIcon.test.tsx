import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import i18n from '../i18n'
import { SpecialtyIcon } from './SpecialtyIcon'

describe('SpecialtyIcon', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it('is an image labelled with the specialty name', () => {
    render(<SpecialtyIcon specialty={3} />)

    expect(screen.getByRole('img', { name: 'Speedster' })).toBeInTheDocument()
  })

  it('is labelled in the viewer language', async () => {
    await i18n.changeLanguage('es')
    render(<SpecialtyIcon specialty={3} />)

    expect(screen.getByRole('img', { name: 'Velocista' })).toBeInTheDocument()
  })

  it.each([[0], [undefined]])('shows nothing for %s', (specialty) => {
    const { container } = render(<SpecialtyIcon specialty={specialty as 0 | undefined} />)

    expect(container).toBeEmptyDOMElement()
  })

  it('opens the name and details on hover', async () => {
    render(<SpecialtyIcon specialty={6} />)

    fireEvent.mouseOver(screen.getByTestId('specialty-icon'))

    const tooltip = await screen.findByRole('tooltip')
    expect(tooltip).toHaveTextContent('Playmaker')
    expect(tooltip).toHaveTextContent('Good side: +8% Pass and Midfield')
    expect(tooltip).toHaveTextContent('Cost: -20% Defense.')
  })

  it('has no tooltip of its own when it sits inside another tap target', () => {
    render(<SpecialtyIcon specialty={6} tooltip={false} />)

    fireEvent.mouseOver(screen.getByTestId('specialty-icon'))

    expect(screen.queryByRole('tooltip')).not.toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Playmaker' })).toBeInTheDocument()
  })
})
