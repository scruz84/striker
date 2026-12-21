# Proposal

## Why

Every club shows the same shield with its initials, in one of 8 colours picked from its id. In a
division of 10 several clubs share a colour, and an owner has no way to make the club theirs.

## What Changes

- An owner designs the club's crest from the dashboard: 5 shapes, 5 patterns and two of 16 colours,
  with a live preview. They can change it as often as they like or go back to the automatic one.
- The crest replaces the automatic badge wherever the club appears, for every user, and its colours
  stand for the club in match figures, zone duels and the head-to-head.
- Resetting a released club clears its crest; the data export includes it.

## Decisions

- Fixed lists instead of an image upload or a free colour picker: nothing to moderate, and every
  choice stays legible on both themes.
- Free and unlimited, unlike the one-time rename: the crest is how a club looks, not how others
  find it.
- One endpoint lists the crests of the few clubs that have one, and every client reads it once.
  Adding the crest to each of the ~25 payloads that name a club would repeat it everywhere.
- CPU clubs keep the automatic crest.
