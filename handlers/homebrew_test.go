package handlers

import (
	"testing"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
)

func newHomebrewRouter() *gin.Engine {
	return testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/homebrew/:type", CreateHomebrewContent)
		auth.GET("/homebrew/:type", ListHomebrewContent)
		auth.PUT("/homebrew/:type/:id", UpdateHomebrewContent)
		auth.DELETE("/homebrew/:type/:id", DeleteHomebrewContent)
	})
}

func TestHomebrewCRUD(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	types := []string{"races", "classes", "spells", "feats", "backgrounds", "equipment", "monsters"}

	for _, ctype := range types {
		t.Run(ctype+" full cycle", func(t *testing.T) {
			testutil.NewDB(t)
			defer testutil.CloseDB(t)
			testutil.SeedUser(t, 1, "admin", "admin")

			r := newHomebrewRouter()

			body := map[string]any{"name": "Test " + ctype}
			if ctype == "races" {
				body["speed"] = 30
				body["size"] = "Medium"
			}
			if ctype == "spells" {
				body["level"] = 1
				body["school"] = "Evocation"
			}
			if ctype == "monsters" {
				body["type"] = "humanoid"
				body["size"] = "Medium"
				body["ac"] = 12
				body["hp"] = 7
				body["str"] = 8
				body["dex"] = 14
				body["con"] = 10
				body["int_"] = 10
				body["wis"] = 8
				body["cha"] = 8
				body["cr"] = "1/4"
			}

			w := testutil.PostJSON(t, r, "/api/homebrew/"+ctype, body)
			testutil.AssertStatus(t, w, 201)
			var entry map[string]any
			testutil.ParseJSON(t, w, &entry)
			eid := int(entry["id"].(float64))
			if src, ok := entry["source"]; !ok || src != "homebrew" {
				t.Fatalf("expected source=homebrew, got %v", src)
			}
			if hb, ok := entry["is_homebrew"]; !ok || hb != true {
				t.Fatalf("expected is_homebrew=true, got %v", hb)
			}
			if entry["name"] != "Test "+ctype {
				t.Fatalf("expected created row name, got %v", entry["name"])
			}

			w = testutil.Get(t, r, "/api/homebrew/"+ctype)
			testutil.AssertStatus(t, w, 200)
			var items []any
			testutil.ParseJSON(t, w, &items)
			if len(items) < 1 {
				t.Fatal("expected at least 1 item")
			}
			found := false
			for _, raw := range items {
				item, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				if int(item["id"].(float64)) == eid {
					found = true
					if item["source"] != "homebrew" || item["is_homebrew"] != true {
						t.Fatalf("list item missing homebrew markers: %+v", item)
					}
					if ctype == "monsters" && item["int_"] != float64(10) {
						t.Fatalf("expected monster int_=10, got %v", item["int_"])
					}
				}
			}
			if !found {
				t.Fatalf("created row %d not visible in list", eid)
			}

			w = testutil.PutJSON(t, r, "/api/homebrew/"+ctype+"/"+itoa(eid), map[string]any{
				"name": "Updated " + ctype,
			})
			testutil.AssertStatus(t, w, 200)
			var updated map[string]any
			testutil.ParseJSON(t, w, &updated)
			if updated["name"] != "Updated "+ctype {
				t.Fatalf("expected updated name, got %v", updated["name"])
			}
			if updated["source"] != "homebrew" {
				t.Fatalf("expected update to keep source=homebrew, got %v", updated["source"])
			}

			w = testutil.Delete(t, r, "/api/homebrew/"+ctype+"/"+itoa(eid))
			testutil.AssertStatus(t, w, 200)
		})
	}
}

