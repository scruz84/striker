import { cleanup, render, screen } from '@testing-library/react'
import Button from '@mui/material/Button'
import { ThemeProvider } from '@mui/material/styles'
import { afterEach, describe, expect, it, vi } from 'vitest'
import i18n from '../../i18n'
import { lightTheme } from '../../theme'
import { stubViewportWidth } from '../../testUtils/viewport'
import { FilterSheet } from '../../features/transfers/marketUi'
import { SideSheet } from './SideSheet'

const rgb = (hex: string) => `rgb(${[1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)).join(', ')})`

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

// ui-theme "Side sheet".
describe('SideSheet', () => {
  it('slides in from the right on the low surface container, 400px wide with 16px leading corners', () => {
    render(
      <ThemeProvider theme={lightTheme}>
        <SideSheet open onClose={vi.fn()} title="Filters" footer={<Button>Apply</Button>}>
          <span>body</span>
        </SideSheet>
      </ThemeProvider>,
    )
    const paper = getComputedStyle(document.querySelector('.MuiDrawer-paper')!)
    expect(paper.right).toBe('0px')
    expect(paper.backgroundColor).toBe(rgb('#f3f4ee'))
    expect(paper.borderTopLeftRadius).toBe('16px')
    expect(paper.borderBottomLeftRadius).toBe('16px')
    expect(paper.width).toBe('400px')
    expect(document.querySelector('.bottom-sheet-handle')).toBeNull()
    expect(screen.getByRole('heading', { name: 'Filters' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: i18n.t('common.close') })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Apply' })).toBeInTheDocument()
  })

  it('holds the market filters on desktop, and a phone keeps the bottom sheet (Market filters on desktop)', () => {
    const sheet = (
      <ThemeProvider theme={lightTheme}>
        <FilterSheet open onClose={vi.fn()} resultCount={12} onClear={vi.fn()} hasActiveFilters>
          <span>position filter</span>
        </FilterSheet>
      </ThemeProvider>
    )
    stubViewportWidth(1440)
    render(sheet)
    expect(getComputedStyle(document.querySelector('.MuiDrawer-paper')!).width).toBe('400px')
    expect(document.querySelector('.bottom-sheet-handle')).toBeNull()
    expect(screen.getByText('position filter')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: i18n.t('transfers.filters.showResults', { count: 12 }) })).toBeInTheDocument()
    cleanup()

    stubViewportWidth(390)
    render(sheet)
    expect(getComputedStyle(document.querySelector('.MuiDrawer-paper')!).maxWidth).toBe('640px')
    expect(document.querySelector('.bottom-sheet-handle')).not.toBeNull()
  })
})
