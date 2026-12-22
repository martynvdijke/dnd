package handlers

import (
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"villum/db"
	"villum/handlers/testutil"
)

func TestListCampaignNPCs(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Camp", "P", 1)
	testutil.SeedNPC(t, 5, "Mordenkainen", "Human", "Wizard")
	db.DB.Exec("INSERT INTO campaign_npcs(campaign_id,npc_id,role,notes) VALUES(1,5,'ally','notes')")
	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/npcs", ListCampaignNPCs)
	})
	w := testutil.Get(t, r, "/api/campaigns/1/npcs")
	testutil.AssertStatus(t, w, 200)
}

func TestLinkNPCCampaign(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Camp", "P", 1)
	testutil.SeedNPC(t, 6, "Tasha", "Human", "Witch")
	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/campaigns/:id/npcs", LinkNPCCampaign)
	})
	t.Run("success", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/npcs", map[string]any{"npc_id": 6, "role": "ally"})
		testutil.AssertStatus(t, w, 201)
	})
	t.Run("duplicate", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/npcs", map[string]any{"npc_id": 6, "role": "ally"})
		if w.Code != 409 {
			t.Fatalf("want 409 got %d %s", w.Code, w.Body.String())
		}
	})
	t.Run("bad json", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/npcs", "bad")
		if w.Code != 400 {
			t.Fatalf("want 400 got %d", w.Code)
		}
	})
}

func TestUpdateCampaignNPC(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Camp", "P", 1)
	testutil.SeedNPC(t, 7, "Vecna", "Lich", "Wizard")
	db.DB.Exec("INSERT INTO campaign_npcs(id,campaign_id,npc_id,role) VALUES(10,1,7,'enemy')")
	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.PUT("/campaign-npcs/:id", UpdateCampaignNPC)
	})
	t.Run("success", func(t *testing.T) {
		w := testutil.PutJSON(t, r, "/api/campaign-npcs/10", map[string]any{"role": "ally", "notes": "hi"})
		testutil.AssertStatus(t, w, 200)
	})
	t.Run("bad json", func(t *testing.T) {
		w := testutil.PutJSON(t, r, "/api/campaign-npcs/10", "bad")
		if w.Code != 400 {
			t.Fatalf("want 400 got %d", w.Code)
		}
	})
}

func TestUnlinkCampaignNPC(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Camp", "P", 1)
	testutil.SeedNPC(t, 8, "Strahd", "Vampire", "Wizard")
	db.DB.Exec("INSERT INTO campaign_npcs(id,campaign_id,npc_id) VALUES(11,1,8)")
	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.DELETE("/campaign-npcs/:id", UnlinkCampaignNPC)
	})
	w := testutil.Delete(t, r, "/api/campaign-npcs/11")
	testutil.AssertStatus(t, w, 200)
}

func TestCreateAndLinkCampaignNPC(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Camp", "P", 1)
	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/campaigns/:id/npcs/create-and-link", CreateAndLinkCampaignNPC)
	})
	t.Run("success", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/npcs/create-and-link", map[string]any{"name": "NewNPC", "race": "Elf", "class": "Rogue", "role": "ally"})
		testutil.AssertStatus(t, w, 201)
	})
	t.Run("bad json", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/npcs/create-and-link", "bad")
		if w.Code != 400 {
			t.Fatalf("want 400 got %d", w.Code)
		}
	})
}

