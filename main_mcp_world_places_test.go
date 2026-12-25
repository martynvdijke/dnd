package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"villum/db"
)

func wpInsertOtherUser(t *testing.T, username string) int64 {
	t.Helper()
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES(?, 'x', 'Other', 'user')`, username)
	if err != nil {
		t.Fatalf("insert other user %s: %v", username, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func wpCreateCampaign(t *testing.T, tc *testClient, name string) int64 {
	t.Helper()
	resp := tc.post("/api/campaigns", map[string]any{
		"name": name, "party_name": name + " Party", "description": "mcp world places test",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign %s: %d - %s", name, resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)
	if camp.ID <= 0 {
		t.Fatalf("create campaign %s: missing id", name)
	}
	return camp.ID
}

func TestMCPWorldPlacesLocationsAndNPCs(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	// ── create_location + list_locations ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_location", map[string]any{
		"name":        "MCP WP Whispering Cave",
		"type":        "cave",
		"description": "A dark damp cave",
		"latitude":    12.5,
		"longitude":   -3.25,
	})
	if isErr {
		t.Fatalf("create_location error: %s", text)
	}
	locID := mcpNum(out["id"])
	if locID <= 0 {
		t.Fatalf("create_location missing id: %+v", out)
	}
	if out["name"] != "MCP WP Whispering Cave" || out["type"] != "cave" || out["description"] != "A dark damp cave" {
		t.Errorf("unexpected created location: %+v", out)
	}
	if out["latitude"] != 12.5 || out["longitude"] != -3.25 {
		t.Errorf("create_location coordinates = %v,%v", out["latitude"], out["longitude"])
	}

	// Child location referencing the parent.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_location", map[string]any{
		"name": "MCP WP Cave Chamber", "parent_id": locID,
	})
	if isErr {
		t.Fatalf("create_location child error: %s", text)
	}
	childID := mcpNum(out["id"])
	if childID <= 0 || mcpNum(out["parent_id"]) != locID {
		t.Errorf("create_location child parent_id = %v, want %d (%+v)", out["parent_id"], locID, out)
	}
	if out["type"] != "region" {
		t.Errorf("create_location default type = %v, want region", out["type"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_locations", map[string]any{"q": "MCP WP Whispering"})
	if isErr {
		t.Fatalf("list_locations error: %s", text)
	}
	locs := mcpMapSlice(t, out["locations"])
	if mcpNum(out["count"]) != int64(len(locs)) || len(locs) != 1 || mcpNum(locs[0]["id"]) != locID {
		t.Errorf("list_locations = %+v, want only location %d", locs, locID)
	}
	if locs[0]["description"] != "A dark damp cave" {
		t.Errorf("list_locations description = %v", locs[0]["description"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_locations", map[string]any{"type": "cave"})
	if isErr {
		t.Fatalf("list_locations type filter error: %s", text)
	}
	typed := mcpMapSlice(t, out["locations"])
	for _, l := range typed {
		if l["type"] != "cave" {
			t.Errorf("list_locations type filter returned %+v", l)
		}
	}
	if len(typed) != 1 || mcpNum(typed[0]["id"]) != locID {
		t.Errorf("list_locations type filter = %+v, want only %d", typed, locID)
	}

	// ── create_npc + list_npcs ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_npc", map[string]any{
		"name":        "MCP WP Tavern Keeper",
		"race":        "Dwarf",
		"class":       "Commoner",
		"description": "Grumpy but kind",
		"notes":       "Knows a secret",
	})
	if isErr {
		t.Fatalf("create_npc error: %s", text)
	}
	npcID := mcpNum(out["id"])
	if npcID <= 0 {
		t.Fatalf("create_npc missing id: %+v", out)
	}
	if out["name"] != "MCP WP Tavern Keeper" || out["race"] != "Dwarf" || out["class"] != "Commoner" {
		t.Errorf("unexpected created npc: %+v", out)
	}
	if mcpNum(out["str"]) != 10 || mcpNum(out["dex"]) != 10 || mcpNum(out["ac"]) != 10 || mcpNum(out["speed"]) != 30 {
		t.Errorf("create_npc defaults = %+v", out)
	}
	if mcpNum(out["hp_max"]) != 10 || mcpNum(out["hp_current"]) != 10 {
		t.Errorf("create_npc hp defaults = %+v", out)
	}
	if out["is_alive"] != true {
		t.Errorf("create_npc is_alive default = %v, want true", out["is_alive"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_npcs", map[string]any{"q": "MCP WP Tavern"})
	if isErr {
		t.Fatalf("list_npcs error: %s", text)
	}
	npcs := mcpMapSlice(t, out["npcs"])
	if len(npcs) != 1 || mcpNum(npcs[0]["id"]) != npcID {
		t.Errorf("list_npcs = %+v, want only npc %d", npcs, npcID)
	}
	if mcpNum(out["count"]) != 1 {
		t.Errorf("list_npcs count = %v, want 1", out["count"])
	}

	// ── validation ──
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_location", map[string]any{"name": "   "}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_location missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_npc", map[string]any{}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_npc missing name: isErr=%v text=%q", isErr, text)
	}

	// ── cross-user scoping ──
	otherUID := wpInsertOtherUser(t, "mcp_wp_other_loc")
	res, err := db.DB.Exec(`INSERT INTO locations(user_id, name, type) VALUES(?, 'MCP WP Secret Location', 'cave')`, otherUID)
	if err != nil {
		t.Fatalf("insert other location: %v", err)
	}
	otherLocID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO npcs(user_id, name) VALUES(?, 'MCP WP Secret NPC')`, otherUID)
	if err != nil {
		t.Fatalf("insert other npc: %v", err)
	}
	otherNPCID, _ := res.LastInsertId()

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_locations", map[string]any{"q": "MCP WP Secret Location"})
	if isErr {
		t.Fatalf("list_locations secret query error: %s", text)
	}
	if secret := mcpMapSlice(t, out["locations"]); len(secret) != 0 {
		t.Errorf("list_locations leaked other user's location: %+v", secret)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_npcs", map[string]any{"q": "MCP WP Secret NPC"})
	if isErr {
		t.Fatalf("list_npcs secret query error: %s", text)
	}
	if secret := mcpMapSlice(t, out["npcs"]); len(secret) != 0 {
		t.Errorf("list_npcs leaked other user's npc: %+v", secret)
	}
	_ = otherNPCID

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_location", map[string]any{
		"name": "MCP WP Child Of Other", "parent_id": otherLocID,
	}); !isErr || !strings.Contains(text, "parent location not found") {
		t.Errorf("create_location other-user parent: isErr=%v text=%q", isErr, text)
	}
}

