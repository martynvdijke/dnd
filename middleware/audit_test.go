package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func captureAudit(t *testing.T) *[]AuditEntry {
	t.Helper()
	var got []AuditEntry
	prev := AuditSink
	AuditSink = func(_ context.Context, e AuditEntry) (int64, error) {
		got = append(got, e)
		return int64(len(got)), nil
	}
	t.Cleanup(func() { AuditSink = prev })
	return &got
}

func TestSanitizeAuditMetadataRedaction(t *testing.T) {
	in := map[string]any{
		"safe":          "hello",
		"password":      "p",
		"new_password":  "p2",
		"token":         "t",
		"token_hash":    "h",
		"cookie":        "c",
		"authorization": "Bearer abc",
		"api_key":       "k",
		"client_secret": "s",
		"session_id":    "sid",
		"bearer":        "x",
		"hint":          "vlt_abcdef123456",
		"nested":        map[string]any{"private_key": "pk", "keep": "yes", "list": []any{"ok", "vlt_zzz"}},
	}
	out := SanitizeAuditMetadata(in)
	for _, k := range []string{"password", "new_password", "token", "token_hash", "cookie", "authorization", "api_key", "client_secret", "session_id", "bearer"} {
		if _, ok := out[k]; ok {
			t.Errorf("secret key %q survived sanitisation", k)
		}
	}
	if out["safe"] != "hello" {
		t.Errorf("safe key lost: %#v", out["safe"])
	}
	if out["hint"] != "[redacted]" {
		t.Errorf("token-shaped value not redacted: %#v", out["hint"])
	}
	nested := out["nested"].(map[string]any)
	if _, ok := nested["private_key"]; ok {
		t.Error("nested private_key survived")
	}
	if nested["keep"] != "yes" {
		t.Errorf("nested safe value lost: %#v", nested)
	}
	list := nested["list"].([]any)
	if list[0] != "ok" || list[1] != "[redacted]" {
		t.Errorf("nested list redaction wrong: %#v", list)
	}
}

