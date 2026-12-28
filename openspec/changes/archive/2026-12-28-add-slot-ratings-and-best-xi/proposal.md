# Proposal

## Why

The lineup editor puts one number on every player: the plain average of his seven skills. It says
nothing about the slot he is in - a goalkeeper with Goalkeeper 58 reads 42 - so the bench can't be
compared with the pitch, and every squad looks like eleven players worth 43 to 47. Building a sensible
XI means opening the skills of 18 players one by one, before every match.

## What Changes

- **Ratings by slot.** The number on each player is what he is worth at the slot he occupies, the
  same slot value CPU clubs pick their XI by (skills weighted by the slot, plus experience and
  specialty). Picking up a starter rates the bench at his slot; any selected player shows his rating
  at every slot of the formation.
- **Best XI button.** One tap puts the best XI for the chosen formation on the pitch, without players
  who can't play. It is not saved, can be undone, and leaves formation, mentality and roles alone.

### Out of scope

- Choosing the formation for the manager: it stays his decision.
- The average skill shown in the squad list, the market and the player page.
- Any change to the match engine or to how CPU clubs pick their XI.
