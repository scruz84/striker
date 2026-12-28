# Tasks

- [x] 1.1 `common/instantarchive.go`: kinds of match in every on-demand statement, `ArchiveFinishedInstants` emptying each table, batches when it is busy
- [x] 1.2 `common/maintenancetasks.go`: `matches` of a cleanup, `percent` of a compaction
- [x] 1.3 Admin web: kinds of match, percentage, en/es strings
- [x] 2.1 Tests: each kind on its own (every match and old seasons), space given back, table busy, percentage, admin tab
- [x] 2.2 Try both in the real app with 1.8 GB of match detail
- [x] 3.1 Code maps
- [x] 3.2 Backend `go build ./... && go vet ./... && go test ./...` and frontend `npx tsc --noEmit && npx oxlint && npx vitest run`
