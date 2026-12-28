# Proposal

## Why

On a tablet or a desktop the match page is the phone layout stretched: the head-to-head pitch is
portrait (about 980px tall with empty margins), the zone duel and the report run the whole window's
width, and the scoreboard, the box-score and the ratings list each take a phone-sized card. A live match
needs scrolling through several screens to see the pitch, the zone duel and the report together.

## What Changes

- **Landscape pitch from 600px up.** The head-to-head pitch lies on its side (home's goal on the left,
  away's on the right), with the team names and mentality above their own goals. Phones keep the portrait
  pitch.
- **Compact cards from 900px up.** One-row scoreboard, one-line zone-duel cells with the help text behind
  an info icon, a two-column box-score, one-line rating rows, a slim stadium banner.
- **Two columns from 1400px up** (live): the pitch and the zone duel stay on the left while the report
  scrolls on the right, with a single minute slider above the pitch. A finished match's chronicle puts the
  box-score in a column beside the narration.
- **Ratings on the live pitch, on every screen size.** The pitch chips show each rated player's rating at
  the scrubbed minute, as the finished match's tactics tab already does.

### Out of scope

- Any change to what the page shows or computes; the game engine and the Help page are untouched.
