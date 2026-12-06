-- Player specialties (openspec/specs/player-specialties): one permanent specialty per player, or
-- none. 0 is none and 1-8 are Aerial, Dribbler, Speedster, Enforcer, Maverick, Playmaker, Ironman
-- and Set-piece specialist (common.Specialty*).
--
-- -1 means "not rolled yet": every player that exists when this file first runs gets it, and
-- engine.BackfillPlayerSpecialties turns each into a rolled 0-8 exactly once (UPDATE ... WHERE
-- specialty = -1 under FOR UPDATE SKIP LOCKED, so several engine replicas never roll a player
-- twice). The column default is then switched to 0, so a player inserted by an older binary during
-- a rolling deploy reads as "no specialty" instead of waiting for a backfill. common.Player never
-- exposes -1: the scan maps it to 0.
--
-- The four legacy trait columns (header, quick, creative, technical) stay, unread, so a rolling
-- deploy with an older binary keeps inserting; a later change drops them.
--
-- Re-runnable, and takes no blocking lock once applied: this file runs again on every startup and
-- ALTER TABLE takes an ACCESS EXCLUSIVE lock on players even when the column exists (see init120),
-- so the column is only added while pg_attribute, read without a table lock, does not list it.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = to_regclass('players') AND attname = 'specialty' AND NOT attisdropped
    ) THEN
        ALTER TABLE players ADD COLUMN specialty smallint NOT NULL DEFAULT -1
            CHECK (specialty BETWEEN -1 AND 8);
        ALTER TABLE players ALTER COLUMN specialty SET DEFAULT 0;
    END IF;
END
$$;
