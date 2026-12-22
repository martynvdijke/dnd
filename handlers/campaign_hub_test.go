package handlers

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
)

func TestListCampaignsMetadata(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Strahd", "Dawnbringers", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	testutil.SeedCharacterInCampaign(t, 10, 1, 1, "Zara", "Elf", "Wizard")
	testutil.SeedCharacterInCampaign(t, 11, 2, 1, "Alric", "Human", "Fighter")

	execHubTestSQL(t, `UPDATE campaigns SET description='Ravenloft', created_at='2026-01-01 00:00:00' WHERE id=1`)
	execHubTestSQL(t, `INSERT INTO quests(id, character_id, name, status) VALUES(1, 10, 'Find Sunsword', 'active'), (2, 11, 'Escape Barovia', 'available'), (3, 10, 'Old Errand', 'complete')`)
	execHubTestSQL(t, `INSERT INTO campaign_quests(id, campaign_id, name, status, updated_at) VALUES(1, 1, 'Shared Open', 'open', '2026-02-01T00:00:00Z'), (2, 1, 'Shared Progress', 'in_progress', '2026-02-02T00:00:00Z'), (3, 1, 'Shared Done', 'done', '2026-02-03T00:00:00Z')`)
	execHubTestSQL(t, `INSERT INTO locations(id, user_id, name, type) VALUES(1, 1, 'Vallaki', 'town')`)
	execHubTestSQL(t, `INSERT INTO campaign_locations(id, campaign_id, location_id, relationship, updated_at) VALUES(1, 1, 1, 'current', '2026-02-01T00:00:00Z')`)
	execHubTestSQL(t, `INSERT INTO campaign_timeline_events(id, campaign_id, title, event_date) VALUES(1, 1, 'Arrived', '2026-03-01')`)
	execHubTestSQL(t, `INSERT INTO campaign_recaps(id, campaign_id, title, created_at) VALUES(1, 1, 'Recap', '2026-04-01 00:00:00')`)
	execHubTestSQL(t, `INSERT INTO sessions(id, character_id, title, session_date) VALUES(1, 10, 'Session 1', '2026-05-01')`)
	execHubTestSQL(t, `INSERT INTO journal(id, character_id, title, entry_date) VALUES(1, 11, 'Journal', '2026-06-01')`)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/mine", ListCampaigns)
	})
	w := testutil.Get(t, r, "/api/campaigns/mine")
	testutil.AssertStatus(t, w, 200)
	var camps []map[string]any
	testutil.ParseJSON(t, w, &camps)
	if len(camps) != 1 {
		t.Fatalf("want 1 campaign, got %d", len(camps))
	}
	c := camps[0]
	if c["name"] != "Strahd" {
		t.Errorf("name = %v", c["name"])
	}
	if int(c["member_count"].(float64)) != 2 {
		t.Errorf("member_count = %v, want 2", c["member_count"])
	}
	if int(c["character_count"].(float64)) != 2 {
		t.Errorf("character_count = %v, want 2", c["character_count"])
	}
	if int(c["active_quest_count"].(float64)) != 4 {
		t.Errorf("active_quest_count = %v, want 4", c["active_quest_count"])
	}
	if c["last_activity_at"] != "2026-06-01T00:00:00Z" {
		t.Errorf("last_activity_at = %v, want 2026-06-01T00:00:00Z", c["last_activity_at"])
	}
	if c["current_location"] != "Vallaki" {
		t.Errorf("current_location = %v, want Vallaki", c["current_location"])
	}
	// Existing fields preserved.
	if c["party_name"] != "Dawnbringers" || c["my_role"] != "dm" {
		t.Errorf("unexpected existing fields: %+v", c)
	}

	// A member sees the same computed metadata with their role.
	rMember := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/mine", ListCampaigns)
	}, 2, "user")
	w = testutil.Get(t, rMember, "/api/campaigns/mine")
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &camps)
	if len(camps) != 1 || camps[0]["my_role"] != "player" || int(camps[0]["member_count"].(float64)) != 2 {
		t.Fatalf("unexpected member campaign metadata: %+v", camps)
	}
}

