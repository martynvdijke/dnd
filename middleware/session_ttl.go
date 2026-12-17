package middleware

import (
	"log"
	"os"
	"strings"
	"time"
)

const (
	// DefaultSessionTTL is the fallback lifetime for a session when SESSION_TTL
	// is unset, invalid or non-positive: 90 days.
	DefaultSessionTTL = 90 * 24 * time.Hour
	// SessionTTLEnvVar configures the session lifetime as a Go duration
	// (for example "2160h", "720h" or "30m").
	SessionTTLEnvVar = "SESSION_TTL"
)

// SessionTTL returns the configured session lifetime. Invalid or non-positive
// values fall back to DefaultSessionTTL and log a warning rather than failing
// the process.
func SessionTTL() time.Duration {
	raw := strings.TrimSpace(os.Getenv(SessionTTLEnvVar))
	if raw == "" {
		return DefaultSessionTTL
	}
	ttl, err := time.ParseDuration(raw)
	if err != nil {
		log.Printf("Warning: invalid %s %q (%v); falling back to %s", SessionTTLEnvVar, raw, err, DefaultSessionTTL)
		return DefaultSessionTTL
	}
	if ttl <= 0 {
		log.Printf("Warning: non-positive %s %q; falling back to %s", SessionTTLEnvVar, raw, DefaultSessionTTL)
		return DefaultSessionTTL
	}
	return ttl
}

// SessionCookieMaxAge is the Set-Cookie Max-Age (in seconds) matching the
// configured session TTL. It is also used to derive the cookie Expires time.
func SessionCookieMaxAge() int {
	maxAge := int(SessionTTL() / time.Second)
	if maxAge <= 0 {
		return 1
	}
	return maxAge
}
