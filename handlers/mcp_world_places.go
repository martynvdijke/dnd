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
	"villum/ent"
	"villum/ent/location"
	"villum/ent/npc"
	"villum/models"
)

// wpNow returns the timestamp format used by the REST create handlers.
func wpNow() string { return time.Now().UTC().Format(time.RFC3339) }

func wpLocationFromEnt(l *ent.Location) models.Location {
	out := models.Location{
		ID:          l.ID,
		UserID:      l.UserID,
		Name:        l.Name,
		Type:        l.Type,
		Description: l.Description,
		CreatedAt:   l.CreatedAt,
	}
	if l.ParentID != 0 {
		v := l.ParentID
		out.ParentID = &v
	}
	if l.Latitude != 0 {
		v := l.Latitude
		out.Latitude = &v
	}
	if l.Longitude != 0 {
		v := l.Longitude
		out.Longitude = &v
	}
	return out
}

func wpNPCFromEnt(n *ent.NPC) models.NPC {
	return models.NPC{
		ID:          n.ID,
		UserID:      n.UserID,
		Name:        n.Name,
		Race:        n.Race,
		Class:       n.Class,
		Description: n.Description,
		Notes:       n.Notes,
		Str:         n.Str,
		Dex:         n.Dex,
		Con:         n.Con,
		Int:         n.Int,
		Wis:         n.Wis,
		Cha:         n.Cha,
		HPMax:       n.HpMax,
		HPCurrent:   n.HpCurrent,
		IsAlive:     n.IsAlive,
		IsFull:      n.IsFull,
		AC:          n.Ac,
		Speed:       n.Speed,
		Skills:      n.Skills,
		Saves:       n.Saves,
		Features:    n.Features,
		Actions:     n.Actions,
		Backstory:   n.Backstory,
		PortraitURL: n.PortraitURL,
		CreatedAt:   n.CreatedAt,
	}
}

