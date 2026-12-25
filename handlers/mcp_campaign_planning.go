package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"

	"villum/db"
	"villum/ent"
	"villum/ent/campaign"
	"villum/ent/campaignmap"
	"villum/ent/campaignmappin"
	"villum/ent/campaigntimelineevent"
	"villum/ent/partyitem"
	"villum/ent/sessionplan"
)

// cplSessionPlan is the MCP representation of a session plan.
type cplSessionPlan struct {
	ID                int64  `json:"id"`
	CampaignID        int64  `json:"campaign_id"`
	CampaignName      string `json:"campaign_name,omitempty"`
	Title             string `json:"title"`
	SessionDate       string `json:"session_date"`
	Status            string `json:"status"`
	DMNotes           string `json:"dm_notes"`
	PlannedEncounters any    `json:"planned_encounters"`
	NpcIDs            any    `json:"npc_ids"`
	PlayerGoals       any    `json:"player_goals"`
	ExpectedDuration  int    `json:"expected_duration"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

// cplPartyItem is the MCP representation of a party item.
type cplPartyItem struct {
	ID           int64  `json:"id"`
	CampaignID   int64  `json:"campaign_id"`
	CampaignName string `json:"campaign_name,omitempty"`
	Name         string `json:"name"`
	Quantity     int    `json:"quantity"`
	Notes        string `json:"notes"`
	CreatedAt    string `json:"created_at"`
}

// cplTimelineEvent is the MCP representation of a timeline event.
type cplTimelineEvent struct {
	ID               int64  `json:"id"`
	CampaignID       int64  `json:"campaign_id"`
	CampaignName     string `json:"campaign_name,omitempty"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	EventDate        string `json:"event_date"`
	EventType        string `json:"event_type"`
	Importance       int    `json:"importance"`
	Icon             string `json:"icon"`
	LinkedEntityType string `json:"linked_entity_type"`
	LinkedEntityID   *int64 `json:"linked_entity_id,omitempty"`
	CreatedAt        string `json:"created_at"`
}

