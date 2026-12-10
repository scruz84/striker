import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import i18n from '../../i18n'
import { HelpPage } from './HelpPage'

// openspec player-specialties "In-app help".
describe('HelpPage specialties', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', ['What are specialties?', 'Does every player have a specialty, and can it change?', 'What does each specialty do?', 'Which specialties counter each other?', 'Can I search the market by specialty?']],
    ['es', ['¿Qué son las especialidades?', '¿Todos los jugadores tienen una especialidad y puede cambiar?', '¿Qué hace cada especialidad?', '¿Qué especialidades se contrarrestan?', '¿Puedo buscar en el mercado por especialidad?']],
  ])('has the specialty questions in %s', async (language, questions) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    for (const question of questions) {
      expect(screen.getByText(question, { exact: true }), question).toBeTruthy()
    }
  })

  it('lists all eight specialties with their effects, in Spanish', async () => {
    await i18n.changeLanguage('es')
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    const answer = screen.getByText(/^Aéreo: remata centros/).textContent ?? ''
    for (const name of ['Aéreo', 'Regateador', 'Velocista', 'Guerrero', 'Fantasista', 'Organizador', 'Incombustible', 'Especialista a balón parado']) {
      expect(answer, name).toContain(`${name}:`)
    }
  })
})

// openspec player-experience / player-leadership "In-app help".
describe('HelpPage experience and leadership', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', ['How does experience work?', 'What is leadership?', 'Can I search the market by experience or leadership?']],
    ['es', ['¿Cómo funciona la experiencia?', '¿Qué es el liderazgo?', '¿Puedo buscar en el mercado por experiencia o liderazgo?']],
  ])('has the questions in %s', async (language, questions) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    for (const question of questions) {
      expect(screen.getByText(question, { exact: true }), question).toBeTruthy()
    }
  })

  it('mentions both in the answer on how players improve', async () => {
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    const answer = screen.getByText(/^After matches, players can develop/).textContent ?? ''
    expect(answer).toContain('Experience grows')
    expect(answer).toContain('leadership never changes')
  })
})

// Help section on how each skill and specialty feeds each zone of the pitch.
describe('HelpPage zones', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', 'Skills and specialties by area of the pitch', ['How is the pitch split into zones?', 'What does Defense add?', 'Which specialties matter in attack?', 'Which specialties matter in midfield?', 'Which specialties matter in defense?']],
    ['es', 'Habilidades y especialidades por zona del campo', ['¿Cómo se reparte el campo en zonas?', '¿Qué aporta la Defensa?', '¿Qué especialidades pesan en el ataque?', '¿Qué especialidades pesan en el medio campo?', '¿Qué especialidades pesan en la defensa?']],
  ])('has the zones section in %s', async (language, title, questions) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    expect(screen.getByText(title, { exact: true })).toBeTruthy()
    for (const question of questions) {
      expect(screen.getByText(question, { exact: true }), question).toBeTruthy()
    }
  })
})
