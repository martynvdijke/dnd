package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"villum/db"
	"villum/ent"
	"villum/ent/characterfeature"
	"villum/ent/inventoryitem"
	"villum/ent/quest"
	"villum/ent/session"
	"villum/ent/spell"
)

// clCharacterRefProps are the shared character selector properties.
func clCharacterRefProps() map[string]any {
	return map[string]any{
		"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
		"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
	}
}

func clWithCharacterProps(props map[string]any) map[string]any {
	out := clCharacterRefProps()
	for k, v := range props {
		out[k] = v
	}
	return out
}

func clResolveCharacter(ctx context.Context, h *MCPHandler, userID int64, id int64, name string) (*ent.Character, error) {
	name = strings.TrimSpace(name)
	if id <= 0 && name == "" {
		return nil, fmt.Errorf("provide either character_id or character")
	}
	return h.findOwnedCharacter(ctx, userID, id, name)
}

// mcpCharacterLoadoutToolDefinitions returns the MCP tool definitions for
// character inventory, spells, features, quests and sessions.
func mcpCharacterLoadoutToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_character_inventory",
			"description": "List one of the primary user's characters' inventory items with name, quantity, weight, category, equipment/weapon fields, notes and combat bonuses. Optionally filter by category.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"category": map[string]any{"type": "string", "description": "Only items with this category."},
				"limit":    mcpLimitSchema(),
			})),
		},
		{
			"name":        "create_inventory_item",
			"description": "Add an inventory item to a character the primary user owns. Returns the created item.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"name":              map[string]any{"type": "string", "description": "Item name (required)."},
				"quantity":          map[string]any{"type": "integer", "description": "Quantity (default 0)."},
				"weight":            map[string]any{"type": "number", "description": "Weight."},
				"category":          map[string]any{"type": "string", "description": "Item category."},
				"damage_dice":       map[string]any{"type": "string", "description": "Weapon damage dice."},
				"damage_type":       map[string]any{"type": "string", "description": "Weapon damage type."},
				"weapon_properties": map[string]any{"type": "string", "description": "Weapon properties."},
				"ac_bonus":          map[string]any{"type": "integer", "description": "Armour class bonus."},
				"armor_type":        map[string]any{"type": "string", "description": "Armour type."},
				"description":       map[string]any{"type": "string", "description": "Item description."},
				"is_equipped":       map[string]any{"type": "boolean", "description": "Whether the item is equipped."},
				"is_magical":        map[string]any{"type": "boolean", "description": "Whether the item is magical."},
				"attunement":        map[string]any{"type": "boolean", "description": "Whether the item requires attunement."},
				"is_identified":     map[string]any{"type": "boolean", "description": "Whether the item is identified."},
				"notes":             map[string]any{"type": "string", "description": "Notes."},
				"attack_ability":    map[string]any{"type": "string", "description": "Attack ability (e.g. str, dex)."},
				"attack_bonus":      map[string]any{"type": "integer", "description": "Attack bonus."},
			}), "name"),
		},
		{
			"name":        "list_character_spells",
			"description": "List one of the primary user's characters' spells with name, level, school, casting details, prepared flags and notes. Optionally filter by level or prepared state.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"level":    map[string]any{"type": "integer", "minimum": 0, "maximum": 9, "description": "Only spells of this level."},
				"prepared": map[string]any{"type": "boolean", "description": "Only prepared (true) or unprepared (false) spells."},
				"limit":    mcpLimitSchema(),
			})),
		},
		{
			"name":        "create_character_spell",
			"description": "Add a spell to a character the primary user owns. Returns the created spell.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"name":            map[string]any{"type": "string", "description": "Spell name (required)."},
				"level":           map[string]any{"type": "integer", "minimum": 0, "maximum": 9, "description": "Spell level 0-9 (default 0)."},
				"school":          map[string]any{"type": "string", "description": "Spell school."},
				"casting_time":    map[string]any{"type": "string", "description": "Casting time."},
				"range":           map[string]any{"type": "string", "description": "Range."},
				"components":      map[string]any{"type": "string", "description": "Components."},
				"duration":        map[string]any{"type": "string", "description": "Duration."},
				"description":     map[string]any{"type": "string", "description": "Spell description."},
				"prepared":        map[string]any{"type": "boolean", "description": "Whether the spell is prepared."},
				"always_prepared": map[string]any{"type": "boolean", "description": "Whether the spell is always prepared."},
				"source":          map[string]any{"type": "string", "description": "Source."},
				"notes":           map[string]any{"type": "string", "description": "Notes."},
			}), "name"),
		},
		{
			"name":        "list_character_features",
			"description": "List one of the primary user's characters' features with name, description, source and level gained.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"limit": mcpLimitSchema(),
			})),
		},
		{
			"name":        "create_character_feature",
			"description": "Add a feature to a character the primary user owns. Returns the created feature.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"name":         map[string]any{"type": "string", "description": "Feature name (required)."},
				"description":  map[string]any{"type": "string", "description": "Feature description."},
				"source":       map[string]any{"type": "string", "description": "Feature source."},
				"level_gained": map[string]any{"type": "integer", "description": "Level gained."},
			}), "name"),
		},
		{
			"name":        "list_character_quests",
			"description": "List one of the primary user's characters' quests with name, description, status, objectives, rewards, notes and timestamps. Optionally filter by status.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"status": map[string]any{"type": "string", "description": "Only quests with this status."},
				"limit":  mcpLimitSchema(),
			})),
		},
		{
			"name":        "create_character_quest",
			"description": "Add a quest to a character the primary user owns. Returns the created quest.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"name":        map[string]any{"type": "string", "description": "Quest name (required)."},
				"description": map[string]any{"type": "string", "description": "Quest description."},
				"status":      map[string]any{"type": "string", "description": "Quest status (default active)."},
				"objectives":  map[string]any{"type": "string", "description": "Quest objectives."},
				"rewards":     map[string]any{"type": "string", "description": "Quest rewards."},
				"notes":       map[string]any{"type": "string", "description": "Quest notes."},
			}), "name"),
		},
		{
			"name":        "list_character_sessions",
			"description": "List one of the primary user's characters' recorded sessions with session date, title, notes, XP earned, gold earned and important events.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"limit": mcpLimitSchema(),
			})),
		},
		{
			"name":        "create_character_session",
			"description": "Add a recorded session to a character the primary user owns. Returns the created session.",
			"inputSchema": mcpInputSchema(clWithCharacterProps(map[string]any{
				"title":            map[string]any{"type": "string", "description": "Session title (required)."},
				"session_date":     map[string]any{"type": "string", "description": "Session date."},
				"notes":            map[string]any{"type": "string", "description": "Session notes."},
				"xp_earned":        map[string]any{"type": "integer", "description": "XP earned."},
				"gold_earned":      map[string]any{"type": "integer", "description": "Gold earned."},
				"important_events": map[string]any{"type": "string", "description": "Important events."},
			}), "title"),
		},
	}
}

