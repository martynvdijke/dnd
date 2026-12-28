package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/middleware"
)

// ListAuditLog serves GET /api/admin/audit-log: newest-first paginated audit
// trail with optional filters actor, action, entity_type, entity_id, ip,
// status, from, to, limit and offset. Admin-only via the admin route group.
func ListAuditLog(c *gin.Context) {
	limit := 100
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
		if n > 500 {
			n = 500
		}
		limit = n
	}
	offset := 0
	if v := strings.TrimSpace(c.Query("offset")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
		offset = n
	}
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	if status != "" && status != "success" && status != "failure" && status != "denied" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	filter := middleware.AuditFilter{
		Actor:      strings.TrimSpace(c.Query("actor")),
		Action:     strings.TrimSpace(c.Query("action")),
		EntityType: strings.TrimSpace(c.Query("entity_type")),
		EntityID:   strings.TrimSpace(c.Query("entity_id")),
		IP:         strings.TrimSpace(c.Query("ip")),
		Status:     status,
		From:       strings.TrimSpace(c.Query("from")),
		To:         strings.TrimSpace(c.Query("to")),
		Limit:      limit,
		Offset:     offset,
	}
	entries, total, err := db.ListAudit(c.Request.Context(), filter)
	if err != nil {
		if strings.Contains(err.Error(), "invalid date") || strings.Contains(err.Error(), "invalid timestamp") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"entries": entries,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}
