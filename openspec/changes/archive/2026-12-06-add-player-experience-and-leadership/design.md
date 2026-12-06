# Design

## Context

- A `Player` carries seven skills, Stamina, Form and a specialty; the engine reads fatigue-adjusted
  copies built every minute by `applyFatigue` (`engine/stamina_simulation.go`), which already
  multiplies each skill by fatigue and then applies specialty effects.
- The captain is a lineup role (`common/lineuproles.go`); `captainCancelsCard`
  (`engine/discipline_simulation.go`) cancels a team-mate's card with the flat
  `CaptainCardCancelProbability` = 0.10 while the captain is on the pitch. CPU teams name none. In the
  editor the roles are toggles on the selected player (`SelectedPlayerPanel`).
- Post-match effects (availability, skill growth, Form, notifications) wait for the live replay and are
  claimed once with `DELETE ... RETURNING` (`engine/postmatch.go`); a default result sets
  `SkipSkillGrowth`.
- `player_match_stats` stores each appearance with its competition (1 league, 2 domestic cup, 3 playoff,
  4 club international cup, 5 World Cup, 6 club friendly, 7 national-team friendly), but only since
  init123, so it cannot rebuild a veteran's past.
- `players.intelligence` is the precedent for a hidden, fixed, rolled-once player attribute.
  `RedactSkills` zeroes the skills of another club's unlisted player. The specialties change (init125)
  set the sentinel pattern: a column added with default -1, rolled by an engine job under
  `FOR UPDATE SKIP LOCKED`, read through a normalising scan.
- `RetireFreeAgentAsTrainer` receives the whole `Player` and derives the trainer's skill from his skills.
- Schema rule: a new re-runnable `initN_*.sql`, no lock once applied (guarded `ALTER`), engine jobs safe
  with several replicas.

## Goals / Non-Goals

**Goals:**
- Two stored attributes, one gained by playing (experience points), one fixed (leadership).
- One effect each, in the places the engine already has hooks, with goals per match unchanged.
- The data a later "player becomes trainer" change needs, without building it.

**Non-Goals:**
- Reading the match history to rebuild experience, trainer conversion, CPU captains, wage effects.

## Decisions

1. **Storage.** `players.leadership smallint NOT NULL DEFAULT -1` and `players.experience_xp real NOT
   NULL DEFAULT -1`, both -1 meaning "not rolled yet", added in
   `init126_player_experience_leadership.sql` inside a `DO` block that runs only while `pg_attribute`
   does not list the column (the file runs every startup; a bare `ALTER TABLE` locks `players`). Unlike
   specialties the default stays -1: a player an older binary inserts during a rolling deploy is picked
   up by the next engine start, since 0 would be a valid-looking value for neither.
2. **Experience is stored as points, shown as a level.** Points are a `real` that only increases;
   `common.ExperienceLevel(points) = round(99 x (1 - e^(-points/150)))` is computed in the scans, so the
   API carries `experience` (0-99) and never the points (`json:"-"` on the points field). Alternatives:
   store the level (loses the fractional minutes of a substitute), sum `player_match_stats` on read (a
   join over every row for each squad or market list, and it starts only at init123). The curve gives
   0, 11, 45, 63 and 86 at 0, 18, 90, 150 and 300 points, so about five seasons of league football make
   a veteran of 45 and ten make 69.
3. **Weights** are constants in `common/experience.go` keyed by the same competition numbers as the stats
   (`StatsCompetition*`): 0.25 / 1 / 1 / 1 / 1.25 (nat. friendly) / 1.5 (club international) / 2 (World
   Cup). Points = weight x min(minutes, 90) / 90.
4. **Where points are added.** In `applyPostMatchEffects`, inside the existing `!SkipSkillGrowth` branch and
   after the skill growth, `applyExperienceAfterMatch`: sum each starter's and substitute's minutes from the
   payload's `*MinutesByPosition`, look up the fixture's competition with `common.GetFixtureCompetition`
   (the stats context query, read-only), and add the points in one statement:
   `UPDATE players p SET experience_xp = p.experience_xp + v.pts FROM (VALUES ...) v(id, pts) WHERE
   p.player_id = v.id AND p.experience_xp >= 0`. The post-match claim already makes the step run once, and
   the `>= 0` guard leaves a not-yet-rolled player alone. No new job and no new claim.
