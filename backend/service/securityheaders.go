package service

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// maxRequestBodyBytes caps every request body. The largest legitimate payloads are a lineup or a
// push subscription (a few KB); anything near this is not the frontend talking.
const maxRequestBodyBytes = 1 << 20

// securityHeadersMiddleware sets the response headers that harden a JSON API: the browser must not
// sniff a response into something executable, may not render any of it in a frame (clickjacking),
// leaks no referrer, and - when the request came in over TLS (directly, or via a proxy/CDN that
// says so) - is told to stay on HTTPS. The API never serves HTML, so the CSP is the strictest one.
func securityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		c.Next()
	}
}

// limitRequestBodyMiddleware makes reading past maxRequestBodyBytes fail, so a handler binding
// JSON gets an error (-> 400) instead of buffering an unbounded body into memory.
func limitRequestBodyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
		c.Next()
	}
}
