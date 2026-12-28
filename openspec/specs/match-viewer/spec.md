# match-viewer Specification

## Purpose

The single match page that presents any match (league match, cup tie or friendly, World Cup
fixtures included) before kickoff, live and after full time. The goal is that every competition
shows a viewer the same information in the same layout.

## Requirements

### Requirement: One viewer for every competition
League matches (`/match/:id`), cup ties (`/cup/ties/:id`, which includes international-cup and World Cup knockout ties) and friendlies (`/friendlies/:id`, which includes national-team and World Cup group matches) SHALL all render through the same match viewer. The viewer MUST show the same sections in the same order for every competition. A section may be hidden only when the match has no data for it.

#### Scenario: Cup tie looks like a league match
- **WHEN** a user opens a played cup tie
- **THEN** they see the scoreboard, then the Crónica / Notas / Tácticas tabs, then the head-to-head card, exactly as for a played league match

#### Scenario: Existing links keep working
- **WHEN** a notification, cup bracket, team page or World Cup page links to `/match/:id`, `/cup/ties/:id` or `/friendlies/:id`
- **THEN** the link opens the shared viewer for that match

### Requirement: Viewer phases
The viewer SHALL show one of three views:
- **Scheduled**, before kickoff: the scoreboard marked as scheduled, plus the lineup section and, for a participating owner before the lineup lock, the opponent preview (see opponent-preview).
- **Live**, from kickoff until the live replay reports completion: the live scoreboard, lineups pitch, chronicle, zone duel, minute-by-minute ratings and head-to-head card.
- **Finished**: the scoreboard and the three tabs.

#### Scenario: Opening a match during its broadcast
- **WHEN** a viewer opens a friendly 20 minutes after kickoff while its replay is still running
- **THEN** the live view is shown, caught up to minute 20, and it switches to the finished view only when the replay completes

#### Scenario: Played flag set before kickoff
- **WHEN** a match is already marked played 10 minutes before its advertised kickoff
- **THEN** the viewer still shows the scheduled view until kickoff

#### Scenario: Participant before kickoff
- **WHEN** a participating owner opens his upcoming league match before the lineup lock
- **THEN** the scheduled view shows his lineup editor and the opponent preview

### Requirement: Live events shown in full
In the live view, the viewer SHALL show every broadcast event as it happens, injuries and red cards included, for every competition, so an injury replacement is never shown without the injury that caused it. Live per-player ratings are computed from those same events. The finished view shows every event and the stored ratings.

#### Scenario: Injury replacement in a live league match
- **WHEN** a player is injured in minute 30 of a league match whose replay is at minute 45, and a bench player comes on for him
- **THEN** the live chronicle lists the injury and then the substitution

#### Scenario: Red card in a live cup tie
- **WHEN** a player is sent off in minute 30 of a cup tie whose replay is at minute 45
- **THEN** the live chronicle lists the red card, and his live rating at minute 45 includes the −1.5 for it

### Requirement: Scoreboard subtitle
The scoreboard subtitle SHALL read `<competition label> · <kickoff date and time> · <weather emoji>`. Any part that is unknown is left out. The labels are:
- League match: "<division name> · Jornada N de T" (just "Jornada N" while the division details are still loading).
- Cup tie: "<cup name> · <round name>".
- World Cup group match: "Mundial · Grupo X · Jornada N".
- Any other friendly: "Amistoso".

#### Scenario: Cup quarter-final in the rain
- **WHEN** a played quarter-final of "Copa del Rey" had rain
- **THEN** the subtitle reads "Copa del Rey · Cuartos de final · 21/10/2026 20:00 · 🌧️"

#### Scenario: Old friendly without stored weather
- **WHEN** a friendly played before this change is opened
- **THEN** the subtitle reads "Amistoso · <date>" with no weather emoji

#### Scenario: World Cup group fixture
- **WHEN** the second-matchday match of World Cup group B is opened
- **THEN** the subtitle reads "Mundial · Grupo B · Jornada 2 · <date>"

#### Scenario: Live league match names its division
- **WHEN** a viewer opens a live matchday-7 match of division "Segunda.2", which has 20 teams (38 matchdays), on a sunny day
- **THEN** the subtitle reads "Segunda.2 · Jornada 7 de 38 · <date> · ☀️", the same in the scheduled, live and finished views

### Requirement: Venue and report flavor
The viewer SHALL show the home team's stadium name and the stadium-entry banner whenever the home team has a stadium. For any competition where weather, attendance and referees are stored, the chronicle MUST open with those lines, both live and after full time.

