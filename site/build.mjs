// Builds the project's public page (GitHub Pages) into site/dist: English at /, Spanish at /es/.
// No dependencies: `node site/build.mjs`, then open site/dist/index.html.
import { cpSync, existsSync, mkdirSync, rmSync, writeFileSync } from 'node:fs'
import { match } from './match.mjs'
import { texts } from './texts.mjs'

const SITE = 'https://scruz84.github.io/striker/'
const REPO = 'https://github.com/scruz84/striker'
const dir = (path) => new URL(path, import.meta.url)

const escape = (text) => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;')

// Both languages must have the same texts, and every list the same length.
function shape(value) {
  if (Array.isArray(value)) return value.map(shape)
  if (value && typeof value === 'object') return Object.fromEntries(Object.keys(value).sort().map((key) => [key, shape(value[key])]))
  if (!value) throw new Error('Empty text')
  return 'text'
}
if (JSON.stringify(shape(texts.en)) !== JSON.stringify(shape(texts.es))) throw new Error('The texts of en and es do not match')

// Position on the slider: added time takes its own room, so 45+3' comes before 46'.
const FIRST_HALF_END = 50
const FULL_TIME = 100
function position(minute) {
  const [base, added = 0] = minute.split('+').map(Number)
  return base > 45 ? base + added + FIRST_HALF_END - 45 : base + added
}

const crests = {
  tb: '<svg viewBox="0 0 40 40" aria-hidden="true"><path d="M3 2.5H37V19C37 28 30 34 20 38.5C10 34 3 28 3 19Z" fill="#FDD835" stroke="#1A237E" stroke-width="2"/><text x="20" y="18" dominant-baseline="central" text-anchor="middle" font-size="15" font-weight="700" fill="#1B1B1B">TB</text></svg>',
  mb: '<svg viewBox="0 0 40 40" aria-hidden="true"><path d="M20 1.5L36.5 10.5V29.5L20 38.5L3.5 29.5V10.5Z" fill="#212121"/><path d="M8 8.05L16 3.68V36.32L8 31.95ZM24 3.68L32 8.05V31.95L24 36.32Z" fill="#00897B"/><path d="M20 1.5L36.5 10.5V29.5L20 38.5L3.5 29.5V10.5Z" fill="none" stroke="#00897B" stroke-width="2"/><text x="20" y="20" dominant-baseline="central" text-anchor="middle" font-size="15" font-weight="700" fill="#fff" stroke="#212121" stroke-width="3.75" stroke-linejoin="round" paint-order="stroke">MB</text></svg>',
}
const icons = { goal: '⚽', yellow: '🟨', red: '🟥', injury: '🚑', sub: '🔄', tactics: '📋', time: '⏱️', kickoff: '', whistle: '' }

function screenshot(name, lang, root, alt, [width, height] = [720, 1558]) {
  const src = (theme) => {
    const file = `img/${name}-${lang}-${theme}.webp`
    if (!existsSync(dir(`static/${file}`))) throw new Error(`Missing screenshot ${file}`)
    return root + file
  }
  return `<picture class="shot shot-${name}"><source srcset="${src('dark')}" media="(prefers-color-scheme: dark)"><img src="${src('light')}" width="${width}" height="${height}" loading="lazy" alt="${escape(alt)}"></picture>`
}

// Desktop screenshots with their captions. `phone` goes over the first one, which then takes the whole width.
function desktopStrip(prefix, items, lang, root, label, phone = '') {
  return `<div class="screens-grid" tabindex="0" role="group" aria-label="${escape(label)}">${items.map(([name, caption, alt], index) => `
    <figure${phone && index === 0 ? ' class="with-phone"' : ''}>
      ${screenshot(`${prefix}-${name}`, lang, root, alt, [1600, 1000])}${index === 0 ? phone : ''}
      <figcaption>${escape(caption)}</figcaption>
    </figure>`).join('')}
  </div>`
}

function replay(lang, t) {
  const goals = match.events.filter((event) => event.kind === 'goal')
  const finalScore = match.events.at(-1).score
  // Newest first, like the live chronicle of the app. Without JavaScript the whole match is there to read.
  const events = match.events.toReversed().map((event) => `
          <li class="event ${event.kind}" data-at="${position(event.minute)}" data-score="${event.score}">
            <span class="event-minute">${event.minute}'</span>
            <span class="event-icon" aria-hidden="true">${icons[event.kind]}</span>
            <p>${escape(event[lang])}</p>
          </li>`).join('')
  const marks = goals.map((goal) => `<i class="mark ${goal.side}" style="--at:${position(goal.minute) / FULL_TIME}"></i>`).join('')
  return `<section class="match" aria-label="${escape(t.matchLabel)}">
        <div class="scoreboard">
          <div class="team">${crests[match.home.crest]}<span>${escape(match.home.name)}</span></div>
          <div class="score"><b id="score">${finalScore}</b><span id="clock">${escape(t.fullTime)}</span></div>
          <div class="team">${crests[match.away.crest]}<span>${escape(match.away.name)}</span></div>
        </div>
        <div class="controls" id="controls" hidden data-play="${escape(t.play)}" data-pause="${escape(t.pause)}" data-replay="${escape(t.replay)}" data-full-time="${escape(t.fullTime)}">
          <button type="button" id="play"></button>
          <div class="track">
            <input type="range" id="minute" min="0" max="${FULL_TIME}" value="${FULL_TIME}" aria-label="${escape(t.minute)}">
            <div class="marks" aria-hidden="true">${marks}</div>
          </div>
        </div>
        <ol class="events" id="events" reversed tabindex="0" aria-label="${escape(t.chronicle)}">${events}
        </ol>
        <p class="match-note">${escape(t.matchNote)}</p>
      </section>`
}

