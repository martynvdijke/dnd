package telegram

import (
	"context"
	"strings"
	"testing"

	"villum/db"
	"villum/handlers/testutil"
)

func setupCampaignCommandUser(t *testing.T, campaignID int64) {
	t.Helper()
	testutil.SeedUser(t, 1, "dm", "user")
	testutil.SeedCampaign(t, campaignID, "Sunken Crown", "The Party", 1)
	if err := UpsertIdentity(1, 111, 111, "dm"); err != nil {
		t.Fatalf("upsert identity: %v", err)
	}
}

func sendAndRead(t *testing.T, sent *[]string) func(text string) string {
	t.Helper()
	var updateID int64 = 1000
	return func(text string) string {
		*sent = nil
		updateID++
		HandleUpdate(context.Background(), messageUpdate(updateID, 111, 111, text))
		return strings.Join(*sent, "\n")
	}
}

func TestCampaignCommandRegistryEntries(t *testing.T) {
	for _, name := range []string{"save", "npcs", "map", "quest", "location"} {
		cmd, ok := findCommand(name)
		if !ok || cmd.name != name {
			t.Fatalf("expected /%s registered", name)
		}
		if cmd.category != catCampaign {
			t.Fatalf("/%s should be in campaign category, got %q", name, cmd.category)
		}
		if cmd.desc == "" || cmd.usage == "" {
			t.Fatalf("/%s missing help metadata", name)
		}
		if len([]rune(cmd.desc)) > 256 {
			t.Fatalf("/%s description too long: %d", name, len([]rune(cmd.desc)))
		}
		if !strings.Contains(helpText(), cmd.usage) {
			t.Fatalf("help missing usage %q", cmd.usage)
		}
	}
	places, ok := findCommand("places")
	if !ok || places.name != "location" {
		t.Fatalf("expected alias places -> location")
	}
	list := botCommandList()
	names := map[string]bool{}
	for _, c := range list {
		names[c.Command] = true
	}
	for _, want := range []string{"save", "npcs", "map", "quest", "location"} {
		if !names[want] {
			t.Fatalf("bot command menu missing %q", want)
		}
	}
}