#### Scenario: Friendly at a club stadium
- **WHEN** a club friendly is played at the home club's stadium "Estadio Norte" in front of 8,412 people
- **THEN** the scoreboard shows "Estadio Norte"
- **AND** the chronicle mentions the crowd of 8,412, the weather and the three referees

#### Scenario: National team without a stadium
- **WHEN** the home side has no stadium
- **THEN** no stadium caption and no stadium-entry banner are shown

### Requirement: Live scorers
The live scoreboard SHALL list each side's goalscorers so far for every competition, with the same penalty and free-kick marks the finished scoreboard uses.

#### Scenario: Goal in a live cup tie
- **WHEN** the home side scores a penalty in minute 12 of a cup tie being broadcast
- **THEN** the live scoreboard lists the scorer with "12'" and the penalty mark under the home side

### Requirement: Zone duel shows share and strength
Each cell of the zone duel SHALL show, for each side, its share of that duel as a whole percentage and, beneath it, that side's raw strength rounded to the nearest whole number. Tapping or hovering a cell MUST show the matchup caption and both raw values to one decimal.

#### Scenario: Central defensive duel
- **WHEN** the home side's central defense plus goalkeeper totals 42.6 and the away side's central attack totals 28.4
- **THEN** the home half shows "60%" in bold above "43", and the away half shows "40%" above "28"
- **AND** the tooltip reads "vs ataque central del rival: 42.6 - 28.4"

#### Scenario: Both sides at zero
- **WHEN** both raw values of a duel are 0
- **THEN** each half shows "50%" above "0"

#### Scenario: Narrow phone
- **WHEN** the viewer is 360 px wide
- **THEN** every percentage and strength figure fits inside its half-cell with no horizontal scroll and no text smaller than 12 px

### Requirement: Goalkeeper counted live
In the zone duel's defense and attack columns, the viewer SHALL add each side's starting goalkeeper's GoalKeeper skill to that side's defensive value, both live and after full time. The same minute of the same match MUST show the same figures in either view.

#### Scenario: Full time reached
- **WHEN** a live match reaches minute 90 and the page switches to the finished view
- **THEN** the zone duel at minute 90 shows the same percentages and strengths it showed live

### Requirement: Zone duel availability
The finished view's Tácticas tab SHALL include the minute-scrubbable zone duel for any match, of any competition, that has stored per-minute instants. A match without stored instants MUST show only the lineups pitch in that tab.

#### Scenario: Cup tie played after this change
- **WHEN** a cup tie simulated after this change is opened after full time
- **THEN** its Tácticas tab shows the zone duel with a slider from minute 0 to the final minute

#### Scenario: Cup tie played before this change
- **WHEN** a cup tie simulated before this change is opened
- **THEN** its Tácticas tab shows only the lineups pitch

### Requirement: Lineup section visibility
The lineup editor SHALL be shown only to a logged-in owner whose own team plays the match, and only in the scheduled view. Once the lineup lock window starts, that owner sees the "lineup locked" notice instead. Nobody else sees either, and neither is shown in the live or finished view.

#### Scenario: Non-participant opens a friendly
- **WHEN** an owner whose team is not playing opens an upcoming friendly
- **THEN** no lineup editor and no locked notice are shown

#### Scenario: Participant during the live match
- **WHEN** a participating owner opens their cup tie after kickoff
- **THEN** the live view is shown with no lineup editor and no locked notice

### Requirement: Cup-only extras
For a cup tie that was level after 90 minutes, the viewer SHALL show a penalty-shootout line under the scoreboard naming the winner. For a bye, the viewer MUST show the bye card with the team that went through, in place of the scoreboard and tabs.

#### Scenario: Tie decided on penalties
- **WHEN** a cup tie ends 1-1 and the away side wins the shootout
- **THEN** the finished view shows "1 - 1" and, beneath it, the line naming the away side as the shootout winner

#### Scenario: Bye
- **WHEN** a user opens a tie with only one team
- **THEN** the bye card names that team, and no scoreboard or tabs are shown

### Requirement: Ratings list everyone who featured
The ratings view SHALL list, per team, every player who has a rating for the match: starters in lineup order, then substitutes in order of the minute they came on. Each row MUST show the player's position, his minutes (with "↑ N'" for a player who came on and "↓ N'" for one who went off or was sent off), his mean zone contribution against the rival's (for example "58 vs 45"), and the rating.

