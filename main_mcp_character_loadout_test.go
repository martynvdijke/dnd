package main

import (
	"net/http"
	"strings"
	"testing"

	"villum/db"
)

func TestMCPCharacterLoadoutCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	// Fixture character created through the REST API.
	resp := tc.post("/api/characters", map[string]any{
		"name": "MCP Loadout Hero", "race": "Dwarf", "class": "Cleric", "level": 4,
		"str": 14, "dex": 10, "con": 16, "int": 8, "wis": 15, "cha": 12,
		"hp_max": 32, "hp_current": 30, "ac": 16,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create character: %d - %s", resp.Code, resp.Body.String())
	}
	var char struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &char)
	if char.ID <= 0 {
		t.Fatalf("create character returned id %d", char.ID)
	}

	// Another user with a private character, to prove cross-user scoping.
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES('mcp_loadout_other', 'x', 'Other', 'user')`)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO characters(user_id, name, race, class, level) VALUES(?, 'MCP Loadout Other Hero', 'Human', 'Fighter', 2)`, otherUID)
	if err != nil {
		t.Fatalf("insert other character: %v", err)
	}
	otherCharID, _ := res.LastInsertId()

	// A row belonging to the other user's character that must never be listed.
	if _, err := db.DB.Exec(`INSERT INTO inventory(character_id, name) VALUES(?, 'MCP Other Secret Sword')`, otherCharID); err != nil {
		t.Fatalf("insert other inventory: %v", err)
	}

	// ── inventory ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_inventory_item", map[string]any{
		"character_id":   char.ID,
		"name":           "MCP Test Sword",
		"quantity":       1,
		"weight":         3.5,
		"category":       "weapon",
		"damage_dice":    "1d8",
		"damage_type":    "slashing",
		"ac_bonus":       0,
		"armor_type":     "shield",
		"description":    "A trusty blade",
		"is_equipped":    true,
		"is_magical":     false,
		"attunement":     false,
		"is_identified":  true,
		"notes":          "Found in a tomb",
		"attack_ability": "str",
		"attack_bonus":   5,
	})
	if isErr {
		t.Fatalf("create_inventory_item error: %s", text)
	}
	itemID := mcpNum(out["id"])
	if itemID <= 0 || mcpNum(out["character_id"]) != char.ID || out["name"] != "MCP Test Sword" {
		t.Fatalf("create_inventory_item unexpected result: %+v", out)
	}
	if out["damage_dice"] != "1d8" || out["is_equipped"] != true || out["attack_ability"] != "str" || mcpNum(out["attack_bonus"]) != 5 {
		t.Errorf("create_inventory_item stored fields wrong: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_inventory", map[string]any{"character": "MCP Loadout Hero"})
	if isErr {
		t.Fatalf("list_character_inventory error: %s", text)
	}
	inv := mcpMapSlice(t, out["inventory"])
	foundItem := false
	for _, it := range inv {
		if it["name"] == "MCP Other Secret Sword" {
			t.Errorf("list_character_inventory leaked other user's item: %+v", it)
		}
		if mcpNum(it["id"]) == itemID {
			foundItem = true
			if it["name"] != "MCP Test Sword" || mcpNum(it["quantity"]) != 1 || it["category"] != "weapon" {
				t.Errorf("unexpected inventory item: %+v", it)
			}
			if mcpNum(it["attack_bonus"]) != 5 || it["attack_ability"] != "str" {
				t.Errorf("inventory attack fields not read back: %+v", it)
			}
		}
	}
	if !foundItem {
		t.Errorf("list_character_inventory missing item %d: %+v", itemID, inv)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_inventory_item", map[string]any{
		"character_id": char.ID, "name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_inventory_item missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_inventory_item", map[string]any{
		"name": "No Character",
	}); !isErr || !strings.Contains(text, "provide either character_id or character") {
		t.Errorf("create_inventory_item missing character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_inventory_item", map[string]any{
		"character_id": otherCharID, "name": "Cross-user Item",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_inventory_item other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_inventory", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_character_inventory other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── spells ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_spell", map[string]any{
		"character_id":    char.ID,
		"name":            "MCP Test Fireball",
		"level":           3,
		"school":          "Evocation",
		"casting_time":    "1 action",
		"range":           "150 feet",
		"components":      "V, S, M",
		"duration":        "Instantaneous",
		"description":     "A bright streak flashes from your pointing finger.",
		"prepared":        true,
		"always_prepared": false,
		"source":          "PHB",
		"notes":           "DM favourite",
	})
	if isErr {
		t.Fatalf("create_character_spell error: %s", text)
	}
	spellID := mcpNum(out["id"])
	if spellID <= 0 || out["name"] != "MCP Test Fireball" || mcpNum(out["level"]) != 3 || out["school"] != "Evocation" {
		t.Fatalf("create_character_spell unexpected result: %+v", out)
	}
	if out["prepared"] != true || out["casting_time"] != "1 action" || out["source"] != "PHB" {
		t.Errorf("create_character_spell stored fields wrong: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_spells", map[string]any{
		"character_id": char.ID, "level": 3, "prepared": true,
	})
	if isErr {
		t.Fatalf("list_character_spells error: %s", text)
	}
	spells := mcpMapSlice(t, out["spells"])
	foundSpell := false
	for _, sp := range spells {
		if mcpNum(sp["id"]) == spellID {
			foundSpell = true
			if sp["name"] != "MCP Test Fireball" || mcpNum(sp["level"]) != 3 || sp["prepared"] != true {
				t.Errorf("unexpected spell summary: %+v", sp)
			}
		}
	}
	if !foundSpell {
		t.Errorf("list_character_spells missing spell %d: %+v", spellID, spells)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_spell", map[string]any{
		"character_id": char.ID, "name": "Bad Level", "level": 10,
	}); !isErr || !strings.Contains(text, "spell level must be between 0 and 9") {
		t.Errorf("create_character_spell invalid level: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_spell", map[string]any{
		"character_id": char.ID, "name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_character_spell missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_spells", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_character_spells other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_spell", map[string]any{
		"character_id": otherCharID, "name": "Cross-user Spell",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_character_spell other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── features ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_feature", map[string]any{
		"character_id": char.ID,
		"name":         "MCP Test Darkvision",
		"description":  "See in darkness.",
		"source":       "Dwarf",
		"level_gained": 1,
	})
	if isErr {
		t.Fatalf("create_character_feature error: %s", text)
	}
	featureID := mcpNum(out["id"])
	if featureID <= 0 || out["name"] != "MCP Test Darkvision" || mcpNum(out["level_gained"]) != 1 || out["source"] != "Dwarf" {
		t.Fatalf("create_character_feature unexpected result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_features", map[string]any{"character": "MCP Loadout Hero"})
	if isErr {
		t.Fatalf("list_character_features error: %s", text)
	}
	features := mcpMapSlice(t, out["features"])
	foundFeature := false
	for _, f := range features {
		if mcpNum(f["id"]) == featureID {
			foundFeature = true
			if f["name"] != "MCP Test Darkvision" || f["description"] != "See in darkness." {
				t.Errorf("unexpected feature summary: %+v", f)
			}
		}
	}
	if !foundFeature {
		t.Errorf("list_character_features missing feature %d: %+v", featureID, features)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_feature", map[string]any{
		"character_id": char.ID, "name": "  ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_character_feature missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_feature", map[string]any{
		"character_id": otherCharID, "name": "Cross-user Feature",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_character_feature other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_features", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_character_features other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── quests ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_quest", map[string]any{
		"character_id": char.ID,
		"name":         "MCP Test Quest",
		"description":  "Recover the relic.",
		"objectives":   `[{"text":"Find the temple","done":false}]`,
		"rewards":      "50 gold",
		"notes":        "Starts at the tavern",
	})
	if isErr {
		t.Fatalf("create_character_quest error: %s", text)
	}
	questID := mcpNum(out["id"])
	if questID <= 0 || out["name"] != "MCP Test Quest" || out["status"] != "active" {
		t.Fatalf("create_character_quest unexpected result: %+v", out)
	}
	if out["objectives"] != `[{"text":"Find the temple","done":false}]` || out["rewards"] != "50 gold" {
		t.Errorf("create_character_quest stored fields wrong: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_quest", map[string]any{
		"character_id": char.ID,
		"name":         "MCP Test Done Quest",
		"status":       "complete",
	})
	if isErr {
		t.Fatalf("create_character_quest second error: %s", text)
	}
	doneQuestID := mcpNum(out["id"])
	if out["status"] != "complete" {
		t.Errorf("create_character_quest status = %v, want completed", out["status"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_quests", map[string]any{
		"character_id": char.ID, "status": "complete",
	})
	if isErr {
		t.Fatalf("list_character_quests error: %s", text)
	}
	quests := mcpMapSlice(t, out["quests"])
	if len(quests) != 1 || mcpNum(quests[0]["id"]) != doneQuestID || quests[0]["status"] != "complete" {
		t.Errorf("list_character_quests status filter = %+v, want only quest %d", quests, doneQuestID)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_quests", map[string]any{"character": "MCP Loadout Hero"})
	if isErr {
		t.Fatalf("list_character_quests all error: %s", text)
	}
	allQuests := mcpMapSlice(t, out["quests"])
	foundQuest := false
	for _, q := range allQuests {
		if mcpNum(q["id"]) == questID {
			foundQuest = true
			if q["name"] != "MCP Test Quest" {
				t.Errorf("unexpected quest summary: %+v", q)
			}
		}
	}
	if !foundQuest {
		t.Errorf("list_character_quests missing quest %d: %+v", questID, allQuests)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_quest", map[string]any{
		"character_id": char.ID, "name": "  ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_character_quest missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_quest", map[string]any{
		"character_id": otherCharID, "name": "Cross-user Quest",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_character_quest other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_quests", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_character_quests other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── sessions ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_session", map[string]any{
		"character_id":     char.ID,
		"title":            "MCP Test Session",
		"session_date":     "2026-12-25",
		"notes":            "The party delved the crypt.",
		"xp_earned":        150,
		"gold_earned":      25,
		"important_events": "Met the hermit",
	})
	if isErr {
		t.Fatalf("create_character_session error: %s", text)
	}
	sessionID := mcpNum(out["id"])
	if sessionID <= 0 || out["title"] != "MCP Test Session" || out["session_date"] != "2026-12-25" {
		t.Fatalf("create_character_session unexpected result: %+v", out)
	}
	if mcpNum(out["xp_earned"]) != 150 || mcpNum(out["gold_earned"]) != 25 || out["important_events"] != "Met the hermit" {
		t.Errorf("create_character_session stored fields wrong: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_sessions", map[string]any{"character_id": char.ID})
	if isErr {
		t.Fatalf("list_character_sessions error: %s", text)
	}
	sessions := mcpMapSlice(t, out["sessions"])
	foundSession := false
	for _, s := range sessions {
		if mcpNum(s["id"]) == sessionID {
			foundSession = true
			if s["title"] != "MCP Test Session" || mcpNum(s["xp_earned"]) != 150 {
				t.Errorf("unexpected session summary: %+v", s)
			}
		}
	}
	if !foundSession {
		t.Errorf("list_character_sessions missing session %d: %+v", sessionID, sessions)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_session", map[string]any{
		"character_id": char.ID, "title": "   ",
	}); !isErr || !strings.Contains(text, "title is required") {
		t.Errorf("create_character_session missing title: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_session", map[string]any{
		"character_id": otherCharID, "title": "Cross-user Session",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_character_session other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_sessions", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_character_sessions other-user character: isErr=%v text=%q", isErr, text)
	}

	// Invalid character identifier type is a tool error decoding arguments.
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_inventory", map[string]any{
		"character_id": "not-a-number",
	}); !isErr || !strings.Contains(text, "invalid tool arguments") {
		t.Errorf("list_character_inventory bad args: isErr=%v text=%q", isErr, text)
	}

}
