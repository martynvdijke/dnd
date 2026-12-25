package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"villum/db"
	"villum/models"
)

func mcpIntSchema(desc string) map[string]any {
	return map[string]any{"type": "integer", "minimum": 1, "description": desc}
}

func mcpStrSchema(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func mcpWriteCRUDToolDefinitions() []map[string]any {
	defs := mcpEntityDefs()
	defs = append(defs, mcpWriteCharacterToolDefinitions()...)
	defs = append(defs, mcpWriteCampaignToolDefinitions()...)
	defs = append(defs, mcpWriteWorldToolDefinitions()...)
	return defs
}

func mcpWriteCRUDCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	if strings.HasPrefix(name, "update_") {
		label := strings.TrimPrefix(name, "update_")
		if _, ok := mcpEntitySpecs[label]; ok {
			v, err := mcpEntityUpdate(ctx, userID, label, rawArgs)
			return v, true, err
		}
	}
	if strings.HasPrefix(name, "delete_") {
		label := strings.TrimPrefix(name, "delete_")
		if _, ok := mcpEntitySpecs[label]; ok {
			v, err := mcpEntityDelete(ctx, userID, label, rawArgs)
			return v, true, err
		}
	}
	aliases := map[string]string{
		"update_location": "personal_location", "delete_location": "personal_location",
		"update_npc": "personal_npc", "delete_npc": "personal_npc",
	}
	if label, ok := aliases[name]; ok {
		if strings.HasPrefix(name, "update_") {
			v, err := mcpEntityUpdate(ctx, userID, label, rawArgs)
			return v, true, err
		}
		v, err := mcpEntityDelete(ctx, userID, label, rawArgs)
		return v, true, err
	}
	if fn, ok := mcpWriteHandlers[name]; ok {
		v, err := fn(ctx, h, userID, rawArgs)
		return v, true, err
	}
	return nil, false, nil
}

type mcpWriteHandler func(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error)

var mcpWriteHandlers map[string]mcpWriteHandler

func init() {
	mcpWriteHandlers = map[string]mcpWriteHandler{}
	for k, v := range mcpCharacterWriteHandlers() {
		mcpWriteHandlers[k] = v
	}
	for k, v := range mcpCampaignWriteHandlers() {
		mcpWriteHandlers[k] = v
	}
	for k, v := range mcpWorldWriteHandlers() {
		mcpWriteHandlers[k] = v
	}
}

// ─── Character tools ─────────────────────────────────────────────────────