func TestMCPWorldPlacesEncountersAndCombat(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := wpCreateCampaign(t, tc, "MCP WP Encounter Campaign")
	otherUID := wpInsertOtherUser(t, "mcp_wp_other_enc")
	res, err := db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES('MCP WP Other Campaign', ?)`, otherUID)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()

	// ── create_encounter ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_encounter", map[string]any{
		"campaign_id": campID,
		"name":        "MCP WP Goblin Ambush",
		"description": "Goblins on the road",
		"environment": "forest",
		"difficulty":  "hard",
		"xp_budget":   400,
	})
	if isErr {
		t.Fatalf("create_encounter error: %s", text)
	}
	encID := mcpNum(out["id"])
	if encID <= 0 {
		t.Fatalf("create_encounter missing id: %+v", out)
	}
	if out["name"] != "MCP WP Goblin Ambush" || out["difficulty"] != "hard" || mcpNum(out["campaign_id"]) != campID {
		t.Errorf("unexpected created encounter: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_encounters", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_encounters error: %s", text)
	}
	encs := mcpMapSlice(t, out["encounters"])
	found := false
	for _, e := range encs {
		if mcpNum(e["id"]) == encID {
			found = true
			if e["name"] != "MCP WP Goblin Ambush" || e["difficulty"] != "hard" {
				t.Errorf("unexpected listed encounter: %+v", e)
			}
		}
	}
	if !found {
		t.Errorf("list_encounters missing %d: %+v", encID, encs)
	}

	// ── add_encounter_monster ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "add_encounter_monster", map[string]any{
		"encounter_id": encID,
		"name":         "Goblin",
		"count":        2,
		"cr":           "1/4",
		"xp":           50,
		"ac":           15,
		"hp":           7,
	})
	if isErr {
		t.Fatalf("add_encounter_monster error: %s", text)
	}
	monsterID := mcpNum(out["id"])
	if monsterID <= 0 {
		t.Fatalf("add_encounter_monster missing id: %+v", out)
	}
	if out["name"] != "Goblin" || mcpNum(out["count"]) != 2 || out["source"] != "homebrew" || mcpNum(out["encounter_id"]) != encID {
		t.Errorf("unexpected created monster: %+v", out)
	}

	resp := tc.get(fmt.Sprintf("/api/encounters/%d", encID), nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("get encounter: %d - %s", resp.Code, resp.Body.String())
	}
	var encDetail struct {
		ID       int64 `json:"id"`
		Monsters []struct {
			Name  string `json:"name"`
			Count int    `json:"count"`
		} `json:"monsters"`
	}
	readJSON(resp, &encDetail)
	if len(encDetail.Monsters) != 1 || encDetail.Monsters[0].Name != "Goblin" || encDetail.Monsters[0].Count != 2 {
		t.Errorf("get encounter monsters = %+v", encDetail.Monsters)
	}

	// ── create_combat_entry ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_entry", map[string]any{
		"campaign_id":     campID,
		"name":            "MCP WP Fighter",
		"type":            "character",
		"initiative_roll": 15,
		"hp_max":          20,
		"hp_current":      18,
		"ac":              16,
	})
	if isErr {
		t.Fatalf("create_combat_entry error: %s", text)
	}
	ceID := mcpNum(out["id"])
	if ceID <= 0 {
		t.Fatalf("create_combat_entry missing id: %+v", out)
	}
	if out["name"] != "MCP WP Fighter" || out["is_active"] != true || mcpNum(out["movement_max"]) != 30 {
		t.Errorf("unexpected created combat entry: %+v", out)
	}
	if mcpNum(out["campaign_id"]) != campID {
		t.Errorf("create_combat_entry campaign_id = %v, want %d", out["campaign_id"], campID)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_combat_encounters", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_combat_encounters error: %s", text)
	}
	entries := mcpMapSlice(t, out["combat_entries"])
	found = false
	for _, e := range entries {
		if mcpNum(e["id"]) == ceID {
			found = true
			if e["name"] != "MCP WP Fighter" || mcpNum(e["hp_current"]) != 18 {
				t.Errorf("unexpected listed combat entry: %+v", e)
			}
		}
	}
	if !found {
		t.Errorf("list_combat_encounters missing %d: %+v", ceID, entries)
	}

	// ── validation ──
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_encounter", map[string]any{"name": "  "}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_encounter missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_encounter", map[string]any{
		"name": "Bad Difficulty", "difficulty": "impossible",
	}); !isErr || !strings.Contains(text, "difficulty must be") {
		t.Errorf("create_encounter bad difficulty: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "add_encounter_monster", map[string]any{
		"encounter_id": encID, "name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("add_encounter_monster missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "add_encounter_monster", map[string]any{
		"name": "No Encounter",
	}); !isErr || !strings.Contains(text, "encounter_id is required") {
		t.Errorf("add_encounter_monster missing encounter_id: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_entry", map[string]any{}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_combat_entry missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_entry", map[string]any{
		"name": "Bad Type", "type": "dragon",
	}); !isErr || !strings.Contains(text, "type must be") {
		t.Errorf("create_combat_entry bad type: isErr=%v text=%q", isErr, text)
	}

	// ── cross-user scoping ──
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_encounter", map[string]any{
		"campaign_id": otherCampID, "name": "Cross-user Encounter",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_encounter other-user campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_entry", map[string]any{
		"campaign_id": otherCampID, "name": "Cross-user Combatant",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_combat_entry other-user campaign: isErr=%v text=%q", isErr, text)
	}
	res, err = db.DB.Exec(`INSERT INTO encounter_templates(user_id, campaign_id, name) VALUES(?, ?, 'MCP WP Other Encounter')`, otherUID, otherCampID)
	if err != nil {
		t.Fatalf("insert other encounter: %v", err)
	}
	otherEncID, _ := res.LastInsertId()
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "add_encounter_monster", map[string]any{
		"encounter_id": otherEncID, "name": "Sneaky Goblin",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("add_encounter_monster other-user encounter: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_encounters", map[string]any{})
	if isErr {
		t.Fatalf("list_encounters all error: %s", text)
	}
	for _, e := range mcpMapSlice(t, out["encounters"]) {
		if mcpNum(e["id"]) == otherEncID {
			t.Errorf("list_encounters leaked other user's encounter: %+v", e)
		}
	}
}

func TestMCPWorldPlacesOneShotAdventure(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := wpCreateCampaign(t, tc, "MCP WP Oneshot Campaign")
	otherUID := wpInsertOtherUser(t, "mcp_wp_other_oneshot")
	res, err := db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES('MCP WP Other Oneshot Campaign', ?)`, otherUID)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()

	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_oneshot_adventure", map[string]any{
		"campaign_id": campID,
		"title":       "MCP WP Tomb of Echoes",
		"premise":     "An old tomb calls",
		"template":    "five_room_dungeon",
		"difficulty":  "hard",
	})
	if isErr {
		t.Fatalf("create_oneshot_adventure error: %s", text)
	}
	advID := mcpNum(out["id"])
	if advID <= 0 {
		t.Fatalf("create_oneshot_adventure missing id: %+v", out)
	}
	if out["title"] != "MCP WP Tomb of Echoes" || out["template"] != "five_room_dungeon" || mcpNum(out["campaign_id"]) != campID {
		t.Errorf("unexpected created adventure: %+v", out)
	}
	if mcpNum(out["estimated_minutes"]) != 180 || out["difficulty"] != "hard" {
		t.Errorf("create_oneshot_adventure defaults = %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_oneshot_adventures", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_oneshot_adventures error: %s", text)
	}
	advs := mcpMapSlice(t, out["adventures"])
	found := false
	for _, a := range advs {
		if mcpNum(a["id"]) == advID {
			found = true
			if a["title"] != "MCP WP Tomb of Echoes" || a["template"] != "five_room_dungeon" {
				t.Errorf("unexpected listed adventure: %+v", a)
			}
		}
	}
	if !found {
		t.Errorf("list_oneshot_adventures missing %d: %+v", advID, advs)
	}

	// ── validation ──
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_oneshot_adventure", map[string]any{"title": "   "}); !isErr || !strings.Contains(text, "title is required") {
		t.Errorf("create_oneshot_adventure missing title: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_oneshot_adventure", map[string]any{
		"campaign_id": otherCampID, "title": "Cross-user Oneshot",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_oneshot_adventure other-user campaign: isErr=%v text=%q", isErr, text)
	}

	// ── cross-user scoping ──
	res, err = db.DB.Exec(`INSERT INTO oneshot_adventures(user_id, title) VALUES(?, 'MCP WP Other Oneshot')`, otherUID)
	if err != nil {
		t.Fatalf("insert other oneshot: %v", err)
	}
	otherAdvID, _ := res.LastInsertId()
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_oneshot_adventures", map[string]any{})
	if isErr {
		t.Fatalf("list_oneshot_adventures all error: %s", text)
	}
	for _, a := range mcpMapSlice(t, out["adventures"]) {
		if mcpNum(a["id"]) == otherAdvID {
			t.Errorf("list_oneshot_adventures leaked other user's adventure: %+v", a)
		}
	}
}
