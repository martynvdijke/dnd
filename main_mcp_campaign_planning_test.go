package main

import (
	"net/http"
	"strings"
	"testing"

	"villum/db"
)

func TestMCPCampaignPlanningTools(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	// Fixture campaign owned by the admin.
	resp := tc.post("/api/campaigns", map[string]any{
		"name": "MCP Planning Campaign", "party_name": "Planning Party", "description": "fixture",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign: %d - %s", resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)

	// Another user with a private campaign, map and content to prove scoping.
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES('mcp_planning_other', 'x', 'Other', 'user')`)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES('MCP Planning Other Campaign', ?)`, otherUID)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaign_maps(campaign_id, name) VALUES(?, 'Other Secret Map')`, otherCampID)
	if err != nil {
		t.Fatalf("insert other map: %v", err)
	}
	otherMapID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaign_map_pins(map_id, name) VALUES(?, 'Other Secret Pin')`, otherMapID)
	if err != nil {
		t.Fatalf("insert other pin: %v", err)
	}
	res, err = db.DB.Exec(`INSERT INTO session_plans(campaign_id, title) VALUES(?, 'Other Secret Plan')`, otherCampID)
	if err != nil {
		t.Fatalf("insert other session plan: %v", err)
	}
	res, err = db.DB.Exec(`INSERT INTO party_items(campaign_id, name, quantity) VALUES(?, 'Other Secret Item', 1)`, otherCampID)
	if err != nil {
		t.Fatalf("insert other party item: %v", err)
	}
	res, err = db.DB.Exec(`INSERT INTO campaign_timeline_events(campaign_id, title, event_date) VALUES(?, 'Other Secret Event', '2026-01-01')`, otherCampID)
	if err != nil {
		t.Fatalf("insert other timeline event: %v", err)
	}

	// ── Session plans ──
	seedPlanA, err := db.DB.Exec(`INSERT INTO npcs(user_id, name) SELECT id, 'Plan NPC A' FROM users WHERE username = 'admin'`)
	if err != nil {
		t.Fatalf("seed plan npc A: %v", err)
	}
	seedPlanAID, _ := seedPlanA.LastInsertId()
	seedPlanB, err := db.DB.Exec(`INSERT INTO npcs(user_id, name) SELECT id, 'Plan NPC B' FROM users WHERE username = 'admin'`)
	if err != nil {
		t.Fatalf("seed plan npc B: %v", err)
	}
	seedPlanBID, _ := seedPlanB.LastInsertId()
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_session_plan", map[string]any{
		"campaign_id":        camp.ID,
		"title":              "Session 1: The Gate",
		"session_date":       "2026-06-01",
		"dm_notes":           "Open with a chase",
		"planned_encounters": []any{"goblins", "bridge"},
		"npc_ids":            []any{seedPlanAID, seedPlanBID},
		"player_goals":       []any{"find the key"},
		"expected_duration":  240,
	})
	if isErr {
		t.Fatalf("create_session_plan error: %s", text)
	}
	planID := mcpNum(out["id"])
	if planID <= 0 {
		t.Fatalf("create_session_plan missing id: %+v", out)
	}
	if out["title"] != "Session 1: The Gate" || out["status"] != "planned" || out["campaign_id"] == nil || mcpNum(out["campaign_id"]) != camp.ID {
		t.Errorf("unexpected created session plan: %+v", out)
	}
	if out["session_date"] != "2026-06-01" || out["dm_notes"] != "Open with a chase" || mcpNum(out["expected_duration"]) != 240 {
		t.Errorf("session plan fields mismatch: %+v", out)
	}
	enc, ok := out["planned_encounters"].([]any)
	if !ok || len(enc) != 2 || enc[0] != "goblins" {
		t.Errorf("session plan planned_encounters = %+v", out["planned_encounters"])
	}
	if strings.TrimSpace(out["created_at"].(string)) == "" {
		t.Errorf("session plan created_at missing: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_session_plans", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_session_plans error: %s", text)
	}
	plans := mcpMapSlice(t, out["session_plans"])
	if len(plans) != 1 || mcpNum(plans[0]["id"]) != planID || plans[0]["title"] != "Session 1: The Gate" {
		t.Errorf("list_session_plans = %+v, want plan %d", plans, planID)
	}
	if got := mcpNum(out["count"]); got != 1 {
		t.Errorf("list_session_plans count = %d, want 1", got)
	}

	// ── Party items ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_party_item", map[string]any{
		"campaign": "MCP Planning Campaign",
		"name":     "Rope",
		"quantity": 3,
		"notes":    "50 ft",
	})
	if isErr {
		t.Fatalf("create_party_item error: %s", text)
	}
	itemID := mcpNum(out["id"])
	if itemID <= 0 || out["name"] != "Rope" || mcpNum(out["quantity"]) != 3 || out["notes"] != "50 ft" {
		t.Errorf("unexpected party item: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_party_items", map[string]any{"campaign": "MCP Planning Campaign"})
	if isErr {
		t.Fatalf("list_party_items error: %s", text)
	}
	items := mcpMapSlice(t, out["party_items"])
	if len(items) != 1 || mcpNum(items[0]["id"]) != itemID || items[0]["name"] != "Rope" {
		t.Errorf("list_party_items = %+v, want item %d", items, itemID)
	}

	// ── Timeline events ──
	seedNpcRes, err := db.DB.Exec(`INSERT INTO npcs(user_id, name) SELECT id, 'Timeline NPC' FROM users WHERE username = 'admin'`)
	if err != nil {
		t.Fatalf("seed timeline npc: %v", err)
	}
	seedNpcID, _ := seedNpcRes.LastInsertId()
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_timeline_event", map[string]any{
		"campaign_id":        camp.ID,
		"title":              "The Party Arrives",
		"description":        "They reached the village",
		"event_date":         "2026-06-02",
		"event_type":         "milestone",
		"importance":         9,
		"icon":               "fa-flag",
		"linked_entity_type": "npc",
		"linked_entity_id":   seedNpcID,
	})
	if isErr {
		t.Fatalf("create_timeline_event error: %s", text)
	}
	eventID := mcpNum(out["id"])
	if eventID <= 0 || out["title"] != "The Party Arrives" || out["event_type"] != "milestone" {
		t.Errorf("unexpected timeline event: %+v", out)
	}
	if mcpNum(out["importance"]) != 5 {
		t.Errorf("timeline importance should clamp to 5, got %v", out["importance"])
	}
	if mcpNum(out["linked_entity_id"]) != seedNpcID || out["linked_entity_type"] != "npc" {
		t.Errorf("timeline linked entity mismatch: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_timeline_events", map[string]any{"campaign_id": camp.ID, "event_type": "milestone"})
	if isErr {
		t.Fatalf("list_timeline_events error: %s", text)
	}
	events := mcpMapSlice(t, out["timeline_events"])
	if len(events) != 1 || mcpNum(events[0]["id"]) != eventID {
		t.Errorf("list_timeline_events = %+v, want event %d", events, eventID)
	}

	// ── Campaign maps and pins ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_map", map[string]any{
		"campaign_id": camp.ID,
		"name":        "Tavern Interior",
		"image_url":   "https://example.test/maps/tavern.png",
		"width":       1200,
		"height":      900,
		"grid_size":   60,
		"grid_units":  "m",
	})
	if isErr {
		t.Fatalf("create_campaign_map error: %s", text)
	}
	mapID := mcpNum(out["id"])
	if mapID <= 0 || out["name"] != "Tavern Interior" || out["grid_units"] != "m" {
		t.Errorf("unexpected campaign map: %+v", out)
	}
	if mcpNum(out["width"]) != 1200 || mcpNum(out["height"]) != 900 || mcpNum(out["grid_size"]) != 60 {
		t.Errorf("campaign map dimensions mismatch: %+v", out)
	}
	if out["fog_of_war"] != "[]" {
		t.Errorf("campaign map fog_of_war = %v, want []", out["fog_of_war"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_maps", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_campaign_maps error: %s", text)
	}
	maps := mcpMapSlice(t, out["maps"])
	if len(maps) != 1 || mcpNum(maps[0]["id"]) != mapID {
		t.Errorf("list_campaign_maps = %+v, want map %d", maps, mapID)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_map_pin", map[string]any{
		"map_id":             mapID,
		"name":               "Bar",
		"type":               "location",
		"x":                  12.5,
		"y":                  34.5,
		"description":        "Where the bartender stands",
		"linked_entity_type": "npc",
		"linked_entity_id":   seedNpcID,
		"is_hidden":          true,
		"sort_order":         2,
		"snap_to_grid":       false,
		"color":              "#123456",
	})
	if isErr {
		t.Fatalf("create_map_pin error: %s", text)
	}
	pinID := mcpNum(out["id"])
	if pinID <= 0 || out["name"] != "Bar" || out["type"] != "location" || mcpNum(out["map_id"]) != mapID {
		t.Errorf("unexpected map pin: %+v", out)
	}
	if out["x"] != 12.5 || out["y"] != 34.5 || out["is_hidden"] != true || out["color"] != "#123456" {
		t.Errorf("map pin fields mismatch: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_map_pins", map[string]any{"map_id": mapID})
	if isErr {
		t.Fatalf("list_map_pins error: %s", text)
	}
	pins := mcpMapSlice(t, out["pins"])
	if len(pins) != 1 || mcpNum(pins[0]["id"]) != pinID || pins[0]["name"] != "Bar" {
		t.Errorf("list_map_pins = %+v, want pin %d", pins, pinID)
	}

	// ── Create campaign ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign", map[string]any{
		"name":        "MCP Created Campaign",
		"party_name":  "The New Party",
		"description": "created through MCP",
		"dm_notes":    "secret dm stuff",
	})
	if isErr {
		t.Fatalf("create_campaign error: %s", text)
	}
	newCampID := mcpNum(out["id"])
	if newCampID <= 0 || out["name"] != "MCP Created Campaign" || out["party_name"] != "The New Party" || out["dm_notes"] != "secret dm stuff" {
		t.Errorf("unexpected created campaign: %+v", out)
	}
	// The creator is recorded as a dm member.
	var role string
	if err := db.DB.QueryRow(`SELECT role FROM campaign_members WHERE campaign_id=? AND user_id=(SELECT id FROM users WHERE username='admin')`, newCampID).Scan(&role); err != nil {
		t.Fatalf("query campaign member: %v", err)
	}
	if role != "dm" {
		t.Errorf("new campaign membership role = %q, want dm", role)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaigns", map[string]any{})
	if isErr {
		t.Fatalf("list_campaigns error: %s", text)
	}
	campaigns := mcpMapSlice(t, out["campaigns"])
	seenNew := false
	for _, c := range campaigns {
		if mcpNum(c["id"]) == newCampID {
			seenNew = true
		}
	}
	if !seenNew {
		t.Errorf("list_campaigns missing newly created campaign %d: %+v", newCampID, campaigns)
	}

	// ── Validation failures ──
	validationCases := []struct {
		tool    string
		args    map[string]any
		wantSub string
	}{
		{"create_session_plan", map[string]any{"campaign_id": camp.ID, "title": "   "}, "title is required"},
		{"create_session_plan", map[string]any{"title": "No Campaign"}, "provide either campaign_id or campaign"},
		{"create_party_item", map[string]any{"campaign_id": camp.ID, "name": ""}, "name is required"},
		{"create_timeline_event", map[string]any{"campaign_id": camp.ID, "title": ""}, "title is required"},
		{"create_campaign_map", map[string]any{"campaign_id": camp.ID, "name": " "}, "name is required"},
		{"create_map_pin", map[string]any{"map_id": mapID, "name": ""}, "name is required"},
		{"create_map_pin", map[string]any{"name": "No Map"}, "map_id is required"},
		{"create_campaign", map[string]any{"name": "  "}, "name is required"},
	}
	for _, c := range validationCases {
		_, isErr, text := mcpCallTool(t, mcpTestToken, c.tool, c.args)
		if !isErr || !strings.Contains(text, c.wantSub) {
			t.Errorf("%s validation: isErr=%v text=%q, want %q", c.tool, isErr, text, c.wantSub)
		}
	}

	// ── Cross-user scoping ──
	scopingCases := []struct {
		tool string
		args map[string]any
	}{
		{"create_session_plan", map[string]any{"campaign_id": otherCampID, "title": "Sneaky Plan"}},
		{"list_session_plans", map[string]any{"campaign_id": otherCampID}},
		{"create_party_item", map[string]any{"campaign_id": otherCampID, "name": "Sneaky Item"}},
		{"list_party_items", map[string]any{"campaign_id": otherCampID}},
		{"create_timeline_event", map[string]any{"campaign_id": otherCampID, "title": "Sneaky Event"}},
		{"list_timeline_events", map[string]any{"campaign_id": otherCampID}},
		{"create_campaign_map", map[string]any{"campaign_id": otherCampID, "name": "Sneaky Map"}},
		{"list_campaign_maps", map[string]any{"campaign_id": otherCampID}},
		{"list_map_pins", map[string]any{"map_id": otherMapID}},
		{"create_map_pin", map[string]any{"map_id": otherMapID, "name": "Sneaky Pin"}},
	}
	for _, c := range scopingCases {
		_, isErr, text := mcpCallTool(t, mcpTestToken, c.tool, c.args)
		if !isErr || (!strings.Contains(text, "not found") && !strings.Contains(text, "access denied")) {
			t.Errorf("%s cross-user: isErr=%v text=%q, want not found/denied", c.tool, isErr, text)
		}
	}

	// Listing all of the user's session plans must exclude the other user's row.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_session_plans", map[string]any{})
	if isErr {
		t.Fatalf("list_session_plans all error: %s", text)
	}
	for _, p := range mcpMapSlice(t, out["session_plans"]) {
		if p["title"] == "Other Secret Plan" {
			t.Errorf("cross-user session plan leaked into list: %+v", p)
		}
	}
	// Same for party items, timeline events and maps.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_party_items", map[string]any{})
	if isErr {
		t.Fatalf("list_party_items all error: %s", text)
	}
	for _, p := range mcpMapSlice(t, out["party_items"]) {
		if p["name"] == "Other Secret Item" {
			t.Errorf("cross-user party item leaked into list: %+v", p)
		}
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_timeline_events", map[string]any{})
	if isErr {
		t.Fatalf("list_timeline_events all error: %s", text)
	}
	for _, e := range mcpMapSlice(t, out["timeline_events"]) {
		if e["title"] == "Other Secret Event" {
			t.Errorf("cross-user timeline event leaked into list: %+v", e)
		}
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_maps", map[string]any{})
	if isErr {
		t.Fatalf("list_campaign_maps all error: %s", text)
	}
	for _, m := range mcpMapSlice(t, out["maps"]) {
		if m["name"] == "Other Secret Map" {
			t.Errorf("cross-user map leaked into list: %+v", m)
		}
	}
}