func TestSharedCampaignQuestsCRUDAndAccess(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Quest Campaign", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")

	owner := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/quests", ListCampaignQuests)
		auth.POST("/campaigns/:id/quests", CreateCampaignQuest)
	})
	player := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/quests", ListCampaignQuests)
		auth.POST("/campaigns/:id/quests", CreateCampaignQuest)
		auth.PUT("/campaign-quests/:id", UpdateCampaignQuest)
		auth.DELETE("/campaign-quests/:id", DeleteCampaignQuest)
	}, 2, "user")
	outsider := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/quests", ListCampaignQuests)
		auth.POST("/campaigns/:id/quests", CreateCampaignQuest)
		auth.PUT("/campaign-quests/:id", UpdateCampaignQuest)
		auth.DELETE("/campaign-quests/:id", DeleteCampaignQuest)
	}, 3, "user")

	// Validation
	w := testutil.PostJSON(t, owner, "/api/campaigns/1/quests", map[string]any{"name": "  "})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/quests", map[string]any{"name": "Bad", "status": "nope"})
	testutil.AssertStatus(t, w, 400)

	// Create
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/quests", map[string]any{
		"name": "Find the Sunsword", "description": "It is in Ravenloft", "notes": "ask the Vistani",
	})
	testutil.AssertStatus(t, w, 201)
	var quest map[string]any
	testutil.ParseJSON(t, w, &quest)
	questID := int64(quest["id"].(float64))
	if quest["status"] != "open" || quest["name"] != "Find the Sunsword" || quest["campaign_id"].(float64) != 1 {
		t.Fatalf("unexpected created quest: %+v", quest)
	}

	// Member can list and create.
	w = testutil.Get(t, player, "/api/campaigns/1/quests")
	testutil.AssertStatus(t, w, 200)
	var list []map[string]any
	testutil.ParseJSON(t, w, &list)
	if len(list) != 1 {
		t.Fatalf("want 1 quest, got %d", len(list))
	}
	w = testutil.PostJSON(t, player, "/api/campaigns/1/quests", map[string]any{
		"name": "Player Quest", "status": "in_progress",
	})
	testutil.AssertStatus(t, w, 201)

	// Outsider denied everywhere.
	w = testutil.Get(t, outsider, "/api/campaigns/1/quests")
	testutil.AssertStatus(t, w, 403)
	w = testutil.PostJSON(t, outsider, "/api/campaigns/1/quests", map[string]any{"name": "Nope"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.PutJSON(t, outsider, fmt.Sprintf("/api/campaign-quests/%d", questID), map[string]any{"status": "done"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.Delete(t, outsider, fmt.Sprintf("/api/campaign-quests/%d", questID))
	testutil.AssertStatus(t, w, 403)

	// Update partial.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-quests/%d", questID), map[string]any{"status": "done"})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &quest)
	if quest["status"] != "done" || quest["description"] != "It is in Ravenloft" {
		t.Fatalf("unexpected updated quest: %+v", quest)
	}
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-quests/%d", questID), map[string]any{"status": "bad"})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PutJSON(t, player, "/api/campaign-quests/99999", map[string]any{"status": "done"})
	testutil.AssertStatus(t, w, 404)

	// Delete.
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-quests/%d", questID))
	testutil.AssertStatus(t, w, 200)
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-quests/%d", questID))
	testutil.AssertStatus(t, w, 404)
}

func TestCampaignLocationsCRUDAndCurrentDemotion(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Travel Campaign", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	execHubTestSQL(t, `INSERT INTO locations(id, user_id, name, type, description, latitude, longitude) VALUES
		(1, 1, 'Waterdeep', 'city', 'Port city', 47.5, 8.5),
		(2, 1, 'Neverwinter', 'city', 'Northern city', 0, 0)`)

	owner := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/locations", ListCampaignLocations)
		auth.POST("/campaigns/:id/locations", CreateCampaignLocation)
	})
	player := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/locations", ListCampaignLocations)
		auth.POST("/campaigns/:id/locations", CreateCampaignLocation)
		auth.PUT("/campaign-locations/:id", UpdateCampaignLocation)
		auth.DELETE("/campaign-locations/:id", DeleteCampaignLocation)
	}, 2, "user")
	outsider := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/locations", ListCampaignLocations)
		auth.POST("/campaigns/:id/locations", CreateCampaignLocation)
		auth.PUT("/campaign-locations/:id", UpdateCampaignLocation)
		auth.DELETE("/campaign-locations/:id", DeleteCampaignLocation)
	}, 3, "user")

	// Validation / missing location.
	w := testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{"location_id": 0})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{"location_id": 1, "relationship": "bogus"})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{"location_id": 999})
	testutil.AssertStatus(t, w, 404)

	// Create current location via member.
	w = testutil.PostJSON(t, player, "/api/campaigns/1/locations", map[string]any{
		"location_id": 1, "relationship": "current", "notes": "base camp",
	})
	testutil.AssertStatus(t, w, 201)
	var loc1 map[string]any
	testutil.ParseJSON(t, w, &loc1)
	loc1ID := int64(loc1["id"].(float64))
	if loc1["relationship"] != "current" || loc1["location_name"] != "Waterdeep" || loc1["location_type"] != "city" {
		t.Fatalf("unexpected location response: %+v", loc1)
	}
	if loc1["description"] != "Port city" || loc1["latitude"].(float64) != 47.5 || loc1["longitude"].(float64) != 8.5 {
		t.Fatalf("expected linked location fields: %+v", loc1)
	}

	// Setting another location current demotes the first.
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{
		"location_id": 2, "relationship": "current",
	})
	testutil.AssertStatus(t, w, 201)
	var loc2 map[string]any
	testutil.ParseJSON(t, w, &loc2)
	loc2ID := int64(loc2["id"].(float64))

	w = testutil.Get(t, player, "/api/campaigns/1/locations")
	testutil.AssertStatus(t, w, 200)
	var list []map[string]any
	testutil.ParseJSON(t, w, &list)
	if len(list) != 2 {
		t.Fatalf("want 2 locations, got %d", len(list))
	}
	if list[0]["location_name"] != "Neverwinter" || list[0]["relationship"] != "current" {
		t.Fatalf("current should sort first: %+v", list)
	}
	if list[1]["location_name"] != "Waterdeep" || list[1]["relationship"] != "visited" {
		t.Fatalf("previous current should be demoted: %+v", list)
	}

	// PUT setting current demotes the other.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-locations/%d", loc1ID), map[string]any{
		"relationship": "current", "notes": "moved back", "visited_at": "2026-02-03T04:05:06Z",
	})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &loc1)
	if loc1["relationship"] != "current" || loc1["notes"] != "moved back" || loc1["visited_at"] != "2026-02-03T04:05:06Z" {
		t.Fatalf("unexpected updated location: %+v", loc1)
	}
	w = testutil.Get(t, player, "/api/campaigns/1/locations")
	testutil.ParseJSON(t, w, &list)
	for _, row := range list {
		if row["location_name"] == "Neverwinter" && row["relationship"] != "visited" {
			t.Fatalf("Neverwinter should be demoted: %+v", row)
		}
	}

	// Upsert same campaign+location updates existing row.
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{
		"location_id": 1, "relationship": "visited", "notes": "revisited",
	})
	testutil.AssertStatus(t, w, 200)
	var up map[string]any
	testutil.ParseJSON(t, w, &up)
	if int64(up["id"].(float64)) != loc1ID || up["relationship"] != "visited" || up["notes"] != "revisited" {
		t.Fatalf("upsert should update existing row: %+v", up)
	}
	w = testutil.Get(t, owner, "/api/campaigns/1/locations")
	testutil.ParseJSON(t, w, &list)
	if len(list) != 2 {
		t.Fatalf("upsert should not create duplicate, got %d rows", len(list))
	}

	// Invalid PUT timestamp and access.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-locations/%d", loc1ID), map[string]any{"visited_at": "not-a-date"})
	testutil.AssertStatus(t, w, 400)
	w = testutil.Get(t, outsider, "/api/campaigns/1/locations")
	testutil.AssertStatus(t, w, 403)
	w = testutil.PostJSON(t, outsider, "/api/campaigns/1/locations", map[string]any{"location_id": 1})
	testutil.AssertStatus(t, w, 403)
	w = testutil.PutJSON(t, outsider, fmt.Sprintf("/api/campaign-locations/%d", loc1ID), map[string]any{"relationship": "visited"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.Delete(t, outsider, fmt.Sprintf("/api/campaign-locations/%d", loc1ID))
	testutil.AssertStatus(t, w, 403)

	// Delete.
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-locations/%d", loc2ID))
	testutil.AssertStatus(t, w, 200)
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-locations/%d", loc2ID))
	testutil.AssertStatus(t, w, 404)
	w = testutil.Get(t, owner, "/api/campaigns/1/locations")
	testutil.ParseJSON(t, w, &list)
	if len(list) != 1 {
		t.Fatalf("want 1 location after delete, got %d", len(list))
	}
}

func TestCampaignNotesVisibilityAndAccess(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Notes Campaign", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")

	dm := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/notes", ListCampaignNotes)
		auth.POST("/campaigns/:id/notes", CreateCampaignNote)
		auth.PUT("/campaign-notes/:id", UpdateCampaignNote)
		auth.DELETE("/campaign-notes/:id", DeleteCampaignNote)
	})
	player := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/notes", ListCampaignNotes)
		auth.POST("/campaigns/:id/notes", CreateCampaignNote)
		auth.PUT("/campaign-notes/:id", UpdateCampaignNote)
		auth.DELETE("/campaign-notes/:id", DeleteCampaignNote)
	}, 2, "user")
	outsider := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/notes", ListCampaignNotes)
		auth.POST("/campaigns/:id/notes", CreateCampaignNote)
		auth.PUT("/campaign-notes/:id", UpdateCampaignNote)
		auth.DELETE("/campaign-notes/:id", DeleteCampaignNote)
	}, 3, "user")

	// Validation.
	w := testutil.PostJSON(t, dm, "/api/campaigns/1/notes", map[string]any{"title": ""})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PostJSON(t, dm, "/api/campaigns/1/notes", map[string]any{"title": "Bad", "visibility": "public"})
	testutil.AssertStatus(t, w, 400)
	w = testutil.PostJSON(t, dm, "/api/campaigns/1/notes", map[string]any{"title": "Bad", "status": "closed"})
	testutil.AssertStatus(t, w, 400)

	// DM notes.
	w = testutil.PostJSON(t, dm, "/api/campaigns/1/notes", map[string]any{
		"title": "Secret", "content": "The baron is a vampire", "visibility": "dm", "linked_type": "npc", "linked_id": 7,
	})
	testutil.AssertStatus(t, w, 201)
	var dmNote map[string]any
	testutil.ParseJSON(t, w, &dmNote)
	dmNoteID := int64(dmNote["id"].(float64))
	if dmNote["visibility"] != "dm" || dmNote["status"] != "open" || dmNote["linked_id"].(float64) != 7 {
		t.Fatalf("unexpected dm note: %+v", dmNote)
	}

	// Player cannot create dm note.
	w = testutil.PostJSON(t, player, "/api/campaigns/1/notes", map[string]any{"title": "Sneaky", "visibility": "dm"})
	testutil.AssertStatus(t, w, 403)

	// Player creates party note and DM creates another party note.
	w = testutil.PostJSON(t, player, "/api/campaigns/1/notes", map[string]any{
		"title": "Party Plan", "content": "Meet at the tavern", "status": "open",
	})
	testutil.AssertStatus(t, w, 201)
	var partyNote map[string]any
	testutil.ParseJSON(t, w, &partyNote)
	partyNoteID := int64(partyNote["id"].(float64))
	if partyNote["visibility"] != "party" || partyNote["created_by"].(float64) != 2 {
		t.Fatalf("unexpected party note: %+v", partyNote)
	}
	w = testutil.PostJSON(t, dm, "/api/campaigns/1/notes", map[string]any{
		"title": "DM Party Note", "content": "Rumour", "status": "resolved",
	})
	testutil.AssertStatus(t, w, 201)

	// Visibility filtering.
	w = testutil.Get(t, player, "/api/campaigns/1/notes")
	testutil.AssertStatus(t, w, 200)
	var playerNotes []map[string]any
	testutil.ParseJSON(t, w, &playerNotes)
	if len(playerNotes) != 2 {
		t.Fatalf("player should see 2 party notes, got %d: %+v", len(playerNotes), playerNotes)
	}
	for _, n := range playerNotes {
		if n["visibility"] == "dm" {
			t.Fatalf("player saw dm note: %+v", n)
		}
	}
	if playerNotes[0]["status"] != "open" {
		t.Fatalf("open notes should sort first: %+v", playerNotes)
	}
	w = testutil.Get(t, dm, "/api/campaigns/1/notes")
	testutil.AssertStatus(t, w, 200)
	var dmNotes []map[string]any
	testutil.ParseJSON(t, w, &dmNotes)
	if len(dmNotes) != 3 {
		t.Fatalf("dm should see all 3 notes, got %d", len(dmNotes))
	}

	// Player cannot edit/delete dm note, cannot flip visibility to dm.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-notes/%d", dmNoteID), map[string]any{"title": "Hacked"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-notes/%d", dmNoteID))
	testutil.AssertStatus(t, w, 403)
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-notes/%d", partyNoteID), map[string]any{"visibility": "dm"})
	testutil.AssertStatus(t, w, 403)

	// Player can edit their party note; DM can edit the dm note.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-notes/%d", partyNoteID), map[string]any{
		"title": "Party Plan Updated", "status": "resolved",
	})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &partyNote)
	if partyNote["title"] != "Party Plan Updated" || partyNote["status"] != "resolved" {
		t.Fatalf("unexpected updated party note: %+v", partyNote)
	}
	w = testutil.PutJSON(t, dm, fmt.Sprintf("/api/campaign-notes/%d", dmNoteID), map[string]any{"content": "Confirmed"})
	testutil.AssertStatus(t, w, 200)

	// Outsider denied.
	w = testutil.Get(t, outsider, "/api/campaigns/1/notes")
	testutil.AssertStatus(t, w, 403)
	w = testutil.PostJSON(t, outsider, "/api/campaigns/1/notes", map[string]any{"title": "Nope"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.PutJSON(t, outsider, fmt.Sprintf("/api/campaign-notes/%d", partyNoteID), map[string]any{"title": "Nope"})
	testutil.AssertStatus(t, w, 403)
	w = testutil.Delete(t, outsider, fmt.Sprintf("/api/campaign-notes/%d", partyNoteID))
	testutil.AssertStatus(t, w, 403)

	// Deletes.
	w = testutil.Delete(t, player, fmt.Sprintf("/api/campaign-notes/%d", partyNoteID))
	testutil.AssertStatus(t, w, 200)
	w = testutil.Delete(t, dm, fmt.Sprintf("/api/campaign-notes/%d", dmNoteID))
	testutil.AssertStatus(t, w, 200)
	w = testutil.Delete(t, dm, fmt.Sprintf("/api/campaign-notes/%d", dmNoteID))
	testutil.AssertStatus(t, w, 404)
}

func TestCampaignHubEndpoint(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Hub Campaign", "Hub Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	testutil.SeedCharacterInCampaign(t, 10, 1, 1, "Zara", "Elf", "Wizard")
	testutil.SeedCharacterInCampaign(t, 11, 2, 1, "Alric", "Human", "Fighter")
	execHubTestSQL(t, `UPDATE campaigns SET description='Hub description' WHERE id=1`)
	execHubTestSQL(t, `INSERT INTO locations(id, user_id, name, type) VALUES (1, 1, 'Vallaki', 'town'), (2, 1, 'Barovia', 'region')`)
	execHubTestSQL(t, `INSERT INTO campaign_locations(id, campaign_id, location_id, relationship, created_at, updated_at) VALUES
		(1, 1, 1, 'current', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z'),
		(2, 1, 2, 'visited', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	execHubTestSQL(t, `INSERT INTO campaign_quests(id, campaign_id, name, status, created_at, updated_at) VALUES
		(1, 1, 'Open Quest', 'open', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z'),
		(2, 1, 'Active Quest', 'in_progress', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z'),
		(3, 1, 'Done Quest', 'done', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	execHubTestSQL(t, `INSERT INTO campaign_notes(id, campaign_id, title, visibility, status, created_at, updated_at) VALUES
		(1, 1, 'Party Open', 'party', 'open', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z'),
		(2, 1, 'DM Secret', 'dm', 'open', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z'),
		(3, 1, 'Party Resolved', 'party', 'resolved', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	execHubTestSQL(t, `INSERT INTO campaign_timeline_events(id, campaign_id, title, description, event_date) VALUES
		(1, 1, 'Arrived in Barovia', 'Crossed the gates', '2026-01-03')`)
	execHubTestSQL(t, `INSERT INTO campaign_recaps(id, campaign_id, title, content, created_at) VALUES
		(1, 1, 'Session Recap', 'The party met the Vistani', '2026-01-04 00:00:00')`)
	execHubTestSQL(t, `INSERT INTO sessions(id, character_id, title, notes, session_date) VALUES
		(1, 10, 'Session 1', 'Explored the village', '2026-01-05')`)
	execHubTestSQL(t, `INSERT INTO journal(id, character_id, title, entry, entry_date) VALUES
		(1, 11, 'Journal Entry', 'I do not trust the baron', '2026-01-06')`)

	player := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/hub", GetCampaignHub)
	}, 2, "user")
	dm := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/hub", GetCampaignHub)
	})
	outsider := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/hub", GetCampaignHub)
	}, 3, "user")

	// Outsider / missing campaign.
	w := testutil.Get(t, outsider, "/api/campaigns/1/hub")
	testutil.AssertStatus(t, w, 403)
	w = testutil.Get(t, player, "/api/campaigns/99999/hub")
	testutil.AssertStatus(t, w, 404)

	w = testutil.Get(t, player, "/api/campaigns/1/hub")
	testutil.AssertStatus(t, w, 200)
	var hub map[string]any
	testutil.ParseJSON(t, w, &hub)

	campaign := hub["campaign"].(map[string]any)
	if campaign["name"] != "Hub Campaign" || campaign["party_name"] != "Hub Party" ||
		campaign["description"] != "Hub description" || campaign["my_role"] != "player" {
		t.Fatalf("unexpected hub campaign: %+v", campaign)
	}
	current := hub["current_location"].(map[string]any)
	if current["location_name"] != "Vallaki" || current["relationship"] != "current" {
		t.Fatalf("unexpected current location: %+v", current)
	}
	locations := hub["locations"].([]any)
	if len(locations) != 2 || locations[0].(map[string]any)["location_name"] != "Vallaki" {
		t.Fatalf("unexpected hub locations: %+v", locations)
	}
	quests := hub["shared_quests"].([]any)
	if len(quests) != 3 {
		t.Fatalf("want 3 shared quests, got %d", len(quests))
	}
	notes := hub["notes"].([]any)
	if len(notes) != 2 {
		t.Fatalf("player hub should contain 2 visible notes, got %d: %+v", len(notes), notes)
	}

	history := hub["recent_history"].([]any)
	if len(history) != 4 {
		t.Fatalf("want 4 merged history items, got %d: %+v", len(history), history)
	}
	types := map[string]bool{}
	for _, item := range history {
		m := item.(map[string]any)
		types[m["type"].(string)] = true
	}
	for _, want := range []string{"timeline", "recap", "session", "journal"} {
		if !types[want] {
			t.Errorf("recent_history missing type %q: %+v", want, history)
		}
	}
	// Newest history item first.
	if history[0].(map[string]any)["type"] != "journal" {
		t.Errorf("expected journal (2026-01-06) first, got %+v", history[0])
	}

	stats := hub["stats"].(map[string]any)
	if int(stats["members"].(float64)) != 2 {
		t.Errorf("stats.members = %v, want 2", stats["members"])
	}
	if int(stats["characters"].(float64)) != 2 {
		t.Errorf("stats.characters = %v, want 2", stats["characters"])
	}
	if int(stats["open_quests"].(float64)) != 2 {
		t.Errorf("stats.open_quests = %v, want 2", stats["open_quests"])
	}
	if int(stats["visited_locations"].(float64)) != 2 {
		t.Errorf("stats.visited_locations = %v, want 2", stats["visited_locations"])
	}
	if int(stats["open_notes"].(float64)) != 1 {
		t.Errorf("stats.open_notes = %v, want 1", stats["open_notes"])
	}

	// DM sees the dm note too and has dm role.
	w = testutil.Get(t, dm, "/api/campaigns/1/hub")
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &hub)
	if hub["campaign"].(map[string]any)["my_role"] != "dm" {
		t.Errorf("dm my_role = %v", hub["campaign"].(map[string]any)["my_role"])
	}
	if len(hub["notes"].([]any)) != 3 {
		t.Errorf("dm should see 3 notes, got %d", len(hub["notes"].([]any)))
	}
	if int(hub["stats"].(map[string]any)["open_notes"].(float64)) != 2 {
		t.Errorf("dm open_notes = %v, want 2", hub["stats"].(map[string]any)["open_notes"])
	}
}

func execHubTestSQL(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := db.DB.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func TestCampaignLocationRetarget(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "user")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedCampaign(t, 1, "Retarget Camp", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	execHubTestSQL(t, `INSERT INTO locations(id, user_id, name, type, description, latitude, longitude) VALUES
		(1, 1, 'Waterdeep', 'city', 'Port city', 47.5, 8.5),
		(2, 1, 'Neverwinter', 'city', 'Northern city', 0, 0),
		(3, 1, 'Baldurs Gate', 'city', 'Gate city', 1.5, 2.5)`)

	routes := func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/locations", ListCampaignLocations)
		auth.POST("/campaigns/:id/locations", CreateCampaignLocation)
		auth.PUT("/campaign-locations/:id", UpdateCampaignLocation)
	}
	owner := testutil.NewRouterWithUser(routes, 1, "user")
	player := testutil.NewRouterWithUser(routes, 2, "user")
	outsider := testutil.NewRouterWithUser(routes, 3, "user")

	w := testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{"location_id": 1, "relationship": "visited"})
	testutil.AssertStatus(t, w, 201)
	var row1 map[string]any
	testutil.ParseJSON(t, w, &row1)
	row1ID := int64(row1["id"].(float64))
	w = testutil.PostJSON(t, owner, "/api/campaigns/1/locations", map[string]any{"location_id": 2, "relationship": "visited"})
	testutil.AssertStatus(t, w, 201)
	var row2 map[string]any
	testutil.ParseJSON(t, w, &row2)
	row2ID := int64(row2["id"].(float64))

	// Successful retarget by a member returns the new location details.
	w = testutil.PutJSON(t, player, fmt.Sprintf("/api/campaign-locations/%d", row1ID), map[string]any{"location_id": 3})
	testutil.AssertStatus(t, w, 200)
	var updated map[string]any
	testutil.ParseJSON(t, w, &updated)
	if int64(updated["location_id"].(float64)) != 3 || updated["location_name"] != "Baldurs Gate" || updated["location_type"] != "city" || updated["description"] != "Gate city" {
		t.Fatalf("unexpected retarget response: %+v", updated)
	}
	if updated["latitude"].(float64) != 1.5 || updated["longitude"].(float64) != 2.5 {
		t.Fatalf("missing retargeted coordinates: %+v", updated)
	}

	// Duplicate retarget rejected with 409 and no rows modified.
	w = testutil.PutJSON(t, owner, fmt.Sprintf("/api/campaign-locations/%d", row1ID), map[string]any{"location_id": 2})
	testutil.AssertStatus(t, w, 409)
	var loc1, loc2 int64
	if err := db.DB.QueryRow("SELECT location_id FROM campaign_locations WHERE id=?", row1ID).Scan(&loc1); err != nil {
		t.Fatalf("query row1: %v", err)
	}
	if err := db.DB.QueryRow("SELECT location_id FROM campaign_locations WHERE id=?", row2ID).Scan(&loc2); err != nil {
		t.Fatalf("query row2: %v", err)
	}
	if loc1 != 3 || loc2 != 2 {
		t.Fatalf("duplicate retarget modified rows: row1=%d row2=%d", loc1, loc2)
	}

	// Unknown location returns 404 and leaves row unchanged.
	testutil.AssertStatus(t, testutil.PutJSON(t, owner, fmt.Sprintf("/api/campaign-locations/%d", row1ID), map[string]any{"location_id": 999}), 404)
	if err := db.DB.QueryRow("SELECT location_id FROM campaign_locations WHERE id=?", row1ID).Scan(&loc1); err != nil {
		t.Fatalf("query row1 after 404: %v", err)
	}
	if loc1 != 3 {
		t.Fatalf("unknown retarget modified row1: %d", loc1)
	}
	testutil.AssertStatus(t, testutil.PutJSON(t, owner, fmt.Sprintf("/api/campaign-locations/%d", row1ID), map[string]any{"location_id": 0}), 400)

	// Outsider still forbidden.
	testutil.AssertStatus(t, testutil.PutJSON(t, outsider, fmt.Sprintf("/api/campaign-locations/%d", row1ID), map[string]any{"location_id": 1}), 403)
}

func TestCampaignQuestTrackerMetadata(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "admin")
	testutil.SeedCampaign(t, 1, "Quest Tracker", "Party", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/quests", ListCampaignQuests)
		auth.POST("/campaigns/:id/quests", CreateCampaignQuest)
		auth.PUT("/campaign-quests/:id", UpdateCampaignQuest)
	})

	objectives := `[{"text":"Find key","done":false},{"text":"Open gate","done":true}]`
	rewards := "100 gold"
	dueDate := "2026-12-31"
	linkedNPCs := "[1,2,3]"
	linkedLocations := "[4,5]"
	w := testutil.PostJSON(t, r, "/api/campaigns/1/quests", map[string]any{
		"name": "Enriched", "description": "desc", "status": "open", "notes": "n",
		"objectives": objectives, "rewards": rewards, "due_date": dueDate,
		"linked_npc_ids": linkedNPCs, "linked_location_ids": linkedLocations,
	})
	testutil.AssertStatus(t, w, 201)
	var quest map[string]any
	testutil.ParseJSON(t, w, &quest)
	questID := int64(quest["id"].(float64))
	if quest["objectives"] != objectives || quest["rewards"] != rewards || quest["due_date"] != dueDate ||
		quest["linked_npc_ids"] != linkedNPCs || quest["linked_location_ids"] != linkedLocations {
		t.Fatalf("unexpected created quest metadata: %+v", quest)
	}

	// List returns the stored metadata.
	w = testutil.Get(t, r, "/api/campaigns/1/quests")
	testutil.AssertStatus(t, w, 200)
	var list []map[string]any
	testutil.ParseJSON(t, w, &list)
	if len(list) != 1 || list[0]["objectives"] != objectives || list[0]["rewards"] != rewards ||
		list[0]["due_date"] != dueDate || list[0]["linked_npc_ids"] != linkedNPCs ||
		list[0]["linked_location_ids"] != linkedLocations {
		t.Fatalf("unexpected listed quest metadata: %+v", list)
	}

	// Minimal create defaults.
	w = testutil.PostJSON(t, r, "/api/campaigns/1/quests", map[string]any{"name": "Minimal"})
	testutil.AssertStatus(t, w, 201)
	var minimal map[string]any
	testutil.ParseJSON(t, w, &minimal)
	if minimal["objectives"] != "[]" || minimal["linked_npc_ids"] != "[]" || minimal["linked_location_ids"] != "[]" ||
		minimal["rewards"] != "" || minimal["due_date"] != "" {
		t.Fatalf("unexpected default quest metadata: %+v", minimal)
	}

	// Partial update preserves other metadata.
	w = testutil.PutJSON(t, r, fmt.Sprintf("/api/campaign-quests/%d", questID), map[string]any{"rewards": "200 gold"})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &quest)
	if quest["rewards"] != "200 gold" || quest["objectives"] != objectives || quest["due_date"] != dueDate ||
		quest["linked_npc_ids"] != linkedNPCs || quest["linked_location_ids"] != linkedLocations {
		t.Fatalf("partial update changed other metadata: %+v", quest)
	}

	// Full metadata update persists.
	newObjectives := `[{"text":"New objective","done":true}]`
	newDueDate := "2027-01-15"
	w = testutil.PutJSON(t, r, fmt.Sprintf("/api/campaign-quests/%d", questID), map[string]any{
		"objectives": newObjectives, "rewards": "500 gold", "due_date": newDueDate,
		"linked_npc_ids": "[9]", "linked_location_ids": "[8,7]",
	})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &quest)
	if quest["objectives"] != newObjectives || quest["rewards"] != "500 gold" || quest["due_date"] != newDueDate ||
		quest["linked_npc_ids"] != "[9]" || quest["linked_location_ids"] != "[8,7]" {
		t.Fatalf("unexpected updated quest metadata: %+v", quest)
	}
	w = testutil.Get(t, r, "/api/campaigns/1/quests")
	testutil.ParseJSON(t, w, &list)
	found := false
	for _, row := range list {
		if int64(row["id"].(float64)) == questID {
			found = true
			if row["objectives"] != newObjectives || row["rewards"] != "500 gold" || row["due_date"] != newDueDate ||
				row["linked_npc_ids"] != "[9]" || row["linked_location_ids"] != "[8,7]" {
				t.Fatalf("posted update not listed: %+v", row)
			}
		}
	}
	if !found {
		t.Fatalf("updated quest missing from list")
	}

	// Empty JSON-array fields normalize to "[]".
	w = testutil.PutJSON(t, r, fmt.Sprintf("/api/campaign-quests/%d", questID), map[string]any{
		"objectives": "  ", "linked_npc_ids": "", "linked_location_ids": "",
	})
	testutil.AssertStatus(t, w, 200)
	testutil.ParseJSON(t, w, &quest)
	if quest["objectives"] != "[]" || quest["linked_npc_ids"] != "[]" || quest["linked_location_ids"] != "[]" {
		t.Fatalf("empty arrays not normalized: %+v", quest)
	}

	// Invalid payloads return 400 and leave the quest unchanged.
	before := map[string]any{}
	for k, v := range quest {
		before[k] = v
	}
	invalidUpdates := []map[string]any{
		{"objectives": `{"text":"not array"}`},
		{"objectives": `[{"text":123}]`},
		{"objectives": `[{"done":true}]`},
		{"objectives": `not-json`},
		{"linked_npc_ids": `not-json`},
		{"linked_npc_ids": `{"a":1}`},
		{"linked_npc_ids": `[1,"x"]`},
		{"linked_npc_ids": `[null]`},
		{"linked_location_ids": `["bad"]`},
		{"due_date": `31-12-2026`},
		{"due_date": `2026-13-40`},
	}
	for _, body := range invalidUpdates {
		w = testutil.PutJSON(t, r, fmt.Sprintf("/api/campaign-quests/%d", questID), body)
		testutil.AssertStatus(t, w, 400)
	}
	w = testutil.Get(t, r, "/api/campaigns/1/quests")
	testutil.ParseJSON(t, w, &list)
	for _, row := range list {
		if int64(row["id"].(float64)) == questID {
			for _, key := range []string{"objectives", "rewards", "due_date", "linked_npc_ids", "linked_location_ids"} {
				if row[key] != before[key] {
					t.Fatalf("invalid update changed %s: got %v want %v", key, row[key], before[key])
				}
			}
		}
	}

	// Invalid create payloads are rejected too.
	beforeCount := len(list)
	for _, body := range []map[string]any{
		{"name": "Bad", "objectives": `[{"text":1}]`},
		{"name": "Bad", "linked_npc_ids": `[null]`},
		{"name": "Bad", "linked_location_ids": `[1.5]`},
		{"name": "Bad", "due_date": `not-a-date`},
	} {
		testutil.AssertStatus(t, testutil.PostJSON(t, r, "/api/campaigns/1/quests", body), 400)
	}
	w = testutil.Get(t, r, "/api/campaigns/1/quests")
	testutil.ParseJSON(t, w, &list)
	if len(list) != beforeCount {
		t.Fatalf("invalid create changed quest count: got %d want %d", len(list), beforeCount)
	}
}
