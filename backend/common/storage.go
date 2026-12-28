package common

import (
	"context"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
)

// Storage information for the admin panel (openspec/specs/maintenance-mode "Storage information"):
// how large the database is, what takes the space, how much of it a compaction would give back and
// how fast it grows. It only reads the catalog and the statistics, so it needs no extension.

// Kinds of data a table's size is counted under.
const (
	StorageInstants      = "instants"
	StorageMatches       = "matches"
	StoragePlayers       = "players"
	StorageNotifications = "notifications"
	StorageSessions      = "sessions"
	StorageOther         = "other"
)

// StorageCategories lists every kind, in no particular order.
var StorageCategories = []string{StorageInstants, StorageMatches, StoragePlayers, StorageNotifications, StorageSessions, StorageOther}

// CompactMinRecoverableBytes is the recoverable space from which a table is worth compacting. The
// estimate's error is relatively large on small tables.
const CompactMinRecoverableBytes = 8 << 20

// neverCompacted are the small tables that the gate and the admin panel read during maintenance:
// compacting one would block them.
var neverCompacted = []string{"users", "season", "http_sessions", "maintenance_windows", "maintenance_tasks",
	"maintenance_skipped_jobs", "engine_job_runs", "storage_samples"}

func storageCategory(table string) string {
	switch {
	case strings.HasSuffix(table, "_instants"):
		return StorageInstants
	case table == "notifications":
		return StorageNotifications
	case table == "http_sessions":
		return StorageSessions
	case table == "matches", table == "cup_ties", table == "friendly_matches",
		strings.HasSuffix(table, "_events"), strings.Contains(table, "lineup"), strings.HasPrefix(table, "match_"):
		return StorageMatches
	case table == "players", strings.HasPrefix(table, "player_"):
		return StoragePlayers
	}
	return StorageOther
}

// TableStorage is one table: its size with its indexes, and the estimated space a compaction frees.
type TableStorage struct {
	Table       string
	Category    string
	Bytes       int64
	Recoverable int64
}

// GetTableStorageStmtSql returns, per table: its name, size with indexes, size of its rows' pages,
// estimated rows (-1 when never analyzed), average bytes of a row's columns, and the pages and chunks
// (-1 when never vacuumed) of the values too large to sit in their row, which Postgres keeps apart: for
// the instants, nearly everything.
const GetTableStorageStmtSql = "SELECT c.relname, pg_total_relation_size(c.oid), pg_relation_size(c.oid), c.reltuples::float8, " +
	"COALESCE((SELECT sum(s.avg_width * (1 - s.null_frac)) FROM pg_stats s WHERE s.schemaname = n.nspname AND s.tablename = c.relname), 0)::float8, " +
	"COALESCE(pg_relation_size(large.oid), 0), COALESCE(large.reltuples, 0)::float8 " +
	"FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace LEFT JOIN pg_class large ON large.oid = c.reltoastrelid " +
	"WHERE c.relkind = 'r' AND n.nspname = current_schema()"

// Postgres's storage layout: pages of 8 KB with a 24-byte header, rows with a 24-byte header padded
// to 8 bytes and a 4-byte pointer.
const (
	pageBytes       = 8192
	pageHeaderBytes = 24
	rowHeaderBytes  = 24
	rowPointerBytes = 4
	// largeChunksPerPage is how many full chunks of a large value fit in a page.
	largeChunksPerPage = 4
)

// recoverableBytes estimates the part of a table's pages its rows do not need.
func recoverableBytes(heapBytes int64, rows, rowDataBytes float64) int64 {
	if rows < 0 || (rows > 0 && rowDataBytes == 0) {
		return 0 // never analyzed
	}
	row := math.Ceil((rowHeaderBytes+rowDataBytes)/8)*8 + rowPointerBytes
	needed := int64(math.Ceil(rows*row/(pageBytes-pageHeaderBytes))) * pageBytes
	return max(0, heapBytes-needed)
}

// recoverableLargeBytes is recoverableBytes for the values kept apart. It counts every chunk as full, so
// it errs on the low side.
func recoverableLargeBytes(bytes int64, chunks float64) int64 {
	if chunks < 0 {
		return 0 // never vacuumed
	}
	return max(0, bytes-int64(math.Ceil(chunks/largeChunksPerPage))*pageBytes)
}

