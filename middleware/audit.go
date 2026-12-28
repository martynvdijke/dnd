package middleware

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AuditEntry is one row of the append-only audit trail. Actor fields are
// snapshots taken at request time and never resolved by joining users, so the
// trail stays readable after an account is renamed or deleted.
type AuditEntry struct {
	ID            int64          `json:"id"`
	CreatedAt     string         `json:"created_at"`
	ActorType     string         `json:"actor_type"`
	ActorID       string         `json:"actor_id"`
	ActorUsername string         `json:"actor_username"`
	ActorRole     string         `json:"actor_role"`
	AuthMethod    string         `json:"auth_method"`
	IP            string         `json:"ip"`
	UserAgent     string         `json:"user_agent"`
	Action        string         `json:"action"`
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Summary       string         `json:"summary"`
	Metadata      map[string]any `json:"metadata"`
	Outcome       string         `json:"outcome"`
	HTTPStatus    int            `json:"http_status"`
}

// AuditFilter selects audit rows for listing, newest first.
type AuditFilter struct {
	Actor      string
	Action     string
	EntityType string
	EntityID   string
	IP         string
	Status     string
	From       string
	To         string
	Limit      int
	Offset     int
}

// AuditEntryWriter persists one audit entry. It is wired by db.Init to
// db.RecordAudit so this package stays free of a db import cycle.
type AuditEntryWriter func(ctx context.Context, e AuditEntry) (int64, error)

// AuditSink is the persistence hook used by the audit middleware and explicit
// event helpers. Nil (tests without a DB) turns auditing into a no-op.
var AuditSink AuditEntryWriter

// Audit marker key: set in the gin context once an explicit semantic record
// has been written for the request, so the fallback middleware does not add a
// second generic row.
const auditMarkedKey = "audit_log_recorded"

const (
	auditMaxUserAgent = 300
	auditMaxIP        = 100
	auditMaxSummary   = 500
	auditMaxEntityID  = 120
	auditMaxAction    = 200
	auditMaxString    = 1000
)

// AuditTimeFormat is the fixed-width UTC timestamp used for audit_log.created_at
// so lexicographic range filters match chronological order.
const AuditTimeFormat = "2006-01-02T15:04:05.000Z"

func auditNow() string { return time.Now().UTC().Format(AuditTimeFormat) }

func truncateAudit(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// OutcomeForStatus maps an HTTP status to the audit outcome vocabulary.
func OutcomeForStatus(status int) string {
	switch {
	case status == 0:
		return "success"
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return "denied"
	case status >= 400:
		return "failure"
	default:
		return "success"
	}
}

// ClientIP returns the client address for auditing. Gin's trusted-proxy rules
// are configured from TRUSTED_PROXIES in ConfigureTrustedProxies; when the
// request comes from an untrusted peer the XFF header is ignored.
func ClientIP(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	ip := strings.TrimSpace(c.ClientIP())
	if ip == "" {
		host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if err == nil {
			ip = host
		} else {
			ip = c.Request.RemoteAddr
		}
	}
	return truncateAudit(ip, auditMaxIP)
}

// ConfigureTrustedProxies restricts Gin's X-Forwarded-For trust to loopback by
// default and to the comma-separated IPs/CIDRs in TRUSTED_PROXIES. Set
// TRUSTED_PROXIES=all only when a fronting proxy is guaranteed to overwrite
// XFF. Call once while building the engine (before serving requests).
func ConfigureTrustedProxies(r *gin.Engine) {
	if r == nil {
		return
	}
	raw, ok := os.LookupEnv("TRUSTED_PROXIES")
	if !ok {
		// Default: trust only loopback proxies (same host reverse proxy).
		_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
		return
	}
	raw = strings.TrimSpace(raw)
	switch strings.ToLower(raw) {
	case "", "none":
		_ = r.SetTrustedProxies(nil)
		return
	case "all", "*":
		_ = r.SetTrustedProxies([]string{"0.0.0.0/0", "::/0"})
		return
	}
	var proxies []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			proxies = append(proxies, p)
		}
	}
	_ = r.SetTrustedProxies(proxies)
}

