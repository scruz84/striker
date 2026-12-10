import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import i18n from '../../i18n'
import { CountryIndexPage } from './CountryIndexPage'

vi.mock('../../api/hooks', () => ({
  useLeagueDirectory: () => ({
    isLoading: false,
    data: ['fr', 'de', 'es', 'en', 'ma'].map((country, i) => ({
      country,
      leagues: [
        { leagueId: i * 2 + 1, name: 'I.1', tier: 1, groupNumber: 1 },
        { leagueId: i * 2 + 2, name: 'II.1', tier: 2, groupNumber: 1 },
      ],
    })),
  }),
}))

function renderPage() {
  return render(
    <MemoryRouter>
      <CountryIndexPage />
    </MemoryRouter>,
  )
}

const namesIn = (region: string) =>
  within(screen.getByRole('region', { name: region }))
    .getAllByTestId('country-index-entry')
    .map((entry) => entry.querySelector('p')?.textContent)

describe('CountryIndexPage (openspec country-page "Country index")', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it('groups the countries by region, sorted in Spanish', async () => {
    await i18n.changeLanguage('es')
    renderPage()
    expect(namesIn('Europa')).toEqual(['Alemania', 'España', 'Francia', 'Inglaterra'])
    expect(namesIn('África')).toEqual(['Marruecos'])
    expect(screen.queryByRole('tab')).not.toBeInTheDocument()
  })

  it('sorts in English and links each country to its page', async () => {
    renderPage()
    expect(namesIn('Europe')).toEqual(['England', 'France', 'Germany', 'Spain'])
    expect(screen.getByRole('link', { name: /Spain/ })).toHaveAttribute('href', '/country/es')
    expect(screen.getAllByText('2 divisions')).toHaveLength(5)
  })

  it('filters by the localized name, ignoring accents', async () => {
    await i18n.changeLanguage('es')
    renderPage()
    fireEvent.change(screen.getByRole('textbox', { name: 'Buscar país' }), { target: { value: 'espa' } })
    expect(screen.getAllByTestId('country-index-entry')).toHaveLength(1)
    expect(namesIn('Europa')).toEqual(['España'])
    expect(screen.queryByRole('region', { name: 'África' })).not.toBeInTheDocument()

    fireEvent.change(screen.getByRole('textbox', { name: 'Buscar país' }), { target: { value: 'xyz' } })
    expect(screen.getByText('Ningún país coincide con la búsqueda.')).toBeInTheDocument()
  })
})
