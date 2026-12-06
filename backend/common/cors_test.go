package common

import "testing"

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func TestCorsAllowedOrigins_IncludesLocalDevOriginsOnlyWithDevLogin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")

	t.Setenv("DEV_LOGIN_ENABLED", "true")
	origins := CorsAllowedOrigins()
	for _, want := range []string{"http://localhost:5173", "http://localhost:3000"} {
		if !contains(origins, want) {
			t.Fatalf("expected %q among origins with dev login on, got %v", want, origins)
		}
	}

	// A real deployment must not trust pages served from a visitor's localhost.
	t.Setenv("DEV_LOGIN_ENABLED", "false")
	origins = CorsAllowedOrigins()
	for _, unwanted := range []string{"http://localhost:5173", "http://localhost:3000"} {
		if contains(origins, unwanted) {
			t.Fatalf("did not expect %q among origins with dev login off, got %v", unwanted, origins)
		}
	}
}

func TestCorsAllowedOrigins_NothingIsAllowedByDefaultOutsideDevLogin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")

	t.Setenv("DEV_LOGIN_ENABLED", "false")
	if origins := CorsAllowedOrigins(); len(origins) != 0 {
		t.Fatalf("expected no origins by default on a real deployment, got %v", origins)
	}

	t.Setenv("DEV_LOGIN_ENABLED", "true")
	if origins := CorsAllowedOrigins(); len(origins) != 2 {
		t.Fatalf("expected only the two local dev origins with dev login on, got %v", origins)
	}
}

func TestCorsAllowedOrigins_DeploymentOriginComesFromEnv(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://striker.example.com")

	if !contains(CorsAllowedOrigins(), "https://striker.example.com") {
		t.Fatalf("expected the configured deployment origin to be allowed")
	}
}

func TestCorsAllowedOrigins_AppendsConfiguredExtras(t *testing.T) {
	t.Setenv("DEV_LOGIN_ENABLED", "true")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:4000, https://staging.example.com ,")

	origins := CorsAllowedOrigins()

	for _, want := range []string{"http://localhost:4000", "https://staging.example.com"} {
		if !contains(origins, want) {
			t.Fatalf("expected %q among origins, got %v", want, origins)
		}
	}
	// The dev origins must still be present alongside the configured extras.
	if !contains(origins, "http://localhost:5173") {
		t.Fatalf("expected defaults to still be present, got %v", origins)
	}
}
