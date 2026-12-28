# CLAUDE.md

## Commits and pull requests

Never put session ids or session links (for example a `Claude-Session:` trailer or a
`claude.ai/code/session_...` URL) in commit messages, pull request titles or bodies, comments, or
any other text pushed to GitHub.

## Game engine and the Help page

Whenever you change anything in the game engine (match simulation, zone ratings, skills, specialties,
experience, fatigue, mentality, set pieces, formations or any constant they use), update the in-app
Help page in the same change: `help.sections.*` in `frontend/src/i18n/locales/{en,es}.json`
(see `features/help/HelpPage.tsx`), including the worked examples in the `zones` section, whose
figures must match the engine. Update the Help test too if a question is added, renamed or removed.

## Public website, README and screenshots

The public page (`site/`, published on GitHub Pages) and the README describe the game and show its
screens. Whenever a change makes either of them out of date, update them in the same change, in
English and Spanish on the page:

- **Something visual** on a screen that has a screenshot (dashboard, lineup, market, player, league,
  match, or the overview, world, rules and maintenance tabs of the admin panel): retake it in
  `site/static/img/`, in both languages and both themes. The README uses the same files.
- **Features, commands or documentation** the page or the README mention: update `site/texts.mjs`
  and `README.md`.

`site/README.md` explains how to build the page and retake the screenshots. If you cannot retake
one, say so in the pull request.
