package handlers

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
)

func TestCampaignsCRUD(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedUser(t, 2, "player1", "user")

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/campaigns", CreateCampaign)
		auth.GET("/campaigns", ListCampaigns)
		auth.PUT("/campaigns/:id", UpdateCampaign)
		auth.DELETE("/campaigns/:id", DeleteCampaign)
	})

	t.Run("create campaign returns 201", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns", map[string]any{
			"name": "Curse of Strahd", "party_name": "The Dawnbringers",
			"description": "Ravenloft campaign",
		})
		testutil.AssertStatus(t, w, 201)
		var data map[string]any
		testutil.ParseJSON(t, w, &data)
		testutil.AssertField(t, data, "name", "Curse of Strahd")
		testutil.AssertField(t, data, "party_name", "The Dawnbringers")
	})

	t.Run("create campaign with empty name returns 400", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns", map[string]any{
			"name": "",
		})
		if w.Code != 400 {
			t.Fatalf("expected 400 for empty name, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("list campaigns returns created campaigns", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/campaigns")
		testutil.AssertStatus(t, w, 200)
		var camps []any
		testutil.ParseJSON(t, w, &camps)
		if len(camps) < 1 {
			t.Fatal("expected at least 1 campaign")
		}
	})

	t.Run("update campaign returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns", map[string]any{
			"name": "Update Test", "party_name": "Party",
		})
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		cid := int64(created["id"].(float64))

		w = testutil.PutJSON(t, r, fmt.Sprintf("/api/campaigns/%d", cid), map[string]any{
			"name": "Updated Name", "party_name": "Updated Party",
			"description": "Updated",
		})
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("delete campaign returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns", map[string]any{
			"name": "Delete Me", "party_name": "Temp",
		})
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		cid := int64(created["id"].(float64))

		w = testutil.Delete(t, r, fmt.Sprintf("/api/campaigns/%d", cid))
		testutil.AssertStatus(t, w, 200)
	})
}

func TestCampaignMembers(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedUser(t, 2, "member1", "user")
	testutil.SeedCampaign(t, 1, "Member Test", "Test Party", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/members", ListCampaignMembers)
		auth.POST("/campaigns/:id/members", AddCampaignMember)
		auth.PUT("/campaigns/:id/members/:userId", SetCampaignMemberRole)
		auth.DELETE("/campaigns/:id/members/:userId", RemoveCampaignMember)
	})

	t.Run("list members includes owner", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/campaigns/1/members")
		testutil.AssertStatus(t, w, 200)
		var members []any
		testutil.ParseJSON(t, w, &members)
		if len(members) < 1 {
			t.Fatal("expected at least owner in members")
		}
	})

	t.Run("add member returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/members", map[string]any{
			"username": "member1",
		})
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("add non-existent user returns 404", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/members", map[string]any{
			"username": "nonexistent_user",
		})
		if w.Code != 404 {
			t.Fatalf("expected 404 for non-existent user, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("change member role returns 200", func(t *testing.T) {
		w := testutil.PutJSON(t, r, "/api/campaigns/1/members/2", map[string]any{
			"role": "dm",
		})
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("remove member returns 200", func(t *testing.T) {
		// First get the member's user_id from the list
		w := testutil.Get(t, r, "/api/campaigns/1/members")
		var members []map[string]any
		testutil.ParseJSON(t, w, &members)
		var targetID float64
		for _, m := range members {
			if m["username"] == "member1" {
				targetID = m["user_id"].(float64)
				break
			}
		}
		if targetID == 0 {
			t.Skip("member1 not found, skipping")
		}
		w = testutil.Delete(t, r, fmt.Sprintf("/api/campaigns/1/members/%d", int64(targetID)))
		testutil.AssertStatus(t, w, 200)
	})
}

func TestCampaignRemovesCharacterMemberships(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	// Create campaign with character assigned
	testutil.SeedCampaign(t, 1, "Delete Campaign", "Party", 1)
	testutil.SeedCharacter(t, 1, 1, "Temp Member", "Gnome", "Wizard")

	// Assign character to campaign via membership
	_, err := db.DB.Exec("INSERT INTO campaign_characters(campaign_id, character_id) VALUES(1, 1)")
	if err != nil {
		t.Fatalf("assign char to campaign: %v", err)
	}

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.DELETE("/campaigns/:id", DeleteCampaign)
	})

	t.Run("delete campaign removes character memberships", func(t *testing.T) {
		w := testutil.Delete(t, r, "/api/campaigns/1")
		testutil.AssertStatus(t, w, 200)

		var count int
		_ = db.DB.QueryRow("SELECT COUNT(*) FROM campaign_characters WHERE character_id = 1").Scan(&count)
		if count != 0 {
			t.Fatalf("expected no memberships after campaign delete, got %d", count)
		}
	})
}

