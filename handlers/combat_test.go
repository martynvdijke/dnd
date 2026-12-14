package handlers

import (
	"fmt"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
)

func TestCombatEntries(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/combat", CreateCombatEntry)
		auth.GET("/combat", ListCombatEntries)
		auth.PUT("/combat/:id", UpdateCombatEntry)
		auth.DELETE("/combat/:id", DeleteCombatEntry)
		auth.POST("/combat/initiative", RollInitiative)
		auth.POST("/combat/next-turn", NextTurn)
		auth.GET("/combat/current-turn", GetCurrentTurn)
	})

	t.Run("create combat entry returns 201", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat", map[string]any{
			"name": "Goblin", "type": "monster",
			"initiative_roll": 12, "initiative_mod": 2,
			"hp_max": 7, "hp_current": 7, "ac": 15,
		})
		testutil.AssertStatus(t, w, 201)
	})

	t.Run("create without name returns 400", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat", map[string]any{
			"type": "monster", "hp_max": 7,
		})
		if w.Code != 400 {
			t.Fatalf("expected 400 for missing name, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("list returns entries", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/combat")
		testutil.AssertStatus(t, w, 200)
		var entries []any
		testutil.ParseJSON(t, w, &entries)
		if len(entries) < 1 {
			t.Fatal("expected at least 1 combat entry")
		}
	})

	t.Run("update entry hp and ac", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat", map[string]any{
			"name": "Orc", "type": "monster",
			"initiative_roll": 10, "initiative_mod": 1,
			"hp_max": 15, "hp_current": 15, "ac": 13,
		})
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		eid := int64(created["id"].(float64))

		w = testutil.PutJSON(t, r, "/api/combat/"+fmt.Sprintf("%d", eid), map[string]any{
			"name": "Orc Chief", "type": "monster",
			"initiative_roll": 10, "initiative_mod": 3,
			"hp_max": 15, "hp_current": 8, "ac": 15,
			"is_active": true,
		})
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("delete entry returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat", map[string]any{
			"name": "Delete Me", "type": "monster",
			"initiative_roll": 5, "hp_max": 5, "hp_current": 5, "ac": 10,
		})
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		eid := int64(created["id"].(float64))

		w = testutil.Delete(t, r, "/api/combat/"+fmt.Sprintf("%d", eid))
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("get current turn with no entries returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/combat/current-turn")
		testutil.AssertStatus(t, w, 200)
	})
}

func TestCombatInitiative(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCharacter(t, 1, 1, "Combatant", "Elf", "Ranger")

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/combat/initiative", RollInitiative)
	})

	t.Run("roll initiative for character returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat/initiative", map[string]any{
			"character_id": 1,
		})
		testutil.AssertStatus(t, w, 200)
		var result map[string]any
		testutil.ParseJSON(t, w, &result)
		if total, ok := result["total"].(float64); ok {
			if total < 1 || total > 30 {
				t.Fatalf("initiative total %f out of range [1,30]", total)
			}
		}
	})

	t.Run("roll initiative for non-existent character returns 404", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat/initiative", map[string]any{
			"character_id": 99999,
		})
		if w.Code != 404 && w.Code != 400 {
			t.Fatalf("expected 404 or 400 for non-existent character, got %d: %s", w.Code, w.Body.String())
		}
	})
}

func TestCombatNextTurn(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/combat", CreateCombatEntry)
		auth.POST("/combat/next-turn", NextTurn)
	})

	t.Run("next turn with no entries returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/combat/next-turn", nil)
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("next turn cycles through entries", func(t *testing.T) {
		testutil.PostJSON(t, r, "/api/combat", map[string]any{
			"name": "Aragorn", "type": "character",
			"initiative_roll": 20, "hp_max": 30, "hp_current": 30, "ac": 16,
		})
		testutil.PostJSON(t, r, "/api/combat", map[string]any{
			"name": "Goblin", "type": "monster",
			"initiative_roll": 10, "hp_max": 7, "hp_current": 7, "ac": 15,
		})

		for range 3 {
			w := testutil.PostJSON(t, r, "/api/combat/next-turn", nil)
			testutil.AssertStatus(t, w, 200)
		}
	})
}

