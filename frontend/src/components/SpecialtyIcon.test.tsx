import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import i18n from '../i18n'
import { SpecialtyIcon } from './SpecialtyIcon'

// jsdom has no PointerEvent; the icon reads `pointerType` to tell a tap from a mouse.
class TestPointerEvent extends MouseEvent {
  pointerType: string
  constructor(type: string, init: MouseEventInit & { pointerType?: string } = {}) {
    super(type, init)
    this.pointerType = init.pointerType ?? 'mouse'
  }
}

const touch = (el: Element, type: 'pointerUp' | 'pointerDown') => fireEvent[type](el, { pointerType: 'touch' })

describe('SpecialtyIcon', () => {
  beforeAll(() => {
    vi.stubGlobal('PointerEvent', TestPointerEvent)
  })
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

  describe('on a touch screen', () => {
    it('opens the details when the icon is tapped and keeps them open', async () => {
      render(<SpecialtyIcon specialty={6} />)

      touch(screen.getByTestId('specialty-icon'), 'pointerUp')
      expect(await screen.findByRole('tooltip')).toHaveTextContent('Good side: +8% Pass and Midfield')

      // The browser's mouse events after a tap must not close it again.
      fireEvent.mouseLeave(screen.getByTestId('specialty-icon'))
      fireEvent.mouseOut(screen.getByTestId('specialty-icon'))
      expect(screen.getByRole('tooltip')).toBeInTheDocument()
    })

    it('closes on a tap elsewhere', async () => {
      render(
        <>
          <SpecialtyIcon specialty={6} />
          <button>elsewhere</button>
        </>,
      )
      touch(screen.getByTestId('specialty-icon'), 'pointerUp')
      await screen.findByRole('tooltip')

      touch(screen.getByText('elsewhere'), 'pointerDown')

      await vi.waitFor(() => expect(screen.queryByRole('tooltip')).not.toBeInTheDocument())
    })

    it('closes by itself after a few seconds', async () => {
      vi.useFakeTimers({ shouldAdvanceTime: true })
      try {
        render(<SpecialtyIcon specialty={6} />)
        touch(screen.getByTestId('specialty-icon'), 'pointerUp')
        await screen.findByRole('tooltip')

        await act(async () => {
          await vi.advanceTimersByTimeAsync(5100)
        })

        await vi.waitFor(() => expect(screen.queryByRole('tooltip')).not.toBeInTheDocument())
      } finally {
        vi.useRealTimers()
      }
    })

    it('does not pass the tap to the button around it, so it does not select the player', () => {
      let clicks = 0
      render(
        <button onClick={() => clicks++}>
          <SpecialtyIcon specialty={6} />
        </button>,
      )
      const icon = screen.getByTestId('specialty-icon')

      touch(icon, 'pointerUp')
      fireEvent.click(icon)
      expect(clicks).toBe(0)
    })

    it('leaves a mouse click alone', () => {
      let clicks = 0
      render(
        <button onClick={() => clicks++}>
          <SpecialtyIcon specialty={6} />
        </button>,
      )

      fireEvent.click(screen.getByTestId('specialty-icon'))

      expect(clicks).toBe(1)
    })
  })
})
