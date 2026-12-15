package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"villum/db"
	"villum/handlers/testutil"
)

func eventsICS(entries ...struct {
	uid, title, desc, location string
	start                      time.Time
	allDay                     bool
}) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//test//EN\r\n")
	for _, e := range entries {
		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString("UID:" + e.uid + "@test\r\n")
		b.WriteString("SUMMARY:" + e.title + "\r\n")
		if e.desc != "" {
			b.WriteString("DESCRIPTION:" + e.desc + "\r\n")
		}
		if e.location != "" {
			b.WriteString("LOCATION:" + e.location + "\r\n")
		}
		if e.allDay {
			b.WriteString("DTSTART;VALUE=DATE:" + e.start.Format("20060102") + "\r\n")
		} else {
			b.WriteString("DTSTART:" + e.start.UTC().Format("20060102T150405Z") + "\r\n")
			if !e.start.IsZero() {
				b.WriteString("DTEND:" + e.start.Add(2*time.Hour).UTC().Format("20060102T150405Z") + "\r\n")
			}
		}
		b.WriteString("END:VEVENT\r\n")
	}
	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

func servingICS(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/calendar")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestEventsCommandRegistered(t *testing.T) {
	cmd, ok := findCommand("events")
	if !ok || cmd.name != "events" {
		t.Fatalf("expected events command registered")
	}
	for _, alias := range []string{"calendar", "upcoming"} {
		got, ok := findCommand(alias)
		if !ok || got.name != "events" {
			t.Fatalf("expected alias %q to resolve to events", alias)
		}
	}
	if !strings.Contains(helpText(), "/events") {
		t.Fatalf("expected /help to list /events")
	}
	if len([]rune(cmd.desc)) > 256 {
		t.Fatalf("description too long: %d", len([]rune(cmd.desc)))
	}
}

func TestEventsGlobalICalFeed(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)

	now := time.Now()
	loc := eventsLocation()
	localNow := now.In(loc)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)
	srv := servingICS(t, eventsICS(
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "past", title: "Old DnD Session", start: now.Add(-48 * time.Hour),
		},
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "future", title: "Future <script> Session", desc: "A line\\nwith   spaces",
			location: "The <Tavern>", start: now.Add(48 * time.Hour),
		},
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "all-day", title: "All Day DnD", start: today.AddDate(0, 0, 1), allDay: true,
		},
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "unmatched", title: "Board Game Night", start: now.Add(72 * time.Hour),
		},
	))
	if err := db.SaveEventSettings(db.EventSettings{
		SourceType:      "ical",
		ICalURL:         srv.URL,
		Tags:            "dnd,session,oneshot",
		CacheTTLSeconds: 300,
	}); err != nil {
		t.Fatalf("save settings: %v", err)
	}

	reply := runEvents(&cmdContext{ctx: context.Background(), chatID: 111, tgUserID: 111})
	text := reply.Text
	if !strings.Contains(text, "Upcoming events") {
		t.Fatalf("expected header, got %q", text)
	}
	if !strings.Contains(text, "Future &lt;script&gt; Session") {
		t.Fatalf("expected escaped future event, got %q", text)
	}
	if strings.Contains(text, "<script>") {
		t.Fatalf("expected HTML escaping, got %q", text)
	}
	if !strings.Contains(text, "📍 The &lt;Tavern&gt;") {
		t.Fatalf("expected escaped location, got %q", text)
	}
	if !strings.Contains(text, "A line with spaces") {
		t.Fatalf("expected collapsed description, got %q", text)
	}
	if !strings.Contains(text, "All Day DnD") || !strings.Contains(text, "All day") {
		t.Fatalf("expected all-day event, got %q", text)
	}
	if strings.Contains(text, "Old DnD Session") {
		t.Fatalf("past event should be excluded: %q", text)
	}
	if strings.Contains(text, "Board Game Night") {
		t.Fatalf("non-matching tag should be excluded: %q", text)
	}
}