func mcpWriteCharacterToolDefinitions() []map[string]any {
	cp := clWithCharacterProps
	refProps := cp(map[string]any{
		"id": mcpIntSchema("Row ID."),
	})
	defs := []map[string]any{
		{
			"name":        "update_character",
			"description": "Update a character owned by the primary user or editable as their campaign DM. Only provided fields change; name/race/class cannot be blanked. dm_notes requires admin or campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":                    mcpIntSchema("Character ID (alternative to name)."),
				"name":                  mcpStrSchema("Character name (case-insensitive, alternative to id)."),
				"new_name":              mcpStrSchema("New character name (use name above to select)."),
				"race":                  mcpStrSchema("Race."),
				"class":                 mcpStrSchema("Class."),
				"subclass":              mcpStrSchema("Subclass."),
				"level":                 map[string]any{"type": "integer", "minimum": 1, "maximum": 20},
				"xp":                    map[string]any{"type": "integer", "minimum": 0},
				"background":            map[string]any{"type": "string"},
				"alignment":             map[string]any{"type": "string"},
				"str":                   map[string]any{"type": "integer", "minimum": 0, "maximum": 30},
				"dex":                   map[string]any{"type": "integer", "minimum": 0, "maximum": 30},
				"con":                   map[string]any{"type": "integer", "minimum": 0, "maximum": 30},
				"int":                   map[string]any{"type": "integer", "minimum": 0, "maximum": 30},
				"wis":                   map[string]any{"type": "integer", "minimum": 0, "maximum": 30},
				"cha":                   map[string]any{"type": "integer", "minimum": 0, "maximum": 30},
				"ac":                    map[string]any{"type": "integer", "minimum": 0},
				"initiative":            map[string]any{"type": "integer"},
				"speed":                 map[string]any{"type": "integer", "minimum": 0},
				"hp_max":                map[string]any{"type": "integer", "minimum": 0},
				"hp_current":            map[string]any{"type": "integer", "minimum": 0},
				"temp_hp":               map[string]any{"type": "integer", "minimum": 0},
				"hit_dice":              map[string]any{"type": "string"},
				"hit_dice_current":      map[string]any{"type": "integer", "minimum": 0},
				"proficiency_bonus":     map[string]any{"type": "integer", "minimum": 1, "maximum": 10},
				"inspiration":           map[string]any{"type": "integer"},
				"passive_perception":    map[string]any{"type": "integer"},
				"personality_traits":    map[string]any{"type": "string"},
				"ideals":                map[string]any{"type": "string"},
				"bonds":                 map[string]any{"type": "string"},
				"flaws":                 map[string]any{"type": "string"},
				"appearance":            map[string]any{"type": "string"},
				"backstory":             map[string]any{"type": "string"},
				"portrait_url":          map[string]any{"type": "string"},
				"dm_notes":              map[string]any{"type": "string"},
				"character_type":        map[string]any{"type": "string", "enum": []string{"player", "linked"}},
				"death_saves_successes": map[string]any{"type": "integer", "minimum": 0, "maximum": 3},
				"death_saves_failures":  map[string]any{"type": "integer", "minimum": 0, "maximum": 3},
				"concentrating_on":      map[string]any{"type": "string"},
			}),
		},
		{
			"name":        "delete_character",
			"description": "Delete a character and its child records (inventory, spells, features, sessions, quests, notes etc.) when owned or editable by the primary user.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":   mcpIntSchema("Character ID (alternative to name)."),
				"name": mcpStrSchema("Character name (case-insensitive, alternative to id)."),
			}),
		},
		{
			"name":        "update_character_dm_notes",
			"description": "Set private DM notes on a character. Requires admin or campaign DM.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"dm_notes": mcpStrSchema("DM notes."),
			}), "dm_notes"),
		},
		{
			"name":        "update_character_xp",
			"description": "Award (or adjust) XP on a character and return the new total. Provide delta or xp.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"delta": map[string]any{"type": "integer", "description": "XP to add (may be negative)."},
				"xp":    map[string]any{"type": "integer", "minimum": 0, "description": "Absolute new XP total (alternative to delta)."},
			})),
		},
		{
			"name":        "update_character_currency",
			"description": "Set one or more coin amounts on a character's currency pouch.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"cp": map[string]any{"type": "integer", "minimum": 0},
				"sp": map[string]any{"type": "integer", "minimum": 0},
				"ep": map[string]any{"type": "integer", "minimum": 0},
				"gp": map[string]any{"type": "integer", "minimum": 0},
				"pp": map[string]any{"type": "integer", "minimum": 0},
			})),
		},
		{
			"name":        "update_character_spellcasting",
			"description": "Update spellcasting ability, DC, attack bonus and spell slots for a character; save DC/attack bonus are auto-calculated when omitted or zero.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"ability":      map[string]any{"type": "string", "enum": []string{"str", "dex", "con", "int", "wis", "cha", ""}},
				"save_dc":      map[string]any{"type": "integer", "minimum": 0},
				"attack_bonus": map[string]any{"type": "integer", "minimum": 0},
				"slots_1_max":  map[string]any{"type": "integer", "minimum": 0}, "slots_1_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_2_max": map[string]any{"type": "integer", "minimum": 0}, "slots_2_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_3_max": map[string]any{"type": "integer", "minimum": 0}, "slots_3_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_4_max": map[string]any{"type": "integer", "minimum": 0}, "slots_4_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_5_max": map[string]any{"type": "integer", "minimum": 0}, "slots_5_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_6_max": map[string]any{"type": "integer", "minimum": 0}, "slots_6_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_7_max": map[string]any{"type": "integer", "minimum": 0}, "slots_7_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_8_max": map[string]any{"type": "integer", "minimum": 0}, "slots_8_used": map[string]any{"type": "integer", "minimum": 0},
				"slots_9_max": map[string]any{"type": "integer", "minimum": 0}, "slots_9_used": map[string]any{"type": "integer", "minimum": 0},
			})),
		},
		{
			"name":        "update_character_hp",
			"description": "Change current/temporary hit points (absolute or via delta).",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"hp_current": map[string]any{"type": "integer", "minimum": 0},
				"temp_hp":    map[string]any{"type": "integer", "minimum": 0},
				"delta":      map[string]any{"type": "integer", "description": "HP change to apply (clamped to 0..hp_max)."},
			})),
		},
		{
			"name":        "rest_character",
			"description": "Take a short or long rest: restores HP (long rest full, short rest spends hit dice if requested), resets death saves, and recovers resources/spell slots per rest rules.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"rest_type": map[string]any{"type": "string", "enum": []string{"short", "long"}},
				"hit_dice":  map[string]any{"type": "integer", "minimum": 0, "description": "Hit dice to spend on a short rest."},
				"notes":     map[string]any{"type": "string"},
			}), "rest_type"),
		},
		{
			"name":        "death_save_character",
			"description": "Record a death saving throw result (success or failure), auto-stabilizing at 3 successes or dying at 3 failures.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"result": map[string]any{"type": "string", "enum": []string{"success", "failure"}},
			}), "result"),
		},
		{
			"name":        "level_up_character",
			"description": "Level a character up by one (optionally setting hp_max increase) and recompute proficiency bonus.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"hp_increase": map[string]any{"type": "integer", "minimum": 0, "description": "HP max increase (default 5 + CON mod)."},
			})),
		},
		{
			"name":        "update_character_exhaustion",
			"description": "Set or adjust a character's exhaustion level (0-6).",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"exhaustion_level": map[string]any{"type": "integer", "minimum": 0, "maximum": 6},
				"delta":            map[string]any{"type": "integer", "description": "Exhaustion change (alternative to exhaustion_level)."},
			})),
		},
		{
			"name":        "link_character_compendium",
			"description": "Link a character to a compendium entry (race, class, background, spell or equipment/inventory or feature).",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"kind":          map[string]any{"type": "string", "enum": []string{"race", "class", "background", "spell", "equipment", "feature"}},
				"target_id":     mcpIntSchema("Spell, inventory item or feature ID for spell/equipment/feature kinds."),
				"compendium_id": mcpIntSchema("Compendium race/class/background/spell/equipment/entry ID to link."),
			}), "kind", "compendium_id"),
		},
		{
			"name":        "unlink_character_compendium",
			"description": "Remove a compendium link from a character (race, class, background, spell, equipment or feature).",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"kind":      map[string]any{"type": "string", "enum": []string{"race", "class", "background", "spell", "equipment", "feature"}},
				"target_id": mcpIntSchema("Spell, inventory item or feature ID for spell/equipment/feature kinds."),
			}), "kind"),
		},
		{
			"name":        "link_character_location",
			"description": "Link one of the primary user's personal locations to a character with a relationship and notes.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"location_id":  mcpIntSchema("Owned location ID."),
				"relationship": map[string]any{"type": "string", "enum": []string{"current", "hometown", "visited", "headquarters", "quest", "other"}},
				"notes":        map[string]any{"type": "string"},
			}), "location_id"),
		},
		{
			"name":        "link_character_npc",
			"description": "Link one of the primary user's personal NPCs to a character with a relationship and notes.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"npc_id":       mcpIntSchema("Owned NPC ID."),
				"relationship": map[string]any{"type": "string", "enum": []string{"ally", "enemy", "family", "contact", "acquaintance", "pet", "deity", "other"}},
				"notes":        map[string]any{"type": "string"},
			}), "npc_id"),
		},
		{
			"name":        "log_npc_interaction",
			"description": "Append a timestamped interaction note to an NPC linked to a character.",
			"inputSchema": mcpInputSchema(map[string]any{
				"npc_id": mcpIntSchema("Owned NPC ID."),
				"notes":  mcpStrSchema("Interaction note (appended to the link notes)."),
			}, "npc_id", "notes"),
		},
		{
			"name":        "recover_character_resources",
			"description": "Recover tracked resources for a character on a short or long rest.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"rest_type": map[string]any{"type": "string", "enum": []string{"short", "long"}},
			}), "rest_type"),
		},
		{
			"name":        "advance_downtime",
			"description": "Advance a downtime activity by one day, updating days_completed and auto-completing at the required days.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id": mcpIntSchema("Downtime activity ID."),
			}, "id"),
		},
		{
			"name":        "batch_prepare_spells",
			"description": "Set prepared state for a list of character spells in one call.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"spell_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}},
				"prepared":  map[string]any{"type": "boolean", "description": "Prepared state to apply (default true)."},
			}), "spell_ids"),
		},
		{
			"name":        "create_character_class",
			"description": "Add a class entry to a character (multiclassing).",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"class":    mcpStrSchema("Class name (required)."),
				"subclass": map[string]any{"type": "string"},
				"level":    map[string]any{"type": "integer", "minimum": 1, "maximum": 20},
				"hit_dice": map[string]any{"type": "string"},
			}), "class"),
		},
		{
			"name":        "create_character_proficiency",
			"description": "Add a proficiency to a character.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"type": map[string]any{"type": "string", "enum": []string{"skill", "save", "tool", "weapon", "armor", "language", "other"}},
				"name": mcpStrSchema("Proficiency name (required)."),
			}), "name"),
		},
		{
			"name":        "create_character_crafting",
			"description": "Start a crafting project for a character.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"recipe_id":            mcpIntSchema("Visible crafting recipe ID."),
				"name":                 mcpStrSchema("Project name (required unless recipe_id pre-fills it)."),
				"total_hours_required": map[string]any{"type": "number", "minimum": 0},
				"dc":                   map[string]any{"type": "integer", "minimum": 0},
				"notes":                map[string]any{"type": "string"},
			}), "name"),
		},
		{
			"name":        "list_character_crafting",
			"description": "List crafting projects for one of the primary user's characters.",
			"inputSchema": mcpInputSchema(cp(map[string]any{"limit": mcpLimitSchema()})),
		},
		{
			"name":        "save_character_level_plan",
			"description": "Create or replace the level-up plan for a character.",
			"inputSchema": mcpInputSchema(cp(map[string]any{
				"target_level": map[string]any{"type": "integer", "minimum": 1, "maximum": 20},
				"plan_data":    map[string]any{"type": "string", "description": "JSON plan array."},
				"notes":        map[string]any{"type": "string"},
			})),
		},
		{
			"name":        "tick_conditions",
			"description": "Tick active timed conditions, decrementing durations and expiring conditions at zero (permanent conditions are skipped).",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": mcpIntSchema("Character ID (alternative to character)."),
				"character":    mcpStrSchema("Character name (alternative to character_id)."),
				"amount":       map[string]any{"type": "integer", "minimum": 1, "description": "Amount to decrement (default 1)."},
			}),
		},
		{
			"name":        "get_condition_types",
			"description": "List the supported condition types and duration units.",
			"inputSchema": mcpInputSchema(map[string]any{}),
		},
		{
			"name":        "get_condition_summary",
			"description": "Summarize active conditions for a character (or all owned characters) grouped by type.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": mcpIntSchema("Character ID (alternative to character)."),
				"character":    mcpStrSchema("Character name (alternative to character_id)."),
			}),
		},
	}
	_ = refProps
	return defs
}

