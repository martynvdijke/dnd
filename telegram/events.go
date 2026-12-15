package telegram

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"villum/db"
	"villum/eventfeed"
	googlecalendar "villum/google_calendar"
)

const (
	eventsNoSourceText = "📅 No calendar is connected yet. Connect one in Villum → Admin → Public Events, then try /events again."
	eventsErrorText    = "Could not load upcoming events right now. Please try again later."
	eventsMaxShown     = 10
	eventsMaxChars     = 3800
)

// eventsLocation returns the timezone used to render event times.
func eventsLocation() *time.Location {
	if loc, err := time.LoadLocation("Europe/Amsterdam"); err == nil {
		return loc
	}
	return time.Local
}

// activeCampaignEventSettings returns the active event settings for a campaign,
// if any. Settings are ordered by display name in the DB, so the first active
// match wins.
func activeCampaignEventSettings(campaignID int64) *db.CampaignEventSettings {
	for _, cs := range db.ListCampaignEventSettings() {
		if int64(cs.CampaignID) == campaignID && cs.IsActive {
			c := cs
			return &c
		}
	}
	return nil
}

func eventsSourceConfigured(s db.EventSettings) bool {
	if s.SourceType == "ical" {
		return strings.TrimSpace(s.ICalURL) != ""
	}
	return strings.TrimSpace(s.CalendarID) != ""
}

// resolveEventsTarget decides which settings and campaign context /events uses:
// the bound chat's campaign first, then an optional campaign argument for a
// linked user, otherwise the global public events settings.
func resolveEventsTarget(c *cmdContext) (settings db.EventSettings, slug, campName string, reply botReply, ok bool) {
	haveSettings := false

	if cc, bound := boundCampaign(c.chatID); bound {
		if cs := activeCampaignEventSettings(cc.ID); cs != nil {
			settings = eventfeed.CampaignToGlobalSettings(cs)
			slug = cs.Slug
			campName = cs.DisplayName
			if campName == "" {
				campName = cc.Name
			}
			haveSettings = true
		}
	}

	if !haveSettings && len(c.args) > 0 {
		uid, linked := linkedUser(c)
		if !linked {
			return settings, "", "", botReply{}, false
		}
		id, found := resolveMemberCampaign(uid, c.args)
		if !found {
			return settings, "", "", botReply{Text: "Campaign not found."}, false
		}
		if cs := activeCampaignEventSettings(id); cs != nil {
			settings = eventfeed.CampaignToGlobalSettings(cs)
			slug = cs.Slug
			campName = cs.DisplayName
			if campName == "" {
				campName, _ = campaignName(id)
			}
			haveSettings = true
		}
	}

	if !haveSettings {
		settings = db.GetEventSettings()
	}
	return settings, slug, campName, botReply{}, true
}

func formatEventWhen(e googlecalendar.Event, loc *time.Location) string {
	start := e.StartTime.In(loc)
	date := start.Format("Mon 02 Jan 2006")
	if e.AllDay {
		return "🗓 " + date + " · All day"
	}
	when := start.Format("15:04")
	if !e.EndTime.IsZero() && e.EndTime.After(e.StartTime) {
		end := e.EndTime.In(loc)
		if end.Year() == start.Year() && end.YearDay() == start.YearDay() {
			when += "–" + end.Format("15:04")
		} else {
			when += "–" + end.Format("02 Jan 15:04")
		}
	}
	return "🗓 " + date + " · " + when
}

// upcomingEvents filters to events that have not ended and sorts them by start
// time ascending.
func upcomingEvents(events []googlecalendar.Event, now time.Time, loc *time.Location) []googlecalendar.Event {
	localNow := now.In(loc)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)
	cutoff := now.Add(-time.Minute)

	var out []googlecalendar.Event
	for _, e := range events {
		if e.StartTime.IsZero() {
			continue
		}
		if e.AllDay {
			startLocal := e.StartTime.In(loc)
			startDay := time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 0, 0, 0, 0, loc)
			if startDay.Before(today) {
				continue
			}
		} else if e.StartTime.Before(cutoff) {
			continue
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].StartTime.Before(out[j].StartTime)
	})
	return out
}

func eventsPublicLink(slug string) string {
	base := strings.TrimRight(os.Getenv("BASE_URL"), "/")
	if base == "" {
		return ""
	}
	if slug != "" {
		return base + "/events/c/" + url.PathEscape(slug)
	}
	return base + "/events"
}

func cleanEventText(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	return truncateRunes(s, maxRunes)
}

func formatEventsMessage(events []googlecalendar.Event, now time.Time, loc *time.Location, campaignName, slug string) string {
	header := "📅 <b>Upcoming events</b>"
	if campaignName != "" {
		header = fmt.Sprintf("📅 <b>Upcoming events — %s</b>", escapeHTML(campaignName))
	}

	future := upcomingEvents(events, now, loc)
	if len(future) == 0 {
		return header + "\n\nNo upcoming events found."
	}

	total := len(future)
	if len(future) > eventsMaxShown {
		future = future[:eventsMaxShown]
	}

	var b strings.Builder
	b.WriteString(header)
	shown := 0
	for _, e := range future {
		var block strings.Builder
		block.WriteString("\n\n")
		block.WriteString(formatEventWhen(e, loc))
		block.WriteString("\n<b>")
		block.WriteString(escapeHTML(cleanEventText(e.Title, 120)))
		block.WriteString("</b>")
		if strings.TrimSpace(e.Location) != "" {
			block.WriteString("\n📍 ")
			block.WriteString(escapeHTML(cleanEventText(e.Location, 120)))
		}
		if desc := cleanEventText(e.Description, 160); desc != "" {
			block.WriteString("\n")
			block.WriteString(escapeHTML(desc))
		}
		// Keep the whole message under Telegram's limit; drop the event instead
		// of cutting its HTML mid-way.
		if runeCount(b.String())+runeCount(block.String()) > eventsMaxChars {
			break
		}
		b.WriteString(block.String())
		shown++
	}

	if shown < total {
		fmt.Fprintf(&b, "\n\n<i>…and %d more event(s).</i>", total-shown)
	}

	if link := eventsPublicLink(slug); link != "" {
		fmt.Fprintf(&b, "\n\n🔗 <a href=\"%s\">View the events page</a>", escapeHTML(link))
	}
	return b.String()
}

func runEvents(c *cmdContext) botReply {
	settings, slug, campaignName, reply, ok := resolveEventsTarget(c)
	if !ok {
		return reply
	}

	if !eventsSourceConfigured(settings) {
		return botReply{Text: eventsNoSourceText}
	}

	ctx := context.Background()
	if c.ctx != nil {
		ctx = c.ctx
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	events, errMsg := eventfeed.FetchAndCache(ctx, settings, slug)
	if errMsg != "" {
		return botReply{Text: eventsErrorText}
	}

	loc := eventsLocation()
	return botReply{Text: formatEventsMessage(events, time.Now(), loc, campaignName, slug)}
}