// auditMetadataForbiddenKey reports whether a metadata key can carry a secret.
// Keys are dropped entirely (not just masked) so a renamed field cannot leak.
func auditMetadataForbiddenKey(k string) bool {
	l := strings.ToLower(k)
	if l == "key" || l == "keys" {
		return true
	}
	for _, needle := range []string{
		"password", "passwd", "secret", "token", "cookie", "authorization",
		"api_key", "apikey", "private_key", "_key", "credential", "session",
		"hash", "bearer", "otp", "refresh", "access_key",
	} {
		if strings.Contains(l, needle) {
			return true
		}
	}
	return false
}

func auditLooksSecret(v string) bool {
	if strings.HasPrefix(v, "vlt_") || strings.HasPrefix(v, "Bearer ") ||
		strings.HasPrefix(strings.ToLower(v), "bearer ") {
		return true
	}
	return false
}

// SanitizeAuditMetadata returns a deep, allow-listed copy: keys that can carry
// secrets are removed, nested maps/slices are walked, values are truncated and
// obvious token-shaped strings are masked.
func SanitizeAuditMetadata(m map[string]any) map[string]any {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		if auditMetadataForbiddenKey(k) {
			continue
		}
		// The display prefix is a deliberate, non-secret identifier shown in
		// token listings; everything else token-shaped is masked.
		if strings.EqualFold(k, "prefix") {
			if sv, ok := v.(string); ok {
				out[k] = truncateAudit(sv, 32)
				continue
			}
		}
		out[k] = sanitizeAuditValue(v, 0)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func sanitizeAuditValue(v any, depth int) any {
	if depth > 5 {
		return "[truncated]"
	}
	switch val := v.(type) {
	case nil, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return val
	case string:
		if auditLooksSecret(val) {
			return "[redacted]"
		}
		return truncateAudit(val, auditMaxString)
	case []any:
		out := make([]any, 0, len(val))
		for _, item := range val {
			out = append(out, sanitizeAuditValue(item, depth+1))
		}
		return out
	case []string:
		out := make([]any, 0, len(val))
		for _, item := range val {
			out = append(out, sanitizeAuditValue(item, depth+1))
		}
		return out
	case map[string]any:
		return SanitizeAuditMetadata(val)
	default:
		return truncateAudit(strings.ReplaceAll(fmt.Sprint(val), "\n", " "), auditMaxString)
	}
}

// auditKindFromMethod marks request methods the fallback middleware audits.
func isAuditMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
		return true
	}
}

func actorFromGin(c *gin.Context) (actorType, actorID, username, role, authMethod string) {
	if c == nil {
		return "system", "", "", "", "none"
	}
	if uid := c.GetInt64("user_id"); uid != 0 {
		actorID = itoa64(uid)
	} else if v, ok := c.Get("user_id"); ok {
		actorID = truncateAudit(strings.TrimSpace(toString(v)), auditMaxEntityID)
	}
	if v, ok := c.Get("username"); ok {
		username = truncateAudit(toString(v), 200)
	}
	if v, ok := c.Get("role"); ok {
		role = truncateAudit(toString(v), 50)
	}
	if v, ok := c.Get("auth_method"); ok {
		authMethod = truncateAudit(toString(v), 50)
	}
	if _, ok := c.Get("api_token_id"); ok {
		// Mutating requests carry a bearer API token even when a session
		// cookie is also present; record the mechanism actually used.
		authMethod = "api_token"
	} else if authMethod == "" || authMethod == "none" {
		if _, ok := c.Get("session_id"); ok {
			authMethod = "session"
		}
	}
	if username == "" && actorID == "" {
		actorType = "anonymous"
		if authMethod == "" {
			authMethod = "none"
		}
		return
	}
	switch role {
	case "admin":
		actorType = "admin"
	default:
		actorType = "user"
	}
	return
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func toString(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case int64:
		return itoa64(s)
	case int:
		return itoa64(int64(s))
	default:
		return ""
	}
}

func fillAuditFromRequest(c *gin.Context, e *AuditEntry) {
	if c == nil {
		return
	}
	_, aid, uname, role, method := actorFromGin(c)
	if e.ActorID == "" {
		e.ActorID = aid
	}
	if e.ActorUsername == "" {
		e.ActorUsername = uname
	}
	if e.ActorRole == "" {
		e.ActorRole = role
	}
	if e.AuthMethod == "" {
		e.AuthMethod = method
	}
	if e.ActorType == "" {
		switch {
		case e.ActorRole == "admin" || role == "admin":
			e.ActorType = "admin"
		case e.ActorID != "" || uname != "":
			e.ActorType = "user"
		default:
			// Includes explicit attempted identities (e.g. failed login) with
			// no authenticated principal.
			e.ActorType = "anonymous"
		}
	}
	if e.IP == "" {
		e.IP = ClientIP(c)
	}
	if e.UserAgent == "" && c.Request != nil {
		e.UserAgent = truncateAudit(c.Request.UserAgent(), auditMaxUserAgent)
	}
}

