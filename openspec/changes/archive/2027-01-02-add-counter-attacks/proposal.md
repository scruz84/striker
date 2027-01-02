# Proposal

## Why

A side that holds 73% of the midfield gets 10.1 chances per 90 minutes and its opponent still gets
6.7, more than the 6.3 of an even match: dominance raises the number of chances for both sides and
the share is softened to 60-40. Managers read that as a bug. Simply giving the midfield more weight
breaks the game in two ways: 3-5-2 becomes the best shape for three squads out of four, and a side
built on a great defense and good strikers stops being able to win.

## What Changes

- **Counter-attacks**: 8% of the chances missed in open play give the defending side a chance in the
  same minute, against 70% of the back line (the goalkeeper counts in full).
- **The midfield decides more of who gets each chance**: 63% at 73-27 (60% before), up to 71%.
- **Dominance adds fewer chances**: up to 3 points per minute instead of 10.
- **Base chance rate 13%** instead of 14%, so counter-attacks do not raise the goals per match.
- The expected-goals projection behind the CPU's formation choice and the lineup rating counts
  counter-attacks.
- Events carry whether the chance was a counter-attack (`counter_attack`, migration
  `init133_event_counter_attack.sql`), and the chronicle narrates them with their own lines.
- The Help page explains counter-attacks and the new figures. In Spanish, a Speedster's breakaway is
  now an "escapada", so it is not mistaken for a counter-attack.

## Measured effect

Full matches on neutral ground (5,000 per case, added time included), 4-4-2 on both sides unless
stated otherwise:

| | Before | After |
|---|---|---|
| Chances at 50-50 | 6.6 - 6.7 | 6.5 - 6.5 |
| Chances at 60-40 | 8.4 - 6.9 | 7.5 - 6.1 |
| Chances at 73-27 | 10.6 - 7.0 | 8.8 - 5.6 |
| Goals per match at 50-50 | 3.1 | 3.1 |
| Goals per match at 73-27 | 4.2 | 3.5 |
| 5-3-2 (Defense 70, attack 60, midfield 40) wins against a 3-5-2 (midfield 65, rest 50) | 42% | 40% |

## Decisions

- Counter-attacks and the steeper share belong together. Counter-attacks alone make 5-3-2 the best
  projected shape for over half the squads; the steeper share alone does the same for 3-5-2. The
  constants were picked among 288 combinations as the one that best keeps "Formation balance" and
  "Squad fit" while lowering the dominated side's chances.
- The rate is the same for every side and mentality. It already favours whoever defends well and is
  attacked a lot, because it is a share of the rival's misses.
- A missed set piece starts no counter-attack, and neither does a missed counter-attack.

## Out of scope

- A counter-attacking style or mentality that the manager picks.
- A separate counter-attack figure in the match summary: they count as chances.