// mcpWorldPlacesToolDefinitions returns the MCP tool definitions for personal
// locations, NPCs, encounters, one-shot adventures and combat entries.
func mcpWorldPlacesToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_locations",
			"description": "List the primary user's personal locations with id, user_id, name, type, description, optional parent_id and latitude/longitude. Optionally filter by name text and/or type.",
			"inputSchema": mcpInputSchema(map[string]any{
				"q":     map[string]any{"type": "string", "description": "Case-insensitive substring filter on location name."},
				"type":  map[string]any{"type": "string", "description": "Only locations with this exact type (e.g. region, city, building)."},
				"limit": mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_location",
			"description": "Create a personal location for the primary user. Returns the created location with id and stored fields.",
			"inputSchema": mcpInputSchema(map[string]any{
				"name":        map[string]any{"type": "string", "description": "Location name (required)."},
				"type":        map[string]any{"type": "string", "description": "Location type (default region)."},
				"description": map[string]any{"type": "string", "description": "Location description."},
				"parent_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Optional parent location ID owned by the user."},
				"latitude":    map[string]any{"type": "number", "description": "Optional latitude."},
				"longitude":   map[string]any{"type": "number", "description": "Optional longitude."},
			}, "name"),
		},
		{
			"name":        "list_npcs",
			"description": "List the primary user's personal NPCs with race, class, description, ability scores, hit points, armour class, speed and portrait URL. Optionally filter by name text.",
			"inputSchema": mcpInputSchema(map[string]any{
				"q":     map[string]any{"type": "string", "description": "Case-insensitive substring filter on NPC name."},
				"limit": mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_npc",
			"description": "Create a personal NPC for the primary user. Returns the created NPC with id and stored fields.",
			"inputSchema": mcpInputSchema(map[string]any{
				"name":         map[string]any{"type": "string", "description": "NPC name (required)."},
				"race":         map[string]any{"type": "string", "description": "NPC race."},
				"class":        map[string]any{"type": "string", "description": "NPC class."},
				"description":  map[string]any{"type": "string", "description": "NPC description."},
				"notes":        map[string]any{"type": "string", "description": "DM notes."},
				"str":          map[string]any{"type": "integer", "description": "Strength score (default 10)."},
				"dex":          map[string]any{"type": "integer", "description": "Dexterity score (default 10)."},
				"con":          map[string]any{"type": "integer", "description": "Constitution score (default 10)."},
				"int":          map[string]any{"type": "integer", "description": "Intelligence score (default 10)."},
				"wis":          map[string]any{"type": "integer", "description": "Wisdom score (default 10)."},
				"cha":          map[string]any{"type": "integer", "description": "Charisma score (default 10)."},
				"hp_max":       map[string]any{"type": "integer", "description": "Maximum hit points (default 10)."},
				"hp_current":   map[string]any{"type": "integer", "description": "Current hit points (default hp_max)."},
				"is_alive":     map[string]any{"type": "boolean", "description": "Whether the NPC is alive (default true)."},
				"is_full":      map[string]any{"type": "boolean", "description": "Whether the NPC is full (default false)."},
				"ac":           map[string]any{"type": "integer", "description": "Armour class (default 10)."},
				"speed":        map[string]any{"type": "integer", "description": "Speed in feet (default 30)."},
				"skills":       map[string]any{"type": "string", "description": "Skills text."},
				"saves":        map[string]any{"type": "string", "description": "Saving throws text."},
				"features":     map[string]any{"type": "string", "description": "Features text."},
				"actions":      map[string]any{"type": "string", "description": "Actions text."},
				"backstory":    map[string]any{"type": "string", "description": "NPC backstory."},
				"portrait_url": map[string]any{"type": "string", "description": "Portrait image URL."},
			}, "name"),
		},
		{
			"name":        "create_encounter",
			"description": "Create a saved encounter template for the primary user, optionally attached to one of the user's campaigns (by campaign_id or campaign name). Returns the created encounter with id and stored fields.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID to attach the encounter to (optional)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"name":        map[string]any{"type": "string", "description": "Encounter name (required)."},
				"description": map[string]any{"type": "string", "description": "Encounter description."},
				"environment": map[string]any{"type": "string", "description": "Encounter environment."},
				"difficulty":  map[string]any{"type": "string", "enum": []string{"easy", "medium", "hard", "deadly"}, "description": "Difficulty (default medium)."},
				"xp_budget":   map[string]any{"type": "integer", "description": "XP budget."},
				"total_xp":    map[string]any{"type": "integer", "description": "Total monster XP."},
				"notes":       map[string]any{"type": "string", "description": "DM notes."},
			}, "name"),
		},
		{
			"name":        "add_encounter_monster",
			"description": "Add a monster to one of the primary user's encounter templates. Optionally pre-fill name, AC, HP, CR and source from a compendium monster by compendium_monster_id. Returns the created monster row.",
			"inputSchema": mcpInputSchema(map[string]any{
				"encounter_id":          map[string]any{"type": "integer", "minimum": 1, "description": "Encounter template ID owned by the user (required)."},
				"name":                  map[string]any{"type": "string", "description": "Monster name (required unless compendium_monster_id pre-fills it)."},
				"count":                 map[string]any{"type": "integer", "description": "Number of monsters (default 1)."},
				"cr":                    map[string]any{"type": "string", "description": "Challenge rating (e.g. 1/2, 3)."},
				"xp":                    map[string]any{"type": "integer", "description": "XP value per monster."},
				"ac":                    map[string]any{"type": "integer", "description": "Armour class."},
				"hp":                    map[string]any{"type": "integer", "description": "Hit points."},
				"initiative_mod":        map[string]any{"type": "integer", "description": "Initiative modifier."},
				"source":                map[string]any{"type": "string", "description": "Source (default homebrew)."},
				"notes":                 map[string]any{"type": "string", "description": "Notes."},
				"compendium_monster_id": map[string]any{"type": "integer", "minimum": 1, "description": "Optional compendium monster ID to pre-fill fields from."},
			}, "encounter_id"),
		},
		{
			"name":        "create_oneshot_adventure",
			"description": "Create a one-shot adventure for the primary user, optionally attached to one of the user's campaigns (by campaign_id or campaign name). Generates default act/scene structure for the five_room_dungeon and default templates. Returns the created adventure with id and stored fields.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":       map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID to attach the adventure to (optional)."},
				"campaign":          map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":             map[string]any{"type": "string", "description": "Adventure title (required)."},
				"premise":           map[string]any{"type": "string", "description": "Adventure premise."},
				"hook":              map[string]any{"type": "string", "description": "Adventure hook."},
				"template":          map[string]any{"type": "string", "description": "Template (default custom; five_room_dungeon and default generate structure)."},
				"estimated_minutes": map[string]any{"type": "integer", "description": "Estimated duration in minutes (default 180)."},
				"difficulty":        map[string]any{"type": "string", "description": "Difficulty (default medium)."},
				"notes":             map[string]any{"type": "string", "description": "DM notes."},
			}, "title"),
		},
		{
			"name":        "create_combat_entry",
			"description": "Create a combat tracker entry for one of the primary user's campaigns and/or characters, activated immediately. Returns the created entry with id and stored fields.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":       map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID the entry belongs to (optional)."},
				"campaign":          map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"character_id":      map[string]any{"type": "integer", "minimum": 1, "description": "Character ID the entry belongs to (optional)."},
				"character":         map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to character_id)."},
				"name":              map[string]any{"type": "string", "description": "Combatant name (required)."},
				"type":              map[string]any{"type": "string", "enum": []string{"character", "monster", "npc"}, "description": "Combatant type (default character)."},
				"initiative_roll":   map[string]any{"type": "integer", "description": "Initiative roll."},
				"initiative_mod":    map[string]any{"type": "integer", "description": "Initiative modifier."},
				"hp_max":            map[string]any{"type": "integer", "description": "Maximum hit points."},
				"hp_current":        map[string]any{"type": "integer", "description": "Current hit points."},
				"ac":                map[string]any{"type": "integer", "description": "Armour class."},
				"turn_order":        map[string]any{"type": "integer", "description": "Turn order."},
				"condition_ids":     map[string]any{"type": "string", "description": "Condition IDs (JSON array text, default [])."},
				"notes":             map[string]any{"type": "string", "description": "Notes."},
				"action_used":       map[string]any{"type": "boolean", "description": "Whether the action has been used."},
				"bonus_action_used": map[string]any{"type": "boolean", "description": "Whether the bonus action has been used."},
				"reaction_used":     map[string]any{"type": "boolean", "description": "Whether the reaction has been used."},
				"movement_used":     map[string]any{"type": "integer", "description": "Movement used in feet."},
				"movement_max":      map[string]any{"type": "integer", "description": "Maximum movement in feet (default 30)."},
			}, "name"),
		},
	}
}

