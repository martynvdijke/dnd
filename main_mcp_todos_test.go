package main

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"villum/db"
)

func TestMCPCampaignTodosCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	resp := tc.post("/api/campaigns", map[string]any{
		"name": "MCP Todo Campaign", "party_name": "Todo Party", "description": "todo test campaign",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign: %d - %s", resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)

	// Another user's private campaign + todo for cross-user scoping.
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES('mcp_todo_other', 'x', 'Other', 'user')`)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES('MCP Other Todo Campaign', ?)`, otherUID)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaign_todos(campaign_id, title, notes, is_done, due_date, sort_order, created_at, updated_at) VALUES(?, 'Secret Other Todo', 'hidden', 0, '', 0, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, otherCampID)
	if err != nil {
		t.Fatalf("insert other todo: %v", err)
	}
	otherTodoID, _ := res.LastInsertId()

	// ── create_campaign_todo ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{
		"campaign_id": camp.ID,
		"title":       "  Prep the ambush  ",
		"notes":       "goblins on the bridge",
		"due_date":    "2026-12-31",
		"sort_order":  5,
	})
	if isErr {
		t.Fatalf("create_campaign_todo error: %s", text)
	}
	todoID := mcpNum(out["id"])
	if todoID <= 0 {
		t.Fatalf("create_campaign_todo missing id: %+v", out)
	}
	if out["title"] != "Prep the ambush" || out["notes"] != "goblins on the bridge" || out["due_date"] != "2026-12-31" || out["is_done"] != false {
		t.Errorf("unexpected created todo fields: %+v", out)
	}
	if mcpNum(out["campaign_id"]) != camp.ID || mcpNum(out["sort_order"]) != 5 {
		t.Errorf("unexpected created todo campaign/order: %+v", out)
	}
	if out["created_at"] == "" || out["updated_at"] == "" {
		t.Errorf("create_campaign_todo timestamps missing: %+v", out)
	}

	// Create by campaign name, second open todo with lower sort order.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{
		"campaign":   "MCP Todo Campaign",
		"title":      "Buy rope",
		"sort_order": 1,
	})
	if isErr {
		t.Fatalf("create_campaign_todo by name error: %s", text)
	}
	secondTodoID := mcpNum(out["id"])
	if secondTodoID <= 0 || out["title"] != "Buy rope" || mcpNum(out["campaign_id"]) != camp.ID {
		t.Errorf("unexpected todo by campaign name: %+v", out)
	}

	// ── list_campaign_todos ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_campaign_todos error: %s", text)
	}
	todos := mcpMapSlice(t, out["todos"])
	if mcpNum(out["count"]) != int64(len(todos)) || len(todos) != 2 {
		t.Fatalf("list_campaign_todos = %+v, want 2", out)
	}
	if mcpNum(todos[0]["id"]) != secondTodoID || mcpNum(todos[1]["id"]) != todoID {
		t.Errorf("list_campaign_todos ordering = %+v, want sort_order asc", todos)
	}
	if todos[0]["campaign_name"] != "MCP Todo Campaign" {
		t.Errorf("list_campaign_todos campaign_name = %v", todos[0]["campaign_name"])
	}

	// Filter by is_done.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": camp.ID, "is_done": false})
	if isErr {
		t.Fatalf("list_campaign_todos is_done=false error: %s", text)
	}
	if got := len(mcpMapSlice(t, out["todos"])); got != 2 {
		t.Errorf("list_campaign_todos is_done=false count = %d, want 2", got)
	}

	// ── update_campaign_todo (generated CRUD) ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "update_campaign_todo", map[string]any{
		"id":      todoID,
		"is_done": true,
		"notes":   "ambush prepared",
		"title":   "Prep the ambush (done)",
	})
	if isErr {
		t.Fatalf("update_campaign_todo error: %s", text)
	}
	if out["ok"] != true || mcpNum(out["id"]) != todoID {
		t.Errorf("unexpected update_campaign_todo result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_campaign_todos after update error: %s", text)
	}
	todos = mcpMapSlice(t, out["todos"])
	if len(todos) != 2 {
		t.Fatalf("list_campaign_todos after update = %+v, want 2", todos)
	}
	// Done todo sorts after open todos.
	if mcpNum(todos[1]["id"]) != todoID || todos[1]["is_done"] != true || todos[1]["title"] != "Prep the ambush (done)" || todos[1]["notes"] != "ambush prepared" {
		t.Errorf("unexpected updated todo ordering/fields: %+v", todos)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": camp.ID, "is_done": true})
	if isErr {
		t.Fatalf("list_campaign_todos is_done=true error: %s", text)
	}
	doneTodos := mcpMapSlice(t, out["todos"])
	if len(doneTodos) != 1 || mcpNum(doneTodos[0]["id"]) != todoID {
		t.Errorf("list_campaign_todos is_done=true = %+v, want only %d", doneTodos, todoID)
	}

	// ── Validation ──
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{"campaign_id": camp.ID, "title": "   "}); !isErr || !strings.Contains(text, "title is required") {
		t.Errorf("create_campaign_todo missing title: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{"campaign_id": camp.ID, "title": "Bad Date", "due_date": "12-31-2026"}); !isErr || !strings.Contains(text, "due_date must be YYYY-MM-DD") {
		t.Errorf("create_campaign_todo bad due date: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{"title": "No Campaign"}); !isErr || !strings.Contains(text, "provide either campaign_id or campaign") {
		t.Errorf("create_campaign_todo missing campaign: isErr=%v text=%q", isErr, text)
	}

	// ── Cross-user scoping ──
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{"campaign_id": otherCampID, "title": "Cross-user Todo"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_todo other campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": otherCampID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_todos other campaign: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_campaign_todos unfiltered error: %s", text)
	}
	allTodos := mcpMapSlice(t, out["todos"])
	for _, item := range allTodos {
		if mcpNum(item["id"]) == otherTodoID || item["title"] == "Secret Other Todo" {
			t.Errorf("scope leak: other user's todo listed: %+v", item)
		}
	}

	// Scope as the other (non-admin) user: cannot see or mutate the admin's todos.
	t.Setenv("MCP_USER_ID", strconv.FormatInt(otherUID, 10))
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_campaign_todos as other user error: %s", text)
	}
	otherTodos := mcpMapSlice(t, out["todos"])
	if len(otherTodos) != 1 || mcpNum(otherTodos[0]["id"]) != otherTodoID {
		t.Errorf("other user's todos = %+v, want only %d", otherTodos, otherTodoID)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": camp.ID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_todos admin campaign as other user: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_todo", map[string]any{"campaign_id": camp.ID, "title": "Stolen Todo"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_todo admin campaign as other user: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "update_campaign_todo", map[string]any{"id": secondTodoID, "is_done": true}); !isErr || !strings.Contains(text, "not found or access denied") {
		t.Errorf("update_campaign_todo admin todo as other user: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "delete_campaign_todo", map[string]any{"id": secondTodoID}); !isErr || !strings.Contains(text, "not found or access denied") {
		t.Errorf("delete_campaign_todo admin todo as other user: isErr=%v text=%q", isErr, text)
	}
	t.Setenv("MCP_USER_ID", "")

	// ── delete_campaign_todo (generated CRUD) ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "delete_campaign_todo", map[string]any{"id": todoID})
	if isErr {
		t.Fatalf("delete_campaign_todo error: %s", text)
	}
	if out["ok"] != true || mcpNum(out["id"]) != todoID {
		t.Errorf("unexpected delete_campaign_todo result: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_todos", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_campaign_todos after delete error: %s", text)
	}
	todos = mcpMapSlice(t, out["todos"])
	if len(todos) != 1 || mcpNum(todos[0]["id"]) != secondTodoID {
		t.Errorf("list_campaign_todos after delete = %+v, want only %d", todos, secondTodoID)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "delete_campaign_todo", map[string]any{"id": todoID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("delete_campaign_todo already deleted: isErr=%v text=%q", isErr, text)
	}
}