// cplCampaignMap is the MCP representation of a campaign map.
type cplCampaignMap struct {
	ID           int64  `json:"id"`
	CampaignID   int64  `json:"campaign_id"`
	CampaignName string `json:"campaign_name,omitempty"`
	Name         string `json:"name"`
	ImageURL     string `json:"image_url"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	GridSize     int    `json:"grid_size"`
	GridUnits    string `json:"grid_units"`
	IsActive     bool   `json:"is_active"`
	FogOfWar     string `json:"fog_of_war"`
	CreatedAt    string `json:"created_at"`
}

// cplCampaign is the MCP representation of a created campaign.
type cplCampaign struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	Name        string `json:"name"`
	PartyName   string `json:"party_name"`
	Description string `json:"description"`
	DMNotes     string `json:"dm_notes"`
	CreatedAt   string `json:"created_at"`
}

func cplDecodeJSONOrString(s string) any {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return s
	}
	var v any
	if err := json.Unmarshal([]byte(trimmed), &v); err == nil {
		return v
	}
	return s
}

func mcpRequireJSONArray(s, field string) error {
	var arr []json.RawMessage
	if err := json.Unmarshal([]byte(s), &arr); err != nil {
		return fmt.Errorf("%s must be a JSON array", field)
	}
	return nil
}

func cplJSONColumn(raw json.RawMessage, def, field string) (string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return def, nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", fmt.Errorf("%s must be a JSON array or string", field)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return def, nil
		}
		if !json.Valid([]byte(s)) {
			return "", fmt.Errorf("%s must be valid JSON", field)
		}
		return s, nil
	}
	if !json.Valid(raw) {
		return "", fmt.Errorf("%s must be valid JSON", field)
	}
	return trimmed, nil
}

func cplSessionPlanFromEnt(sp *ent.SessionPlan, campaignName string) cplSessionPlan {
	return cplSessionPlan{
		ID:                sp.ID,
		CampaignID:        sp.CampaignID,
		CampaignName:      campaignName,
		Title:             sp.Title,
		SessionDate:       sp.SessionDate,
		Status:            sp.Status,
		DMNotes:           sp.DmNotes,
		PlannedEncounters: cplDecodeJSONOrString(sp.PlannedEncounters),
		NpcIDs:            cplDecodeJSONOrString(sp.NpcIds),
		PlayerGoals:       cplDecodeJSONOrString(sp.PlayerGoals),
		ExpectedDuration:  sp.ExpectedDuration,
		CreatedAt:         sp.CreatedAt,
		UpdatedAt:         sp.UpdatedAt,
	}
}

func cplPartyItemFromEnt(p *ent.PartyItem, campaignName string) cplPartyItem {
	return cplPartyItem{
		ID:           p.ID,
		CampaignID:   p.CampaignID,
		CampaignName: campaignName,
		Name:         p.Name,
		Quantity:     p.Quantity,
		Notes:        p.Notes,
		CreatedAt:    p.CreatedAt,
	}
}

func cplTimelineEventFromEnt(e *ent.CampaignTimelineEvent, campaignName string) cplTimelineEvent {
	out := cplTimelineEvent{
		ID:               e.ID,
		CampaignID:       e.CampaignID,
		CampaignName:     campaignName,
		Title:            e.Title,
		Description:      e.Description,
		EventDate:        e.EventDate,
		EventType:        e.EventType,
		Importance:       e.Importance,
		Icon:             e.Icon,
		LinkedEntityType: e.LinkedEntityType,
		CreatedAt:        e.CreatedAt,
	}
	if e.LinkedEntityID != 0 {
		v := e.LinkedEntityID
		out.LinkedEntityID = &v
	}
	return out
}

func cplCampaignMapFromEnt(m *ent.CampaignMap, campaignName string) cplCampaignMap {
	return cplCampaignMap{
		ID:           m.ID,
		CampaignID:   m.CampaignID,
		CampaignName: campaignName,
		Name:         m.Name,
		ImageURL:     m.ImageURL,
		Width:        m.Width,
		Height:       m.Height,
		GridSize:     m.GridSize,
		GridUnits:    m.GridUnits,
		IsActive:     m.IsActive,
		FogOfWar:     m.FogOfWar,
		CreatedAt:    m.CreatedAt,
	}
}

// cplFindOwnedMap resolves a map by id and verifies the primary user can
// access the campaign it belongs to.
func cplFindOwnedMap(ctx context.Context, h *MCPHandler, userID, mapID int64) (*ent.CampaignMap, error) {
	if mapID <= 0 {
		return nil, fmt.Errorf("map_id is required")
	}
	m, err := db.Client.CampaignMap.Get(ctx, mapID)
	if ent.IsNotFound(err) {
		return nil, fmt.Errorf("map not found")
	}
	if err != nil {
		log.Printf("mcp: get map: %v", err)
		return nil, fmt.Errorf("failed to query map")
	}
	owned, err := h.ownedCampaignsQuery(userID).Where(campaign.ID(m.CampaignID)).Exist(ctx)
	if err != nil {
		log.Printf("mcp: map access: %v", err)
		return nil, fmt.Errorf("failed to query map")
	}
	if !owned {
		return nil, fmt.Errorf("map not found")
	}
	return m, nil
}

// cplCreateCampaign resolves the single campaign a create tool targets.
func cplCreateCampaign(ctx context.Context, h *MCPHandler, userID, campaignID int64, campaignName string) (*ent.Campaign, error) {
	if campaignID <= 0 && strings.TrimSpace(campaignName) == "" {
		return nil, fmt.Errorf("provide either campaign_id or campaign")
	}
	return h.findOwnedCampaign(ctx, userID, campaignID, campaignName)
}

// mcpCampaignPlanningToolDefinitions returns the MCP tool definitions for
// session plans, party items, timeline events, maps/pins and campaign creation.
func mcpCampaignPlanningToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_session_plans",
			"description": "List session plans for campaigns the primary user owns or plays in, with title, date, status, notes, planned encounters, npc ids, player goals and expected duration. Filter by campaign and/or status.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only session plans in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"status":      map[string]any{"type": "string", "description": "Only session plans with this status."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_session_plan",
			"description": "Create a session plan in a campaign the primary user owns or plays in. Returns the created plan with decoded JSON columns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":        map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":           map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":              map[string]any{"type": "string", "description": "Session plan title (required)."},
				"session_date":       map[string]any{"type": "string", "description": "Session date (e.g. YYYY-MM-DD)."},
				"status":             map[string]any{"type": "string", "enum": []string{"draft", "planned", "ready", "completed", "cancelled"}, "description": "Status (default planned)."},
				"dm_notes":           map[string]any{"type": "string", "description": "DM notes."},
				"planned_encounters": map[string]any{"type": "array", "description": "Planned encounters as a JSON array."},
				"npc_ids":            map[string]any{"type": "array", "description": "NPC IDs as a JSON array."},
				"player_goals":       map[string]any{"type": "array", "description": "Player goals as a JSON array."},
				"expected_duration":  map[string]any{"type": "integer", "minimum": 0, "description": "Expected duration in minutes."},
			}, "title"),
		},
		{
			"name":        "list_party_items",
			"description": "List shared party items for campaigns the primary user owns or plays in, with name, quantity and notes. Filter by campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only party items in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_party_item",
			"description": "Add a shared party item to a campaign the primary user owns or plays in. Returns the created item.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"name":        map[string]any{"type": "string", "description": "Item name (required)."},
				"quantity":    map[string]any{"type": "integer", "minimum": 0, "description": "Quantity (default 1)."},
				"notes":       map[string]any{"type": "string", "description": "Notes."},
			}, "name"),
		},
		{
			"name":        "list_timeline_events",
			"description": "List timeline events for campaigns the primary user owns or plays in, ordered newest event date first. Filter by campaign and/or event_type.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only events in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"event_type":  map[string]any{"type": "string", "description": "Only events with this type."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_timeline_event",
			"description": "Create a timeline event in a campaign the primary user owns or plays in. Returns the created event.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":        map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":           map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":              map[string]any{"type": "string", "description": "Event title (required)."},
				"description":        map[string]any{"type": "string", "description": "Event description."},
				"event_date":         map[string]any{"type": "string", "description": "Event date (e.g. YYYY-MM-DD)."},
				"event_type":         map[string]any{"type": "string", "description": "Event type (default other)."},
				"importance":         map[string]any{"type": "integer", "minimum": 1, "maximum": 5, "description": "Importance 1-5 (default 1)."},
				"icon":               map[string]any{"type": "string", "description": "Icon class (default fa-star)."},
				"linked_entity_type": map[string]any{"type": "string", "description": "Linked entity type."},
				"linked_entity_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Linked entity ID."},
			}, "title"),
		},
		{
			"name":        "list_campaign_maps",
			"description": "List campaign maps for campaigns the primary user owns or plays in, with name, image URL, dimensions, grid settings and fog of war.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only maps in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_campaign_map",
			"description": "Create a map in a campaign the primary user owns or plays in. Returns the created map.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"name":        map[string]any{"type": "string", "description": "Map name (required)."},
				"image_url":   map[string]any{"type": "string", "description": "Map image URL or data."},
				"width":       map[string]any{"type": "integer", "minimum": 1, "description": "Map width (default 1000)."},
				"height":      map[string]any{"type": "integer", "minimum": 1, "description": "Map height (default 800)."},
				"grid_size":   map[string]any{"type": "integer", "minimum": 1, "description": "Grid cell size (default 50)."},
				"grid_units":  map[string]any{"type": "string", "description": "Grid units (default ft)."},
			}, "name"),
		},
		{
			"name":        "list_map_pins",
			"description": "List pins on a map owned by the primary user's campaigns, ordered by sort order then name.",
			"inputSchema": mcpInputSchema(map[string]any{
				"map_id": map[string]any{"type": "integer", "minimum": 1, "description": "Map ID."},
				"limit":  mcpLimitSchema(),
			}, "map_id"),
		},
		{
			"name":        "create_map_pin",
			"description": "Create a pin on a map owned by the primary user's campaigns. Returns the created pin.",
			"inputSchema": mcpInputSchema(map[string]any{
				"map_id":             map[string]any{"type": "integer", "minimum": 1, "description": "Map ID (required)."},
				"name":               map[string]any{"type": "string", "description": "Pin name (required)."},
				"type":               map[string]any{"type": "string", "description": "Pin type (default poi)."},
				"x":                  map[string]any{"type": "number", "description": "X coordinate."},
				"y":                  map[string]any{"type": "number", "description": "Y coordinate."},
				"icon":               map[string]any{"type": "string", "description": "Icon class (default fa-map-pin)."},
				"color":              map[string]any{"type": "string", "description": "Color hex (default #b8963e)."},
				"description":        map[string]any{"type": "string", "description": "Description."},
				"linked_entity_type": map[string]any{"type": "string", "description": "Linked entity type."},
				"linked_entity_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Linked entity ID."},
				"is_hidden":          map[string]any{"type": "boolean", "description": "Whether the pin is hidden."},
				"sort_order":         map[string]any{"type": "integer", "description": "Sort order."},
				"snap_to_grid":       map[string]any{"type": "boolean", "description": "Whether the pin snaps to grid."},
			}, "map_id", "name"),
		},
		{
			"name":        "create_campaign",
			"description": "Create a campaign owned by the primary user (as DM) with a dm membership. Returns the created campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"name":        map[string]any{"type": "string", "description": "Campaign name (required)."},
				"party_name":  map[string]any{"type": "string", "description": "Party name."},
				"description": map[string]any{"type": "string", "description": "Description."},
				"dm_notes":    map[string]any{"type": "string", "description": "DM notes."},
			}, "name"),
		},
	}
}

// mcpCampaignPlanningCallTool dispatches the campaign-planning lane's MCP tools.
func mcpCampaignPlanningCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	var result any
	var err error
	switch name {
	case "list_session_plans":
		result, err = h.cplListSessionPlans(ctx, userID, rawArgs)
	case "create_session_plan":
		result, err = h.cplCreateSessionPlan(ctx, userID, rawArgs)
	case "list_party_items":
		result, err = h.cplListPartyItems(ctx, userID, rawArgs)
	case "create_party_item":
		result, err = h.cplCreatePartyItem(ctx, userID, rawArgs)
	case "list_timeline_events":
		result, err = h.cplListTimelineEvents(ctx, userID, rawArgs)
	case "create_timeline_event":
		result, err = h.cplCreateTimelineEvent(ctx, userID, rawArgs)
	case "list_campaign_maps":
		result, err = h.cplListCampaignMaps(ctx, userID, rawArgs)
	case "create_campaign_map":
		result, err = h.cplCreateCampaignMap(ctx, userID, rawArgs)
	case "list_map_pins":
		result, err = h.cplListMapPins(ctx, userID, rawArgs)
	case "create_map_pin":
		result, err = h.cplCreateMapPin(ctx, userID, rawArgs)
	case "create_campaign":
		result, err = h.cplCreateCampaign(ctx, userID, rawArgs)
	default:
		return nil, false, nil
	}
	return result, true, err
}

func (h *MCPHandler) cplListSessionPlans(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Status     string `json:"status"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, names, err := h.mcpCampaignScope(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"session_plans": []cplSessionPlan{}, "count": 0}, nil
	}
	q := db.Client.SessionPlan.Query().Where(sessionplan.CampaignIDIn(ids...))
	if status := strings.TrimSpace(args.Status); status != "" {
		q = q.Where(sessionplan.Status(status))
	}
	rows, err := q.Order(ent.Desc(sessionplan.FieldSessionDate), ent.Desc(sessionplan.FieldID)).All(ctx)
	if err != nil {
		log.Printf("mcp: list_session_plans: %v", err)
		return nil, fmt.Errorf("failed to query session plans")
	}
	items := make([]cplSessionPlan, 0, len(rows))
	for _, row := range rows {
		items = append(items, cplSessionPlanFromEnt(row, names[row.CampaignID]))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"session_plans": items, "count": len(items)}, nil
}

