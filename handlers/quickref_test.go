package handlers

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/handlers/testutil"
)

func TestQuickReference(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/quickref", GetQuickReference)
	})

	type sectionDef struct {
		key   string
		title string
	}
	expectedSections := []sectionDef{
		{"conditions", "Conditions"},
		{"actions", "Combat Actions"},
		{"damage-types", "Damage Types"},
		{"skills", "Skills"},
		{"cover", "Cover"},
		{"vision-light", "Vision & Light"},
		{"travel", "Travel"},
		{"resting", "Resting & Downtime"},
		{"ability-checks", "Ability Checks"},
		{"combat-options", "Combat Options"},
	}

	t.Run("get full quickref returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref")
		testutil.AssertStatus(t, w, 200)
		var data []any
		testutil.ParseJSON(t, w, &data)
		if len(data) == 0 {
			t.Fatal("expected non-empty quickref array")
		}
	})

	t.Run("list ordering is deterministic and sections are complete", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref")
		testutil.AssertStatus(t, w, 200)
		var first, second []QuickRefSection
		testutil.ParseJSON(t, w, &first)

		w = testutil.Get(t, r, "/api/quickref")
		testutil.AssertStatus(t, w, 200)
		testutil.ParseJSON(t, w, &second)

		if len(first) != len(expectedSections) {
			t.Fatalf("expected %d sections, got %d", len(expectedSections), len(first))
		}
		seenKeys := map[string]bool{}
		for i, sec := range first {
			if sec.Title != expectedSections[i].title {
				t.Fatalf("section %d: expected title %q, got %q", i, expectedSections[i].title, sec.Title)
			}
			if second[i].Title != sec.Title {
				t.Fatalf("section %d order changed between requests: %q vs %q", i, sec.Title, second[i].Title)
			}
			if strings.TrimSpace(sec.Icon) == "" {
				t.Errorf("section %q has empty icon", sec.Title)
			}
			if len(sec.Entries) == 0 {
				t.Errorf("section %q has no entries", sec.Title)
			}
			for _, e := range sec.Entries {
				if strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Description) == "" {
					t.Errorf("section %q has entry with empty name/description: %+v", sec.Title, e)
				}
			}
			key := expectedSections[i].key
			if seenKeys[key] {
				t.Fatalf("duplicate section key %q", key)
			}
			seenKeys[key] = true
		}
	})

	for _, def := range expectedSections {
		t.Run("get "+def.key+" section returns 200", func(t *testing.T) {
			w := testutil.Get(t, r, "/api/quickref?section="+def.key)
			testutil.AssertStatus(t, w, 200)
			var sec QuickRefSection
			testutil.ParseJSON(t, w, &sec)
			if sec.Title != def.title {
				t.Fatalf("expected title %q, got %q", def.title, sec.Title)
			}
			if len(sec.Entries) == 0 {
				t.Fatalf("expected entries for section %q", def.key)
			}
		})
	}

	t.Run("response shape matches contract", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref?section=conditions")
		testutil.AssertStatus(t, w, 200)
		var raw map[string]any
		testutil.ParseJSON(t, w, &raw)
		for _, field := range []string{"title", "icon", "entries"} {
			if _, ok := raw[field]; !ok {
				t.Fatalf("response missing field %q", field)
			}
		}
		entries, ok := raw["entries"].([]any)
		if !ok || len(entries) == 0 {
			t.Fatalf("expected non-empty entries array, got %T", raw["entries"])
		}
		entry, ok := entries[0].(map[string]any)
		if !ok {
			t.Fatalf("expected entry object, got %T", entries[0])
		}
		if _, ok := entry["name"]; !ok {
			t.Fatal("entry missing name")
		}
		if _, ok := entry["description"]; !ok {
			t.Fatal("entry missing description")
		}
		if src, ok := entry["source"]; !ok || src == "" {
			t.Fatalf("expected non-empty source on condition, got %v", src)
		}
	})

	t.Run("get invalid section returns 404", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref?section=invalid")
		if w.Code != 404 {
			t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
		}
		var body map[string]any
		testutil.ParseJSON(t, w, &body)
		if body["error"] != "section not found" {
			t.Fatalf("expected error 'section not found', got %v", body["error"])
		}
	})

	t.Run("q filters entries across sections case-insensitively", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref?q=DARKVISION")
		testutil.AssertStatus(t, w, 200)
		var sections []QuickRefSection
		testutil.ParseJSON(t, w, &sections)
		if len(sections) == 0 {
			t.Fatal("expected at least one matching section")
		}
		found := false
		for _, sec := range sections {
			if len(sec.Entries) == 0 {
				t.Errorf("section %q returned with no matching entries", sec.Title)
			}
			if sec.Title == "Vision & Light" {
				found = true
			}
			for _, e := range sec.Entries {
				haystack := strings.ToLower(e.Name + " " + e.Description)
				if !strings.Contains(haystack, "darkvision") {
					t.Errorf("unexpected entry %q for q=darkvision", e.Name)
				}
			}
		}
		if !found {
			t.Fatal("expected Vision & Light section in darkvision results")
		}
	})

	t.Run("section and q combine", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref?section=skills&q=stealth")
		testutil.AssertStatus(t, w, 200)
		var sec QuickRefSection
		testutil.ParseJSON(t, w, &sec)
		if sec.Title != "Skills" {
			t.Fatalf("expected Skills section, got %q", sec.Title)
		}
		if len(sec.Entries) == 0 {
			t.Fatal("expected matching skill entry")
		}
		for _, e := range sec.Entries {
			haystack := strings.ToLower(e.Name + " " + e.Description)
			if !strings.Contains(haystack, "stealth") {
				t.Errorf("unexpected entry %q for section=skills&q=stealth", e.Name)
			}
		}

		w = testutil.Get(t, r, "/api/quickref?section=skills&q=darkvision")
		testutil.AssertStatus(t, w, 200)
		var empty QuickRefSection
		testutil.ParseJSON(t, w, &empty)
		if len(empty.Entries) != 0 {
			t.Fatalf("expected no entries for section=skills&q=darkvision, got %d", len(empty.Entries))
		}
	})

	t.Run("q with no matches returns empty array", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref?q=zzzz-no-such-entry")
		testutil.AssertStatus(t, w, 200)
		var sections []QuickRefSection
		testutil.ParseJSON(t, w, &sections)
		if len(sections) != 0 {
			t.Fatalf("expected 0 sections, got %d", len(sections))
		}
	})

	t.Run("unknown section still 404s even with q", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/quickref?section=invalid&q=grapple")
		if w.Code != 404 {
			t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
		}
	})
}