func mcpCharArgID(obj map[string]json.RawMessage) (int64, string, error) {
	var id int64
	if raw, ok := obj["id"]; ok {
		if err := json.Unmarshal(raw, &id); err != nil || id <= 0 {
			return 0, "", fmt.Errorf("id must be a positive integer")
		}
	}
	var name string
	if raw, ok := obj["name"]; ok {
		if err := json.Unmarshal(raw, &name); err != nil {
			return 0, "", fmt.Errorf("name must be a string")
		}
	}
	if id <= 0 && strings.TrimSpace(name) == "" {
		return 0, "", fmt.Errorf("provide either id or name")
	}
	return id, name, nil
}

func mcpCharArgIDAlt(obj map[string]json.RawMessage) (int64, string, error) {
	var id int64
	if raw, ok := obj["character_id"]; ok {
		if err := json.Unmarshal(raw, &id); err != nil || id <= 0 {
			return 0, "", fmt.Errorf("character_id must be a positive integer")
		}
	}
	var name string
	if raw, ok := obj["character"]; ok {
		if err := json.Unmarshal(raw, &name); err != nil {
			return 0, "", fmt.Errorf("character must be a string")
		}
	}
	if id <= 0 && strings.TrimSpace(name) == "" {
		return 0, "", fmt.Errorf("provide either character_id or character")
	}
	return id, name, nil
}

