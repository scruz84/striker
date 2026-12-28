package engine

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/reugn/go-quartz/quartz"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// Maintenance (openspec/specs/maintenance-mode) seen from the engine: every scheduled job stops
// while it lasts, except MaintenanceJob, which runs its tasks and, once it is over, the daily and
// weekly jobs that lost their turn.

// caughtUpAfterMaintenance are the jobs that run too seldom to lose a turn. The others fire again
// within minutes.
var caughtUpAfterMaintenance = []string{"free_agent_progression", "free_agent_injection", "birthdays",
	"account_lifecycle", "offer_response", "international_cup", instantArchiveJobName}

// maintenancePause keeps the jobs of this process from running during maintenance. Without a
// database context (tests of the scheduler itself) it lets everything run.
type maintenancePause struct {
	dbCtx *common.DatabaseContext
	lock  common.EngineRunLock
}

var enginePause = &maintenancePause{}

// scheduledJobs maps the name of every scheduled job to its instrumentedJob.
var scheduledJobs sync.Map

// begin reports whether the job may run, and if not remembers the ones to catch up on. end must
// follow every job it let run.
func (p *maintenancePause) begin(name string) bool {
	if p.dbCtx == nil {
		return true
	}
	allowed, err := p.lock.Begin(p.dbCtx)
	if err != nil {
		log.Errorf("job %s skipped, the maintenance state is unknown: %s", name, err)
	}
	if !allowed && slices.Contains(caughtUpAfterMaintenance, name) {
		if err := common.RecordSkippedJob(p.dbCtx, name); err != nil {
			log.Errorf("error recording that job %s was skipped: %s", name, err)
		}
	}
	return allowed
}

func (p *maintenancePause) end() {
	if p.dbCtx != nil {
		p.lock.End()
	}
}

// StartMaintenanceScheduler looks for maintenance work every 5 seconds. Scheduled as it is, without
// instrumentedJob: it is the one job that runs during maintenance.
func StartMaintenanceScheduler(job quartz.Job) {
	schedule(job, "*/5 * * * * *")
}

// MaintenanceJob implements quartz.Job for the maintenance work.
type MaintenanceJob struct {
	desc  string
	dbCtx *common.DatabaseContext
}

func NewMaintenanceJob(dbCtx *common.DatabaseContext) *MaintenanceJob {
	return &MaintenanceJob{desc: "maintenance job", dbCtx: dbCtx}
}

func (j *MaintenanceJob) Description() string { return j.desc }

func (j *MaintenanceJob) Execute(jobCtx context.Context) error {
	RunMaintenance(jobCtx, j.dbCtx)
	return nil
}

// RunMaintenance runs the queued tasks of the active maintenance, records the end of one whose time
// is up and, with none active, runs the jobs it made wait. Safe on several replicas at once: the
// maintenance lock leaves one running tasks, and each skipped job is taken by one.
func RunMaintenance(ctx context.Context, dbCtx *common.DatabaseContext) {
	if _, err := common.RunMaintenanceTasks(dbCtx); err != nil {
		log.Errorf("error running the maintenance tasks: %s", err)
	}
	if err := common.CloseExpiredMaintenance(dbCtx); err != nil {
		log.Errorf("error recording the end of a maintenance: %s", err)
	}
	state, err := common.GetMaintenanceState(ctx, dbCtx)
	if err != nil || state.Active {
		return
	}
	skipped, err := common.TakeSkippedJobs(dbCtx)
	if err != nil {
		log.Errorf("error reading the jobs skipped by maintenance: %s", err)
	}
	for _, name := range skipped {
		job, ok := scheduledJobs.Load(name)
		if !ok {
			continue
		}
		log.Infof("running %s, skipped during maintenance", name)
		if err := job.(instrumentedJob).Execute(ctx); err != nil {
			log.Errorf("error running %s after maintenance: %s", name, err)
		}
	}
}

// storageSampleJobName is the daily storage sample's slot in engine_job_runs.
const storageSampleJobName = "storage_sample"

// StartStorageSampleScheduler records the database's size once a day at 05:07 UTC, after the
// instant archive.
func StartStorageSampleScheduler(job quartz.Job) {
	scheduleJob(job, "0 7 5 * * ?", storageSampleJobName)
}

// StorageSampleJob implements quartz.Job for the daily storage sample, from which the admin panel
// works out how fast the database grows.
type StorageSampleJob struct {
	desc  string
	dbCtx *common.DatabaseContext
}

func NewStorageSampleJob(dbCtx *common.DatabaseContext) *StorageSampleJob {
	return &StorageSampleJob{desc: "storage sample job", dbCtx: dbCtx}
}

func (j *StorageSampleJob) Description() string { return j.desc }

func (j *StorageSampleJob) Execute(context.Context) error {
	if !claimRun(j.dbCtx, storageSampleJobName, 24*time.Hour) {
		return nil
	}
	if err := common.SaveStorageSample(j.dbCtx); err != nil {
		log.Errorf("error recording the storage sample: %s", err)
	}
	return nil
}
