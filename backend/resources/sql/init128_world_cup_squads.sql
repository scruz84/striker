-- World Cup squads (openspec/specs/world-cup "World Cup squad").
--
-- Each national team entering a World Cup names one squad of up to 23 players when the
-- tournament starts (engine.startWorldCupGroup -> common.CallUpWorldCupSquad). Every lineup the
-- side plays in that World Cup, group match or knockout tie, is picked from this squad's fit
-- players. A World Cup started before this table existed gets its squads on first use instead
-- (common.EnsureWorldCupSquad).
--
-- Every foreign key cascades: a squad has no meaning without its World Cup, its national team or
-- its player (a player who retires mid-tournament simply leaves the squad).
--
-- Re-runnable: CREATE TABLE IF NOT EXISTS.

CREATE TABLE IF NOT EXISTS world_cup_squads (
    world_cup_id bigint NOT NULL REFERENCES world_cups (world_cup_id) ON DELETE CASCADE,
    team_id      bigint NOT NULL REFERENCES teams (team_id) ON DELETE CASCADE,
    player_id    bigint NOT NULL REFERENCES players (player_id) ON DELETE CASCADE,
    PRIMARY KEY (world_cup_id, team_id, player_id)
);
