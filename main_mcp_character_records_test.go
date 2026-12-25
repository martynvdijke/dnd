package main

import (
	"net/http"
	"strings"
	"testing"

	"villum/db"
)

func mcpCRFixture(t *testing.T) (*testClient, int64, int64) {
	t.Helper()
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	resp := tc.post("/api/characters", map[string]any{
		"name": "CR Hero", "race": "Human", "class": "Fighter", "level": 3,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create character fixture: %d - %s", resp.Code, resp.Body.String())
	}
	var char struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &char)
	if char.ID <= 0 {
		t.Fatalf("character fixture missing id")
	}

	if _, err := db.DB.Exec(`INSERT OR IGNORE INTO users(username, password, display_name, role) VALUES('mcp_cr_other', 'x', 'Other', 'user')`); err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	var otherUID int64
	if err := db.DB.QueryRow(`SELECT id FROM users WHERE username = 'mcp_cr_other'`).Scan(&otherUID); err != nil {
		t.Fatalf("select other user: %v", err)
	}
	res, err := db.DB.Exec(`INSERT INTO characters(user_id, name, race, class) VALUES(?, 'CR Other Hero', 'Elf', 'Wizard')`, otherUID)
	if err != nil {
		t.Fatalf("insert other character: %v", err)
	}
	if err != nil {
		t.Fatalf("insert other character: %v", err)
	}
	otherCharID, _ := res.LastInsertId()

	// Seed content on the other user's character for exclusion checks.
	if _, err := db.DB.Exec(`INSERT INTO journal(character_id, title, entry) VALUES(?, 'CR Other Secret Journal', 'secret')`, otherCharID); err != nil {
		t.Fatalf("insert other journal: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO character_notes(character_id, title, content) VALUES(?, 'CR Other Secret Note', 'secret')`, otherCharID); err != nil {
		t.Fatalf("insert other note: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO character_resources(character_id, name) VALUES(?, 'CR Other Secret Resource')`, otherCharID); err != nil {
		t.Fatalf("insert other resource: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO downtime_activities(character_id, activity_type, name) VALUES(?, 'other', 'CR Other Secret Downtime')`, otherCharID); err != nil {
		t.Fatalf("insert other downtime: %v", err)
	}
	return tc, char.ID, otherCharID
}

func TestMCPCharacterRecordsCreateList(t *testing.T) {
	_, charID, _ := mcpCRFixture(t)

	// ── journal ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_journal_entry", map[string]any{
		"character_id": charID, "title": "First Entry", "entry": "We set off at dawn.", "entry_date": "2026-01-02",
	})
	if isErr {
		t.Fatalf("create_journal_entry error: %s", text)
	}
	journalID := mcpNum(out["id"])
	if journalID <= 0 || out["title"] != "First Entry" || out["entry"] != "We set off at dawn." || out["entry_date"] != "2026-01-02" || mcpNum(out["character_id"]) != charID {
		t.Fatalf("unexpected created journal entry: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_journal", map[string]any{"character_id": charID})
	if isErr {
		t.Fatalf("list_character_journal error: %s", text)
	}
	entries := mcpMapSlice(t, out["journal"])
	found := false
	for _, e := range entries {
		if mcpNum(e["id"]) == journalID && e["title"] == "First Entry" {
			found = true
		}
	}
	if !found || mcpNum(out["count"]) < 1 {
		t.Errorf("list_character_journal missing entry %d: %+v", journalID, entries)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_journal", map[string]any{"character": "CR Hero"})
	if isErr || !strings.Contains(text, "First Entry") {
		t.Errorf("list_character_journal by name: isErr=%v text=%s", isErr, text)
	}

	// ── notes ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_note", map[string]any{
		"character": "CR Hero", "content": "Remember the tavern keeper.",
	})
	if isErr {
		t.Fatalf("create_character_note error: %s", text)
	}
	noteID := mcpNum(out["id"])
	if noteID <= 0 || out["title"] != "Untitled Note" || out["visibility"] != "player" || out["category"] != "general" {
		t.Fatalf("unexpected created note defaults: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_note", map[string]any{
		"character_id": charID, "title": "Lore", "content": "The sunstone is old.", "visibility": "dm", "category": "lore",
	})
	if isErr || out["visibility"] != "dm" || out["category"] != "lore" {
		t.Fatalf("create_character_note custom error/values: isErr=%v text=%s out=%+v", isErr, text, out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_notes", map[string]any{"character_id": charID})
	if isErr {
		t.Fatalf("list_character_notes error: %s", text)
	}
	notes := mcpMapSlice(t, out["notes"])
	seenNote := false
	for _, n := range notes {
		if mcpNum(n["id"]) == noteID && n["content"] == "Remember the tavern keeper." {
			seenNote = true
		}
	}
	if !seenNote || len(notes) != 2 {
		t.Errorf("list_character_notes expected 2 notes incl %d: %+v", noteID, notes)
	}

	// ── resources ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_resource", map[string]any{
		"character_id": charID, "name": "Ki", "current": 2, "max": 5, "short_rest_recovery": 0, "long_rest_recovery": 5, "sort_order": 2,
	})
	if isErr {
		t.Fatalf("create_character_resource error: %s", text)
	}
	resID := mcpNum(out["id"])
	if resID <= 0 || out["name"] != "Ki" || mcpNum(out["current"]) != 2 || mcpNum(out["max"]) != 5 || mcpNum(out["long_rest_recovery"]) != 5 {
		t.Fatalf("unexpected created resource: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_resource", map[string]any{
		"character_id": charID, "name": "Rations",
	})
	if isErr || mcpNum(out["long_rest_recovery"]) != 1 || out["icon"] != "fa-bolt" {
		t.Fatalf("create_character_resource defaults: isErr=%v text=%s out=%+v", isErr, text, out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_resources", map[string]any{"character_id": charID})
	if isErr {
		t.Fatalf("list_character_resources error: %s", text)
	}
	resources := mcpMapSlice(t, out["resources"])
	if len(resources) != 2 || resources[0]["name"] != "Rations" || resources[1]["name"] != "Ki" {
		t.Errorf("list_character_resources order/content: %+v", resources)
	}

	// ── downtime ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_downtime_activity", map[string]any{
		"character_id": charID, "activity_type": "bogus", "name": "Odd Job", "dc": 12, "days_required": 5, "cost_per_day": 2.5,
	})
	if isErr {
		t.Fatalf("create_downtime_activity error: %s", text)
	}
	downtimeID := mcpNum(out["id"])
	if downtimeID <= 0 || out["activity_type"] != "other" || out["status"] != "in-progress" {
		t.Fatalf("unexpected created downtime defaults: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_downtime_activity", map[string]any{
		"character_id": charID, "activity_type": "training", "name": "Sword Drills", "status": "complete",
	})
	if isErr || out["activity_type"] != "training" || out["status"] != "complete" {
		t.Fatalf("create_downtime_activity custom: isErr=%v text=%s out=%+v", isErr, text, out)
	}
	trainingID := mcpNum(out["id"])
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_downtime", map[string]any{"character_id": charID})
	if isErr {
		t.Fatalf("list_character_downtime error: %s", text)
	}
	acts := mcpMapSlice(t, out["downtime_activities"])
	if len(acts) != 2 {
		t.Errorf("list_character_downtime expected 2: %+v", acts)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_downtime", map[string]any{
		"character_id": charID, "activity_type": "training",
	})
	if isErr {
		t.Fatalf("list_character_downtime filter error: %s", text)
	}
	filtered := mcpMapSlice(t, out["downtime_activities"])
	if len(filtered) != 1 || mcpNum(filtered[0]["id"]) != trainingID {
		t.Errorf("list_character_downtime filter expected only %d: %+v", trainingID, filtered)
	}

	// ── create_character ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character", map[string]any{
		"name": "MCP Created Hero", "race": "Dwarf", "class": "Cleric", "level": 5,
		"str": 14, "dex": 10, "con": 16, "int": 8, "wis": 16, "cha": 10, "hp_max": 40,
	})
	if isErr {
		t.Fatalf("create_character error: %s", text)
	}
	createdCharID := mcpNum(out["id"])
	if createdCharID <= 0 || out["name"] != "MCP Created Hero" || out["race"] != "Dwarf" || out["class"] != "Cleric" {
		t.Fatalf("unexpected created character: %+v", out)
	}
	if mcpNum(out["level"]) != 5 || mcpNum(out["proficiency_bonus"]) != 3 || mcpNum(out["ac"]) != 10 || mcpNum(out["speed"]) != 30 || mcpNum(out["hp_max"]) != 40 {
		t.Errorf("create_character defaults/fields unexpected: %+v", out)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{"id": createdCharID})
	if isErr {
		t.Fatalf("get_character created error: %s", text)
	}
	charMap, _ := out["character"].(map[string]any)
	if charMap["name"] != "MCP Created Hero" || mcpNum(charMap["level"]) != 5 {
		t.Errorf("get_character created mismatch: %+v", out)
	}
}

func TestMCPCharacterRecordsValidation(t *testing.T) {
	_, charID, _ := mcpCRFixture(t)

	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"create_journal_entry", map[string]any{"title": "No Char"}, "provide either character_id or character"},
		{"list_character_journal", map[string]any{"character_id": 99999999}, "not found"},
		{"create_character_note", map[string]any{"character_id": charID, "visibility": "bogus"}, "visibility must be"},
		{"create_character_resource", map[string]any{"character_id": charID}, "name is required"},
		{"create_downtime_activity", map[string]any{"character_id": charID}, "name is required"},
		{"create_downtime_activity", map[string]any{"character_id": charID, "name": "Bad Status", "status": "bogus"}, "status must be"},
		{"list_character_downtime", map[string]any{"character_id": charID, "status": "bogus"}, "status must be"},
		{"create_character", map[string]any{"name": "   "}, "name is required"},
		{"create_character", map[string]any{"name": "Bad Scores", "str": 99}, "ability scores must be between 0 and 30"},
		{"create_character", map[string]any{"name": "Bad Type", "character_type": "monster"}, "character_type must be"},
	}
	for _, c := range cases {
		_, isErr, text := mcpCallTool(t, mcpTestToken, c.tool, c.args)
		if !isErr || !strings.Contains(text, c.want) {
			t.Errorf("%s %+v: expected isErr with %q, got isErr=%v text=%q", c.tool, c.args, c.want, isErr, text)
		}
	}
}

