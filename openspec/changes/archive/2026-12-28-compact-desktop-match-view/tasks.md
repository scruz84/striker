# Tasks

## 1. Pitch

- [x] 1.1 `layoutHeadToHeadSlotsLandscape` and the landscape `PitchField` orientation
- [x] 1.2 Team names above the landscape pitch (`landscapePitch.tsx`), used by the live view and the tactics tab

## 2. Compact cards

- [x] 2.1 One-row scoreboard and slim stadium banner from `md`
- [x] 2.2 Single-line zone-duel cells, help text behind an info icon
- [x] 2.3 Two-column box-score, one-line rating rows
- [x] 2.4 `MinuteScrubBar` shared by the zone duel, the ratings and the live pitch

## 3. Layout

- [x] 3.1 Live view: two columns from 1400px with the left column sticky and one slider above the pitch
- [x] 3.2 Finished view: chronicle with the box-score beside it; tactics tab side by side only from 1400px

## 4. Ratings on the live pitch

- [x] 4.1 `useMatchRatings` shared by the ratings list and the live pitch; rated players only

## 5. Verification

- [x] 5.1 Unit tests (layout, scoreboard, ratings map, wide window) and `vitest`, `tsc`, `oxlint`
- [x] 5.2 Screenshots with mocked data at 390, 768, 1024, 1400 and 1600px; the 390px tactics tab of a finished match is unchanged