func (h *MCPHandler) cplCreateSessionPlan(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID        int64           `json:"campaign_id"`
		Campaign          string          `json:"campaign"`
		Title             string          `json:"title"`
		SessionDate       string          `json:"session_date"`
		Status            string          `json:"status"`
		DMNotes           string          `json:"dm_notes"`
		PlannedEncounters json.RawMessage `json:"planned_encounters"`
		NpcIDs            json.RawMessage `json:"npc_ids"`
		PlayerGoals       json.RawMessage `json:"player_goals"`
		ExpectedDuration  int             `json:"expected_duration"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	ca, err := cplCreateCampaign(ctx, h, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(args.Status)
	if status == "" {
		status = "planned"
	}
	if !validSessionPlanStatus(status) {
		return nil, fmt.Errorf("status must be draft, planned, ready, completed, or cancelled")
	}
	plannedEncounters, err := cplJSONColumn(args.PlannedEncounters, "[]", "planned_encounters")
	if err != nil {
		return nil, err
	}
	if err := mcpRequireJSONArray(plannedEncounters, "planned_encounters"); err != nil {
		return nil, err
	}
	npcIDs, err := cplJSONColumn(args.NpcIDs, "[]", "npc_ids")
	if err != nil {
		return nil, err
	}
	if err := mcpRequireJSONArray(npcIDs, "npc_ids"); err != nil {
		return nil, err
	}
	if err := mcpValidateJSONIDArray(npcIDs, "npc_ids"); err != nil {
		return nil, err
	}
	if ids, err := mcpDecodeIDArray(npcIDs); err == nil && len(ids) > 0 {
		if err := mcpValidateOwnedIDs(ctx, "npcs", userID, ids, "npc_ids"); err != nil {
			return nil, err
		}
	}
	playerGoals, err := cplJSONColumn(args.PlayerGoals, "[]", "player_goals")
	if err != nil {
		return nil, err
	}
	if err := mcpRequireJSONArray(playerGoals, "player_goals"); err != nil {
		return nil, err
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	sp, err := db.Client.SessionPlan.Create().
		SetCampaignID(ca.ID).
		SetTitle(title).
		SetSessionDate(args.SessionDate).
		SetStatus(status).
		SetDmNotes(args.DMNotes).
		SetPlannedEncounters(plannedEncounters).
		SetNpcIds(npcIDs).
		SetPlayerGoals(playerGoals).
		SetExpectedDuration(args.ExpectedDuration).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_session_plan: %v", err)
		return nil, fmt.Errorf("failed to create session plan")
	}
	return cplSessionPlanFromEnt(sp, ca.Name), nil
}

func (h *MCPHandler) cplListPartyItems(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, names, err := h.mcpCampaignScope(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"party_items": []cplPartyItem{}, "count": 0}, nil
	}
	rows, err := db.Client.PartyItem.Query().
		Where(partyitem.CampaignIDIn(ids...)).
		Order(partyitem.ByName(), partyitem.ByID()).
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_party_items: %v", err)
		return nil, fmt.Errorf("failed to query party items")
	}
	items := make([]cplPartyItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, cplPartyItemFromEnt(row, names[row.CampaignID]))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"party_items": items, "count": len(items)}, nil
}

func (h *MCPHandler) cplCreatePartyItem(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Name       string `json:"name"`
		Quantity   *int   `json:"quantity"`
		Notes      string `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ca, err := cplCreateCampaign(ctx, h, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	create := db.Client.PartyItem.Create().
		SetCampaignID(ca.ID).
		SetName(name).
		SetNotes(args.Notes)
	if args.Quantity != nil {
		if *args.Quantity < 0 {
			return nil, fmt.Errorf("quantity must be zero or greater")
		}
		create.SetQuantity(*args.Quantity)
	}
	item, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_party_item: %v", err)
		return nil, fmt.Errorf("failed to create party item")
	}
	return cplPartyItemFromEnt(item, ca.Name), nil
}

