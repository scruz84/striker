package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/scruz84/striker/common"
)

type maintenanceEnv struct {
	t             *testing.T
	db            *sql.DB
	dbCtx         *common.DatabaseContext
	router        *gin.Engine
	player, admin *http.Cookie
}

// newMaintenanceEnv mounts the real routes on the integration database with a player and an admin
// signed in, and no maintenance open before or after the test.
func newMaintenanceEnv(t *testing.T) *maintenanceEnv {
	t.Helper()
	dsn := os.Getenv("STRIKER_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("STRIKER_TEST_DB_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	dbCtx := &common.DatabaseContext{Db: db, Maintenance: common.NewMaintenanceWatcher()}
	if err := common.EnsureSchema(dbCtx); err != nil {
		t.Fatal(err)
	}
	reset := func() {
		_, _ = db.Exec(`UPDATE maintenance_windows SET ended_at = now(), end_reason = 'admin' WHERE ended_at IS NULL`)
	}
	reset()
	t.Cleanup(reset)

	t.Setenv("SECRET_JWT", testSecret)
	t.Setenv("REALM", "test")
	t.Setenv("DEV_LOGIN_ENABLED", "true")
	t.Setenv("LOGIN_RATE_LIMIT_PER_MINUTE", "0")
	gin.SetMode(gin.TestMode)
	env := &maintenanceEnv{t: t, db: db, dbCtx: dbCtx, router: gin.New()}
	env.router.Use(RequireClientHeader(), sessions.Sessions("test", cookie.NewStore([]byte(testSecret))))
	registerV1Routes(env.router, dbCtx)
	env.player, env.admin = env.user(false), env.user(true)
	return env
}

func (e *maintenanceEnv) user(isAdmin bool) *http.Cookie {
	e.t.Helper()
	var id int64
	if err := e.db.QueryRow(`INSERT INTO users (name, provider, email, is_admin) VALUES ('u', 'dev', $1, $2) RETURNING user_id`,
		fmt.Sprintf("m%d@example.com", time.Now().UnixNano()), isAdmin).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return signedCookie(e.t, strconv.FormatInt(id, 10))
}

func (e *maintenanceEnv) request(cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(ClientHeader, ClientHeaderValue)
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func (e *maintenanceEnv) expect(cookie *http.Cookie, method, path, body string, want int) *httptest.ResponseRecorder {
	e.t.Helper()
	rec := e.request(cookie, method, path, body)
	if rec.Code != want {
		e.t.Fatalf("%s %s %s = %d %s, want %d", method, path, body, rec.Code, rec.Body, want)
	}
	return rec
}

// maintenance-mode "Access during maintenance": every authenticated route refuses a player with the
// maintenance code, none runs its handler, and an admin gets in.
func TestMaintenance_WhoGetsIn(t *testing.T) {
	e := newMaintenanceEnv(t)
	e.expect(e.player, http.MethodGet, "/v1/auth/me", "", http.StatusOK)
	e.expect(e.player, http.MethodPost, "/v1/admin/maintenance", `{"minutes": 30}`, http.StatusForbidden)
	e.expect(e.admin, http.MethodPost, "/v1/admin/maintenance", `{"minutes": 30}`, http.StatusOK)

	public := map[string]bool{"/v1/login": true, "/v1/maintenance": true, "/v1/dev-login/users": true}
	routes := 0
	for _, route := range e.router.Routes() {
		if public[route.Path] {
			continue
		}
		routes++
		rec := e.request(e.player, route.Method, strings.NewReplacer(":", "").Replace(route.Path), "{}")
		var body struct {
			Code   string    `json:"code"`
			EndsAt time.Time `json:"endsAt"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusServiceUnavailable || body.Code != "maintenance" || !body.EndsAt.After(time.Now()) || rec.Header().Get("Retry-After") == "" {
			t.Errorf("player: %s %s = %d %s, want 503 maintenance", route.Method, route.Path, rec.Code, rec.Body)
		}
	}
	if routes < 100 {
		t.Errorf("only %d routes checked", routes)
	}
	e.expect(e.admin, http.MethodGet, "/v1/auth/me", "", http.StatusOK)
	e.expect(e.admin, http.MethodGet, "/v1/admin/storage", "", http.StatusOK)
	e.expect(e.admin, http.MethodGet, "/v1/admin/maintenance/fixtures?minutes=30", "", http.StatusOK)
	for _, path := range []string{"/v1/admin/simulate", "/v1/admin/advance-season", "/v1/admin/initialize", "/v1/admin/recreate-leagues"} {
		e.expect(e.admin, http.MethodPost, path, "{}", http.StatusConflict)
	}

	var status common.MaintenanceState
	if err := json.Unmarshal(e.expect(nil, http.MethodGet, "/v1/maintenance", "", http.StatusOK).Body.Bytes(), &status); err != nil || !status.Active || status.SecondsLeft < 1700 {
		t.Errorf("public status %+v (%v), want active", status, err)
	}

	e.expect(e.admin, http.MethodDelete, "/v1/admin/maintenance", "", http.StatusOK)
	e.expect(e.player, http.MethodGet, "/v1/auth/me", "", http.StatusOK)
	e.expect(e.admin, http.MethodDelete, "/v1/admin/maintenance", "", http.StatusConflict)
}

// During maintenance a player cannot sign in, a new one gets no account, and an admin can.
func TestMaintenance_SignIn(t *testing.T) {
	e := newMaintenanceEnv(t)
	var newcomer, admin string
	for _, u := range common.DevUsers {
		if u.IsAdmin {
			admin = u.Email
		} else {
			newcomer = u.Email
		}
	}
	accounts := func() (n int) {
		t.Helper()
		if err := e.db.QueryRow(`SELECT count(*) FROM users WHERE email = $1`, newcomer).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := e.db.Exec(`DELETE FROM users WHERE email = $1`, newcomer); err != nil {
		t.Fatal(err)
	}
	e.expect(e.admin, http.MethodPost, "/v1/admin/maintenance", `{"minutes": 30}`, http.StatusOK)
	rec := e.expect(nil, http.MethodPost, "/v1/login", `{"devEmail": "`+newcomer+`"}`, http.StatusServiceUnavailable)
	if !strings.Contains(rec.Body.String(), `"code":"maintenance"`) || len(rec.Result().Cookies()) != 0 {
		t.Errorf("refused sign-in answered %s with cookies %v", rec.Body, rec.Result().Cookies())
	}
	if n := accounts(); n != 0 {
		t.Errorf("a refused sign-in created %d accounts", n)
	}
	e.expect(nil, http.MethodPost, "/v1/login", `{"devEmail": "`+admin+`"}`, http.StatusOK)
	e.expect(e.admin, http.MethodDelete, "/v1/admin/maintenance", "", http.StatusOK)
	e.expect(nil, http.MethodPost, "/v1/login", `{"devEmail": "`+newcomer+`"}`, http.StatusOK)
	if n := accounts(); n != 1 {
		t.Errorf("%d accounts after signing in, want 1", n)
	}
}

// The admin endpoints reject what the rules reject.
func TestMaintenance_AdminEndpoints(t *testing.T) {
	e := newMaintenanceEnv(t)
	const base = "/v1/admin/maintenance"
	for _, body := range []string{`{"minutes": 4}`, `{"minutes": 181}`, `{}`, `nope`} {
		e.expect(e.admin, http.MethodPost, base, body, http.StatusBadRequest)
	}
	e.expect(e.admin, http.MethodGet, base+"/fixtures?minutes=9999", "", http.StatusBadRequest)
	e.expect(e.admin, http.MethodPut, base, `{"minutes": 30}`, http.StatusConflict)
	e.expect(e.admin, http.MethodPost, base+"/tasks", `{"kind": "compact"}`, http.StatusConflict)
	e.expect(e.admin, http.MethodPost, base, `{"minutes": 30}`, http.StatusOK)
	e.expect(e.admin, http.MethodPost, base, `{"minutes": 30}`, http.StatusConflict)
	e.expect(e.admin, http.MethodPut, base, `{"minutes": 60}`, http.StatusOK)
	e.expect(e.admin, http.MethodPost, base+"/tasks", `{"kind": "cleanup"}`, http.StatusBadRequest)
	e.expect(e.admin, http.MethodPost, base+"/tasks", `{"kind": "cleanup", "instants": "seasons", "keepSeasons": 2}`, http.StatusAccepted)
	var state struct {
		common.MaintenanceState
		Tasks []common.MaintenanceTask `json:"tasks"`
	}
	if err := json.Unmarshal(e.expect(e.admin, http.MethodGet, base, "", http.StatusOK).Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if !state.Active || state.SecondsLeft < 3500 || len(state.Tasks) == 0 || state.Tasks[0].Status != "queued" || state.Tasks[0].Params.KeepSeasons != 2 {
		t.Fatalf("panel state %+v", state)
	}
	task := fmt.Sprintf("%s/tasks/%d", base, state.Tasks[0].Id)
	e.expect(e.admin, http.MethodDelete, task, "", http.StatusAccepted)
	e.expect(e.admin, http.MethodDelete, task, "", http.StatusNotFound)
}

// Maintenance starting closes a player's live match and leaves an admin's open.
func TestMaintenance_ClosesLiveMatches(t *testing.T) {
	if os.Getenv("REDIS_HOST") == "" {
		t.Skip("REDIS_HOST not set")
	}
	e := newMaintenanceEnv(t)
	e.dbCtx.LiveHub = common.NewLiveMatchHub()
	var match int64
	if err := e.db.QueryRow(`WITH c AS (INSERT INTO countries (name) VALUES ('mnt') ON CONFLICT (name) DO UPDATE SET name = 'mnt' RETURNING name),
		l AS (INSERT INTO leagues (country, group_number, name, tier) SELECT name, 1, 'I', 1 FROM c RETURNING league_id, country),
		h AS (INSERT INTO teams (name, country, league_id) SELECT 'H', country, league_id FROM l RETURNING team_id),
		a AS (INSERT INTO teams (name, country, league_id) SELECT 'A', country, league_id FROM l RETURNING team_id)
		INSERT INTO friendly_matches (home_team_id, away_team_id, match_date) SELECT h.team_id, a.team_id, now() + interval '1 day' FROM h, a RETURNING match_id`).Scan(&match); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(e.router)
	defer server.Close()
	dial := func(cookie *http.Cookie) *websocket.Conn {
		t.Helper()
		url := fmt.Sprintf("ws%s/v1/friendlies/%d/live", strings.TrimPrefix(server.URL, "http"), match)
		conn, res, err := websocket.DefaultDialer.Dial(url, http.Header{"Cookie": {cookie.String()}})
		if err != nil {
			t.Fatalf("dialing: %s (%v)", err, res)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	player, admin := dial(e.player), dial(e.admin)
	time.Sleep(200 * time.Millisecond)
	e.expect(e.admin, http.MethodPost, "/v1/admin/maintenance", `{"minutes": 30}`, http.StatusOK)
	closed := func(conn *websocket.Conn, wait time.Duration) bool {
		_ = conn.SetReadDeadline(time.Now().Add(wait))
		_, _, err := conn.ReadMessage()
		netErr, ok := err.(interface{ Timeout() bool })
		return err != nil && !(ok && netErr.Timeout())
	}
	if !closed(player, 5*time.Second) {
		t.Error("the player's live match stayed open")
	}
	if closed(admin, 500*time.Millisecond) {
		t.Error("the admin's live match was closed")
	}
}
