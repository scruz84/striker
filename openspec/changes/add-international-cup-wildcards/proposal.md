# Proposal

## Why

A regional cup edition has 2 teams per country, so 2c teams for c countries. The draw trimmed the
field down to the power of two below it, which gave 2P − N byes in round 1: with 5 countries 6 of
10 teams went through without playing, with 9 countries 14 of 18 (round 1 was a single tie).
Filling the field up to the next power of two instead makes every team play from round 1.

## What Changes

- **Wildcards.** When the champions and runners-up are not a power of two, the engine adds
  wildcards up to the next power of two: teams that finished 3rd or lower in the latest tier-1
  season of the fresh countries (the league the champion came from). They are ranked by final
  position first (every 3rd place before any 4th), then current league points, ties at random.
- **Not enough candidates**: it adds all it has and the draw still gives the byes that remain.
- **Draw.** Round 1 pairs each team, best final position first, with the weakest team left of
  another country (champion vs runner-up when there are no wildcards, so fields without
  wildcards draw as before). Byes, when any remain, go to the best positions first.
- **Entries** record the wildcard's final position (3 or more) and its country's champion season,
  so freshness is unchanged. No schema change: `final_position` is already a `smallint`.
- Texts: the empty state and the FAQ answer explain wildcards.

The number of rounds does not change (ceil(log2 N) before and after); round 1 has more ties.

## Out of scope

- The domestic cup, which has the same bye pattern in `BuildFirstRoundPairings`.
- When an edition starts, the minimum of 2 countries, prize money.
- Editions already running keep their entrants.

## Open questions for the owner

- Wildcards are not limited to a position: with 9 countries 4th places join. Say if a depth limit
  (for example 3rd place only, byes for the rest) is preferred.

## Capabilities

### Modified Capabilities
- `international-cup`: wildcards and the first-round draw.

## Impact

- Backend: `common/regionalcups.go` (`GetRegionalCupWildcardCandidates`), `engine/cups.go`
  (`regionalCupWildcards`, `startRegionalCupIfDue`), `engine/regionalcupdraw.go`,
  `engine/bracket.go` (`smallestPowerOfTwoAtLeast`).
- Frontend: locale `cup.noInternationalCup` and the international cup FAQ answer, en/es.
