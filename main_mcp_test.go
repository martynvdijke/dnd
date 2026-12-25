package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"villum/db"
)

const mcpTestToken = "mcp-test-secret-token"

func mcpRequest(t *testing.T, method, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	testRouter.ServeHTTP(rec, req)
	return rec
}

func mcpPostRaw(t *testing.T, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	return mcpRequest(t, http.MethodPost, token, body)
}

func mcpPostJSON(t *testing.T, token string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal MCP payload: %v", err)
	}
	return mcpPostRaw(t, token, string(b))
}

type mcpEnvelope struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func mcpDecodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) mcpEnvelope {
	t.Helper()
	var env mcpEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("invalid JSON-RPC envelope (%q): %v", rec.Body.String(), err)
	}
	return env
}

func mcpRPCCall(t *testing.T, token string, payload any) (*httptest.ResponseRecorder, mcpEnvelope) {
	t.Helper()
	rec := mcpPostJSON(t, token, payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d: %s", rec.Code, rec.Body.String())
	}
	return rec, mcpDecodeEnvelope(t, rec)
}

func mcpCallTool(t *testing.T, token, name string, args any) (map[string]any, bool, string) {
	t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	_, env := mcpRPCCall(t, token, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": args},
	})
	if env.Error != nil {
		t.Fatalf("tool %s: unexpected RPC error %+v", name, env.Error)
	}
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StructuredContent map[string]any `json:"structuredContent"`
		IsError           bool           `json:"isError"`
	}
	if err := json.Unmarshal(env.Result, &result); err != nil {
		t.Fatalf("tool %s: invalid result: %v", name, err)
	}
	text := ""
	if len(result.Content) > 0 {
		text = result.Content[0].Text
	}
	return result.StructuredContent, result.IsError, text
}

func mcpMapSlice(t *testing.T, v any) []map[string]any {
	t.Helper()
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("expected array, got %T", v)
	}
	out := make([]map[string]any, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("expected object item, got %T", item)
		}
		out = append(out, m)
	}
	return out
}

func mcpNum(v any) int64 {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return -1
}

