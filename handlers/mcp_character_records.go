package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"villum/db"
	"villum/ent"
	"villum/ent/character"
	"villum/ent/journalentry"
	"villum/models"
)

// mcpCharacterRecordsToolDefinitions returns the MCP tool definitions for
// character journal entries, notes, resources, downtime and character creation.
func mcpCharacterRecordsToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_character_journal",
			"description": "List the primary user's character journal entries, newest entry date first. Scope to one character with character_id or character (omit both for all owned characters).",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"limit":        mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_journal_entry",
			"description": "Create a journal entry for one of the primary user's characters.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"title":        map[string]any{"type": "string", "description": "Journal entry title."},
				"entry":        map[string]any{"type": "string", "description": "Journal entry body text."},
				"entry_date":   map[string]any{"type": "string", "description": "Entry date (YYYY-MM-DD); defaults to today's date in the database when omitted."},
			}),
		},
		{
			"name":        "list_character_notes",
			"description": "List notes for the primary user's character(s) with title, content, visibility and category.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"limit":        mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_character_note",
			"description": "Create a note on one of the primary user's characters. Title defaults to 'Untitled Note', visibility to 'player', category to 'general'.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"title":        map[string]any{"type": "string", "description": "Note title (default 'Untitled Note')."},
				"content":      map[string]any{"type": "string", "description": "Note body."},
				"visibility":   map[string]any{"type": "string", "enum": []string{"player", "dm", "both"}, "description": "Note visibility (default player)."},
				"category":     map[string]any{"type": "string", "enum": []string{"general", "backstory", "quest", "lore", "dm", "other"}, "description": "Note category (default general)."},
			}),
		},
		{
			"name":        "list_character_resources",
			"description": "List tracked resources (ki, spell slots, charges, consumables) for the primary user's character(s), ordered by sort order.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"limit":        mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_character_resource",
			"description": "Create a tracked resource on one of the primary user's characters.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id":        map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":           map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"name":                map[string]any{"type": "string", "description": "Resource name (required)."},
				"current":             map[string]any{"type": "integer", "description": "Current amount (default 0)."},
				"max":                 map[string]any{"type": "integer", "description": "Maximum amount (default 0)."},
				"short_rest_recovery": map[string]any{"type": "integer", "description": "Amount recovered on a short rest (default 0)."},
				"long_rest_recovery":  map[string]any{"type": "integer", "description": "Amount recovered on a long rest (default 1)."},
				"icon":                map[string]any{"type": "string", "description": "Font Awesome icon class (default fa-bolt)."},
				"sort_order":          map[string]any{"type": "integer", "description": "Display sort order (default 0)."},
			}, "name"),
		},
		{
			"name":        "list_character_downtime",
			"description": "List downtime activities for the primary user's character(s). Optionally filter by status or activity_type.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id":  map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":     map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"status":        map[string]any{"type": "string", "enum": []string{"in-progress", "complete", "failed"}, "description": "Filter by status."},
				"activity_type": map[string]any{"type": "string", "description": "Filter by activity type."},
				"limit":         mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_downtime_activity",
			"description": "Create a downtime activity for one of the primary user's characters. Status defaults to 'in-progress'; an unknown activity_type falls back to 'other'.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":      map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"activity_type":  map[string]any{"type": "string", "enum": mcpCRDowntimeTypes, "description": "Downtime activity type (invalid values fall back to other)."},
				"name":           map[string]any{"type": "string", "description": "Activity name (required)."},
				"description":    map[string]any{"type": "string", "description": "Activity description."},
				"dc":             map[string]any{"type": "integer", "description": "Skill check DC (default 10)."},
				"days_required":  map[string]any{"type": "integer", "description": "Days required to complete (default 10)."},
				"days_completed": map[string]any{"type": "integer", "description": "Days completed so far (default 0)."},
				"cost_per_day":   map[string]any{"type": "number", "description": "Cost per day in gold (default 0)."},
				"total_cost":     map[string]any{"type": "number", "description": "Total cost in gold (default 0)."},
				"reward":         map[string]any{"type": "string", "description": "Reward on completion."},
				"status":         map[string]any{"type": "string", "enum": []string{"in-progress", "complete", "failed"}, "description": "Status (default in-progress)."},
				"notes":          map[string]any{"type": "string", "description": "Activity notes."},
			}, "name"),
		},
		{
			"name":        "create_character",
			"description": "Create a player or linked character owned by the primary user. Only name is required; level, AC, speed, HP, hit dice and proficiency bonus get sensible defaults like the REST create.",
			"inputSchema": mcpInputSchema(map[string]any{
				"name":                     map[string]any{"type": "string", "description": "Character name (required)."},
				"race":                     map[string]any{"type": "string", "description": "Race."},
				"class":                    map[string]any{"type": "string", "description": "Class."},
				"subclass":                 map[string]any{"type": "string", "description": "Subclass."},
				"level":                    map[string]any{"type": "integer", "description": "Level (default 1)."},
				"xp":                       map[string]any{"type": "integer", "description": "Experience points (default 0)."},
				"background":               map[string]any{"type": "string", "description": "Background."},
				"alignment":                map[string]any{"type": "string", "description": "Alignment."},
				"str":                      map[string]any{"type": "integer", "description": "Strength (0-30)."},
				"dex":                      map[string]any{"type": "integer", "description": "Dexterity (0-30)."},
				"con":                      map[string]any{"type": "integer", "description": "Constitution (0-30)."},
				"int":                      map[string]any{"type": "integer", "description": "Intelligence (0-30)."},
				"wis":                      map[string]any{"type": "integer", "description": "Wisdom (0-30)."},
				"cha":                      map[string]any{"type": "integer", "description": "Charisma (0-30)."},
				"ac":                       map[string]any{"type": "integer", "description": "Armour class (default 10)."},
				"initiative":               map[string]any{"type": "integer", "description": "Initiative bonus."},
				"speed":                    map[string]any{"type": "integer", "description": "Speed (default 30)."},
				"hp_max":                   map[string]any{"type": "integer", "description": "Maximum hit points (default 10)."},
				"hp_current":               map[string]any{"type": "integer", "description": "Current hit points (default 10)."},
				"temp_hp":                  map[string]any{"type": "integer", "description": "Temporary hit points."},
				"hit_dice":                 map[string]any{"type": "string", "description": "Hit dice expression (default 1d10)."},
				"hit_dice_current":         map[string]any{"type": "integer", "description": "Current hit dice count."},
				"proficiency_bonus":        map[string]any{"type": "integer", "description": "Proficiency bonus (derived from level when omitted)."},
				"inspiration":              map[string]any{"type": "integer", "description": "Inspiration."},
				"passive_perception":       map[string]any{"type": "integer", "description": "Passive perception."},
				"personality_traits":       map[string]any{"type": "string", "description": "Personality traits."},
				"ideals":                   map[string]any{"type": "string", "description": "Ideals."},
				"bonds":                    map[string]any{"type": "string", "description": "Bonds."},
				"flaws":                    map[string]any{"type": "string", "description": "Flaws."},
				"appearance":               map[string]any{"type": "string", "description": "Appearance."},
				"backstory":                map[string]any{"type": "string", "description": "Backstory."},
				"portrait_url":             map[string]any{"type": "string", "description": "Portrait URL."},
				"character_type":           map[string]any{"type": "string", "enum": []string{"player", "linked"}, "description": "Character type (default player)."},
				"death_saves_successes":    map[string]any{"type": "integer", "description": "Death save successes (0-3)."},
				"death_saves_failures":     map[string]any{"type": "integer", "description": "Death save failures (0-3)."},
				"concentrating_on":         map[string]any{"type": "string", "description": "Concentration target."},
				"campaign_ids":             map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}, "description": "Campaign IDs to add the character to (must be a member)."},
				"dm_notes":                 map[string]any{"type": "string", "description": "Private DM notes."},
				"compendium_race_id":       map[string]any{"type": "integer", "minimum": 1, "description": "Compendium race ID to link."},
				"compendium_class_id":      map[string]any{"type": "integer", "minimum": 1, "description": "Compendium class ID to link."},
				"compendium_background_id": map[string]any{"type": "integer", "minimum": 1, "description": "Compendium background ID to link."},
			}, "name"),
		},
	}
}

