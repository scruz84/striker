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