func (h *MCPHandler) cplListTimelineEvents(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		EventType  string `json:"event_type"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, names, err := h.mcpCampaignScope(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"timeline_events": []cplTimelineEvent{}, "count": 0}, nil
	}
	q := db.Client.CampaignTimelineEvent.Query().Where(campaigntimelineevent.CampaignIDIn(ids...))
	if eventType := strings.TrimSpace(args.EventType); eventType != "" {
		q = q.Where(campaigntimelineevent.EventType(eventType))
	}
	rows, err := q.Order(ent.Desc(campaigntimelineevent.FieldEventDate), ent.Desc(campaigntimelineevent.FieldCreatedAt), ent.Desc(campaigntimelineevent.FieldID)).All(ctx)
	if err != nil {
		log.Printf("mcp: list_timeline_events: %v", err)
		return nil, fmt.Errorf("failed to query timeline events")
	}
	items := make([]cplTimelineEvent, 0, len(rows))
	for _, row := range rows {
		items = append(items, cplTimelineEventFromEnt(row, names[row.CampaignID]))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"timeline_events": items, "count": len(items)}, nil
}

func (h *MCPHandler) cplCreateTimelineEvent(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID       int64  `json:"campaign_id"`
		Campaign         string `json:"campaign"`
		Title            string `json:"title"`
		Description      string `json:"description"`
		EventDate        string `json:"event_date"`
		EventType        string `json:"event_type"`
		Importance       int    `json:"importance"`
		Icon             string `json:"icon"`
		LinkedEntityType string `json:"linked_entity_type"`
		LinkedEntityID   *int64 `json:"linked_entity_id"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	ca, err := cplCreateCampaign(ctx, h, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	eventType := strings.TrimSpace(args.EventType)
	if eventType == "" {
		eventType = "other"
	}
	if !validTimelineEventType(eventType) {
		return nil, fmt.Errorf("event_type must be session, quest, combat, discovery, npc, location, milestone, or other")
	}
	icon := strings.TrimSpace(args.Icon)
	if icon == "" {
		icon = "fa-star"
	}
	importance := args.Importance
	if importance < 1 {
		importance = 1
	}
	if importance > 5 {
		importance = 5
	}
	create := db.Client.CampaignTimelineEvent.Create().
		SetCampaignID(ca.ID).
		SetTitle(title).
		SetDescription(args.Description).
		SetEventDate(args.EventDate).
		SetEventType(eventType).
		SetImportance(importance).
		SetIcon(icon).
		SetLinkedEntityType(args.LinkedEntityType)
	if args.LinkedEntityID != nil {
		if *args.LinkedEntityID <= 0 {
			return nil, fmt.Errorf("linked_entity_id must be a positive integer")
		}
		if err := mcpValidateLinkedEntity(ctx, userID, ca.ID, strings.TrimSpace(args.LinkedEntityType), *args.LinkedEntityID); err != nil {
			return nil, err
		}
		create.SetLinkedEntityID(*args.LinkedEntityID)
	}
	ev, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_timeline_event: %v", err)
		return nil, fmt.Errorf("failed to create timeline event")
	}
	return cplTimelineEventFromEnt(ev, ca.Name), nil
}

