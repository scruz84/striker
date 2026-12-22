package service

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
)

// HealthPath is where --svc says whether it can serve (openspec observability "Health endpoint").
const HealthPath = "/healthz"

const healthCheckTimeout = 2 * time.Second

// HealthResponse is the answer of HealthPath. Status is "ok", or "unavailable" (with a 503) when the
// database does not answer or the process is shutting down. Redis only holds caches and live scores,
// so losing it is reported without failing the check.
type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

const (
	healthOk          = "ok"
	healthUnavailable = "unavailable"
)

// healthHandler checks the database and Redis. shutdown is done once the process has been told to
// stop: a load balancer then sends new requests elsewhere while the last ones finish.
func healthHandler(shutdown context.Context, dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), healthCheckTimeout)
		defer cancel()
		response := HealthResponse{Status: healthOk, Database: healthOk, Redis: healthOk}
		if pingDatabase(ctx, dbCtx.Db) != nil {
			response.Status, response.Database = healthUnavailable, healthUnavailable
		}
		if pinger, ok := dbCtx.ObjectCache.(interface{ Ping(context.Context) error }); !ok || pinger.Ping(ctx) != nil {
			response.Redis = healthUnavailable
		}
		code := http.StatusOK
		if shutdown.Err() != nil {
			response.Status = healthUnavailable
		}
		if response.Status != healthOk {
			code = http.StatusServiceUnavailable
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(code, response)
	}
}

func pingDatabase(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return sql.ErrConnDone
	}
	return db.PingContext(ctx)
}

// CheckHealth asks the --svc running on this machine for its health: what `striker --healthcheck` runs,
// since the image has no HTTP client for Docker's HEALTHCHECK to use.
func CheckHealth() error {
	client := http.Client{Timeout: healthCheckTimeout + time.Second}
	response, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", Port, HealthPath))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", HealthPath, response.StatusCode)
	}
	return nil
}