func TestHomebrewEdgeCases(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	r := newHomebrewRouter()

	t.Run("invalid type returns 400", func(t *testing.T) {
		cases := []struct {
			method string
			path   string
		}{
			{"GET", "/api/homebrew/invalid"},
			{"POST", "/api/homebrew/invalid"},
			{"PUT", "/api/homebrew/invalid/1"},
			{"DELETE", "/api/homebrew/invalid/1"},
		}
		for _, tc := range cases {
			var w = testutil.Get(t, r, tc.path)
			if tc.method == "POST" {
				w = testutil.PostJSON(t, r, tc.path, map[string]any{"name": "x"})
			} else if tc.method == "PUT" {
				w = testutil.PutJSON(t, r, tc.path, map[string]any{"name": "x"})
			} else if tc.method == "DELETE" {
				w = testutil.Delete(t, r, tc.path)
			}
			if w.Code != 400 {
				t.Fatalf("%s %s: expected 400 for invalid type, got %d: %s", tc.method, tc.path, w.Code, w.Body.String())
			}
		}
	})

	t.Run("empty name and unknown create columns return 400", func(t *testing.T) {
		badPayloads := []map[string]any{
			{},
			{"name": ""},
			{"name": "   "},
			{"name": 123},
			{"name": "Valid", "unknown_col": "x"},
			{"name": "Valid", "name; DROP TABLE compendium_races--": "x"},
			{"name": "Valid", "id": 1},
		}
		for _, body := range badPayloads {
			w := testutil.PostJSON(t, r, "/api/homebrew/races", body)
			if w.Code != 400 {
				t.Fatalf("expected 400 for create payload %+v, got %d: %s", body, w.Code, w.Body.String())
			}
		}
	})

	t.Run("system defaults and validation", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/homebrew/races", map[string]any{"name": "Default System Race"})
		testutil.AssertStatus(t, w, 201)
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		if created["system"] != "dnd5e" {
			t.Fatalf("expected default system=dnd5e, got %v", created["system"])
		}

		w = testutil.PostJSON(t, r, "/api/homebrew/races", map[string]any{"name": "Bad System Race", "system": "pathfinder"})
		if w.Code != 400 {
			t.Fatalf("expected 400 for invalid system, got %d: %s", w.Code, w.Body.String())
		}

		w = testutil.PostJSON(t, r, "/api/homebrew/monsters", map[string]any{"name": "No System Monster", "system": "dnd5e"})
		if w.Code != 400 {
			t.Fatalf("expected 400 for system on monsters (no column), got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("unknown column on update rejected and row unchanged", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/homebrew/races", map[string]any{"name": "Safe Race"})
		testutil.AssertStatus(t, w, 201)
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		id := itoa(int(created["id"].(float64)))

		w = testutil.PutJSON(t, r, "/api/homebrew/races/"+id, map[string]any{
			"name":           "Changed Race",
			"bogus_column":   "x",
			"source = 'srd'": "x",
		})
		if w.Code != 400 {
			t.Fatalf("expected 400 for unknown update column, got %d: %s", w.Code, w.Body.String())
		}

		w = testutil.Get(t, r, "/api/homebrew/races")
		testutil.AssertStatus(t, w, 200)
		var items []map[string]any
		testutil.ParseJSON(t, w, &items)
		for _, item := range items {
			if int(item["id"].(float64)) == int(created["id"].(float64)) {
				if item["name"] != "Safe Race" {
					t.Fatalf("row changed despite rejected update: %v", item["name"])
				}
			}
		}
	})

	t.Run("update validates name and forces source homebrew", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/homebrew/races", map[string]any{"name": "Source Race", "source": "srd"})
		testutil.AssertStatus(t, w, 201)
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		if created["source"] != "homebrew" {
			t.Fatalf("expected forced source=homebrew, got %v", created["source"])
		}
		id := itoa(int(created["id"].(float64)))

		w = testutil.PutJSON(t, r, "/api/homebrew/races/"+id, map[string]any{"name": "  "})
		if w.Code != 400 {
			t.Fatalf("expected 400 for empty update name, got %d: %s", w.Code, w.Body.String())
		}

		w = testutil.PutJSON(t, r, "/api/homebrew/races/"+id, map[string]any{
			"name":   "Source Race Renamed",
			"source": "srd",
		})
		testutil.AssertStatus(t, w, 200)
		var updated map[string]any
		testutil.ParseJSON(t, w, &updated)
		if updated["source"] != "homebrew" {
			t.Fatalf("expected update to force source=homebrew, got %v", updated["source"])
		}
		if updated["name"] != "Source Race Renamed" {
			t.Fatalf("expected renamed row, got %v", updated["name"])
		}
	})

	t.Run("monster int alias maps to int_ column", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/homebrew/monsters", map[string]any{
			"name": "Alias Goblin", "type": "humanoid", "int": 12,
		})
		testutil.AssertStatus(t, w, 201)
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		if created["int_"] != float64(12) {
			t.Fatalf("expected int_=12 from int alias, got %v", created["int_"])
		}
	})

	t.Run("id not found returns 404", func(t *testing.T) {
		w := testutil.PutJSON(t, r, "/api/homebrew/races/99999", map[string]any{"name": "Ghost"})
		if w.Code != 404 {
			t.Fatalf("expected 404 updating missing row, got %d: %s", w.Code, w.Body.String())
		}
		w = testutil.Delete(t, r, "/api/homebrew/races/99999")
		if w.Code != 404 {
			t.Fatalf("expected 404 deleting missing row, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("non-homebrew row cannot be updated or deleted", func(t *testing.T) {
		if _, err := db.DB.Exec(`INSERT INTO compendium_races(name, source) VALUES('SRD Race', 'srd')`); err != nil {
			t.Fatalf("seed srd race: %v", err)
		}
		var id int
		if err := db.DB.QueryRow(`SELECT id FROM compendium_races WHERE name='SRD Race'`).Scan(&id); err != nil {
			t.Fatalf("lookup srd race: %v", err)
		}
		w := testutil.PutJSON(t, r, "/api/homebrew/races/"+itoa(id), map[string]any{"name": "Hijacked"})
		if w.Code != 404 {
			t.Fatalf("expected 404 updating srd row, got %d: %s", w.Code, w.Body.String())
		}
		w = testutil.Delete(t, r, "/api/homebrew/races/"+itoa(id))
		if w.Code != 404 {
			t.Fatalf("expected 404 deleting srd row, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("delete twice returns 404 on second call", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/homebrew/feats", map[string]any{"name": "Delete Twice Feat"})
		testutil.AssertStatus(t, w, 201)
		var created map[string]any
		testutil.ParseJSON(t, w, &created)
		id := itoa(int(created["id"].(float64)))

		w = testutil.Delete(t, r, "/api/homebrew/feats/"+id)
		testutil.AssertStatus(t, w, 200)
		w = testutil.Delete(t, r, "/api/homebrew/feats/"+id)
		if w.Code != 404 {
			t.Fatalf("expected 404 on second delete, got %d: %s", w.Code, w.Body.String())
		}
	})
}