func (h *MCPHandler) cplListCampaignMaps(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, names, err := h.mcpCampaignScope(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"maps": []cplCampaignMap{}, "count": 0}, nil
	}
	rows, err := db.Client.CampaignMap.Query().
		Where(campaignmap.CampaignIDIn(ids...)).
		Order(campaignmap.ByName(), campaignmap.ByID()).
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_campaign_maps: %v", err)
		return nil, fmt.Errorf("failed to query campaign maps")
	}
	items := make([]cplCampaignMap, 0, len(rows))
	for _, row := range rows {
		items = append(items, cplCampaignMapFromEnt(row, names[row.CampaignID]))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"maps": items, "count": len(items)}, nil
}

func (h *MCPHandler) cplCreateCampaignMap(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Name       string `json:"name"`
		ImageURL   string `json:"image_url"`
		Width      *int   `json:"width"`
		Height     *int   `json:"height"`
		GridSize   *int   `json:"grid_size"`
		GridUnits  string `json:"grid_units"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ca, err := cplCreateCampaign(ctx, h, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if !mcnIsCampaignDM(ctx, userID, ca.ID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can create maps")
	}
	if args.Width != nil && (*args.Width < 100 || *args.Width > 20000) {
		return nil, fmt.Errorf("width must be between 100 and 20000")
	}
	if args.Height != nil && (*args.Height < 100 || *args.Height > 20000) {
		return nil, fmt.Errorf("height must be between 100 and 20000")
	}
	if args.GridSize != nil && (*args.GridSize < 5 || *args.GridSize > 500) {
		return nil, fmt.Errorf("grid_size must be between 5 and 500")
	}
	gridUnits := strings.TrimSpace(args.GridUnits)
	if gridUnits == "" {
		gridUnits = "ft"
	}
	create := db.Client.CampaignMap.Create().
		SetCampaignID(ca.ID).
		SetName(name).
		SetImageURL(args.ImageURL).
		SetGridUnits(gridUnits).
		SetFogOfWar("[]")
	if args.Width != nil {
		create.SetWidth(*args.Width)
	}
	if args.Height != nil {
		create.SetHeight(*args.Height)
	}
	if args.GridSize != nil {
		create.SetGridSize(*args.GridSize)
	}
	m, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_campaign_map: %v", err)
		return nil, fmt.Errorf("failed to create campaign map")
	}
	return cplCampaignMapFromEnt(m, ca.Name), nil
}

func (h *MCPHandler) cplListMapPins(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		MapID int64 `json:"map_id"`
		Limit int   `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	m, err := cplFindOwnedMap(ctx, h, userID, args.MapID)
	if err != nil {
		return nil, err
	}
	rows, err := db.Client.CampaignMapPin.Query().
		Where(campaignmappin.MapID(m.ID)).
		Order(campaignmappin.BySortOrder(), campaignmappin.ByName(), campaignmappin.ByID()).
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_map_pins: %v", err)
		return nil, fmt.Errorf("failed to query map pins")
	}
	items := make([]MapPin, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapPinResponse(row))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"pins": items, "count": len(items)}, nil
}