func TestCampaignMonsterRoster(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Roster Campaign", "Tester Party", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/htmx/campaigns/:id/monster-roster", HtmxCampaignMonsterRoster)
		auth.POST("/htmx/campaigns/:id/monster-roster", HtmxAddCampaignMonster)
		auth.DELETE("/htmx/campaigns/:id/monster-roster/:rid", HtmxRemoveCampaignMonster)
	})

	t.Run("list roster returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/htmx/campaigns/1/monster-roster")
		testutil.AssertStatus(t, w, 200)
		if len(w.Body.String()) == 0 {
			t.Fatal("expected non-empty HTML response")
		}
	})

	t.Run("add monster returns 200", func(t *testing.T) {
		// HTMX handler uses PostForm, so send URL-encoded form data
		// compendium_monster_id is NOT NULL in the schema, so use a seeded compendium monster
		w := testutil.PostForm(t, r, "/api/htmx/campaigns/1/monster-roster", map[string]string{
			"compendium_monster_id": "1",
		})
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("remove monster returns 200", func(t *testing.T) {
		// Seed a roster entry directly
		// Need to provide compendium_monster_id since it's NOT NULL
		_, err := db.DB.Exec(`INSERT INTO campaign_monster_roster(id, campaign_id, compendium_monster_id, name)
			VALUES(2, 1, 1, 'Test Monster')`)
		if err != nil {
			t.Fatalf("seed roster: %v", err)
		}
		w := testutil.Delete(t, r, "/api/htmx/campaigns/1/monster-roster/2")
		testutil.AssertStatus(t, w, 200)
	})
}

func TestCampaignAuthorization(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "user")
	testutil.SeedUser(t, 2, "intruder", "user")
	testutil.SeedCampaign(t, 1, "Private Campaign", "Secret", 1)

	t.Run("non-owner cannot delete campaign", func(t *testing.T) {
		r := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
			auth.DELETE("/campaigns/:id", DeleteCampaign)
		}, 2, "user")

		w := testutil.Delete(t, r, "/api/campaigns/1")
		if w.Code != 403 {
			t.Fatalf("expected 403 for non-owner delete, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("admin can delete any campaign", func(t *testing.T) {
		r := testutil.NewRouter(func(auth *gin.RouterGroup) {
			auth.DELETE("/campaigns/:id", DeleteCampaign)
		})

		w := testutil.Delete(t, r, "/api/campaigns/1")
		testutil.AssertStatus(t, w, 200)
	})
}