#### Scenario: Starter replaced at 60
- **WHEN** a finished match had the home left winger replaced in minute 60
- **THEN** the home list shows the winger with "↓ 60'" and his own rating, and the substitute after the starters with "↑ 60'" and his own rating

#### Scenario: Unrated substitute
- **WHEN** a substitute came on in minute 85
- **THEN** his row shows "↑ 85'", his contribution and "s.c." in place of the rating chip

#### Scenario: Match simulated before stored ratings
- **WHEN** the match has no stored contributions
- **THEN** the rows show position, minutes and rating, and no contribution figure

### Requirement: Rating breakdown on demand
Tapping or hovering a rating SHALL show its breakdown: base 6.0, zone component, goals, cards, injury and result, each to one decimal, with the components that are 0 left out.

#### Scenario: Scorer in a win
- **WHEN** a viewer taps the 9.6 of a striker who scored twice in a win with a zone component of +0.5
- **THEN** the breakdown reads "Base 6.0 · Zona +0.5 · Goles +2.8 · Resultado +0.3"

### Requirement: Ratings by minute
Ratings shown live or at a minute picked on the scrubber SHALL use the rating formula with only the contributions, events and score up to that minute, and minutes counted up to that minute. At the match's final minute, the finished view MUST show the stored ratings.

#### Scenario: Scrubbing back to half-time
- **WHEN** a viewer scrubs a finished 2-1 home win back to minute 45, when it was 0-1
- **THEN** each home player's result component is negative, scaled by his minutes so far, and only events up to minute 45 count

#### Scenario: Back to full time
- **WHEN** the viewer moves the scrubber back to the final minute
- **THEN** every rating equals the stored rating shown in the breakdown

### Requirement: Mentality in the lineups
From kickoff on, the lineups pitch of the live and finished views SHALL show each side's mentality at kickoff (Defensive, Balanced or Attacking) in the viewer's language. Before kickoff only a participating owner sees his own side's mentality, in his lineup editor.

#### Scenario: Finished match
- **WHEN** a viewer opens a finished league match in which the home side played Attacking
- **THEN** the lineups pitch labels the home side "Attacking" ("Ofensiva" in Spanish)

#### Scenario: Before kickoff
- **WHEN** a manager opens an upcoming match of two other clubs
- **THEN** no mentality is shown for either side

### Requirement: Mentality change in the chronicle
The live chronicle and the finished report SHALL list every `MENTALITY_CHANGE` event at its minute, naming the team and its new mentality in the viewer's language. During the live view it MUST appear only once the replay reaches its minute.

#### Scenario: Live replay
- **WHEN** a viewer watches a match whose away side switches to Attacking in minute 70
- **THEN** at minute 70 the chronicle shows that the away side moves to an attacking approach

#### Scenario: Before the minute
- **WHEN** the replay is at minute 50
- **THEN** that minute-70 change is not shown

### Requirement: Captain's armband
From kickoff on, the lineups pitch and the ratings list of the live and finished views SHALL mark each side's captain with a "C" armband. Named set-piece takers MUST NOT be shown to other managers.

#### Scenario: Finished match
- **WHEN** a viewer opens a finished match in which the home captain started
- **THEN** his chip on the lineups pitch shows a "C" armband

#### Scenario: No captain
- **WHEN** a side played without a named captain
- **THEN** no armband is shown for it

### Requirement: Minute labels with added time
Every minute the viewer shows (the live clock, goal list, chronicle, events report and scrubber labels) SHALL read `N'` for a regulation minute and `45+N'` or `90+N'` for an added minute, in every competition and in both the live and finished views.

#### Scenario: Goal in first-half added time
- **WHEN** a goal is scored at 45+2
- **THEN** the scoreboard's goal list reads `45+2'` next to the scorer, with `(pen.)` or `(f.k.)` after it for a set piece

#### Scenario: Live clock in added time
- **WHEN** the replay is at the third second-half added minute
- **THEN** the live clock reads `90+3'`

#### Scenario: Old match
- **WHEN** a match played before this change is opened
- **THEN** every minute reads as before, with no added-time label

### Requirement: Added-time board in the chronicle
The live chronicle and the finished report SHALL list every `ADDED_TIME` event at minute 45 or 90 as the fourth official's board ("+N minutes" / "+N minutos" in the viewer's language). During the live view it MUST appear only once the replay reaches that minute.

