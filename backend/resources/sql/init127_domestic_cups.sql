-- National cup and division cups (openspec/changes/add-national-cup, spec domestic-cups).
--
-- * cups.league_id is set on a division cup: the cup of one league group whose tier did not fit in
--   its country's national cup. A national cup (Country set, league_id NULL) is the country's cup
--   as before; a regional cup and a playoff never set it.
-- * cup_round_kickoffs holds the kickoff each round of a national or division cup was planned for
--   when the cup was created, so the cup ends before its country's last league matchday
--   (engine.planCupRoundKickoffs). A round with no planned kickoff (every cup created before this,
--   and every regional cup) keeps the old rule: the next 17:00 local at least 12 hours ahead.
-- * cups_division_once stops a league from getting two division cups for one season.
--
-- Re-runnable, and takes no blocking lock once applied: the column and the index are only created
-- while pg_attribute / to_regclass, read without a table lock, do not list them (see init120).
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = to_regclass('cups') AND attname = 'league_id' AND NOT attisdropped
    ) THEN
        ALTER TABLE cups ADD COLUMN league_id bigint;
    END IF;
    IF to_regclass('cups_division_once') IS NULL THEN
        CREATE UNIQUE INDEX cups_division_once ON cups (league_id, season) WHERE league_id IS NOT NULL;
    END IF;
END
$$;

CREATE TABLE IF NOT EXISTS cup_round_kickoffs
(
    cup_id  bigint      NOT NULL REFERENCES cups (cup_id) ON DELETE CASCADE,
    round   int         NOT NULL,
    kickoff timestamptz NOT NULL,
    PRIMARY KEY (cup_id, round)
);
