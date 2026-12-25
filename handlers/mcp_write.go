package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"villum/db"
	"villum/ent"
	"villum/ent/character"
)

// mcpWritesEnabled reports whether opt-in mutating tools are enabled via
// MCP_WRITES (1/true/yes/enabled, case-insensitive). Read-only tools stay
// available regardless.
func mcpWritesEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MCP_WRITES"))) {
	case "1", "true", "yes", "enabled":
		return true
	}
	return false
}

// mcpToolIsMutating classifies a tool name as read-only or mutating. Every
// read tool starts with list_, get_ or search_; all other tools (create_,
// update_, delete_, actions) mutate state.
func mcpToolIsMutating(name string) bool {
	switch {
	case strings.HasPrefix(name, "list_"),
		strings.HasPrefix(name, "get_"),
		strings.HasPrefix(name, "search_"):
		return false
	}
	return true
}

// isAdminUser reports whether userID has the site admin role.
func isAdminUser(ctx context.Context, userID int64) (bool, error) {
	var role string
	err := db.DB.QueryRowContext(ctx, `SELECT role FROM users WHERE id = ?`, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return role == "admin" || role == "owner", nil
}

// isCampaignDMForUser is the single shared campaign DM policy: a site admin,
// the campaign owner, or a campaign_members row with role='dm'.
func isCampaignDMForUser(ctx context.Context, userID, campaignID int64) (bool, error) {
	if campaignID <= 0 {
		return false, fmt.Errorf("campaign_id must be positive")
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if admin {
		return true, nil
	}
	var ownerID int64
	err = db.DB.QueryRowContext(ctx, `SELECT user_id FROM campaigns WHERE id = ?`, campaignID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if ownerID == userID {
		return true, nil
	}
	var count int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM campaign_members WHERE campaign_id = ? AND user_id = ? AND role = 'dm'`,
		campaignID, userID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// isCampaignMemberForUser reports whether userID is an admin, the campaign
// owner, or any member of the campaign.
func isCampaignMemberForUser(ctx context.Context, userID, campaignID int64) (bool, error) {
	if campaignID <= 0 {
		return false, fmt.Errorf("campaign_id must be positive")
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if admin {
		return true, nil
	}
	var ownerID int64
	err = db.DB.QueryRowContext(ctx, `SELECT user_id FROM campaigns WHERE id = ?`, campaignID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if ownerID == userID {
		return true, nil
	}
	var count int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM campaign_members WHERE campaign_id = ? AND user_id = ?`,
		campaignID, userID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// isDMOfCharacterForUser reports whether userID is admin or DM of a campaign
// the character belongs to.
func isDMOfCharacterForUser(ctx context.Context, userID, characterID int64) (bool, error) {
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if admin {
		return true, nil
	}
	var count int
	err = db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM campaign_characters cc
		 JOIN campaigns c ON c.id = cc.campaign_id
		 WHERE cc.character_id = ?
		   AND (c.user_id = ? OR EXISTS (
		     SELECT 1 FROM campaign_members cm
		     WHERE cm.campaign_id = c.id AND cm.user_id = ? AND cm.role = 'dm'
		   ))`, characterID, userID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// canEditCharacterForUser mirrors the REST canEditCharacter policy: admins can
// edit any character; the character owner can edit their own character; and a
// campaign DM may edit characters attached to their campaign (including linked
// characters played in that campaign). No other user can edit it.
func canEditCharacterForUser(ctx context.Context, userID int64, ch *ent.Character) (bool, error) {
	if ch == nil {
		return false, nil
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if admin {
		return true, nil
	}
	if ch.UserID == userID {
		return true, nil
	}
	return isDMOfCharacterForUser(ctx, userID, ch.ID)
}

// mcpResolveCharacterForEdit resolves character_id/character and enforces the
// shared character edit policy. It returns the character.
func mcpResolveCharacterForEdit(ctx context.Context, userID, id int64, name string) (*ent.Character, error) {
	ch, err := resolveMCPCharacterAny(ctx, id, name)
	if err != nil {
		return nil, err
	}
	ok, err := canEditCharacterForUser(ctx, userID, ch)
	if err != nil {
		log.Printf("mcp: character access: %v", err)
		return nil, fmt.Errorf("failed to check character access")
	}
	if !ok {
		return nil, fmt.Errorf("access denied: character not found")
	}
	return ch, nil
}

func resolveMCPCharacterAny(ctx context.Context, id int64, name string) (*ent.Character, error) {
	name = strings.TrimSpace(name)
	if id <= 0 && name == "" {
		return nil, fmt.Errorf("provide either id or character_id or character name")
	}
	if id > 0 {
		ch, err := db.Client.Character.Query().Where(character.ID(id)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("character with id %d not found", id)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to query character")
		}
		return ch, nil
	}
	matches, err := db.Client.Character.Query().Where(character.NameEqualFold(name)).Limit(2).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query character")
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("character %q not found", name)
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("character name %q is ambiguous; use id", name)
	}
	return matches[0], nil
}

// mcpValidateOwnedIDs verifies every id exists in table and is owned by userID
// (tables with user_id) or is visible through an allowed campaign scope.
func mcpValidateOwnedIDs(ctx context.Context, table string, userID int64, ids []int64, field string) error {
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		if id <= 0 {
			return fmt.Errorf("%s must contain positive integer ids", field)
		}
		var count int
		if err := db.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM `+table+` WHERE id = ? AND user_id = ?`, id, userID).Scan(&count); err != nil {
			log.Printf("mcp: validate %s: %v", field, err)
			return fmt.Errorf("failed to validate %s", field)
		}
		if count == 0 {
			return fmt.Errorf("%s references id %d that does not exist or is not accessible", field, id)
		}
	}
	return nil
}

// mcpValidateUploadIDs verifies each upload exists and the primary user can
// access it (admin, owner chain, or shared by them).
func mcpValidateUploadIDs(ctx context.Context, userID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if id <= 0 {
			return fmt.Errorf("media_upload_ids must contain positive ids")
		}
		var count int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM uploads WHERE id = ?`, id).Scan(&count); err != nil || count == 0 {
			return fmt.Errorf("media upload %d not found", id)
		}
		if admin {
			continue
		}
		if !canShareUpload(userID, id) {
			return fmt.Errorf("access denied: media upload %d is not yours", id)
		}
	}
	return nil
}

// mcpDecodeIDArray parses a JSON array of positive integer IDs.
func mcpDecodeIDArray(raw string) ([]int64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	var ids []int64
	if err := json.Unmarshal([]byte(trimmed), &ids); err != nil {
		return nil, fmt.Errorf("must be a JSON array of integers")
	}
	return ids, nil
}

func mcpValidateJSONIDArray(raw, field string) error {
	ids, err := mcpDecodeIDArray(raw)
	if err != nil {
		return fmt.Errorf("%s %v", field, err)
	}
	for _, id := range ids {
		if id <= 0 {
			return fmt.Errorf("%s must contain positive integer ids", field)
		}
	}
	return nil
}

// mcpValidateLinkedEntity checks a loose linked_entity_type/id pair points to
// an entity the primary user can see (owned by the user or in the campaign).
func mcpValidateLinkedEntity(ctx context.Context, userID, campaignID int64, entityType string, id int64) error {
	if id <= 0 {
		return fmt.Errorf("linked_entity_id must be positive")
	}
	entityType = strings.ToLower(strings.TrimSpace(entityType))
	if entityType == "" {
		return fmt.Errorf("linked_entity_type is required when linked_entity_id is set")
	}
	var count int
	var err error
	switch entityType {
	case "character", "characters", "npc", "npcs", "location", "locations":
		table := entityType
		if !strings.HasSuffix(table, "s") {
			table += "s"
		}
		if table == "characters" {
			err = db.DB.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM characters ch WHERE ch.id = ? AND (ch.user_id = ? OR EXISTS (
					SELECT 1 FROM campaign_characters cc JOIN campaigns c ON c.id = cc.campaign_id
					WHERE cc.character_id = ch.id AND (c.user_id = ? OR EXISTS (
						SELECT 1 FROM campaign_members cm WHERE cm.campaign_id = c.id AND cm.user_id = ? AND cm.role='dm'
					))))`, id, userID, userID, userID).Scan(&count)
		} else {
			err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table+` WHERE id = ? AND user_id = ?`, id, userID).Scan(&count)
		}
	case "quest", "quests":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_quests q WHERE q.id = ? AND q.campaign_id = ?`, id, campaignID).Scan(&count)
	case "note", "notes":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_notes n WHERE n.id = ? AND n.campaign_id = ?`, id, campaignID).Scan(&count)
	case "wiki", "wiki_page", "wiki_pages":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_wiki_pages w WHERE w.id = ? AND w.campaign_id = ?`, id, campaignID).Scan(&count)
	case "session_plan", "session_plans":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_plans s WHERE s.id = ? AND s.campaign_id = ?`, id, campaignID).Scan(&count)
	case "map", "maps":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_maps m WHERE m.id = ? AND m.campaign_id = ?`, id, campaignID).Scan(&count)
	case "map_pin", "map_pins":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_map_pins p JOIN campaign_maps m ON m.id = p.map_id WHERE p.id = ? AND m.campaign_id = ?`, id, campaignID).Scan(&count)
	case "timeline", "timeline_event", "timeline_events":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_timeline_events e WHERE e.id = ? AND e.campaign_id = ?`, id, campaignID).Scan(&count)
	case "recap", "recaps":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_recaps r WHERE r.id = ? AND r.campaign_id = ?`, id, campaignID).Scan(&count)
	case "knowledge":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_knowledge k WHERE k.id = ? AND k.campaign_id = ?`, id, campaignID).Scan(&count)
	case "party_item", "party_items":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM party_items p WHERE p.id = ? AND p.campaign_id = ?`, id, campaignID).Scan(&count)
	case "encounter", "encounters":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM encounter_templates e WHERE e.id = ? AND e.user_id = ?`, id, userID).Scan(&count)
	case "oneshot", "oneshot_adventure", "oneshot_adventures":
		err = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM oneshot_adventures a WHERE a.id = ? AND a.user_id = ?`, id, userID).Scan(&count)
	default:
		return fmt.Errorf("unsupported linked_entity_type %q", entityType)
	}
	if err != nil {
		log.Printf("mcp: validate linked entity: %v", err)
		return fmt.Errorf("failed to validate linked_entity_id")
	}
	if count == 0 {
		return fmt.Errorf("linked_entity_id %d not found or not accessible for type %s", id, entityType)
	}
	return nil
}

