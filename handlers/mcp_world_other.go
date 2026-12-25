package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"villum/db"
	"villum/models"
)

// mcpWorldOtherToolDefinitions returns the MCP tool definitions for shops,
// conditions, feats, companions, crafting recipes and the combat log.
func mcpWorldOtherToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_shops",
			"description": "List shops owned by the primary user, with name, description, markup percentages, campaign and location. Optionally filter to one campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only shops for this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_shop",
			"description": "Create a shop owned by the primary user, optionally attached to a campaign the user owns or plays in. Returns the created shop.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":        map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (optional, alternative to campaign)."},
				"campaign":           map[string]any{"type": "string", "description": "Campaign name (case-insensitive, optional, alternative to campaign_id)."},
				"name":               map[string]any{"type": "string", "description": "Shop name (required)."},
				"description":        map[string]any{"type": "string", "description": "Shop description."},
				"markup_percent":     map[string]any{"type": "number", "description": "Sell markup percent (default 100)."},
				"markup_buy_percent": map[string]any{"type": "number", "description": "Buy markup percent (default 50)."},
				"location_id":        map[string]any{"type": "integer", "minimum": 1, "description": "Location ID for the shop."},
			}, "name"),
		},
		{
			"name":        "create_shop_item",
			"description": "Add an item to a shop owned by the primary user. Optionally link a compendium equipment entry by compendium_equipment_id, which snapshots its name, category, description, rarity and weight. Returns the created item.",
			"inputSchema": mcpInputSchema(map[string]any{
				"shop_id":                 map[string]any{"type": "integer", "minimum": 1, "description": "Shop ID (required)."},
				"item_name":               map[string]any{"type": "string", "description": "Item name (required unless compendium_equipment_id fills it)."},
				"category":                map[string]any{"type": "string", "description": "Item category (default gear)."},
				"price_gp":                map[string]any{"type": "number", "description": "Price in gold pieces."},
				"quantity_available":      map[string]any{"type": "integer", "description": "Quantity available (default -1 for unlimited)."},
				"description":             map[string]any{"type": "string", "description": "Item description."},
				"is_magical":              map[string]any{"type": "boolean", "description": "Whether the item is magical."},
				"attunement_required":     map[string]any{"type": "boolean", "description": "Whether attunement is required."},
				"notes":                   map[string]any{"type": "string", "description": "Notes."},
				"weight":                  map[string]any{"type": "number", "description": "Weight."},
				"item_rarity":             map[string]any{"type": "string", "description": "Item rarity."},
				"compendium_equipment_id": map[string]any{"type": "integer", "minimum": 1, "description": "Compendium equipment ID to link and snapshot."},
			}, "shop_id"),
		},
		{
			"name":        "list_conditions",
			"description": "List active conditions for one of the primary user's characters, with name, type, source, duration, saving throw and description. Optionally limit results.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"limit":        mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_condition",
			"description": "Create a condition on one of the primary user's characters. Returns the created condition with its id and started_at.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id":  map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":     map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"name":          map[string]any{"type": "string", "description": "Condition name (required)."},
				"type":          map[string]any{"type": "string", "description": "Condition type (default other): blinded, charmed, deafened, exhaustion, frightened, grappled, incapacitated, invisible, paralyzed, petrified, poisoned, prone, restrained, stunned, unconscious, concentration or other."},
				"source":        map[string]any{"type": "string", "description": "Source of the condition."},
				"duration":      map[string]any{"type": "integer", "description": "Duration amount (negative values become 0)."},
				"duration_type": map[string]any{"type": "string", "description": "Duration unit (default round): round, minute, hour, day or permanent."},
				"saving_throw":  map[string]any{"type": "string", "description": "Saving throw ability."},
				"save_dc":       map[string]any{"type": "integer", "description": "Saving throw DC."},
				"description":   map[string]any{"type": "string", "description": "Description."},
			}, "name"),
		},
		{
			"name":        "list_feats",
			"description": "List feats for one of the primary user's characters, with name, description, prerequisites, source and level gained. Optionally limit results.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"limit":        mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_feat",
			"description": "Create a feat record on one of the primary user's characters. Returns the created feat.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id":  map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":     map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"name":          map[string]any{"type": "string", "description": "Feat name (required)."},
				"description":   map[string]any{"type": "string", "description": "Feat description."},
				"prerequisites": map[string]any{"type": "string", "description": "Feat prerequisites."},
				"source":        map[string]any{"type": "string", "description": "Feat source."},
				"level_gained":  map[string]any{"type": "integer", "description": "Level gained (default 1)."},
			}, "name"),
		},
		{
			"name":        "list_companions",
			"description": "List companions for one of the primary user's characters, with name, type, race, hit points, AC, ability scores, speed, abilities and notes. Optionally limit results.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"limit":        mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_companion",
			"description": "Create a companion (familiar, mount, summoned creature or pet) for one of the primary user's characters. Returns the created companion.",
			"inputSchema": mcpInputSchema(map[string]any{
				"character_id": map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to character)."},
				"character":    map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"name":         map[string]any{"type": "string", "description": "Companion name (required)."},
				"type":         map[string]any{"type": "string", "description": "Companion type (default companion): familiar, mount, companion, summoned or pet."},
				"race":         map[string]any{"type": "string", "description": "Companion race/species."},
				"hp_max":       map[string]any{"type": "integer", "description": "Maximum hit points (default 1)."},
				"hp_current":   map[string]any{"type": "integer", "description": "Current hit points (default 1)."},
				"ac":           map[string]any{"type": "integer", "description": "Armour class (default 10)."},
				"str":          map[string]any{"type": "integer", "description": "Strength (default 10)."},
				"dex":          map[string]any{"type": "integer", "description": "Dexterity (default 10)."},
				"con":          map[string]any{"type": "integer", "description": "Constitution (default 10)."},
				"int":          map[string]any{"type": "integer", "description": "Intelligence (default 10)."},
				"wis":          map[string]any{"type": "integer", "description": "Wisdom (default 10)."},
				"cha":          map[string]any{"type": "integer", "description": "Charisma (default 10)."},
				"speed":        map[string]any{"type": "integer", "description": "Speed in feet (default 30)."},
				"abilities":    map[string]any{"type": "string", "description": "Special abilities."},
				"notes":        map[string]any{"type": "string", "description": "Notes."},
				"portrait_url": map[string]any{"type": "string", "description": "Portrait URL."},
				"is_alive":     map[string]any{"type": "boolean", "description": "Whether the companion is alive (default true)."},
			}, "name"),
		},
		{
			"name":        "list_crafting_recipes",
			"description": "List crafting recipes visible to the primary user: their own recipes plus shared system recipes. Optionally limit results.",
			"inputSchema": mcpInputSchema(map[string]any{
				"limit": mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_crafting_recipe",
			"description": "Create a crafting recipe owned by the primary user. Returns the created recipe.",
			"inputSchema": mcpInputSchema(map[string]any{
				"name":                 map[string]any{"type": "string", "description": "Recipe name (required)."},
				"description":          map[string]any{"type": "string", "description": "Recipe description."},
				"category":             map[string]any{"type": "string", "description": "Recipe category (default other): potion, scroll, magic-item, poison or other."},
				"difficulty_dc":        map[string]any{"type": "integer", "description": "Crafting difficulty DC (default 10)."},
				"crafting_time_hours":  map[string]any{"type": "number", "description": "Crafting time in hours (default 1)."},
				"required_tools":       map[string]any{"type": "string", "description": "JSON array of required tools (default [])."},
				"required_materials":   map[string]any{"type": "string", "description": "JSON array of required materials (default [])."},
				"result_item_name":     map[string]any{"type": "string", "description": "Resulting item name."},
				"result_item_category": map[string]any{"type": "string", "description": "Resulting item category (default other)."},
				"result_quantity":      map[string]any{"type": "integer", "description": "Result quantity (default 1)."},
				"result_description":   map[string]any{"type": "string", "description": "Result description."},
				"notes":                map[string]any{"type": "string", "description": "Notes."},
			}, "name"),
		},
		{
			"name":        "list_combat_log",
			"description": "List combat log entries for campaigns the primary user owns or plays in, newest first. Optionally filter to one campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only entries in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_combat_log_entry",
			"description": "Create a combat log entry in a campaign the primary user owns or plays in. Returns the created entry.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":       map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":          map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"combat_entry_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Optional combat entry ID."},
				"actor_name":        map[string]any{"type": "string", "description": "Acting creature name (required)."},
				"action":            map[string]any{"type": "string", "description": "Action taken (required)."},
				"target_name":       map[string]any{"type": "string", "description": "Target name."},
				"damage":            map[string]any{"type": "integer", "description": "Damage dealt."},
				"damage_type":       map[string]any{"type": "string", "description": "Damage type."},
				"healing":           map[string]any{"type": "integer", "description": "Healing done."},
				"condition_applied": map[string]any{"type": "string", "description": "Condition applied."},
				"roll_expression":   map[string]any{"type": "string", "description": "Dice roll expression."},
				"roll_total":        map[string]any{"type": "integer", "description": "Roll total."},
				"is_critical":       map[string]any{"type": "boolean", "description": "Whether the action was a critical hit."},
				"description":       map[string]any{"type": "string", "description": "Description."},
			}, "actor_name", "action"),
		},
	}
}

