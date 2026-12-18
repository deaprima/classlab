package config

import (
	"strings"
	"testing"
	"time"
)

// baseEnv is the least a valid configuration needs; each test adds or overrides keys.
func baseEnv(extra map[string]string) func(string) string {
	env := map[string]string{
		"DATABASE_URL": "postgres://u:p@localhost:5432/db",
		"JWT_SECRET":   "0123456789abcdef0123456789abcdef",
	}
	for k, v := range extra {
		env[k] = v
	}
	return func(k string) string { return env[k] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(baseEnv(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTAccessExpiry != 15*time.Minute || cfg.RefreshTokenExpiry != 7*24*time.Hour {
		t.Errorf("token expiries %v / %v", cfg.JWTAccessExpiry, cfg.RefreshTokenExpiry)
	}
	if cfg.CookieSecure || cfg.Argon2MemoryKiB != 19*1024 || cfg.Argon2Iterations != 2 || cfg.Argon2Parallelism != 1 {
		t.Errorf("defaults: %+v", cfg)
	}
	if cfg.SSEHeartbeat != 25*time.Second || cfg.DBLockTimeout != 5*time.Second {
		t.Errorf("heartbeat %v, lock timeout %v", cfg.SSEHeartbeat, cfg.DBLockTimeout)
	}
}

func TestLoadParsesValidValues(t *testing.T) {
	cfg, err := load(baseEnv(map[string]string{
		"JWT_ACCESS_EXPIRY":    "10m",
		"REFRESH_TOKEN_EXPIRY": "30d",
		"COOKIE_SECURE":        "true",
		"ARGON2_MEMORY_KIB":    "65536",
		"ARGON2_ITERATIONS":    "3",
		"ARGON2_PARALLELISM":   "4",
		"SSE_HEARTBEAT":        "10s",
		"DB_LOCK_TIMEOUT":      "2s",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTAccessExpiry != 10*time.Minute || cfg.RefreshTokenExpiry != 30*24*time.Hour || !cfg.CookieSecure {
		t.Errorf("parsed %+v", cfg)
	}
	if cfg.Argon2MemoryKiB != 65536 || cfg.Argon2Iterations != 3 || cfg.Argon2Parallelism != 4 {
		t.Errorf("argon2 %d/%d/%d", cfg.Argon2MemoryKiB, cfg.Argon2Iterations, cfg.Argon2Parallelism)
	}
	if cfg.SSEHeartbeat != 10*time.Second || cfg.DBLockTimeout != 2*time.Second {
		t.Errorf("heartbeat %v, lock timeout %v", cfg.SSEHeartbeat, cfg.DBLockTimeout)
	}
}

// A typo in a security setting used to fall back to the default without a word; now it stops the start.
func TestLoadRejectsMalformedValues(t *testing.T) {
	for key, bad := range map[string]string{
		"JWT_ACCESS_EXPIRY":    "15",
		"REFRESH_TOKEN_EXPIRY": "7days",
		"COOKIE_SECURE":        "yes",
		"ARGON2_MEMORY_KIB":    "19MiB",
		"ARGON2_ITERATIONS":    "two",
		"ARGON2_PARALLELISM":   "1.5",
		"SSE_HEARTBEAT":        "25",
		"DB_LOCK_TIMEOUT":      "soon",
	} {
		if _, err := load(baseEnv(map[string]string{key: bad})); err == nil {
			t.Errorf("%s=%q accepted", key, bad)
		}
	}
}

func TestLoadRejectsOutOfRangeValues(t *testing.T) {
	for key, bad := range map[string]string{
		"JWT_ACCESS_EXPIRY":    "0s",
		"REFRESH_TOKEN_EXPIRY": "-1d",
		"ARGON2_MEMORY_KIB":    "-1",
		"ARGON2_ITERATIONS":    "0",
		"ARGON2_PARALLELISM":   "256",
	} {
		if _, err := load(baseEnv(map[string]string{key: bad})); err == nil {
			t.Errorf("%s=%q accepted", key, bad)
		}
	}
}

func TestLoadReportsEveryMalformedValue(t *testing.T) {
	_, err := load(baseEnv(map[string]string{"JWT_ACCESS_EXPIRY": "15", "COOKIE_SECURE": "yes"}))
	if err == nil || !strings.Contains(err.Error(), "JWT_ACCESS_EXPIRY") || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Errorf("want both keys named, got %v", err)
	}
}

func TestParseDevClockStart(t *testing.T) {
	if got, err := parseDevClockStart("", "production"); err != nil || !got.IsZero() {
		t.Errorf("unset: %v, %v; want zero and no error", got, err)
	}
	got, err := parseDevClockStart("2026-10-26T08:50:00+07:00", "development")
	if err != nil || !got.Equal(time.Date(2026, 10, 26, 1, 50, 0, 0, time.UTC)) {
		t.Errorf("valid value: %v, %v", got, err)
	}
	if _, err := parseDevClockStart("2026-10-26T08:50:00+07:00", "production"); err == nil {
		t.Error("accepted a shifted clock in production")
	}
	for _, bad := range []string{"2026-10-26 08:50", "besok", "2026-10-26"} {
		if _, err := parseDevClockStart(bad, "development"); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestValidateCORSOrigins(t *testing.T) {
	for _, ok := range [][]string{
		{"http://localhost:5173"},
		{"https://classlab.kampus.ac.id", "http://localhost:5173"},
		{"https://classlab.kampus.ac.id:8443"},
		nil,
	} {
		if err := validateCORSOrigins(ok); err != nil {
			t.Errorf("%v rejected: %v", ok, err)
		}
	}
	for name, bad := range map[string][]string{
		"wildcard":            {"*"},
		"wildcard among good": {"https://a.example", "*"},
		"path":                {"https://a.example/app"},
		"trailing slash":      {"https://a.example/"},
		"no scheme":           {"a.example"},
		"wrong scheme":        {"ftp://a.example"},
		"credentials in url":  {"https://user:pw@a.example"},
		"query":               {"https://a.example?x=1"},
		"empty entry":         {""},
	} {
		if err := validateCORSOrigins(bad); err == nil {
			t.Errorf("%s: accepted %v", name, bad)
		}
	}
}
