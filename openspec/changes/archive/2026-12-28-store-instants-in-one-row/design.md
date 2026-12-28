# Design

## Decision 1: JSON text in one row, same table names

`match_instants (match_id PRIMARY KEY, instants text)`, and the same for `cup_tie_instants` and
`friendly_instants`. The value is the JSON of `[]common.MatchInstant`, the same the API sends.

| Alternative | Per match | Why not |
|---|---|---|
| JSON compressed by Postgres (chosen) | 13.0 kB | |
| The same with lz4 | 13.0 kB | No gain, and not every Postgres build has it |
| JSON compressed with gzip by the application | about 9 kB | SQL could neither build it in the migration nor read it |
| `jsonb` | larger | Its binary form is larger for this shape (see `init117`), and no query looks inside |

## Decision 2: convert everything in the migration

`init132` copies each table to a new one, drops the old one and takes its name. The alternative, reading
both formats and converting little by little, keeps two readers and the large tables for a conversion
that takes seconds.

- It is one transaction: if it fails or is stopped, nothing changed.
- It locks the fixtures' table and then the instants', the order in which a match is saved, so it waits
  for a save in progress instead of deadlocking with it. Reads go on until the old table is dropped.
- The JSON is concatenated from the stored texts, not parsed: one malformed old value cannot stop the
  application from starting.
- Dropping the old table returns its space at once, so no compaction is needed.

## Decision 3: recoverable space of large values

Postgres keeps a value this large in chunks of about 2 kB in a side table, four to a page. Recoverable
space adds that table's pages minus chunks ÷ 4. After deleting 80% of the instants: 971 pages estimated
as needed, and 971 left by compacting.

Only a vacuum updates the number of chunks; analyzing does not. So a cleanup, and a compaction before
choosing tables, run a plain `VACUUM (ANALYZE)`, which blocks nobody. It also gives back whatever is free
at the end of a table, so after deleting every instant there may be nothing left to compact.