func validSessionPlanStatus(s string) bool {
	switch s {
	case "draft", "planned", "ready", "completed", "cancelled":
		return true
	}
	return false
}

func validTimelineEventType(s string) bool {
	switch s {
	case "session", "quest", "combat", "discovery", "npc", "location", "milestone", "other":
		return true
	}
	return false
}

func mcpNow() string { return time.Now().UTC().Format(time.RFC3339) }

func mcpSQLNow() string { return time.Now().UTC().Format("2006-01-02 15:04:05") }

// ─── Generic CRUD engine ─────────────────────────────────────────────────

type mcpEntityField struct {
	Type   string // string, integer, number, boolean
	Column string
	Enum   []string
	Min    *float64
	Max    *float64
	JSON   bool
}

func mcpFloat(v float64) *float64 { return &v }

type mcpEntitySpec struct {
	Table        string
	Label        string
	Scope        string // character | campaign_member | campaign_dm | user
	Fields       map[string]mcpEntityField
	HasUpdatedAt bool
	ExtraColumns []string // columns accepted and written but not returned
	NoIDInOutput bool
}

var mcpEntitySpecs = map[string]mcpEntitySpec{
	"inventory_item": {
		Table: "inventory", Label: "inventory item", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "quantity": {Type: "integer"},
			"weight": {Type: "number"}, "category": {Type: "string", Enum: []string{"weapon", "armor", "gear", "tool", "consumable", "magic", "ammunition"}},
			"damage_dice": {Type: "string"}, "damage_type": {Type: "string"},
			"weapon_properties": {Type: "string"}, "ac_bonus": {Type: "integer"},
			"armor_type": {Type: "string"}, "description": {Type: "string"},
			"is_equipped": {Type: "boolean"}, "is_magical": {Type: "boolean"},
			"attunement": {Type: "boolean"}, "is_identified": {Type: "boolean"},
			"notes": {Type: "string"}, "attack_ability": {Type: "string"},
			"attack_bonus": {Type: "integer"}, "compendium_equipment_id": {Type: "integer"},
			"compendium_entry_id": {Type: "integer"},
		},
	},
	"character_spell": {
		Table: "spells", Label: "character spell", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "level": {Type: "integer", Min: mcpFloat(0), Max: mcpFloat(9)},
			"school": {Type: "string"}, "casting_time": {Type: "string"}, "range": {Type: "string"},
			"components": {Type: "string"}, "duration": {Type: "string"}, "description": {Type: "string"},
			"prepared": {Type: "boolean"}, "always_prepared": {Type: "boolean"},
			"source": {Type: "string"}, "notes": {Type: "string"},
			"compendium_spell_id": {Type: "integer"}, "compendium_entry_id": {Type: "integer"},
		},
	},
	"character_feature": {
		Table: "character_features", Label: "character feature", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "description": {Type: "string"}, "source": {Type: "string"},
			"level_gained": {Type: "integer", Min: mcpFloat(0)}, "compendium_entry_id": {Type: "integer"},
		},
	},
	"character_quest": {
		Table: "quests", Label: "character quest", Scope: "character", HasUpdatedAt: true,
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "description": {Type: "string"},
			"status":     {Type: "string", Enum: []string{"available", "active", "complete", "failed", "abandoned"}},
			"objectives": {Type: "string"}, "rewards": {Type: "string"}, "notes": {Type: "string"},
		},
	},
	"character_session": {
		Table: "sessions", Label: "character session", Scope: "character",
		Fields: map[string]mcpEntityField{
			"session_date": {Type: "string"}, "title": {Type: "string"}, "notes": {Type: "string"},
			"xp_earned": {Type: "integer"}, "gold_earned": {Type: "integer"}, "important_events": {Type: "string"},
		},
	},
	"journal_entry": {
		Table: "journal", Label: "journal entry", Scope: "character",
		Fields: map[string]mcpEntityField{
			"title": {Type: "string"}, "entry": {Type: "string"}, "entry_date": {Type: "string"},
		},
	},
	"character_note": {
		Table: "character_notes", Label: "character note", Scope: "character", HasUpdatedAt: true,
		Fields: map[string]mcpEntityField{
			"title": {Type: "string"}, "content": {Type: "string"},
			"visibility": {Type: "string", Enum: []string{"player", "dm", "both"}},
			"category":   {Type: "string", Enum: []string{"general", "backstory", "quest", "lore", "dm", "other"}},
		},
	},
	"character_resource": {
		Table: "character_resources", Label: "character resource", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "current": {Type: "integer", Min: mcpFloat(0)},
			"max": {Type: "integer", Min: mcpFloat(0)}, "short_rest_recovery": {Type: "integer", Min: mcpFloat(0)},
			"long_rest_recovery": {Type: "integer", Min: mcpFloat(0)}, "icon": {Type: "string"},
			"sort_order": {Type: "integer"},
		},
	},
	"downtime_activity": {
		Table: "downtime_activities", Label: "downtime activity", Scope: "character", HasUpdatedAt: true,
		Fields: map[string]mcpEntityField{
			"activity_type": {Type: "string", Enum: mcpCRDowntimeTypes}, "name": {Type: "string"},
			"description": {Type: "string"}, "dc": {Type: "integer", Min: mcpFloat(0)},
			"days_required": {Type: "integer", Min: mcpFloat(0)}, "days_completed": {Type: "integer", Min: mcpFloat(0)},
			"cost_per_day": {Type: "number", Min: mcpFloat(0)}, "total_cost": {Type: "number", Min: mcpFloat(0)},
			"reward": {Type: "string"}, "status": {Type: "string", Enum: []string{"in-progress", "complete", "failed"}},
			"notes": {Type: "string"},
		},
	},
	"character_crafting": {
		Table: "character_crafting", Label: "character crafting project", Scope: "character",
		Fields: map[string]mcpEntityField{
			"recipe_id": {Type: "integer"}, "name": {Type: "string"},
			"progress_hours": {Type: "number", Min: mcpFloat(0)}, "total_hours_required": {Type: "number", Min: mcpFloat(0)},
			"dc": {Type: "integer", Min: mcpFloat(0)}, "status": {Type: "string", Enum: []string{"in-progress", "complete", "abandoned"}},
			"materials_allocated": {Type: "string", JSON: true}, "notes": {Type: "string"},
		},
	},
	"character_class": {
		Table: "character_classes", Label: "character class", Scope: "character",
		Fields: map[string]mcpEntityField{
			"class": {Type: "string"}, "subclass": {Type: "string"},
			"level": {Type: "integer", Min: mcpFloat(1), Max: mcpFloat(20)}, "hit_dice": {Type: "string"},
		},
	},
	"character_proficiency": {
		Table: "character_proficiencies", Label: "character proficiency", Scope: "character",
		Fields: map[string]mcpEntityField{
			"type": {Type: "string", Enum: []string{"skill", "save", "tool", "weapon", "armor", "language", "other"}},
			"name": {Type: "string"},
		},
	},
	"character_location": {
		Table: "character_locations", Label: "character location link", Scope: "character",
		Fields: map[string]mcpEntityField{
			"relationship": {Type: "string", Enum: []string{"current", "hometown", "visited", "headquarters", "quest", "other"}},
			"notes":        {Type: "string"},
		},
	},
	"character_npc": {
		Table: "character_npcs", Label: "character NPC link", Scope: "character",
		Fields: map[string]mcpEntityField{
			"relationship": {Type: "string", Enum: []string{"ally", "enemy", "family", "contact", "acquaintance", "pet", "deity", "other"}},
			"notes":        {Type: "string"},
		},
	},
	"character_level_plan": {
		Table: "level_up_plans", Label: "character level plan", Scope: "character", HasUpdatedAt: true,
		Fields: map[string]mcpEntityField{
			"target_level": {Type: "integer", Min: mcpFloat(1), Max: mcpFloat(20)},
			"plan_data":    {Type: "string", JSON: true}, "notes": {Type: "string"},
		},
	},
	"condition": {
		Table: "character_conditions", Label: "condition", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name":   {Type: "string"},
			"type":   {Type: "string", Enum: []string{"blinded", "charmed", "deafened", "exhaustion", "frightened", "grappled", "incapacitated", "invisible", "paralyzed", "petrified", "poisoned", "prone", "restrained", "stunned", "unconscious", "concentration", "other"}},
			"source": {Type: "string"}, "duration": {Type: "integer", Min: mcpFloat(0)},
			"duration_type": {Type: "string", Enum: []string{"round", "minute", "hour", "day", "permanent"}},
			"saving_throw":  {Type: "string"}, "save_dc": {Type: "integer", Min: mcpFloat(0)},
			"description": {Type: "string"},
		},
	},
	"feat": {
		Table: "character_feats", Label: "feat", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "description": {Type: "string"}, "prerequisites": {Type: "string"},
			"source": {Type: "string"}, "level_gained": {Type: "integer", Min: mcpFloat(0)},
		},
	},
	"companion": {
		Table: "companions", Label: "companion", Scope: "character",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "type": {Type: "string", Enum: []string{"familiar", "mount", "companion", "summoned", "pet"}},
			"race": {Type: "string"}, "hp_max": {Type: "integer", Min: mcpFloat(0)},
			"hp_current": {Type: "integer", Min: mcpFloat(0)}, "ac": {Type: "integer", Min: mcpFloat(0)},
			"str": {Type: "integer"}, "dex": {Type: "integer"}, "con": {Type: "integer"},
			"int": {Type: "integer"}, "wis": {Type: "integer"}, "cha": {Type: "integer"},
			"speed": {Type: "integer", Min: mcpFloat(0)}, "abilities": {Type: "string"},
			"notes": {Type: "string"}, "portrait_url": {Type: "string"}, "is_alive": {Type: "boolean"},
		},
	},
	"personal_location": {
		Table: "locations", Label: "location", Scope: "user",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "type": {Type: "string"}, "description": {Type: "string"},
			"parent_id": {Type: "integer", Min: mcpFloat(1)},
			"latitude":  {Type: "number"}, "longitude": {Type: "number"},
		},
	},
	"personal_npc": {
		Table: "npcs", Label: "NPC", Scope: "user",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "race": {Type: "string"}, "class": {Type: "string"},
			"description": {Type: "string"}, "notes": {Type: "string"},
			"str": {Type: "integer"}, "dex": {Type: "integer"}, "con": {Type: "integer"},
			"int": {Type: "integer"}, "wis": {Type: "integer"}, "cha": {Type: "integer"},
			"hp_max": {Type: "integer"}, "hp_current": {Type: "integer"}, "ac": {Type: "integer"},
			"speed": {Type: "integer"}, "skills": {Type: "string"}, "saves": {Type: "string"},
			"features": {Type: "string"}, "actions": {Type: "string"}, "backstory": {Type: "string"},
			"portrait_url": {Type: "string"}, "is_alive": {Type: "boolean"}, "is_full": {Type: "boolean"},
		},
	},
	"crafting_recipe": {
		Table: "crafting_recipes", Label: "crafting recipe", Scope: "user",
		Fields: map[string]mcpEntityField{
			"name": {Type: "string"}, "description": {Type: "string"},
			"category":            {Type: "string", Enum: []string{"potion", "scroll", "magic-item", "poison", "other"}},
			"difficulty_dc":       {Type: "integer", Min: mcpFloat(0)},
			"crafting_time_hours": {Type: "number", Min: mcpFloat(0)},
			"required_tools":      {Type: "string", JSON: true}, "required_materials": {Type: "string", JSON: true},
			"result_item_name": {Type: "string"}, "result_item_category": {Type: "string"},
			"result_quantity": {Type: "integer", Min: mcpFloat(0)}, "result_description": {Type: "string"},
			"notes": {Type: "string"},
		},
	},
	"campaign_note": {
		Table: "campaign_notes", Label: "campaign note", Scope: "campaign_member", HasUpdatedAt: true,
		Fields: map[string]mcpEntityField{
			"title": {Type: "string"}, "content": {Type: "string"},
			"visibility":  {Type: "string", Enum: []string{"party", "dm"}},
			"status":      {Type: "string", Enum: []string{"open", "resolved"}},
			"linked_type": {Type: "string"}, "linked_id": {Type: "integer", Min: mcpFloat(1)},
		},
	},
	"campaign_todo": {
		Table: "campaign_todos", Label: "campaign todo", Scope: "campaign_member", HasUpdatedAt: true,
		Fields: map[string]mcpEntityField{
			"title": {Type: "string"}, "notes": {Type: "string"},
			"is_done": {Type: "boolean"}, "due_date": {Type: "string"},
			"sort_order": {Type: "integer"},
		},
	},
}

