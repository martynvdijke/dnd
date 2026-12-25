package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"villum/db"
	"villum/ent"
	"villum/ent/campaigntodo"
)

// mcpCampaignTodosToolDefinitions returns the MCP tool definitions for
// campaign todos. Update and delete tools are generated from mcpEntitySpecs.
func mcpCampaignTodosToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_campaign_todos",
			"description": "List shared campaign todos for campaigns the primary user owns or plays in, with title, notes, done state, due date and sort order. Filter by campaign and/or is_done; without a campaign filter, lists across all owned/member campaigns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only todos in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"is_done":     map[string]any{"type": "boolean", "description": "Only todos with this done state."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_campaign_todo",
			"description": "Create a shared todo in a campaign the primary user owns or plays in. Returns the created todo.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":       map[string]any{"type": "string", "description": "Todo title (required)."},
				"notes":       map[string]any{"type": "string", "description": "Todo notes."},
				"due_date":    map[string]any{"type": "string", "description": "Due date as YYYY-MM-DD."},
				"sort_order":  map[string]any{"type": "integer", "description": "Sort order (default 0)."},
			}, "title"),
		},
	}
}

// mcpCampaignTodosCallTool dispatches the campaign-todos lane's MCP tools.
func mcpCampaignTodosCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	switch name {
	case "list_campaign_todos":
		v, err := h.mcpListCampaignTodos(ctx, userID, rawArgs)
		return v, true, err
	case "create_campaign_todo":
		v, err := h.mcpCreateCampaignTodo(ctx, userID, rawArgs)
		return v, true, err
	}
	return nil, false, nil
}

type mcpCampaignTodo struct {
	ID           int64  `json:"id"`
	CampaignID   int64  `json:"campaign_id"`
	CampaignName string `json:"campaign_name,omitempty"`
	Title        string `json:"title"`
	Notes        string `json:"notes"`
	IsDone       bool   `json:"is_done"`
	DueDate      string `json:"due_date"`
	SortOrder    int    `json:"sort_order"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func mcpTodoFromEnt(t *ent.CampaignTodo, campaignName string) mcpCampaignTodo {
	return mcpCampaignTodo{
		ID:           t.ID,
		CampaignID:   t.CampaignID,
		CampaignName: campaignName,
		Title:        t.Title,
		Notes:        t.Notes,
		IsDone:       t.IsDone,
		DueDate:      t.DueDate,
		SortOrder:    t.SortOrder,
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
}

func (h *MCPHandler) mcpListCampaignTodos(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		IsDone     *bool  `json:"is_done"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, names, err := h.mcpCampaignScope(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"todos": []mcpCampaignTodo{}, "count": 0}, nil
	}
	q := db.Client.CampaignTodo.Query().Where(campaigntodo.CampaignIDIn(ids...))
	if args.IsDone != nil {
		q = q.Where(campaigntodo.IsDone(*args.IsDone))
	}
	rows, err := q.All(ctx)
	if err != nil {
		log.Printf("mcp: list_campaign_todos: %v", err)
		return nil, fmt.Errorf("failed to query campaign todos")
	}
	items := make([]mcpCampaignTodo, 0, len(rows))
	for _, row := range rows {
		items = append(items, mcpTodoFromEnt(row, names[row.CampaignID]))
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].IsDone != items[j].IsDone {
			return !items[i].IsDone
		}
		if items[i].SortOrder != items[j].SortOrder {
			return items[i].SortOrder < items[j].SortOrder
		}
		return items[i].ID < items[j].ID
	})
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{
		"todos": items,
		"count": len(items),
	}, nil
}

func (h *MCPHandler) mcpCreateCampaignTodo(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Title      string `json:"title"`
		Notes      string `json:"notes"`
		DueDate    string `json:"due_date"`
		SortOrder  int    `json:"sort_order"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if args.CampaignID <= 0 && strings.TrimSpace(args.Campaign) == "" {
		return nil, fmt.Errorf("provide either campaign_id or campaign")
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if ok, err := isCampaignMemberForUser(ctx, userID, ca.ID); err != nil {
		return nil, fmt.Errorf("failed to check campaign access")
	} else if !ok {
		return nil, fmt.Errorf("forbidden: campaign membership required")
	}
	dueDate, err := normalizeCampaignQuestDueDate(args.DueDate)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	t, err := db.Client.CampaignTodo.Create().
		SetCampaignID(ca.ID).
		SetTitle(title).
		SetNotes(args.Notes).
		SetIsDone(false).
		SetDueDate(dueDate).
		SetSortOrder(args.SortOrder).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_campaign_todo: %v", err)
		return nil, fmt.Errorf("failed to create campaign todo")
	}
	return mcpTodoFromEnt(t, ca.Name), nil
}
