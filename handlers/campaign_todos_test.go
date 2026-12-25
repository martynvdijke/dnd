package handlers

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/handlers/testutil"
)

func TestCampaignTodosCRUDAndAccess(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Todo Campaign", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")

	owner := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/todos", ListCampaignTodos)
		auth.POST("/campaigns/:id/todos", CreateCampaignTodo)
	})
	player := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/todos", ListCampaignTodos)
		auth.POST("/campaigns/:id/todos", CreateCampaignTodo)
		auth.PUT("/campaign-todos/:id", UpdateCampaignTodo)
		auth.DELETE("/campaign-todos/:id", DeleteCampaignTodo)
	}, 2, "user")
	outsider := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/todos", ListCampaignTodos)
		auth.POST("/campaigns/:id/todos", CreateCampaignTodo)
		auth.PUT("/campaign-todos/:id", UpdateCampaignTodo)
		auth.DELETE("/campaign-todos/:id", DeleteCampaignTodo)
	}, 3, "user")

	// Validation.
	w := testutil.PostJSON(t, owner, "/api/campaigns/1/todos", map[string]any{"title": "   "})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/todos", map[string]any{"title": "Bad date", "due_date": "12-31-2026"})
	testutil.AssertStatus(t, w, 400)

	// Create with ordering fields.
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/todos", map[string]any{
		"title": "Second Open", "notes": "waiting", "due_date": "2026-12-31", "sort_order": 20,
	})
	testutil.AssertStatus(t, w, 201)
	var todoA map[string]any
	testutil.ParseJSON(t, w, &todoA)
	todoAID := int64(todoA["id"].(float64))
	if todoA["title"] != "Second Open" || todoA["notes"] != "waiting" || todoA["is_done"] != false ||
		todoA["due_date"] != "2026-12-31" || int(todoA["sort_order"].(float64)) != 20 ||
		todoA["campaign_id"].(float64) != 1 {
		t.Fatalf("unexpected created todo: %+v", todoA)
	}
	if todoA["created_at"] == "" || todoA["updated_at"] == "" {
		t.Fatalf("created todo timestamps missing: %+v", todoA)
	}

	w = testutil.PostJSON(t, player, "/api/campaigns/1/todos", map[string]any{
		"title": "First Open", "sort_order": 10,
	})
	testutil.AssertStatus(t, w, 201)
	var todoB map[string]any
	testutil.ParseJSON(t, w, &todoB)
	todoBID := int64(todoB["id"].(float64))

	w = testutil.PostJSON(t, player, "/api/campaigns/1/todos", map[string]any{
		"title": "Done First By Sort", "sort_order": 1,
	})
	testutil.AssertStatus(t, w, 201)
	var todoC map[string]any
	testutil.ParseJSON(t, w, &todoC)
	todoCID := int64(todoC["id"].(float64))

	// Mark C done; it should sort after open todos despite lower sort_order.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-todos/%d", todoCID), map[string]any{
		"is_done": true,
	})
	testutil.AssertStatus(t, w, 200)
	var updated map[string]any
	testutil.ParseJSON(t, w, &updated)
	if updated["is_done"] != true || updated["title"] != "Done First By Sort" {
		t.Fatalf("unexpected updated todo: %+v", updated)
	}

	// List ordering: open first, sort_order asc, id asc.
	w = testutil.Get(t, player, "/api/campaigns/1/todos")
	testutil.AssertStatus(t, w, 200)
	var list []map[string]any
	testutil.ParseJSON(t, w, &list)
	if len(list) != 3 {
		t.Fatalf("want 3 todos, got %d", len(list))
	}
	gotOrder := []int64{
		int64(list[0]["id"].(float64)),
		int64(list[1]["id"].(float64)),
		int64(list[2]["id"].(float64)),
	}
	if gotOrder[0] != todoBID || gotOrder[1] != todoAID || gotOrder[2] != todoCID {
		t.Errorf("todo order = %v, want [%d %d %d]", gotOrder, todoBID, todoAID, todoCID)
	}

	// Partial update: title/notes/due_date; invalid title and due date rejected.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-todos/%d", todoBID), map[string]any{
		"title":    "First Open Renamed",
		"notes":    "updated notes",
		"due_date": "2026-11-15",
	})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &updated)
	if updated["title"] != "First Open Renamed" || updated["notes"] != "updated notes" || updated["due_date"] != "2026-11-15" {
		t.Fatalf("unexpected partial update result: %+v", updated)
	}
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-todos/%d", todoBID), map[string]any{"title": " "})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-todos/%d", todoBID), map[string]any{"due_date": "nope"})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PutJSON(t, player, "/api/campaign-todos/99999", map[string]any{"title": "Missing"})
	testutil.AssertStatus(t, w, 404)

	// Outsider denied everywhere.
	w = testutil.Get(t, outsider, "/api/campaigns/1/todos")
	testutil.AssertStatus(t, w, 403)
	w = testutil.PostJSON(t, outsider, "/api/campaigns/1/todos", map[string]any{"title": "Nope"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.PutJSON(t, outsider, fmt.Sprintf("/api/campaign-todos/%d", todoBID), map[string]any{"is_done": true})
	testutil.AssertStatus(t, w, 403)
	w = testutil.Delete(t, outsider, fmt.Sprintf("/api/campaign-todos/%d", todoBID))
	testutil.AssertStatus(t, w, 403)

	// Delete.
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-todos/%d", todoBID))
	testutil.AssertStatus(t, w, 200)
	var del map[string]any
	testutil.ParseJSON(t, w, &del)
	if del["ok"] != true {
		t.Errorf("delete response = %+v", del)
	}
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-todos/%d", todoBID))
	testutil.AssertStatus(t, w, 404)

	w = testutil.Get(t, player, "/api/campaigns/1/todos")
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &list)
	if len(list) != 2 {
		t.Fatalf("want 2 todos after delete, got %d", len(list))
	}
}

