package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
	"villum/middleware"
)

func auditTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.AuditMiddleware())
	return r
}

func TestHandleLoginAuditSuccessAndFailure(t *testing.T) {
	t.Setenv(middleware.PasswordFallbackEnvVar, "true")
	testutil.NewDB(t)
	defer testutil.CloseDB(t)

	seedPasswordUser(t, "auditlogin", "correct-horse-battery", "user")
	r := auditTestRouter(t)
	r.POST("/api/login", HandleLogin)

	post := func(password string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"username": "auditlogin", "password": password})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "203.0.113.77:1234"
		r.ServeHTTP(w, req)
		return w
	}

	if w := post("wrong-password-123"); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
	if w := post("correct-horse-battery"); w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	entries, total, err := db.ListAudit(context.Background(), middleware.AuditFilter{Actor: "auditlogin", Action: "auth.login", Limit: 10})
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if total != 2 || len(entries) != 2 {
		t.Fatalf("expected exactly 2 login entries (no double-audit), got total=%d len=%d: %+v", total, len(entries), entries)
	}
	byAction := map[string]middleware.AuditEntry{}
	for _, e := range entries {
		byAction[e.Action] = e
	}
	ok, okFound := byAction["auth.login.success"]
	fail, failFound := byAction["auth.login.failure"]
	if !okFound || !failFound {
		t.Fatalf("missing success/failure rows: %+v", entries)
	}
	if ok.Outcome != "success" || ok.ActorUsername != "auditlogin" || ok.AuthMethod != "password" || ok.IP != "203.0.113.77" || ok.ActorID == "" || ok.EntityType != "user" {
		t.Errorf("success row wrong: %+v", ok)
	}
	if fail.Outcome != "failure" || fail.ActorUsername != "auditlogin" || fail.HTTPStatus != 401 {
		t.Errorf("failure row wrong: %+v", fail)
	}
	// No raw password ever reaches audit storage.
	rows, err := db.DB.Query(`SELECT summary || ' ' || metadata FROM audit_log WHERE action LIKE 'auth.login.%'`)
	if err != nil {
		t.Fatalf("query raw audit: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var blob string
		if err := rows.Scan(&blob); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(blob, "correct-horse-battery") || strings.Contains(blob, "wrong-password-123") || strings.Contains(blob, `"password":`) {
			t.Errorf("audit row leaked password material: %s", blob)
		}
	}
}

