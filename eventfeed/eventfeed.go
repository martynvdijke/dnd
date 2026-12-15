// Package eventfeed contains the shared calendar event fetching, caching and
// campaign-settings logic used by both the HTTP handlers and the Telegram bot.
package eventfeed

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"villum/db"
	googlecalendar "villum/google_calendar"
)

// FetchAndCache fetches events from Google Calendar or iCal, using the cache
// first with stale-cache fallback on fetch errors. campaignSlug empty = global
// events. The second return value is a user-facing error message (empty on
// success).
func FetchAndCache(ctx context.Context, settings db.EventSettings, campaignSlug string) ([]googlecalendar.Event, string) {
	// Try cache first
	if cached, fresh := db.GetCachedEvents(settings.CacheTTLSeconds, campaignSlug); fresh {
		log.Printf("events: serving %d events from cache (fresh, slug=%q)", len(cached), campaignSlug)
		return cached, ""
	}

	// Cache miss or expired — try API
	events, err := FetchFromSettings(ctx, settings)
	if err != nil {
		log.Printf("events: API fetch error: %v", err)
		// Try stale cache fallback
		if stale, _ := db.GetCachedEvents(settings.CacheTTLSeconds, campaignSlug); len(stale) > 0 {
			log.Printf("events: serving %d events from stale cache (API failed, slug=%q)", len(stale), campaignSlug)
			return stale, ""
		}
		return nil, "Unable to load events at this time. Please check back later."
	}

	// Cache the fresh events
	if len(events) > 0 {
		if err := db.SetCachedEvents(events, campaignSlug); err != nil {
			log.Printf("events: cache write error: %v", err)
		}
	}

	return events, ""
}

// FetchFromSettings dispatches to the configured source (iCal or Google API).
func FetchFromSettings(ctx context.Context, settings db.EventSettings) ([]googlecalendar.Event, error) {
	if settings.SourceType == "ical" {
		return fetchFromICalURL(ctx, settings)
	}
	return fetchFromGoogle(ctx, settings)
}

func fetchFromGoogle(ctx context.Context, settings db.EventSettings) ([]googlecalendar.Event, error) {
	// 10s bound is derived from the request context so client cancellation propagates.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var client *googlecalendar.Client
	var err error

	switch settings.AuthMethod {
	case "oauth":
		clientID := settings.OAuthClientID
		clientSecret := settings.OAuthClientSecret
		refreshToken := settings.OAuthRefreshToken
		if clientID == "" || clientSecret == "" || refreshToken == "" {
			return nil, fmt.Errorf("OAuth credentials not fully configured (client_id, client_secret, refresh_token required)")
		}
		client, err = googlecalendar.NewOAuthClient(ctx, clientID, clientSecret, refreshToken)
		if err != nil {
			return nil, fmt.Errorf("create OAuth client: %w", err)
		}
	case "service_account":
		fallthrough
	default:
		creds := settings.CredentialsJSON
		if creds == "" {
			creds = os.Getenv("GOOGLE_CALENDAR_CREDENTIALS")
		}
		if creds == "" {
			return nil, fmt.Errorf("no Google Calendar credentials configured (set credentials_json or GOOGLE_CALENDAR_CREDENTIALS env var)")
		}
		client, err = googlecalendar.NewClient(ctx, []byte(creds))
		if err != nil {
			return nil, fmt.Errorf("create service account client: %w", err)
		}
	}

	var tags []string
	if settings.Tags != "" {
		for _, t := range strings.Split(settings.Tags, ",") {
			trimmed := strings.TrimSpace(t)
			if trimmed != "" {
				tags = append(tags, trimmed)
			}
		}
	}

	colorLabels := settings.ParseColorLabels()

	events, err := client.FetchUpcomingEvents(ctx, settings.CalendarID, tags, colorLabels, settings.FilterMode, 50)
	if err != nil {
		return nil, fmt.Errorf("fetch events: %w", err)
	}

	log.Printf("events: fetched %d events from Google Calendar (method=%s, tags=%v, colors=%v, filter=%s)", len(events), settings.AuthMethod, tags, colorLabels, settings.FilterMode)
	googlecalendar.LogEvents(events)
	return events, nil
}

// fetchFromICalURL fetches and parses an iCal/ICS feed from the given URL.
// Applies text tag filtering (color labels and filter mode are ignored for iCal sources).
func fetchFromICalURL(ctx context.Context, settings db.EventSettings) ([]googlecalendar.Event, error) {
	if settings.ICalURL == "" {
		return nil, fmt.Errorf("no iCal URL configured")
	}

	// 10s bound is derived from the request context so client cancellation propagates.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", settings.ICalURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create iCal request: %w", err)
	}
	req.Header.Set("Accept", "text/calendar, text/plain, */*")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch iCal URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("iCal URL returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read iCal response: %w", err)
	}

	// Parse up to 1000 then filter before truncating to 50 to avoid dropping matches.
	events, err := googlecalendar.ParseICSWithLimit(body, 1000)
	if err != nil {
		return nil, fmt.Errorf("parse iCal feed: %w", err)
	}

	// Apply text tag filtering (iCal sources only support text tags)
	var tags []string
	if settings.Tags != "" {
		for _, t := range strings.Split(settings.Tags, ",") {
			trimmed := strings.TrimSpace(t)
			if trimmed != "" {
				tags = append(tags, trimmed)
			}
		}
	}

	if len(tags) > 0 {
		var filtered []googlecalendar.Event
		for _, e := range events {
			if googlecalendar.MatchesAnyTag(e, tags) {
				filtered = append(filtered, e)
			}
		}
		events = filtered
	}

	// Cap to 50 preserving order
	if len(events) > 50 {
		events = events[:50]
	}

	log.Printf("events: fetched %d events from iCal URL (tags=%v, url=%s)", len(events), tags, settings.ICalURL)
	googlecalendar.LogEvents(events)
	return events, nil
}

// CampaignToGlobalSettings merges campaign settings with global defaults for auth.
func CampaignToGlobalSettings(cs *db.CampaignEventSettings) db.EventSettings {
	gs := db.GetEventSettings()
	s := db.EventSettings{
		SourceType:      cs.SourceType,
		ICalURL:         cs.ICalURL,
		CalendarID:      cs.CalendarID,
		Tags:            cs.Tags,
		ColorLabels:     cs.ColorLabels,
		FilterMode:      cs.FilterMode,
		CacheTTLSeconds: cs.CacheTTLSeconds,
	}
	// Use campaign-specific credentials if set, else fall back to global
	if cs.CredentialsJSON != "" {
		s.CredentialsJSON = cs.CredentialsJSON
		s.AuthMethod = cs.AuthMethod
		s.OAuthClientID = cs.OAuthClientID
		s.OAuthClientSecret = cs.OAuthClientSecret
		s.OAuthRefreshToken = cs.OAuthRefreshToken
	} else {
		s.CredentialsJSON = gs.CredentialsJSON
		s.AuthMethod = gs.AuthMethod
		s.OAuthClientID = gs.OAuthClientID
		s.OAuthClientSecret = gs.OAuthClientSecret
		s.OAuthRefreshToken = gs.OAuthRefreshToken
	}
	// If campaign has no source type set, inherit from global
	if s.SourceType == "" {
		s.SourceType = gs.SourceType
	}
	return s
}
