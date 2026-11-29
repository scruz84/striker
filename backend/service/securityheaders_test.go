package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func headersRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(securityHeadersMiddleware(), limitRequestBodyMiddleware())
	router.POST("/echo", func(c *gin.Context) {
		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad body"})
			return
		}
		c.JSON(http.StatusOK, body)
	})
	return router
}

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("{}"))
	req.Header.Set("X-Forwarded-Proto", "https")
	headersRouter().ServeHTTP(rec, req)

	want := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "no-referrer",
		"Content-Security-Policy":   "default-src 'none'; frame-ancestors 'none'",
		"Strict-Transport-Security": "max-age=31536000",
	}
	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Errorf("%s: got %q, want %q", name, got, value)
		}
	}
}

func TestSecurityHeaders_NoHSTSOverPlainHTTP(t *testing.T) {
	rec := httptest.NewRecorder()
	headersRouter().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("{}")))
	if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS must not be sent over plain HTTP, got %q", got)
	}
}

func TestRequestBodyIsLimited(t *testing.T) {
	huge := `{"x":"` + strings.Repeat("a", maxRequestBodyBytes+10) + `"}`
	rec := httptest.NewRecorder()
	headersRouter().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(huge)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("oversized body: got %d, want 400", rec.Code)
	}

	rec = httptest.NewRecorder()
	headersRouter().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"x":"ok"}`)))
	if rec.Code != http.StatusOK {
		t.Errorf("normal body: got %d, want 200", rec.Code)
	}
}
