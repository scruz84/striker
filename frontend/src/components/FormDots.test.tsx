import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import '../i18n'
import { FormDots } from './FormDots'

describe('FormDots', () => {
  afterEach(cleanup)

  it('reads the results oldest first, with a spoken summary of the whole strip', () => {
    render(<FormDots form={['W', 'D', 'L', 'W']} />)

    const strip = screen.getByRole('img', { name: 'Win, Draw, Loss, Win' })
    expect(strip).toHaveTextContent('WDLW')
  })

  it.each([[undefined], [[]]])('renders nothing without results (%j)', (form) => {
    const { container } = render(<FormDots form={form as string[] | undefined} />)

    expect(container).toBeEmptyDOMElement()
  })
})
