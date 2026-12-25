package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"villum/db"
)

func mcnTestCampaign(t *testing.T, tc *testClient, name string) int64 {
	t.Helper()
	resp := tc.post("/api/campaigns", map[string]any{
		"name": name, "party_name": name + " Party", "description": "campaign notes test",
	})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create campaign %q: %d - %s", name, resp.Code, resp.Body.String())
	}
	var camp struct {
		ID int64 `json:"id"`
	}
	readJSON(resp, &camp)
	if camp.ID <= 0 {
		t.Fatalf("create campaign %q: no id in %s", name, resp.Body.String())
	}
	return camp.ID
}

func mcnTestOtherUserCampaign(t *testing.T, username, campaignName string) (int64, int64) {
	t.Helper()
	res, err := db.DB.Exec(`INSERT INTO users(username, password, display_name, role) VALUES(?, 'x', 'Other', 'user')`, username)
	if err != nil {
		t.Fatalf("insert other user: %v", err)
	}
	otherUID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaigns(user_id, name, party_name) VALUES(?, ?, 'Other Party')`, otherUID, campaignName)
	if err != nil {
		t.Fatalf("insert other campaign: %v", err)
	}
	otherCampID, _ := res.LastInsertId()
	return otherUID, otherCampID
}

func mcnTestFindByID(t *testing.T, items []map[string]any, id int64) map[string]any {
	t.Helper()
	for _, item := range items {
		if mcpNum(item["id"]) == id {
			return item
		}
	}
	return nil
}

func mcnTestNoTitle(t *testing.T, items []map[string]any, title string) {
	t.Helper()
	for _, item := range items {
		if item["title"] == title {
			t.Errorf("scope leak: found another user's %q: %+v", title, item)
		}
	}
}

func TestMCPCampaignNotesCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := mcnTestCampaign(t, tc, "MCP Notes Campaign")

	// Create.
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign_note", map[string]any{
		"campaign_id": campID,
		"title":       "MCP Note One",
		"content":     "note body",
		"visibility":  "party",
		"status":      "open",
		"linked_type": "npc",
		"linked_id":   12,
	})
	if isErr {
		t.Fatalf("create_campaign_note error: %s", text)
	}
	noteID := mcpNum(out["id"])
	if noteID <= 0 {
		t.Fatalf("create_campaign_note: missing id in %+v", out)
	}
	if mcpNum(out["campaign_id"]) != campID || out["title"] != "MCP Note One" || out["content"] != "note body" {
		t.Errorf("unexpected created note: %+v", out)
	}
	if out["visibility"] != "party" || out["status"] != "open" || out["linked_type"] != "npc" || mcpNum(out["linked_id"]) != 12 {
		t.Errorf("unexpected created note fields: %+v", out)
	}

	// List.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_notes", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_campaign_notes error: %s", text)
	}
	notes := mcpMapSlice(t, out["notes"])
	if mcpNum(out["count"]) != int64(len(notes)) {
		t.Errorf("list_campaign_notes count mismatch: %v vs %d", out["count"], len(notes))
	}
	got := mcnTestFindByID(t, notes, noteID)
	if got == nil {
		t.Fatalf("list_campaign_notes missing note %d: %+v", noteID, notes)
	}
	if got["title"] != "MCP Note One" || got["content"] != "note body" {
		t.Errorf("unexpected listed note: %+v", got)
	}

	// Validation.
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_note", map[string]any{"campaign_id": campID}); !isErr || !strings.Contains(text, "title is required") {
		t.Errorf("create_campaign_note missing title: isErr=%v text=%q", isErr, text)
	}

	// Cross-user scoping.
	otherUID, otherCampID := mcnTestOtherUserCampaign(t, "mcn_other_notes", "MCN Other Notes Campaign")
	res, err := db.DB.Exec(`INSERT INTO campaign_notes(campaign_id,title,content,visibility,status,linked_type,created_by,created_at,updated_at) VALUES(?, 'MCN Secret Note', 'secret', 'party', 'open', '', ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, otherCampID, otherUID)
	if err != nil {
		t.Fatalf("insert other note: %v", err)
	}
	otherNoteID, _ := res.LastInsertId()

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_notes", map[string]any{"campaign_id": otherCampID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_notes other campaign: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_notes", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_campaign_notes unfiltered error: %s", text)
	}
	allNotes := mcpMapSlice(t, out["notes"])
	if mcnTestFindByID(t, allNotes, otherNoteID) != nil {
		t.Errorf("scope leak: other user's note listed")
	}
	mcnTestNoTitle(t, allNotes, "MCN Secret Note")
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_note", map[string]any{"campaign_id": otherCampID, "title": "Nope"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_note other campaign: isErr=%v text=%q", isErr, text)
	}
}

func TestMCPCampaignWikiCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := mcnTestCampaign(t, tc, "MCP Wiki Campaign")

	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_wiki_page", map[string]any{
		"campaign_id": campID,
		"title":       "MCP Wiki Page",
		"content":     "wiki lore",
		"visibility":  "public",
		"tags":        `["test"]`,
		"sort_order":  2,
	})
	if isErr {
		t.Fatalf("create_wiki_page error: %s", text)
	}
	pageID := mcpNum(out["id"])
	if pageID <= 0 {
		t.Fatalf("create_wiki_page: missing id in %+v", out)
	}
	if mcpNum(out["campaign_id"]) != campID || mcpNum(out["user_id"]) <= 0 || out["title"] != "MCP Wiki Page" || out["content"] != "wiki lore" {
		t.Errorf("unexpected created wiki page: %+v", out)
	}
	if out["visibility"] != "public" || out["tags"] != `["test"]` || mcpNum(out["sort_order"]) != 2 {
		t.Errorf("unexpected created wiki fields: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_wiki_pages", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_wiki_pages error: %s", text)
	}
	pages := mcpMapSlice(t, out["pages"])
	if mcpNum(out["count"]) != int64(len(pages)) {
		t.Errorf("list_wiki_pages count mismatch: %v vs %d", out["count"], len(pages))
	}
	got := mcnTestFindByID(t, pages, pageID)
	if got == nil {
		t.Fatalf("list_wiki_pages missing page %d: %+v", pageID, pages)
	}
	if got["title"] != "MCP Wiki Page" || got["content"] != "wiki lore" {
		t.Errorf("unexpected listed wiki page: %+v", got)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_wiki_page", map[string]any{"campaign_id": campID}); !isErr || !strings.Contains(text, "title is required") {
		t.Errorf("create_wiki_page missing title: isErr=%v text=%q", isErr, text)
	}

	// Cross-user scoping.
	otherUID, otherCampID := mcnTestOtherUserCampaign(t, "mcn_other_wiki", "MCN Other Wiki Campaign")
	res, err := db.DB.Exec(`INSERT INTO campaign_wiki_pages(campaign_id,user_id,title,content,visibility,tags,sort_order) VALUES(?, ?, 'MCN Secret Wiki', 'secret', 'public', '[]', 0)`, otherCampID, otherUID)
	if err != nil {
		t.Fatalf("insert other wiki page: %v", err)
	}
	otherPageID, _ := res.LastInsertId()

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_wiki_pages", map[string]any{"campaign_id": otherCampID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_wiki_pages other campaign: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_wiki_pages", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_wiki_pages unfiltered error: %s", text)
	}
	allPages := mcpMapSlice(t, out["pages"])
	if mcnTestFindByID(t, allPages, otherPageID) != nil {
		t.Errorf("scope leak: other user's wiki page listed")
	}
	mcnTestNoTitle(t, allPages, "MCN Secret Wiki")
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_wiki_page", map[string]any{"campaign_id": otherCampID, "title": "Nope"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_wiki_page other campaign: isErr=%v text=%q", isErr, text)
	}
}

func TestMCPCampaignNPCsCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := mcnTestCampaign(t, tc, "MCP NPCs Campaign")

	// Create and link a new NPC.
	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign_npc", map[string]any{
		"campaign_id": campID,
		"name":        "MCP NPC One",
		"race":        "Elf",
		"class":       "Bard",
		"description": "a test npc",
		"role":        "ally",
		"notes":       "friendly",
	})
	if isErr {
		t.Fatalf("create_campaign_npc error: %s", text)
	}
	linkID := mcpNum(out["id"])
	npcID := mcpNum(out["npc_id"])
	if linkID <= 0 || npcID <= 0 {
		t.Fatalf("create_campaign_npc: missing ids in %+v", out)
	}
	if mcpNum(out["campaign_id"]) != campID || out["role"] != "ally" || out["notes"] != "friendly" || out["npc_name"] != "MCP NPC One" || out["npc_race"] != "Elf" || out["npc_class"] != "Bard" {
		t.Errorf("unexpected created campaign npc: %+v", out)
	}

	// Link an existing owned NPC by npc_id.
	var adminUID int64
	if err := db.DB.QueryRow(`SELECT id FROM users WHERE username = ?`, adminUser).Scan(&adminUID); err != nil {
		t.Fatalf("lookup admin user id: %v", err)
	}
	res, err := db.DB.Exec(`INSERT INTO npcs(user_id, name, race, class, description) VALUES(?, 'MCP Existing NPC', 'Dwarf', 'Cleric', 'existing')`, adminUID)
	if err != nil {
		t.Fatalf("insert existing npc: %v", err)
	}
	existingNPCID, _ := res.LastInsertId()
	out, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_npc", map[string]any{
		"campaign_id": campID,
		"npc_id":      existingNPCID,
		"role":        "enemy",
		"notes":       "linked",
	})
	if isErr {
		t.Fatalf("create_campaign_npc link existing error: %s", text)
	}
	existingLinkID := mcpNum(out["id"])
	if existingLinkID <= 0 || mcpNum(out["npc_id"]) != existingNPCID || out["role"] != "enemy" {
		t.Fatalf("unexpected linked existing npc: %+v", out)
	}

	// List.
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_npcs", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_campaign_npcs error: %s", text)
	}
	npcs := mcpMapSlice(t, out["npcs"])
	if mcpNum(out["count"]) != int64(len(npcs)) {
		t.Errorf("list_campaign_npcs count mismatch: %v vs %d", out["count"], len(npcs))
	}
	got := mcnTestFindByID(t, npcs, linkID)
	if got == nil {
		t.Fatalf("list_campaign_npcs missing link %d: %+v", linkID, npcs)
	}
	if got["npc_name"] != "MCP NPC One" || got["npc_race"] != "Elf" || got["role"] != "ally" {
		t.Errorf("unexpected listed campaign npc: %+v", got)
	}
	if mcnTestFindByID(t, npcs, existingLinkID) == nil {
		t.Errorf("list_campaign_npcs missing linked existing npc %d", existingLinkID)
	}

	// Validation.
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_npc", map[string]any{"campaign_id": campID}); !isErr || !strings.Contains(text, "name is required") {
		t.Errorf("create_campaign_npc missing name: isErr=%v text=%q", isErr, text)
	}

	// Cross-user scoping.
	otherUID, otherCampID := mcnTestOtherUserCampaign(t, "mcn_other_npcs", "MCN Other NPCs Campaign")
	res, err = db.DB.Exec(`INSERT INTO npcs(user_id, name, race, class, description) VALUES(?, 'MCN Secret NPC', 'Human', 'Rogue', 'secret')`, otherUID)
	if err != nil {
		t.Fatalf("insert other npc: %v", err)
	}
	otherNPCID, _ := res.LastInsertId()
	res, err = db.DB.Exec(`INSERT INTO campaign_npcs(campaign_id, npc_id, role, notes) VALUES(?, ?, 'ally', '')`, otherCampID, otherNPCID)
	if err != nil {
		t.Fatalf("insert other campaign npc link: %v", err)
	}
	otherLinkID, _ := res.LastInsertId()

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_npcs", map[string]any{"campaign_id": otherCampID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_npcs other campaign: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_npcs", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_campaign_npcs unfiltered error: %s", text)
	}
	allNPCs := mcpMapSlice(t, out["npcs"])
	if mcnTestFindByID(t, allNPCs, otherLinkID) != nil {
		t.Errorf("scope leak: other user's campaign npc listed")
	}
	for _, npc := range allNPCs {
		if npc["npc_name"] == "MCN Secret NPC" {
			t.Errorf("scope leak: other user's npc name listed: %+v", npc)
		}
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_npc", map[string]any{"campaign_id": otherCampID, "name": "Nope"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_npc other campaign: isErr=%v text=%q", isErr, text)
	}
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_npc", map[string]any{"campaign_id": campID, "npc_id": otherNPCID}); !isErr || !strings.Contains(text, "npc not found") {
		t.Errorf("create_campaign_npc other user's npc: isErr=%v text=%q", isErr, text)
	}
}

func TestMCPCampaignKnowledgeCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := mcnTestCampaign(t, tc, "MCP Knowledge Campaign")

	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign_knowledge", map[string]any{
		"campaign_id": campID,
		"title":       "MCP Knowledge One",
		"content":     "ancient lore",
		"source":      "tome",
		"status":      "confirmed",
		"shared":      true,
	})
	if isErr {
		t.Fatalf("create_campaign_knowledge error: %s", text)
	}
	kid := mcpNum(out["id"])
	if kid <= 0 {
		t.Fatalf("create_campaign_knowledge: missing id in %+v", out)
	}
	if mcpNum(out["campaign_id"]) != campID || out["title"] != "MCP Knowledge One" || out["content"] != "ancient lore" || out["source"] != "tome" {
		t.Errorf("unexpected created knowledge: %+v", out)
	}
	if out["status"] != "confirmed" || out["shared"] != true || !strings.Contains(fmt.Sprint(out["status_history"]), "confirmed") {
		t.Errorf("unexpected created knowledge fields: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_knowledge", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_campaign_knowledge error: %s", text)
	}
	entries := mcpMapSlice(t, out["knowledge"])
	if mcpNum(out["count"]) != int64(len(entries)) {
		t.Errorf("list_campaign_knowledge count mismatch: %v vs %d", out["count"], len(entries))
	}
	got := mcnTestFindByID(t, entries, kid)
	if got == nil {
		t.Fatalf("list_campaign_knowledge missing entry %d: %+v", kid, entries)
	}
	if got["title"] != "MCP Knowledge One" || got["status"] != "confirmed" || got["shared"] != true {
		t.Errorf("unexpected listed knowledge: %+v", got)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_knowledge", map[string]any{"campaign_id": campID}); !isErr || !strings.Contains(text, "title is required") {
		t.Errorf("create_campaign_knowledge missing title: isErr=%v text=%q", isErr, text)
	}

	// Cross-user scoping.
	_, otherCampID := mcnTestOtherUserCampaign(t, "mcn_other_knowledge", "MCN Other Knowledge Campaign")
	res, err := db.DB.Exec(`INSERT INTO campaign_knowledge(campaign_id,title,content,source,status,shared,status_history,created_at,updated_at) VALUES(?, 'MCN Secret Knowledge', 'secret', 'src', 'rumor', 1, '[]', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, otherCampID)
	if err != nil {
		t.Fatalf("insert other knowledge: %v", err)
	}
	otherKID, _ := res.LastInsertId()

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_knowledge", map[string]any{"campaign_id": otherCampID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_knowledge other campaign: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_knowledge", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_campaign_knowledge unfiltered error: %s", text)
	}
	allEntries := mcpMapSlice(t, out["knowledge"])
	if mcnTestFindByID(t, allEntries, otherKID) != nil {
		t.Errorf("scope leak: other user's knowledge listed")
	}
	mcnTestNoTitle(t, allEntries, "MCN Secret Knowledge")
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_knowledge", map[string]any{"campaign_id": otherCampID, "title": "Nope"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_knowledge other campaign: isErr=%v text=%q", isErr, text)
	}
}

func TestMCPCampaignRecapsCRUD(t *testing.T) {
	tc := newTestClient()
	setupAdmin(t, tc)
	t.Setenv("MCP_TOKEN", mcpTestToken)
	t.Setenv("MCP_WRITES", "enabled")
	t.Setenv("MCP_USER_ID", "")

	campID := mcnTestCampaign(t, tc, "MCP Recaps Campaign")

	out, isErr, text := mcpCallTool(t, mcpTestToken, "create_campaign_recap", map[string]any{
		"campaign_id":        campID,
		"title":              "MCP Recap One",
		"content":            "One two three four",
		"session_start_date": "2026-01-02",
		"session_end_date":   "2026-01-02",
	})
	if isErr {
		t.Fatalf("create_campaign_recap error: %s", text)
	}
	recapID := mcpNum(out["id"])
	if recapID <= 0 {
		t.Fatalf("create_campaign_recap: missing id in %+v", out)
	}
	if mcpNum(out["campaign_id"]) != campID || out["title"] != "MCP Recap One" || out["content"] != "One two three four" {
		t.Errorf("unexpected created recap: %+v", out)
	}
	if mcpNum(out["word_count"]) != 4 || out["session_start_date"] != "2026-01-02" || out["session_end_date"] != "2026-01-02" {
		t.Errorf("unexpected created recap fields: %+v", out)
	}
	if out["is_edited"] != false || out["is_sent"] != false {
		t.Errorf("unexpected recap flags: %+v", out)
	}

	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_recaps", map[string]any{"campaign_id": campID})
	if isErr {
		t.Fatalf("list_campaign_recaps error: %s", text)
	}
	recaps := mcpMapSlice(t, out["recaps"])
	if mcpNum(out["count"]) != int64(len(recaps)) {
		t.Errorf("list_campaign_recaps count mismatch: %v vs %d", out["count"], len(recaps))
	}
	got := mcnTestFindByID(t, recaps, recapID)
	if got == nil {
		t.Fatalf("list_campaign_recaps missing recap %d: %+v", recapID, recaps)
	}
	if got["title"] != "MCP Recap One" || mcpNum(got["word_count"]) != 4 {
		t.Errorf("unexpected listed recap: %+v", got)
	}

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_recap", map[string]any{"title": "No Campaign", "content": "x"}); !isErr || !strings.Contains(text, "provide either campaign_id or campaign") {
		t.Errorf("create_campaign_recap missing campaign: isErr=%v text=%q", isErr, text)
	}

	// Cross-user scoping.
	_, otherCampID := mcnTestOtherUserCampaign(t, "mcn_other_recaps", "MCN Other Recaps Campaign")
	res, err := db.DB.Exec(`INSERT INTO campaign_recaps(campaign_id,title,content,session_start_date,session_end_date,word_count) VALUES(?, 'MCN Secret Recap', 'secret', '2026-01-03', '2026-01-03', 1)`, otherCampID)
	if err != nil {
		t.Fatalf("insert other recap: %v", err)
	}
	otherRecapID, _ := res.LastInsertId()

	if _, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_recaps", map[string]any{"campaign_id": otherCampID}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("list_campaign_recaps other campaign: isErr=%v text=%q", isErr, text)
	}
	out, isErr, text = mcpCallTool(t, mcpTestToken, "list_campaign_recaps", map[string]any{"limit": 500})
	if isErr {
		t.Fatalf("list_campaign_recaps unfiltered error: %s", text)
	}
	allRecaps := mcpMapSlice(t, out["recaps"])
	if mcnTestFindByID(t, allRecaps, otherRecapID) != nil {
		t.Errorf("scope leak: other user's recap listed")
	}
	mcnTestNoTitle(t, allRecaps, "MCN Secret Recap")
	if _, isErr, text = mcpCallTool(t, mcpTestToken, "create_campaign_recap", map[string]any{"campaign_id": otherCampID, "title": "Nope", "content": "x"}); !isErr || !strings.Contains(text, "not found") {
		t.Errorf("create_campaign_recap other campaign: isErr=%v text=%q", isErr, text)
	}
}