func mcpEntityToolName(verb, label string) string {
	return verb + "_" + strings.ReplaceAll(label, " ", "_")
}

func mcpFieldSchema(f mcpEntityField) map[string]any {
	m := map[string]any{"type": f.Type}
	if f.Type == "integer" {
		m["type"] = "integer"
	}
	if len(f.Enum) > 0 {
		m["enum"] = f.Enum
	}
	if f.Min != nil {
		m["minimum"] = *f.Min
	}
	if f.Max != nil {
		m["maximum"] = *f.Max
	}
	if f.JSON {
		m["description"] = "JSON value (array or object)."
	}
	return m
}

func mcpEntityDefs() []map[string]any {
	labels := make([]string, 0, len(mcpEntitySpecs))
	for label := range mcpEntitySpecs {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	out := make([]map[string]any, 0, len(labels)*2)
	for _, label := range labels {
		spec := mcpEntitySpecs[label]
		updateProps := map[string]any{
			"id": map[string]any{"type": "integer", "minimum": 1, "description": "Row ID to update."},
		}
		for name, f := range spec.Fields {
			updateProps[name] = mcpFieldSchema(f)
		}
		out = append(out, map[string]any{
			"name":        "update_" + label,
			"description": fmt.Sprintf("Update fields on one %s owned by or editable by the primary user.", spec.Label),
			"inputSchema": mcpInputSchema(updateProps, "id"),
		})
		out = append(out, map[string]any{
			"name":        "delete_" + label,
			"description": fmt.Sprintf("Delete one %s owned by or editable by the primary user.", spec.Label),
			"inputSchema": mcpInputSchema(map[string]any{
				"id": map[string]any{"type": "integer", "minimum": 1, "description": "Row ID to delete."},
			}, "id"),
		})
	}
	// Friendly aliases matching the existing list_locations/list_npcs read tools.
	for _, alias := range []struct{ tool, spec string }{
		{"update_location", "personal_location"},
		{"delete_location", "personal_location"},
		{"update_npc", "personal_npc"},
		{"delete_npc", "personal_npc"},
	} {
		spec := mcpEntitySpecs[alias.spec]
		base := "update_"
		props := map[string]any{"id": map[string]any{"type": "integer", "minimum": 1, "description": "Row ID to update."}}
		if strings.HasPrefix(alias.tool, "delete_") {
			base = "delete_"
			props = map[string]any{"id": map[string]any{"type": "integer", "minimum": 1, "description": "Row ID to delete."}}
		} else {
			for name, f := range spec.Fields {
				props[name] = mcpFieldSchema(f)
			}
		}
		_ = base
		out = append(out, map[string]any{
			"name":        alias.tool,
			"description": fmt.Sprintf("Update/delete %s owned by the primary user (alias).", spec.Label),
			"inputSchema": mcpInputSchema(props, "id"),
		})
	}
	return out
}

func mcpDecodeRawObject(raw json.RawMessage) (map[string]json.RawMessage, error) {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "null" {
		return map[string]json.RawMessage{}, nil
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil {
		return nil, fmt.Errorf("invalid tool arguments: %v", err)
	}
	if obj == nil {
		obj = map[string]json.RawMessage{}
	}
	return obj, nil
}

func mcpValidateSpecField(name string, f mcpEntityField, raw json.RawMessage) (any, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	switch f.Type {
	case "string":
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s must be a string", name)
		}
		if len(f.Enum) > 0 {
			ok := false
			for _, e := range f.Enum {
				if v == e {
					ok = true
					break
				}
			}
			if !ok {
				return nil, fmt.Errorf("%s must be one of %s", name, strings.Join(f.Enum, ", "))
			}
		}
		if f.JSON {
			if strings.TrimSpace(v) == "" {
				return "[]", nil
			}
			if !json.Valid([]byte(v)) {
				return nil, fmt.Errorf("%s must be valid JSON", name)
			}
		}
		return v, nil
	case "integer":
		var v int64
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s must be an integer", name)
		}
		if f.Min != nil && float64(v) < *f.Min {
			return nil, fmt.Errorf("%s must be at least %v", name, *f.Min)
		}
		if f.Max != nil && float64(v) > *f.Max {
			return nil, fmt.Errorf("%s must be at most %v", name, *f.Max)
		}
		return v, nil
	case "number":
		var v float64
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s must be a number", name)
		}
		if f.Min != nil && v < *f.Min {
			return nil, fmt.Errorf("%s must be at least %v", name, *f.Min)
		}
		if f.Max != nil && v > *f.Max {
			return nil, fmt.Errorf("%s must be at most %v", name, *f.Max)
		}
		return v, nil
	case "boolean":
		var v bool
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s must be a boolean", name)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("unsupported field type for %s", name)
	}
}