func TestDeleteCampaignRemovesAllDependentRecords(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "owner", "user")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedCampaign(t, 1, "Cascade Camp", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	testutil.SeedCharacter(t, 10, 1, "Hero", "Human", "Fighter")
	testutil.SeedNPC(t, 5, "Morden", "Human", "Wizard")

	seedStatements := []string{
		"INSERT INTO campaign_maps(id,campaign_id,name) VALUES(1,1,'Map')",
		"INSERT INTO campaign_map_pins(id,map_id,name) VALUES(1,1,'Pin')",
		"INSERT INTO locations(id,user_id,name,type) VALUES(1,1,'Waterdeep','city')",
		"INSERT INTO campaign_locations(id,campaign_id,location_id,relationship) VALUES(1,1,1,'current')",
		"INSERT INTO campaign_quests(id,campaign_id,name,status) VALUES(1,1,'Quest','open')",
		"INSERT INTO campaign_notes(id,campaign_id,title,content) VALUES(1,1,'Note','body')",
		"INSERT INTO campaign_timeline_events(id,campaign_id,title,event_date) VALUES(1,1,'Event','2026-01-01')",
		"INSERT INTO campaign_calendar_events(id,campaign_id,title,event_date) VALUES(1,1,'Cal','2026-01-01')",
		"INSERT INTO campaign_recaps(id,campaign_id,title,content) VALUES(1,1,'Recap','text')",
		"INSERT INTO campaign_wiki_pages(id,campaign_id,user_id,parent_id,title) VALUES(1,1,1,NULL,'Parent'),(2,1,1,1,'Child')",
		"INSERT INTO campaign_knowledges(id,campaign_id,title,content) VALUES(1,1,'Knowledge','secret')",
		"INSERT INTO campaign_knowledge_known_bys(knowledge_id,character_id) VALUES(1,10)",
		"INSERT INTO campaign_characters(campaign_id,character_id) VALUES(1,10)",
		"INSERT INTO campaign_npcs(campaign_id,npc_id) VALUES(1,5)",
	}
	for _, stmt := range seedStatements {
		if _, err := db.DB.Exec(stmt); err != nil {
			t.Fatalf("seed %q: %v", stmt, err)
		}
	}

	r := testutil.NewRouterWithUser(func(auth *gin.RouterGroup) {
		auth.DELETE("/campaigns/:id", DeleteCampaign)
	}, 1, "user")
	w := testutil.Delete(t, r, "/api/campaigns/1")
	testutil.AssertStatus(t, w, 200)

	checks := map[string]string{
		"campaigns":                    "SELECT COUNT(*) FROM campaigns WHERE id=1",
		"campaign_map_pins":            "SELECT COUNT(*) FROM campaign_map_pins",
		"campaign_maps":                "SELECT COUNT(*) FROM campaign_maps WHERE campaign_id=1",
		"campaign_locations":           "SELECT COUNT(*) FROM campaign_locations WHERE campaign_id=1",
		"campaign_quests":              "SELECT COUNT(*) FROM campaign_quests WHERE campaign_id=1",
		"campaign_notes":               "SELECT COUNT(*) FROM campaign_notes WHERE campaign_id=1",
		"campaign_members":             "SELECT COUNT(*) FROM campaign_members WHERE campaign_id=1",
		"campaign_characters":          "SELECT COUNT(*) FROM campaign_characters WHERE campaign_id=1",
		"campaign_timeline_events":     "SELECT COUNT(*) FROM campaign_timeline_events WHERE campaign_id=1",
		"campaign_calendar_events":     "SELECT COUNT(*) FROM campaign_calendar_events WHERE campaign_id=1",
		"campaign_recaps":              "SELECT COUNT(*) FROM campaign_recaps WHERE campaign_id=1",
		"campaign_wiki_pages":          "SELECT COUNT(*) FROM campaign_wiki_pages WHERE campaign_id=1",
		"campaign_knowledges":          "SELECT COUNT(*) FROM campaign_knowledges WHERE campaign_id=1",
		"campaign_knowledge_known_bys": "SELECT COUNT(*) FROM campaign_knowledge_known_bys",
		"campaign_npcs":                "SELECT COUNT(*) FROM campaign_npcs WHERE campaign_id=1",
	}
	for table, query := range checks {
		var count int
		if err := db.DB.QueryRow(query).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Errorf("%s rows remaining = %d, want 0", table, count)
		}
	}
}
