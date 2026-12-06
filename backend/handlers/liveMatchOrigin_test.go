package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLiveMatchOriginAllowed(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://striker.example.com")
	t.Setenv("DEV_LOGIN_ENABLED", "false")

	cases := []struct {
		origin string
		want   bool
	}{
		{"", true}, // non-browser client: no cookie to hijack
		{"https://striker.example.com", true},
		{"https://evil.example", false},
		{"https://striker.example.com.evil.example", false},
		{"null", false},
		{"http://localhost:5173", false}, // dev origin, not allowed without DEV_LOGIN_ENABLED
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/v1/teams/match/1/live", nil)
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		if got := liveMatchOriginAllowed(req); got != c.want {
			t.Errorf("origin %q: got %v, want %v", c.origin, got, c.want)
		}
	}
}