// mcpEntityRowScope checks access to one row of a spec and returns the row id,
// campaign id and character id when known.
func mcpEntityRowScope(ctx context.Context, userID int64, spec mcpEntitySpec, id int64) (exists bool, campaignID, characterID int64, err error) {
	if id <= 0 {
		return false, 0, 0, fmt.Errorf("id must be a positive integer")
	}
	switch spec.Scope {
	case "character":
		var cid sql.NullInt64
		err := db.DB.QueryRowContext(ctx, `SELECT character_id FROM `+spec.Table+` WHERE id = ?`, id).Scan(&cid)
		if errors.Is(err, sql.ErrNoRows) {
			return false, 0, 0, nil
		}
		if err != nil {
			return false, 0, 0, err
		}
		if !cid.Valid {
			return false, 0, 0, nil
		}
		ch, err := db.Client.Character.Query().Where(character.ID(cid.Int64)).Only(ctx)
		if ent.IsNotFound(err) {
			return false, 0, 0, nil
		}
		if err != nil {
			return false, 0, 0, err
		}
		ok, err := canEditCharacterForUser(ctx, userID, ch)
		if err != nil {
			return false, 0, 0, err
		}
		return ok, 0, ch.ID, nil
	case "campaign_member", "campaign_dm":
		var cid sql.NullInt64
		err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM `+spec.Table+` WHERE id = ?`, id).Scan(&cid)
		if errors.Is(err, sql.ErrNoRows) {
			return false, 0, 0, nil
		}
		if err != nil {
			return false, 0, 0, err
		}
		if !cid.Valid {
			return false, 0, 0, nil
		}
		var ok bool
		if spec.Scope == "campaign_dm" {
			ok, err = isCampaignDMForUser(ctx, userID, cid.Int64)
		} else {
			ok, err = isCampaignMemberForUser(ctx, userID, cid.Int64)
		}
		if err != nil {
			return false, 0, 0, err
		}
		return ok, cid.Int64, 0, nil
	case "user":
		var uid sql.NullInt64
		err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM `+spec.Table+` WHERE id = ?`, id).Scan(&uid)
		if errors.Is(err, sql.ErrNoRows) {
			return false, 0, 0, nil
		}
		if err != nil {
			return false, 0, 0, err
		}
		if !uid.Valid {
			return false, 0, 0, nil
		}
		if uid.Int64 == userID {
			return true, 0, 0, nil
		}
		admin, err := isAdminUser(ctx, userID)
		if err != nil {
			return false, 0, 0, err
		}
		return admin, 0, 0, nil
	}
	return false, 0, 0, fmt.Errorf("unsupported entity scope %q", spec.Scope)
}

