package common

import (
	"os"
	"strings"
)

// devCorsAllowedOrigins are the two ports the frontend actually runs on locally: 5173 for
// `npm run dev` (Vite's default) and 3000 for the Dockerized/nginx-served build (the frontend
// service of the root docker-compose.yml). They are only allowed when DEV_LOGIN_ENABLED is on (a
// local/CI backend): any page served from a visitor's own localhost could otherwise make
// credentialed requests to a production API on that visitor's behalf. A deployment adds its own
// public frontend origin(s) through CORS_ALLOWED_ORIGINS.
var devCorsAllowedOrigins = []string{
	"http://localhost:3000",
	"http://localhost:5173",
}

// CorsAllowedOrigins returns the origins the API accepts cross-origin requests from -
// the local dev origins when DEV_LOGIN_ENABLED is set, plus the origins listed in the
// comma-separated CORS_ALLOWED_ORIGINS environment variable (the deployed frontend, a custom
// local port, a staging domain, ...).
func CorsAllowedOrigins() []string {
	origins := []string{}
	if DevLoginEnabled() {
		origins = append(origins, devCorsAllowedOrigins...)
	}
	configured := os.Getenv("CORS_ALLOWED_ORIGINS")
	if configured == "" {
		return origins
	}
	for _, candidate := range strings.Split(configured, ",") {
		if candidate = strings.TrimSpace(candidate); candidate != "" {
			origins = append(origins, candidate)
		}
	}
	return origins
}