func TestCampaignHubIncludesTodos(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedCampaign(t, 1, "Todo Hub Campaign", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")

	player := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/todos", ListCampaignTodos)
		auth.POST("/campaigns/:id/todos", CreateCampaignTodo)
		auth.PUT("/campaign-todos/:id", UpdateCampaignTodo)
		auth.GET("/campaigns/:id/hub", GetCampaignHub)
	}, 2, "user")

	w := testutil.PostJSON(t, player, "/api/campaigns/1/todos", map[string]any{"title": "Open Todo", "sort_order": 2})
	testutil.AssertStatus(t, w, 201)
	var openTodo map[string]any
	testutil.ParseJSON(t, w, &openTodo)

	w = testutil.PostJSON(t, player, "/api/campaigns/1/todos", map[string]any{"title": "First Open Todo", "sort_order": 1})
	testutil.AssertStatus(t, w, 201)

	w = testutil.PostJSON(t, player, "/api/campaigns/1/todos", map[string]any{"title": "Done Todo", "sort_order": 0})
	testutil.AssertStatus(t, w, 201)
	var doneTodo map[string]any
	testutil.ParseJSON(t, w, &doneTodo)
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-todos/%d", int64(doneTodo["id"].(float64))), map[string]any{"is_done": true})
	testutil.AssertStatus(t, w, 200)

	w = testutil.Get(t, player, "/api/campaigns/1/hub")
	testutil.AssertStatus(t, w, 200)
	var hub map[string]any
	testutil.ParseJSON(t, w, &hub)

	todos, ok := hub["todos"].([]any)
	if !ok || len(todos) != 3 {
		t.Fatalf("hub todos = %+v, want 3", hub["todos"])
	}
	if todos[0].(map[string]any)["title"] != "First Open Todo" || todos[2].(map[string]any)["is_done"] != true {
		t.Errorf("unexpected hub todo ordering: %+v", todos)
	}
	stats := hub["stats"].(map[string]any)
	if int(stats["open_todos"].(float64)) != 2 {
		t.Errorf("hub stats open_todos = %v, want 2", stats["open_todos"])
	}
}
