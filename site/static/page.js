const remember = document.querySelector('[data-lang]')
remember.addEventListener('click', () => {
  try {
    localStorage.setItem('striker-site-lang', remember.dataset.lang)
  } catch {
    // Storage blocked: the link still works, only the choice is not kept.
  }
})

for (const button of document.querySelectorAll('.copy')) {
  if (!navigator.clipboard) break
  const label = button.textContent
  button.hidden = false
  button.addEventListener('click', async () => {
    await navigator.clipboard.writeText(button.previousElementSibling.textContent)
    button.textContent = button.dataset.copied
    setTimeout(() => { button.textContent = label }, 2000)
  })
}

// Match replay. The page has every entry of the chronicle; this shows the ones up to the minute chosen.
const FULL_TIME = 100
const TICK_MS = 260
const READ_MS = { goal: 2600, red: 2200, whistle: 2200, kickoff: 1200 }

const controls = document.getElementById('controls')
const play = document.getElementById('play')
const slider = document.getElementById('minute')
const list = document.getElementById('events')
const events = [...list.children]
const text = controls.dataset
let timer

// The slider gives added time its own room: 45-50 is 45' to 45+5', 95-100 is 90' to 90+5'.
function clock(at) {
  if (at <= 45) return `${at}'`
  if (at <= 50) return `45+${at - 45}'`
  if (at <= 95) return `${at - 5}'`
  return at < FULL_TIME ? `90+${at - 95}'` : text.fullTime
}

function show(at) {
  slider.value = at
  slider.style.setProperty('--at', at / FULL_TIME)
  for (const event of events) event.hidden = Number(event.dataset.at) > at
  const latest = events.find((event) => !event.hidden)
  const score = latest?.dataset.score ?? '0-0'
  document.getElementById('score').textContent = score
  document.getElementById('clock').textContent = clock(at)
  slider.setAttribute('aria-valuetext', `${clock(at)}, ${score}`)
  list.scrollTop = 0
}

function label() {
  const state = timer ? 'pause' : Number(slider.value) === FULL_TIME ? 'replay' : 'play'
  play.className = state
  play.setAttribute('aria-label', text[state])
  play.title = text[state]
}

function stop() {
  clearTimeout(timer)
  timer = undefined
  label()
}

function next() {
  const at = Number(slider.value) + 1
  show(at)
  if (at === FULL_TIME) return stop()
  const kinds = events.filter((event) => Number(event.dataset.at) === at).map((event) => event.classList[1])
  const wait = kinds.length ? Math.max(...kinds.map((kind) => READ_MS[kind] ?? 1300)) : TICK_MS
  timer = setTimeout(next, wait)
}

function start() {
  if (Number(slider.value) === FULL_TIME) show(0)
  timer = setTimeout(next, TICK_MS)
  label()
}

controls.hidden = false
play.addEventListener('click', () => (timer ? stop() : start()))
slider.addEventListener('input', () => {
  stop()
  show(Number(slider.value))
  label()
})

if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
  show(FULL_TIME)
  label()
} else {
  start()
}