func mcpEntityUpdate(ctx context.Context, userID int64, label string, rawArgs json.RawMessage) (any, error) {
	spec, ok := mcpEntitySpecs[label]
	if !ok {
		return nil, fmt.Errorf("unknown entity %s", label)
	}
	obj, err := mcpDecodeRawObject(rawArgs)
	if err != nil {
		return nil, err
	}
	rawID, ok := obj["id"]
	if !ok {
		return nil, fmt.Errorf("id is required")
	}
	var id int64
	if err := json.Unmarshal(rawID, &id); err != nil || id <= 0 {
		return nil, fmt.Errorf("id must be a positive integer")
	}
	delete(obj, "id")
	if len(obj) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	cols := make([]string, 0, len(obj))
	vals := make([]any, 0, len(obj))
	setClauses := make([]string, 0, len(obj)+1)
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		f, ok := spec.Fields[k]
		if !ok {
			return nil, fmt.Errorf("unknown field %q", k)
		}
		v, err := mcpValidateSpecField(k, f, obj[k])
		if err != nil {
			return nil, err
		}
		if v == nil {
			continue
		}
		col := f.Column
		if col == "" {
			col = k
		}
		if f.Type == "boolean" {
			b := v.(bool)
			if b {
				v = 1
			} else {
				v = 0
			}
		}
		cols = append(cols, col)
		vals = append(vals, v)
		setClauses = append(setClauses, col+" = ?")
	}
	if len(setClauses) == 0 {
		return nil, fmt.Errorf("provide at least one non-null field to update")
	}
	exists, campaignID, characterID, err := mcpEntityRowScope(ctx, userID, spec, id)
	if err != nil {
		log.Printf("mcp: update_%s scope: %v", label, err)
		return nil, fmt.Errorf("failed to check access")
	}
	if !exists {
		return nil, fmt.Errorf("%s %d not found or access denied", spec.Label, id)
	}
	if spec.Table == "campaign_notes" {
		var vis string
		if err := db.DB.QueryRowContext(ctx, `SELECT visibility FROM campaign_notes WHERE id = ?`, id).Scan(&vis); err != nil {
			return nil, fmt.Errorf("campaign note %d not found", id)
		}
		dm, err := isCampaignDMForUser(ctx, userID, campaignID)
		if err != nil {
			return nil, fmt.Errorf("failed to check DM access")
		}
		if vis == "dm" && !dm {
			return nil, fmt.Errorf("campaign note %d not found or access denied", id)
		}
		if rawV, ok := obj["visibility"]; ok {
			var newVis string
			if err := json.Unmarshal(rawV, &newVis); err != nil {
				return nil, fmt.Errorf("visibility must be a string")
			}
			if newVis == "dm" && !dm {
				return nil, fmt.Errorf("forbidden: only the campaign DM can set DM-only visibility")
			}
		}
	}
	if err := mcpEntityValidateFieldReferences(ctx, userID, spec, label, obj, campaignID, characterID); err != nil {
		return nil, err
	}
	if spec.HasUpdatedAt {
		setClauses = append(setClauses, "updated_at = ?")
		vals = append(vals, mcpSQLNow())
	}
	vals = append(vals, id)
	query := "UPDATE " + spec.Table + " SET " + strings.Join(setClauses, ", ") + " WHERE id = ?"
	if _, err := db.DB.ExecContext(ctx, query, vals...); err != nil {
		log.Printf("mcp: update_%s: %v", label, err)
		return nil, fmt.Errorf("failed to update %s", spec.Label)
	}
	if spec.Table == "inventory" {
		if cid, ok := characterID, characterID > 0; ok {
			recomputeCharacterAC(cid)
		}
	}
	return map[string]any{"ok": true, "id": id, "updated_fields": cols}, nil
}

