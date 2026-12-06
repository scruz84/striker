# Proposal

## Why

A regional cup edition has 2 teams per country, so 2c teams for c countries. The draw trimmed the
field down to the power of two below it, which gave 2P − N byes in round 1: with 5 countries 6 of
10 teams went through without playing, with 9 countries 14 of 18 (round 1 was a single tie).
Adding each country's 3rd place fills the field up and cuts the byes.

## What Changes

- **Wildcards.** When the champions and runners-up are not a power of two, the engine adds
  wildcards towards the next power of two: the team that finished 3rd in the latest tier-1 season
  of a fresh country (the league the champion came from), one per country at most, ranked by
  current league points, ties at random. 4th place and lower never qualify.
- **Not enough 3rd places**: it adds all it has and the draw still gives the byes that remain
  (5 countries: 15 teams, 1 bye; 9 countries: 27 teams, 5 byes; 3 countries: 8 teams, no bye).
- **Draw.** Round 1 pairs each team, best final position first, with the weakest team left of
  another country (champion vs runner-up when there are no wildcards, so fields without
  wildcards draw as before). Byes, when any remain, go to the best positions first.
- **Entries** record the wildcard's final position (3) and its country's champion season, so
  freshness is unchanged. No schema change: `final_position` is already a `smallint`.
- **Entry notification.** When an edition starts, each entrant's owner gets a cup notification (qualified or wildcard, round-1 opponent or bye) linking to the edition. Four message keys, `regionalCupQualified[Bye]` and `regionalCupWildcard[Bye]`, en/es.
- Texts: the empty state, the FAQ answer and the entry criteria line explain wildcards.

The number of rounds does not change (ceil(log2 N) before and after).

## Out of scope

- The domestic cup, which has the same bye pattern in `BuildFirstRoundPairings`.
- When an edition starts, the minimum of 2 countries, prize money.
- Editions already running keep their entrants.

## Owner decisions

- Wildcards are limited to 3rd places; any gap left is closed with byes.

## Capabilities

### Modified Capabilities
- `international-cup`: wildcards and the first-round draw.

## Impact

- Backend: `common/regionalcups.go` (`GetRegionalCupWildcardCandidates`), `engine/cups.go`
  (`regionalCupWildcards`, `startRegionalCupIfDue`), `engine/regionalcupdraw.go`,
  `engine/bracket.go` (`smallestPowerOfTwoAtLeast`).
- Frontend: locale `cup.noInternationalCup` and the international cup FAQ answer, en/es.