#### Scenario: Board shown at minute 90
- **WHEN** a viewer watches a match whose second half gets 5 added minutes
- **THEN** at minute 90 the chronicle shows "+5 minutes", after any other event of minute 90

#### Scenario: Before minute 90
- **WHEN** the replay is at minute 88
- **THEN** the second-half board is not shown, so the viewer cannot yet tell how long the match will last

### Requirement: Half-time line in the chronicle
The live chronicle and the finished report SHALL show one half-time line after the last first-half event (first-half added time included), with the score at the break: a goalless, level, home-leads or away-leads line, 3 or more per case. Live, it MUST appear only once the broadcast is in the break or past minute 45. A match abandoned in the first half has none.

#### Scenario: Finished match
- **WHEN** a viewer opens a finished match that was 1-0 at half time
- **THEN** a home-leads half-time line with "1-0" sits between the last first-half event and the first second-half event

#### Scenario: Live before the break
- **WHEN** the replay is at 45+1 and the half is not over
- **THEN** no half-time line is shown

#### Scenario: Live during the break
- **WHEN** the broadcast is paused for half time
- **THEN** the half-time line is shown with the score at the break

#### Scenario: Abandoned early
- **WHEN** a match was abandoned in minute 30
- **THEN** the chronicle has no half-time line

### Requirement: Scrubbers cover added minutes
The minute scrubbers of the zone duel and the ratings by minute SHALL have one step per simulated minute, added minutes included, in match order. The last step is the final minute, so the finished view's last step shows the stored ratings.

#### Scenario: Scrubbing into first-half added time
- **WHEN** a finished match has 2 first-half added minutes and the viewer steps forward from 45
- **THEN** the next steps are 45+1, 45+2, then 46

