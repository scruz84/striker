package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/scruz84/striker/common"
)

// claimedJob counts its runs, one per 24-hour slot across replicas like the real daily jobs.
type claimedJob struct {
	dbCtx *common.DatabaseContext
	name  string
	runs  *atomic.Int32
}

func (j claimedJob) Description() string { return j.name }

func (j claimedJob) Execute(context.Context) error {
	if claimRun(j.dbCtx, j.name, 24*time.Hour) {
		j.runs.Add(1)
	}
	return nil
}

// engine-replicas "Engine pause during maintenance": during maintenance no scheduled job runs, and
// the weekly one that lost its turn runs once afterwards however many replicas resume.
func TestMaintenance_PausesJobsAndCatchesUp(t *testing.T) {
	dbCtx, db, _, _ := instantArchiveJobEnv(t)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	reset := func() {
		exec(`UPDATE maintenance_windows SET ended_at = now(), end_reason = 'admin' WHERE ended_at IS NULL`)
		exec(`DELETE FROM maintenance_skipped_jobs`)
	}
	reset()
	t.Cleanup(reset)
	const weekly, frequent = "free_agent_injection", "maintenance_test_frequent"
	exec(`DELETE FROM engine_job_runs WHERE job_name IN ($1, $2)`, weekly, frequent)
	enginePause.dbCtx = dbCtx
	t.Cleanup(func() { enginePause.dbCtx = nil })

	var weeklyRuns, frequentRuns atomic.Int32
	weeklyJob := instrumentedJob{inner: claimedJob{dbCtx, weekly, &weeklyRuns}, name: weekly}
	frequentJob := instrumentedJob{inner: claimedJob{dbCtx, frequent, &frequentRuns}, name: frequent}
	scheduledJobs.Store(weekly, weeklyJob)
	t.Cleanup(func() { scheduledJobs.Delete(weekly) })
	replicas := func(run func()) {
		var wg sync.WaitGroup
		for range 6 {
			wg.Go(run)
		}
		wg.Wait()
	}

	if err := common.StartMaintenance(dbCtx, 30, nil); err != nil {
		t.Fatal(err)
	}
	replicas(func() {
		_ = weeklyJob.Execute(context.Background())
		_ = frequentJob.Execute(context.Background())
		RunMaintenance(context.Background(), dbCtx)
	})
	if weeklyRuns.Load() != 0 || frequentRuns.Load() != 0 {
		t.Fatalf("%d weekly and %d frequent runs during maintenance, want none", weeklyRuns.Load(), frequentRuns.Load())
	}

	if err := common.EndMaintenance(dbCtx); err != nil {
		t.Fatal(err)
	}
	replicas(func() { RunMaintenance(context.Background(), dbCtx) })
	RunMaintenance(context.Background(), dbCtx)
	if weeklyRuns.Load() != 1 {
		t.Errorf("the weekly job ran %d times after maintenance, want 1", weeklyRuns.Load())
	}
	if frequentRuns.Load() != 0 {
		t.Error("a job that fires every few minutes was caught up on")
	}
	_ = frequentJob.Execute(context.Background())
	if frequentRuns.Load() != 1 {
		t.Error("jobs did not resume after maintenance")
	}
}

// The daily storage sample is saved once however many replicas fire it.
func TestStorageSampleJob_OncePerDay(t *testing.T) {
	dbCtx, db, _, _ := instantArchiveJobEnv(t)
	if _, err := db.Exec(`DELETE FROM engine_job_runs WHERE job_name = $1`, storageSampleJobName); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() { _ = NewStorageSampleJob(dbCtx).Execute(context.Background()) })
	}
	wg.Wait()
	var samples, instants int64
	if err := db.QueryRow(`SELECT count(*), min(instants_bytes) FROM storage_samples WHERE day = (now() AT TIME ZONE 'utc')::date`).Scan(&samples, &instants); err != nil {
		t.Fatal(err)
	}
	if samples != 1 || instants <= 0 {
		t.Errorf("%d samples with %d bytes of instants, want 1", samples, instants)
	}
}