func mcpEntityValidateFieldReferences(ctx context.Context, userID int64, spec mcpEntitySpec, label string, obj map[string]json.RawMessage, campaignID, characterID int64) error {
	// Validate parent_id ownership on personal locations.
	if spec.Table == "locations" {
		if raw, ok := obj["parent_id"]; ok && strings.TrimSpace(string(raw)) != "null" {
			var pid int64
			if err := json.Unmarshal(raw, &pid); err == nil && pid > 0 {
				var cnt int
				if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations WHERE id = ? AND user_id = ?`, pid, userID).Scan(&cnt); err != nil || cnt == 0 {
					return fmt.Errorf("parent location %d not found", pid)
				}
			}
		}
	}
	// Validate compendium references where present.
	if raw, ok := obj["compendium_equipment_id"]; ok && strings.TrimSpace(string(raw)) != "null" {
		var cid int64
		if err := json.Unmarshal(raw, &cid); err == nil && cid > 0 {
			var cnt int
			if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_equipment WHERE id = ?`, cid).Scan(&cnt); err != nil || cnt == 0 {
				return fmt.Errorf("compendium equipment %d not found", cid)
			}
		}
	}
	if raw, ok := obj["compendium_spell_id"]; ok && strings.TrimSpace(string(raw)) != "null" {
		var cid int64
		if err := json.Unmarshal(raw, &cid); err == nil && cid > 0 {
			var cnt int
			if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_spells WHERE id = ?`, cid).Scan(&cnt); err != nil || cnt == 0 {
				return fmt.Errorf("compendium spell %d not found", cid)
			}
		}
	}
	if spec.Table == "character_crafting" {
		if raw, ok := obj["recipe_id"]; ok && strings.TrimSpace(string(raw)) != "null" {
			var rid int64
			if err := json.Unmarshal(raw, &rid); err == nil && rid > 0 {
				var cnt int
				if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM crafting_recipes WHERE id = ? AND (user_id IS NULL OR user_id = ?)`, rid, userID).Scan(&cnt); err != nil || cnt == 0 {
					return fmt.Errorf("crafting recipe %d not found", rid)
				}
			}
		}
	}
	return nil
}

