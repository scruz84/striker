# Proposal

## Why

Each country's only cup was played by its 10 tier-1 teams: the other 300 teams of a default
pyramid never played a cup. The owner wants a national cup that every division enters, from the
top down, as long as there is room, finishing before the last league matchday, and a cup of their
own for the divisions that do not fit.

## What Changes

- **Cup calendar.** When a country's season starts, its cup rounds are planned on the tier-1
  league's matchdays: a round every 3 matchdays (`NationalCupMatchdaysPerRound`), at 17:00 local,
  the last one strictly before the last league matchday. The plan is stored per round
  (`cup_round_kickoffs`); a round created too late for its plan falls back to the old rule.
- **National cup ("Cup", shown as "National Cup").** Whole tiers enter from tier 1 down while they
  fit in 2^R places (R planned rounds); tier 1 always enters. Byes go by tier, then points. In a
  tie between two tiers the lower-division side plays at home.
- **Division cups ("Division Cup").** Every league group of a tier that does not fit plays its own
  cup, in the format of the old domestic cup, on the same planned days. 2,000 × round per tie won
  and 25,000 to the champion; the title is its own chip and honours count.
- **Cup page.** A "National Cup" / "Division Cup" tab pair when the user's league plays a division
  cup; a bracket with more than 16 round-1 ties is shown round by round on desktop too, and many
  byes are summed up in one line. The team page shows a division cup status chip.

With the default pyramid (1/2/4/8/16 groups of 10, 18 daily matchdays) 6 rounds are planned:
tiers I and II (30 teams) play the national cup and tiers III-V play 28 division cups.

## Out of scope

- Admin settings for the round spacing or the division cup prizes (both are constants).
- Showing each team's tier in the national cup bracket.
- Cups already running keep their dates and entrants.

## Owner decisions (taken by default, open to change)

- One round every 3 league matchdays: with the default pyramid it leaves room for tiers I-II.
  1 or 2 would put all 310 teams in the national cup and leave no division cups.
- A division cup per league group (10 teams), not per tier.
- Lower-division side at home in a tie between tiers.
- Division cup prizes 2,000 × round and 25,000 to the champion.

## Capabilities

### New Capabilities
- `domestic-cups`: calendar, national cup entrants and draw, division cups, cup page.

### Modified Capabilities
- `match-scheduling`: domestic cup ties kick off on their planned day.
- `team-finances`: division cup prizes.
- `team-history`: division cup title and honours count.

## Impact

- Backend: `engine/domesticcups.go` (new), `engine/cups.go`, `engine/prizemoney.go`,
  `common/cups.go`, `common/matches_dates.go`, `common/enginelocks.go`, `common/seasonhistory.go`,
  `handlers/cupHandlers.go`, `service/fmservice.go`, migration `init127_domestic_cups.sql`.
- Frontend: `features/cup/CupPage.tsx`, `features/team/TeamDetailsPage.tsx`, `api/hooks.ts`,
  `api/types.ts`, `utils/ledgerDescription.ts`, en/es locales.
