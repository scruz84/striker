# Proposal

## Why

Players differ today only by their seven skills, Stamina, Form and (since the specialties) one trait.
Two things a football manager expects are missing: a veteran who has played hundreds of matches is
not the same as a talented rookie, and some players lead a dressing room while others do not.
Experience gives age a second meaning (skills decline after 30, experience keeps a veteran useful)
and rewards playing real matches. Leadership gives the captain's armband a reason to go to one
player rather than another. Both are also the natural basis of a later change that turns retired
players into trainers ("better leader, better coach").

## What Changes

- **Two new player attributes**, both on the 0-99 scale of the skills:
  - **Leadership** is rolled once when the player is created and never changes: no drift, no
    training, no ageing. Most players sit near 50; few are born leaders.
  - **Experience** grows with the matches the player plays. Every appearance earns experience points
    in proportion to his minutes, weighted by competition: a club friendly counts least, league,
    domestic cup and playoff matches count full, a national-team friendly more, the club
    international cup more again and the World Cup most. Points turn into the 0-99 level with
    diminishing returns, so the first seasons teach most. It never goes down.
- **Effects in the match**, small and symmetric so goals per match stay put:
  - Experience: each of the seven effective skills is multiplied by 1 + 0.05 x experience / 99, so a
    veteran of 90 plays about 4.5% stronger and a rookie of 10 about 0.5%. It offsets part of the
    decline of age without hiding it.
  - Leadership: only through the captain. The chance that the on-pitch captain's calming effect
    cancels a team-mate's card goes from a flat 10% to 2% + 16% x his leadership / 99 (10% at
    leadership 50, 18% at 99).
- **Starting values.** A new player starts with experience from his age (a senior of 30 starts around
  60, an academy prospect around 10) and an existing player is given the same once, by a one-off
  backfill. Leadership is rolled for every player, existing ones included, by the same backfill.
- **Display.** Both appear on the player's page with the skills, in the squad and lineup chips, and
  leadership beside the captain button of the lineup editor's selected-player panel. Experience is public; leadership follows
  the skill rule: visible on your own players, on transfer-listed players and free agents, hidden on
  other clubs' players.
- **Market search (phase 2).** A minimum experience and a minimum leadership join the skill filters
  of the transfers, loans and free-agents tabs.
- **Help (phase 2).** The in-app Help explains both.
- **Migration** `init126_player_experience_leadership.sql` adds `players.leadership` and
  `players.experience_xp`; existing rows are marked -1 ("not rolled yet") until the backfill, the same
  way as specialties.

## Capabilities

### New Capabilities
- `player-experience`: how experience points are earned and turned into a level, the starting value,
  its effect in the match and where it is shown.
- `player-leadership`: how leadership is rolled, why it never changes, its effect through the
  captain, where it is shown and who can see it.

### Modified Capabilities
- `match-simulation`: "Captain's calming effect" now scales with the captain's leadership.

## Impact

- Backend: `common/fmstructs.go` (Player, RedactSkills), the player scans and column lists
  (`transfers.go`, `database.go`, `academy.go`, `contracts.go`, `nationalteam.go`), creation in
  `doCreatePlayers`/`InjectFreeAgents`, new `common/experience.go` and `common/leadership.go`, the
  post-match step `engine/postmatch.go`, `engine/stamina_simulation.go` (effective skills),
  `engine/discipline_simulation.go` and `common/lineuproles.go` (captain), a one-off backfill job.
- Schema: `resources/sql/init126_player_experience_leadership.sql`.
- Frontend: `api/types.ts`, `SkillChipsRow`, the player page's attributes, the selected-player panel
  of the lineup editor, the transfer filters, locales en/es and the Help entries.
- Specs: new `player-experience` and `player-leadership`; `match-simulation` modified.
- Calibration: goals per match with the experience bonus stay within 0.05 of a league without it.

## Out of scope

- Turning retired players into trainers, or changing a trainer's skill by leadership and experience
  (the data this change adds is what that needs; `RetireFreeAgentAsTrainer` already receives the
  whole player).
- Any effect of leadership beyond the captain's card calming (team spirit, comebacks, free-kick
  routines); leadership of a player who is not captain has no effect.
- Experience or leadership in wages, contract demands or market value.
- The CPU naming a captain: CPU teams keep playing without one.
- Experience points from matches played before this change, other than through the age-based start.

## Owner decisions

- **Experience weights** by competition: club friendly 0.25, league / domestic cup / promotion
  playoff 1, national-team friendly 1.25, club international cup 1.5, World Cup 2. A national-team
  friendly is both a friendly and international, so its place between the official domestic matches
  and the official international ones is a judgement call.
- **Size of the experience bonus**: up to +5% of the effective skills. A smaller bonus (+3%) is
  safer for balance, a larger one makes veterans clearly better than rookies of equal skill.
- **Leadership visibility**: hidden on other clubs' players, like skills. The alternative is public
  like experience and specialties.
- **CPU captains**: unchanged (none). Naming the most-led starter captain would make CPU sides book
  slightly fewer cards, a small balance shift.
- **Leadership curve**: bell-shaped around 50 (mean of three draws), so only about 5% of players
  have 77 or more.