func TestAuditMiddlewareFallbackExplicitAndTrustedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	got := captureAudit(t)

	r := gin.New()
	t.Setenv("TRUSTED_PROXIES", "none")
	ConfigureTrustedProxies(r)
	r.Use(AuditMiddleware())

	auth := r.Group("/api")
	auth.Use(func(c *gin.Context) {
		c.Set("user_id", int64(12))
		c.Set("username", "alice")
		c.Set("role", "admin")
		c.Set("session_id", "sess")
		c.Set("auth_method", "oidc")
		c.Next()
	})
	auth.POST("/things/:id", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"ok": true})
	})
	auth.POST("/explicit", func(c *gin.Context) {
		RecordAudit(c, AuditEntry{
			Action: "token.create", EntityType: "token", EntityID: "9", Summary: "alice created a token",
			Metadata: map[string]any{"name": "laptop", "secret": "never-store"},
		})
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	auth.POST("/denied", func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "nope"})
	})
	auth.POST("/broken", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "boom"})
	})
	auth.GET("/read", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	do := func(method, path, body string, hdr map[string]string) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "203.0.113.9:4321"
		req.Header.Set("User-Agent", strings.Repeat("A", 400))
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}

	// Spoofed XFF from an untrusted peer must be ignored.
	do("POST", "/api/things/5", `{"x":1}`, map[string]string{"X-Forwarded-For": "1.2.3.4"})
	if len(*got) != 1 {
		t.Fatalf("expected 1 fallback entry, got %d", len(*got))
	}
	e := (*got)[0]
	if e.Action != "http.post./api/things/:id" || e.Outcome != "success" || e.HTTPStatus != 201 {
		t.Errorf("fallback entry wrong: %+v", e)
	}
	if e.ActorID != "12" || e.ActorUsername != "alice" || e.ActorRole != "admin" || e.ActorType != "admin" || e.AuthMethod != "oidc" {
		t.Errorf("actor snapshot wrong: %+v", e)
	}
	if e.IP != "203.0.113.9" {
		t.Errorf("expected RemoteAddr IP, got %q", e.IP)
	}
	if len(e.UserAgent) != 300 {
		t.Errorf("user agent should be truncated to 300, got %d", len(e.UserAgent))
	}
	if e.Metadata["route"] != "/api/things/:id" {
		t.Errorf("fallback metadata wrong: %#v", e.Metadata)
	}

	// Explicit record marks request; no second fallback row.
	do("POST", "/api/explicit", `{}`, nil)
	if len(*got) != 2 {
		t.Fatalf("explicit audit should not double-log; got %d entries", len(*got))
	}
	ex := (*got)[1]
	if ex.Action != "token.create" || ex.EntityType != "token" || ex.EntityID != "9" || ex.HTTPStatus != 200 {
		t.Errorf("explicit entry wrong: %+v", ex)
	}
	if ex.ActorUsername != "alice" || ex.AuthMethod != "oidc" || ex.IP != "203.0.113.9" {
		t.Errorf("explicit actor/IP fill wrong: %+v", ex)
	}
	if _, ok := ex.Metadata["secret"]; ok {
		t.Errorf("secret metadata stored: %#v", ex.Metadata)
	}

	// Denied and failed statuses map to outcomes.
	do("POST", "/api/denied", `{}`, nil)
	do("POST", "/api/broken", `{}`, nil)
	if len(*got) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(*got))
	}
	if (*got)[2].Outcome != "denied" || (*got)[2].HTTPStatus != 403 {
		t.Errorf("403 should be denied: %+v", (*got)[2])
	}
	if (*got)[3].Outcome != "failure" || (*got)[3].HTTPStatus != 500 {
		t.Errorf("500 should be failure: %+v", (*got)[3])
	}

	// GET is never fallback-audited.
	do("GET", "/api/read", "", nil)
	if len(*got) != 4 {
		t.Errorf("GET should not be audited, got %d entries", len(*got))
	}

	// When the peer is a configured trusted proxy, XFF is honoured.
	got2 := captureAudit(t)
	r2 := gin.New()
	t.Setenv("TRUSTED_PROXIES", "203.0.113.9")
	ConfigureTrustedProxies(r2)
	r2.Use(AuditMiddleware())
	r2.POST("/open", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	req := httptest.NewRequest("POST", "/open", nil)
	req.RemoteAddr = "203.0.113.9:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	w := httptest.NewRecorder()
	r2.ServeHTTP(w, req)
	if len(*got2) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(*got2))
	}
	if (*got2)[0].IP != "198.51.100.7" {
		t.Errorf("trusted proxy XFF not honoured, got %q", (*got2)[0].IP)
	}
	if (*got2)[0].ActorType != "anonymous" || (*got2)[0].AuthMethod != "none" {
		t.Errorf("anonymous actor wrong: %+v", (*got2)[0])
	}
}

func TestAuditLoginFailureActorFill(t *testing.T) {
	got := captureAudit(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(AuditMiddleware())
	r.POST("/api/login", func(c *gin.Context) {
		RecordAudit(c, AuditEntry{
			Action: "auth.login.failure", ActorUsername: "ghost", AuthMethod: "password",
			Outcome: "failure", HTTPStatus: http.StatusUnauthorized,
			Metadata: map[string]any{"reason": "invalid_credentials"},
		})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid"})
	})
	req := httptest.NewRequest("POST", "/api/login", nil)
	req.RemoteAddr = "198.51.100.20:1111"
	r.ServeHTTP(httptest.NewRecorder(), req)
	if len(*got) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(*got))
	}
	e := (*got)[0]
	if e.ActorType != "anonymous" || e.ActorUsername != "ghost" || e.Outcome != "failure" || e.IP != "198.51.100.20" {
		t.Errorf("login failure snapshot wrong: %+v", e)
	}
}