func TestMCPAuthAndTransport(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_USER_ID", "")

	ping := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}

	// MCP_TOKEN unset closes the endpoint even when a bearer is presented.
	t.Setenv("MCP_TOKEN", "")
	rec := mcpPostJSON(t, mcpTestToken, ping)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unset MCP_TOKEN: expected 401, got %d: %s", rec.Code, rec.Body.String())
	}
	env := mcpDecodeEnvelope(t, rec)
	if env.Error == nil || env.Error.Code != -32001 || env.Error.Message != "unauthorized" {
		t.Errorf("unset MCP_TOKEN: expected -32001 unauthorized, got %+v", env.Error)
	}
	if string(env.ID) != "null" {
		t.Errorf("unset MCP_TOKEN: expected null id, got %s", env.ID)
	}
	if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("unset MCP_TOKEN: expected WWW-Authenticate Bearer, got %q", got)
	}

	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")

	// Missing Authorization header.
	rec = mcpPostJSON(t, "", ping)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: expected 401, got %d", rec.Code)
	}
	if env = mcpDecodeEnvelope(t, rec); env.Error == nil || env.Error.Code != -32001 {
		t.Errorf("missing token: expected -32001, got %+v", env.Error)
	}
	if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("missing token: expected WWW-Authenticate Bearer, got %q", got)
	}

	// Wrong token.
	rec = mcpPostJSON(t, "wrong-token", ping)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token: expected 401, got %d", rec.Code)
	}
	if env = mcpDecodeEnvelope(t, rec); env.Error == nil || env.Error.Code != -32001 {
		t.Errorf("wrong token: expected -32001, got %+v", env.Error)
	}

	// Non-POST returns 405 with Allow: POST.
	for _, method := range []string{http.MethodGet, http.MethodDelete, http.MethodPut} {
		rec = mcpRequest(t, method, mcpTestToken, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: expected 405, got %d", method, rec.Code)
		}
		if got := rec.Header().Get("Allow"); got != "POST" {
			t.Errorf("%s: expected Allow: POST, got %q", method, got)
		}
	}

	// Batch requests are rejected.
	rec = mcpPostRaw(t, mcpTestToken, `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("batch: expected 400, got %d", rec.Code)
	}
	if env = mcpDecodeEnvelope(t, rec); env.Error == nil || env.Error.Code != -32600 {
		t.Errorf("batch: expected -32600, got %+v", env.Error)
	}

	// Malformed JSON.
	rec = mcpPostRaw(t, mcpTestToken, `{not-json`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("malformed JSON: expected 400, got %d", rec.Code)
	}
	if env = mcpDecodeEnvelope(t, rec); env.Error == nil || env.Error.Code != -32700 {
		t.Errorf("malformed JSON: expected -32700, got %+v", env.Error)
	}

	// Invalid JSON-RPC version and empty method.
	rec = mcpPostRaw(t, mcpTestToken, `{"jsonrpc":"1.0","id":1,"method":"ping"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("invalid version: expected 400, got %d", rec.Code)
	}
	if env = mcpDecodeEnvelope(t, rec); env.Error == nil || env.Error.Code != -32600 {
		t.Errorf("invalid version: expected -32600, got %+v", env.Error)
	}
	rec = mcpPostRaw(t, mcpTestToken, `{"jsonrpc":"2.0","id":1}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("empty method: expected 400, got %d", rec.Code)
	}
	if env = mcpDecodeEnvelope(t, rec); env.Error == nil || env.Error.Code != -32600 {
		t.Errorf("empty method: expected -32600, got %+v", env.Error)
	}

	// Unknown method.
	rec, env = mcpRPCCall(t, mcpTestToken, map[string]any{"jsonrpc": "2.0", "id": 4, "method": "does/not/exist"})
	if env.Error == nil || env.Error.Code != -32601 {
		t.Errorf("unknown method: expected -32601, got %+v", env.Error)
	}
}

func TestMCPLifecycle(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	// initialize negotiates a supported protocol version.
	rec, env := mcpRPCCall(t, mcpTestToken, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test", "version": "1.0"},
		},
	})
	if env.Error != nil {
		t.Fatalf("initialize RPC error: %+v", env.Error)
	}
	if got := rec.Header().Get("MCP-Protocol-Version"); got != "2025-03-26" {
		t.Errorf("MCP-Protocol-Version header = %q, want 2025-03-26", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control header = %q, want no-store", got)
	}
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
		Capabilities    struct {
			Tools map[string]any `json:"tools"`
		} `json:"capabilities"`
		ServerInfo struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
		Instructions string `json:"instructions"`
	}
	if err := json.Unmarshal(env.Result, &init); err != nil {
		t.Fatalf("decode initialize result: %v", err)
	}
	if init.ProtocolVersion != "2025-03-26" {
		t.Errorf("negotiated protocol = %q, want 2025-03-26", init.ProtocolVersion)
	}
	if init.ServerInfo.Name != "dnd-mcp" || init.ServerInfo.Version != "1.0.0" {
		t.Errorf("serverInfo = %+v, want dnd-mcp 1.0.0", init.ServerInfo)
	}
	if init.Capabilities.Tools == nil {
		t.Error("expected tools capability")
	}
	if lc, ok := init.Capabilities.Tools["listChanged"]; !ok || lc != false {
		t.Errorf("capabilities.tools.listChanged = %v, want false", lc)
	}
	if init.Instructions == "" {
		t.Error("expected non-empty instructions")
	}

	// Unknown protocol version falls back to the latest supported revision.
	_, env = mcpRPCCall(t, mcpTestToken, map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "initialize",
		"params": map[string]any{"protocolVersion": "1999-01-01"},
	})
	var fallback struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if err := json.Unmarshal(env.Result, &fallback); err != nil {
		t.Fatalf("decode fallback initialize: %v", err)
	}
	if fallback.ProtocolVersion != "2025-11-25" {
		t.Errorf("fallback protocol = %q, want 2025-11-25", fallback.ProtocolVersion)
	}

	// Notifications have no id and receive 202 with an empty body.
	rec = mcpPostRaw(t, mcpTestToken, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if rec.Code != http.StatusAccepted {
		t.Errorf("notification: expected 202, got %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("notification: expected empty body, got %q", rec.Body.String())
	}

	// ping.
	_, env = mcpRPCCall(t, mcpTestToken, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "ping"})
	if env.Error != nil {
		t.Fatalf("ping RPC error: %+v", env.Error)
	}
	if strings.TrimSpace(string(env.Result)) != "{}" {
		t.Errorf("ping result = %s, want {}", env.Result)
	}

	// tools/list advertises the read and write tool surface.
	_, env = mcpRPCCall(t, mcpTestToken, map[string]any{"jsonrpc": "2.0", "id": 4, "method": "tools/list"})
	if env.Error != nil {
		t.Fatalf("tools/list RPC error: %+v", env.Error)
	}
	var list struct {
		Tools []struct {
			Name        string         `json:"name"`
			Description string         `json:"description"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(env.Result, &list); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	names := map[string]bool{}
	for _, tool := range list.Tools {
		if names[tool.Name] {
			t.Errorf("tools/list has duplicate tool name %s", tool.Name)
		}
		names[tool.Name] = true
		if tool.Description == "" {
			t.Errorf("tool %s has empty description", tool.Name)
		}
		if tool.InputSchema["type"] != "object" {
			t.Errorf("tool %s schema type = %v, want object", tool.Name, tool.InputSchema["type"])
		}
	}
	for _, want := range []string{
		"list_characters", "get_character", "list_campaigns", "get_campaign",
		"list_oneshot_adventures", "list_encounters", "list_combat_encounters",
		"search_compendium", "list_campaign_quests", "create_campaign_quest",
		"list_campaign_locations", "create_campaign_location",
		"create_campaign", "list_session_plans", "create_session_plan",
		"list_party_items", "create_party_item", "list_timeline_events", "create_timeline_event",
		"list_campaign_maps", "create_campaign_map", "list_map_pins", "create_map_pin",
		"list_campaign_notes", "create_campaign_note", "list_wiki_pages", "create_wiki_page",
		"list_campaign_todos", "create_campaign_todo", "update_campaign_todo", "delete_campaign_todo",
		"list_campaign_npcs", "create_campaign_npc", "list_campaign_knowledge", "create_campaign_knowledge",
		"list_campaign_recaps", "create_campaign_recap",
		"list_character_inventory", "create_inventory_item", "list_character_spells", "create_character_spell",
		"list_character_features", "create_character_feature", "list_character_quests", "create_character_quest",
		"list_character_sessions", "create_character_session",
		"list_character_journal", "create_journal_entry", "list_character_notes", "create_character_note",
		"list_character_resources", "create_character_resource", "list_character_downtime", "create_downtime_activity",
		"create_character", "list_locations", "create_location", "list_npcs", "create_npc",
		"create_encounter", "add_encounter_monster", "create_oneshot_adventure", "create_combat_entry",
		"list_shops", "create_shop", "create_shop_item", "list_conditions", "create_condition",
		"list_feats", "create_feat", "list_companions", "create_companion",
		"list_crafting_recipes", "create_crafting_recipe", "list_combat_log", "create_combat_log_entry",
	} {
		if !names[want] {
			t.Errorf("tools/list missing %s", want)
		}
	}

	// Unknown tool is an invalid-params RPC error.
	_, env = mcpRPCCall(t, mcpTestToken, map[string]any{
		"jsonrpc": "2.0", "id": 5, "method": "tools/call",
		"params": map[string]any{"name": "nope"},
	})
	if env.Error == nil || env.Error.Code != -32602 {
		t.Errorf("unknown tool: expected -32602, got %+v", env.Error)
	}

	// Missing tool name is an invalid-params RPC error.
	_, env = mcpRPCCall(t, mcpTestToken, map[string]any{
		"jsonrpc": "2.0", "id": 6, "method": "tools/call",
		"params": map[string]any{},
	})
	if env.Error == nil || env.Error.Code != -32602 {
		t.Errorf("missing tool name: expected -32602, got %+v", env.Error)
	}

	// Bad tool arguments are returned as an MCP tool error, not an RPC error.
	rec = mcpPostRaw(t, mcpTestToken, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"list_characters","arguments":"bad"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("invalid arguments: expected HTTP 200, got %d", rec.Code)
	}
	env = mcpDecodeEnvelope(t, rec)
	if env.Error != nil {
		t.Fatalf("invalid arguments should be a tool error, got RPC error %+v", env.Error)
	}
	var toolErr struct {
		IsError bool `json:"isError"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(env.Result, &toolErr); err != nil {
		t.Fatalf("decode tool error: %v", err)
	}
	if !toolErr.IsError || len(toolErr.Content) == 0 || !strings.Contains(toolErr.Content[0].Text, "invalid tool arguments") {
		t.Errorf("expected tool error for invalid arguments, got %+v", toolErr)
	}
}

func TestMCPToolsAndScoping(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	// ── Fixture data created through the existing HTTP API (as the admin/DM) ──
	resp := tc.post("/api/characters", map[string]any{
		"name": "MCP Test Hero", "race": "Elf", "class": "Wizard", "level": 3,
		"str": 8, "dex": 14, "con": 12, "int": 16, "wis": 10, "cha": 11,
		"hp_max": 20, "hp_current": 18, "ac": 13,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create character: %d - %s", resp.Code, resp.Body.String())
	}
	var char struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &char)

	resp = tc.post("/api/campaigns", map[string]any{
		"name": "MCP Test Campaign", "party_name": "MCP Test Party", "description": "a test campaign",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign: %d - %s", resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)

	resp = tc.post("/api/campaigns/"+strconv.FormatInt(camp.ID, 10)+"/characters", map[string]any{
		"character_id": char.ID,
	})
	if resp.Code >= 300 {
		t.Fatalf("attach character to campaign: %d - %s", resp.Code, resp.Body.String())
	}

	resp = tc.post("/api/oneshot-adventures", map[string]any{
		"title": "MCP Test OneShot", "premise": "A test premise", "hook": "A test hook",
		"template": "custom", "difficulty": "easy", "campaign_id": camp.ID,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create one-shot: %d - %s", resp.Code, resp.Body.String())
	}
	var oneshot struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &oneshot)

	resp = tc.post("/api/encounters", map[string]any{
		"name": "MCP Test Encounter", "description": "a test encounter", "environment": "cave",
		"difficulty": "hard", "xp_budget": 500, "total_xp": 450, "campaign_id": camp.ID,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create encounter: %d - %s", resp.Code, resp.Body.String())
	}
	var encounter struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &encounter)

	resp = tc.post("/api/combat", map[string]any{
		"name": "MCP Test Goblin", "type": "monster", "hp_max": 7, "hp_current": 7,
		"ac": 15, "initiative_roll": 12, "campaign_id": camp.ID,
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create combat entry: %d - %s", resp.Code, resp.Body.String())
	}
	var goblin struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &goblin)

	// A compendium spell to search for.
	if _, err := db.DB.Exec(`INSERT INTO compendium_spells(name, level, school, description) VALUES('MCP Test Acid Splash', 1, 'Evocation', 'test spell')`); err != nil {
		t.Fatalf("insert compendium spell: %v", err)
	}

	// Another user with a private character, to prove cross-user scoping.
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES('mcp_scope_other', 'x', 'Other', 'user')`)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO characters(user_id, name, race, class, level) VALUES(?, 'MCP Secret Other Hero', 'Human', 'Rogue', 2)`, otherUID)
	if err != nil {
		t.Fatalf("insert other character: %v", err)
	}
	otherCharID, _ := res.LastInsertId()

	// ── list_characters ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "list_characters", map[string]any{"q": "MCP Test Hero"})
	if isErr {
		t.Fatalf("list_characters error: %s", text)
	}
	chars := mcpMapSlice(t, out["characters"])
	var hero map[string]any
	for _, ch := range chars {
		if mcpNum(ch["id"]) == char.ID {
			hero = ch
		}
		if ch["name"] == "MCP Secret Other Hero" {
			t.Errorf("scope leak: other user's character listed")
		}
	}
	if hero == nil {
		t.Fatalf("list_characters did not include character %d: %+v", char.ID, chars)
	}
	if hero["race"] != "Elf" || hero["class"] != "Wizard" || mcpNum(hero["level"]) != 3 {
		t.Errorf("unexpected character summary: %+v", hero)
	}
	campRefs := mcpMapSlice(t, hero["campaigns"])
	foundCamp := false
	for _, ref := range campRefs {
		if mcpNum(ref["id"]) == camp.ID && ref["name"] == "MCP Test Campaign" {
			foundCamp = true
		}
	}
	if !foundCamp {
		t.Errorf("character campaigns missing campaign %d: %+v", camp.ID, campRefs)
	}

	// ── get_character (by id and by name) ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{"id": char.ID})
	if isErr {
		t.Fatalf("get_character error: %s", text)
	}
	chDetail := out["character"].(map[string]any)
	if chDetail["name"] != "MCP Test Hero" {
		t.Errorf("get_character name = %v", chDetail["name"])
	}
	if mcpNum(out["str"]) != 8 || mcpNum(out["int"]) != 16 || mcpNum(chDetail["hp_max"]) != 20 {
		t.Errorf("get_character ability/hp fields wrong: %+v", out)
	}
	if got := mcpMapSlice(t, out["inventory"]); len(got) != 0 {
		t.Errorf("expected empty inventory, got %+v", got)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{"name": "MCP Test Hero"})
	if isErr {
		t.Fatalf("get_character by name error: %s", text)
	}
	if out["character"].(map[string]any)["name"] != "MCP Test Hero" {
		t.Errorf("get_character by name returned %+v", out["character"])
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{}); !isErr || !strings.Contains(text, "provide either") {
		t.Errorf("get_character missing identifier: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "get_character", map[string]any{"id": otherCharID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("get_character cross-user lookup should fail as not found, isErr=%v text=%q", isErr, text)
	}

	// ── list_campaigns / get_campaign ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaigns", map[string]any{"q": "MCP Test Campaign"})
	if isErr {
		t.Fatalf("list_campaigns error: %s", text)
	}
	camps := mcpMapSlice(t, out["campaigns"])
	var foundC map[string]any
	for _, c := range camps {
		if mcpNum(c["id"]) == camp.ID {
			foundC = c
		}
	}
	if foundC == nil {
		t.Fatalf("list_campaigns missing campaign %d: %+v", camp.ID, camps)
	}
	if foundC["my_role"] != "dm" || mcpNum(foundC["character_count"]) != 1 || mcpNum(foundC["member_count"]) < 1 {
		t.Errorf("unexpected campaign summary: %+v", foundC)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "get_campaign", map[string]any{"id": camp.ID})
	if isErr {
		t.Fatalf("get_campaign error: %s", text)
	}
	gd := out["campaign"].(map[string]any)
	if gd["name"] != "MCP Test Campaign" || gd["party_name"] != "MCP Test Party" {
		t.Errorf("unexpected campaign detail: %+v", gd)
	}
	members := mcpMapSlice(t, out["members"])
	sawAdmin := false
	for _, m := range members {
		if m["username"] == adminUser {
			sawAdmin = true
		}
		if _, hasPw := m["password"]; hasPw {
			t.Errorf("campaign member leaked password field")
		}
	}
	if !sawAdmin {
		t.Errorf("get_campaign members missing admin: %+v", members)
	}
	campChars := mcpMapSlice(t, out["characters"])
	foundHero := false
	for _, c := range campChars {
		if mcpNum(c["id"]) == char.ID {
			foundHero = true
		}
	}
	if !foundHero {
		t.Errorf("get_campaign characters missing hero: %+v", campChars)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "get_campaign", map[string]any{"id": 99999999}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("get_campaign missing id: isErr=%v text=%q", isErr, text)
	}

	// ── list_oneshot_adventures ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_oneshot_adventures", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_oneshot_adventures error: %s", text)
	}
	advs := mcpMapSlice(t, out["adventures"])
	foundAdv := false
	for _, a := range advs {
		if mcpNum(a["id"]) == oneshot.ID {
			foundAdv = true
			if a["title"] != "MCP Test OneShot" {
				t.Errorf("unexpected one-shot title: %v", a["title"])
			}
		}
	}
	if !foundAdv {
		t.Errorf("list_oneshot_adventures missing %d: %+v", oneshot.ID, advs)
	}

	// ── list_encounters ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_encounters", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_encounters error: %s", text)
	}
	encs := mcpMapSlice(t, out["encounters"])
	foundEnc := false
	for _, e := range encs {
		if mcpNum(e["id"]) == encounter.ID {
			foundEnc = true
			if e["name"] != "MCP Test Encounter" || e["difficulty"] != "hard" {
				t.Errorf("unexpected encounter: %+v", e)
			}
		}
	}
	if !foundEnc {
		t.Errorf("list_encounters missing %d: %+v", encounter.ID, encs)
	}

	// ── list_combat_encounters ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_combat_encounters", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_combat_encounters error: %s", text)
	}
	entries := mcpMapSlice(t, out["combat_entries"])
	foundGoblin := false
	for _, e := range entries {
		if mcpNum(e["id"]) == goblin.ID {
			foundGoblin = true
			if e["name"] != "MCP Test Goblin" || e["is_active"] != true {
				t.Errorf("unexpected combat entry: %+v", e)
			}
		}
	}
	if !foundGoblin {
		t.Errorf("list_combat_encounters missing %d: %+v", goblin.ID, entries)
	}

	// ── search_compendium ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "search_compendium", map[string]any{"q": "MCP Test Acid", "type": "spell"})
	if isErr {
		t.Fatalf("search_compendium error: %s", text)
	}
	results := mcpMapSlice(t, out["results"])
	foundSpell := false
	for _, r := range results {
		if r["name"] == "MCP Test Acid Splash" {
			foundSpell = true
		}
	}
	if !foundSpell {
		t.Errorf("search_compendium did not find test spell: %+v", results)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "search_compendium", map[string]any{}); !isErr || !strings.Contains(text, "q is required") {
		t.Errorf("search_compendium missing q: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "search_compendium", map[string]any{"q": "acid", "type": "bogus"}); !isErr || !strings.Contains(text, "type must be one of") {
		t.Errorf("search_compendium bad type: isErr=%v text=%q", isErr, text)
	}

	// ── Primary user override via MCP_USER_ID ──
	t.Setenv("MCP_USER_ID", strconv.FormatInt(otherUID, 10))
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_characters", map[string]any{"q": "MCP Secret Other Hero"})
	if isErr {
		t.Fatalf("list_characters as other user error: %s", text)
	}
	otherChars := mcpMapSlice(t, out["characters"])
	foundOther := false
	for _, ch := range otherChars {
		if mcpNum(ch["id"]) == otherCharID {
			foundOther = true
		}
		if mcpNum(ch["id"]) == char.ID {
			t.Errorf("MCP_USER_ID override leaked admin's character")
		}
	}
	if !foundOther {
		t.Errorf("MCP_USER_ID override did not scope to other user: %+v", otherChars)
	}

	// Invalid MCP_USER_ID is a tool error, not a crash.
	t.Setenv("MCP_USER_ID", "not-a-number")
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_characters", map[string]any{}); !isErr || !strings.Contains(text, "MCP_USER_ID") {
		t.Errorf("invalid MCP_USER_ID: isErr=%v text=%q", isErr, text)
	}
}

func TestMCPWriteTools(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	resp := tc.post("/api/campaigns", map[string]any{
		"name": "MCP Write Campaign", "party_name": "MCP Write Party", "description": "write test campaign",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign: %d - %s", resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)

	// Another user with a private campaign, to prove cross-user scoping.
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES('mcp_write_other', 'x', 'Other', 'user')`)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaigns(name, user_id) VALUES('MCP Other Campaign', ?)`, otherUID)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()

	// Seed owned NPC/location rows referenced by linked ids.
	seedNPC, err := db.DB.Exec(`INSERT INTO npcs(user_id, name) SELECT id, 'Linked NPC' FROM users WHERE username = 'admin'`)
	if err != nil {
		t.Fatalf("seed linked npc: %v", err)
	}
	seedNPCID, _ := seedNPC.LastInsertId()
	seedLocA, err := db.DB.Exec(`INSERT INTO locations(user_id, name) SELECT id, 'Linked Loc A' FROM users WHERE username = 'admin'`)
	if err != nil {
		t.Fatalf("seed linked loc A: %v", err)
	}
	seedLocAID, _ := seedLocA.LastInsertId()
	seedLocB, err := db.DB.Exec(`INSERT INTO locations(user_id, name) SELECT id, 'Linked Loc B' FROM users WHERE username = 'admin'`)
	if err != nil {
		t.Fatalf("seed linked loc B: %v", err)
	}
	seedLocBID, _ := seedLocB.LastInsertId()

	// ── create_campaign_quest (defaults, objectives, linked ids) ──
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign_id":         camp.ID,
		"name":                "Find the Sunstone",
		"description":         "Retrieve the stolen relic",
		"objectives":          []any{map[string]any{"text": "Search the ruins", "done": false}, map[string]any{"text": "Talk to the sage", "done": true}},
		"rewards":             "100 gold",
		"due_date":            "2026-12-31",
		"linked_npc_ids":      []any{seedNPCID},
		"linked_location_ids": []any{seedLocAID, seedLocBID},
	})
	if isErr {
		t.Fatalf("create_campaign_quest error: %s", text)
	}
	questID := mcpNum(out["id"])
	if questID <= 0 {
		t.Fatalf("create_campaign_quest missing id: %+v", out)
	}
	if out["status"] != "open" {
		t.Errorf("create_campaign_quest default status = %v, want open", out["status"])
	}
	if out["campaign_id"] != nil && mcpNum(out["campaign_id"]) != camp.ID {
		t.Errorf("create_campaign_quest campaign_id = %v, want %d", out["campaign_id"], camp.ID)
	}
	if out["campaign_name"] != "MCP Write Campaign" {
		t.Errorf("create_campaign_quest campaign_name = %v", out["campaign_name"])
	}
	objectives, ok := out["objectives"].([]any)
	if !ok || len(objectives) != 2 {
		t.Fatalf("create_campaign_quest objectives = %+v, want 2 decoded items", out["objectives"])
	}
	firstObj, _ := objectives[0].(map[string]any)
	if firstObj["text"] != "Search the ruins" || firstObj["done"] != false {
		t.Errorf("create_campaign_quest objective[0] = %+v", firstObj)
	}
	secondObj, _ := objectives[1].(map[string]any)
	if secondObj["text"] != "Talk to the sage" || secondObj["done"] != true {
		t.Errorf("create_campaign_quest objective[1] = %+v", secondObj)
	}
	npcIDs, ok := out["linked_npc_ids"].([]any)
	if !ok || len(npcIDs) != 1 || mcpNum(npcIDs[0]) != seedNPCID {
		t.Errorf("create_campaign_quest linked_npc_ids = %+v", out["linked_npc_ids"])
	}
	locIDs, ok := out["linked_location_ids"].([]any)
	if !ok || len(locIDs) != 2 || mcpNum(locIDs[0]) != seedLocAID || mcpNum(locIDs[1]) != seedLocBID {
		t.Errorf("create_campaign_quest linked_location_ids = %+v", out["linked_location_ids"])
	}
	if out["due_date"] != "2026-12-31" {
		t.Errorf("create_campaign_quest due_date = %v", out["due_date"])
	}

	// ── list_campaign_quests (by campaign_id, campaign name, status filter) ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_quests", map[string]any{"campaign_id": camp.ID})
	if isErr {
		t.Fatalf("list_campaign_quests error: %s", text)
	}
	quests := mcpMapSlice(t, out["quests"])
	foundQuest := false
	for _, q := range quests {
		if mcpNum(q["id"]) == questID {
			foundQuest = true
			if q["name"] != "Find the Sunstone" || q["status"] != "open" {
				t.Errorf("unexpected quest summary: %+v", q)
			}
		}
	}
	if !foundQuest {
		t.Errorf("list_campaign_quests missing quest %d: %+v", questID, quests)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign": "MCP Write Campaign",
		"name":     "Second Quest",
		"status":   "in_progress",
	})
	if isErr {
		t.Fatalf("create_campaign_quest by name error: %s", text)
	}
	secondQuestID := mcpNum(out["id"])
	if out["status"] != "in_progress" {
		t.Errorf("create_campaign_quest status = %v, want in_progress", out["status"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_quests", map[string]any{"campaign": "MCP Write Campaign", "status": "in_progress"})
	if isErr {
		t.Fatalf("list_campaign_quests status filter error: %s", text)
	}
	filtered := mcpMapSlice(t, out["quests"])
	if len(filtered) != 1 || mcpNum(filtered[0]["id"]) != secondQuestID {
		t.Errorf("list_campaign_quests status filter = %+v, want only quest %d", filtered, secondQuestID)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_quests", map[string]any{})
	if isErr {
		t.Fatalf("list_campaign_quests all campaigns error: %s", text)
	}
	allQuests := mcpMapSlice(t, out["quests"])
	foundAcross := false
	for _, q := range allQuests {
		if mcpNum(q["id"]) == questID {
			foundAcross = true
		}
	}
	if !foundAcross {
		t.Errorf("list_campaign_quests all campaigns missing quest %d: %+v", questID, allQuests)
	}

	// Validation and scoping errors.
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign_id": camp.ID, "name": "Bad Status", "status": "bogus",
	}); !isErr || !strings.Contains(text, "status must be") {
		t.Errorf("create_campaign_quest invalid status: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign_id": camp.ID, "name": "   ",
	}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_campaign_quest missing name: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign_id": camp.ID, "name": "Bad Objectives", "objectives": `[{"done":true}]`,
	}); !isErr || !strings.Contains(text, "objectives must be") {
		t.Errorf("create_campaign_quest bad objectives: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{"name": "No Campaign"}); !isErr || !strings.Contains(text, "provide either campaign_id or campaign") {
		t.Errorf("create_campaign_quest missing campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign_id": 99999999, "name": "Unknown Campaign Quest",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_quest unknown campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_quest", map[string]any{
		"campaign_id": otherCampID, "name": "Cross-user Quest",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_quest other-user campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_quests", map[string]any{
		"campaign_id": otherCampID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_quests other-user campaign: isErr=%v text=%q", isErr, text)
	}

	// ── create_campaign_location by name creates location + state ──
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id": camp.ID,
		"name":        "MCP Test Tavern",
		"type":        "building",
		"description": "A cosy tavern",
		"latitude":    12.5,
		"longitude":   -3.25,
	})
	if isErr {
		t.Fatalf("create_campaign_location error: %s", text)
	}
	tavernStateID := mcpNum(out["id"])
	tavernLocationID := mcpNum(out["location_id"])
	if tavernStateID <= 0 || tavernLocationID <= 0 {
		t.Fatalf("create_campaign_location missing ids: %+v", out)
	}
	if out["relationship"] != "visited" {
		t.Errorf("create_campaign_location default relationship = %v, want visited", out["relationship"])
	}
	if out["location_name"] != "MCP Test Tavern" || out["location_type"] != "building" || out["description"] != "A cosy tavern" {
		t.Errorf("unexpected created location details: %+v", out)
	}
	if out["campaign_name"] != "MCP Write Campaign" {
		t.Errorf("create_campaign_location campaign_name = %v", out["campaign_name"])
	}
	if out["latitude"] != 12.5 || out["longitude"] != -3.25 {
		t.Errorf("create_campaign_location coordinates = %v,%v", out["latitude"], out["longitude"])
	}

	// Repeat by the same name reuses the existing location and state row.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id":  camp.ID,
		"name":         "MCP Test Tavern",
		"relationship": "visited",
		"notes":        "Back again",
	})
	if isErr {
		t.Fatalf("create_campaign_location repeat error: %s", text)
	}
	if mcpNum(out["location_id"]) != tavernLocationID {
		t.Errorf("create_campaign_location reused location_id = %v, want %d", out["location_id"], tavernLocationID)
	}
	if mcpNum(out["id"]) != tavernStateID {
		t.Errorf("create_campaign_location reused state id = %v, want %d", out["id"], tavernStateID)
	}
	if out["notes"] != "Back again" {
		t.Errorf("create_campaign_location notes = %v", out["notes"])
	}

	// A second location marked current, then the tavern marked current demotes it.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id":  camp.ID,
		"name":         "MCP Test Castle",
		"relationship": "current",
	})
	if isErr {
		t.Fatalf("create_campaign_location castle error: %s", text)
	}
	castleStateID := mcpNum(out["id"])
	castleLocationID := mcpNum(out["location_id"])
	if out["relationship"] != "current" {
		t.Errorf("create_campaign_location castle relationship = %v, want current", out["relationship"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_locations", map[string]any{
		"campaign_id":  camp.ID,
		"relationship": "current",
	})
	if isErr {
		t.Fatalf("list_campaign_locations relationship filter error: %s", text)
	}
	current := mcpMapSlice(t, out["locations"])
	if len(current) != 1 || mcpNum(current[0]["id"]) != castleStateID {
		t.Errorf("list_campaign_locations current = %+v, want only castle %d", current, castleStateID)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id":  camp.ID,
		"name":         "MCP Test Tavern",
		"relationship": "current",
	})
	if isErr {
		t.Fatalf("create_campaign_location tavern current error: %s", text)
	}
	if out["relationship"] != "current" {
		t.Errorf("create_campaign_location tavern current relationship = %v", out["relationship"])
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_locations", map[string]any{"campaign": "MCP Write Campaign"})
	if isErr {
		t.Fatalf("list_campaign_locations error: %s", text)
	}
	locs := mcpMapSlice(t, out["locations"])
	seenTavern, seenCastle := false, false
	for _, l := range locs {
		switch mcpNum(l["id"]) {
		case tavernStateID:
			seenTavern = true
			if l["relationship"] != "current" {
				t.Errorf("tavern relationship = %v, want current", l["relationship"])
			}
		case castleStateID:
			seenCastle = true
			if l["relationship"] != "visited" {
				t.Errorf("castle relationship = %v, want visited after demotion", l["relationship"])
			}
			if mcpNum(l["location_id"]) != castleLocationID {
				t.Errorf("castle location_id = %v, want %d", l["location_id"], castleLocationID)
			}
		}
	}
	if !seenTavern || !seenCastle {
		t.Errorf("list_campaign_locations missing entries: %+v", locs)
	}
	if len(locs) < 2 || mcpNum(locs[0]["id"]) != tavernStateID {
		t.Errorf("list_campaign_locations should sort current first: %+v", locs)
	}

	// Validation and scoping errors.
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id": camp.ID, "name": "Bad Relationship", "relationship": "nowhere",
	}); !isErr || !strings.Contains(text, "relationship must be") {
		t.Errorf("create_campaign_location invalid relationship: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_locations", map[string]any{
		"campaign_id": camp.ID, "relationship": "nowhere",
	}); !isErr || !strings.Contains(text, "relationship must be") {
		t.Errorf("list_campaign_locations invalid relationship: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id": otherCampID, "name": "Cross-user Place",
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_location other-user campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_locations", map[string]any{
		"campaign_id": otherCampID,
	}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_locations other-user campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_location", map[string]any{
		"campaign_id": camp.ID,
	}); !isErr || !strings.Contains(text, "location_id or name is required") {
		t.Errorf("create_campaign_location missing location: isErr=%v text=%q", isErr, text)
	}
}
