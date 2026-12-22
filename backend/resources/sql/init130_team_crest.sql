-- Club identity (openspec/specs/club-identity): the club's crest, as
-- {"shape", "pattern", "primary", "secondary"} keys validated by common.ValidateCrest. NULL is the
-- basic crest (a shield whose colour comes from the club's id). Clubs are born with a random one
-- (common.RandomCrest) and common.BackfillCrests gives one to the CPU clubs that have none.
--
-- Re-runnable, and takes no blocking lock once applied: ALTER TABLE takes an ACCESS EXCLUSIVE lock on
-- teams even when the column exists (see init120), so it only runs while pg_attribute does not list it.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = to_regclass('teams') AND attname = 'crest' AND NOT attisdropped
    ) THEN
        ALTER TABLE teams ADD COLUMN crest jsonb;
    END IF;
END
$$;
