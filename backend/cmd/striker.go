package main

import (
	"context"
	"github.com/joho/godotenv"
	"github.com/scruz84/striker/common"
	"github.com/scruz84/striker/engine"
	"github.com/scruz84/striker/handlers"
	"github.com/scruz84/striker/service"
	log "github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"time"
)

func main() {
	args := os.Args[1:]
	if slices.Contains(args, "--healthcheck") {
		if err := service.CheckHealth(); err != nil {
			log.Fatalf("unhealthy: %s", err)
		}
		return
	}

	if err := godotenv.Load("app.env"); err != nil {
		log.Warnf("no app.env file loaded, relying on environment variables: %s", err.Error())
	}

	runSvc := slices.Contains(args, "--svc")
	runEngine := slices.Contains(args, "--engine")
	runInitialize := slices.Contains(args, "--initialize")

	if !runSvc && !runEngine && !runInitialize {
		log.Fatalf("Usage: --svc, --engine, --initialize, --healthcheck (--svc and --engine can be combined to run both in one process)")
	}
	if runInitialize && (runSvc || runEngine) {
		log.Fatalf("--initialize cannot be combined with --svc or --engine")
	}

	if runInitialize {
		handlers.InitializeDatabase()
		return
	}

	// serviceName distinguishes the two long-running process shapes in exported metrics (see
	// common.InitMetrics) - svc and engine can run as separate containers exporting to the same
	// collector at once (see the root docker-compose.yml), so their metrics need distinct
	// service.name resource attributes to tell apart.
	serviceName := "striker-engine"
	switch {
	case runSvc && runEngine:
		serviceName = "striker-combined"
	case runSvc:
		serviceName = "striker-svc"
	}
	shutdownMetrics, err := common.InitMetrics(serviceName)
	if err != nil {
		log.Warnf("failed to initialize OpenTelemetry metrics export: %s", err)
	}
	// A stop signal lets the requests and jobs that are running finish; a second one stops at once.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	var running sync.WaitGroup
	if runSvc {
		running.Go(func() { service.StartSvc(ctx) })
	}
	if runEngine {
		running.Go(func() { engine.StartEngine(ctx) })
	}
	running.Wait()

	flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := shutdownMetrics(flushCtx); err != nil {
		log.Warnf("error flushing OpenTelemetry metrics on shutdown: %s", err)
	}
}