func mcpCharacterWriteHandlers() map[string]mcpWriteHandler {
	return map[string]mcpWriteHandler{
		"update_character":              crUpdateCharacter,
		"delete_character":              crDeleteCharacter,
		"update_character_dm_notes":     crUpdateCharacterDMNotes,
		"update_character_xp":           crUpdateCharacterXP,
		"update_character_currency":     crUpdateCharacterCurrency,
		"update_character_spellcasting": crUpdateCharacterSpellcasting,
		"update_character_hp":           crUpdateCharacterHP,
		"rest_character":                crRestCharacter,
		"death_save_character":          crDeathSaveCharacter,
		"level_up_character":            crLevelUpCharacter,
		"update_character_exhaustion":   crUpdateCharacterExhaustion,
		"link_character_compendium":     crLinkCharacterCompendium,
		"unlink_character_compendium":   crUnlinkCharacterCompendium,
		"link_character_location":       crLinkCharacterLocation,
		"link_character_npc":            crLinkCharacterNPC,
		"log_npc_interaction":           crLogNPCInteraction,
		"recover_character_resources":   crRecoverCharacterResources,
		"advance_downtime":              crAdvanceDowntime,
		"batch_prepare_spells":          crBatchPrepareSpells,
		"create_character_class":        crCreateCharacterClass,
		"create_character_proficiency":  crCreateCharacterProficiency,
		"create_character_crafting":     crCreateCharacterCrafting,
		"list_character_crafting":       crListCharacterCrafting,
		"save_character_level_plan":     crSaveCharacterLevelPlan,
		"tick_conditions":               crTickConditions,
		"get_condition_types":           crGetConditionTypes,
		"get_condition_summary":         crGetConditionSummary,
	}
}

func crUpdateCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgID(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	delete(obj, "id")
	delete(obj, "name")
	setClauses := []string{}
	args := []any{}
	addStr := func(key, col string, nonEmpty bool) error {
		rawV, ok := obj[key]
		if !ok {
			return nil
		}
		var v string
		if err := json.Unmarshal(rawV, &v); err != nil {
			return fmt.Errorf("%s must be a string", key)
		}
		if nonEmpty && strings.TrimSpace(v) == "" {
			return fmt.Errorf("%s cannot be empty", key)
		}
		setClauses = append(setClauses, col+" = ?")
		args = append(args, v)
		return nil
	}
	addInt := func(key, col string, min, max int, hasMax bool) error {
		rawV, ok := obj[key]
		if !ok {
			return nil
		}
		var v int
		if err := json.Unmarshal(rawV, &v); err != nil {
			return fmt.Errorf("%s must be an integer", key)
		}
		if v < min || (hasMax && v > max) {
			return fmt.Errorf("%s is out of range", key)
		}
		setClauses = append(setClauses, col+" = ?")
		args = append(args, v)
		return nil
	}
	colMap := map[string][2]string{
		"new_name": {"name", "char"}, "race": {"race", "char"}, "class": {"class", "char"},
		"subclass": {"subclass", "any"}, "background": {"background", "any"}, "alignment": {"alignment", "any"},
		"hit_dice": {"hit_dice", "any"}, "personality_traits": {"personality_traits", "any"},
		"ideals": {"ideals", "any"}, "bonds": {"bonds", "any"}, "flaws": {"flaws", "any"},
		"appearance": {"appearance", "any"}, "backstory": {"backstory", "any"},
		"portrait_url": {"portrait_url", "any"}, "concentrating_on": {"concentrating_on", "any"},
		"character_type": {"character_type", "char"},
	}
	for key, col := range colMap {
		if err := addStr(key, col[0], col[1] == "char"); err != nil {
			return nil, err
		}
	}
	if rawV, ok := obj["character_type"]; ok {
		var v string
		_ = json.Unmarshal(rawV, &v)
		if v != "player" && v != "linked" {
			return nil, fmt.Errorf("character_type must be player or linked")
		}
	}
	if rawV, ok := obj["dm_notes"]; ok {
		allowed, err := isCampaignDMOrAdminForCharacter(ctx, userID, ch.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to check DM access")
		}
		if !allowed {
			return nil, fmt.Errorf("forbidden: only the campaign DM or admin can edit dm_notes")
		}
		var v string
		if err := json.Unmarshal(rawV, &v); err != nil {
			return nil, fmt.Errorf("dm_notes must be a string")
		}
		setClauses = append(setClauses, "dm_notes = ?")
		args = append(args, v)
	}
	intFields := map[string]struct {
		col      string
		min, max int
		hasMax   bool
	}{
		"level": {"level", 1, 20, true}, "xp": {"xp", 0, 0, false},
		"str": {"str", 0, 30, true}, "dex": {"dex", 0, 30, true}, "con": {"con", 0, 30, true},
		"int": {"int", 0, 30, true}, "wis": {"wis", 0, 30, true}, "cha": {"cha", 0, 30, true},
		"ac": {"ac", 0, 0, false}, "initiative": {"initiative", -100, 0, false},
		"speed": {"speed", 0, 0, false}, "hp_max": {"hp_max", 0, 0, false},
		"hp_current": {"hp_current", 0, 0, false}, "temp_hp": {"temp_hp", 0, 0, false},
		"hit_dice_current":      {"hit_dice_current", 0, 0, false},
		"proficiency_bonus":     {"proficiency_bonus", 1, 10, true},
		"inspiration":           {"inspiration", -100, 0, false},
		"passive_perception":    {"passive_perception", 0, 0, false},
		"death_saves_successes": {"death_saves_successes", 0, 3, true},
		"death_saves_failures":  {"death_saves_failures", 0, 3, true},
	}
	for key, f := range intFields {
		if err := addInt(key, f.col, f.min, f.max, f.hasMax); err != nil {
			return nil, err
		}
	}
	for key := range obj {
		if key == "new_name" || key == "dm_notes" || key == "character_type" {
			continue
		}
		if _, ok := colMap[key]; ok {
			continue
		}
		if _, ok := intFields[key]; !ok {
			return nil, fmt.Errorf("unknown field %q", key)
		}
	}
	if len(setClauses) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	setClauses = append(setClauses, "updated_at = ?")
	args = append(args, mcpSQLNow(), ch.ID)
	if _, err := db.DB.ExecContext(ctx, "UPDATE characters SET "+strings.Join(setClauses, ", ")+" WHERE id = ?", args...); err != nil {
		log.Printf("mcp: update_character: %v", err)
		return nil, fmt.Errorf("failed to update character")
	}
	recomputeCharacterAC(ch.ID)
	SendCharacterUpdate(ch.ID)
	SendPartyUpdate()
	updated, err := db.Client.Character.Get(ctx, ch.ID)
	if err != nil {
		return map[string]any{"ok": true, "id": ch.ID}, nil
	}
	return entCharacterToModel(updated), nil
}

func isCampaignDMOrAdminForCharacter(ctx context.Context, userID, characterID int64) (bool, error) {
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if admin {
		return true, nil
	}
	return isDMOfCharacterForUser(ctx, userID, characterID)
}

func crDeleteCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgID(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to delete character")
	}
	defer func() { _ = tx.Rollback() }()
	tables := []string{
		"campaign_characters", "combat_entries", "character_currency", "character_classes",
		"character_proficiencies", "character_locations", "character_npcs", "sessions", "quests",
		"journal", "rest_log", "character_conditions", "character_feats", "companions",
		"faction_reputation", "character_notes", "character_crafting", "character_resources",
		"downtime_activities", "level_up_plans", "character_spellcasting", "character_features",
		"spells", "inventory", "oneshot_player_characters",
	}
	for _, table := range tables {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE character_id = ?", ch.ID); err != nil {
			log.Printf("mcp: delete_character %s: %v", table, err)
			return nil, fmt.Errorf("failed to delete character")
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM characters WHERE id = ?", ch.ID); err != nil {
		log.Printf("mcp: delete_character: %v", err)
		return nil, fmt.Errorf("failed to delete character")
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to delete character")
	}
	return map[string]any{"ok": true, "id": ch.ID, "deleted": true}, nil
}

