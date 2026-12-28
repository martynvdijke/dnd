package db

import (
	"context"
	"strings"
	"testing"

	"villum/middleware"
)

func TestAuditLogMigrationAndStore(t *testing.T) {
	if err := Init(":memory:"); err != nil {
		t.Fatalf("init: %v", err)
	}
	defer Close()

	if DB == nil {
		t.Fatal("DB nil")
	}
	// Table and indexes exist after migration 074.
	for _, idx := range []string{
		"idx_audit_log_created_at", "idx_audit_log_actor_username", "idx_audit_log_actor_id",
		"idx_audit_log_action", "idx_audit_log_entity", "idx_audit_log_ip",
	} {
		var name string
		if err := DB.QueryRow("SELECT name FROM sqlite_master WHERE type='index' AND name=?", idx).Scan(&name); err != nil {
			t.Errorf("index %s missing: %v", idx, err)
		}
	}

	ctx := context.Background()
	id1, err := RecordAudit(ctx, middleware.AuditEntry{
		ActorType: "admin", ActorID: "7", ActorUsername: "alice", ActorRole: "admin",
		AuthMethod: "session", IP: "203.0.113.5", UserAgent: "TestAgent/1.0",
		Action: "play.create", EntityType: "play", EntityID: "42", Summary: "alice created play #42",
		Metadata: map[string]any{
			"game": "Catan", "count": 2,
			"password": "hunter2", "access_token": "vlt_secret", "nested": map[string]any{
				"api_key": "sk-live-123", "safe": "ok", "cookie": "sid=abc",
			},
		},
		Outcome: "success", HTTPStatus: 201,
	})
	if err != nil || id1 == 0 {
		t.Fatalf("record 1: id=%d err=%v", id1, err)
	}
	// A failure row with a different actor/action/ip.
	_, err = RecordAudit(ctx, middleware.AuditEntry{
		ActorType: "anonymous", ActorUsername: "ghost", AuthMethod: "password",
		IP: "198.51.100.9", Action: "auth.login.failure", Outcome: "failure", HTTPStatus: 401,
		Metadata: map[string]any{"reason": "invalid_credentials", "password": "wrong"},
	})
	if err != nil {
		t.Fatalf("record 2: %v", err)
	}

	// Raw stored metadata must not contain any secret value.
	var storedMeta string
	if err := DB.QueryRow("SELECT metadata FROM audit_log WHERE id = ?", id1).Scan(&storedMeta); err != nil {
		t.Fatalf("scan metadata: %v", err)
	}
	for _, secret := range []string{"hunter2", "vlt_secret", "sk-live-123", "sid=abc", "password", "access_token", "api_key", "cookie"} {
		if strings.Contains(storedMeta, secret) {
			t.Errorf("stored metadata leaked %q: %s", secret, storedMeta)
		}
	}
	if !strings.Contains(storedMeta, "Catan") || !strings.Contains(storedMeta, `"safe":"ok"`) {
		t.Errorf("safe metadata lost: %s", storedMeta)
	}

	// Unfiltered list is newest first with total.
	entries, total, err := ListAudit(ctx, middleware.AuditFilter{})
	if err != nil || total != 2 || len(entries) != 2 {
		t.Fatalf("list all: total=%d len=%d err=%v", total, len(entries), err)
	}
	if entries[0].Action != "auth.login.failure" || entries[1].Action != "play.create" {
		t.Fatalf("expected newest first, got %s then %s", entries[0].Action, entries[1].Action)
	}
	if entries[1].ActorUsername != "alice" || entries[1].IP != "203.0.113.5" || entries[1].HTTPStatus != 201 {
		t.Errorf("field snapshot mismatch: %+v", entries[1])
	}
	if entries[1].Metadata["game"] != "Catan" {
		t.Errorf("metadata round-trip failed: %#v", entries[1].Metadata)
	}

	cases := []struct {
		name   string
		filter middleware.AuditFilter
		want   int
	}{
		{"actor", middleware.AuditFilter{Actor: "ali"}, 1},
		{"actor_id", middleware.AuditFilter{Actor: "7"}, 1},
		{"action prefix", middleware.AuditFilter{Action: "auth.login"}, 1},
		{"action exact", middleware.AuditFilter{Action: "play.create"}, 1},
		{"entity", middleware.AuditFilter{EntityType: "play", EntityID: "42"}, 1},
		{"entity wrong id", middleware.AuditFilter{EntityType: "play", EntityID: "99"}, 0},
		{"ip", middleware.AuditFilter{IP: "198.51.100.9"}, 1},
		{"status", middleware.AuditFilter{Status: "failure"}, 1},
		{"date range excludes", middleware.AuditFilter{From: "2099-01-01"}, 0},
		{"date range includes today", middleware.AuditFilter{From: "2020-01-01", To: "2099-12-31"}, 2},
		{"limit", middleware.AuditFilter{Limit: 1}, 1},
		{"offset", middleware.AuditFilter{Limit: 1, Offset: 1}, 1},
	}
	for _, tc := range cases {
		got, gotTotal, err := ListAudit(ctx, tc.filter)
		if err != nil {
			t.Errorf("%s: err=%v", tc.name, err)
			continue
		}
		if len(got) != tc.want {
			t.Errorf("%s: got %d rows, want %d", tc.name, len(got), tc.want)
		}
		if tc.name != "limit" && tc.name != "offset" && gotTotal != tc.want {
			t.Errorf("%s: total got %d want %d", tc.name, gotTotal, tc.want)
		}
	}
	if _, _, err := ListAudit(ctx, middleware.AuditFilter{From: "not-a-date"}); err == nil {
		t.Error("expected error for invalid from date")
	}
}
