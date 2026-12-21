-- How a missed chance ended (openspec/specs/match-simulation "Outcome of a missed chance"): 1 saved,
-- 2 off the post, 3 off target; 0 on every other event and on a chance missed before this column
-- existed, whose outcome was never decided.
--
-- Re-runnable: ADD COLUMN IF NOT EXISTS.

ALTER TABLE match_events ADD COLUMN IF NOT EXISTS shot_outcome smallint NOT NULL DEFAULT 0;
ALTER TABLE cup_tie_events ADD COLUMN IF NOT EXISTS shot_outcome smallint NOT NULL DEFAULT 0;
ALTER TABLE friendly_events ADD COLUMN IF NOT EXISTS shot_outcome smallint NOT NULL DEFAULT 0;
