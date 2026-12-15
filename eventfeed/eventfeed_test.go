package eventfeed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"villum/db"
	googlecalendar "villum/google_calendar"
	"villum/handlers/testutil"
)

func sampleICS() string {
	now := time.Now().UTC()
	future := now.Add(48 * time.Hour)
	return "BEGIN:VCALENDAR\r\n" +
		"VERSION:2.0\r\n" +
		"PRODID:-//test//test//EN\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:evt-1@test\r\n" +
		"SUMMARY:DnD Session\r\n" +
		"DESCRIPTION:Weekly game\r\n" +
		"DTSTART:" + future.Format("20060102T150405Z") + "\r\n" +
		"DTEND:" + future.Add(3*time.Hour).Format("20060102T150405Z") + "\r\n" +
		"LOCATION:The Tavern\r\n" +
		"END:VEVENT\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:evt-2@test\r\n" +
		"SUMMARY:Board Game Night\r\n" +
		"DTSTART:" + future.Add(24*time.Hour).Format("20060102T150405Z") + "\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
}

func TestFetchFromSettingsICalTagFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/calendar")
		_, _ = w.Write([]byte(sampleICS()))
	}))
	defer srv.Close()

	settings := db.EventSettings{SourceType: "ical", ICalURL: srv.URL, Tags: "dnd,session"}
	events, err := FetchFromSettings(context.Background(), settings)
	if err != nil {
		t.Fatalf("FetchFromSettings: %v", err)
	}
	if len(events) != 1 || events[0].Title != "DnD Session" {
		t.Fatalf("expected only DnD Session, got %+v", events)
	}
}

func TestFetchAndCacheServesFreshCache(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)

	cached := []googlecalendar.Event{{ID: "cached-1", Title: "Cached Event", StartTime: time.Now().UTC().Add(time.Hour)}}
	if err := db.SetCachedEvents(cached, ""); err != nil {
		t.Fatalf("SetCachedEvents: %v", err)
	}

	settings := db.EventSettings{
		SourceType:      "ical",
		ICalURL:         "http://127.0.0.1:1/unreachable.ics",
		CacheTTLSeconds: 300,
	}
	events, errMsg := FetchAndCache(context.Background(), settings, "")
	if errMsg != "" {
		t.Fatalf("expected cache hit without error, got %q", errMsg)
	}
	if len(events) != 1 || events[0].Title != "Cached Event" {
		t.Fatalf("expected cached event, got %+v", events)
	}
}

func TestCampaignToGlobalSettingsMergesGlobalAuth(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)

	if err := db.SaveEventSettings(db.EventSettings{
		SourceType:        "google_api",
		AuthMethod:        "oauth",
		OAuthClientID:     "global-client",
		OAuthClientSecret: "global-secret",
		OAuthRefreshToken: "global-refresh",
	}); err != nil {
		t.Fatalf("SaveEventSettings: %v", err)
	}

	cs := &db.CampaignEventSettings{
		CampaignID:      1,
		Slug:            "sunken-crown",
		DisplayName:     "Sunken Crown",
		SourceType:      "", // inherit from global
		ICalURL:         "https://example.com/campaign.ics",
		Tags:            "dnd",
		CacheTTLSeconds: 120,
	}
	got := CampaignToGlobalSettings(cs)
	if got.SourceType != "google_api" {
		t.Fatalf("expected inherited source type google_api, got %q", got.SourceType)
	}
	if got.AuthMethod != "oauth" || got.OAuthClientID != "global-client" {
		t.Fatalf("expected global OAuth credentials merged, got %+v", got)
	}
	if got.ICalURL != cs.ICalURL || got.Tags != "dnd" || got.CacheTTLSeconds != 120 {
		t.Fatalf("expected campaign source fields preserved, got %+v", got)
	}

	cs.CredentialsJSON = `{"client_email":"campaign@example.com"}`
	cs.AuthMethod = "service_account"
	got = CampaignToGlobalSettings(cs)
	if got.CredentialsJSON != cs.CredentialsJSON || got.AuthMethod != "service_account" {
		t.Fatalf("expected campaign credentials to override global, got %+v", got)
	}
}