// GetTableStorage returns every table's storage, the most recoverable space first.
func GetTableStorage(ctx context.Context, dbCtx *DatabaseContext) ([]TableStorage, error) {
	rows, err := dbCtx.Db.QueryContext(ctx, GetTableStorageStmtSql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tables []TableStorage
	for rows.Next() {
		var t TableStorage
		var heap, large int64
		var count, width, chunks float64
		if err := rows.Scan(&t.Table, &t.Bytes, &heap, &count, &width, &large, &chunks); err != nil {
			return nil, err
		}
		t.Category = storageCategory(t.Table)
		if !slices.Contains(neverCompacted, t.Table) {
			t.Recoverable = recoverableBytes(heap, count, width) + recoverableLargeBytes(large, chunks)
		}
		tables = append(tables, t)
	}
	slices.SortFunc(tables, func(a, b TableStorage) int {
		if a.Recoverable != b.Recoverable {
			return int(min(1, max(-1, b.Recoverable-a.Recoverable)))
		}
		return strings.Compare(a.Table, b.Table)
	})
	return tables, rows.Err()
}

// CategoryStorage is one kind of data in the admin panel. LargestTable is the size of its largest
// table: compacting needs about that much free disk.
type CategoryStorage struct {
	Category     string `json:"category"`
	Bytes        int64  `json:"bytes"`
	Recoverable  int64  `json:"recoverable"`
	LargestTable int64  `json:"largestTable"`
}

// StorageInfo is what GET /v1/admin/storage answers.
type StorageInfo struct {
	DatabaseBytes int64             `json:"databaseBytes"`
	Categories    []CategoryStorage `json:"categories"`
	// Recommended is what compacting only the tables worth it would free, and RecommendedLargestTable
	// the size of the largest of them.
	Recommended             int64 `json:"recommended"`
	RecommendedLargestTable int64 `json:"recommendedLargestTable"`
	// GrowthPerDay is the average bytes added a day over the last samples; nil with fewer than 2.
	GrowthPerDay *int64    `json:"growthPerDay"`
	MeasuredAt   time.Time `json:"measuredAt"`
}

const GetDatabaseBytesStmtSql = "SELECT pg_database_size(current_database())"

// GetDatabaseBytes returns the size of the whole database on disk.
func GetDatabaseBytes(ctx context.Context, dbCtx *DatabaseContext) (int64, error) {
	var n int64
	err := dbCtx.Db.QueryRowContext(ctx, GetDatabaseBytesStmtSql).Scan(&n)
	return n, err
}

// StorageGrowthStmtSql averages the bytes added a day over the last $1 samples. A day the database
// shrank (a cleanup) counts as no growth, so the figure keeps saying how fast it fills up.
const StorageGrowthStmtSql = "WITH s AS (SELECT day, database_bytes FROM storage_samples ORDER BY day DESC LIMIT $1), " +
	"d AS (SELECT day, GREATEST(0, database_bytes - lag(database_bytes) OVER (ORDER BY day)) AS added FROM s) " +
	"SELECT (sum(added) / NULLIF(max(day) - min(day), 0))::bigint FROM d"

const storageGrowthSamples = 30

// GetStorageInfo measures the database now.
func GetStorageInfo(ctx context.Context, dbCtx *DatabaseContext) (*StorageInfo, error) {
	info := &StorageInfo{MeasuredAt: time.Now()}
	var err error
	if info.DatabaseBytes, err = GetDatabaseBytes(ctx, dbCtx); err != nil {
		return nil, err
	}
	tables, err := GetTableStorage(ctx, dbCtx)
	if err != nil {
		return nil, err
	}
	byCategory := map[string]*CategoryStorage{}
	for _, category := range StorageCategories {
		byCategory[category] = &CategoryStorage{Category: category}
	}
	for _, t := range tables {
		c := byCategory[t.Category]
		c.Bytes += t.Bytes
		c.Recoverable += t.Recoverable
		c.LargestTable = max(c.LargestTable, t.Bytes)
		if t.Recoverable >= CompactMinRecoverableBytes {
			info.Recommended += t.Recoverable
			info.RecommendedLargestTable = max(info.RecommendedLargestTable, t.Bytes)
		}
	}
	for _, category := range StorageCategories {
		info.Categories = append(info.Categories, *byCategory[category])
	}
	slices.SortStableFunc(info.Categories, func(a, b CategoryStorage) int {
		return int(min(1, max(-1, b.Bytes-a.Bytes)))
	})
	err = dbCtx.Db.QueryRowContext(ctx, StorageGrowthStmtSql, storageGrowthSamples).Scan(&info.GrowthPerDay)
	return info, err
}

const (
	storageInfoMaxAge  = time.Minute
	storageInfoTimeout = 5 * time.Second
)

// StorageInfoCache answers with a measurement at most storageInfoMaxAge old.
type StorageInfoCache struct {
	mu   sync.Mutex
	info *StorageInfo
}

// Get returns the cached measurement or takes a new one; fresh forces a new one. Measuring waits for
// a table that is being compacted: past storageInfoTimeout the last measurement is returned instead,
// whatever its age.
func (c *StorageInfoCache) Get(dbCtx *DatabaseContext, fresh bool) (*StorageInfo, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !fresh && c.info != nil && time.Since(c.info.MeasuredAt) < storageInfoMaxAge {
		return c.info, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), storageInfoTimeout)
	defer cancel()
	info, err := GetStorageInfo(ctx, dbCtx)
	if err != nil {
		if c.info != nil {
			return c.info, nil
		}
		return nil, err
	}
	c.info = info
	return info, nil
}

// SaveStorageSampleStmtSql stores today's (UTC) size.
const SaveStorageSampleStmtSql = "INSERT INTO storage_samples (day, database_bytes, instants_bytes) " +
	"VALUES ((now() AT TIME ZONE 'utc')::date, pg_database_size(current_database()), " +
	"pg_total_relation_size('match_instants') + pg_total_relation_size('cup_tie_instants') + pg_total_relation_size('friendly_instants')) " +
	"ON CONFLICT (day) DO UPDATE SET database_bytes = EXCLUDED.database_bytes, instants_bytes = EXCLUDED.instants_bytes"

func SaveStorageSample(dbCtx *DatabaseContext) error {
	_, err := dbCtx.Db.Exec(SaveStorageSampleStmtSql)
	return err
}