// clInventoryItem is the MCP view of an inventory row.
type clInventoryItem struct {
	ID               int64   `json:"id"`
	CharacterID      int64   `json:"character_id"`
	Name             string  `json:"name"`
	Quantity         int     `json:"quantity"`
	Weight           float64 `json:"weight"`
	Category         string  `json:"category"`
	DamageDice       string  `json:"damage_dice"`
	DamageType       string  `json:"damage_type"`
	WeaponProperties string  `json:"weapon_properties"`
	ACBonus          int     `json:"ac_bonus"`
	ArmorType        string  `json:"armor_type"`
	Description      string  `json:"description"`
	IsEquipped       bool    `json:"is_equipped"`
	IsMagical        bool    `json:"is_magical"`
	Attunement       bool    `json:"attunement"`
	IsIdentified     bool    `json:"is_identified"`
	Notes            string  `json:"notes"`
	AttackAbility    string  `json:"attack_ability"`
	AttackBonus      *int    `json:"attack_bonus,omitempty"`
}

type clSpell struct {
	ID             int64  `json:"id"`
	CharacterID    int64  `json:"character_id"`
	Name           string `json:"name"`
	Level          int    `json:"level"`
	School         string `json:"school"`
	CastingTime    string `json:"casting_time"`
	Range          string `json:"range"`
	Components     string `json:"components"`
	Duration       string `json:"duration"`
	Description    string `json:"description"`
	Prepared       bool   `json:"prepared"`
	AlwaysPrepared bool   `json:"always_prepared"`
	Source         string `json:"source"`
	Notes          string `json:"notes"`
}

