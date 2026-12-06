-- Player experience and leadership (openspec/specs/player-experience, player-leadership).
--
-- leadership is a figure from 1 to 99 rolled once when a player is created and never changed after
-- (common.RollLeadership). experience_xp is the player's experience points: they only ever rise, as he
-- plays (engine.applyExperienceAfterMatch), and the 0-99 level the API shows is worked out from them
-- (common.ExperienceLevel); the points themselves are never sent to a client.
--
-- -1 in either column means "not rolled yet": every player that exists when this file first runs gets
-- it, and engine.BackfillPlayerExperienceLeadership gives each one his leadership and his starting
-- points exactly once (SELECT ... WHERE leadership = -1 under FOR UPDATE SKIP LOCKED, so several engine
-- replicas never roll a player twice). The default stays -1: a player inserted by an older binary during
-- a rolling deploy is simply rolled by the next engine start. common.Player never exposes -1: the scans
-- map it to 0.
--
-- Re-runnable, and takes no blocking lock once applied: this file runs again on every startup and
-- ALTER TABLE takes an ACCESS EXCLUSIVE lock on players even when the column exists (see init120), so
-- each column is only added while pg_attribute, read without a table lock, does not list it.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = to_regclass('players') AND attname = 'leadership' AND NOT attisdropped
    ) THEN
        ALTER TABLE players ADD COLUMN leadership smallint NOT NULL DEFAULT -1
            CHECK (leadership BETWEEN -1 AND 99);
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = to_regclass('players') AND attname = 'experience_xp' AND NOT attisdropped
    ) THEN
        ALTER TABLE players ADD COLUMN experience_xp real NOT NULL DEFAULT -1;
    END IF;
END
$$;