// mcpCharacterRecordsCallTool dispatches the character-records lane's MCP tools.
func mcpCharacterRecordsCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	switch name {
	case "list_character_journal":
		res, err := h.crListJournal(ctx, userID, rawArgs)
		return res, true, err
	case "create_journal_entry":
		res, err := h.crCreateJournal(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_notes":
		res, err := h.crListNotes(ctx, userID, rawArgs)
		return res, true, err
	case "create_character_note":
		res, err := h.crCreateNote(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_resources":
		res, err := h.crListResources(ctx, userID, rawArgs)
		return res, true, err
	case "create_character_resource":
		res, err := h.crCreateResource(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_downtime":
		res, err := h.crListDowntime(ctx, userID, rawArgs)
		return res, true, err
	case "create_downtime_activity":
		res, err := h.crCreateDowntime(ctx, userID, rawArgs)
		return res, true, err
	case "create_character":
		res, err := h.crCreateCharacter(ctx, userID, rawArgs)
		return res, true, err
	default:
		return nil, false, nil
	}
}

var mcpCRDowntimeTypes = []string{"training", "crafting", "research", "carousing", "pit_fighting", "crime", "religious", "scribing", "gambling", "other"}

type crJournalEntry struct {
	ID          int64  `json:"id"`
	CharacterID int64  `json:"character_id"`
	Title       string `json:"title"`
	Entry       string `json:"entry"`
	EntryDate   string `json:"entry_date"`
	CreatedAt   string `json:"created_at"`
}

type crNote struct {
	ID          int64  `json:"id"`
	CharacterID int64  `json:"character_id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	Visibility  string `json:"visibility"`
	Category    string `json:"category"`
}

type crResource struct {
	ID                int64  `json:"id"`
	CharacterID       int64  `json:"character_id"`
	Name              string `json:"name"`
	Current           int    `json:"current"`
	Max               int    `json:"max"`
	ShortRestRecovery int    `json:"short_rest_recovery"`
	LongRestRecovery  int    `json:"long_rest_recovery"`
	Icon              string `json:"icon"`
	SortOrder         int    `json:"sort_order"`
}

type crDowntime struct {
	ID            int64   `json:"id"`
	CharacterID   int64   `json:"character_id"`
	ActivityType  string  `json:"activity_type"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	DC            int     `json:"dc"`
	DaysRequired  int     `json:"days_required"`
	DaysCompleted int     `json:"days_completed"`
	CostPerDay    float64 `json:"cost_per_day"`
	TotalCost     float64 `json:"total_cost"`
	Reward        string  `json:"reward"`
	Status        string  `json:"status"`
	Notes         string  `json:"notes"`
}

// crResolveCharacter resolves the character-scoped tool arguments and returns
// the owned character. When both id and name are omitted it errors.
func (h *MCPHandler) crResolveCharacter(ctx context.Context, userID int64, id int64, name string) (*ent.Character, error) {
	name = strings.TrimSpace(name)
	if id <= 0 && name == "" {
		return nil, fmt.Errorf("provide either character_id or character")
	}
	return h.findOwnedCharacter(ctx, userID, id, name)
}

// crScopedCharacterIDs resolves either one character (id/name) or every
// character the primary user owns, used by the character-scoped list tools.
func (h *MCPHandler) crScopedCharacterIDs(ctx context.Context, userID int64, id int64, name string) ([]int64, error) {
	if id > 0 || strings.TrimSpace(name) != "" {
		ch, err := h.findOwnedCharacter(ctx, userID, id, name)
		if err != nil {
			return nil, err
		}
		return []int64{ch.ID}, nil
	}
	chars, err := db.Client.Character.Query().Where(character.UserID(userID)).Order(ent.Asc(character.FieldID)).All(ctx)
	if err != nil {
		log.Printf("mcp: character scope: %v", err)
		return nil, fmt.Errorf("failed to query characters")
	}
	ids := make([]int64, 0, len(chars))
	for _, ch := range chars {
		ids = append(ids, ch.ID)
	}
	return ids, nil
}

func (h *MCPHandler) crListJournal(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, err := h.crScopedCharacterIDs(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	items := make([]crJournalEntry, 0)
	if len(ids) > 0 {
		rows, err := db.Client.JournalEntry.Query().
			Where(journalentry.CharacterIDIn(ids...)).
			Order(ent.Desc(journalentry.FieldEntryDate), ent.Desc(journalentry.FieldID)).
			All(ctx)
		if err != nil {
			log.Printf("mcp: list_character_journal: %v", err)
			return nil, fmt.Errorf("failed to query journal entries")
		}
		for _, j := range rows {
			items = append(items, crJournalEntry{ID: j.ID, CharacterID: j.CharacterID, Title: j.Title, Entry: j.Entry, EntryDate: j.EntryDate, CreatedAt: j.CreatedAt})
		}
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"journal": items, "count": len(items)}, nil
}

func (h *MCPHandler) crCreateJournal(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Title       string `json:"title"`
		Entry       string `json:"entry"`
		EntryDate   string `json:"entry_date"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := h.crResolveCharacter(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	create := db.Client.JournalEntry.Create().
		SetCharacterID(ch.ID).
		SetTitle(args.Title).
		SetEntry(args.Entry)
	if strings.TrimSpace(args.EntryDate) != "" {
		create = create.SetEntryDate(args.EntryDate)
	}
	created, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_journal_entry: %v", err)
		return nil, fmt.Errorf("failed to create journal entry")
	}
	return crJournalEntry{
		ID:          created.ID,
		CharacterID: created.CharacterID,
		Title:       created.Title,
		Entry:       created.Entry,
		EntryDate:   created.EntryDate,
		CreatedAt:   created.CreatedAt,
	}, nil
}

func (h *MCPHandler) crListNotes(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, err := h.crScopedCharacterIDs(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	items := make([]crNote, 0)
	for _, cid := range ids {
		rows, err := db.DB.QueryContext(ctx,
			`SELECT id, character_id, title, content, visibility, category FROM character_notes WHERE character_id = ? ORDER BY created_at DESC, id DESC`, cid)
		if err != nil {
			log.Printf("mcp: list_character_notes: %v", err)
			return nil, fmt.Errorf("failed to query character notes")
		}
		for rows.Next() {
			var n crNote
			if err := rows.Scan(&n.ID, &n.CharacterID, &n.Title, &n.Content, &n.Visibility, &n.Category); err != nil {
				rows.Close()
				log.Printf("mcp: list_character_notes: %v", err)
				return nil, fmt.Errorf("failed to read character notes")
			}
			items = append(items, n)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			log.Printf("mcp: list_character_notes: %v", err)
			return nil, fmt.Errorf("failed to read character notes")
		}
		rows.Close()
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"notes": items, "count": len(items)}, nil
}

func (h *MCPHandler) crCreateNote(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Title       string `json:"title"`
		Content     string `json:"content"`
		Visibility  string `json:"visibility"`
		Category    string `json:"category"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := h.crResolveCharacter(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	title := args.Title
	if strings.TrimSpace(title) == "" {
		title = "Untitled Note"
	}
	visibility := strings.TrimSpace(args.Visibility)
	if visibility == "" {
		visibility = "player"
	}
	if visibility != "player" && visibility != "dm" && visibility != "both" {
		return nil, fmt.Errorf("visibility must be player, dm, or both")
	}
	category := strings.TrimSpace(args.Category)
	if category == "" {
		category = "general"
	}
	switch category {
	case "general", "backstory", "quest", "lore", "dm", "other":
	default:
		return nil, fmt.Errorf("category must be general, backstory, quest, lore, dm, or other")
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO character_notes(character_id, title, content, visibility, category) VALUES(?,?,?,?,?)`,
		ch.ID, title, args.Content, visibility, category)
	if err != nil {
		log.Printf("mcp: create_character_note: %v", err)
		return nil, fmt.Errorf("failed to create character note")
	}
	id, _ := res.LastInsertId()
	return crNote{ID: id, CharacterID: ch.ID, Title: title, Content: args.Content, Visibility: visibility, Category: category}, nil
}

func (h *MCPHandler) crListResources(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, err := h.crScopedCharacterIDs(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	items := make([]crResource, 0)
	for _, cid := range ids {
		rows, err := db.DB.QueryContext(ctx,
			`SELECT id, character_id, name, current, max, short_rest_recovery, long_rest_recovery, icon, sort_order FROM character_resources WHERE character_id = ? ORDER BY sort_order, id`, cid)
		if err != nil {
			log.Printf("mcp: list_character_resources: %v", err)
			return nil, fmt.Errorf("failed to query character resources")
		}
		for rows.Next() {
			var r crResource
			if err := rows.Scan(&r.ID, &r.CharacterID, &r.Name, &r.Current, &r.Max, &r.ShortRestRecovery, &r.LongRestRecovery, &r.Icon, &r.SortOrder); err != nil {
				rows.Close()
				log.Printf("mcp: list_character_resources: %v", err)
				return nil, fmt.Errorf("failed to read character resources")
			}
			items = append(items, r)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			log.Printf("mcp: list_character_resources: %v", err)
			return nil, fmt.Errorf("failed to read character resources")
		}
		rows.Close()
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"resources": items, "count": len(items)}, nil
}

func (h *MCPHandler) crCreateResource(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID       int64  `json:"character_id"`
		Character         string `json:"character"`
		Name              string `json:"name"`
		Current           int    `json:"current"`
		Max               int    `json:"max"`
		ShortRestRecovery int    `json:"short_rest_recovery"`
		LongRestRecovery  *int   `json:"long_rest_recovery"`
		Icon              string `json:"icon"`
		SortOrder         int    `json:"sort_order"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ch, err := h.crResolveCharacter(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	longRecovery := 1
	if args.LongRestRecovery != nil {
		longRecovery = *args.LongRestRecovery
	}
	icon := args.Icon
	if strings.TrimSpace(icon) == "" {
		icon = "fa-bolt"
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO character_resources(character_id, name, current, max, short_rest_recovery, long_rest_recovery, icon, sort_order) VALUES(?,?,?,?,?,?,?,?)`,
		ch.ID, name, args.Current, args.Max, args.ShortRestRecovery, longRecovery, icon, args.SortOrder)
	if err != nil {
		log.Printf("mcp: create_character_resource: %v", err)
		return nil, fmt.Errorf("failed to create character resource")
	}
	id, _ := res.LastInsertId()
	return crResource{
		ID:                id,
		CharacterID:       ch.ID,
		Name:              name,
		Current:           args.Current,
		Max:               args.Max,
		ShortRestRecovery: args.ShortRestRecovery,
		LongRestRecovery:  longRecovery,
		Icon:              icon,
		SortOrder:         args.SortOrder,
	}, nil
}

func (h *MCPHandler) crListDowntime(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID  int64  `json:"character_id"`
		Character    string `json:"character"`
		Status       string `json:"status"`
		ActivityType string `json:"activity_type"`
		Limit        int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	status := strings.TrimSpace(args.Status)
	if status != "" && status != "in-progress" && status != "complete" && status != "failed" {
		return nil, fmt.Errorf("status must be in-progress, complete, or failed")
	}
	ids, err := h.crScopedCharacterIDs(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	items := make([]crDowntime, 0)
	for _, cid := range ids {
		rows, err := db.DB.QueryContext(ctx,
			`SELECT id, character_id, activity_type, name, description, dc, days_required, days_completed, cost_per_day, total_cost, reward, status, notes FROM downtime_activities WHERE character_id = ? ORDER BY status, created_at DESC, id DESC`, cid)
		if err != nil {
			log.Printf("mcp: list_character_downtime: %v", err)
			return nil, fmt.Errorf("failed to query downtime activities")
		}
		for rows.Next() {
			var a crDowntime
			if err := rows.Scan(&a.ID, &a.CharacterID, &a.ActivityType, &a.Name, &a.Description, &a.DC, &a.DaysRequired, &a.DaysCompleted, &a.CostPerDay, &a.TotalCost, &a.Reward, &a.Status, &a.Notes); err != nil {
				rows.Close()
				log.Printf("mcp: list_character_downtime: %v", err)
				return nil, fmt.Errorf("failed to read downtime activities")
			}
			if status != "" && a.Status != status {
				continue
			}
			if args.ActivityType != "" && a.ActivityType != args.ActivityType {
				continue
			}
			items = append(items, a)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			log.Printf("mcp: list_character_downtime: %v", err)
			return nil, fmt.Errorf("failed to read downtime activities")
		}
		rows.Close()
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"downtime_activities": items, "count": len(items)}, nil
}

func (h *MCPHandler) crCreateDowntime(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID   int64   `json:"character_id"`
		Character     string  `json:"character"`
		ActivityType  string  `json:"activity_type"`
		Name          string  `json:"name"`
		Description   string  `json:"description"`
		DC            int     `json:"dc"`
		DaysRequired  int     `json:"days_required"`
		DaysCompleted int     `json:"days_completed"`
		CostPerDay    float64 `json:"cost_per_day"`
		TotalCost     float64 `json:"total_cost"`
		Reward        string  `json:"reward"`
		Status        string  `json:"status"`
		Notes         string  `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ch, err := h.crResolveCharacter(ctx, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	activityType := strings.TrimSpace(args.ActivityType)
	validType := false
	for _, t := range mcpCRDowntimeTypes {
		if activityType == t {
			validType = true
			break
		}
	}
	if !validType {
		activityType = "other"
	}
	status := strings.TrimSpace(args.Status)
	if status == "" {
		status = "in-progress"
	}
	if status != "in-progress" && status != "complete" && status != "failed" {
		return nil, fmt.Errorf("status must be in-progress, complete, or failed")
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO downtime_activities(character_id, activity_type, name, description, dc, days_required, days_completed, cost_per_day, total_cost, reward, status, notes) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		ch.ID, activityType, name, args.Description, args.DC, args.DaysRequired, args.DaysCompleted, args.CostPerDay, args.TotalCost, args.Reward, status, args.Notes)
	if err != nil {
		log.Printf("mcp: create_downtime_activity: %v", err)
		return nil, fmt.Errorf("failed to create downtime activity")
	}
	id, _ := res.LastInsertId()
	return crDowntime{
		ID:            id,
		CharacterID:   ch.ID,
		ActivityType:  activityType,
		Name:          name,
		Description:   args.Description,
		DC:            args.DC,
		DaysRequired:  args.DaysRequired,
		DaysCompleted: args.DaysCompleted,
		CostPerDay:    args.CostPerDay,
		TotalCost:     args.TotalCost,
		Reward:        args.Reward,
		Status:        status,
		Notes:         args.Notes,
	}, nil
}

func (h *MCPHandler) crCreateCharacter(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var input struct {
		models.Character
		DMNotes *string `json:"dm_notes"`
	}
	if err := decodeMCPArgs(rawArgs, &input); err != nil {
		return nil, err
	}
	ch := input.Character
	aux := struct {
		DMNotes                *string
		CompendiumRaceID       *int64
		CompendiumClassID      *int64
		CompendiumBackgroundID *int64
	}{DMNotes: input.DMNotes, CompendiumRaceID: ch.CompendiumRaceID, CompendiumClassID: ch.CompendiumClassID, CompendiumBackgroundID: ch.CompendiumBackgroundID}
	if len(ch.CampaignIDs) > 0 {
		if err := mcpValidateCampaignMembershipIDs(ctx, userID, ch.CampaignIDs); err != nil {
			return nil, err
		}
	}
	if aux.CompendiumRaceID != nil {
		var cnt int
		if *aux.CompendiumRaceID <= 0 || db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_races WHERE id = ?`, *aux.CompendiumRaceID).Scan(&cnt) != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium race %d not found", *aux.CompendiumRaceID)
		}
	}
	if aux.CompendiumClassID != nil {
		var cnt int
		if *aux.CompendiumClassID <= 0 || db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_classes WHERE id = ?`, *aux.CompendiumClassID).Scan(&cnt) != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium class %d not found", *aux.CompendiumClassID)
		}
	}
	if aux.CompendiumBackgroundID != nil {
		var cnt int
		if *aux.CompendiumBackgroundID <= 0 || db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_backgrounds WHERE id = ?`, *aux.CompendiumBackgroundID).Scan(&cnt) != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium background %d not found", *aux.CompendiumBackgroundID)
		}
	}
	created, err := createCharacterCore(ctx, userID, ch)
	if err != nil {
		var se *statusError
		if errors.As(err, &se) {
			return nil, fmt.Errorf("%s", se.Message)
		}
		log.Printf("mcp: create_character: %v", err)
		return nil, fmt.Errorf("failed to create character")
	}
	if aux.DMNotes != nil && *aux.DMNotes != "" {
		if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET dm_notes = ? WHERE id = ?`, *aux.DMNotes, created.ID); err != nil {
			return nil, fmt.Errorf("failed to persist dm_notes")
		}
	}
	if aux.CompendiumRaceID != nil || aux.CompendiumClassID != nil || aux.CompendiumBackgroundID != nil {
		if aux.CompendiumRaceID != nil {
			_, _ = db.DB.ExecContext(ctx, `UPDATE characters SET compendium_race_id = ? WHERE id = ?`, *aux.CompendiumRaceID, created.ID)
		}
		if aux.CompendiumClassID != nil {
			_, _ = db.DB.ExecContext(ctx, `UPDATE characters SET compendium_class_id = ? WHERE id = ?`, *aux.CompendiumClassID, created.ID)
		}
		if aux.CompendiumBackgroundID != nil {
			_, _ = db.DB.ExecContext(ctx, `UPDATE characters SET compendium_background_id = ? WHERE id = ?`, *aux.CompendiumBackgroundID, created.ID)
		}
	}
	return created, nil
}

func mcpValidateCampaignMembershipIDs(ctx context.Context, userID int64, ids []int64) error {
	for _, id := range ids {
		if id <= 0 {
			return fmt.Errorf("campaign_ids must contain positive integers")
		}
		ok, err := isCampaignMemberForUser(ctx, userID, id)
		if err != nil {
			return fmt.Errorf("failed to validate campaign_ids")
		}
		if !ok {
			return fmt.Errorf("cannot add character to campaign %d: not a member", id)
		}
	}
	return nil
}
