# Proposal

## Why

Every club shows the same shield with its initials, in one of 8 colours picked from its id. In a
division of 10 several clubs share a colour, and an owner has no way to make the club theirs.

## What Changes

- An owner designs the club's crest from the dashboard: 5 shapes, 5 patterns and two of 16 colours,
  with a live preview. They can change it as often as they like or switch to the basic one.
- Every club is born with a random crest, and the CPU clubs of existing worlds get one.
- The crest replaces the basic badge wherever the club appears, for every user, and its colours
  stand for the club in match figures, zone duels and the head-to-head.
- Resetting a released club gives it a new random crest; the data export includes it.

## Decisions

- Fixed lists instead of an image upload or a free colour picker: nothing to moderate, and every
  choice stays legible on both themes.
- Free and unlimited, unlike the one-time rename: the crest is how a club looks, not how others
  find it.
- One endpoint lists the crests of every club that has one, and every client reads it once.
  Adding the crest to each of the ~25 payloads that name a club would repeat it everywhere.
- Random crests are stored rather than worked out from the club's id, so a user's existing club does not
  change under its owner, and a reset club gets a new look.
- Random colours come from a list of pairs football clubs wear; an owner may mix any two.
