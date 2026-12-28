package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type auditLogEntry struct {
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

type auditLogResponse struct {
	Entries []auditLogEntry `json:"entries"`
	Total   int             `json:"total"`
	Limit   int             `json:"limit"`
	Offset  int             `json:"offset"`
}

func fetchAudit(t *testing.T, tc *testClient, query string) auditLogResponse {
	t.Helper()
	w := tc.get("/api/admin/audit-log"+query, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/audit-log%s -> %d: %s", query, w.Code, w.Body.String())
	}
	var resp auditLogResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode audit response: %v body=%s", err, w.Body.String())
	}
	return resp
}

func TestAuditTrailEndToEnd(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)

	// ── Auth failure is audited explicitly with attempted username, no password.
	ghost := newTestClient()
	w := ghost.post("/api/login", map[string]any{"username": "audit-e2e-ghost", "password": "e2e-wrong-password"})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected failed login 401, got %d", w.Code)
	}
	failResp := fetchAudit(t, tc, "?action=auth.login.failure&actor=audit-e2e-ghost&limit=10")
	if failResp.Total < 1 || len(failResp.Entries) < 1 {
		t.Fatalf("failed login not audited: %+v", failResp)
	}
	fail := failResp.Entries[0]
	if fail.ActorUsername != "audit-e2e-ghost" || fail.Outcome != "failure" || fail.AuthMethod != "password" || fail.IP == "" {
		t.Errorf("failed login snapshot wrong: %+v", fail)
	}
	if strings.Contains(fail.Summary, "e2e-wrong-password") {
		t.Errorf("password leaked into summary: %s", fail.Summary)
	}
	raw, _ := json.Marshal(fail.Metadata)
	if strings.Contains(string(raw), "e2e-wrong-password") || strings.Contains(string(raw), `"password":`) {
		t.Errorf("password leaked into metadata: %s", raw)
	}

	// ── Admin login success is audited (setupAdmin already signed in as admin).
	loginResp := fetchAudit(t, tc, "?action=auth.login.success&actor=admin&limit=5")
	if loginResp.Total < 1 {
		t.Fatalf("admin login success not audited")
	}
	login := loginResp.Entries[0]
	if login.Outcome != "success" || login.AuthMethod != "password" || login.ActorUsername != "admin" || login.IP == "" {
		t.Errorf("login success snapshot wrong: %+v", login)
	}

	// ── Explicit business mutation: create API token through the real router.
	tokenName := "audit-e2e-token"
	w = tc.post("/api/tokens", map[string]any{"name": tokenName})
	if w.Code != http.StatusCreated {
		t.Fatalf("create token -> %d: %s", w.Code, w.Body.String())
	}
	var tok struct {
		ID     int64  `json:"id"`
		Token  string `json:"token"`
		Prefix string `json:"prefix"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &tok); err != nil {
		t.Fatalf("decode token: %v", err)
	}
	if tok.ID == 0 || tok.Token == "" {
		t.Fatalf("unexpected token response: %s", w.Body.String())
	}

	tokenResp := fetchAudit(t, tc, "?action=auth.token.create&entity_type=token&entity_id="+itoaTest(tok.ID)+"&limit=10")
	if tokenResp.Total != 1 || len(tokenResp.Entries) != 1 {
		t.Fatalf("expected exactly 1 explicit token audit row (no double-audit), got %+v", tokenResp)
	}
	e := tokenResp.Entries[0]
	if e.ActorUsername != "admin" || e.ActorRole != "admin" || e.ActorType != "admin" || e.Outcome != "success" {
		t.Errorf("token audit actor/outcome wrong: %+v", e)
	}
	if e.EntityType != "token" || e.EntityID != itoaTest(tok.ID) || e.HTTPStatus != http.StatusCreated {
		t.Errorf("token audit entity/status wrong: %+v", e)
	}
	if e.IP == "" || e.AuthMethod == "" || e.CreatedAt == "" {
		t.Errorf("token audit ip/auth/created missing: %+v", e)
	}
	metaJSON, _ := json.Marshal(e.Metadata)
	if strings.Contains(string(metaJSON), tok.Token) {
		t.Errorf("token secret leaked into audit metadata: %s", metaJSON)
	}
	if e.Metadata["name"] != tokenName {
		t.Errorf("safe metadata missing token name: %#v", e.Metadata)
	}

	// Explicit token create must not also produce a generic fallback row.
	gen := fetchAudit(t, tc, "?action=http.post./api/tokens&limit=5")
	if gen.Total != 0 {
		t.Errorf("token creation was double-audited: %+v", gen.Entries)
	}

	// ── Fallback middleware: mutation with no explicit audit still recorded.
	w = tc.put("/api/factions/999999", map[string]any{"name": "Audit E2E Faction"})
	if w.Code != http.StatusOK {
		t.Fatalf("update faction -> %d: %s", w.Code, w.Body.String())
	}
	fb := fetchAudit(t, tc, "?action=http.put./api/factions/:id&limit=5")
	if fb.Total < 1 || len(fb.Entries) < 1 {
		t.Fatalf("fallback audit missing for PUT /api/factions/:id: %+v", fb)
	}
	fe := fb.Entries[0]
	if fe.ActorUsername != "admin" || fe.Outcome != "success" || fe.HTTPStatus != http.StatusOK || fe.ActorID == "" {
		t.Errorf("fallback entry actor/status wrong: %+v", fe)
	}
	if fe.Metadata["route"] != "/api/factions/:id" || fe.Metadata["method"] != "PUT" {
		t.Errorf("fallback metadata wrong: %#v", fe.Metadata)
	}

	// ── Denied mutation (CSRF) is audited as denied.
	noCSRF := newTestClient()
	noCSRF.sessionID = tc.sessionID
	noCSRF.token = tc.token
	w = noCSRF.put("/api/factions/999999", map[string]any{"name": "Denied"})
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected CSRF denial 403, got %d: %s", w.Code, w.Body.String())
	}
	denied := fetchAudit(t, tc, "?action=http.put./api/factions/:id&status=denied&limit=5")
	if denied.Total < 1 || denied.Entries[0].Outcome != "denied" || denied.Entries[0].HTTPStatus != http.StatusForbidden {
		t.Errorf("CSRF denial not audited as denied: %+v", denied)
	}

	// ── Spoofed X-Forwarded-For from an untrusted peer is ignored.
	spoofBuf, _ := json.Marshal(map[string]any{"name": "Spoof"})
	spoofReq := httptest.NewRequest(http.MethodPut, "/api/factions/999999", bytes.NewReader(spoofBuf))
	spoofReq.Header.Set("Content-Type", "application/json")
	spoofReq.AddCookie(&http.Cookie{Name: "session", Value: tc.sessionID})
	spoofReq.Header.Set("X-CSRF-Token", tc.csrf)
	spoofReq.Header.Set("Authorization", "Bearer "+tc.token)
	spoofReq.Header.Set("X-Forwarded-For", "203.0.113.250")
	spoofReq.Header.Set("User-Agent", "audit-e2e-agent/1.0")
	sw := httptest.NewRecorder()
	testRouter.ServeHTTP(sw, spoofReq)
	if sw.Code != http.StatusOK {
		t.Fatalf("spoofed request -> %d: %s", sw.Code, sw.Body.String())
	}
	if spoof := fetchAudit(t, tc, "?ip=203.0.113.250"); spoof.Total != 0 {
		t.Errorf("untrusted X-Forwarded-For was trusted: %+v", spoof.Entries)
	}
	fb2 := fetchAudit(t, tc, "?action=http.put./api/factions/:id&actor=admin&limit=1")
	if len(fb2.Entries) == 0 || fb2.Entries[0].UserAgent != "audit-e2e-agent/1.0" {
		t.Errorf("fallback entry user agent / newest ordering wrong: %+v", fb2.Entries)
	}
	if fb2.Entries[0].IP == "203.0.113.250" {
		t.Errorf("audit stored spoofed IP")
	}

	// ── Admin query API filters + pagination.
	filtered := fetchAudit(t, tc, "?actor=admin&action=http.put.&entity_type=&ip=&status=success&limit=1&offset=0")
	if filtered.Total < 1 || len(filtered.Entries) != 1 || filtered.Limit != 1 {
		t.Errorf("filtered pagination wrong: %+v", filtered)
	}
	if filtered.Entries[0].Action != "http.put./api/factions/:id" {
		t.Errorf("action prefix filter matched wrong row: %+v", filtered.Entries[0])
	}

	// Unauthenticated access to the audit API is refused.
	anon := newTestClient()
	if aw := anon.get("/api/admin/audit-log", nil); aw.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated audit API expected 401, got %d", aw.Code)
	}
}

func itoaTest(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
