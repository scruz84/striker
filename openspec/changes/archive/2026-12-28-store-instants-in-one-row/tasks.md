# Tasks

- [x] 1.1 `init132_instants_one_row.sql`: convert the three instants tables; re-runnable, no blocking lock once applied
- [x] 1.2 `common/matchinstants.go`: one reader and one writer for the three kinds of fixture; remove the per-minute statements
- [x] 1.3 `common/instantarchive.go`: count matches, not rows
- [x] 1.4 `common/storage.go`: recoverable space of large values; `common/maintenancetasks.go`: vacuum after a cleanup and before choosing what to compact
- [x] 1.5 Frontend: cleanup result without records
- [x] 2.1 Tests: migration from the old tables, large values' recoverable space, compaction of bloated instants
- [x] 2.2 Convert a real simulated season and compare every minute
- [x] 3.1 Code maps, `backend/README.md`, upgrade note in `HOWTO_RUN.md`