func TestAdminAuditLogAPIAuthAndFilters(t *testing.T) {
	t.Setenv(middleware.PasswordFallbackEnvVar, "true")
	testutil.NewDB(t)
	defer testutil.CloseDB(t)

	oldStore := middleware.Store
	middleware.Store = middleware.NewDBSessionStore(db.DB)
	t.Cleanup(func() { middleware.Store = oldStore })

	seedPasswordUser(t, "auditadmin", "admin-password-1", "admin")
	seedPasswordUser(t, "auditplayer", "player-password-1", "user")

	ctx := context.Background()
	_, _ = db.RecordAudit(ctx, middleware.AuditEntry{
		ActorType: "user", ActorID: "50", ActorUsername: "bob", ActorRole: "user", AuthMethod: "session",
		IP: "203.0.113.50", Action: "order.create", EntityType: "order", EntityID: "12",
		Summary: "bob created order #12", Outcome: "success", HTTPStatus: 201,
		Metadata: map[string]any{"items": 2},
	})
	_, _ = db.RecordAudit(ctx, middleware.AuditEntry{
		ActorType: "admin", ActorID: "1", ActorUsername: "auditadmin", ActorRole: "admin", AuthMethod: "session",
		IP: "203.0.113.51", Action: "admin.user.delete", EntityType: "user", EntityID: "99",
		Summary: "deleted user #99", Outcome: "success", HTTPStatus: 200,
	})
	_, _ = db.RecordAudit(ctx, middleware.AuditEntry{
		ActorType: "anonymous", ActorUsername: "ghost", AuthMethod: "password",
		IP: "203.0.113.52", Action: "auth.login.failure", Outcome: "failure", HTTPStatus: 401,
	})

	r := auditTestRouter(t)
	r.POST("/api/login", HandleLogin)
	admin := r.Group("/api")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired(), middleware.APITokenRequired(), middleware.CSRFRequired())
	admin.GET("/admin/audit-log", ListAuditLog)

	login := func(username, password string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"username": username, "password": password})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}
	getAudit := func(session string, query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-log"+query, nil)
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "session", Value: session})
		}
		r.ServeHTTP(w, req)
		return w
	}

	// Unauthenticated -> 401; authenticated non-admin -> 403.
	if w := getAudit("", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauth expected 401, got %d", w.Code)
	}
	playerW := login("auditplayer", "player-password-1")
	var playerSess string
	for _, c := range playerW.Result().Cookies() {
		if c.Name == "session" {
			playerSess = c.Value
		}
	}
	if playerSess == "" {
		t.Fatalf("player login failed: %d %s", playerW.Code, playerW.Body.String())
	}
	if w := getAudit(playerSess, ""); w.Code != http.StatusForbidden {
		t.Fatalf("non-admin expected 403, got %d: %s", w.Code, w.Body.String())
	}

	adminW := login("auditadmin", "admin-password-1")
	var adminSess string
	for _, c := range adminW.Result().Cookies() {
		if c.Name == "session" {
			adminSess = c.Value
		}
	}
	if adminSess == "" {
		t.Fatalf("admin login failed: %d %s", adminW.Code, adminW.Body.String())
	}

	type auditResp struct {
		Entries []middleware.AuditEntry `json:"entries"`
		Total   int                     `json:"total"`
		Limit   int                     `json:"limit"`
		Offset  int                     `json:"offset"`
	}
	decode := func(w *httptest.ResponseRecorder) auditResp {
		t.Helper()
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		var resp auditResp
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode: %v body=%s", err, w.Body.String())
		}
		return resp
	}

	all := decode(getAudit(adminSess, "?action=order.&limit=5&offset=0"))
	if all.Total != 1 || len(all.Entries) != 1 || all.Entries[0].EntityID != "12" {
		t.Fatalf("action prefix filter failed: %+v", all)
	}
	if all.Entries[0].ActorUsername != "bob" || all.Entries[0].IP != "203.0.113.50" || all.Entries[0].Metadata["items"] != float64(2) {
		t.Errorf("entry payload wrong: %+v", all.Entries[0])
	}
	if all.Limit != 5 || all.Offset != 0 {
		t.Errorf("pagination echo wrong: %+v", all)
	}

	q := url.Values{}
	q.Set("actor", "bob")
	q.Set("entity_type", "order")
	q.Set("entity_id", "12")
	q.Set("ip", "203.0.113.50")
	q.Set("status", "success")
	q.Set("from", "2020-01-01")
	q.Set("to", "2099-12-31")
	if resp := decode(getAudit(adminSess, "?"+q.Encode())); resp.Total != 1 || len(resp.Entries) != 1 {
		t.Errorf("combined filter failed: %+v", resp)
	}
	if resp := decode(getAudit(adminSess, "?status=failure&actor=ghost")); resp.Total != 1 || resp.Entries[0].Outcome != "failure" {
		t.Errorf("failure filter failed: %+v", resp)
	}
	// Login events from the test logins are audited and filterable.
	if resp := decode(getAudit(adminSess, "?action=auth.login&actor=auditadmin")); resp.Total < 1 {
		t.Errorf("expected admin login audit row, got %+v", resp)
	}

	for _, bad := range []string{"?limit=abc", "?limit=0", "?offset=-1", "?status=bogus", "?from=nope", "?to=2026-13-40"} {
		if w := getAudit(adminSess, bad); w.Code != http.StatusBadRequest {
			t.Errorf("query %s expected 400, got %d: %s", bad, w.Code, w.Body.String())
		}
	}
}

func TestCreateTokenAuditRedaction(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	r := auditTestRouter(t)
	g := r.Group("/api")
	g.Use(func(c *gin.Context) {
		c.Set("user_id", int64(1))
		c.Set("username", "admin")
		c.Set("role", "admin")
		c.Set("session_id", "test-session")
		c.Set("auth_method", "password")
		c.Next()
	})
	g.POST("/tokens", CreateToken)

	b, _ := json.Marshal(map[string]any{"name": "laptop", "expires_in_days": 30})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/tokens", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.0.2.44:9999"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create token expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp CreateTokenResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token secret in response")
	}
	entries, total, err := db.ListAudit(context.Background(), middleware.AuditFilter{Action: "auth.token.create"})
	if err != nil || total != 1 || len(entries) != 1 {
		t.Fatalf("expected 1 token audit row, total=%d len=%d err=%v", total, len(entries), err)
	}
	e := entries[0]
	if e.EntityType != "token" || e.EntityID == "" || e.ActorUsername != "admin" || e.IP != "192.0.2.44" {
		t.Errorf("token audit snapshot wrong: %+v", e)
	}
	if e.Metadata["name"] != "laptop" || e.Metadata["prefix"] != resp.Prefix {
		t.Errorf("safe token metadata missing: %#v", e.Metadata)
	}
	rawMeta, _ := json.Marshal(e.Metadata)
	if strings.Contains(string(rawMeta), resp.Token) || strings.Contains(string(rawMeta), middleware.HashTokenSecret(resp.Token)) {
		t.Errorf("token secret/hash leaked into audit metadata: %s", rawMeta)
	}
	// The token response secret must not appear anywhere in the audit row.
	var blob string
	if err := db.DB.QueryRow(`SELECT summary || ' ' || metadata || ' ' || user_agent FROM audit_log WHERE id=?`, e.ID).Scan(&blob); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(blob, resp.Token) || strings.Contains(blob, middleware.HashTokenSecret(resp.Token)) {
		t.Errorf("token secret/hash leaked into audit row: %s", blob)
	}
}