#### Scenario: Final minute
- **WHEN** a finished match has 4 second-half added minutes
- **THEN** the scrubber's last step is labelled `90+4'` and shows the stored ratings

### Requirement: Live broadcast survives an engine restart
A match's live replay SHALL keep running when the engine that broadcasts it restarts, crashes or is redeployed mid-match. Each replay MUST hold a lease on its channel while it runs; once a channel inside its broadcast window has neither completed nor a lease holder, the engine SHALL resume its replay from the stored result within a couple of minutes, catching up at once on the minutes already due and keeping the normal pace afterwards, without sending any message twice or resending the lineups. The final score MUST NOT be revealed before the replay reaches it: a viewer whose channel is silent, or has no history yet, inside the broadcast window keeps the live view and waits. Closing a channel with its final score is a last resort for a replay that cannot be rebuilt, after 18 silent minutes. Once a replay completes, its channel history MUST keep only the final message, so finished matchdays don't hold Redis memory.

#### Scenario: Engine restarted during the first half
- **WHEN** the engine restarts at minute 12 of a matchday and a viewer is watching one of its matches
- **THEN** every match of the matchday resumes its broadcast within about two minutes, the viewer receives the missed minutes in one burst and keeps watching live, and the final result is shown only at the final whistle

#### Scenario: Redis out of memory during a matchday
- **WHEN** Redis refuses writes for lack of memory while a matchday is being broadcast (its live messages still reach connected viewers, but nothing is recorded)
- **THEN** no match is closed with its final score before its replay reaches the final whistle

#### Scenario: Redis loses its data mid-match
- **WHEN** Redis restarts without its data while a viewer is connected
- **THEN** the replay's later messages still reach that viewer: message sequence numbers never go back, so none is mistaken for one already delivered

#### Scenario: Reopening a match whose live history was lost
- **WHEN** a viewer opens a played match 30 minutes after kickoff and its live history is empty
- **THEN** the viewer stays on the live view and is caught up as soon as the replay is resumed, instead of being shown the final result

### Requirement: Landscape pitch on wide screens
From 600px up, the head-to-head pitch SHALL lie on its side, home's goal on the left and away's on the right, with the home team's name and mentality above its half and the away team's above its own. Below 600px it SHALL stay portrait, away on top. Both layouts place every player of both formations inside the pitch without overlapping neighbours.

#### Scenario: Tablet
- **WHEN** the viewer is 768px wide and opens the tactics tab
- **THEN** the pitch is wider than tall, the home goalkeeper is on its left edge and the away goalkeeper on its right edge

#### Scenario: Phone
- **WHEN** the viewer is 390px wide
- **THEN** the pitch is the portrait one, with the away team's name above it and the home team's below

### Requirement: Compact desktop cards
From 900px up, the match page SHALL use compact cards: a one-row scoreboard whose venue and competition share one caption line, zone-duel cells with the share and the strength on one line (the explanation behind an info icon), the box-score in two columns, and one-line rating rows. A finished match's chronicle SHALL show the box-score in a column beside the narration. Below 900px the phone layout is unchanged.

#### Scenario: Scoreboard caption
- **WHEN** the viewer is 1200px wide
- **THEN** the venue and the competition share one caption line under the score

#### Scenario: Phone
- **WHEN** the viewer is 390px wide
- **THEN** the scoreboard, the zone duel and the ratings keep their phone layout

### Requirement: Two-column live layout
From 1400px up, a live match SHALL be laid out in two columns - the pitch and the zone duel on the left, kept in view while the page scrolls, and the report on the right - with a single minute slider above the pitch that scrubs the pitch, the zone duel and the ratings together. Below 1400px the cards stack in one column, the zone duel keeping its own slider.

#### Scenario: One slider
- **WHEN** the viewer is 1500px wide and watches a live match
- **THEN** a single minute slider sits above the pitch and the zone duel has none of its own

#### Scenario: Narrower window
- **WHEN** the viewer is 1200px wide and watches a live match
- **THEN** the cards stack in one column and the zone duel keeps its own slider

### Requirement: Ratings on the live pitch
While a match is live, the pitch chip of every player who has a rating SHALL show it at the minute the scrubber is on, as a finished match's tactics tab does, on every screen size. A player without a rating (under the minimum minutes) keeps his shirt number.

#### Scenario: Scrubbing back
- **WHEN** the viewer drags the slider from the current minute back to minute 30
- **THEN** each chip shows the rating its player had at minute 30

#### Scenario: Unrated substitute
- **WHEN** a player has been on the pitch for less than the minimum minutes
- **THEN** his chip shows his shirt number, not a rating

### Requirement: Match summary figures
The match summary SHALL compare both sides' midfield dominance, chances, shots on target, yellow cards, red cards and injuries, live and finished, in every competition. Shots on target MUST be goals plus saved misses. Midfield dominance MUST be each side's share of the central midfield strength averaged over the simulated minutes, as whole percentages adding up to 100. A figure whose data was not stored MUST be left out.

#### Scenario: Woodwork is not on target
- **WHEN** a side scores once, has one shot saved and hits the post once
- **THEN** it shows 3 chances and 2 shots on target

#### Scenario: Even midfield
- **WHEN** one side holds 60% of the midfield in one half of the minutes and 50% in the other
- **THEN** the summary shows 55% against 45%

#### Scenario: Match without outcomes
- **WHEN** a finished match has misses with no recorded outcome
- **THEN** the summary shows no shots on target

#### Scenario: Match without minutes
- **WHEN** a match no longer keeps its simulated minutes, or none has been played yet
- **THEN** the summary shows no midfield dominance

## Code map

- Live broadcast: `engine.BroadcastMatchLive` (`broadcastPlan`, `runBroadcast`, lease renewal) in
  `backend/engine/livematch.go`, resumed by `engine.RecoverLiveBroadcasts` (`livematch_recovery.go`,
  every minute) from `common.LoadStoredReplay`; leases in `common/livehub.go`; served by
  `handlers.serveLiveMatch`.
- Viewer: `frontend/src/features/match/MatchViewer.tsx` (phase switch, live completion, scheduled / live /
  finished views, `lineupSection`, `previewSection` (the opponent preview, see opponent-preview) and
  `belowScoreboard` slots) and the view model
  `features/match/matchViewModel.ts` (`MatchView`, `fromWeekMatch` - its league label is prefixed with the
  division name -, `fromCupTie`, `fromFriendly`, `positionOf`, `weeksInASeason`); each adapter's `liveUrl`
  comes from `liveMatchPath` in `utils/matchSummary.ts`.
- Route adapters: `features/match/MatchDetailsPage.tsx` (league), `features/cup/CupTieDetailsPage.tsx`
  (cup tie, bye card and shootout line), `features/friendlies/FriendlyMatchPage.tsx` (friendly, national
  team and World Cup group match).
- Zone duel: `features/match/ZoneComparisonRows.tsx` (`DuelCell`), `features/match/zoneDuel.ts`
  (share, strength and tooltip formatting), `features/match/MatchMinuteZoneComparison.tsx`,
  `features/match/Lineups.tsx` (`goalkeeperRating`, the "Tácticas" tab).
- Ratings: `features/match/MatchRatingsTab.tsx` (the "Notas" tab), `features/match/MatchMinuteRatings.tsx`
  (scrubber, live and finished), `features/match/TeamRatingsColumn.tsx` (rows, "s.c.", `RatingBreakdown`),
  `utils/liveMatchRatings.ts` (`computePlayerRatings`, `startingLineup`); the formula is in the match-ratings
  spec.
- Mentality changes: `EVENT_TYPE_MENTALITY_CHANGE` narrated by `utils/matchCommentary.tsx`
  (`match.commentary.mentalityChange.*`) and listed by `features/match/MatchEventsReport.tsx`; live,
  it arrives with the other events of its minute (`engine.BroadcastMatchLive`). The orders editor
  is `features/lineup/OrdersEditor.tsx` with `useOrderDrafts.ts`, shown by `MatchLineupForm` when
  `ordersEnabled` (labels `lineup.orders.*`).
- Mentality: `features/match/MentalityLabel.tsx`, shown next to each side's name in `Lineups.tsx`
  (finished) and the live lineups of `MatchViewer.tsx`, from `Lineup.mentality` of the kickoff
  lineups; labels `match.mentality.*`. The lineup editor's selector is in
  `features/lineup/MatchLineupForm.tsx` (labels `lineup.mentality.*`).
- Captain's armband: `features/match/CaptainArmband.tsx`, shown by `MatchPitchChip` (through
  `MatchHeadToHeadPitch`, live and finished) and `TeamRatingsColumn` from `Lineup.captainId`; label
  `match.captain`. The backend drops the set-piece takers from every public lineup
  (`common.RedactLineupTakers` in `WeekMatchById`, `GetCupTieDetails`, the friendly details and
  `engine.BroadcastMatchLive`). The editor's role toggles are in
  `features/lineup/SelectedPlayerPanel.tsx` (`LINEUP_ROLES`) with the pitch badges and the summary in
  `MatchLineupForm.tsx` (labels `lineup.roles.*`).
- Subtitle: `utils/matchSubtitle.ts`; labels `match.competition.*` in `i18n/locales/{en,es}.json`.
- Backend payloads: `common.CupTieDetails` / `common.FriendlyMatch` (stadium, flavor, instants, World Cup
  group label); storage described in match-simulation's code map.
- Added time: `utils/matchMinute.ts` (`formatMatchMinute`, `matchMinuteText`, `compareMatchMinute`,
  `isAtOrBefore`, `matchTimeline`, `timelineMinute`). The scoreboard's goal list and live clock
  (`MatchScoreboard.tsx`, `ScoreboardProps.addedMinute`, `utils/matchGoals.ts`), the report rows and the
  `EVENT_TYPE_ADDED_TIME` board (`MatchEventsReport.tsx`, labels `match.addedTime.*`), and the
  scrubbers (`MatchMinuteZoneComparison` / `MatchMinuteRatings` take a `timeline` and step through it;
  `useMinuteScrub` counts steps) use them. `useLiveMatch` tracks `addedMinute` from instants and the
  "halftime" / "complete" messages. Tests: `utils/matchMinute.test.ts`,
  `features/match/MatchScoreboard.test.tsx`, `MatchEventsReport.test.tsx` (added time),
  `MatchMinuteRatings.test.tsx` (with added time), `MatchMinuteZoneComparison.test.tsx`,
  `api/useLiveMatch.test.ts`.
- Half-time line: `MatchEventsReport.tsx` (`firstHalfOver` prop, defaulting to `final`; the line goes
  before the first second-half row, from `halfTimeLine` in `utils/matchCommentary.tsx`, labels
  `match.report.halfTime.*`). `MatchViewer.tsx` passes `live.halftime || live.minute > 45` live and
  `MatchReportTab.tsx` relies on `final`; both pass the kickoff (`matchKey`) used to seed the lines.
  Tests: `MatchEventsReport.test.tsx` (commentary bookends), `MatchViewer.test.tsx` (first half over).
- Match summary figures: `MatchStatsSummary` in `features/match/MatchEventsReport.tsx`.
- Wide screens: `features/match/landscapePitch.tsx` and `layoutHeadToHeadSlotsLandscape`
  (`components/pitch/pitchLayout.ts`), the two-column live view from `TWO_COLUMN_MATCH_MIN_WIDTH`
  (`features/match/matchLayout.ts`), one slider for all in `MinuteScrubBar.tsx`, and the ratings of the
  list and the live pitch in `useMatchRatings.ts`.
