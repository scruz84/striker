# Proposal

## Why

A country is only a strip of tabs on the Leagues page with links to its groups. Nothing tells a
manager how a country's football is going: who leads its top flight, who its best players are this
season, how its national team is doing or who won its league before. And a 211-country world makes
a tab strip hard to use. Everything needed is already stored: standings, player match stats, season
awards, final tables, transfers and national-team fixtures.

## What Changes

- **Country index** at `/leagues`: every active country, grouped by game region (Europe, Africa,
  Asia, Americas) with a name search, each linking to its country page. It replaces the tabs.
- **Country page** `/country/:code`:
  - header: flag, name, region, current season and counts (divisions, clubs, human-managed clubs,
    players);
  - top-flight standings (one tab per tier-1 group) and its team of the week / season;
  - players of the year in the country's leagues (all divisions): goals, rating and MVP score;
  - best national players by this season's league performance, wherever they play;
  - national team: link, next match, last 5 results, World Cup appearances, titles and best finish,
    most caps;
  - history: recent tier-1 champions, most titles, recent Golden Boots and Players of the Season;
  - market: recent transfers involving the country's clubs and its record signing;
  - human-managed clubs (club, division, position; never the user's name);
  - the divisions, by tier.
- **Links to the country page**: the flag in the team page header (a national team's too), the
  birth-country flag on a player's profile and a flag and breadcrumb on the division page.
- New endpoints `GET /v1/countries/:code`, `/leaders?category=goals|rating|mvp`, `/nationals` and
  `/transfers`. `DivisionDetails` gains `country`.

Out of scope:
- Any cup data (domestic cup, regional cup entrants, cup titles): a later iteration.
- Manager names: a club's owner is never named (only private groups show user names).
- Past seasons on the country page: it always shows the country's current season.

No open question for the owner.
