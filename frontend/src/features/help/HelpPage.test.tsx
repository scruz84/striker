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
    ['en', 'Skills and specialties by area of the pitch', ['How is the pitch split into zones?', 'When does a counter-attack happen?', 'What does Defense add?', 'Which specialties matter in attack?', 'Which specialties matter in midfield?', 'Which specialties matter in defense?']],
    ['es', 'Habilidades y especialidades por zona del campo', ['¿Cómo se reparte el campo en zonas?', '¿Cuándo hay un contraataque?', '¿Qué aporta la Defensa?', '¿Qué especialidades pesan en el ataque?', '¿Qué especialidades pesan en el medio campo?', '¿Qué especialidades pesan en la defensa?']],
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

// Worked examples of the zones section: one per zone, with the figures the engine gives.
describe('HelpPage zone examples', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', [['When does a counter-attack happen?', '77 + 72 = 149'], ['How do the zones face each other?', '13% of the minutes'], ['Example: goalkeeper', '110 + 72 = 182'], ['Example: central defense', 'adds 70 to the central defense'], ['Example: flank defense', '= 60'], ['Example: central midfield', '= 65'], ['Example: flank midfield', '= 63.5'], ['Example: central attack', '= 70.5'], ['Example: flank attack', '= 68']]],
    ['es', [['¿Cuándo hay un contraataque?', '77 + 72 = 149'], ['¿Cómo se enfrentan las zonas entre sí?', '13% de los minutos'], ['Ejemplo: portero', '110 + 72 = 182'], ['Ejemplo: defensa central', 'aporta 70 a la defensa central'], ['Ejemplo: defensa de banda', '= 60'], ['Ejemplo: medio campo central', '= 65'], ['Ejemplo: medio campo de banda', '= 63,5'], ['Ejemplo: ataque central', '= 70,5'], ['Ejemplo: ataque de banda', '= 68']]],
  ])('has a worked example per zone in %s', async (language, examples) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    for (const [question, figure] of examples) {
      const q = screen.getByText(question, { exact: true })
      expect(q.nextElementSibling?.textContent, question).toContain(figure)
    }
  })
})

// openspec match-viewer "Match summary figures" and match-simulation "Outcome of a missed chance".
describe('HelpPage match summary', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', 'What do the figures in the match summary mean?', ['56 of every 100 chances', 'about 63', 'more than 71', 'saved 45% of the time', '75%', '40%']],
    ['es', '¿Qué significan los datos del resumen del partido?', ['56 de cada 100', 'unas 63', 'más de 71', 'la para el 45% de las veces', '75%', '40%']],
  ])('explains its figures in %s', async (language, question, figures) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    const answer = screen.getByText(question, { exact: true }).nextElementSibling?.textContent
    for (const figure of figures) {
      expect(answer).toContain(figure)
    }
  })
})

// openspec cpu-transfer-market "Offers on listed players".
describe('HelpPage CPU offers on listed players', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', 'Will CPU teams make offers for a player I have listed?', 'offer below the price'],
    ['es', '¿Me harán ofertas los equipos de la CPU por un jugador que tengo a la venta?', 'oferta por debajo del precio'],
  ])('answers it in %s', async (language, question, answer) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    expect(screen.getByText(question, { exact: true })).toBeTruthy()
    expect(screen.getByText(new RegExp(answer))).toBeTruthy()
  })
})

// openspec club-identity.
describe('HelpPage club crest', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', "Can I choose my club's crest and colours?", 'as often as you like'],
    ['es', '¿Puedo elegir el escudo y los colores de mi club?', 'todas las veces que quieras'],
  ])('explains it in %s', async (language, question, answer) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    expect(screen.getByText(question, { exact: true }).nextElementSibling?.textContent).toContain(answer)
  })
})

// openspec world-cup "World Cup squad" and national-teams "Friendly pairing": the national teams
// section explains the World Cup squad and the friendly pause.
describe('HelpPage national teams', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', 'How are World Cup squads picked?', 'squad of 23', 'Weekly friendlies pause while a World Cup is on.'],
    ['es', '¿Cómo se eligen las convocatorias del Mundial?', 'convoca a 23 jugadores', 'Mientras se juega un Mundial no hay amistosos de selección.'],
  ])('explains the World Cup squad in %s', async (language, question, squadFigure, friendlyPause) => {
    await i18n.changeLanguage(language)
    render(
      <MemoryRouter>
        <HelpPage />
      </MemoryRouter>,
    )
    const q = screen.getByText(question, { exact: true })
    expect(q.nextElementSibling?.textContent, question).toContain(squadFigure)
    expect(screen.getByText(new RegExp(friendlyPause.replace('.', '\\.')))).toBeTruthy()
  })
})

// openspec team-lineups "Ratings by slot" and "Best XI button".
describe('HelpPage lineup editor', () => {
  afterEach(async () => {
    cleanup()
    await i18n.changeLanguage('en')
  })

  it.each([
    ['en', ['What does each player’s number mean in the lineup editor?', 'What does the “Best XI” button do?']],
    ['es', ['¿Qué significa el número de cada jugador en el editor de alineación?', '¿Qué hace el botón «Mejor once»?']],
  ])('explains the slot rating and the best XI in %s', async (language, questions) => {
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
})