// mcpWorldOtherCallTool dispatches the world-other lane's MCP tools.
func mcpWorldOtherCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	switch name {
	case "list_shops":
		res, err := woListShops(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_shop":
		res, err := woCreateShop(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_shop_item":
		res, err := woCreateShopItem(ctx, h, userID, rawArgs)
		return res, true, err
	case "list_conditions":
		res, err := woListConditions(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_condition":
		res, err := woCreateCondition(ctx, h, userID, rawArgs)
		return res, true, err
	case "list_feats":
		res, err := woListFeats(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_feat":
		res, err := woCreateFeat(ctx, h, userID, rawArgs)
		return res, true, err
	case "list_companions":
		res, err := woListCompanions(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_companion":
		res, err := woCreateCompanion(ctx, h, userID, rawArgs)
		return res, true, err
	case "list_crafting_recipes":
		res, err := woListCraftingRecipes(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_crafting_recipe":
		res, err := woCreateCraftingRecipe(ctx, h, userID, rawArgs)
		return res, true, err
	case "list_combat_log":
		res, err := woListCombatLog(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_combat_log_entry":
		res, err := woCreateCombatLogEntry(ctx, h, userID, rawArgs)
		return res, true, err
	}
	return nil, false, nil
}

// ─── Shared helpers ───

func woCharacterID(ctx context.Context, h *MCPHandler, userID int64, id int64, name string) (int64, error) {
	if id <= 0 && strings.TrimSpace(name) == "" {
		return 0, fmt.Errorf("provide either character_id or character")
	}
	ch, err := h.findOwnedCharacter(ctx, userID, id, name)
	if err != nil {
		return 0, err
	}
	return ch.ID, nil
}

func woCampaignID(ctx context.Context, h *MCPHandler, userID int64, id int64, name string) (int64, error) {
	if id <= 0 && strings.TrimSpace(name) == "" {
		return 0, fmt.Errorf("provide either campaign_id or campaign")
	}
	ca, err := h.findOwnedCampaign(ctx, userID, id, name)
	if err != nil {
		return 0, err
	}
	return ca.ID, nil
}

func woValidConditionType(v string) bool {
	switch v {
	case "blinded", "charmed", "deafened", "exhaustion", "frightened",
		"grappled", "incapacitated", "invisible", "paralyzed", "petrified",
		"poisoned", "prone", "restrained", "stunned", "unconscious",
		"concentration", "other":
		return true
	}
	return false
}

func woValidDurationType(v string) bool {
	switch v {
	case "round", "minute", "hour", "day", "permanent":
		return true
	}
	return false
}

func woValidCompanionType(v string) bool {
	switch v {
	case "familiar", "mount", "companion", "summoned", "pet":
		return true
	}
	return false
}

func woValidCraftingCategory(v string) bool {
	switch v {
	case "potion", "scroll", "magic-item", "poison", "other":
		return true
	}
	return false
}

func woPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

func woArgs(ids []int64) []any {
	out := make([]any, 0, len(ids))
	for _, id := range ids {
		out = append(out, id)
	}
	return out
}

// ─── Shops ───

func woListShops(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	query := "SELECT " + shopColumns + " " + shopFrom + " WHERE s.user_id = ?"
	qargs := []any{userID}
	if args.CampaignID > 0 || strings.TrimSpace(args.Campaign) != "" {
		cid, err := woCampaignID(ctx, h, userID, args.CampaignID, args.Campaign)
		if err != nil {
			return nil, err
		}
		query += " AND s.campaign_id = ?"
		qargs = append(qargs, cid)
	}
	limit := clampMCPLimit(args.Limit)
	query += " ORDER BY s.name, s.id LIMIT ?"
	qargs = append(qargs, limit)

	rows, err := db.DB.QueryContext(ctx, query, qargs...)
	if err != nil {
		log.Printf("mcp: list_shops: %v", err)
		return nil, fmt.Errorf("failed to query shops")
	}
	defer rows.Close()
	items := make([]Shop, 0)
	for rows.Next() {
		s, err := scanShop(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to read shops")
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read shops")
	}
	return map[string]any{"shops": items, "count": len(items)}, nil
}

func woCreateShop(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID       int64    `json:"campaign_id"`
		Campaign         string   `json:"campaign"`
		Name             string   `json:"name"`
		Description      string   `json:"description"`
		MarkupPercent    *float64 `json:"markup_percent"`
		MarkupBuyPercent *float64 `json:"markup_buy_percent"`
		LocationID       *int64   `json:"location_id"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	var campID any
	if args.CampaignID > 0 || strings.TrimSpace(args.Campaign) != "" {
		cid, err := woCampaignID(ctx, h, userID, args.CampaignID, args.Campaign)
		if err != nil {
			return nil, err
		}
		if !mcnIsCampaignDM(ctx, userID, cid) {
			return nil, fmt.Errorf("forbidden: only the campaign DM can create shops in a campaign")
		}
		campID = cid
	}
	markup := 100.0
	if args.MarkupPercent != nil {
		markup = *args.MarkupPercent
	}
	if markup < 0 || markup > 10000 {
		return nil, fmt.Errorf("markup_percent must be between 0 and 10000")
	}
	markupBuy := 50.0
	if args.MarkupBuyPercent != nil {
		markupBuy = *args.MarkupBuyPercent
	}
	if markupBuy < 0 || markupBuy > 10000 {
		return nil, fmt.Errorf("markup_buy_percent must be between 0 and 10000")
	}
	var locID any
	if args.LocationID != nil {
		if *args.LocationID <= 0 {
			return nil, fmt.Errorf("location_id must be positive")
		}
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations WHERE id = ? AND user_id = ?`, *args.LocationID, userID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("location %d not found", *args.LocationID)
		}
		locID = *args.LocationID
	}
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO shops(user_id,campaign_id,name,description,markup_percent,markup_buy_percent,location_id,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		userID, campID, name, args.Description, markup, markupBuy, locID, now)
	if err != nil {
		log.Printf("mcp: create_shop: %v", err)
		return nil, fmt.Errorf("failed to create shop")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_shop id: %v", err)
		return nil, fmt.Errorf("failed to create shop")
	}
	row := db.DB.QueryRowContext(ctx, "SELECT "+shopColumns+" "+shopFrom+" WHERE s.id = ?", id)
	s, err := scanShop(row)
	if err != nil {
		log.Printf("mcp: create_shop fetch: %v", err)
		return nil, fmt.Errorf("failed to read created shop")
	}
	return s, nil
}

func woCreateShopItem(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		ShopID                int64    `json:"shop_id"`
		ItemName              string   `json:"item_name"`
		Category              string   `json:"category"`
		PriceGP               float64  `json:"price_gp"`
		QuantityAvailable     *int     `json:"quantity_available"`
		Description           string   `json:"description"`
		IsMagical             bool     `json:"is_magical"`
		AttunementRequired    bool     `json:"attunement_required"`
		Notes                 string   `json:"notes"`
		Weight                *float64 `json:"weight"`
		ItemRarity            string   `json:"item_rarity"`
		CompendiumEquipmentID *int64   `json:"compendium_equipment_id"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.ShopID <= 0 {
		return nil, fmt.Errorf("shop_id is required")
	}
	var ownerID int64
	err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM shops WHERE id = ?`, args.ShopID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("shop %d not found", args.ShopID)
	}
	if err != nil {
		log.Printf("mcp: create_shop_item shop lookup: %v", err)
		return nil, fmt.Errorf("failed to query shop")
	}
	if ownerID != userID {
		return nil, fmt.Errorf("shop %d not found", args.ShopID)
	}

	itemName := args.ItemName
	category := args.Category
	description := args.Description
	itemRarity := args.ItemRarity
	weight := 0.0
	if args.Weight != nil {
		weight = *args.Weight
	}
	var compID any
	if args.CompendiumEquipmentID != nil && *args.CompendiumEquipmentID <= 0 {
		return nil, fmt.Errorf("compendium_equipment_id must be positive")
	}
	if args.CompendiumEquipmentID != nil && *args.CompendiumEquipmentID > 0 {
		snapName, snapCategory, snapDescription, snapRarity, snapWeight, err := compendiumEquipmentSnapshot(*args.CompendiumEquipmentID)
		if err != nil {
			return nil, fmt.Errorf("compendium equipment not found")
		}
		itemName = snapName
		category = snapCategory
		description = snapDescription
		itemRarity = snapRarity
		weight = snapWeight
		compID = *args.CompendiumEquipmentID
	}
	if strings.TrimSpace(itemName) == "" {
		return nil, fmt.Errorf("item_name is required")
	}
	if args.PriceGP < 0 {
		return nil, fmt.Errorf("price_gp must not be negative")
	}
	if args.Weight != nil && *args.Weight < 0 {
		return nil, fmt.Errorf("weight must not be negative")
	}
	if strings.TrimSpace(category) == "" {
		category = "gear"
	}
	qty := -1
	if args.QuantityAvailable != nil {
		if *args.QuantityAvailable < -1 {
			return nil, fmt.Errorf("quantity_available must be -1 or greater")
		}
		qty = *args.QuantityAvailable
	}
	isMag := 0
	if args.IsMagical {
		isMag = 1
	}
	att := 0
	if args.AttunementRequired {
		att = 1
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO shop_items(shop_id,item_name,category,price_gp,quantity_available,description,is_magical,attunement_required,notes,weight,item_rarity,compendium_equipment_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		args.ShopID, itemName, category, args.PriceGP, qty, description, isMag, att, args.Notes, weight, itemRarity, compID)
	if err != nil {
		log.Printf("mcp: create_shop_item: %v", err)
		return nil, fmt.Errorf("failed to create shop item")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_shop_item id: %v", err)
		return nil, fmt.Errorf("failed to create shop item")
	}
	var compPtr *int64
	if args.CompendiumEquipmentID != nil && *args.CompendiumEquipmentID > 0 {
		v := *args.CompendiumEquipmentID
		compPtr = &v
	}
	return ShopItem{
		ID:                    id,
		ShopID:                args.ShopID,
		ItemName:              itemName,
		Category:              category,
		PriceGP:               args.PriceGP,
		QuantityAvailable:     qty,
		Description:           description,
		IsMagical:             args.IsMagical,
		AttunementRequired:    args.AttunementRequired,
		Notes:                 args.Notes,
		Weight:                weight,
		ItemRarity:            itemRarity,
		CompendiumEquipmentID: compPtr,
	}, nil
}

// ─── Conditions ───

func woListConditions(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	charID, err := woCharacterID(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id, character_id, name, type, source, duration, duration_type, saving_throw, save_dc, description, started_at
		 FROM character_conditions WHERE character_id = ? ORDER BY started_at DESC, id DESC LIMIT ?`,
		charID, clampMCPLimit(args.Limit))
	if err != nil {
		log.Printf("mcp: list_conditions: %v", err)
		return nil, fmt.Errorf("failed to query conditions")
	}
	defer rows.Close()
	items := make([]models.Condition, 0)
	for rows.Next() {
		var cond models.Condition
		if err := rows.Scan(&cond.ID, &cond.CharacterID, &cond.Name, &cond.Type, &cond.Source,
			&cond.Duration, &cond.DurationType, &cond.SavingThrow, &cond.SaveDC,
			&cond.Description, &cond.StartedAt); err != nil {
			return nil, fmt.Errorf("failed to read conditions")
		}
		items = append(items, cond)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read conditions")
	}
	return map[string]any{"conditions": items, "count": len(items)}, nil
}

func woCreateCondition(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID  int64  `json:"character_id"`
		Character    string `json:"character"`
		Name         string `json:"name"`
		Type         string `json:"type"`
		Source       string `json:"source"`
		Duration     int    `json:"duration"`
		DurationType string `json:"duration_type"`
		SavingThrow  string `json:"saving_throw"`
		SaveDC       int    `json:"save_dc"`
		Description  string `json:"description"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	charID, err := woCharacterID(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	condType := strings.TrimSpace(args.Type)
	if condType == "" {
		condType = "other"
	}
	if !woValidConditionType(condType) {
		return nil, fmt.Errorf("type must be a valid condition type")
	}
	durationType := strings.TrimSpace(args.DurationType)
	if durationType == "" {
		durationType = "round"
	}
	if !woValidDurationType(durationType) {
		return nil, fmt.Errorf("duration_type must be round, minute, hour, day, or permanent")
	}
	duration := args.Duration
	if duration < 0 {
		duration = 0
	}
	startedAt := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO character_conditions(character_id,name,type,source,duration,duration_type,saving_throw,save_dc,description,started_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		charID, name, condType, args.Source, duration, durationType, args.SavingThrow, args.SaveDC, args.Description, startedAt)
	if err != nil {
		log.Printf("mcp: create_condition: %v", err)
		return nil, fmt.Errorf("failed to create condition")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_condition id: %v", err)
		return nil, fmt.Errorf("failed to create condition")
	}
	return models.Condition{
		ID:           id,
		CharacterID:  charID,
		Name:         name,
		Type:         condType,
		Source:       args.Source,
		Duration:     duration,
		DurationType: durationType,
		SavingThrow:  args.SavingThrow,
		SaveDC:       args.SaveDC,
		Description:  args.Description,
		StartedAt:    startedAt,
	}, nil
}

// ─── Feats ───

func woListFeats(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	charID, err := woCharacterID(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id, character_id, name, description, prerequisites, source, level_gained
		 FROM character_feats WHERE character_id = ? ORDER BY level_gained, name, id LIMIT ?`,
		charID, clampMCPLimit(args.Limit))
	if err != nil {
		log.Printf("mcp: list_feats: %v", err)
		return nil, fmt.Errorf("failed to query feats")
	}
	defer rows.Close()
	items := make([]models.CharacterFeat, 0)
	for rows.Next() {
		var f models.CharacterFeat
		if err := rows.Scan(&f.ID, &f.CharacterID, &f.Name, &f.Description, &f.Prerequisites, &f.Source, &f.LevelGained); err != nil {
			return nil, fmt.Errorf("failed to read feats")
		}
		items = append(items, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read feats")
	}
	return map[string]any{"feats": items, "count": len(items)}, nil
}

func woCreateFeat(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID   int64  `json:"character_id"`
		Character     string `json:"character"`
		Name          string `json:"name"`
		Description   string `json:"description"`
		Prerequisites string `json:"prerequisites"`
		Source        string `json:"source"`
		LevelGained   int    `json:"level_gained"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	charID, err := woCharacterID(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if args.LevelGained < 0 {
		return nil, fmt.Errorf("level_gained must be positive")
	}
	level := args.LevelGained
	if level == 0 {
		level = 1
	}
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO character_feats(character_id,name,description,prerequisites,source,level_gained,created_at) VALUES(?,?,?,?,?,?,?)`,
		charID, name, args.Description, args.Prerequisites, args.Source, level, now)
	if err != nil {
		log.Printf("mcp: create_feat: %v", err)
		return nil, fmt.Errorf("failed to create feat")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_feat id: %v", err)
		return nil, fmt.Errorf("failed to create feat")
	}
	return models.CharacterFeat{
		ID:            id,
		CharacterID:   charID,
		Name:          name,
		Description:   args.Description,
		Prerequisites: args.Prerequisites,
		Source:        args.Source,
		LevelGained:   level,
	}, nil
}

// ─── Companions ───

func woListCompanions(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	charID, err := woCharacterID(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id, character_id, name, type, race, hp_max, hp_current, ac, str, dex, con, int, wis, cha, speed, abilities, notes, portrait_url, is_alive
		 FROM companions WHERE character_id = ? ORDER BY name, id LIMIT ?`,
		charID, clampMCPLimit(args.Limit))
	if err != nil {
		log.Printf("mcp: list_companions: %v", err)
		return nil, fmt.Errorf("failed to query companions")
	}
	defer rows.Close()
	raceColors := GetRaceColorMap()
	items := make([]models.Companion, 0)
	for rows.Next() {
		var comp models.Companion
		var isAlive int
		if err := rows.Scan(&comp.ID, &comp.CharacterID, &comp.Name, &comp.Type, &comp.Race,
			&comp.HPMax, &comp.HPCurrent, &comp.AC, &comp.Str, &comp.Dex, &comp.Con,
			&comp.Int, &comp.Wis, &comp.Cha, &comp.Speed, &comp.Abilities,
			&comp.Notes, &comp.PortraitURL, &isAlive); err != nil {
			return nil, fmt.Errorf("failed to read companions")
		}
		comp.IsAlive = isAlive == 1
		comp.RaceColor = raceColors[comp.Race]
		items = append(items, comp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read companions")
	}
	return map[string]any{"companions": items, "count": len(items)}, nil
}

func woCreateCompanion(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CharacterID int64  `json:"character_id"`
		Character   string `json:"character"`
		Name        string `json:"name"`
		Type        string `json:"type"`
		Race        string `json:"race"`
		HPMax       int    `json:"hp_max"`
		HPCurrent   int    `json:"hp_current"`
		AC          int    `json:"ac"`
		Str         int    `json:"str"`
		Dex         int    `json:"dex"`
		Con         int    `json:"con"`
		Int         int    `json:"int"`
		Wis         int    `json:"wis"`
		Cha         int    `json:"cha"`
		Speed       int    `json:"speed"`
		Abilities   string `json:"abilities"`
		Notes       string `json:"notes"`
		PortraitURL string `json:"portrait_url"`
		IsAlive     *bool  `json:"is_alive"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	charID, err := woCharacterID(ctx, h, userID, args.CharacterID, args.Character)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	compType := strings.TrimSpace(args.Type)
	if compType == "" {
		compType = "companion"
	}
	if !woValidCompanionType(compType) {
		return nil, fmt.Errorf("type must be familiar, mount, companion, summoned, or pet")
	}
	hpMax := args.HPMax
	if hpMax == 0 {
		hpMax = 1
	}
	if hpMax < 0 {
		return nil, fmt.Errorf("hp_max must be positive")
	}
	hpCurrent := args.HPCurrent
	if hpCurrent == 0 {
		hpCurrent = hpMax
	}
	if hpCurrent < 0 {
		return nil, fmt.Errorf("hp_current must not be negative")
	}
	ac := args.AC
	if ac == 0 {
		ac = 10
	}
	statOr := func(v int) int {
		if v == 0 {
			return 10
		}
		return v
	}
	speed := args.Speed
	if speed == 0 {
		speed = 30
	}
	isAlive := true
	if args.IsAlive != nil {
		isAlive = *args.IsAlive
	}
	isAliveInt := 0
	if isAlive {
		isAliveInt = 1
	}
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO companions(character_id,name,type,race,hp_max,hp_current,ac,str,dex,con,int,wis,cha,speed,abilities,notes,portrait_url,is_alive,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		charID, name, compType, args.Race, hpMax, hpCurrent, ac,
		statOr(args.Str), statOr(args.Dex), statOr(args.Con), statOr(args.Int), statOr(args.Wis), statOr(args.Cha),
		speed, args.Abilities, args.Notes, args.PortraitURL, isAliveInt, now)
	if err != nil {
		log.Printf("mcp: create_companion: %v", err)
		return nil, fmt.Errorf("failed to create companion")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_companion id: %v", err)
		return nil, fmt.Errorf("failed to create companion")
	}
	return models.Companion{
		ID:          id,
		CharacterID: charID,
		Name:        name,
		Type:        compType,
		Race:        args.Race,
		HPMax:       hpMax,
		HPCurrent:   hpCurrent,
		AC:          ac,
		Str:         statOr(args.Str),
		Dex:         statOr(args.Dex),
		Con:         statOr(args.Con),
		Int:         statOr(args.Int),
		Wis:         statOr(args.Wis),
		Cha:         statOr(args.Cha),
		Speed:       speed,
		Abilities:   args.Abilities,
		Notes:       args.Notes,
		PortraitURL: args.PortraitURL,
		IsAlive:     isAlive,
		RaceColor:   GetRaceColorMap()[args.Race],
	}, nil
}

// ─── Crafting recipes ───

func woListCraftingRecipes(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Limit int `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id,user_id,name,description,category,difficulty_dc,crafting_time_hours,required_tools,required_materials,result_item_name,result_item_category,result_quantity,result_description,notes,created_at
		 FROM crafting_recipes WHERE user_id IS NULL OR user_id = ? ORDER BY name, id LIMIT ?`,
		userID, clampMCPLimit(args.Limit))
	if err != nil {
		log.Printf("mcp: list_crafting_recipes: %v", err)
		return nil, fmt.Errorf("failed to query crafting recipes")
	}
	defer rows.Close()
	items := make([]CraftingRecipe, 0)
	for rows.Next() {
		var r CraftingRecipe
		var uid sql.NullInt64
		if err := rows.Scan(&r.ID, &uid, &r.Name, &r.Description, &r.Category,
			&r.DifficultyDC, &r.CraftingTimeHours, &r.RequiredTools, &r.RequiredMaterials,
			&r.ResultItemName, &r.ResultItemCategory, &r.ResultQuantity,
			&r.ResultDescription, &r.Notes, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to read crafting recipes")
		}
		if uid.Valid {
			v := uid.Int64
			r.UserID = &v
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read crafting recipes")
	}
	return map[string]any{"crafting_recipes": items, "count": len(items)}, nil
}

func woCreateCraftingRecipe(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Name               string  `json:"name"`
		Description        string  `json:"description"`
		Category           string  `json:"category"`
		DifficultyDC       int     `json:"difficulty_dc"`
		CraftingTimeHours  float64 `json:"crafting_time_hours"`
		RequiredTools      string  `json:"required_tools"`
		RequiredMaterials  string  `json:"required_materials"`
		ResultItemName     string  `json:"result_item_name"`
		ResultItemCategory string  `json:"result_item_category"`
		ResultQuantity     int     `json:"result_quantity"`
		ResultDescription  string  `json:"result_description"`
		Notes              string  `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	category := strings.TrimSpace(args.Category)
	if category == "" {
		category = "other"
	}
	if !woValidCraftingCategory(category) {
		return nil, fmt.Errorf("category must be potion, scroll, magic-item, poison, or other")
	}
	if args.DifficultyDC < 0 {
		return nil, fmt.Errorf("difficulty_dc must be positive")
	}
	dc := args.DifficultyDC
	if dc == 0 {
		dc = 10
	}
	hours := args.CraftingTimeHours
	if hours == 0 {
		hours = 1
	}
	if hours < 0 {
		return nil, fmt.Errorf("crafting_time_hours must be positive")
	}
	tools := strings.TrimSpace(args.RequiredTools)
	if tools == "" {
		tools = "[]"
	}
	if !json.Valid([]byte(tools)) {
		return nil, fmt.Errorf("required_tools must be valid JSON")
	}
	materials := strings.TrimSpace(args.RequiredMaterials)
	if materials == "" {
		materials = "[]"
	}
	if !json.Valid([]byte(materials)) {
		return nil, fmt.Errorf("required_materials must be valid JSON")
	}
	resultCat := strings.TrimSpace(args.ResultItemCategory)
	if resultCat == "" {
		resultCat = "other"
	}
	resultQty := args.ResultQuantity
	if resultQty == 0 {
		resultQty = 1
	}
	if resultQty < 0 {
		return nil, fmt.Errorf("result_quantity must be positive")
	}
	createdAt := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO crafting_recipes(user_id,name,description,category,difficulty_dc,crafting_time_hours,required_tools,required_materials,result_item_name,result_item_category,result_quantity,result_description,notes,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		userID, name, args.Description, category, dc, hours, tools, materials,
		args.ResultItemName, resultCat, resultQty, args.ResultDescription, args.Notes, createdAt)
	if err != nil {
		log.Printf("mcp: create_crafting_recipe: %v", err)
		return nil, fmt.Errorf("failed to create crafting recipe")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_crafting_recipe id: %v", err)
		return nil, fmt.Errorf("failed to create crafting recipe")
	}
	uid := userID
	return CraftingRecipe{
		ID:                 id,
		UserID:             &uid,
		Name:               name,
		Description:        args.Description,
		Category:           category,
		DifficultyDC:       dc,
		CraftingTimeHours:  hours,
		RequiredTools:      tools,
		RequiredMaterials:  materials,
		ResultItemName:     args.ResultItemName,
		ResultItemCategory: resultCat,
		ResultQuantity:     resultQty,
		ResultDescription:  args.ResultDescription,
		Notes:              args.Notes,
		CreatedAt:          createdAt,
	}, nil
}

// ─── Combat log ───

func woListCombatLog(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Limit      int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ids, _, err := h.mcpCampaignScope(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"entries": []CombatLogEntry{}, "combat_log_entries": []CombatLogEntry{}, "count": 0}, nil
	}
	query := `SELECT id, campaign_id, combat_entry_id, actor_name, action, target_name, damage, damage_type, healing, condition_applied, roll_expression, roll_total, is_critical, description, created_at
	          FROM combat_log_entries WHERE campaign_id IN (` + woPlaceholders(len(ids)) + `) ORDER BY created_at DESC, id DESC LIMIT ?`
	qargs := woArgs(ids)
	qargs = append(qargs, clampMCPLimit(args.Limit))
	rows, err := db.DB.QueryContext(ctx, query, qargs...)
	if err != nil {
		log.Printf("mcp: list_combat_log: %v", err)
		return nil, fmt.Errorf("failed to query combat log")
	}
	defer rows.Close()
	items := make([]CombatLogEntry, 0)
	for rows.Next() {
		var e CombatLogEntry
		var crit int
		if err := rows.Scan(&e.ID, &e.CampaignID, &e.CombatEntryID, &e.ActorName, &e.Action,
			&e.TargetName, &e.Damage, &e.DamageType, &e.Healing, &e.ConditionApplied,
			&e.RollExpression, &e.RollTotal, &crit, &e.Description, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to read combat log")
		}
		e.IsCritical = crit == 1
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read combat log")
	}
	return map[string]any{"entries": items, "combat_log_entries": items, "count": len(items)}, nil
}

func woCreateCombatLogEntry(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID       int64  `json:"campaign_id"`
		Campaign         string `json:"campaign"`
		CombatEntryID    *int64 `json:"combat_entry_id"`
		ActorName        string `json:"actor_name"`
		Action           string `json:"action"`
		TargetName       string `json:"target_name"`
		Damage           int    `json:"damage"`
		DamageType       string `json:"damage_type"`
		Healing          int    `json:"healing"`
		ConditionApplied string `json:"condition_applied"`
		RollExpression   string `json:"roll_expression"`
		RollTotal        int    `json:"roll_total"`
		IsCritical       bool   `json:"is_critical"`
		Description      string `json:"description"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	if strings.TrimSpace(args.ActorName) == "" {
		return nil, fmt.Errorf("actor_name is required")
	}
	if strings.TrimSpace(args.Action) == "" {
		return nil, fmt.Errorf("action is required")
	}
	campID, err := woCampaignID(ctx, h, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	var combatEntryID any
	if args.CombatEntryID != nil {
		if *args.CombatEntryID <= 0 {
			return nil, fmt.Errorf("combat_entry_id must be positive")
		}
		var entryCampaign sql.NullInt64
		if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM combat_entries WHERE id = ?`, *args.CombatEntryID).Scan(&entryCampaign); err != nil {
			return nil, fmt.Errorf("combat entry %d not found", *args.CombatEntryID)
		}
		if entryCampaign.Valid && entryCampaign.Int64 != campID {
			return nil, fmt.Errorf("combat entry %d does not belong to this campaign", *args.CombatEntryID)
		}
		combatEntryID = *args.CombatEntryID
	}
	crit := 0
	if args.IsCritical {
		crit = 1
	}
	createdAt := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO combat_log_entries(campaign_id,combat_entry_id,actor_name,action,target_name,damage,damage_type,healing,condition_applied,roll_expression,roll_total,is_critical,description,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		campID, combatEntryID, args.ActorName, args.Action, args.TargetName, args.Damage,
		args.DamageType, args.Healing, args.ConditionApplied, args.RollExpression, args.RollTotal, crit, args.Description, createdAt)
	if err != nil {
		log.Printf("mcp: create_combat_log_entry: %v", err)
		return nil, fmt.Errorf("failed to create combat log entry")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_combat_log_entry id: %v", err)
		return nil, fmt.Errorf("failed to create combat log entry")
	}
	entry := CombatLogEntry{
		ID:               id,
		CampaignID:       &campID,
		ActorName:        args.ActorName,
		Action:           args.Action,
		TargetName:       args.TargetName,
		Damage:           args.Damage,
		DamageType:       args.DamageType,
		Healing:          args.Healing,
		ConditionApplied: args.ConditionApplied,
		RollExpression:   args.RollExpression,
		RollTotal:        args.RollTotal,
		IsCritical:       args.IsCritical,
		Description:      args.Description,
		CreatedAt:        createdAt,
	}
	if args.CombatEntryID != nil {
		v := *args.CombatEntryID
		entry.CombatEntryID = &v
	}
	return entry, nil
}
