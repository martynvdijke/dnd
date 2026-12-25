package main

import (
	"net/http"
	"strings"
	"testing"

	"villum/db"
)

func TestMCPWorldOtherTools(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	// ── Fixture character and campaign through the REST API ──
	resp := tc.post("/api/characters", map[string]any{
		"name": "WO Test Hero", "race": "Human", "class": "Fighter", "level": 4,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create character: %d - %s", resp.Code, resp.Body.String())
	}
	var char struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &char)

	resp = tc.post("/api/campaigns", map[string]any{
		"name": "WO Test Campaign", "party_name": "WO Party",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign: %d - %s", resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)

	// ── Another user with private rows, to prove cross-user scoping ──
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES('wo_scope_other', 'x', 'Other', 'user')`)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()

	res, err = db.DB.Exec(`INSERT INTO characters(user_id, name, race, class, level) VALUES(?, 'WO Other Secret Hero', 'Elf', 'Rogue', 2)`, otherUID)
	if err != nil {
		t.Fatalf("insert other character: %v", err)
	}
	otherCharID, _ := res.LastInsertId()

	res, err = db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES('WO Other Campaign', ?)`, otherUID)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()

	res, err = db.DB.Exec(`INSERT INTO shops(user_id, name, description) VALUES(?, 'WO Other Shop', '')`, otherUID)
	if err != nil {
		t.Fatalf("insert other shop: %v", err)
	}
	otherShopID, _ := res.LastInsertId()

	if _, err := db.DB.Exec(`INSERT INTO character_conditions(character_id, name, type) VALUES(?, 'WO Other Condition', 'other')`, otherCharID); err != nil {
		t.Fatalf("insert other condition: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO character_feats(character_id, name) VALUES(?, 'WO Other Feat')`, otherCharID); err != nil {
		t.Fatalf("insert other feat: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO companions(character_id, name) VALUES(?, 'WO Other Companion')`, otherCharID); err != nil {
		t.Fatalf("insert other companion: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO crafting_recipes(user_id, name, result_item_name) VALUES(?, 'WO Other Recipe', 'Thing')`, otherUID); err != nil {
		t.Fatalf("insert other recipe: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO combat_log_entries(campaign_id, actor_name, action) VALUES(?, 'WO Other Goblin', 'attack')`, otherCampID); err != nil {
		t.Fatalf("insert other combat entry: %v", err)
	}

	// ── Shops ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_shop", map[string]any{
		"campaign_id":        camp.ID,
		"name":               "WO Smithy",
		"description":        "A smithy",
		"markup_percent":     120,
		"markup_buy_percent": 40,
	})
	if isErr {
		t.Fatalf("create_shop error: %s", text)
	}
	shopID := mcpNum(out["id"])
	if shopID <= 0 || out["name"] != "WO Smithy" || mcpNum(out["campaign_id"]) != camp.ID {
		t.Fatalf("create_shop unexpected result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_shops", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_shops error: %s", text)
	}
	shops := mcpMapSlice(t, out["shops"])
	foundShop := false
	for _, s := range shops {
		if s["name"] == "WO Other Shop" {
			t.Errorf("list_shops leaked another user's shop")
		}
		if mcpNum(s["id"]) == shopID {
			foundShop = true
			if s["name"] != "WO Smithy" || mcpNum(s["markup_percent"]) != 120 {
				t.Errorf("list_shops unexpected shop: %+v", s)
			}
		}
	}
	if !foundShop {
		t.Errorf("list_shops missing shop %d: %+v", shopID, shops)
	}
	if mcpNum(out["count"]) != int64(len(shops)) {
		t.Errorf("list_shops count = %v, want %d", out["count"], len(shops))
	}

	// create_shop_item + direct verification (no list shop items tool in this lane).
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_shop_item", map[string]any{
		"shop_id":            shopID,
		"item_name":          "WO Sword",
		"price_gp":           10.5,
		"quantity_available": 5,
		"is_magical":         true,
		"notes":              "sharp",
		"weight":             3,
		"item_rarity":        "rare",
	})
	if isErr {
		t.Fatalf("create_shop_item error: %s", text)
	}
	itemID := mcpNum(out["id"])
	if itemID <= 0 || out["item_name"] != "WO Sword" || mcpNum(out["shop_id"]) != shopID {
		t.Fatalf("create_shop_item unexpected result: %+v", out)
	}
	var storedItemName string
	if err := db.DB.QueryRow(`SELECT item_name FROM shop_items WHERE id = ? AND shop_id = ?`, itemID, shopID).Scan(&storedItemName); err != nil || storedItemName != "WO Sword" {
		t.Errorf("shop item not stored: name=%q err=%v", storedItemName, err)
	}

	// Validation failures and cross-user scoping for shops.
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_shop", map[string]any{
		"name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_shop missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_shop", map[string]any{
		"campaign_id": otherCampID, "name": "WO Sneaky Shop",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_shop other-user campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_shop_item", map[string]any{
		"shop_id": shopID,
	}); !isErr || !strings.Contains(text, "item_name is required") {
		t.Errorf("create_shop_item missing item_name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_shop_item", map[string]any{
		"shop_id": otherShopID, "item_name": "Stolen",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_shop_item other-user shop: isErr=%v text=%q", isErr, text)
	}

	// ── Conditions ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_condition", map[string]any{
		"character_id":  char.ID,
		"name":          "WO Poisoned",
		"type":          "poisoned",
		"source":        "Spider",
		"duration":      3,
		"duration_type": "round",
		"saving_throw":  "con",
		"save_dc":       13,
		"description":   "venom",
	})
	if isErr {
		t.Fatalf("create_condition error: %s", text)
	}
	condID := mcpNum(out["id"])
	if condID <= 0 || out["name"] != "WO Poisoned" || mcpNum(out["character_id"]) != char.ID {
		t.Fatalf("create_condition unexpected result: %+v", out)
	}
	if started, _ := out["started_at"].(string); started == "" {
		t.Errorf("create_condition missing started_at: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_conditions", map[string]any{"character_id": char.ID})
	if isErr {
		t.Fatalf("list_conditions error: %s", text)
	}
	conds := mcpMapSlice(t, out["conditions"])
	if len(conds) != 1 || mcpNum(conds[0]["id"]) != condID || conds[0]["type"] != "poisoned" {
		t.Errorf("list_conditions unexpected: %+v", conds)
	}
	if mcpNum(out["count"]) != 1 {
		t.Errorf("list_conditions count = %v, want 1", out["count"])
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_condition", map[string]any{
		"character_id": char.ID, "name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_condition missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_condition", map[string]any{
		"character_id": char.ID, "name": "Bad", "type": "bogus",
	}); !isErr || !strings.Contains(text, "type must be") {
		t.Errorf("create_condition invalid type: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_condition", map[string]any{
		"character_id": otherCharID, "name": "Stolen Condition", "type": "other",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_condition other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_conditions", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_conditions other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── Feats ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_feat", map[string]any{
		"character_id":  char.ID,
		"name":          "WO Tough",
		"description":   "More HP",
		"prerequisites": "Str 13",
		"source":        "PHB",
		"level_gained":  4,
	})
	if isErr {
		t.Fatalf("create_feat error: %s", text)
	}
	featID := mcpNum(out["id"])
	if featID <= 0 || out["name"] != "WO Tough" || mcpNum(out["character_id"]) != char.ID {
		t.Fatalf("create_feat unexpected result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_feats", map[string]any{"character_id": char.ID})
	if isErr {
		t.Fatalf("list_feats error: %s", text)
	}
	feats := mcpMapSlice(t, out["feats"])
	if len(feats) != 1 || mcpNum(feats[0]["id"]) != featID || feats[0]["name"] != "WO Tough" {
		t.Errorf("list_feats unexpected: %+v", feats)
	}
	if mcpNum(out["count"]) != 1 {
		t.Errorf("list_feats count = %v, want 1", out["count"])
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_feat", map[string]any{
		"character_id": char.ID, "name": "  ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_feat missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_feat", map[string]any{
		"character_id": otherCharID, "name": "Stolen Feat",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_feat other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_feats", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_feats other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── Companions ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_companion", map[string]any{
		"character_id": char.ID,
		"name":         "WO Wolf",
		"type":         "companion",
		"race":         "Wolf",
		"hp_max":       15,
		"hp_current":   12,
		"ac":           13,
		"str":          12,
		"dex":          15,
		"con":          12,
		"int":          3,
		"wis":          12,
		"cha":          6,
		"speed":        40,
		"notes":        "loyal",
	})
	if isErr {
		t.Fatalf("create_companion error: %s", text)
	}
	compID := mcpNum(out["id"])
	if compID <= 0 || out["name"] != "WO Wolf" || mcpNum(out["character_id"]) != char.ID || out["is_alive"] != true {
		t.Fatalf("create_companion unexpected result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_companions", map[string]any{"character_id": char.ID})
	if isErr {
		t.Fatalf("list_companions error: %s", text)
	}
	comps := mcpMapSlice(t, out["companions"])
	if len(comps) != 1 || mcpNum(comps[0]["id"]) != compID || comps[0]["race"] != "Wolf" || mcpNum(comps[0]["hp_max"]) != 15 {
		t.Errorf("list_companions unexpected: %+v", comps)
	}
	if mcpNum(out["count"]) != 1 {
		t.Errorf("list_companions count = %v, want 1", out["count"])
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_companion", map[string]any{
		"character_id": char.ID, "name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_companion missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_companion", map[string]any{
		"character_id": char.ID, "name": "Bad Type", "type": "dragon",
	}); !isErr || !strings.Contains(text, "type must be") {
		t.Errorf("create_companion invalid type: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_companion", map[string]any{
		"character_id": otherCharID, "name": "Stolen Companion",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_companion other-user character: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_companions", map[string]any{
		"character_id": otherCharID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_companions other-user character: isErr=%v text=%q", isErr, text)
	}

	// ── Crafting recipes ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_crafting_recipe", map[string]any{
		"name":                 "WO Elixir",
		"description":          "A test elixir",
		"category":             "potion",
		"difficulty_dc":        12,
		"crafting_time_hours":  2.5,
		"required_tools":       `["alchemist's supplies"]`,
		"required_materials":   `[{"name":"Herb","quantity":1}]`,
		"result_item_name":     "WO Elixir",
		"result_item_category": "potion",
		"result_quantity":      2,
		"result_description":   "heals 1d8",
	})
	if isErr {
		t.Fatalf("create_crafting_recipe error: %s", text)
	}
	recipeID := mcpNum(out["id"])
	if recipeID <= 0 || out["name"] != "WO Elixir" || mcpNum(out["user_id"]) <= 0 {
		t.Fatalf("create_crafting_recipe unexpected result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_crafting_recipes", map[string]any{})
	if isErr {
		t.Fatalf("list_crafting_recipes error: %s", text)
	}
	recipes := mcpMapSlice(t, out["crafting_recipes"])
	foundRecipe := false
	for _, r := range recipes {
		if r["name"] == "WO Other Recipe" {
			t.Errorf("list_crafting_recipes leaked another user's recipe")
		}
		if mcpNum(r["id"]) == recipeID {
			foundRecipe = true
			if r["category"] != "potion" || mcpNum(r["difficulty_dc"]) != 12 {
				t.Errorf("list_crafting_recipes unexpected recipe: %+v", r)
			}
		}
	}
	if !foundRecipe {
		t.Errorf("list_crafting_recipes missing recipe %d", recipeID)
	}
	if mcpNum(out["count"]) != int64(len(recipes)) {
		t.Errorf("list_crafting_recipes count = %v, want %d", out["count"], len(recipes))
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_crafting_recipe", map[string]any{
		"name": "  ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_crafting_recipe missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_crafting_recipe", map[string]any{
		"name": "Bad Recipe", "category": "bogus",
	}); !isErr || !strings.Contains(text, "category must be") {
		t.Errorf("create_crafting_recipe invalid category: isErr=%v text=%q", isErr, text)
	}

	// ── Combat log ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_log_entry", map[string]any{
		"campaign_id":     camp.ID,
		"actor_name":      "WO Goblin",
		"action":          "attack",
		"target_name":     "WO Test Hero",
		"damage":          8,
		"damage_type":     "slashing",
		"roll_expression": "1d20+4",
		"roll_total":      15,
		"is_critical":     true,
		"description":     "a hit",
	})
	if isErr {
		t.Fatalf("create_combat_log_entry error: %s", text)
	}
	entryID := mcpNum(out["id"])
	if entryID <= 0 || out["actor_name"] != "WO Goblin" || mcpNum(out["campaign_id"]) != camp.ID || out["is_critical"] != true {
		t.Fatalf("create_combat_log_entry unexpected result: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_combat_log", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_combat_log error: %s", text)
	}
	entries := mcpMapSlice(t, out["entries"])
	if len(entries) != 1 || mcpNum(entries[0]["id"]) != entryID || entries[0]["actor_name"] != "WO Goblin" {
		t.Errorf("list_combat_log unexpected: %+v", entries)
	}
	if mcpNum(out["count"]) != 1 {
		t.Errorf("list_combat_log count = %v, want 1", out["count"])
	}

	// Without a campaign filter the log spans owned campaigns only.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_combat_log", map[string]any{})
	if isErr {
		t.Fatalf("list_combat_log all error: %s", text)
	}
	allEntries := mcpMapSlice(t, out["entries"])
	foundEntry := false
	for _, e := range allEntries {
		if e["actor_name"] == "WO Other Goblin" {
			t.Errorf("list_combat_log leaked another user's entry")
		}
		if mcpNum(e["id"]) == entryID {
			foundEntry = true
		}
	}
	if !foundEntry {
		t.Errorf("list_combat_log all missing entry %d: %+v", entryID, allEntries)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_log_entry", map[string]any{
		"campaign_id": camp.ID, "actor_name": "  ", "action": "attack",
	}); !isErr || !strings.Contains(text, "actor_name is required") {
		t.Errorf("create_combat_log_entry missing actor: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_log_entry", map[string]any{
		"actor_name": "No Camp", "action": "attack",
	}); !isErr || !strings.Contains(text, "provide either campaign_id or campaign") {
		t.Errorf("create_combat_log_entry missing campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_combat_log_entry", map[string]any{
		"campaign_id": otherCampID, "actor_name": "Invader", "action": "attack",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_combat_log_entry other-user campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_combat_log", map[string]any{
		"campaign_id": otherCampID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_combat_log other-user campaign: isErr=%v text=%q", isErr, text)
	}
}
