package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"villum/middleware"
)

// RecordAudit persists one append-only audit row. Metadata is sanitised and
// JSON-encoded; secret-bearing keys are dropped before they reach the database.
func RecordAudit(ctx context.Context, e middleware.AuditEntry) (int64, error) {
	if DB == nil {
		return 0, errors.New("audit: database not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().UTC().Format(middleware.AuditTimeFormat)
	}
	if e.Outcome == "" {
		e.Outcome = middleware.OutcomeForStatus(e.HTTPStatus)
	}
	if e.ActorType == "" {
		e.ActorType = "anonymous"
	}
	if e.AuthMethod == "" {
		e.AuthMethod = "none"
	}
	meta := middleware.SanitizeAuditMetadata(e.Metadata)
	metaJSON := "{}"
	if len(meta) > 0 {
		b, err := json.Marshal(meta)
		if err != nil {
			return 0, fmt.Errorf("audit metadata: %w", err)
		}
		if len(b) > 64*1024 {
			metaJSON = `{"truncated":true}`
		} else {
			metaJSON = string(b)
		}
	}
	res, err := DB.ExecContext(ctx,
		`INSERT INTO audit_log (
			created_at, actor_type, actor_id, actor_username, actor_role, auth_method,
			ip, user_agent, action, entity_type, entity_id, summary, metadata, outcome, http_status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.CreatedAt, truncateAuditField(e.ActorType, 50), truncateAuditField(e.ActorID, 120),
		truncateAuditField(e.ActorUsername, 200), truncateAuditField(e.ActorRole, 50),
		truncateAuditField(e.AuthMethod, 50), truncateAuditField(e.IP, 100),
		truncateAuditField(e.UserAgent, 300), truncateAuditField(e.Action, 200),
		truncateAuditField(e.EntityType, 100), truncateAuditField(e.EntityID, 120),
		truncateAuditField(e.Summary, 500), metaJSON, truncateAuditField(e.Outcome, 20), e.HTTPStatus,
	)
	if err != nil {
		return 0, fmt.Errorf("insert audit_log: %w", err)
	}
	return res.LastInsertId()
}

func truncateAuditField(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func escapeAuditLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// normalizeAuditBound converts a YYYY-MM-DD or RFC3339 bound to the fixed
// audit timestamp format. endOfDay expands a bare date to 23:59:59.999Z.
func normalizeAuditBound(v string, endOfDay bool) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	if len(v) == 10 {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return "", fmt.Errorf("invalid date %q: %w", v, err)
		}
		if endOfDay {
			t = t.Add(24*time.Hour - time.Millisecond)
		}
		return t.UTC().Format(middleware.AuditTimeFormat), nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.UTC().Format(middleware.AuditTimeFormat), nil
		}
	}
	return "", fmt.Errorf("invalid timestamp %q", v)
}

// ListAudit returns audit rows newest-first matching the filter plus the total
// count before limit/offset. Raw parameterized SQL is used per the data-access
// ADR (read-heavy projection over an append-only table).
func ListAudit(ctx context.Context, f middleware.AuditFilter) ([]middleware.AuditEntry, int, error) {
	if DB == nil {
		return nil, 0, errors.New("audit: database not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	var clauses []string
	var args []any
	if actor := strings.TrimSpace(f.Actor); actor != "" {
		pat := "%" + escapeAuditLike(actor) + "%"
		clauses = append(clauses, `(actor_username LIKE ? ESCAPE '\' OR actor_id LIKE ? ESCAPE '\')`)
		args = append(args, pat, pat)
	}
	if action := strings.TrimSpace(f.Action); action != "" {
		action = strings.TrimSuffix(action, "*")
		clauses = append(clauses, `action LIKE ? ESCAPE '\'`)
		args = append(args, escapeAuditLike(action)+"%")
	}
	if et := strings.TrimSpace(f.EntityType); et != "" {
		clauses = append(clauses, `entity_type = ?`)
		args = append(args, et)
	}
	if eid := strings.TrimSpace(f.EntityID); eid != "" {
		clauses = append(clauses, `entity_id = ?`)
		args = append(args, eid)
	}
	if ip := strings.TrimSpace(f.IP); ip != "" {
		clauses = append(clauses, `ip = ?`)
		args = append(args, ip)
	}
	if st := strings.ToLower(strings.TrimSpace(f.Status)); st != "" {
		clauses = append(clauses, `outcome = ?`)
		args = append(args, st)
	}
	from, err := normalizeAuditBound(f.From, false)
	if err != nil {
		return nil, 0, err
	}
	if from != "" {
		clauses = append(clauses, `created_at >= ?`)
		args = append(args, from)
	}
	to, err := normalizeAuditBound(f.To, true)
	if err != nil {
		return nil, 0, err
	}
	if to != "" {
		clauses = append(clauses, `created_at <= ?`)
		args = append(args, to)
	}
	where := ""
	if len(clauses) > 0 {
		where = " WHERE " + strings.Join(clauses, " AND ")
	}

	var total int
	if err := DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM audit_log"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit_log: %w", err)
	}

	query := `SELECT id, created_at, actor_type, actor_id, actor_username, actor_role,
		auth_method, ip, user_agent, action, entity_type, entity_id, summary,
		metadata, outcome, http_status
		FROM audit_log` + where + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	qargs := append(append([]any{}, args...), limit, offset)
	rows, err := DB.QueryContext(ctx, query, qargs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query audit_log: %w", err)
	}
	defer rows.Close()

	entries := make([]middleware.AuditEntry, 0)
	for rows.Next() {
		var e middleware.AuditEntry
		var meta sql.NullString
		if err := rows.Scan(&e.ID, &e.CreatedAt, &e.ActorType, &e.ActorID, &e.ActorUsername,
			&e.ActorRole, &e.AuthMethod, &e.IP, &e.UserAgent, &e.Action, &e.EntityType,
			&e.EntityID, &e.Summary, &meta, &e.Outcome, &e.HTTPStatus); err != nil {
			return nil, 0, fmt.Errorf("scan audit_log: %w", err)
		}
		if meta.Valid && strings.TrimSpace(meta.String) != "" && meta.String != "{}" {
			var m map[string]any
			if err := json.Unmarshal([]byte(meta.String), &m); err == nil && len(m) > 0 {
				e.Metadata = m
			}
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate audit_log: %w", err)
	}
	return entries, total, nil
}