function page(lang) {
  const t = texts[lang]
  const root = lang === 'en' ? '' : '../'
  const other = lang === 'en' ? 'es' : 'en'
  const otherHref = lang === 'en' ? 'es/' : '../'
  const url = lang === 'en' ? SITE : `${SITE}es/`
  // A first visit to the root in a browser set to Spanish goes to /es/, unless a language was chosen before.
  const redirect = lang === 'en'
    ? `<script>try{if((localStorage.getItem('striker-site-lang')||navigator.language).startsWith('es'))location.replace('es/'+location.hash)}catch{}</script>\n`
    : ''
  return `<!doctype html>
<html lang="${lang}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
${redirect}<title>${escape(t.title)}</title>
<meta name="description" content="${escape(t.description)}">
<link rel="canonical" href="${url}">
<link rel="alternate" hreflang="en" href="${SITE}">
<link rel="alternate" hreflang="es" href="${SITE}es/">
<meta property="og:type" content="website">
<meta property="og:title" content="${escape(t.title)}">
<meta property="og:description" content="${escape(t.description)}">
<meta property="og:url" content="${url}">
<meta property="og:image" content="${SITE}img/share-${lang}.png">
<meta name="twitter:card" content="summary_large_image">
<meta name="color-scheme" content="light dark">
<link rel="icon" href="${root}favicon.svg" type="image/svg+xml">
<link rel="preload" href="${root}fonts/oswald-latin-600-normal.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="${root}style.css">
<script src="${root}page.js" defer></script>
</head>
<body>
<a class="skip" href="#content">${escape(t.skip)}</a>
<div class="pitch">
  <header class="top">
    <a class="logo" href="./"><svg viewBox="0 0 64 64" aria-hidden="true"><circle cx="32" cy="32" r="29" fill="none" stroke="currentColor" stroke-width="4"/><g stroke="currentColor" stroke-width="4.5" stroke-linecap="round"><path d="M32 18V9M45.31 27.67L53.87 24.89M40.23 43.33L45.52 50.61M23.77 43.33L18.48 50.61M18.69 27.67L10.13 24.89"/></g><path d="M32 18L45.31 27.67L40.23 43.33H23.77L18.69 27.67Z" fill="currentColor"/></svg>STRIKER</a>
    <nav>
      <a href="${REPO}">${escape(t.code)}</a>
      <a href="${otherHref}" lang="${other}" hreflang="${other}" data-lang="${other}">${escape(t.otherLanguage)}</a>
    </nav>
  </header>
  <main id="content" class="hero">
    <div class="intro">
      <h1>${escape(t.headline)}</h1>
      <p>${escape(t.lead)}</p>
      <a class="button" href="#host">${escape(t.host)}</a>
    </div>
    ${replay(lang, t)}
  </main>
</div>

<section class="club">
  <h2>${escape(t.clubTitle)}</h2>
  <div class="club-grid">${t.club.map(([name, title, text, alt]) => `
    <article>
      ${screenshot(name, lang, root, alt)}
      <h3>${escape(title)}</h3>
      <p>${escape(text)}</p>
    </article>`).join('')}
  </div>
</section>

<section class="screens">
  <h2>${escape(t.screensTitle)}</h2>
  <p>${escape(t.screensLead)}</p>
  ${desktopStrip('desktop', t.screens, lang, root, t.screensTitle, screenshot('dashboard', lang, root, t.phoneAlt))}
</section>

<section class="world">
  <h2>${escape(t.worldTitle)}</h2>
  <dl>${t.world.map(([title, text]) => `
    <div><dt>${escape(title)}</dt><dd>${escape(text)}</dd></div>`).join('')}
  </dl>
</section>

<section class="screens">
  <h2>${escape(t.adminTitle)}</h2>
  <p>${escape(t.adminLead)}</p>
  ${desktopStrip('admin', t.admin, lang, root, t.adminTitle)}
</section>

<section class="host" id="host">
  <h2>${escape(t.hostTitle)}</h2>
  <p>${escape(t.hostLead)}</p>
  <ol>${t.steps.map(([title, command]) => `
    <li>
      <h3>${escape(title)}</h3>
      <div class="command"><pre tabindex="0"><code>${escape(command)}</code></pre><button type="button" class="copy" hidden data-copied="${escape(t.copied)}">${escape(t.copy)}</button></div>
    </li>`).join('')}
  </ol>
  <p>${t.openGame}</p>
  <p>${t.publicNote}</p>
</section>

<footer>
  <nav>${t.links.map(([label, href]) => `<a href="${href}">${escape(label)}</a>`).join('')}</nav>
  <p>${t.licence}</p>
</footer>
</body>
</html>
`
}

rmSync(dir('dist'), { recursive: true, force: true })
cpSync(dir('static'), dir('dist'), { recursive: true })
mkdirSync(dir('dist/es'))
writeFileSync(dir('dist/index.html'), page('en'))
writeFileSync(dir('dist/es/index.html'), page('es'))
console.log('Built site/dist')