func TestNPCsCommand(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	setupCampaignCommandUser(t, 7)
	npc1 := testutil.SeedNPC(t, 5, "Goblin Scout", "Goblin", "Rogue")
	npc2 := testutil.SeedNPC(t, 6, "<b>Gandalf</b>", "Human", "Wizard")
	if _, err := db.DB.Exec(`INSERT INTO campaign_npcs(campaign_id, npc_id, role, notes) VALUES(7, ?, 'ally', 'knows the tunnels'), (7, ?, 'mentor', '')`, npc1, npc2); err != nil {
		t.Fatalf("seed campaign npcs: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)
	send := sendAndRead(t, &sent)

	out := send("/npcs")
	if !strings.Contains(out, "Goblin Scout") || !strings.Contains(out, "Goblin / Rogue / ally") {
		t.Fatalf("expected npc list, got %q", out)
	}
	if !strings.Contains(out, "knows the tunnels") {
		t.Fatalf("expected npc notes, got %q", out)
	}
	if strings.Contains(out, "<b>Gandalf</b>") || !strings.Contains(out, "&lt;b&gt;Gandalf&lt;/b&gt;") {
		t.Fatalf("expected escaped npc name, got %q", out)
	}

	filtered := send("/npcs goblin")
	if !strings.Contains(filtered, "Goblin Scout") || strings.Contains(filtered, "Gandalf") {
		t.Fatalf("expected filtered npc list, got %q", filtered)
	}

	none := send("/npcs dragon")
	if !strings.Contains(none, "No NPCs match") {
		t.Fatalf("expected no-match message, got %q", none)
	}
}

func TestLocationCommand(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	setupCampaignCommandUser(t, 7)
	res1, err := db.DB.Exec(`INSERT INTO locations(user_id, name, type, description) VALUES(1, 'Waterdeep', 'city', 'harbor city')`)
	if err != nil {
		t.Fatalf("seed location 1: %v", err)
	}
	loc1, _ := res1.LastInsertId()
	res2, err := db.DB.Exec(`INSERT INTO locations(user_id, name, type, description) VALUES(1, 'Dungeon', 'dungeon', 'dark depths')`)
	if err != nil {
		t.Fatalf("seed location 2: %v", err)
	}
	loc2, _ := res2.LastInsertId()
	if _, err := db.DB.Exec(`INSERT INTO campaign_locations(campaign_id, location_id, relationship, notes) VALUES(7, ?, 'current', 'party base'), (7, ?, 'visited', '')`, loc1, loc2); err != nil {
		t.Fatalf("seed campaign locations: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)
	send := sendAndRead(t, &sent)

	out := send("/location")
	if !strings.Contains(out, "Waterdeep") || !strings.Contains(out, "current location") {
		t.Fatalf("expected current location marker, got %q", out)
	}
	if !strings.Contains(out, "Dungeon") || !strings.Contains(out, "visited") {
		t.Fatalf("expected other location, got %q", out)
	}

	filtered := send("/places waterdeep")
	if !strings.Contains(filtered, "Waterdeep") || strings.Contains(filtered, "Dungeon") {
		t.Fatalf("expected filtered locations via alias, got %q", filtered)
	}
}

func TestFogCellCount(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{"", 0},
		{"[]", 0},
		{"null", 0},
		{"{}", 0},
		{"[[0,0],[0,0]]", 0},
		{"[[0,1],[1,0]]", 2},
		{"[[1,1,0],[0,1,0]]", 3},
		{`[{"x":1,"y":2},{"x":2,"y":2}]`, 2},
		{"not json", 1},
	}
	for _, tc := range cases {
		if got := fogCellCount(tc.raw); got != tc.want {
			t.Errorf("fogCellCount(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestMapCommand(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	setupCampaignCommandUser(t, 7)
	if _, err := db.DB.Exec(`INSERT INTO campaign_maps(id, campaign_id, name, width, height, grid_size, grid_units, is_active, fog_of_war) VALUES
		(1, 7, 'Cellar', 800, 600, 50, 'ft', 0, '[]'),
		(2, 7, 'Main Hall', 1000, 800, 60, 'm', 1, '[{"x":1,"y":2},{"x":2,"y":2}]')`); err != nil {
		t.Fatalf("seed maps: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO campaign_map_pins(map_id, name, type, x, y, is_hidden, sort_order) VALUES
		(1, 'Old Pin', 'poi', 1, 1, 0, 0),
		(2, 'Trapdoor', 'poi', 120.5, 240, 0, 0),
		(2, 'Secret Door', 'poi', 50, 50, 1, 1)`); err != nil {
		t.Fatalf("seed pins: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)
	send := sendAndRead(t, &sent)

	out := send("/map")
	if !strings.Contains(out, "Main Hall") || strings.Contains(out, "Cellar") {
		t.Fatalf("expected active map only, got %q", out)
	}
	if !strings.Contains(out, "Dimensions: 1000 × 800, grid 60 m") {
		t.Fatalf("expected grid details, got %q", out)
	}
	if !strings.Contains(out, "Fog of war: 2 cells") {
		t.Fatalf("expected fog state, got %q", out)
	}
	if !strings.Contains(out, "Trapdoor") || !strings.Contains(out, "at (120.5, 240)") {
		t.Fatalf("expected visible pin, got %q", out)
	}
	if strings.Contains(out, "Secret Door") || strings.Contains(out, "Old Pin") {
		t.Fatalf("hidden pin or inactive map pin leaked: %q", out)
	}

	if _, err := db.DB.Exec(`UPDATE campaign_maps SET is_active = 0`); err != nil {
		t.Fatalf("clear active map: %v", err)
	}
	fallback := send("/map")
	if !strings.Contains(fallback, "Cellar") {
		t.Fatalf("expected first map fallback, got %q", fallback)
	}
	if !strings.Contains(fallback, "Fog of war: none") {
		t.Fatalf("expected no-fog state, got %q", fallback)
	}
}

func TestQuestCommand(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	setupCampaignCommandUser(t, 7)
	if _, err := db.DB.Exec(`INSERT INTO campaign_quests
		(id, campaign_id, name, description, status, notes, objectives, rewards, due_date, linked_npc_ids, linked_location_ids, created_at, updated_at) VALUES
		(1, 7, 'Find the Amulet', 'Recover it from the ruins', 'open', '', '[{"text":"Search the ruins","done":true},{"text":"Return to town","done":false}]', '500 gp', '2026-01-15', '[5]', '[1,2]', '2026-01-01', '2026-01-02'),
		(2, 7, 'Goblin Trouble', 'Clear the road', 'in_progress', '', '[]', 'Glory', '', '[]', '[]', '2026-01-01', '2026-01-03'),
		(3, 7, 'Old Task', 'Already done', 'done', '', '[]', '', '', '[]', '[]', '2026-01-01', '2026-01-01')`); err != nil {
		t.Fatalf("seed campaign quests: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)
	send := sendAndRead(t, &sent)

	list := send("/quest")
	for _, want := range []string{"Find the Amulet", "Open", "due 2026-01-15", "Objectives: 1/2", "Reward: 500 gp", "Goblin Trouble", "Old Task"} {
		if !strings.Contains(list, want) {
			t.Fatalf("quest list missing %q: %q", want, list)
		}
	}
	if strings.Index(list, "Find the Amulet") > strings.Index(list, "Old Task") {
		t.Fatalf("expected open quests before done quests: %q", list)
	}

	detail := send("/quest 1")
	for _, want := range []string{"Objectives</b> (1/2)", "☑ Search the ruins", "☐ Return to town", "Rewards:</b> 500 gp", "Linked NPCs:</b> 5", "Linked locations:</b> 1, 2"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("quest detail missing %q: %q", want, detail)
		}
	}

	byName := send("/quest goblin")
	if !strings.Contains(byName, "Goblin Trouble") || !strings.Contains(byName, "In progress") || !strings.Contains(byName, "Rewards:</b> Glory") {
		t.Fatalf("expected single matching quest detail, got %q", byName)
	}
	if strings.Contains(byName, "Find the Amulet") {
		t.Fatalf("single match detail leaked another quest: %q", byName)
	}

	none := send("/quest dragon")
	if !strings.Contains(none, "No shared quests match") {
		t.Fatalf("expected no-match message, got %q", none)
	}
}

func TestCampaignCommandsEmptyStates(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	setupCampaignCommandUser(t, 7)
	var sent []string
	recordingMock(t, &sent)
	send := sendAndRead(t, &sent)

	cases := []struct{ cmd, want string }{
		{"/npcs", "No campaign NPCs linked yet"},
		{"/location", "No campaign locations linked yet"},
		{"/map", "No campaign maps yet"},
		{"/quest", "No shared campaign quests yet"},
	}
	for _, tc := range cases {
		out := send(tc.cmd)
		if !strings.Contains(out, tc.want) {
			t.Fatalf("%s expected %q, got %q", tc.cmd, tc.want, out)
		}
	}
}