type combatRowState struct {
	ID             int64
	CampaignID     *int64
	InitiativeRoll int
	TurnOrder      int
	IsActive       bool
}

func fetchCombatState(t *testing.T, id int64) combatRowState {
	t.Helper()
	var s combatRowState
	var active int
	err := db.DB.QueryRow(
		"SELECT id, campaign_id, initiative_roll, turn_order, is_active FROM combat_entries WHERE id=?",
		id,
	).Scan(&s.ID, &s.CampaignID, &s.InitiativeRoll, &s.TurnOrder, &active)
	if err != nil {
		t.Fatalf("fetch combat entry %d: %v", id, err)
	}
	s.IsActive = active == 1
	return s
}

func createCombatFixture(t *testing.T, r *gin.Engine, payload map[string]any) int64 {
	t.Helper()
	w := testutil.PostJSON(t, r, "/api/combat", payload)
	testutil.AssertStatus(t, w, 201)
	var created struct {
		ID int64 `json:"id"`
	}
	testutil.ParseJSON(t, w, &created)
	return created.ID
}

func TestRollCombatInitiativeCampaignScope(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Campaign One", "Party", 1)
	testutil.SeedCampaign(t, 2, "Campaign Two", "Party", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/combat", CreateCombatEntry)
		auth.POST("/combat/roll-initiative", RollCombatInitiative)
	})

	matchingID := createCombatFixture(t, r, map[string]any{
		"name": "Campaign Goblin", "type": "monster",
		"campaign_id": 1, "initiative_mod": 3,
		"hp_max": 7, "hp_current": 7, "ac": 13,
	})
	legacyID := createCombatFixture(t, r, map[string]any{
		"name": "Legacy Hand-Added Goblin", "type": "monster",
		"initiative_mod": 1,
		"hp_max":         7, "hp_current": 7, "ac": 13,
	})
	otherID := createCombatFixture(t, r, map[string]any{
		"name": "Other Campaign Orc", "type": "monster",
		"campaign_id": 2, "initiative_mod": 5,
		"initiative_roll": 50, "turn_order": 9,
		"hp_max": 15, "hp_current": 15, "ac": 14,
	})

	w := testutil.PostJSON(t, r, "/api/combat/roll-initiative", map[string]any{"campaign_id": 1})
	testutil.AssertStatus(t, w, 200)

	var resp struct {
		OK      bool `json:"ok"`
		Entries []struct {
			ID    int64 `json:"id"`
			Total int   `json:"total"`
		} `json:"entries"`
	}
	testutil.ParseJSON(t, w, &resp)
	if !resp.OK {
		t.Fatal("expected ok=true")
	}
	if len(resp.Entries) != 2 {
		t.Fatalf("expected 2 rolled entries (matching + legacy NULL), got %d: %+v", len(resp.Entries), resp.Entries)
	}

	matching := fetchCombatState(t, matchingID)
	legacy := fetchCombatState(t, legacyID)
	other := fetchCombatState(t, otherID)

	// d20 + 3 => [4,23]; d20 + 1 => [2,21].
	if matching.InitiativeRoll < 4 || matching.InitiativeRoll > 23 {
		t.Fatalf("matching entry roll %d out of range [4,23]", matching.InitiativeRoll)
	}
	if legacy.InitiativeRoll < 2 || legacy.InitiativeRoll > 21 {
		t.Fatalf("legacy NULL-campaign entry roll %d out of range [2,21]", legacy.InitiativeRoll)
	}
	if matching.TurnOrder == 0 || legacy.TurnOrder == 0 {
		t.Fatalf("expected turn_order to be set: matching=%d legacy=%d", matching.TurnOrder, legacy.TurnOrder)
	}
	if matching.TurnOrder == legacy.TurnOrder {
		t.Fatalf("expected distinct turn orders, got both %d", matching.TurnOrder)
	}
	// Higher roll gets turn_order 1.
	if matching.InitiativeRoll > legacy.InitiativeRoll && matching.TurnOrder != 1 {
		t.Fatalf("higher roll should be turn_order 1: matching=%+v legacy=%+v", matching, legacy)
	}
	if legacy.InitiativeRoll > matching.InitiativeRoll && legacy.TurnOrder != 1 {
		t.Fatalf("higher roll should be turn_order 1: matching=%+v legacy=%+v", matching, legacy)
	}
	for _, e := range resp.Entries {
		if e.ID == otherID {
			t.Fatalf("other-campaign entry %d was rolled in scoped request", otherID)
		}
		if e.ID == matchingID && e.Total != matching.InitiativeRoll {
			t.Fatalf("response total %d != stored roll %d for matching entry", e.Total, matching.InitiativeRoll)
		}
		if e.ID == legacyID && e.Total != legacy.InitiativeRoll {
			t.Fatalf("response total %d != stored roll %d for legacy entry", e.Total, legacy.InitiativeRoll)
		}
	}

	if other.InitiativeRoll != 50 {
		t.Fatalf("expected other-campaign roll untouched at 50, got %d", other.InitiativeRoll)
	}
	if other.TurnOrder != 9 {
		t.Fatalf("expected other-campaign turn_order untouched at 9, got %d", other.TurnOrder)
	}
}