// mcpWorldPlacesCallTool dispatches the world-places lane's MCP tools.
func mcpWorldPlacesCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	switch name {
	case "list_locations":
		res, err := wpToolListLocations(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_location":
		res, err := wpToolCreateLocation(ctx, h, userID, rawArgs)
		return res, true, err
	case "list_npcs":
		res, err := wpToolListNPCs(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_npc":
		res, err := wpToolCreateNPC(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_encounter":
		res, err := wpToolCreateEncounter(ctx, h, userID, rawArgs)
		return res, true, err
	case "add_encounter_monster":
		res, err := wpToolAddEncounterMonster(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_oneshot_adventure":
		res, err := wpToolCreateOneShotAdventure(ctx, h, userID, rawArgs)
		return res, true, err
	case "create_combat_entry":
		res, err := wpToolCreateCombatEntry(ctx, h, userID, rawArgs)
		return res, true, err
	}
	return nil, false, nil
}

func wpToolListLocations(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Q     string `json:"q"`
		Type  string `json:"type"`
		Limit int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	query := db.Client.Location.Query().Where(location.UserID(userID))
	if q := strings.TrimSpace(args.Q); q != "" {
		query = query.Where(location.NameContainsFold(q))
	}
	if typ := strings.TrimSpace(args.Type); typ != "" {
		query = query.Where(location.Type(typ))
	}
	rows, err := query.Order(location.ByName()).Limit(clampMCPLimit(args.Limit)).All(ctx)
	if err != nil {
		log.Printf("mcp: list_locations: %v", err)
		return nil, fmt.Errorf("failed to query locations")
	}
	items := make([]models.Location, 0, len(rows))
	for _, l := range rows {
		items = append(items, wpLocationFromEnt(l))
	}
	return map[string]any{
		"locations": items,
		"count":     len(items),
	}, nil
}

func wpToolCreateLocation(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Name        string   `json:"name"`
		Type        string   `json:"type"`
		Description string   `json:"description"`
		ParentID    int64    `json:"parent_id"`
		Latitude    *float64 `json:"latitude"`
		Longitude   *float64 `json:"longitude"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	locType := strings.TrimSpace(args.Type)
	if locType == "" {
		locType = "region"
	}
	if args.ParentID > 0 {
		_, err := db.Client.Location.Query().
			Where(location.ID(args.ParentID), location.UserID(userID)).
			Only(ctx)
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("parent location not found")
		}
		if err != nil {
			log.Printf("mcp: create_location parent: %v", err)
			return nil, fmt.Errorf("failed to query parent location")
		}
	}
	create := db.Client.Location.Create().
		SetUserID(userID).
		SetName(name).
		SetType(locType).
		SetDescription(args.Description).
		SetCreatedAt(wpNow())
	if args.ParentID > 0 {
		create.SetParentID(args.ParentID)
	}
	if args.Latitude != nil {
		create.SetLatitude(*args.Latitude)
	}
	if args.Longitude != nil {
		create.SetLongitude(*args.Longitude)
	}
	created, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_location: %v", err)
		return nil, fmt.Errorf("failed to create location")
	}
	return wpLocationFromEnt(created), nil
}

func wpToolListNPCs(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Q     string `json:"q"`
		Limit int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	query := db.Client.NPC.Query().Where(npc.UserID(userID))
	if q := strings.TrimSpace(args.Q); q != "" {
		query = query.Where(npc.NameContainsFold(q))
	}
	rows, err := query.Order(npc.ByName()).Limit(clampMCPLimit(args.Limit)).All(ctx)
	if err != nil {
		log.Printf("mcp: list_npcs: %v", err)
		return nil, fmt.Errorf("failed to query npcs")
	}
	items := make([]models.NPC, 0, len(rows))
	for _, n := range rows {
		items = append(items, wpNPCFromEnt(n))
	}
	return map[string]any{
		"npcs":  items,
		"count": len(items),
	}, nil
}

func wpToolCreateNPC(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Name        string `json:"name"`
		Race        string `json:"race"`
		Class       string `json:"class"`
		Description string `json:"description"`
		Notes       string `json:"notes"`
		Str         int    `json:"str"`
		Dex         int    `json:"dex"`
		Con         int    `json:"con"`
		Int         int    `json:"int"`
		Wis         int    `json:"wis"`
		Cha         int    `json:"cha"`
		HPMax       int    `json:"hp_max"`
		HPCurrent   int    `json:"hp_current"`
		IsAlive     *bool  `json:"is_alive"`
		IsFull      bool   `json:"is_full"`
		AC          int    `json:"ac"`
		Speed       int    `json:"speed"`
		Skills      string `json:"skills"`
		Saves       string `json:"saves"`
		Features    string `json:"features"`
		Actions     string `json:"actions"`
		Backstory   string `json:"backstory"`
		PortraitURL string `json:"portrait_url"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	statOrDefault := func(v int) int {
		if v == 0 {
			return 10
		}
		return v
	}
	hpMax := args.HPMax
	if hpMax == 0 {
		hpMax = 10
	}
	hpCurrent := args.HPCurrent
	if hpCurrent == 0 {
		hpCurrent = hpMax
	}
	isAlive := true
	if args.IsAlive != nil {
		isAlive = *args.IsAlive
	}
	ac := args.AC
	if ac == 0 {
		ac = 10
	}
	speed := args.Speed
	if speed == 0 {
		speed = 30
	}
	created, err := db.Client.NPC.Create().
		SetUserID(userID).
		SetName(name).
		SetRace(args.Race).
		SetClass(args.Class).
		SetDescription(args.Description).
		SetNotes(args.Notes).
		SetStr(statOrDefault(args.Str)).
		SetDex(statOrDefault(args.Dex)).
		SetCon(statOrDefault(args.Con)).
		SetInt(statOrDefault(args.Int)).
		SetWis(statOrDefault(args.Wis)).
		SetCha(statOrDefault(args.Cha)).
		SetHpMax(hpMax).
		SetHpCurrent(hpCurrent).
		SetIsAlive(isAlive).
		SetIsFull(args.IsFull).
		SetAc(ac).
		SetSpeed(speed).
		SetSkills(args.Skills).
		SetSaves(args.Saves).
		SetFeatures(args.Features).
		SetActions(args.Actions).
		SetBackstory(args.Backstory).
		SetPortraitURL(args.PortraitURL).
		SetCreatedAt(wpNow()).
		Save(ctx)
	if err != nil {
		log.Printf("mcp: create_npc: %v", err)
		return nil, fmt.Errorf("failed to create npc")
	}
	return wpNPCFromEnt(created), nil
}

func wpValidEncounterDifficulty(d string) bool {
	switch d {
	case "easy", "medium", "hard", "deadly":
		return true
	}
	return false
}

func wpToolCreateEncounter(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID  int64  `json:"campaign_id"`
		Campaign    string `json:"campaign"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Environment string `json:"environment"`
		Difficulty  string `json:"difficulty"`
		XPBudget    int    `json:"xp_budget"`
		TotalXP     int    `json:"total_xp"`
		Notes       string `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	var campaignID int64
	if args.CampaignID > 0 || strings.TrimSpace(args.Campaign) != "" {
		ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
		if err != nil {
			return nil, err
		}
		campaignID = ca.ID
	}
	difficulty := strings.TrimSpace(args.Difficulty)
	if difficulty == "" {
		difficulty = "medium"
	}
	if !wpValidEncounterDifficulty(difficulty) {
		return nil, fmt.Errorf("difficulty must be easy, medium, hard, or deadly")
	}
	now := wpNow()
	var campArg any
	if campaignID > 0 {
		campArg = campaignID
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO encounter_templates(campaign_id,user_id,name,description,environment,difficulty,xp_budget,total_xp,notes,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		campArg, userID, name, args.Description, args.Environment, difficulty, args.XPBudget, args.TotalXP, args.Notes, now)
	if err != nil {
		log.Printf("mcp: create_encounter: %v", err)
		return nil, fmt.Errorf("failed to create encounter")
	}
	id, _ := res.LastInsertId()
	return map[string]any{
		"id":          id,
		"user_id":     userID,
		"campaign_id": campaignID,
		"name":        name,
		"description": args.Description,
		"environment": args.Environment,
		"difficulty":  difficulty,
		"xp_budget":   args.XPBudget,
		"total_xp":    args.TotalXP,
		"notes":       args.Notes,
		"created_at":  now,
	}, nil
}

func wpToolAddEncounterMonster(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		EncounterID         int64  `json:"encounter_id"`
		Name                string `json:"name"`
		Count               int    `json:"count"`
		CR                  string `json:"cr"`
		XP                  int    `json:"xp"`
		AC                  int    `json:"ac"`
		HP                  int    `json:"hp"`
		InitiativeMod       int    `json:"initiative_mod"`
		Source              string `json:"source"`
		Notes               string `json:"notes"`
		CompendiumMonsterID *int64 `json:"compendium_monster_id"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	if args.EncounterID <= 0 {
		return nil, fmt.Errorf("encounter_id is required")
	}
	var ownerID int64
	err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM encounter_templates WHERE id = ?`, args.EncounterID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("encounter not found")
	}
	if err != nil {
		log.Printf("mcp: add_encounter_monster encounter: %v", err)
		return nil, fmt.Errorf("failed to query encounter")
	}
	if ownerID != userID {
		return nil, fmt.Errorf("encounter not found")
	}
	if args.Count < 1 {
		args.Count = 1
	}
	if args.Source == "" {
		args.Source = "homebrew"
	}
	if args.CompendiumMonsterID != nil && *args.CompendiumMonsterID > 0 {
		var name, cr, source string
		var ac, hp int
		if err := db.DB.QueryRowContext(ctx, `SELECT name, ac, hp, cr, source FROM compendium_monsters WHERE id = ?`, *args.CompendiumMonsterID).Scan(&name, &ac, &hp, &cr, &source); err == nil {
			if args.Name == "" {
				args.Name = name
			}
			if args.AC == 0 {
				args.AC = ac
			}
			if args.HP == 0 {
				args.HP = hp
			}
			if args.CR == "" {
				args.CR = cr
			}
			if args.Source == "homebrew" {
				args.Source = source
			}
		}
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	var compArg any
	if args.CompendiumMonsterID != nil {
		compArg = *args.CompendiumMonsterID
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO encounter_monsters(encounter_id,name,count,cr,xp,ac,hp,initiative_mod,source,notes,compendium_monster_id) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		args.EncounterID, name, args.Count, args.CR, args.XP, args.AC, args.HP, args.InitiativeMod, args.Source, args.Notes, compArg)
	if err != nil {
		log.Printf("mcp: add_encounter_monster: %v", err)
		return nil, fmt.Errorf("failed to add encounter monster")
	}
	id, _ := res.LastInsertId()
	out := map[string]any{
		"id":             id,
		"encounter_id":   args.EncounterID,
		"name":           name,
		"count":          args.Count,
		"cr":             args.CR,
		"xp":             args.XP,
		"ac":             args.AC,
		"hp":             args.HP,
		"initiative_mod": args.InitiativeMod,
		"source":         args.Source,
		"notes":          args.Notes,
	}
	if args.CompendiumMonsterID != nil {
		out["compendium_monster_id"] = *args.CompendiumMonsterID
	}
	return out, nil
}

func wpToolCreateOneShotAdventure(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID       int64  `json:"campaign_id"`
		Campaign         string `json:"campaign"`
		Title            string `json:"title"`
		Premise          string `json:"premise"`
		Hook             string `json:"hook"`
		Template         string `json:"template"`
		EstimatedMinutes int    `json:"estimated_minutes"`
		Difficulty       string `json:"difficulty"`
		Notes            string `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	var campaignID int64
	if args.CampaignID > 0 || strings.TrimSpace(args.Campaign) != "" {
		ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
		if err != nil {
			return nil, err
		}
		if !mcnIsCampaignDM(ctx, userID, ca.ID) {
			return nil, fmt.Errorf("forbidden: only the campaign DM can create one-shot adventures in a campaign")
		}
		campaignID = ca.ID
	}
	template := strings.TrimSpace(args.Template)
	if template == "" {
		template = "custom"
	}
	minutes := args.EstimatedMinutes
	if minutes <= 0 {
		minutes = 180
	}
	difficulty := strings.TrimSpace(args.Difficulty)
	if difficulty == "" {
		difficulty = "medium"
	}
	now := wpNow()
	var campArg any
	if campaignID > 0 {
		campArg = campaignID
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO oneshot_adventures(user_id,campaign_id,title,premise,hook,template,estimated_minutes,difficulty,notes,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		userID, campArg, title, args.Premise, args.Hook, template, minutes, difficulty, args.Notes, now, now)
	if err != nil {
		log.Printf("mcp: create_oneshot_adventure: %v", err)
		return nil, fmt.Errorf("failed to create one-shot adventure")
	}
	id, _ := res.LastInsertId()

	// Mirror the REST create handler: generate acts/scenes from known templates.
	if template == "five_room_dungeon" {
		generateFiveRoomDungeonStructure(id, difficulty)
	} else if template == "default" {
		generateDefaultStructure(id)
	}

	return mcpOneShotAdventure{
		ID:               id,
		UserID:           userID,
		CampaignID:       campaignID,
		Title:            title,
		Premise:          args.Premise,
		Hook:             args.Hook,
		Template:         template,
		EstimatedMinutes: minutes,
		Difficulty:       difficulty,
		Notes:            args.Notes,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}

func wpToolCreateCombatEntry(ctx context.Context, h *MCPHandler, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID      int64  `json:"campaign_id"`
		Campaign        string `json:"campaign"`
		CharacterID     int64  `json:"character_id"`
		Character       string `json:"character"`
		Name            string `json:"name"`
		Type            string `json:"type"`
		InitiativeRoll  int    `json:"initiative_roll"`
		InitiativeMod   int    `json:"initiative_mod"`
		HPMax           int    `json:"hp_max"`
		HPCurrent       int    `json:"hp_current"`
		AC              int    `json:"ac"`
		TurnOrder       int    `json:"turn_order"`
		ConditionIDs    string `json:"condition_ids"`
		Notes           string `json:"notes"`
		ActionUsed      bool   `json:"action_used"`
		BonusActionUsed bool   `json:"bonus_action_used"`
		ReactionUsed    bool   `json:"reaction_used"`
		MovementUsed    int    `json:"movement_used"`
		MovementMax     int    `json:"movement_max"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	entryType := strings.TrimSpace(args.Type)
	if entryType == "" {
		entryType = "character"
	}
	if entryType != "character" && entryType != "monster" && entryType != "npc" {
		return nil, fmt.Errorf("type must be character, monster, or npc")
	}
	var campaignID int64
	if args.CampaignID > 0 || strings.TrimSpace(args.Campaign) != "" {
		ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
		if err != nil {
			return nil, err
		}
		campaignID = ca.ID
	}
	var characterID int64
	if args.CharacterID > 0 || strings.TrimSpace(args.Character) != "" {
		ch, err := h.findOwnedCharacter(ctx, userID, args.CharacterID, args.Character)
		if err != nil {
			return nil, err
		}
		characterID = ch.ID
	}
	if args.MovementMax <= 0 {
		args.MovementMax = 30
	}
	if strings.TrimSpace(args.ConditionIDs) == "" {
		args.ConditionIDs = "[]"
	}
	if err := mcpValidateJSONIDArray(args.ConditionIDs, "condition_ids"); err != nil {
		return nil, err
	}
	now := wpNow()
	var charArg, campArg any
	if characterID > 0 {
		charArg = characterID
	}
	if campaignID > 0 {
		campArg = campaignID
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO combat_entries(character_id,campaign_id,name,type,initiative_roll,initiative_mod,hp_max,hp_current,ac,turn_order,condition_ids,notes,action_used,bonus_action_used,reaction_used,movement_used,movement_max,is_active,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,1,?)`,
		charArg, campArg, name, entryType, args.InitiativeRoll, args.InitiativeMod, args.HPMax, args.HPCurrent, args.AC,
		args.TurnOrder, args.ConditionIDs, args.Notes,
		boolToInt(args.ActionUsed), boolToInt(args.BonusActionUsed), boolToInt(args.ReactionUsed), args.MovementUsed, args.MovementMax, now)
	if err != nil {
		log.Printf("mcp: create_combat_entry: %v", err)
		return nil, fmt.Errorf("failed to create combat entry")
	}
	id, _ := res.LastInsertId()
	if campaignID > 0 {
		SendCombatUpdate(campaignID)
	}
	out := map[string]any{
		"id":                id,
		"name":              name,
		"type":              entryType,
		"initiative_roll":   args.InitiativeRoll,
		"initiative_mod":    args.InitiativeMod,
		"hp_max":            args.HPMax,
		"hp_current":        args.HPCurrent,
		"ac":                args.AC,
		"is_active":         true,
		"turn_order":        args.TurnOrder,
		"condition_ids":     args.ConditionIDs,
		"notes":             args.Notes,
		"action_used":       args.ActionUsed,
		"bonus_action_used": args.BonusActionUsed,
		"reaction_used":     args.ReactionUsed,
		"movement_used":     args.MovementUsed,
		"movement_max":      args.MovementMax,
		"created_at":        now,
	}
	if campaignID > 0 {
		out["campaign_id"] = campaignID
	}
	if characterID > 0 {
		out["character_id"] = characterID
	}
	return out, nil
}
