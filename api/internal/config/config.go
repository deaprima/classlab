package config

import (
	"errors"
	"fmt"
	"math"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv             string
	Port               string
	LogLevel           string
	DatabaseURL        string
	JWTSecret          string
	JWTAccessExpiry    time.Duration
	RefreshTokenExpiry time.Duration
	CookieSecure       bool
	Argon2MemoryKiB    uint32
	Argon2Iterations   uint32
	Argon2Parallelism  uint8
	CORSAllowedOrigins []string
	TrustedProxies     []netip.Prefix
	UploadDir          string
	SSEHeartbeat       time.Duration
	DBLockTimeout      time.Duration
	DevClockStart      time.Time

	Business Business
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	return load(os.Getenv)
}

// load stops on a malformed value instead of using the default: a typo in COOKIE_SECURE must not
// silently change how sessions work.
func load(get func(string) string) (*Config, error) {
	r := envReader{get: get}
	argonMemory := r.integer("ARGON2_MEMORY_KIB", 19*1024)
	argonIterations := r.integer("ARGON2_ITERATIONS", 2)
	argonParallelism := r.integer("ARGON2_PARALLELISM", 1)

	cfg := &Config{
		AppEnv:             r.str("APP_ENV", "development"),
		Port:               r.str("PORT", "8080"),
		LogLevel:           r.str("LOG_LEVEL", "info"),
		DatabaseURL:        r.str("DATABASE_URL", ""),
		JWTSecret:          r.str("JWT_SECRET", ""),
		JWTAccessExpiry:    r.goDuration("JWT_ACCESS_EXPIRY", 15*time.Minute),
		RefreshTokenExpiry: r.goDuration("REFRESH_TOKEN_EXPIRY", 7*24*time.Hour),
		CookieSecure:       r.boolean("COOKIE_SECURE", false),
		CORSAllowedOrigins: getStringSliceEnv(get, "CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173"}),
		UploadDir:          r.str("UPLOAD_DIR", "./uploads"),
		SSEHeartbeat:       r.goDuration("SSE_HEARTBEAT", 25*time.Second),
		DBLockTimeout:      r.goDuration("DB_LOCK_TIMEOUT", 5*time.Second),
	}
	if len(r.errs) > 0 {
		return nil, fmt.Errorf("invalid settings: %w", errors.Join(r.errs...))
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL must be specified")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET must be specified")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters long")
	}
	if cfg.JWTAccessExpiry <= 0 || cfg.RefreshTokenExpiry <= 0 {
		return nil, fmt.Errorf("JWT_ACCESS_EXPIRY and REFRESH_TOKEN_EXPIRY must be positive")
	}

	if argonMemory < 8 || int64(argonMemory) > math.MaxUint32 || argonIterations < 1 || int64(argonIterations) > math.MaxUint32 ||
		argonParallelism < 1 || argonParallelism > math.MaxUint8 {
		return nil, fmt.Errorf("ARGON2_* parameters are out of range")
	}
	cfg.Argon2MemoryKiB = uint32(argonMemory)
	cfg.Argon2Iterations = uint32(argonIterations)
	cfg.Argon2Parallelism = uint8(argonParallelism)

	if cfg.AppEnv == "production" && !cfg.CookieSecure {
		return nil, fmt.Errorf("COOKIE_SECURE must be true when APP_ENV=production")
	}

	if cfg.UploadDir == "" {
		return nil, fmt.Errorf("UPLOAD_DIR must be set")
	}
	if cfg.SSEHeartbeat < time.Second {
		return nil, fmt.Errorf("SSE_HEARTBEAT must be at least 1s")
	}
	if cfg.DBLockTimeout < 100*time.Millisecond {
		return nil, fmt.Errorf("DB_LOCK_TIMEOUT must be at least 100ms")
	}
	if err := validateCORSOrigins(cfg.CORSAllowedOrigins); err != nil {
		return nil, err
	}
	proxies, err := parseTrustedProxies(getStringSliceEnv(get, "TRUSTED_PROXIES", nil))
	if err != nil {
		return nil, err
	}
	cfg.TrustedProxies = proxies
	if cfg.DevClockStart, err = parseDevClockStart(get("DEV_CLOCK_START"), cfg.AppEnv); err != nil {
		return nil, err
	}
	business, err := loadBusiness(get)
	if err != nil {
		return nil, fmt.Errorf("invalid business settings: %w", err)
	}
	cfg.Business = business

	return cfg, nil
}

func (r *envReader) str(key, def string) string {
	if v := r.get(key); v != "" {
		return v
	}
	return def
}

func (r *envReader) boolean(key string, def bool) bool {
	v := r.get(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("%s: %q is not true or false", key, v))
		return def
	}
	return b
}

func (r *envReader) goDuration(key string, def time.Duration) time.Duration {
	v := r.get(key)
	if v == "" {
		return def
	}
	if days, ok := strings.CutSuffix(v, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil {
			return time.Duration(n) * 24 * time.Hour
		}
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("%s: %q is not a duration such as 15m, 25s or 7d", key, v))
		return def
	}
	return d
}

func getStringSliceEnv(get func(string) string, key string, defaultVal []string) []string {
	if val := get(key); val != "" {
		parts := strings.Split(val, ",")
		var cleaned []string
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				cleaned = append(cleaned, trimmed)
			}
		}
		if len(cleaned) > 0 {
			return cleaned
		}
	}
	return defaultVal
}

func parseTrustedProxies(entries []string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, e := range entries {
		if p, err := netip.ParsePrefix(e); err == nil {
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(e)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES entry %q must be an IP address or a CIDR range", e)
		}
		out = append(out, netip.PrefixFrom(a, a.BitLen()))
	}
	return out, nil
}

// parseDevClockStart refuses production, where a moved clock would expire bookings and tokens at
// the wrong time.
func parseDevClockStart(val, appEnv string) (time.Time, error) {
	if val == "" {
		return time.Time{}, nil
	}
	if appEnv == "production" {
		return time.Time{}, fmt.Errorf("DEV_CLOCK_START must not be set when APP_ENV=production")
	}
	t, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return time.Time{}, fmt.Errorf("DEV_CLOCK_START %q must be an RFC 3339 time such as 2026-10-26T08:50:00+07:00", val)
	}
	return t, nil
}

// validateCORSOrigins refuses a wildcard, because every response allows credentials.
func validateCORSOrigins(origins []string) error {
	for _, o := range origins {
		if o == "*" {
			return fmt.Errorf("CORS_ALLOWED_ORIGINS must list explicit origins; \"*\" is not allowed because credentials are enabled")
		}
		u, err := url.Parse(o)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return fmt.Errorf("CORS_ALLOWED_ORIGINS entry %q must look like https://host[:port] with no path", o)
		}
	}
	return nil
}