func mcpEntityDelete(ctx context.Context, userID int64, label string, rawArgs json.RawMessage) (any, error) {
	spec, ok := mcpEntitySpecs[label]
	if !ok {
		return nil, fmt.Errorf("unknown entity %s", label)
	}
	obj, err := mcpDecodeRawObject(rawArgs)
	if err != nil {
		return nil, err
	}
	for k := range obj {
		if k != "id" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	rawID, ok := obj["id"]
	if !ok {
		return nil, fmt.Errorf("id is required")
	}
	var id int64
	if err := json.Unmarshal(rawID, &id); err != nil || id <= 0 {
		return nil, fmt.Errorf("id must be a positive integer")
	}
	exists, campaignID, characterID, err := mcpEntityRowScope(ctx, userID, spec, id)
	if err != nil {
		log.Printf("mcp: delete_%s scope: %v", label, err)
		return nil, fmt.Errorf("failed to check access")
	}
	if !exists {
		return nil, fmt.Errorf("%s %d not found or access denied", spec.Label, id)
	}
	if spec.Table == "campaign_notes" {
		var vis string
		if err := db.DB.QueryRowContext(ctx, `SELECT visibility FROM campaign_notes WHERE id = ?`, id).Scan(&vis); err != nil {
			return nil, fmt.Errorf("campaign note %d not found", id)
		}
		dm, err := isCampaignDMForUser(ctx, userID, campaignID)
		if err != nil {
			return nil, fmt.Errorf("failed to check DM access")
		}
		if vis == "dm" && !dm {
			return nil, fmt.Errorf("campaign note %d not found or access denied", id)
		}
	}
	res, err := db.DB.ExecContext(ctx, "DELETE FROM "+spec.Table+" WHERE id = ?", id)
	if err != nil {
		log.Printf("mcp: delete_%s: %v", label, err)
		return nil, fmt.Errorf("failed to delete %s", spec.Label)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("%s %d not found", spec.Label, id)
	}
	if spec.Table == "inventory" && characterID > 0 {
		recomputeCharacterAC(characterID)
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func parseMCPTime(v string) (time.Time, error) {
	v = strings.TrimSpace(v)
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid timestamp")
}
