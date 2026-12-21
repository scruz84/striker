-- Club identity (openspec/specs/club-identity): the crest an owner designed, as
-- {"shape", "pattern", "primary", "secondary"} keys validated by common.ValidateCrest. NULL is the
-- automatic crest every club starts with (a shield whose colour comes from the club's id).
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