func TestMCPCharacterRecordsScoping(t *testing.T) {
	_, charID, otherCharID := mcpCRFixture(t)

	// Creating against another user's character must fail as not found.
	creates := []struct {
		tool string
		args map[string]any
	}{
		{"create_journal_entry", map[string]any{"character_id": otherCharID, "title": "Sneak"}},
		{"create_character_note", map[string]any{"character_id": otherCharID, "title": "Sneak"}},
		{"create_character_resource", map[string]any{"character_id": otherCharID, "name": "Sneak"}},
		{"create_downtime_activity", map[string]any{"character_id": otherCharID, "name": "Sneak"}},
	}
	for _, c := range creates {
		_, isErr, text := mcpCallTool(t, mcpTestToken, c.tool, c.args)
		if !isErr || !strings.Contains(text, "not found") {
			t.Errorf("%s other-user character: expected not found, got isErr=%v text=%q", c.tool, isErr, text)
		}
	}

	// Listing another user's character by id or name must fail as not found.
	lists := []struct {
		tool string
		args map[string]any
	}{
		{"list_character_journal", map[string]any{"character_id": otherCharID}},
		{"list_character_notes", map[string]any{"character_id": otherCharID}},
		{"list_character_resources", map[string]any{"character_id": otherCharID}},
		{"list_character_downtime", map[string]any{"character_id": otherCharID}},
	}
	for _, c := range lists {
		_, isErr, text := mcpCallTool(t, mcpTestToken, c.tool, c.args)
		if !isErr || !strings.Contains(text, "not found") {
			t.Errorf("%s other-user character: expected not found, got isErr=%v text=%q", c.tool, isErr, text)
		}
	}

	// Unscoped lists must exclude the other user's seeded rows.
	checkExcluded := map[string]struct {
		key  string
		term string
	}{
		"list_character_journal":   {"journal", "CR Other Secret Journal"},
		"list_character_notes":     {"notes", "CR Other Secret Note"},
		"list_character_resources": {"resources", "CR Other Secret Resource"},
		"list_character_downtime":  {"downtime_activities", "CR Other Secret Downtime"},
	}
	for tool, c := range checkExcluded {
		_, isErr, text := mcpCallTool(t, mcpTestToken, tool, map[string]any{})
		if isErr {
			t.Errorf("%s unscoped list error: %s", tool, text)
			continue
		}
		if strings.Contains(text, c.term) {
			t.Errorf("%s leaked other user's row %q", tool, c.term)
		}
	}

	// create_character must always belong to the primary user; other user's
	// character stays unreachable through get_character.
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_character", map[string]any{"name": "MCP Owned Hero"})
	if isErr {
		t.Fatalf("create_character error: %s", text)
	}
	ownedID := mcpNum(out["id"])
	if ownedID <= 0 {
		t.Fatalf("create_character missing id: %+v", out)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{"id": ownedID}); isErr {
		t.Errorf("get_character owned failed: %s", text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{"id": otherCharID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("get_character other-user character: expected not found, got isErr=%v text=%q", isErr, text)
	}

	// Primary user's character content remains scoped to that character.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_character_note", map[string]any{"character_id": charID, "title": "Mine"})
	if isErr {
		t.Fatalf("create_character_note error: %s", text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_character_notes", map[string]any{"character_id": charID})
	if isErr || !strings.Contains(text, "Mine") {
		t.Errorf("list_character_notes own content: isErr=%v text=%s", isErr, text)
	}
	if strings.Contains(text, "CR Other Secret Note") {
		t.Errorf("list_character_notes for own character leaked other user's note")
	}
}