func crUpdateCharacterDMNotes(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := resolveMCPCharacterAny(ctx, id, name)
	if err != nil {
		return nil, fmt.Errorf("character not found")
	}
	allowed, err := isCampaignDMOrAdminForCharacter(ctx, userID, ch.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to check DM access")
	}
	if !allowed {
		return nil, fmt.Errorf("forbidden: only the campaign DM or admin can edit dm_notes")
	}
	rawNotes, ok := obj["dm_notes"]
	if !ok {
		return nil, fmt.Errorf("dm_notes is required")
	}
	var notes string
	if err := json.Unmarshal(rawNotes, &notes); err != nil {
		return nil, fmt.Errorf("dm_notes must be a string")
	}
	for k := range obj {
		if k != "character_id" && k != "character" && k != "dm_notes" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET dm_notes = ? WHERE id = ?`, notes, ch.ID); err != nil {
		return nil, fmt.Errorf("failed to update dm notes")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "dm_notes": notes}, nil
}

func crUpdateCharacterXP(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	rawDelta, hasDelta := obj["delta"]
	rawXP, hasXP := obj["xp"]
	if hasDelta == hasXP {
		return nil, fmt.Errorf("provide exactly one of delta or xp")
	}
	var newXP int
	if hasDelta {
		var delta int
		if err := json.Unmarshal(rawDelta, &delta); err != nil {
			return nil, fmt.Errorf("delta must be an integer")
		}
		newXP = ch.Xp + delta
	} else {
		if err := json.Unmarshal(rawXP, &newXP); err != nil {
			return nil, fmt.Errorf("xp must be an integer")
		}
	}
	if newXP < 0 {
		newXP = 0
	}
	for k := range obj {
		if k != "character_id" && k != "character" && k != "delta" && k != "xp" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET xp = ?, updated_at = ? WHERE id = ?`, newXP, mcpSQLNow(), ch.ID); err != nil {
		return nil, fmt.Errorf("failed to update character xp")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "xp": newXP, "previous_xp": ch.Xp}, nil
}

func crUpdateCharacterCurrency(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	cols := []string{}
	vals := []any{}
	for _, k := range []string{"cp", "sp", "ep", "gp", "pp"} {
		rawV, ok := obj[k]
		if !ok {
			continue
		}
		var v int
		if err := json.Unmarshal(rawV, &v); err != nil || v < 0 {
			return nil, fmt.Errorf("%s must be a non-negative integer", k)
		}
		cols = append(cols, k+" = ?")
		vals = append(vals, v)
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "cp", "sp", "ep", "gp", "pp":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("provide at least one of cp, sp, ep, gp, pp")
	}
	var cnt int
	if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM character_currency WHERE character_id = ?`, ch.ID).Scan(&cnt); err != nil {
		return nil, fmt.Errorf("failed to read currency")
	}
	if cnt == 0 {
		if _, err := db.DB.ExecContext(ctx, `INSERT INTO character_currency(character_id) VALUES(?)`, ch.ID); err != nil {
			return nil, fmt.Errorf("failed to initialise currency")
		}
	}
	vals = append(vals, ch.ID)
	if _, err := db.DB.ExecContext(ctx, "UPDATE character_currency SET "+strings.Join(cols, ", ")+" WHERE character_id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update currency")
	}
	cur := loadCurrency(ctx, ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "currency": cur}, nil
}

func crUpdateCharacterSpellcasting(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	existing := loadSpellcasting(ctx, ch.ID)
	sc := models.Spellcasting{CharacterID: ch.ID, SaveDC: 10}
	if existing != nil {
		sc = *existing
	}
	abilitySet := false
	if rawV, ok := obj["ability"]; ok {
		var v string
		if err := json.Unmarshal(rawV, &v); err != nil {
			return nil, fmt.Errorf("ability must be a string")
		}
		switch v {
		case "", "str", "dex", "con", "int", "wis", "cha":
		default:
			return nil, fmt.Errorf("ability must be str, dex, con, int, wis, cha or empty")
		}
		sc.Ability = v
		abilitySet = true
	}
	intPtrs := map[string]*int{
		"save_dc": &sc.SaveDC, "attack_bonus": &sc.AttackBonus,
		"slots_1_max": &sc.Slots1Max, "slots_1_used": &sc.Slots1Used,
		"slots_2_max": &sc.Slots2Max, "slots_2_used": &sc.Slots2Used,
		"slots_3_max": &sc.Slots3Max, "slots_3_used": &sc.Slots3Used,
		"slots_4_max": &sc.Slots4Max, "slots_4_used": &sc.Slots4Used,
		"slots_5_max": &sc.Slots5Max, "slots_5_used": &sc.Slots5Used,
		"slots_6_max": &sc.Slots6Max, "slots_6_used": &sc.Slots6Used,
		"slots_7_max": &sc.Slots7Max, "slots_7_used": &sc.Slots7Used,
		"slots_8_max": &sc.Slots8Max, "slots_8_used": &sc.Slots8Used,
		"slots_9_max": &sc.Slots9Max, "slots_9_used": &sc.Slots9Used,
	}
	dcSet, atkSet := false, false
	for k, ptr := range intPtrs {
		rawV, ok := obj[k]
		if !ok {
			continue
		}
		var v int
		if err := json.Unmarshal(rawV, &v); err != nil || v < 0 {
			return nil, fmt.Errorf("%s must be a non-negative integer", k)
		}
		*ptr = v
		if k == "save_dc" {
			dcSet = true
		}
		if k == "attack_bonus" {
			atkSet = true
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "ability":
		default:
			if _, ok := intPtrs[k]; !ok {
				return nil, fmt.Errorf("unknown field %q", k)
			}
		}
	}
	if abilitySet || dcSet || atkSet {
		var abilMod int
		switch sc.Ability {
		case "str":
			abilMod = abilityMod(ch.Str)
		case "dex":
			abilMod = abilityMod(ch.Dex)
		case "con":
			abilMod = abilityMod(ch.Con)
		case "int":
			abilMod = abilityMod(ch.Int)
		case "wis":
			abilMod = abilityMod(ch.Wis)
		case "cha":
			abilMod = abilityMod(ch.Cha)
		}
		if !dcSet || sc.SaveDC == 0 {
			if sc.Ability != "" {
				sc.SaveDC = 8 + ch.ProficiencyBonus + abilMod
			}
		}
		if !atkSet || sc.AttackBonus == 0 {
			if sc.Ability != "" {
				sc.AttackBonus = ch.ProficiencyBonus + abilMod
			}
		}
	}
	_, _ = db.DB.ExecContext(ctx, `DELETE FROM character_spellcasting WHERE character_id = ?`, ch.ID)
	_, err = db.DB.ExecContext(ctx, `INSERT INTO character_spellcasting(character_id, ability, save_dc, attack_bonus,
		slots_1_max, slots_1_used, slots_2_max, slots_2_used, slots_3_max, slots_3_used,
		slots_4_max, slots_4_used, slots_5_max, slots_5_used, slots_6_max, slots_6_used,
		slots_7_max, slots_7_used, slots_8_max, slots_8_used, slots_9_max, slots_9_used)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		sc.CharacterID, sc.Ability, sc.SaveDC, sc.AttackBonus,
		sc.Slots1Max, sc.Slots1Used, sc.Slots2Max, sc.Slots2Used, sc.Slots3Max, sc.Slots3Used,
		sc.Slots4Max, sc.Slots4Used, sc.Slots5Max, sc.Slots5Used, sc.Slots6Max, sc.Slots6Used,
		sc.Slots7Max, sc.Slots7Used, sc.Slots8Max, sc.Slots8Used, sc.Slots9Max, sc.Slots9Used)
	if err != nil {
		log.Printf("mcp: update_character_spellcasting: %v", err)
		return nil, fmt.Errorf("failed to update spellcasting")
	}
	return map[string]any{"ok": true, "character_id": ch.ID, "spellcasting": sc}, nil
}

