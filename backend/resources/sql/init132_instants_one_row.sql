-- The three instants tables keep one row per fixture instead of one per minute (about 96): the
-- match's instants as one JSON array, the exact JSON of []common.MatchInstant (see
-- common/matchinstants.go). Every read already took the whole match, and Postgres only compresses
-- values over about 2 kB, so a minute's row was stored uncompressed: the 2790 league matches of a
-- season of one country go from 361 MB to 37 MB.
--
-- Converting copies each table into a new one and drops the old one, which gives its space back to the
-- disk with no compaction. It takes about 5 s per 400 MB of instants on a fast disk, needs free disk for the
-- smaller copy, and is all or nothing. Meanwhile matches cannot be saved, and an engine or API of an older
-- version cannot use the converted tables: stop them before upgrading.
--
-- The fixtures' tables are locked first, in the order a match being saved takes them, so a save in
-- progress finishes instead of deadlocking. The JSON is concatenated, not parsed: a malformed old
-- value can only cost its own match's detail.
--
-- Re-runnable: a table is converted only while it still has its minute column. EnsureSchema holds its
-- advisory lock while it runs, so two replicas starting together never convert a table twice.

DO $$
DECLARE
    t record;
BEGIN
    FOR t IN SELECT * FROM (VALUES ('match_instants', 'match_id', 'matches'),
                                   ('cup_tie_instants', 'tie_id', 'cup_ties'),
                                   ('friendly_instants', 'match_id', 'friendly_matches')) AS v(tbl, id_col, fixtures) LOOP
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                       WHERE table_schema = current_schema() AND table_name = t.tbl AND column_name = 'minute') THEN
            CONTINUE;
        END IF;
        EXECUTE format('LOCK TABLE %I IN SHARE ROW EXCLUSIVE MODE', t.fixtures);
        EXECUTE format('LOCK TABLE %I IN SHARE ROW EXCLUSIVE MODE', t.tbl);
        EXECUTE format('CREATE TABLE %I (%I bigint NOT NULL, instants text NOT NULL)', t.tbl || '_new', t.id_col);
        EXECUTE format($q$
            INSERT INTO %1$I
            SELECT %2$I, '[' || string_agg(
                '{"minute":' || minute || ',"addedMinute":' || added_minute ||
                ',"homeGoals":' || COALESCE(home_goals, 0) || ',"awayGoals":' || COALESCE(away_goals, 0) ||
                ',"homeQua":' || COALESCE(NULLIF(home_qua, ''), 'null') || ',"awayQua":' || COALESCE(NULLIF(away_qua, ''), 'null') ||
                ',"midfieldDiff":' || COALESCE(midfield_diff::real, 0) ||
                ',"homeAttackRightDiff":' || COALESCE(homeattack_right_diff::real, 0) ||
                ',"homeAttackLeftDiff":' || COALESCE(homeattack_left_diff::real, 0) ||
                ',"homeAttackCenterDiff":' || COALESCE(homeattack_center_diff::real, 0) ||
                ',"awayAttackRightDiff":' || COALESCE(awayattack_right_diff::real, 0) ||
                ',"awayAttackLeftDiff":' || COALESCE(awayattack_left_diff::real, 0) ||
                ',"awayAttackCenterDiff":' || COALESCE(awayattack_center_diff::real, 0) ||
                COALESCE(',"playerContributions":' || NULLIF(player_contributions, ''), '') || '}',
                ',' ORDER BY minute, added_minute) || ']'
            FROM %3$I GROUP BY %2$I$q$, t.tbl || '_new', t.id_col, t.tbl);
        EXECUTE format('DROP TABLE %I', t.tbl);
        EXECUTE format('ALTER TABLE %I RENAME TO %I', t.tbl || '_new', t.tbl);
        EXECUTE format('ALTER TABLE %1$I ADD CONSTRAINT %2$I PRIMARY KEY (%3$I), ADD CONSTRAINT %4$I FOREIGN KEY (%3$I) REFERENCES %5$I (%3$I)',
                       t.tbl, t.tbl || '_pkey', t.id_col, t.tbl || '_' || t.id_col || '_fkey', t.fixtures);
        EXECUTE format('ANALYZE %I', t.tbl);
    END LOOP;
END $$;