func TestCampaignNPCAuthorizationAndOwnership(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "dm", "user")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedUser(t, 4, "otherdm", "user")
	testutil.SeedCampaign(t, 1, "Camp", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	testutil.SeedNPC(t, 20, "Mordenkainen", "Human", "Wizard")
	if _, err := db.DB.Exec(
		"INSERT INTO npcs(id, user_id, name, race, class, description) VALUES(21, 4, 'OtherNPC', 'Elf', 'Fighter', '')",
	); err != nil {
		t.Fatalf("seed other npc: %v", err)
	}

	routes := func(auth *gin.RouterGroup) {
		auth.GET("/campaigns/:id/npcs", ListCampaignNPCs)
		auth.POST("/campaigns/:id/npcs", LinkNPCCampaign)
		auth.PUT("/campaign-npcs/:id", UpdateCampaignNPC)
		auth.DELETE("/campaign-npcs/:id", UnlinkCampaignNPC)
		auth.POST("/campaigns/:id/npcs/create-and-link", CreateAndLinkCampaignNPC)
	}
	dm := testutil.NewRouterWithUser(routes, 1, "user")
	player := testutil.NewRouterWithUser(routes, 2, "user")
	outsider := testutil.NewRouterWithUser(routes, 3, "user")

	// Validation and ownership on link.
	testutil.AssertStatus(t, testutil.PostJSON(t, dm, "/api/campaigns/1/npcs", map[string]any{"npc_id": 0}), 400)
	testutil.AssertStatus(t, testutil.PostJSON(t, dm, "/api/campaigns/1/npcs", map[string]any{"npc_id": 9999}), 404)
	testutil.AssertStatus(t, testutil.PostJSON(t, dm, "/api/campaigns/1/npcs", map[string]any{"npc_id": 21}), 403)

	// DM links own NPC.
	w := testutil.PostJSON(t, dm, "/api/campaigns/1/npcs", map[string]any{"npc_id": 20, "role": "ally", "notes": "n"})
	testutil.AssertStatus(t, w, 201)
	var linkResp map[string]any
	testutil.ParseJSON(t, w, &linkResp)
	linkID := int64(linkResp["id"].(float64))
	// Duplicate link conflicts.
	w = testutil.PostJSON(t, dm, "/api/campaigns/1/npcs", map[string]any{"npc_id": 20})
	testutil.AssertStatus(t, w, 409)

	// Outsider denied everywhere.
	testutil.AssertStatus(t, testutil.Get(t, outsider, "/api/campaigns/1/npcs"), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, outsider, "/api/campaigns/1/npcs", map[string]any{"npc_id": 20}), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, outsider, functionID(linkID), map[string]any{"role": "x"}), 403)
	testutil.AssertStatus(t, testutil.Delete(t, outsider, functionID(linkID)), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, outsider, "/api/campaigns/1/npcs/create-and-link", map[string]any{"name": "X"}), 403)

	// Player member can list but not mutate.
	w = testutil.Get(t, player, "/api/campaigns/1/npcs")
	testutil.AssertStatus(t, w, 200)
	var listed []map[string]any
	testutil.ParseJSON(t, w, &listed)
	if len(listed) != 1 || listed[0]["npc_name"] != "Mordenkainen" || listed[0]["npc_race"] != "Human" || listed[0]["npc_class"] != "Wizard" {
		t.Fatalf("unexpected campaign npc list: %+v", listed)
	}
	testutil.AssertStatus(t, testutil.PostJSON(t, player, "/api/campaigns/1/npcs", map[string]any{"npc_id": 20}), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, player, functionID(linkID), map[string]any{"role": "x"}), 403)
	testutil.AssertStatus(t, testutil.Delete(t, player, functionID(linkID)), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, player, "/api/campaigns/1/npcs/create-and-link", map[string]any{"name": "X"}), 403)

	// DM updates link; missing link 404.
	testutil.AssertStatus(t, testutil.PutJSON(t, dm, functionID(linkID), map[string]any{"role": "enemy", "notes": "updated"}), 200)
	testutil.AssertStatus(t, testutil.PutJSON(t, dm, "/api/campaign-npcs/9999", map[string]any{"role": "x"}), 404)

	// DM creates and links an NPC owned by themselves.
	w = testutil.PostJSON(t, dm, "/api/campaigns/1/npcs/create-and-link", map[string]any{
		"name": "CreatedNPC", "race": "Elf", "class": "Rogue", "description": "desc", "role": "contact",
	})
	testutil.AssertStatus(t, w, 201)
	var created map[string]any
	testutil.ParseJSON(t, w, &created)
	npcID := int64(created["npc_id"].(float64))
	newLinkID := int64(created["link_id"].(float64))
	var owner int64
	if err := db.DB.QueryRow("SELECT user_id FROM npcs WHERE id=?", npcID).Scan(&owner); err != nil {
		t.Fatalf("query created npc: %v", err)
	}
	if owner != 1 {
		t.Fatalf("created npc owner = %d, want 1", owner)
	}
	var createdLinkCampaign, createdLinkNPC int64
	if err := db.DB.QueryRow("SELECT campaign_id, npc_id FROM campaign_npcs WHERE id=?", newLinkID).Scan(&createdLinkCampaign, &createdLinkNPC); err != nil {
		t.Fatalf("query created link: %v", err)
	}
	if createdLinkCampaign != 1 || createdLinkNPC != npcID {
		t.Fatalf("created link = (%d,%d), want (1,%d)", createdLinkCampaign, createdLinkNPC, npcID)
	}

	// Missing authenticated user must not fall back to user 1.
	before := testutil.CountRows(t, "npcs")
	noUser := testutil.NewRouterWithUser(routes, 0, "admin")
	testutil.AssertStatus(t, testutil.PostJSON(t, noUser, "/api/campaigns/1/npcs/create-and-link", map[string]any{"name": "NoOwner"}), 401)
	if after := testutil.CountRows(t, "npcs"); after != before {
		t.Fatalf("npcs created without authenticated user: before=%d after=%d", before, after)
	}

	// DM unlinks; missing link 404; NPC persists.
	testutil.AssertStatus(t, testutil.Delete(t, dm, "/api/campaign-npcs/9999"), 404)
	testutil.AssertStatus(t, testutil.Delete(t, dm, functionID(linkID)), 200)
	testutil.AssertStatus(t, testutil.Delete(t, dm, functionID(linkID)), 404)
	if n := testutil.CountRows(t, "npcs"); n != 3 {
		t.Fatalf("npcs count after unlink = %d, want 3", n)
	}
}

func functionID(id int64) string {
	return "/api/campaign-npcs/" + strconv.FormatInt(id, 10)
}
