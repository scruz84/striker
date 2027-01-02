-- Whether a chance was a counter-attack (openspec/specs/match-simulation "Counter-attacks"): one that
-- came from the other side's miss in the same minute. False on every other event and on every event
-- stored before this column existed.
--
-- Re-runnable, and run again on every start: the column is looked up first, so a restart takes no
-- ACCESS EXCLUSIVE lock on a table match results are being written to (ALTER TABLE takes it even when
-- IF NOT EXISTS finds nothing to do). The constant default makes the first run a catalogue-only change.

DO $$
DECLARE
    events_table text;
BEGIN
    FOREACH events_table IN ARRAY ARRAY['match_events', 'cup_tie_events', 'friendly_events'] LOOP
        IF NOT EXISTS (SELECT 1 FROM pg_attribute
                       WHERE attrelid = events_table::regclass AND attname = 'counter_attack' AND NOT attisdropped) THEN
            EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS counter_attack boolean NOT NULL DEFAULT false', events_table);
        END IF;
    END LOOP;
END $$;
