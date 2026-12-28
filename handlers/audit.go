package handlers

import (
	"strconv"
	"strings"
)

// formatInt64 renders an id for audit snapshot fields.
func formatInt64(v int64) string {
	if v == 0 {
		return ""
	}
	return strconv.FormatInt(v, 10)
}

// truncateAuditValue bounds a snapshot string before it reaches the audit store.
func truncateAuditValue(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}
