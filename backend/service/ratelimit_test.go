package service

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestAddressLimiter_RefillsWithTimeAndCountsEachAddress(t *testing.T) {
	now := time.Now()
	limiter := newAddressLimiter(10)
	limiter.now = func() time.Time { return now }

	for i := 0; i < 10; i++ {
		if wait := limiter.retryAfter("203.0.113.7"); wait != 0 {
			t.Fatalf("request %d has to wait %s, want none in the first 10", i+1, wait)
		}
	}
	// 10 a minute is one every 6 seconds.
	if wait := limiter.retryAfter("203.0.113.7"); wait <= 5*time.Second || wait > 6*time.Second {
		t.Errorf("the 11th request has to wait %s, want about 6s", wait)
	}
	if wait := limiter.retryAfter("203.0.113.8"); wait != 0 {
		t.Errorf("another address has to wait %s, want none", wait)
	}
	now = now.Add(6 * time.Second)
	if wait := limiter.retryAfter("203.0.113.7"); wait != 0 {
		t.Errorf("after 6s it still has to wait %s", wait)
	}

	now = now.Add(limiterIdleTime + time.Second)
	limiter.retryAfter("203.0.113.9")
	if len(limiter.clients) != 1 {
		t.Errorf("%d addresses remembered after they went idle, want only the last one", len(limiter.clients))
	}
}

func TestLimiterKey(t *testing.T) {
	for address, want := range map[string]string{
		"203.0.113.7":          "203.0.113.7",
		"::ffff:203.0.113.7":   "::ffff:203.0.113.7",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff::1": "2001:db8:1:2::/64",
		"2001:db8:1:3:3:4:5:6": "2001:db8:1:3::/64",
		"":                     "",
		"fe80::1%eth0":         "fe80::/64",
	} {
		if got := limiterKey(address); got != want {
			t.Errorf("limiterKey(%q) = %q, want %q", address, got, want)
		}
	}
}

// login posts from remoteAddr, with forwardedFor as its X-Forwarded-For.
func login(router *gin.Engine, remoteAddr, forwardedFor string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/login", strings.NewReader(`{"jwt":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestLoginRateLimit(t *testing.T) {
	t.Setenv("GOOGLE_OAUTH_CLIENT_ID", "")
	router := securityRouter(t)
	if err := router.SetTrustedProxies(trustedProxies()); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < defaultLoginsPerMinute; i++ {
		if rec := login(router, "203.0.113.7:5000", ""); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("attempt %d is already refused", i+1)
		}
	}
	rec := login(router, "203.0.113.7:5000", "")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("attempt %d: status %d, want 429", defaultLoginsPerMinute+1, rec.Code)
	}
	if seconds, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || seconds < 1 {
		t.Errorf("Retry-After = %q, want a number of seconds", rec.Header().Get("Retry-After"))
	}
	// A client on the internet can't pass for another address...
	if rec := login(router, "203.0.113.7:5000", "198.51.100.1"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("with a made-up X-Forwarded-For: status %d, want 429", rec.Code)
	}
	// ...but the proxy in front says who each request is from.
	if rec := login(router, "172.18.0.2:5000", "198.51.100.1"); rec.Code == http.StatusTooManyRequests {
		t.Error("another client behind the proxy is refused")
	}
	if rec := login(router, "172.18.0.2:5000", "9.9.9.9, 203.0.113.7"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("the limited client behind the proxy, with a made-up address in front: status %d, want 429", rec.Code)
	}
}

func TestRateLimitMiddleware_ZeroTurnsItOff(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(rateLimitMiddleware(0))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for i := 0; i < 50; i++ {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("request %d: status %d", i+1, rec.Code)
		}
	}
}

func TestLimitFromEnv(t *testing.T) {
	for value, want := range map[string]int{"": 10, "25": 25, "0": 0, "-3": 10, "many": 10} {
		t.Setenv("TEST_LIMIT", value)
		if got := limitFromEnv("TEST_LIMIT", 10); got != want {
			t.Errorf("limitFromEnv(%q) = %d, want %d", value, got, want)
		}
	}
}
