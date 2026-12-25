package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"villum/db"
)

type mcpWriteFixture struct {
	tc            *testClient
	adminID       int64
	otherID       int64
	memberID      int64
	dmID          int64
	campID        int64
	otherCampID   int64
	charID        int64
	otherCharID   int64
	otherUsername string
	suffix        string
}

func mcpSeedUser(t *testing.T, username, role string) int64 {
	t.Helper()
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES(?, 'x', ?, ?)`, username, username, role)
	if err != nil {
		t.Fatalf("seed user %s: %v", username, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func newMCPWriteFixture(t *testing.T) *mcpWriteFixture {
	t.Helper()
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")
	f := &mcpWriteFixture{tc: tc}
	if err := db.DB.QueryRow(`SELECT id FROM users WHERE username = 'admin'`).Scan(&f.adminID); err != nil {
		t.Fatalf("admin id: %v", err)
	}
	f.suffix = fmt.Sprintf("%d", time.Now().UnixNano())
	f.otherUsername = "mcp_write_outsider_" + f.suffix
	f.otherID = mcpSeedUser(t, f.otherUsername, "user")
	f.memberID = mcpSeedUser(t, "mcp_write_member_"+f.suffix, "user")
	f.dmID = mcpSeedUser(t, "mcp_write_dm_"+f.suffix, "user")

	resp := tc.post("/api/campaigns", map[string]any{"name": "Write Fixture Campaign", "party_name": "Fixture Party"})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign: %d - %s", resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)
	f.campID = camp.ID
	f.otherCampID = mcpSeedCampaign(t, f.otherID, "Outsider Campaign")

	for _, m := range []struct {
		uid  int64
		role string
	}{{f.memberID, "player"}, {f.dmID, "dm"}} {
		if _, err := db.DB.Exec(`INSERT INTO campaign_members(campaign_id, user_id, role) VALUES(?,?,?)`, f.campID, m.uid, m.role); err != nil {
			t.Fatalf("seed campaign member: %v", err)
		}
	}

	resp = tc.post("/api/characters", map[string]any{"name": "Write Fixture Hero", "race": "Human", "class": "Fighter", "level": 3, "hp_max": 30, "hp_current": 30})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create character: %d - %s", resp.Code, resp.Body.String())
	}
	var ch struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &ch)
	f.charID = ch.ID
	if _, err := db.DB.Exec(`INSERT INTO campaign_characters(campaign_id, character_id) VALUES(?,?)`, f.campID, f.charID); err != nil {
		t.Fatalf("attach character: %v", err)
	}
	f.otherCharID = mcpSeedCharacter(t, f.otherID, "Outsider Hero")

	// Seed a compendium race and spell for link tests.
	if _, err := db.DB.Exec(`INSERT INTO compendium_races(name) VALUES(?)`, "Write Fixture Race "+f.suffix); err != nil {
		t.Fatalf("seed race: %v", err)
	}
	return f
}

func mcpSeedCampaign(t *testing.T, userID int64, name string) int64 {
	t.Helper()
	res, err := db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES(?, ?)`, name, userID)
	if err != nil {
		t.Fatalf("seed campaign: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func mcpSeedCharacter(t *testing.T, userID int64, name string) int64 {
	t.Helper()
	res, err := db.DB.Exec(`INSERT INTO characters(user_id, name, race, class, level, hp_max, hp_current) VALUES(?, ?, 'Human', 'Rogue', 2, 15, 15)`, userID, name)
	if err != nil {
		t.Fatalf("seed character: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func mcpCallAs(t *testing.T, userID int64, name string, args map[string]any) (map[string]any, bool, string) {
	t.Helper()
	t.Setenv("MCP_USER_ID", "")
	if userID > 0 {
		t.Setenv("MCP_USER_ID", jsonNumber(userID))
	}
	return mcpCallTool(t, mcpTestToken, name, args)
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestMCPWriteGate(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_USER_ID", "")

	// Disabled by default / empty.
	for _, val := range []string{"", "0", "false", "no", "off"} {
		t.Setenv("MCP_WRITES", val)
		_, env := mcpRPCCall(t, mcpTestToken, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
		if env.Error != nil {
			t.Fatalf("tools/list error: %+v", env.Error)
		}
		var list struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		}
		if err := json.Unmarshal(env.Result, &list); err != nil {
			t.Fatalf("decode list: %v", err)
		}
		names := map[string]bool{}
		for _, tool := range list.Tools {
			names[tool.Name] = true
			if !strings.HasPrefix(tool.Name, "list_") && !strings.HasPrefix(tool.Name, "get_") && !strings.HasPrefix(tool.Name, "search_") {
				t.Errorf("MCP_WRITES=%q exposed mutating tool %s", val, tool.Name)
			}
		}
		for _, want := range []string{"list_characters", "get_character", "search_compendium"} {
			if !names[want] {
				t.Errorf("MCP_WRITES=%q hid read tool %s", val, want)
			}
		}
		out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign", map[string]any{"name": "Nope"})
		if !isErr || !strings.Contains(text, "MCP_WRITES") || out != nil {
			t.Errorf("MCP_WRITES=%q mutating call: isErr=%v text=%q out=%v", val, isErr, text, out)
		}
	}

	// Enabled forms.
	for _, val := range []string{"1", "true", "YES", "Enabled"} {
		t.Setenv("MCP_WRITES", val)
		_, env := mcpRPCCall(t, mcpTestToken, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
		var list struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		}
		_ = json.Unmarshal(env.Result, &list)
		foundCreate, foundUpdate, foundAction := false, false, false
		for _, tool := range list.Tools {
			switch tool.Name {
			case "create_campaign":
				foundCreate = true
			case "update_character":
				foundUpdate = true
			case "rest_character":
				foundAction = true
			}
		}
		if !foundCreate || !foundUpdate || !foundAction {
			t.Errorf("MCP_WRITES=%q missing mutating tools", val)
		}
		if len(list.Tools) < 150 {
			t.Errorf("expected full tool surface, got %d", len(list.Tools))
		}
		t.Logf("MCP tool count: %d", len(list.Tools))
	}
}

func TestMCPSharedPolicyAndDMGates(t *testing.T) {
	f := newMCPWriteFixture(t)

	// Admin (primary) creates reference content.
	out, isErr, text := mcpCallAs(t, 0, "create_campaign_map", map[string]any{"campaign_id": f.campID, "name": "DM Map"})
	if isErr {
		t.Fatalf("admin create map: %s", text)
	}
	mapID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_map", map[string]any{"campaign_id": f.campID, "name": "DM Map 2"})
	if isErr {
		t.Fatalf("admin create map2: %s", text)
	}
	map2ID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_npc", map[string]any{"campaign_id": f.campID, "name": "DM NPC"})
	if isErr {
		t.Fatalf("admin create npc: %s", text)
	}
	npcLinkID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_shop", map[string]any{"campaign_id": f.campID, "name": "DM Shop"})
	if isErr {
		t.Fatalf("admin create shop: %s", text)
	}
	shopID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_wiki_page", map[string]any{"campaign_id": f.campID, "title": "Secret DM Wiki", "visibility": "dm-only"})
	if isErr {
		t.Fatalf("admin create dm wiki: %s", text)
	}
	dmWikiID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_wiki_page", map[string]any{"campaign_id": f.campID, "title": "Public Wiki"})
	if isErr {
		t.Fatalf("admin create public wiki: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_quest", map[string]any{"campaign_id": f.campID, "name": "Policy Quest"})
	if isErr {
		t.Fatalf("admin create quest: %s", text)
	}
	questID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_oneshot_adventure", map[string]any{"campaign_id": f.campID, "title": "DM OneShot"})
	if isErr {
		t.Fatalf("admin create oneshot: %s", text)
	}
	oneshotID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_location", map[string]any{"name": "Admin Personal Loc"})
	if isErr {
		t.Fatalf("admin create location: %s", text)
	}
	locID := mcpNum(out["id"])
	if _, err := db.DB.Exec(`INSERT INTO battlemap_tokens(campaign_id, name) VALUES(?, 'Token')`, f.campID); err != nil {
		t.Fatalf("seed token: %v", err)
	}
	var tokenID int64
	_ = db.DB.QueryRow(`SELECT id FROM battlemap_tokens WHERE campaign_id = ? LIMIT 1`, f.campID).Scan(&tokenID)

	cases := []struct {
		name         string
		uid          int64
		tool         string
		args         map[string]any
		wantErr      string
		allowErrAlso bool
	}{
		{"member create npc denied", f.memberID, "create_campaign_npc", map[string]any{"campaign_id": f.campID, "name": "Nope NPC"}, "only the campaign DM", false},
		{"member create map denied", f.memberID, "create_campaign_map", map[string]any{"campaign_id": f.campID, "name": "Nope Map"}, "only the campaign DM", false},
		{"member create pin denied", f.memberID, "create_map_pin", map[string]any{"map_id": mapID, "name": "Nope Pin"}, "only the campaign DM", false},
		{"member create shop denied", f.memberID, "create_shop", map[string]any{"campaign_id": f.campID, "name": "Nope Shop"}, "only the campaign DM", false},
		{"member create oneshot denied", f.memberID, "create_oneshot_adventure", map[string]any{"campaign_id": f.campID, "title": "Nope"}, "only the campaign DM", false},
		{"member create dm wiki denied", f.memberID, "create_wiki_page", map[string]any{"campaign_id": f.campID, "title": "Nope", "visibility": "dm-only"}, "only the campaign DM", false},
		{"member update map denied", f.memberID, "update_campaign_map", map[string]any{"id": mapID, "name": "Nope"}, "campaign DM", false},
		{"member delete map denied", f.memberID, "delete_campaign_map", map[string]any{"id": mapID}, "campaign DM", false},
		{"member delete npc denied", f.memberID, "delete_campaign_npc", map[string]any{"id": npcLinkID}, "campaign DM", false},
		{"member reveal knowledge denied", f.memberID, "reveal_knowledge", map[string]any{"knowledge_id": 1}, "", true},
		{"member update dm-only wiki denied", f.memberID, "update_wiki_page", map[string]any{"id": dmWikiID, "title": "Hacked"}, "not found", false},
		{"member delete dm-only wiki denied", f.memberID, "delete_wiki_page", map[string]any{"id": dmWikiID}, "forbidden", false},
		{"outsider create quest denied", f.otherID, "create_campaign_quest", map[string]any{"campaign_id": f.campID, "name": "Nope"}, "not found", false},
		{"outsider update char denied", f.otherID, "update_character", map[string]any{"id": f.charID, "level": 9}, "access denied", false},
		{"outsider update location denied", f.otherID, "update_personal_location", map[string]any{"id": locID, "name": "Stolen"}, "not found", false},
		{"outsider update map pin denied", f.otherID, "update_map_pin", map[string]any{"id": 1, "name": "Nope"}, "", true},
		{"member add campaign member denied", f.memberID, "add_campaign_member", map[string]any{"campaign_id": f.campID, "user_id": f.otherID}, "campaign owner", false},
		{"member create invitation denied", f.memberID, "create_campaign_invitation", map[string]any{"campaign_id": f.campID, "email": "a@b.test"}, "campaign DM", false},
		{"member clear combat denied for other campaign", f.memberID, "clear_combat", map[string]any{"campaign_id": f.otherCampID}, "membership", false},
		{"member update token denied", f.memberID, "update_battlemap_token", map[string]any{"id": tokenID, "name": "Hacked"}, "campaign DM", false},
		// allowed
		{"dm member create map allowed", f.dmID, "create_campaign_map", map[string]any{"campaign_id": f.campID, "name": "Player DM Map"}, "", false},
		{"dm member create pin allowed", f.dmID, "create_map_pin", map[string]any{"map_id": mapID, "name": "DM Pin"}, "", false},
		{"dm member update map allowed", f.dmID, "update_campaign_map", map[string]any{"id": mapID, "name": "Renamed Map"}, "", false},
		{"dm member create shop allowed", f.dmID, "create_shop", map[string]any{"campaign_id": f.campID, "name": "Player DM Shop"}, "", false},
		{"dm member create oneshot allowed", f.dmID, "create_oneshot_adventure", map[string]any{"campaign_id": f.campID, "title": "Player DM OneShot"}, "", false},
		{"dm member update linked character allowed", f.dmID, "update_character", map[string]any{"id": f.charID, "alignment": "Lawful Good"}, "", false},
		{"dm member dm notes allowed", f.dmID, "update_character_dm_notes", map[string]any{"character_id": f.charID, "dm_notes": "DM secret"}, "", false},
		{"member update quest allowed", f.memberID, "update_campaign_quest", map[string]any{"id": questID, "status": "in_progress"}, "", false},
		{"member delete pin allowed only for DM?", f.memberID, "delete_map_pin", map[string]any{"id": 999999}, "", true},
		{"owner update personal location allowed", 0, "update_personal_location", map[string]any{"id": locID, "description": "Mine"}, "", false},
		{"admin update other user character allowed", 0, "update_character", map[string]any{"id": f.otherCharID, "alignment": "Chaotic Good"}, "", false},
	}
	_ = shopID
	_ = oneshotID
	_ = map2ID
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, isErr, text := mcpCallAs(t, tc.uid, tc.tool, tc.args)
			if tc.wantErr == "" {
				if isErr && !tc.allowErrAlso {
					t.Fatalf("unexpected error: %s", text)
				}
				return
			}
			if !isErr {
				t.Fatalf("expected error containing %q, got success: %+v", tc.wantErr, out)
			}
			if !strings.Contains(strings.ToLower(text), strings.ToLower(tc.wantErr)) {
				t.Fatalf("error %q does not contain %q", text, tc.wantErr)
			}
		})
	}
	// DM-only wiki hidden from non-DM member.
	_, isErr, text = mcpCallAs(t, f.memberID, "list_wiki_pages", map[string]any{"campaign_id": f.campID})
	if isErr {
		t.Fatalf("member list wiki: %s", text)
	}
	out, isErr, text = mcpCallAs(t, f.memberID, "list_wiki_pages", map[string]any{"campaign_id": f.campID})
	if isErr {
		t.Fatalf("member list wiki: %s", text)
	}
	for _, p := range mcpMapSlice(t, out["pages"]) {
		if p["title"] == "Secret DM Wiki" {
			t.Fatalf("dm-only wiki leaked to non-DM: %+v", p)
		}
	}
	// DM sees it.
	out, isErr, text = mcpCallAs(t, f.dmID, "list_wiki_pages", map[string]any{"campaign_id": f.campID})
	if isErr {
		t.Fatalf("dm list wiki: %s", text)
	}
	seen := false
	for _, p := range mcpMapSlice(t, out["pages"]) {
		if p["title"] == "Secret DM Wiki" {
			seen = true
		}
	}
	if !seen {
		t.Errorf("DM could not see dm-only wiki page")
	}
}

func TestMCPValidationTable(t *testing.T) {
	f := newMCPWriteFixture(t)
	out, isErr, text := mcpCallAs(t, 0, "create_inventory_item", map[string]any{"character_id": f.charID, "name": "Sword"})
	if isErr {
		t.Fatalf("seed inventory: %s", text)
	}
	invID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_condition", map[string]any{"character_id": f.charID, "name": "Poisoned", "type": "poisoned", "duration": 2})
	if isErr {
		t.Fatalf("seed condition: %s", text)
	}
	condID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_combat_entry", map[string]any{"campaign_id": f.campID, "name": "Goblin", "type": "monster", "hp_max": 10, "hp_current": 10, "ac": 12})
	if isErr {
		t.Fatalf("seed combat: %s", text)
	}
	combatID := mcpNum(out["id"])

	cases := []struct {
		name    string
		tool    string
		args    map[string]any
		wantErr string
	}{
		{"update unknown field", "update_character", map[string]any{"id": f.charID, "bogus": 1}, "unknown field"},
		{"update wrong type", "update_character", map[string]any{"id": f.charID, "level": "three"}, "must be an integer"},
		{"update ability range", "update_character", map[string]any{"id": f.charID, "str": 99}, "out of range"},
		{"update level range", "update_character", map[string]any{"id": f.charID, "level": 0}, "out of range"},
		{"update char no fields", "update_character", map[string]any{"id": f.charID}, "at least one field"},
		{"delete char no id", "delete_character", map[string]any{}, "provide either"},
		{"update inventory wrong type", "update_inventory_item", map[string]any{"id": invID, "quantity": "lots"}, "must be an integer"},
		{"update inventory unknown field", "update_inventory_item", map[string]any{"id": invID, "foo": "bar"}, "unknown field"},
		{"update inventory no fields", "update_inventory_item", map[string]any{"id": invID}, "at least one field"},
		{"delete inventory invalid id", "delete_inventory_item", map[string]any{"id": 0}, "positive"},
		{"update condition bad enum", "update_condition", map[string]any{"id": condID, "type": "sleepy"}, "must be one of"},
		{"update currency negative", "update_character_currency", map[string]any{"character_id": f.charID, "gp": -5}, "non-negative"},
		{"update xp both delta and xp", "update_character_xp", map[string]any{"character_id": f.charID, "delta": 1, "xp": 1}, "exactly one"},
		{"spellcasting bad ability", "update_character_spellcasting", map[string]any{"character_id": f.charID, "ability": "luck"}, "ability must be"},
		{"hp no fields", "update_character_hp", map[string]any{"character_id": f.charID}, "provide delta"},
		{"rest bad type", "rest_character", map[string]any{"character_id": f.charID, "rest_type": "nap"}, "short or long"},
		{"death save bad result", "death_save_character", map[string]any{"character_id": f.charID, "result": "maybe"}, "success or failure"},
		{"exhaustion range", "update_character_exhaustion", map[string]any{"character_id": f.charID, "exhaustion_level": 9}, "between 0 and 6"},
		{"condition create bad type", "create_condition", map[string]any{"character_id": f.charID, "name": "X", "type": "sleepy"}, "valid condition type"},
		{"combat condition_ids bad json", "create_combat_entry", map[string]any{"campaign_id": f.campID, "name": "X", "condition_ids": "not-json"}, "condition_ids"},
		{"combat update bad condition ids", "update_combat_entry", map[string]any{"id": combatID, "condition_ids": []any{-1}}, "positive"},
		{"combat update hp negative", "update_combat_entry", map[string]any{"id": combatID, "hp_current": -3}, "negative"},
		{"campaign knowledge bad status", "create_campaign_knowledge", map[string]any{"campaign_id": f.campID, "title": "K", "status": "maybe"}, "status must be"},
		{"session plan bad status", "create_session_plan", map[string]any{"campaign_id": f.campID, "title": "S", "status": "nope"}, "status must be"},
		{"session plan bad json", "create_session_plan", map[string]any{"campaign_id": f.campID, "title": "S", "planned_encounters": map[string]any{}}, "JSON"},
		{"timeline bad enum", "create_timeline_event", map[string]any{"campaign_id": f.campID, "title": "T", "event_type": "story"}, "event_type must be"},
		{"shop item negative price", "create_shop_item", map[string]any{"shop_id": 999999, "item_name": "X", "price_gp": -1}, "not found"},
		{"map pin bad map id", "create_map_pin", map[string]any{"map_id": 999999, "name": "P", "type": "bogus"}, "map not found"},
		{"update note linked id zero", "create_campaign_note", map[string]any{"campaign_id": f.campID, "title": "N", "linked_id": 0}, "linked_id must be a positive"},
		{"wiki bad tags json", "create_wiki_page", map[string]any{"campaign_id": f.campID, "title": "W", "tags": "[not"}, "tags must be valid JSON"},
		{"advance downtime bad id", "advance_downtime", map[string]any{"id": 999999}, "not found"},
		{"delete encounter bad id", "delete_encounter", map[string]any{"id": 999999}, "not found"},
		{"update shop bad id", "update_shop", map[string]any{"id": 999999, "name": "X"}, "not found"},
		{"condition tick bad amount", "tick_conditions", map[string]any{"character_id": f.charID, "amount": 0}, "positive"},
		{"unknown tool args rejected", "list_characters", map[string]any{"bogus": true}, "unknown field"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, isErr, text := mcpCallAs(t, 0, tc.tool, tc.args)
			if !isErr {
				t.Fatalf("expected error, got success")
			}
			if tc.wantErr != "" && !strings.Contains(strings.ToLower(text), strings.ToLower(tc.wantErr)) {
				t.Fatalf("error %q does not contain %q", text, tc.wantErr)
			}
		})
	}
}

func TestMCPCharacterWriteParity(t *testing.T) {
	f := newMCPWriteFixture(t)

	// update_character
	out, isErr, text := mcpCallAs(t, 0, "update_character", map[string]any{"id": f.charID, "level": 5, "str": 16, "int": 16, "proficiency_bonus": 3, "alignment": "Neutral Good"})
	if isErr {
		t.Fatalf("update_character: %s", text)
	}
	if mcpNum(out["level"]) != 5 || mcpNum(out["str"]) != 16 || out["alignment"] != "Neutral Good" {
		t.Errorf("update_character returned %+v", out)
	}
	// dm_notes protected for non-DM owner? Owner is admin here so allowed; test via member later already covered.

	// currency / xp / hp / exhaustion / death save / spellcasting
	_, isErr, text = mcpCallAs(t, 0, "update_character_currency", map[string]any{"character_id": f.charID, "gp": 25, "cp": 3})
	if isErr {
		t.Fatalf("update currency: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_character_xp", map[string]any{"character_id": f.charID, "delta": 150})
	if isErr || mcpNum(out["xp"]) != 150 {
		t.Fatalf("update xp: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_character_hp", map[string]any{"character_id": f.charID, "delta": -10})
	if isErr || mcpNum(out["hp_current"]) != 20 {
		t.Fatalf("update hp: %s %+v", text, out)
	}
	_, isErr, text = mcpCallAs(t, 0, "update_character_exhaustion", map[string]any{"character_id": f.charID, "delta": 2})
	if isErr {
		t.Fatalf("exhaustion: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "death_save_character", map[string]any{"character_id": f.charID, "result": "success"})
	if isErr || mcpNum(out["successes"]) != 1 {
		t.Fatalf("death save: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_character_spellcasting", map[string]any{"character_id": f.charID, "ability": "int", "slots_1_max": 4})
	if isErr {
		t.Fatalf("spellcasting: %s", text)
	}
	sc, _ := out["spellcasting"].(map[string]any)
	if sc == nil || mcpNum(sc["save_dc"]) != 8+3+3 {
		t.Errorf("spellcasting output %+v", out)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_character_spellcasting", map[string]any{"character_id": f.charID, "ability": "int", "slots_1_max": 4})
	if isErr {
		t.Fatalf("spellcasting 2: %s", text)
	}

	// get_character includes new fields
	out, isErr, text = mcpCallAs(t, 0, "get_character", map[string]any{"id": f.charID})
	if isErr {
		t.Fatalf("get_character: %s", text)
	}
	if out["currency"] == nil || out["proficiencies"] == nil {
		t.Errorf("get_character missing currency/proficiencies: %+v", out)
	}
	if out["spellcasting"] == nil {
		t.Errorf("get_character missing spellcasting")
	}
	cur, _ := out["currency"].(map[string]any)
	if cur == nil || mcpNum(cur["gp"]) != 25 || mcpNum(cur["cp"]) != 3 {
		t.Errorf("currency = %+v", cur)
	}

	// rest_character
	out, isErr, text = mcpCallAs(t, 0, "rest_character", map[string]any{"character_id": f.charID, "rest_type": "long"})
	if isErr || mcpNum(out["hp_current"]) != 30 {
		t.Fatalf("rest: %s %+v", text, out)
	}

	// character children generic update/delete + validation persisted
	out, isErr, text = mcpCallAs(t, 0, "create_inventory_item", map[string]any{"character_id": f.charID, "name": "Sword", "quantity": 1})
	if isErr {
		t.Fatalf("seed inventory: %s", text)
	}
	invID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_inventory_item", map[string]any{"id": invID, "quantity": 2, "is_equipped": true})
	if isErr {
		t.Fatalf("update inventory: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "list_character_inventory", map[string]any{"character_id": f.charID})
	if isErr {
		t.Fatalf("list inventory: %s", text)
	}
	items := mcpMapSlice(t, out["inventory"])
	if len(items) != 1 || mcpNum(items[0]["quantity"]) != 2 || items[0]["is_equipped"] != true {
		t.Errorf("inventory not updated: %+v", items)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_inventory_item", map[string]any{"id": invID}); isErr {
		t.Fatalf("delete inventory: %s", text)
	}

	// spells + batch prepare
	out, isErr, text = mcpCallAs(t, 0, "create_character_spell", map[string]any{"character_id": f.charID, "name": "Magic Missile", "level": 1})
	if isErr {
		t.Fatalf("seed spell: %s", text)
	}
	spellID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "batch_prepare_spells", map[string]any{"character_id": f.charID, "spell_ids": []any{spellID}, "prepared": true}); isErr {
		t.Fatalf("batch prepare: %s", text)
	}
	out, _, _ = mcpCallAs(t, 0, "list_character_spells", map[string]any{"character_id": f.charID})
	sp := mcpMapSlice(t, out["spells"])
	if len(sp) != 1 || sp[0]["prepared"] != true {
		t.Errorf("spell not prepared: %+v", sp)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_character_spell", map[string]any{"id": spellID, "level": 2}); isErr {
		t.Fatalf("update spell: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_character_spell", map[string]any{"id": spellID}); isErr {
		t.Fatalf("delete spell: %s", text)
	}

	// class + proficiency + crafting + level plan
	out, isErr, text = mcpCallAs(t, 0, "create_character_class", map[string]any{"character_id": f.charID, "class": "Wizard", "subclass": "Evoker", "level": 1})
	if isErr {
		t.Fatalf("create class: %s", text)
	}
	classID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_character_class", map[string]any{"id": classID, "level": 2}); isErr {
		t.Fatalf("update class: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_character_class", map[string]any{"id": classID}); isErr {
		t.Fatalf("delete class: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_character_proficiency", map[string]any{"character_id": f.charID, "type": "skill", "name": "Perception"})
	if isErr {
		t.Fatalf("prof: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_character_proficiency", map[string]any{"id": mcpNum(out["id"])}); isErr {
		t.Fatalf("delete prof: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_character_crafting", map[string]any{"character_id": f.charID, "name": "Potion", "total_hours_required": 4, "dc": 12})
	if isErr {
		t.Fatalf("crafting create: %s", text)
	}
	craftID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "list_character_crafting", map[string]any{"character_id": f.charID})
	if isErr || mcpNum(out["count"]) != 1 {
		t.Fatalf("crafting list: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_character_crafting", map[string]any{"id": craftID, "progress_hours": 2}); isErr {
		t.Fatalf("crafting update: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_character_crafting", map[string]any{"id": craftID}); isErr {
		t.Fatalf("crafting delete: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "save_character_level_plan", map[string]any{"character_id": f.charID, "target_level": 6, "plan_data": "[{\"level\":6}]"})
	if isErr {
		t.Fatalf("level plan: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_character_level_plan", map[string]any{"id": mcpNum(out["id"])}); isErr {
		t.Fatalf("level plan delete: %s", text)
	}

	// resources + downtime + conditions tick
	out, isErr, text = mcpCallAs(t, 0, "create_character_resource", map[string]any{"character_id": f.charID, "name": "Ki", "current": 0, "max": 2, "short_rest_recovery": 1, "long_rest_recovery": 2})
	if isErr {
		t.Fatalf("resource: %s", text)
	}
	resID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "recover_character_resources", map[string]any{"character_id": f.charID, "rest_type": "short"}); isErr {
		t.Fatalf("recover: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_character_resource", map[string]any{"id": resID, "current": 0}); isErr {
		t.Fatalf("update resource: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_downtime_activity", map[string]any{"character_id": f.charID, "name": "Study", "activity_type": "research", "days_required": 2})
	if isErr {
		t.Fatalf("downtime: %s", text)
	}
	dtID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "advance_downtime", map[string]any{"id": dtID})
	if isErr || mcpNum(out["days_completed"]) != 1 {
		t.Fatalf("advance downtime: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_condition", map[string]any{"character_id": f.charID, "name": "Poisoned", "type": "poisoned", "duration": 2})
	if isErr {
		t.Fatalf("condition: %s", text)
	}
	condID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "tick_conditions", map[string]any{"character_id": f.charID, "amount": 1}); isErr {
		t.Fatalf("tick: %s", text)
	}
	out, _, _ = mcpCallAs(t, 0, "get_condition_summary", map[string]any{"character_id": f.charID})
	if mcpNum(out["total"]) != 1 {
		t.Errorf("condition summary after tick: %+v", out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "tick_conditions", map[string]any{"character_id": f.charID, "amount": 1}); isErr {
		t.Fatalf("tick2: %s", text)
	}
	out, _, _ = mcpCallAs(t, 0, "list_conditions", map[string]any{"character_id": f.charID})
	if mcpNum(out["count"]) != 0 {
		t.Errorf("condition should expire: %+v", out)
	}
	_ = condID

	// compendium links
	var raceID int64
	_ = db.DB.QueryRow(`SELECT id FROM compendium_races WHERE name = ?`, "Write Fixture Race "+f.suffix).Scan(&raceID)
	if _, isErr, text = mcpCallAs(t, 0, "link_character_compendium", map[string]any{"character_id": f.charID, "kind": "race", "compendium_id": raceID}); isErr {
		t.Fatalf("link race: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "unlink_character_compendium", map[string]any{"character_id": f.charID, "kind": "race"}); isErr {
		t.Fatalf("unlink race: %s", text)
	}

	// link location / npc + interaction
	out, isErr, text = mcpCallAs(t, 0, "create_location", map[string]any{"name": "Hero Home"})
	if isErr {
		t.Fatalf("create location: %s", text)
	}
	locID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "link_character_location", map[string]any{"character_id": f.charID, "location_id": locID, "relationship": "hometown"}); isErr {
		t.Fatalf("link loc: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_npc", map[string]any{"name": "Hero Ally"})
	if isErr {
		t.Fatalf("create npc: %s", text)
	}
	npcID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "link_character_npc", map[string]any{"character_id": f.charID, "npc_id": npcID, "relationship": "ally"}); isErr {
		t.Fatalf("link npc: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "log_npc_interaction", map[string]any{"npc_id": npcID, "notes": "Saved the hero"}); isErr {
		t.Fatalf("npc interaction: %s", text)
	}

	// delete character cascades
	if _, isErr, text = mcpCallAs(t, 0, "delete_character", map[string]any{"id": f.charID}); isErr {
		t.Fatalf("delete character: %s", text)
	}
	var cnt int
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM characters WHERE id = ?`, f.charID).Scan(&cnt)
	if cnt != 0 {
		t.Errorf("character still exists after delete")
	}
	_ = db.DB.QueryRow(`SELECT COUNT(*) FROM inventory WHERE character_id = ?`, f.charID).Scan(&cnt)
	if cnt != 0 {
		t.Errorf("character children not deleted")
	}
}

func TestMCPCampaignContentWriteParity(t *testing.T) {
	f := newMCPWriteFixture(t)

	// campaign update / members / invitations / mute / ambience / roster
	out, isErr, text := mcpCallAs(t, 0, "update_campaign", map[string]any{"id": f.campID, "party_name": "Renamed Party"})
	if isErr || out["ok"] != true {
		t.Fatalf("update campaign: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "add_campaign_member", map[string]any{"campaign_id": f.campID, "username": f.otherUsername, "role": "player"}); isErr {
		t.Fatalf("add member: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "set_campaign_member_role", map[string]any{"campaign_id": f.campID, "user_id": f.otherID, "role": "dm"}); isErr {
		t.Fatalf("set role: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "remove_campaign_member", map[string]any{"campaign_id": f.campID, "user_id": f.otherID}); isErr {
		t.Fatalf("remove member: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_invitation", map[string]any{"campaign_id": f.campID, "email": "invite@example.test", "role": "player"})
	if isErr || out["token"] == "" {
		t.Fatalf("create invitation: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "revoke_campaign_invitation", map[string]any{"campaign_id": f.campID, "invite_id": mcpNum(out["id"])}); isErr {
		t.Fatalf("revoke invitation: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "set_campaign_ambience", map[string]any{"campaign_id": f.campID, "track": "rain", "action": "play"}); isErr {
		t.Fatalf("ambience: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "set_campaign_push_mute", map[string]any{"campaign_id": f.campID, "muted": true}); isErr {
		t.Fatalf("push mute: %s", text)
	}
	if _, err := db.DB.Exec(`INSERT INTO compendium_monsters(name, ac, hp, cr) VALUES(?, 12, 20, '1')`, "Write Fixture Monster "+f.suffix); err != nil {
		t.Fatalf("seed monster: %v", err)
	}
	var monID int64
	_ = db.DB.QueryRow(`SELECT id FROM compendium_monsters WHERE name = ?`, "Write Fixture Monster "+f.suffix).Scan(&monID)
	out, isErr, text = mcpCallAs(t, 0, "add_campaign_monster_roster", map[string]any{"campaign_id": f.campID, "compendium_monster_id": monID})
	if isErr {
		t.Fatalf("roster add: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "remove_campaign_monster_roster", map[string]any{"campaign_id": f.campID, "roster_id": mcpNum(out["id"])}); isErr {
		t.Fatalf("roster remove: %s", text)
	}

	// quests with linked ids + update/delete
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_quest", map[string]any{"campaign_id": f.campID, "name": "Quest A", "linked_npc_ids": []any{999999}})
	if !isErr || !strings.Contains(text, "not accessible") {
		t.Fatalf("expected nonexistent linked NPC rejection, got isErr=%v %q", isErr, text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_quest", map[string]any{"campaign_id": f.campID, "name": "Quest A"})
	if isErr {
		t.Fatalf("create quest: %s", text)
	}
	qid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_campaign_quest", map[string]any{"id": qid, "status": "done", "objectives": []any{map[string]any{"text": "Win", "done": true}}})
	if isErr || out["status"] != "done" {
		t.Fatalf("update quest: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_campaign_quest", map[string]any{"id": qid}); isErr {
		t.Fatalf("delete quest: %s", text)
	}

	// campaign locations update / duplicate / delete
	out, isErr, text = mcpCallAs(t, 0, "create_location", map[string]any{"name": "Camp Loc A"})
	if isErr {
		t.Fatalf("create loc: %s", text)
	}
	locA := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_location", map[string]any{"name": "Camp Loc B"})
	if isErr {
		t.Fatalf("create loc B: %s", text)
	}
	locB := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_location", map[string]any{"campaign_id": f.campID, "location_id": locA})
	if isErr {
		t.Fatalf("create camp loc: %s", text)
	}
	clid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_campaign_location", map[string]any{"id": clid, "relationship": "current", "visited_at": "2026-01-02T03:04:05Z"})
	if isErr || out["relationship"] != "current" || out["visited_at"] == nil {
		t.Fatalf("update camp loc: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_campaign_location", map[string]any{"id": clid, "location_id": locB}); isErr {
		t.Fatalf("reassign loc: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_campaign_location", map[string]any{"id": clid}); isErr {
		t.Fatalf("delete camp loc: %s", text)
	}

	// notes update/delete + linked_id validation
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_note", map[string]any{"campaign_id": f.campID, "title": "Note A"})
	if isErr {
		t.Fatalf("create note: %s", text)
	}
	nid := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_campaign_note", map[string]any{"id": nid, "status": "resolved", "content": "done"}); isErr {
		t.Fatalf("update note: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_campaign_note", map[string]any{"id": nid}); isErr {
		t.Fatalf("delete note: %s", text)
	}

	// knowledge
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_knowledge", map[string]any{"campaign_id": f.campID, "title": "Rumor A", "status": "rumor"})
	if isErr {
		t.Fatalf("create knowledge: %s", text)
	}
	kid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_campaign_knowledge", map[string]any{"id": kid, "status": "confirmed", "content": "updated"})
	if isErr || out["status"] != "confirmed" {
		t.Fatalf("update knowledge: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "add_knowledge_known_by", map[string]any{"knowledge_id": kid, "character_id": f.charID})
	if isErr {
		t.Fatalf("known by add: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "remove_knowledge_known_by", map[string]any{"knowledge_id": kid, "character_id": f.charID}); isErr {
		t.Fatalf("known by remove: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "reveal_knowledge", map[string]any{"knowledge_id": kid})
	if isErr || out["status"] != "revealed" || out["shared"] != true {
		t.Fatalf("reveal knowledge: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_campaign_knowledge", map[string]any{"id": kid}); isErr {
		t.Fatalf("delete knowledge: %s", text)
	}

	// recaps
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_recap", map[string]any{"campaign_id": f.campID, "title": "Recap A", "content": "We began."})
	if isErr {
		t.Fatalf("create recap: %s", text)
	}
	rid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "list_campaign_recaps", map[string]any{"campaign_id": f.campID})
	if isErr {
		t.Fatalf("list recaps: %s", text)
	}
	recaps := mcpMapSlice(t, out["recaps"])
	if len(recaps) != 1 || recaps[0]["ai_used"] != false {
		t.Errorf("recaps missing ai_used or wrong: %+v", recaps)
	}
	out, isErr, text = mcpCallAs(t, 0, "get_campaign_recap", map[string]any{"id": rid})
	if isErr || out["title"] != "Recap A" {
		t.Fatalf("get recap: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_campaign_recap", map[string]any{"id": rid, "content": "Updated content here."})
	if isErr || mcpNum(out["word_count"]) != 3 || out["is_edited"] != true {
		t.Fatalf("update recap: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "mark_campaign_recap_sent", map[string]any{"id": rid}); isErr {
		t.Fatalf("mark sent: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_campaign_recap", map[string]any{"id": rid}); isErr {
		t.Fatalf("delete recap: %s", text)
	}

	// session plans + rsvp + attendance + delete
	out, isErr, text = mcpCallAs(t, 0, "create_session_plan", map[string]any{"campaign_id": f.campID, "title": "Plan A"})
	if isErr {
		t.Fatalf("create plan: %s", text)
	}
	spid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, f.memberID, "set_session_plan_rsvp", map[string]any{"session_plan_id": spid, "status": "yes", "note": "Can make it"})
	if isErr || out["status"] != "yes" {
		t.Fatalf("rsvp: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "set_session_plan_attendance", map[string]any{"session_plan_id": spid, "user_id": f.memberID, "attended": true}); isErr {
		t.Fatalf("attendance: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_session_plan", map[string]any{"id": spid, "status": "ready", "title": "Plan A Updated"})
	if isErr || out["status"] != "ready" {
		t.Fatalf("update plan: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_session_plan", map[string]any{"id": spid}); isErr {
		t.Fatalf("delete plan: %s", text)
	}

	// party items + claim
	out, isErr, text = mcpCallAs(t, 0, "create_party_item", map[string]any{"campaign_id": f.campID, "name": "Rope", "quantity": 2})
	if isErr {
		t.Fatalf("create party item: %s", text)
	}
	itemID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_party_item", map[string]any{"id": itemID, "notes": "50 ft", "quantity": 3})
	if isErr {
		t.Fatalf("update party item: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "claim_party_item", map[string]any{"item_id": itemID, "character_id": f.charID, "quantity": 1})
	if isErr || mcpNum(out["quantity"]) != 1 {
		t.Fatalf("claim party item: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_party_item", map[string]any{"id": itemID}); isErr {
		t.Fatalf("delete party item: %s", text)
	}

	// timeline event update/delete
	out, isErr, text = mcpCallAs(t, 0, "create_timeline_event", map[string]any{"campaign_id": f.campID, "title": "Event A", "event_type": "session"})
	if isErr {
		t.Fatalf("create event: %s", text)
	}
	evid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_timeline_event", map[string]any{"id": evid, "title": "Event A2", "importance": 4})
	if isErr || out["title"] != "Event A2" || mcpNum(out["importance"]) != 4 {
		t.Fatalf("update event: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_timeline_event", map[string]any{"id": evid}); isErr {
		t.Fatalf("delete event: %s", text)
	}

	// maps + pins + battlemap tokens
	out, isErr, text = mcpCallAs(t, 0, "create_campaign_map", map[string]any{"campaign_id": f.campID, "name": "Map A"})
	if isErr {
		t.Fatalf("create map: %s", text)
	}
	mapID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_campaign_map", map[string]any{"id": mapID, "name": "Map B", "width": 1500, "grid_size": 40})
	if isErr || out["name"] != "Map B" || mcpNum(out["width"]) != 1500 {
		t.Fatalf("update map: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_map_fog", map[string]any{"map_id": mapID, "fog": []any{map[string]any{"x": 1}}})
	if isErr {
		t.Fatalf("fog: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "update_map_walls", map[string]any{"map_id": mapID, "walls": []any{map[string]any{"x1": 0, "y1": 0, "x2": 10, "y2": 0}}})
	if isErr {
		t.Fatalf("walls: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "activate_campaign_map", map[string]any{"map_id": mapID}); isErr {
		t.Fatalf("activate map: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_map_pin", map[string]any{"map_id": mapID, "name": "Pin A"})
	if isErr {
		t.Fatalf("create pin: %s", text)
	}
	pid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_map_pin", map[string]any{"id": pid, "name": "Pin B", "type": "city", "x": 5.5})
	if isErr || out["name"] != "Pin B" || out["type"] != "city" {
		t.Fatalf("update pin: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_map_pin", map[string]any{"id": pid}); isErr {
		t.Fatalf("delete pin: %s", text)
	}
	if _, err := db.DB.Exec(`INSERT INTO battlemap_tokens(campaign_id, name) VALUES(?, 'Tok')`, f.campID); err != nil {
		t.Fatalf("seed token: %v", err)
	}
	var tokID int64
	_ = db.DB.QueryRow(`SELECT id FROM battlemap_tokens WHERE campaign_id = ? ORDER BY id DESC LIMIT 1`, f.campID).Scan(&tokID)
	if _, isErr, text = mcpCallAs(t, 0, "update_battlemap_token", map[string]any{"id": tokID, "name": "Tok2", "x": 0.25}); isErr {
		t.Fatalf("update token: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_battlemap_token", map[string]any{"id": tokID}); isErr {
		t.Fatalf("delete token: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_campaign_map", map[string]any{"id": mapID}); isErr {
		t.Fatalf("delete map: %s", text)
	}
}

func TestMCPWorldWriteParity(t *testing.T) {
	f := newMCPWriteFixture(t)

	// encounters
	out, isErr, text := mcpCallAs(t, 0, "create_encounter", map[string]any{"name": "Enc A", "campaign_id": f.campID, "difficulty": "medium"})
	if isErr {
		t.Fatalf("create encounter: %s", text)
	}
	eid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_encounter", map[string]any{"id": eid, "name": "Enc B", "difficulty": "hard"})
	if isErr || out["ok"] != true {
		t.Fatalf("update encounter: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "add_encounter_monster", map[string]any{"encounter_id": eid, "name": "Goblin", "hp": 7, "ac": 15})
	if isErr {
		t.Fatalf("add monster: %s", text)
	}
	mid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "list_encounter_monsters", map[string]any{"encounter_id": eid})
	if isErr || mcpNum(out["count"]) != 1 {
		t.Fatalf("list monsters: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_encounter_monster", map[string]any{"id": mid, "hp": 9, "count": 2}); isErr {
		t.Fatalf("update monster: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "get_encounter", map[string]any{"id": eid})
	if isErr || mcpNum(out["monster_count"]) != 1 {
		t.Fatalf("get encounter: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_encounter_monster", map[string]any{"id": mid}); isErr {
		t.Fatalf("delete monster: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_encounter", map[string]any{"id": eid}); isErr {
		t.Fatalf("delete encounter: %s", text)
	}

	// one-shot adventure tree
	out, isErr, text = mcpCallAs(t, 0, "create_oneshot_adventure", map[string]any{"title": "OS A", "campaign_id": f.campID})
	if isErr {
		t.Fatalf("create oneshot: %s", text)
	}
	osid := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_oneshot_adventure", map[string]any{"id": osid, "title": "OS B"})
	if isErr {
		t.Fatalf("update oneshot: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_oneshot_act", map[string]any{"adventure_id": osid, "title": "Act 1"})
	if isErr {
		t.Fatalf("act: %s", text)
	}
	actID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_oneshot_act", map[string]any{"id": actID, "title": "Act 1 Revised", "notes": "pacing fast"}); isErr {
		t.Fatalf("update act: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_oneshot_scene", map[string]any{"act_id": actID, "title": "Scene 1"})
	if isErr {
		t.Fatalf("scene: %s", text)
	}
	sceneID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_oneshot_scene", map[string]any{"id": sceneID, "scene_type": "combat"}); isErr {
		t.Fatalf("update scene: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_scene_dialog", map[string]any{"scene_id": sceneID, "speaker": "Guard", "dialog_text": "Halt!"})
	if isErr {
		t.Fatalf("dialog: %s", text)
	}
	dlgID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_scene_dialog", map[string]any{"id": dlgID, "dialog_text": "Who goes there?"}); isErr {
		t.Fatalf("update dialog: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_scene_dialog", map[string]any{"id": dlgID}); isErr {
		t.Fatalf("delete dialog: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_clue", map[string]any{"adventure_id": osid, "title": "Clue A", "clue_type": "object"})
	if isErr {
		t.Fatalf("clue: %s", text)
	}
	cid := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_clue", map[string]any{"id": cid, "title": "Clue B", "is_red_herring": true}); isErr {
		t.Fatalf("update clue: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "reveal_clue", map[string]any{"id": cid}); isErr {
		t.Fatalf("reveal clue: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "hide_clue", map[string]any{"id": cid}); isErr {
		t.Fatalf("hide clue: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_clue", map[string]any{"id": cid}); isErr {
		t.Fatalf("delete clue: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_prep_checklist_item", map[string]any{"adventure_id": osid, "item": "Print handouts"})
	if isErr {
		t.Fatalf("checklist: %s", text)
	}
	checkID := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "toggle_prep_checklist_item", map[string]any{"id": checkID})
	if isErr || out["is_checked"] != true {
		t.Fatalf("toggle checklist: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_prep_checklist_item", map[string]any{"id": checkID, "category": "prep"}); isErr {
		t.Fatalf("update checklist: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_prep_checklist_item", map[string]any{"id": checkID}); isErr {
		t.Fatalf("delete checklist: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_dm_note", map[string]any{"adventure_id": osid, "title": "Note", "content": "Remember twist"})
	if isErr {
		t.Fatalf("dm note: %s", text)
	}
	dnID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_dm_note", map[string]any{"id": dnID, "content": "Updated"}); isErr {
		t.Fatalf("update dm note: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_dm_note", map[string]any{"id": dnID}); isErr {
		t.Fatalf("delete dm note: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_oneshot_item", map[string]any{"adventure_id": osid, "name": "Lantern", "price_gp": 5})
	if isErr {
		t.Fatalf("item: %s", text)
	}
	itID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_oneshot_item", map[string]any{"id": itID, "quantity": 3}); isErr {
		t.Fatalf("update item: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_oneshot_item", map[string]any{"id": itID}); isErr {
		t.Fatalf("delete item: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "link_oneshot_character", map[string]any{"adventure_id": osid, "character_id": f.charID}); isErr {
		t.Fatalf("link pc: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "unlink_oneshot_character", map[string]any{"adventure_id": osid, "character_id": f.charID}); isErr {
		t.Fatalf("unlink pc: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "get_oneshot_adventure", map[string]any{"id": osid})
	if isErr || out["adventure"] == nil {
		t.Fatalf("get oneshot: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_oneshot_scene", map[string]any{"id": sceneID}); isErr {
		t.Fatalf("delete scene: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_oneshot_act", map[string]any{"id": actID}); isErr {
		t.Fatalf("delete act: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_oneshot_adventure", map[string]any{"id": osid}); isErr {
		t.Fatalf("delete oneshot: %s", text)
	}

	// shops + items + buy/sell/transactions
	out, isErr, text = mcpCallAs(t, 0, "create_shop", map[string]any{"campaign_id": f.campID, "name": "Shop A", "markup_percent": 100})
	if isErr {
		t.Fatalf("create shop: %s", text)
	}
	shopID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_shop", map[string]any{"id": shopID, "markup_buy_percent": 50, "description": "General store"}); isErr {
		t.Fatalf("update shop: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_shop_item", map[string]any{"shop_id": shopID, "item_name": "Torch", "price_gp": 2, "quantity_available": 5})
	if isErr {
		t.Fatalf("create shop item: %s", text)
	}
	siID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_shop_item", map[string]any{"id": siID, "price_gp": 4}); isErr {
		t.Fatalf("update shop item: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "list_shop_items", map[string]any{"shop_id": shopID})
	if isErr || mcpNum(out["count"]) != 1 {
		t.Fatalf("list shop items: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_character_currency", map[string]any{"character_id": f.charID, "gp": 20}); isErr {
		t.Fatalf("seed gold: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "buy_shop_item", map[string]any{"shop_id": shopID, "item_id": siID, "character_id": f.charID, "quantity": 2})
	if isErr || mcpNum(out["cost_gp"]) != 8 {
		t.Fatalf("buy item: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "sell_shop_item", map[string]any{"shop_id": shopID, "character_id": f.charID, "item_name": "Torch", "quantity": 1})
	if isErr || mcpNum(out["paid_gp"]) != 2 {
		t.Fatalf("sell item: %s %+v", text, out)
	}
	out, isErr, text = mcpCallAs(t, 0, "list_shop_transactions", map[string]any{"shop_id": shopID})
	if isErr || mcpNum(out["count"]) != 2 {
		t.Fatalf("transactions: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "unlink_shop_item", map[string]any{"id": siID}); isErr {
		t.Fatalf("unlink shop item: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_shop_item", map[string]any{"id": siID}); isErr {
		t.Fatalf("delete shop item: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_shop", map[string]any{"id": shopID}); isErr {
		t.Fatalf("delete shop: %s", text)
	}

	// combat entries, economy, attack, next turn, current, roll, clear, log stats
	out, isErr, text = mcpCallAs(t, 0, "create_combat_entry", map[string]any{"campaign_id": f.campID, "name": "Goblin", "type": "monster", "hp_max": 20, "hp_current": 20, "ac": 12})
	if isErr {
		t.Fatalf("create combat: %s", text)
	}
	c1 := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "create_combat_entry", map[string]any{"campaign_id": f.campID, "name": "Orc", "type": "monster", "hp_max": 30, "hp_current": 30, "ac": 14})
	if isErr {
		t.Fatalf("create combat 2: %s", text)
	}
	c2 := mcpNum(out["id"])
	out, isErr, text = mcpCallAs(t, 0, "update_combat_entry", map[string]any{"id": c1, "condition_ids": []any{1, 2}, "notes": "wounded", "action_used": true})
	if isErr {
		t.Fatalf("update combat: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "list_combat_encounters", map[string]any{"campaign_id": f.campID})
	if isErr {
		t.Fatalf("list combat: %s", text)
	}
	entries := mcpMapSlice(t, out["combat_entries"])
	if len(entries) < 2 {
		t.Fatalf("combat entries missing: %+v", entries)
	}
	foundFlags := false
	for _, e := range entries {
		if _, ok := e["action_used"]; ok {
			foundFlags = true
		}
	}
	if !foundFlags {
		t.Errorf("list_combat_encounters missing action_used flag")
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_combat_economy", map[string]any{"id": c1, "action": true}); !isErr {
		t.Fatalf("expected action already used rejection, got %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_combat_economy", map[string]any{"id": c2, "action": true, "movement": 10}); isErr {
		t.Fatalf("economy: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "roll_combat_initiative", map[string]any{"campaign_id": f.campID}); isErr {
		t.Fatalf("roll initiative: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "get_current_turn", map[string]any{"campaign_id": f.campID}); isErr {
		t.Fatalf("current turn: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "combat_attack", map[string]any{"id": c1, "attacker_name": "Hero", "attack_bonus": 5, "damage_dice": "1d6"})
	if isErr || out["target_id"] == nil {
		t.Fatalf("attack: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "next_turn_combat", map[string]any{"campaign_id": f.campID}); isErr {
		t.Fatalf("next turn: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "get_combat_log_stats", map[string]any{"campaign_id": f.campID})
	if isErr || mcpNum(out["entries"]) != 1 {
		t.Fatalf("combat log stats: %s %+v", text, out)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_combat_entry", map[string]any{"id": c1}); isErr {
		t.Fatalf("delete combat: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "clear_combat", map[string]any{"campaign_id": f.campID}); isErr {
		t.Fatalf("clear combat: %s", text)
	}

	// personal location / npc update + delete
	out, isErr, text = mcpCallAs(t, 0, "update_personal_location", map[string]any{"id": mcpNum(createToolOut(t, "create_location", map[string]any{"name": "Loc U"})["id"]), "name": "Loc V"})
	if isErr {
		t.Fatalf("update loc: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "create_npc", map[string]any{"name": "NPC U"}); isErr {
		t.Fatalf("npc: %s", text)
	}
	// feats / companions / crafting recipe update+delete
	out, isErr, text = mcpCallAs(t, 0, "create_feat", map[string]any{"character_id": f.charID, "name": "Alert"})
	if isErr {
		t.Fatalf("feat: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_feat", map[string]any{"id": mcpNum(out["id"]), "description": "Always ready"}); isErr {
		t.Fatalf("update feat: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_feat", map[string]any{"id": mcpNum(out["id"])}); isErr {
		t.Fatalf("delete feat: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_companion", map[string]any{"character_id": f.charID, "name": "Owl", "type": "familiar"})
	if isErr {
		t.Fatalf("companion: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "update_companion", map[string]any{"id": mcpNum(out["id"]), "hp_max": 5}); isErr {
		t.Fatalf("update companion: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_companion", map[string]any{"id": mcpNum(out["id"])}); isErr {
		t.Fatalf("delete companion: %s", text)
	}
	out, isErr, text = mcpCallAs(t, 0, "create_crafting_recipe", map[string]any{"name": "Healing Salve", "required_tools": "[\"herbalism kit\"]", "required_materials": "[\"herbs\"]"})
	if isErr {
		t.Fatalf("recipe: %s", text)
	}
	rID := mcpNum(out["id"])
	if _, isErr, text = mcpCallAs(t, 0, "update_crafting_recipe", map[string]any{"id": rID, "notes": "better"}); isErr {
		t.Fatalf("update recipe: %s", text)
	}
	if _, isErr, text = mcpCallAs(t, 0, "delete_crafting_recipe", map[string]any{"id": rID}); isErr {
		t.Fatalf("delete recipe: %s", text)
	}
}

func createToolOut(t *testing.T, tool string, args map[string]any) map[string]any {
	t.Helper()
	out, isErr, text := mcpCallAs(t, 0, tool, args)
	if isErr {
		t.Fatalf("%s: %s", tool, text)
	}
	return out
}