type clFeature struct {
	ID          int64  `json:"id"`
	CharacterID int64  `json:"character_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source"`
	LevelGained int    `json:"level_gained"`
}

type clQuest struct {
	ID          int64  `json:"id"`
	CharacterID int64  `json:"character_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Objectives  string `json:"objectives"`
	Rewards     string `json:"rewards"`
	Notes       string `json:"notes"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type clSession struct {
	ID              int64  `json:"id"`
	CharacterID     int64  `json:"character_id"`
	SessionDate     string `json:"session_date"`
	Title           string `json:"title"`
	Notes           string `json:"notes"`
	XPEarned        int    `json:"xp_earned"`
	GoldEarned      int    `json:"gold_earned"`
	ImportantEvents string `json:"important_events"`
	CreatedAt       string `json:"created_at"`
}

func clInventoryFromEnt(e *ent.InventoryItem, ability string, bonus *int) clInventoryItem {
	return clInventoryItem{
		ID:               e.ID,
		CharacterID:      e.CharacterID,
		Name:             e.Name,
		Quantity:         e.Quantity,
		Weight:           e.Weight,
		Category:         e.Category,
		DamageDice:       e.DamageDice,
		DamageType:       e.DamageType,
		WeaponProperties: e.WeaponProperties,
		ACBonus:          e.AcBonus,
		ArmorType:        e.ArmorType,
		Description:      e.Description,
		IsEquipped:       e.IsEquipped,
		IsMagical:        e.IsMagical,
		Attunement:       e.Attunement,
		IsIdentified:     e.IsIdentified,
		Notes:            e.Notes,
		AttackAbility:    ability,
		AttackBonus:      bonus,
	}
}

func clSpellFromEnt(e *ent.Spell) clSpell {
	return clSpell{
		ID:             e.ID,
		CharacterID:    e.CharacterID,
		Name:           e.Name,
		Level:          e.Level,
		School:         e.School,
		CastingTime:    e.CastingTime,
		Range:          e.Range,
		Components:     e.Components,
		Duration:       e.Duration,
		Description:    e.Description,
		Prepared:       e.Prepared,
		AlwaysPrepared: e.AlwaysPrepared,
		Source:         e.Source,
		Notes:          e.Notes,
	}
}

func clFeatureFromEnt(e *ent.CharacterFeature) clFeature {
	return clFeature{
		ID:          e.ID,
		CharacterID: e.CharacterID,
		Name:        e.Name,
		Description: e.Description,
		Source:      e.Source,
		LevelGained: e.LevelGained,
	}
}

func clQuestFromEnt(e *ent.Quest) clQuest {
	return clQuest{
		ID:          e.ID,
		CharacterID: e.CharacterID,
		Name:        e.Name,
		Description: e.Description,
		Status:      e.Status,
		Objectives:  e.Objectives,
		Rewards:     e.Rewards,
		Notes:       e.Notes,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func clSessionFromEnt(e *ent.Session) clSession {
	return clSession{
		ID:              e.ID,
		CharacterID:     e.CharacterID,
		SessionDate:     e.SessionDate,
		Title:           e.Title,
		Notes:           e.Notes,
		XPEarned:        e.XpEarned,
		GoldEarned:      e.GoldEarned,
		ImportantEvents: e.ImportantEvents,
		CreatedAt:       e.CreatedAt,
	}
}

func (h *MCPHandler) clToolListInventory(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Category    string `json:"category"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	q := db.Client.InventoryItem.Query().
		Where(inventoryitem.CharacterID(ch.ID)).
		Order(ent.Desc(inventoryitem.FieldIsEquipped), ent.Asc(inventoryitem.FieldName), ent.Asc(inventoryitem.FieldID))
	if category := strings.TrimSpace(args.Category); category != "" {
		q = q.Where(inventoryitem.Category(category))
	}
	rows, err := q.All(ctx)
	if err != nil {
		log.Printf("mcp: list_character_inventory: %v", err)
		return nil, fmt.Errorf("failed to query character inventory")
	}

	// attack_ability / attack_bonus live outside ent (added via raw SQL).
	attackMap := map[int64]struct {
		ability string
		bonus   *int
	}{}
	if arows, err := db.DB.QueryContext(ctx,
		`SELECT id, COALESCE(attack_ability,''), attack_bonus FROM inventory WHERE character_id = ?`, ch.ID); err == nil {
		defer arows.Close()
		for arows.Next() {
			var id int64
			var ability string
			var bonus *int
			if err := arows.Scan(&id, &ability, &bonus); err != nil {
				continue
			}
			attackMap[id] = struct {
				ability string
				bonus   *int
			}{ability, bonus}
		}
	}

	items := make([]clInventoryItem, 0, len(rows))
	for _, row := range rows {
		am := attackMap[row.ID]
		items = append(items, clInventoryFromEnt(row, am.ability, am.bonus))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{
		"inventory":    items,
		"count":        len(items),
		"character_id": ch.ID,
	}, nil
}

func (h *MCPHandler) clToolCreateInventory(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID      int64   `json:"character_id"`
		Character        string  `json:"character"`
		Name             string  `json:"name"`
		Quantity         int     `json:"quantity"`
		Weight           float64 `json:"weight"`
		Category         string  `json:"category"`
		DamageDice       string  `json:"damage_dice"`
		DamageType       string  `json:"damage_type"`
		WeaponProperties string  `json:"weapon_properties"`
		ACBonus          int     `json:"ac_bonus"`
		ArmorType        string  `json:"armor_type"`
		Description      string  `json:"description"`
		IsEquipped       bool    `json:"is_equipped"`
		IsMagical        bool    `json:"is_magical"`
		Attunement       bool    `json:"attunement"`
		IsIdentified     bool    `json:"is_identified"`
		Notes            string  `json:"notes"`
		AttackAbility    string  `json:"attack_ability"`
		AttackBonus      *int    `json:"attack_bonus"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if args.Quantity < 0 {
		return nil, fmt.Errorf("quantity must not be negative")
	}
	if args.Weight < 0 {
		return nil, fmt.Errorf("weight must not be negative")
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	created, err := db.Client.InventoryItem.Create().
		SetCharacterID(ch.ID).
		SetName(name).
		SetQuantity(args.Quantity).
		SetWeight(args.Weight).
		SetCategory(args.Category).
		SetDamageDice(args.DamageDice).
		SetDamageType(args.DamageType).
		SetWeaponProperties(args.WeaponProperties).
		SetAcBonus(args.ACBonus).
		SetArmorType(args.ArmorType).
		SetDescription(args.Description).
		SetIsEquipped(args.IsEquipped).
		SetIsMagical(args.IsMagical).
		SetAttunement(args.Attunement).
		SetIsIdentified(args.IsIdentified).
		SetNotes(args.Notes).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_inventory_item: %v", err)
		return nil, fmt.Errorf("failed to create inventory item")
	}
	if _, err := db.DB.ExecContext(ctx,
		`UPDATE inventory SET attack_ability=?, attack_bonus=? WHERE id=?`, args.AttackAbility, args.AttackBonus, created.ID); err != nil {
		log.Printf("mcp: create_inventory_item attack fields: %v", err)
	}
	recomputeCharacterAC(ch.ID)
	return clInventoryFromEnt(created, args.AttackAbility, args.AttackBonus), nil
}

func (h *MCPHandler) clToolListSpells(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Level       *int   `json:"level"`
		Prepared    *bool  `json:"prepared"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.Level != nil && (*args.Level < 0 || *args.Level > 9) {
		return nil, fmt.Errorf("level must be between 0 and 9")
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	q := db.Client.Spell.Query().
		Where(spell.CharacterID(ch.ID)).
		Order(spell.ByLevel(), spell.ByName(), ent.Asc(spell.FieldID))
	if args.Level != nil {
		q = q.Where(spell.Level(*args.Level))
	}
	if args.Prepared != nil {
		q = q.Where(spell.Prepared(*args.Prepared))
	}
	rows, err := q.All(ctx)
	if err != nil {
		log.Printf("mcp: list_character_spells: %v", err)
		return nil, fmt.Errorf("failed to query character spells")
	}
	items := make([]clSpell, 0, len(rows))
	for _, row := range rows {
		items = append(items, clSpellFromEnt(row))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{
		"spells":       items,
		"count":        len(items),
		"character_id": ch.ID,
	}, nil
}

func (h *MCPHandler) clToolCreateSpell(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID    int64  `json:"character_id"`
		Character      string `json:"character"`
		Name           string `json:"name"`
		Level          int    `json:"level"`
		School         string `json:"school"`
		CastingTime    string `json:"casting_time"`
		Range          string `json:"range"`
		Components     string `json:"components"`
		Duration       string `json:"duration"`
		Description    string `json:"description"`
		Prepared       bool   `json:"prepared"`
		AlwaysPrepared bool   `json:"always_prepared"`
		Source         string `json:"source"`
		Notes          string `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if args.Level < 0 || args.Level > 9 {
		return nil, fmt.Errorf("spell level must be between 0 and 9")
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	created, err := db.Client.Spell.Create().
		SetCharacterID(ch.ID).
		SetName(name).
		SetLevel(args.Level).
		SetSchool(args.School).
		SetCastingTime(args.CastingTime).
		SetRange(args.Range).
		SetComponents(args.Components).
		SetDuration(args.Duration).
		SetDescription(args.Description).
		SetPrepared(args.Prepared).
		SetAlwaysPrepared(args.AlwaysPrepared).
		SetSource(args.Source).
		SetNotes(args.Notes).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_character_spell: %v", err)
		return nil, fmt.Errorf("failed to create character spell")
	}
	return clSpellFromEnt(created), nil
}

func (h *MCPHandler) clToolListFeatures(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	rows, err := db.Client.CharacterFeature.Query().
		Where(characterfeature.CharacterID(ch.ID)).
		Order(ent.Asc(characterfeature.FieldID)).
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_character_features: %v", err)
		return nil, fmt.Errorf("failed to query character features")
	}
	items := make([]clFeature, 0, len(rows))
	for _, row := range rows {
		items = append(items, clFeatureFromEnt(row))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{
		"features":     items,
		"count":        len(items),
		"character_id": ch.ID,
	}, nil
}

func (h *MCPHandler) clToolCreateFeature(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Source      string `json:"source"`
		LevelGained int    `json:"level_gained"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	created, err := db.Client.CharacterFeature.Create().
		SetCharacterID(ch.ID).
		SetName(name).
		SetDescription(args.Description).
		SetSource(args.Source).
		SetLevelGained(args.LevelGained).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_character_feature: %v", err)
		return nil, fmt.Errorf("failed to create character feature")
	}
	return clFeatureFromEnt(created), nil
}

func (h *MCPHandler) clToolListQuests(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Status      string `json:"status"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	q := db.Client.Quest.Query().
		Where(quest.CharacterID(ch.ID)).
		Order(quest.ByStatus(), quest.ByName(), ent.Asc(quest.FieldID))
	if status := strings.TrimSpace(args.Status); status != "" {
		q = q.Where(quest.Status(status))
	}
	rows, err := q.All(ctx)
	if err != nil {
		log.Printf("mcp: list_character_quests: %v", err)
		return nil, fmt.Errorf("failed to query character quests")
	}
	items := make([]clQuest, 0, len(rows))
	for _, row := range rows {
		items = append(items, clQuestFromEnt(row))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{
		"quests":       items,
		"count":        len(items),
		"character_id": ch.ID,
	}, nil
}

func (h *MCPHandler) clToolCreateQuest(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      string `json:"status"`
		Objectives  string `json:"objectives"`
		Rewards     string `json:"rewards"`
		Notes       string `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(args.Status)
	if status == "" {
		status = "active"
	}
	switch status {
	case "available", "active", "complete", "failed", "abandoned":
	default:
		return nil, fmt.Errorf("status must be available, active, complete, failed, or abandoned")
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	created, err := db.Client.Quest.Create().
		SetCharacterID(ch.ID).
		SetName(name).
		SetDescription(args.Description).
		SetStatus(status).
		SetObjectives(args.Objectives).
		SetRewards(args.Rewards).
		SetNotes(args.Notes).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_character_quest: %v", err)
		return nil, fmt.Errorf("failed to create character quest")
	}
	return clQuestFromEnt(created), nil
}

func (h *MCPHandler) clToolListSessions(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	rows, err := db.Client.Session.Query().
		Where(session.CharacterID(ch.ID)).
		Order(ent.Desc(session.FieldSessionDate), ent.Desc(session.FieldID)).
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_character_sessions: %v", err)
		return nil, fmt.Errorf("failed to query character sessions")
	}
	items := make([]clSession, 0, len(rows))
	for _, row := range rows {
		items = append(items, clSessionFromEnt(row))
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{
		"sessions":     items,
		"count":        len(items),
		"character_id": ch.ID,
	}, nil
}

func (h *MCPHandler) clToolCreateSession(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID     int64  `json:"character_id"`
		Character       string `json:"character"`
		Title           string `json:"title"`
		SessionDate     string `json:"session_date"`
		Notes           string `json:"notes"`
		XPEarned        int    `json:"xp_earned"`
		GoldEarned      int    `json:"gold_earned"`
		ImportantEvents string `json:"important_events"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if args.XPEarned < 0 || args.GoldEarned < 0 {
		return nil, fmt.Errorf("xp_earned and gold_earned must not be negative")
	}
	ch, err := clResolveCharacter(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	created, err := db.Client.Session.Create().
		SetCharacterID(ch.ID).
		SetSessionDate(args.SessionDate).
		SetTitle(title).
		SetNotes(args.Notes).
		SetXpEarned(args.XPEarned).
		SetGoldEarned(args.GoldEarned).
		SetImportantEvents(args.ImportantEvents).
		SetCreatedAt(time.Now().Format("2006-01-02 15:04:05")).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_character_session: %v", err)
		return nil, fmt.Errorf("failed to create character session")
	}
	return clSessionFromEnt(created), nil
}

// mcpCharacterLoadoutCallTool dispatches the character-loadout lane's MCP tools.
func mcpCharacterLoadoutCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	switch name {
	case "list_character_inventory":
		res, err := h.clToolListInventory(ctx, userID, rawArgs)
		return res, true, err
	case "create_inventory_item":
		res, err := h.clToolCreateInventory(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_spells":
		res, err := h.clToolListSpells(ctx, userID, rawArgs)
		return res, true, err
	case "create_character_spell":
		res, err := h.clToolCreateSpell(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_features":
		res, err := h.clToolListFeatures(ctx, userID, rawArgs)
		return res, true, err
	case "create_character_feature":
		res, err := h.clToolCreateFeature(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_quests":
		res, err := h.clToolListQuests(ctx, userID, rawArgs)
		return res, true, err
	case "create_character_quest":
		res, err := h.clToolCreateQuest(ctx, userID, rawArgs)
		return res, true, err
	case "list_character_sessions":
		res, err := h.clToolListSessions(ctx, userID, rawArgs)
		return res, true, err
	case "create_character_session":
		res, err := h.clToolCreateSession(ctx, userID, rawArgs)
		return res, true, err
	}
	return nil, false, nil
}