func TestRollCombatInitiativeNoCampaignRollsAllActive(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Campaign One", "Party", 1)
	testutil.SeedCampaign(t, 2, "Campaign Two", "Party", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/combat", CreateCombatEntry)
		auth.POST("/combat/roll-initiative", RollCombatInitiative)
	})

	ids := []int64{
		createCombatFixture(t, r, map[string]any{
			"name": "C1", "type": "monster", "campaign_id": 1, "initiative_mod": 0,
			"hp_max": 5, "hp_current": 5, "ac": 10,
		}),
		createCombatFixture(t, r, map[string]any{
			"name": "Legacy", "type": "monster", "initiative_mod": 0,
			"hp_max": 5, "hp_current": 5, "ac": 10,
		}),
		createCombatFixture(t, r, map[string]any{
			"name": "C2", "type": "monster", "campaign_id": 2, "initiative_mod": 0,
			"hp_max": 5, "hp_current": 5, "ac": 10,
		}),
	}

	w := testutil.PostJSON(t, r, "/api/combat/roll-initiative", map[string]any{})
	testutil.AssertStatus(t, w, 200)

	orders := map[int]bool{}
	for _, id := range ids {
		state := fetchCombatState(t, id)
		if state.InitiativeRoll < 1 || state.InitiativeRoll > 20 {
			t.Fatalf("entry %d roll %d out of range [1,20]", id, state.InitiativeRoll)
		}
		if state.TurnOrder < 1 || state.TurnOrder > len(ids) {
			t.Fatalf("entry %d turn_order %d out of range [1,%d]", id, state.TurnOrder, len(ids))
		}
		if orders[state.TurnOrder] {
			t.Fatalf("duplicate turn_order %d", state.TurnOrder)
		}
		orders[state.TurnOrder] = true
	}
}

func TestCombatConcurrentSafety(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/combat", ListCombatEntries)
		auth.POST("/combat", CreateCombatEntry)
		auth.POST("/combat/initiative", RollInitiative)
		auth.POST("/combat/next-turn", NextTurn)
	})

	for i := range 3 {
		testutil.PostJSON(t, r, fmt.Sprintf("/api/combat"), map[string]any{
			"name": fmt.Sprintf("Fighter%d", i), "type": "character",
			"initiative_roll": 20 - i, "hp_max": 30, "hp_current": 30, "ac": 16,
		})
	}
	testutil.PostJSON(t, r, "/api/combat/initiative", nil)

	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			rr := testutil.PostJSON(t, r, "/api/combat/next-turn", nil)
			if rr.Code != 200 {
				t.Errorf("concurrent next-turn failed: %d", rr.Code)
			}
			rr = testutil.Get(t, r, "/api/combat")
			if rr.Code != 200 {
				t.Errorf("concurrent list failed: %d", rr.Code)
			}
		})
	}
	wg.Wait()
}