func normalizeAuditEntry(e *AuditEntry) {
	if e == nil {
		return
	}
	if e.CreatedAt == "" {
		e.CreatedAt = auditNow()
	}
	if e.ActorType == "" {
		e.ActorType = "anonymous"
	}
	if e.AuthMethod == "" {
		e.AuthMethod = "none"
	}
	if e.Outcome == "" {
		e.Outcome = OutcomeForStatus(e.HTTPStatus)
	}
	if e.Outcome == "" {
		e.Outcome = "success"
	}
	e.Action = truncateAudit(e.Action, auditMaxAction)
	e.EntityType = truncateAudit(e.EntityType, 100)
	e.EntityID = truncateAudit(e.EntityID, auditMaxEntityID)
	e.ActorID = truncateAudit(e.ActorID, auditMaxEntityID)
	e.ActorUsername = truncateAudit(e.ActorUsername, 200)
	e.ActorRole = truncateAudit(e.ActorRole, 50)
	e.AuthMethod = truncateAudit(e.AuthMethod, 50)
	e.ActorType = truncateAudit(e.ActorType, 50)
	e.IP = truncateAudit(e.IP, auditMaxIP)
	e.UserAgent = truncateAudit(e.UserAgent, auditMaxUserAgent)
	e.Summary = truncateAudit(e.Summary, auditMaxSummary)
	e.Metadata = SanitizeAuditMetadata(e.Metadata)
}

// RecordAudit writes an explicit semantic audit row, filling actor/IP/UA from
// the gin context when the caller left them empty, and marks the request so
// AuditMiddleware does not also write a generic fallback row.
func RecordAudit(c *gin.Context, e AuditEntry) {
	fillAuditFromRequest(c, &e)
	if e.HTTPStatus == 0 && c != nil && c.Writer != nil {
		e.HTTPStatus = c.Writer.Status()
	}
	normalizeAuditEntry(&e)
	writeAuditEntry(c.Request.Context(), e)
	if c != nil {
		c.Set(auditMarkedKey, true)
	}
}

// RecordAuditDirect writes an audit row outside an HTTP request (background
// jobs, system operations). Context cancellation still bounds the write.
func RecordAuditDirect(ctx context.Context, e AuditEntry) {
	normalizeAuditEntry(&e)
	writeAuditEntry(ctx, e)
}

func writeAuditEntry(ctx context.Context, e AuditEntry) {
	if AuditSink == nil {
		return
	}
	if ctx == nil || ctx.Err() != nil {
		// The request may have been cancelled; audit is still expected.
		ctx = context.Background()
	}
	if _, err := AuditSink(ctx, e); err != nil {
		LogWarn("audit", "failed to record audit entry", "action", e.Action, "error", err)
	}
}

// AuditMiddleware is the safe fallback: every mutating request that changed
// state (or failed) gets a generic row unless an explicit RecordAudit already
// marked the request. Mounted at the engine level so public and future route
// groups are covered too; actor fields are read after the handler ran, when
// AuthRequired has populated the gin context.
func AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isAuditMethod(c.Request.Method) {
			c.Next()
			return
		}
		defer func() {
			if rec := recover(); rec != nil {
				recordFallbackAudit(c, http.StatusInternalServerError)
				panic(rec)
			}
			recordFallbackAudit(c, c.Writer.Status())
		}()
		c.Next()
	}
}

func recordFallbackAudit(c *gin.Context, status int) {
	if c.GetBool(auditMarkedKey) {
		return
	}
	route := c.FullPath()
	if route == "" {
		route = c.Request.URL.Path
	}
	action := "http." + strings.ToLower(c.Request.Method) + "." + truncateAudit(route, 180)
	e := AuditEntry{
		Action:     action,
		Outcome:    OutcomeForStatus(status),
		HTTPStatus: status,
		Metadata: map[string]any{
			"method": c.Request.Method,
			"route":  truncateAudit(route, 300),
			"status": status,
		},
	}
	fillAuditFromRequest(c, &e)
	normalizeAuditEntry(&e)
	writeAuditEntry(context.Background(), e)
	c.Set(auditMarkedKey, true)
}
