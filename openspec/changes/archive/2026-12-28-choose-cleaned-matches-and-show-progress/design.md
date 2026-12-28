# Design

## Emptying a table instead of deleting its rows

One transaction per instants table: lock it, flag the finished fixtures `instants_archived`, copy the
instants of every fixture not flagged to a temporary table, `TRUNCATE`, put them back. The table is locked first:
a match being saved meanwhile either has committed, and is seen and put back, or stores its instants afterwards.
Nothing is lost if it is cancelled or the disk fills up.

If something holds the table for 3 tries of 30 seconds (a backup, for example), it falls back to the batches of
200 fixtures used before; that space then needs a compaction.

The three tables do not match the 7 kinds: a World Cup has its groups in the friendlies and its knockout in the
cups. Putting back the rows that stay makes every choice work the same way.

Measured on Postgres 16: 8,000 league matches (190 MB) in 1 second.

## Percentage of a compaction

Each table weighs its size on disk. Within a table, `pg_stat_progress_cluster` gives the pages copied, counted as
90% of its work; indexes and statistics are the rest. The engine stores it once a second and the admin web
already reads the tasks every 3 seconds. Measured on a 1.6 GB table: about 7 points every 3 seconds, steadily.

No migration, `TRANSACTION_*` reason or notification is added.
