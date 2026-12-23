package handlers

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
)

func TestTimelineEventCRUD(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "Timeline Campaign", "Testers", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.GET("/timeline", ListTimelineEvents)
		auth.POST("/timeline", CreateTimelineEvent)
		auth.PUT("/timeline/:id", UpdateTimelineEvent)
		auth.DELETE("/timeline/:id", DeleteTimelineEvent)
	})

	t.Run("list timeline events returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/timeline?campaign_id=1")
		testutil.AssertStatus(t, w, 200)
		var events []any
		testutil.ParseJSON(t, w, &events)
	})

	t.Run("create timeline event returns 201", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/timeline", map[string]any{
			"campaign_id": 1,
			"title":       "Start of Adventure",
			"description": "The party set out",
			"event_date":  "2026-06-01",
			"event_type":  "story",
			"importance":  3,
		})
		testutil.AssertStatus(t, w, 201)
	})

	t.Run("update timeline event returns 200", func(t *testing.T) {
		w := testutil.PutJSON(t, r, "/api/timeline/1", map[string]any{
			"title":      "Updated Event",
			"importance": 2,
		})
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("delete timeline event returns 200", func(t *testing.T) {
		w := testutil.Delete(t, r, "/api/timeline/1")
		testutil.AssertStatus(t, w, 200)
	})
}

func TestHtmxTimelineCampaignScoping(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "First Campaign", "Party", 1)
	testutil.SeedCampaign(t, 2, "Second Campaign", "Party", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		HtmxRegisterRoutes(auth)
	})

	t.Run("new form renders hidden campaign id and no numeric input", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/htmx/timeline/new?campaign_id=2")
		testutil.AssertStatus(t, w, 200)
		body := w.Body.String()
		if !strings.Contains(body, `name="campaign_id"`) || !strings.Contains(body, `value="2"`) {
			t.Fatalf("expected hidden campaign_id=2, body: %s", body)
		}
		if strings.Contains(body, `type="number"`) && strings.Contains(body, `name="campaign_id"`) {
			// Ensure the campaign id input is hidden, not a visible number field.
			if strings.Contains(body, `name="campaign_id" type="number"`) || strings.Contains(body, `type="number" name="campaign_id"`) {
				t.Fatalf("campaign_id must not be a visible number input: %s", body)
			}
		}
		if strings.Contains(body, `Campaign ID`) {
			t.Fatalf("raw Campaign ID label should not be rendered: %s", body)
		}
	})

	t.Run("list carries campaign id on new event button", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/htmx/timeline?campaign_id=2")
		testutil.AssertStatus(t, w, 200)
		if !strings.Contains(w.Body.String(), `/htmx/timeline/new?campaign_id=2`) {
			t.Fatalf("expected new event button scoped to campaign 2: %s", w.Body.String())
		}
	})

	t.Run("create stores submitted campaign id", func(t *testing.T) {
		w := testutil.PostForm(t, r, "/api/htmx/timeline", map[string]string{
			"campaign_id": "2",
			"title":       "Scoped Event",
			"event_date":  "2026-12-01",
			"event_type":  "discovery",
		})
		testutil.AssertStatus(t, w, 200)
		if !strings.Contains(w.Body.String(), `/htmx/timeline/new?campaign_id=2`) {
			t.Fatalf("list should retain campaign context after create: %s", w.Body.String())
		}
		var campaignID int64
		if err := db.DB.QueryRow("SELECT campaign_id FROM campaign_timeline_events WHERE title=?", "Scoped Event").Scan(&campaignID); err != nil {
			t.Fatalf("query created event: %v", err)
		}
		if campaignID != 2 {
			t.Fatalf("expected campaign_id 2, got %d", campaignID)
		}
	})

	t.Run("update keeps submitted campaign id", func(t *testing.T) {
		_, err := db.DB.Exec("INSERT INTO campaign_timeline_events(id, campaign_id, title, event_date) VALUES(50, 2, 'Before Update', '2026-12-01')")
		if err != nil {
			t.Fatalf("seed event: %v", err)
		}
		form := url.Values{
			"campaign_id": {"1"},
			"title":       {"After Update"},
			"event_date":  {"2026-12-02"},
			"event_type":  {"discovery"},
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest("PUT", "/api/htmx/timeline/50", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("want 200 got %d: %s", w.Code, w.Body.String())
		}
		var campaignID int64
		var title string
		if err := db.DB.QueryRow("SELECT campaign_id, title FROM campaign_timeline_events WHERE id=50").Scan(&campaignID, &title); err != nil {
			t.Fatalf("query updated event: %v", err)
		}
		if campaignID != 1 || title != "After Update" {
			t.Fatalf("expected campaign_id=1 title=After Update, got %d %q", campaignID, title)
		}
	})

	t.Run("update without campaign_id preserves existing campaign", func(t *testing.T) {
		if _, err := db.DB.Exec("UPDATE campaign_timeline_events SET campaign_id=2 WHERE id=50"); err != nil {
			t.Fatalf("reset event campaign: %v", err)
		}
		form := url.Values{
			"title":      {"Preserved Campaign"},
			"event_date": {"2026-12-03"},
			"event_type": {"discovery"},
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest("PUT", "/api/htmx/timeline/50", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("want 200 got %d: %s", w.Code, w.Body.String())
		}
		var campaignID int64
		if err := db.DB.QueryRow("SELECT campaign_id FROM campaign_timeline_events WHERE id=50").Scan(&campaignID); err != nil {
			t.Fatalf("query updated event: %v", err)
		}
		if campaignID != 2 {
			t.Fatalf("expected campaign_id to stay 2, got %d", campaignID)
		}
	})
}
