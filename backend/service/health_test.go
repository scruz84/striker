package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/scruz84/striker/common"
)

type pingCache struct {
	common.Cache
	err error
}

func (c pingCache) Ping(context.Context) error { return c.err }

func health(t *testing.T, shutdown context.Context, dbCtx *common.DatabaseContext) (int, HealthResponse) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(HealthPath, healthHandler(shutdown, dbCtx))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, HealthPath, nil))
	var got HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return rec.Code, got
}

func TestHealth_DatabaseDown(t *testing.T) {
	db, err := sql.Open("pgx", "postgres://nobody@127.0.0.1:1/none?connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	code, got := health(t, context.Background(), &common.DatabaseContext{Db: db, ObjectCache: pingCache{}})
	want := HealthResponse{Status: healthUnavailable, Database: healthUnavailable, Redis: healthOk}
	if code != http.StatusServiceUnavailable || got != want {
		t.Errorf("status %d, %+v; want 503, %+v", code, got, want)
	}
}

func TestHealth_WithADatabase(t *testing.T) {
	dsn := os.Getenv("STRIKER_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("STRIKER_TEST_DB_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if code, got := health(t, context.Background(), &common.DatabaseContext{Db: db, ObjectCache: pingCache{}}); code != http.StatusOK || got.Status != healthOk {
		t.Errorf("all up: status %d, %+v", code, got)
	}
	code, got := health(t, context.Background(), &common.DatabaseContext{Db: db, ObjectCache: pingCache{err: errors.New("down")}})
	if code != http.StatusOK || got.Redis != healthUnavailable {
		t.Errorf("Redis down: status %d, %+v; want 200 naming Redis", code, got)
	}
	stopping, cancel := context.WithCancel(context.Background())
	cancel()
	if code, _ := health(t, stopping, &common.DatabaseContext{Db: db, ObjectCache: pingCache{}}); code != http.StatusServiceUnavailable {
		t.Errorf("shutting down: status %d, want 503", code)
	}
}

// A request being answered when the process is told to stop still gets its answer; a new one is refused.
func TestServeUntilDone_LetsRequestsFinish(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()

	started := make(chan struct{})
	server := &http.Server{Addr: address, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	})}
	ctx, stop := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- serveUntilDone(ctx, server) }()

	answered := make(chan error, 1)
	go func() {
		var response *http.Response
		var err error
		for i := 0; i < 50; i++ {
			if response, err = http.Get("http://" + address); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if err == nil && response.StatusCode != http.StatusNoContent {
			err = errors.New(response.Status)
		}
		answered <- err
	}()
	<-started
	stop()
	if err := <-answered; err != nil {
		t.Errorf("the request being answered was cut: %s", err)
	}
	if err := <-stopped; err != nil {
		t.Errorf("serveUntilDone: %s", err)
	}
	if _, err := http.Get("http://" + address); err == nil {
		t.Error("the server still answers after stopping")
	}
}