func crUpdateCharacterHP(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	hp := ch.HpCurrent
	temp := ch.TempHp
	changed := false
	if rawV, ok := obj["delta"]; ok {
		var d int
		if err := json.Unmarshal(rawV, &d); err != nil {
			return nil, fmt.Errorf("delta must be an integer")
		}
		hp += d
		changed = true
	}
	if rawV, ok := obj["hp_current"]; ok {
		var v int
		if err := json.Unmarshal(rawV, &v); err != nil || v < 0 {
			return nil, fmt.Errorf("hp_current must be a non-negative integer")
		}
		hp = v
		changed = true
	}
	if rawV, ok := obj["temp_hp"]; ok {
		var v int
		if err := json.Unmarshal(rawV, &v); err != nil || v < 0 {
			return nil, fmt.Errorf("temp_hp must be a non-negative integer")
		}
		temp = v
		changed = true
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "delta", "hp_current", "temp_hp":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	if !changed {
		return nil, fmt.Errorf("provide delta, hp_current or temp_hp")
	}
	if hp < 0 {
		hp = 0
	}
	if ch.HpMax > 0 && hp > ch.HpMax {
		hp = ch.HpMax
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET hp_current = ?, temp_hp = ?, updated_at = ? WHERE id = ?`, hp, temp, mcpSQLNow(), ch.ID); err != nil {
		return nil, fmt.Errorf("failed to update hp")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "hp_current": hp, "hp_max": ch.HpMax, "temp_hp": temp}, nil
}

func crRestCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	restType, _ := obj["rest_type"]
	var rt string
	if err := json.Unmarshal(restType, &rt); err != nil || (rt != "short" && rt != "long") {
		return nil, fmt.Errorf("rest_type must be short or long")
	}
	hitDice := 0
	if rawV, ok := obj["hit_dice"]; ok {
		if err := json.Unmarshal(rawV, &hitDice); err != nil || hitDice < 0 {
			return nil, fmt.Errorf("hit_dice must be a non-negative integer")
		}
	}
	notes := ""
	if rawV, ok := obj["notes"]; ok {
		if err := json.Unmarshal(rawV, &notes); err != nil {
			return nil, fmt.Errorf("notes must be a string")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "rest_type", "hit_dice", "notes":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	hpHealed := 0
	newHP := ch.HpCurrent
	hdCurrent := ch.HitDiceCurrent
	if rt == "long" {
		hpHealed = ch.HpMax - ch.HpCurrent
		newHP = ch.HpMax
		if hdCurrent < ch.Level {
			hdCurrent = ch.Level
		}
	} else if hitDice > 0 {
		spend := hitDice
		if spend > hdCurrent {
			spend = hdCurrent
		}
		if spend > 0 {
			die := parseHitDie(ch.HitDice)
			for i := 0; i < spend; i++ {
				hpHealed += die/2 + 1 + abilityMod(ch.Con)
			}
			if hpHealed < spend {
				hpHealed = spend
			}
			hdCurrent -= spend
			newHP = ch.HpCurrent + hpHealed
			if newHP > ch.HpMax {
				newHP = ch.HpMax
				hpHealed = newHP - ch.HpCurrent
			}
		}
	}
	// reset death saves and concentration on rest
	if _, err := db.DB.ExecContext(ctx,
		`UPDATE characters SET hp_current = ?, hit_dice_current = ?, death_saves_successes = 0, death_saves_failures = 0, temp_hp = 0, concentrating_on = '', updated_at = ? WHERE id = ?`,
		newHP, hdCurrent, mcpSQLNow(), ch.ID); err != nil {
		return nil, fmt.Errorf("failed to apply rest")
	}
	now := mcpSQLNow()
	if _, err := db.DB.ExecContext(ctx,
		`INSERT INTO rest_log(character_id, rest_type, hp_healed, slots_recovered, hit_dice_spent, notes, timestamp) VALUES(?,?,?,?,?,?,?)`,
		ch.ID, rt, hpHealed, "[]", hitDice, notes, now); err != nil {
		log.Printf("mcp: rest_character log: %v", err)
		return nil, fmt.Errorf("failed to record rest")
	}
	// Recover resources
	if _, err := db.DB.ExecContext(ctx,
		`UPDATE character_resources SET current = CASE WHEN ? = 'long' THEN MAX ELSE MIN(MAX, current + long_rest_recovery) END WHERE character_id = ?`,
		rt, ch.ID); err != nil {
		return nil, fmt.Errorf("failed to recover resources")
	}
	// Recover spell slots
	if rt == "long" {
		if _, err := db.DB.ExecContext(ctx,
			`UPDATE character_spellcasting SET slots_1_used=0, slots_2_used=0, slots_3_used=0, slots_4_used=0, slots_5_used=0, slots_6_used=0, slots_7_used=0, slots_8_used=0, slots_9_used=0 WHERE character_id = ?`,
			ch.ID); err != nil {
			return nil, fmt.Errorf("failed to recover spell slots")
		}
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "rest_type": rt, "hp_healed": hpHealed, "hp_current": newHP, "hit_dice_current": hdCurrent}, nil
}

func parseHitDie(s string) int {
	s = strings.ToLower(strings.TrimSpace(s))
	parts := strings.SplitN(s, "d", 2)
	if len(parts) == 2 {
		n := 0
		for _, c := range parts[1] {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		if n > 0 {
			return n
		}
	}
	return 10
}

func crDeathSaveCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	var result string
	if rawV, ok := obj["result"]; ok {
		_ = json.Unmarshal(rawV, &result)
	}
	if result != "success" && result != "failure" {
		return nil, fmt.Errorf("result must be success or failure")
	}
	for k := range obj {
		if k != "character_id" && k != "character" && k != "result" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	s := ch.DeathSavesSuccesses
	f := ch.DeathSavesFailures
	if result == "success" {
		s++
		if s > 3 {
			s = 3
		}
	} else {
		f++
		if f > 3 {
			f = 3
		}
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET death_saves_successes = ?, death_saves_failures = ? WHERE id = ?`, s, f, ch.ID); err != nil {
		return nil, fmt.Errorf("failed to update death saves")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "successes": s, "failures": f, "stable": s >= 3, "dead": f >= 3}, nil
}

func crLevelUpCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	if ch.Level >= 20 {
		return nil, fmt.Errorf("character is already level 20")
	}
	increase := 5 + abilityMod(ch.Con)
	if increase < 1 {
		increase = 1
	}
	if rawV, ok := obj["hp_increase"]; ok {
		if err := json.Unmarshal(rawV, &increase); err != nil || increase < 0 {
			return nil, fmt.Errorf("hp_increase must be a non-negative integer")
		}
	}
	for k := range obj {
		if k != "character_id" && k != "character" && k != "hp_increase" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	newLevel := ch.Level + 1
	pb := 2
	switch {
	case newLevel >= 17:
		pb = 6
	case newLevel >= 13:
		pb = 5
	case newLevel >= 9:
		pb = 4
	case newLevel >= 5:
		pb = 3
	}
	if _, err := db.DB.ExecContext(ctx,
		`UPDATE characters SET level = ?, proficiency_bonus = ?, hp_max = hp_max + ?, hp_current = hp_current + ?, updated_at = ? WHERE id = ?`,
		newLevel, pb, increase, increase, mcpSQLNow(), ch.ID); err != nil {
		return nil, fmt.Errorf("failed to level up")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "level": newLevel, "proficiency_bonus": pb, "hp_max": ch.HpMax + increase}, nil
}

func crUpdateCharacterExhaustion(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, name, err := mcpCharArgIDAlt(obj)
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
	if err != nil {
		return nil, err
	}
	level := ch.ExhaustionLevel
	changed := false
	if rawV, ok := obj["exhaustion_level"]; ok {
		if err := json.Unmarshal(rawV, &level); err != nil {
			return nil, fmt.Errorf("exhaustion_level must be an integer")
		}
		changed = true
	}
	if rawV, ok := obj["delta"]; ok {
		var d int
		if err := json.Unmarshal(rawV, &d); err != nil {
			return nil, fmt.Errorf("delta must be an integer")
		}
		level += d
		changed = true
	}
	for k := range obj {
		if k != "character_id" && k != "character" && k != "exhaustion_level" && k != "delta" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	if !changed {
		return nil, fmt.Errorf("provide exhaustion_level or delta")
	}
	if level < 0 {
		level = 0
	}
	if level > 6 {
		return nil, fmt.Errorf("exhaustion_level must be between 0 and 6")
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET exhaustion_level = ? WHERE id = ?`, level, ch.ID); err != nil {
		return nil, fmt.Errorf("failed to update exhaustion")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "exhaustion_level": level}, nil
}