func TestEventsCampaignOverrideInBoundChat(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)

	now := time.Now()
	globalSrv := servingICS(t, eventsICS(
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "global", title: "Global DnD Event", start: now.Add(24 * time.Hour),
		},
	))
	campaignSrv := servingICS(t, eventsICS(
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "campaign", title: "Campaign DnD Session", start: now.Add(48 * time.Hour),
		},
	))
	if err := db.SaveEventSettings(db.EventSettings{
		SourceType:      "ical",
		ICalURL:         globalSrv.URL,
		Tags:            "dnd,session,oneshot",
		CacheTTLSeconds: 300,
	}); err != nil {
		t.Fatalf("save global settings: %v", err)
	}
	testutil.SeedUser(t, 1, "player", "user")
	testutil.SeedCampaign(t, 10, "Sunken Crown", "The Party", 1)
	if _, err := db.SaveCampaignEventSettings(db.CampaignEventSettings{
		CampaignID:      10,
		Slug:            "sunken-crown",
		DisplayName:     "Sunken Crown",
		SourceType:      "ical",
		ICalURL:         campaignSrv.URL,
		Tags:            "dnd,session,oneshot",
		CacheTTLSeconds: 300,
		IsActive:        true,
	}); err != nil {
		t.Fatalf("save campaign settings: %v", err)
	}
	if _, err := db.DB.Exec("INSERT INTO campaign_telegram_settings(campaign_id, chat_id, is_enabled) VALUES(?,?,?)", 10, -100, 1); err != nil {
		t.Fatalf("bind chat: %v", err)
	}

	reply := runEvents(&cmdContext{ctx: context.Background(), chatID: -100, tgUserID: 111})
	text := reply.Text
	if !strings.Contains(text, "Upcoming events — Sunken Crown") {
		t.Fatalf("expected campaign header, got %q", text)
	}
	if !strings.Contains(text, "Campaign DnD Session") {
		t.Fatalf("expected campaign event, got %q", text)
	}
	if strings.Contains(text, "Global DnD Event") {
		t.Fatalf("campaign settings should override global feed: %q", text)
	}
}

func TestEventsCampaignArgUsesCampaignSettings(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)

	now := time.Now()
	globalSrv := servingICS(t, eventsICS(
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "global", title: "Global DnD Event", start: now.Add(24 * time.Hour),
		},
	))
	campaignSrv := servingICS(t, eventsICS(
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "campaign", title: "Campaign DnD Session", start: now.Add(48 * time.Hour),
		},
	))
	if err := db.SaveEventSettings(db.EventSettings{
		SourceType:      "ical",
		ICalURL:         globalSrv.URL,
		Tags:            "dnd",
		CacheTTLSeconds: 300,
	}); err != nil {
		t.Fatalf("save global settings: %v", err)
	}
	testutil.SeedUser(t, 1, "player", "user")
	testutil.SeedCampaign(t, 10, "Sunken Crown", "The Party", 1)
	if err := UpsertIdentity(1, 111, 111, "player"); err != nil {
		t.Fatalf("upsert identity: %v", err)
	}
	if _, err := db.SaveCampaignEventSettings(db.CampaignEventSettings{
		CampaignID:      10,
		Slug:            "sunken-crown",
		DisplayName:     "Sunken Crown",
		SourceType:      "ical",
		ICalURL:         campaignSrv.URL,
		Tags:            "dnd",
		CacheTTLSeconds: 300,
		IsActive:        true,
	}); err != nil {
		t.Fatalf("save campaign settings: %v", err)
	}

	reply := runEvents(&cmdContext{ctx: context.Background(), chatID: 111, tgUserID: 111, args: []string{"Sunken", "Crown"}})
	text := reply.Text
	if !strings.Contains(text, "Upcoming events — Sunken Crown") {
		t.Fatalf("expected campaign header, got %q", text)
	}
	if !strings.Contains(text, "Campaign DnD Session") {
		t.Fatalf("expected campaign event, got %q", text)
	}
	if strings.Contains(text, "Global DnD Event") {
		t.Fatalf("expected campaign feed instead of global: %q", text)
	}

	notFound := runEvents(&cmdContext{ctx: context.Background(), chatID: 111, tgUserID: 111, args: []string{"Missing"}})
	if notFound.Text != "Campaign not found." {
		t.Fatalf("expected campaign not found, got %q", notFound.Text)
	}
}

func TestEventsUnconfiguredAndFetchError(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)

	// Default settings are google_api with no calendar configured.
	reply := runEvents(&cmdContext{ctx: context.Background(), chatID: 111, tgUserID: 111})
	if !strings.Contains(reply.Text, "No calendar is connected") {
		t.Fatalf("expected no-source reply, got %q", reply.Text)
	}

	if err := db.SaveEventSettings(db.EventSettings{
		SourceType:      "ical",
		ICalURL:         "http://127.0.0.1:1/unreachable.ics",
		Tags:            "dnd",
		CacheTTLSeconds: 300,
	}); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	reply = runEvents(&cmdContext{ctx: context.Background(), chatID: 111, tgUserID: 111})
	if !strings.Contains(reply.Text, "Could not load upcoming events") {
		t.Fatalf("expected error reply, got %q", reply.Text)
	}
}

func TestEventsEmptyUpcoming(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)

	now := time.Now()
	srv := servingICS(t, eventsICS(
		struct {
			uid, title, desc, location string
			start                      time.Time
			allDay                     bool
		}{
			uid: "past", title: "Old DnD Session", start: now.Add(-48 * time.Hour),
		},
	))
	if err := db.SaveEventSettings(db.EventSettings{
		SourceType:      "ical",
		ICalURL:         srv.URL,
		Tags:            "dnd",
		CacheTTLSeconds: 300,
	}); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	reply := runEvents(&cmdContext{ctx: context.Background(), chatID: 111, tgUserID: 111})
	if !strings.Contains(reply.Text, "No upcoming events found.") {
		t.Fatalf("expected empty reply, got %q", reply.Text)
	}
}