5. **Starting experience.** `StartingExperiencePoints(age, rng) = max(0, 12 x (age - 17) x f)`, f uniform
   in [0.5, 1.5] (about a season of mixed matches per year). New players get it in `doCreatePlayers` and
   `InjectFreeAgents`; the backfill gives it to existing ones from their current age. Matches already in
   `player_match_stats` are NOT added to it: they are a few days old, and adding them while post-match
   effects may still be pending would count some twice.
6. **Leadership roll.** `common.RollLeadership(rng) = round((a + b + c) / 3)` with a, b and c uniform in
   [1, 99]: mean 50, standard deviation about 16.5, about 5% at 77 or more. Fixed for life: no code path
   writes the column after creation. Alternatives: uniform (too many leaders), five tiers like
   intelligence (too coarse to map onto a 0-99 trainer skill later).
7. **Backfill** `engine.BackfillPlayerExperienceLeadership`, run at engine start next to the specialties
   backfill: batches of 500 with `SELECT ... WHERE leadership = -1 ... FOR UPDATE SKIP LOCKED`, then
   `UPDATE ... SET leadership = $1, experience_xp = $2 WHERE player_id = $3 AND leadership = -1`. Replicas
   never roll a player twice; once nobody is -1 it costs one empty query. It also rolls anyone an older
   binary inserted later.
8. **Experience in the match.** `applyFatigue` multiplies each skill by fatigue and by
   `1 + ExperienceMaxBonus x experience / 99` (`ExperienceMaxBonus` = 0.05) in one `scaleSkill`, before
   `applySpecialtySkills`. One rounding keeps a rookie's skills exact. The CPU lineup planner and the slot
   values ignore it, like specialties.
9. **Leadership in the match.** `CaptainCardCancelProbability` becomes a function of the captain's leadership,
   `0.02 + 0.16 x L / 99`, read from `match.HomePlayers`/`AwayPlayers`; `captainCancelsCard` takes the
   captain's `Player`. A captain with an unrolled -1 reads as 0 (2%). The draw consumes the same random
   number as before.
10. **Visibility.** `RedactSkills` also zeroes `Leadership`; `Experience` is left alone. The client shows a
    leadership of 0 as "not visible".
11. **Client.** `SkillChipsRow` appends EXP and LID chips after Stamina and Form (LID only above 0);
    the player page's attribute panel adds two bars; the selected-player panel already shows
    `SkillChipsRow` next to the captain toggle, so leadership appears there with no new control. The
    market gets two minimum-value filters beside `SkillFilter` (client-side like the others, URL keys
    `tMinExp`, `tMinLead`, `lMinExp`, ..., `faMinLead`), applied with the other predicates.
12. **Future trainers.** `RetireFreeAgentAsTrainer` gets the whole player at the moment he becomes a
    trainer, so a later change can blend `Leadership` and `Experience` into `trainerSkillFromPlayerSkills`
    with nothing stored in advance. Nothing is changed there now.

## Risks / Trade-offs

- [Experience bonus shifts goals] → a calibration test like the specialties one (goals per match within
  0.05), the bonus capped at +5%, one constant.
- [Veterans become much better than rookies] → the bonus is at most +5% and a veteran's skills still
  fall after 30; the owner can lower the constant.
- [A rolling deploy leaves a few players unrolled for a while] → they read as experience 0 and
  leadership 0 and are rolled at the next engine start.
- [Experience of existing players is guessed from age] → stated in the Help; real history accrues from
  the first match after the deploy.
- [A player who plays before being rolled loses that match's points] → the rolled value comes from age
  and is a rough estimate anyway; the backfill runs before the schedulers start.
- [Leadership hidden on rivals' players makes a rival captain's effect invisible] → intended, like skills.

## Migration Plan

1. Deploy the binary; `EnsureSchema` applies `init126_player_experience_leadership.sql` (both columns at
   -1 for every existing player).
2. The first engine start runs the backfill: leadership and starting experience for every player.
3. Rollback: stop reading the columns (an older binary ignores them); the data is harmless.

## Open Questions

- None that change the specs. The constants (weights, 150, 12, +5%, the captain's 2% / 16%) are starting
  values for the calibration test and the owner to tune.