func (h *MCPHandler) cplCreateMapPin(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		MapID            int64   `json:"map_id"`
		Name             string  `json:"name"`
		Type             string  `json:"type"`
		X                float64 `json:"x"`
		Y                float64 `json:"y"`
		Icon             string  `json:"icon"`
		Color            string  `json:"color"`
		Description      string  `json:"description"`
		LinkedEntityType string  `json:"linked_entity_type"`
		LinkedEntityID   *int64  `json:"linked_entity_id"`
		IsHidden         bool    `json:"is_hidden"`
		SortOrder        int     `json:"sort_order"`
		SnapToGrid       bool    `json:"snap_to_grid"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	m, err := cplFindOwnedMap(ctx, h, userID, args.MapID)
	if err != nil {
		return nil, err
	}
	if !mcnIsCampaignDM(ctx, userID, m.CampaignID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can create map pins")
	}
	pinType := strings.TrimSpace(args.Type)
	if pinType == "" {
		pinType = "poi"
	}
	icon := strings.TrimSpace(args.Icon)
	if icon == "" {
		icon = "fa-map-pin"
	}
	color := strings.TrimSpace(args.Color)
	if color == "" {
		color = "#b8963e"
	}
	create := db.Client.CampaignMapPin.Create().
		SetMapID(m.ID).
		SetName(name).
		SetType(pinType).
		SetX(args.X).
		SetY(args.Y).
		SetIcon(icon).
		SetColor(color).
		SetDescription(args.Description).
		SetLinkedEntityType(args.LinkedEntityType).
		SetIsHidden(args.IsHidden).
		SetSortOrder(args.SortOrder).
		SetSnapToGrid(args.SnapToGrid)
	if args.LinkedEntityID != nil {
		if *args.LinkedEntityID <= 0 {
			return nil, fmt.Errorf("linked_entity_id must be a positive integer")
		}
		if err := mcpValidateLinkedEntity(ctx, userID, m.CampaignID, strings.TrimSpace(args.LinkedEntityType), *args.LinkedEntityID); err != nil {
			return nil, err
		}
		create.SetLinkedEntityID(*args.LinkedEntityID)
	}
	pin, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_map_pin: %v", err)
		return nil, fmt.Errorf("failed to create map pin")
	}
	return mapPinResponse(pin), nil
}

func (h *MCPHandler) cplCreateCampaign(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Name        string `json:"name"`
		PartyName   string `json:"party_name"`
		Description string `json:"description"`
		DMNotes     string `json:"dm_notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ca, err := db.Client.Campaign.Create().
		SetUserID(userID).
		SetName(name).
		SetPartyName(args.PartyName).
		SetDescription(args.Description).
		SetDmNotes(args.DMNotes).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_campaign: %v", err)
		return nil, fmt.Errorf("failed to create campaign")
	}
	if err := db.Client.CampaignMember.Create().
		SetCampaignID(ca.ID).
		SetUserID(userID).
		SetRole("dm").
		OnConflict(sql.ResolveWithIgnore()).
		Exec(ctx); err != nil {
		log.Printf("mcp: create_campaign member: %v", err)
		return nil, fmt.Errorf("failed to create campaign membership")
	}
	return cplCampaign{
		ID:          ca.ID,
		UserID:      ca.UserID,
		Name:        ca.Name,
		PartyName:   ca.PartyName,
		Description: ca.Description,
		DMNotes:     ca.DmNotes,
		CreatedAt:   ca.CreatedAt,
	}, nil
}
