package engine

import (
	"context"
	"github.com/joho/godotenv"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
	"os"
	"time"
)

// engineStopTimeout is how long the jobs that are running (a batch of simulations, a rollover step) get
// to finish once the process is told to stop. What is left half done is recovered on the next start.
const engineStopTimeout = 20 * time.Second

// StartEngine runs the scheduled jobs until ctx is done, then starts no more, lets the ones running
// finish (up to engineStopTimeout) and returns.
func StartEngine(ctx context.Context) {
	log.Info("Starting football manager engine!")
	log.SetOutput(os.Stdout)
	log.SetLevel(log.InfoLevel)

	if err := godotenv.Load("app.env"); err != nil {
		log.Warnf("no app.env file loaded, relying on environment variables: %s", err.Error())
	}

	dbCtx, err := common.CreateDatabaseContext()

	err = dbCtx.Db.Ping()
	if err != nil {
		log.Panicf("Error opening database: %s", err)
	}

	// Applies any migration added since this database was last started - see common.EnsureSchema.
	if err := common.EnsureSchema(dbCtx); err != nil {
		log.Panicf("Error ensuring schema is up to date: %s", err)
	}

	// One-off: rebuilds standings double-counted by an earlier failed result save - see
	// RepairStandingsOnce.
	RepairStandingsOnce(dbCtx)

	// One-off: rolls the specialty of every player that existed before specialties shipped - see
	// BackfillPlayerSpecialties.
	BackfillPlayerSpecialties(dbCtx)

	// One-off: leadership and starting experience of every player that existed before they shipped - see
	// BackfillPlayerExperienceLeadership.
	BackfillPlayerExperienceLeadership(dbCtx)

	common.ConfigureWebPushNotifier(dbCtx)

	if err := common.RegisterDBPoolMetrics(dbCtx.Db); err != nil {
		log.Errorf("error registering database pool metrics: %s", err)
	}

	if err := common.RegisterMarketGauges(dbCtx); err != nil {
		log.Errorf("error registering transfer/loan market OpenTelemetry gauges: %s", err)
	}

	// Before any job is scheduled: from here on every job stops for maintenance.
	enginePause.dbCtx = dbCtx

	//check actions
	StartSimulateMatchesScheduler(NewSimulateMatchesJob(dbCtx))
	StartAdvanceSeasonScheduler(NewAdvanceSeasonJob(dbCtx))
	StartFreeAgentProgressionScheduler(NewFreeAgentProgressionJob(dbCtx))
	StartInternationalCupScheduler(NewInternationalCupJob(dbCtx))
	StartRegionalCupScheduler(NewRegionalCupJob(dbCtx))
	StartCupScheduler(NewCupJob(dbCtx))
	StartFreeAgentInjectionScheduler(NewFreeAgentInjectionJob(dbCtx))
	StartFriendlyScheduler(NewFriendlyJob(dbCtx))
	StartNationalTeamFriendlyScheduler(NewNationalTeamFriendlyJob(dbCtx))
	StartNationalTeamCallUpScheduler(NewNationalTeamCallUpJob(dbCtx))
	StartFinishStuckSimulationsScheduler(NewFinishStuckSimulationsJob(dbCtx))
	StartLiveBroadcastRecoveryScheduler(NewLiveBroadcastRecoveryJob(dbCtx))
	StartOfferResponseScheduler(NewOfferResponseJob(dbCtx))
	StartBirthdayScheduler(NewBirthdayJob(dbCtx))
	StartAiActivityScheduler(NewAiActivityJob(dbCtx))
	StartAccountLifecycleScheduler(NewAccountLifecycleJob(dbCtx))
	StartResetReleasedTeamsScheduler(NewResetReleasedTeamsJob(dbCtx))
	StartInstantArchiveScheduler(NewInstantArchiveJob(dbCtx))
	StartStorageSampleScheduler(NewStorageSampleJob(dbCtx))
	StartMaintenanceScheduler(NewMaintenanceJob(dbCtx))
	<-ctx.Done()
	log.Info("Stopping: waiting for the engine jobs that are running")
	if !stopScheduler(engineStopTimeout) {
		log.Warnf("some engine jobs did not finish in %s", engineStopTimeout)
	}
	log.Info("Football manager engine stopped")
	//go longPeriodicTimeTasks(dbCtx)
	//shortPeriodicTimeTasks(dbCtx)
}

func longPeriodicTimeTasks(dbCtx *common.DatabaseContext) {
	for {
		log.Info("Checking long periodic actions...")
		//GenerateMatches(dbCtx)
		time.Sleep(30 * time.Second)
	}
}

func shortPeriodicTimeTasks(dbCtx *common.DatabaseContext) {
	for {
		log.Info("Checking short periodic actions...")
		SimulateMatches(dbCtx)
		time.Sleep(10 * time.Second)
	}
}
