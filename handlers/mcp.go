package handlers

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/ent"
	"villum/ent/campaign"
	"villum/ent/campaignmember"
	"villum/ent/character"
	"villum/search"
)

// MCP server protocol constants. The server speaks JSON-RPC 2.0 over the MCP
// Streamable HTTP transport (POST only) and is strictly read-only.
const (
	mcpServerName       = "dnd-mcp"
	mcpServerVersion    = "1.0.0"
	mcpLatestProtocol   = "2025-11-25"
	mcpMaxRequestBody   = 4 << 20
	mcpDefaultListLimit = 100
	mcpMaxListLimit     = 500
)

// mcpSupportedProtocols lists the MCP revisions this server's initialize
// handshake supports. The negotiated version is echoed back in the
// MCP-Protocol-Version response header.
var mcpSupportedProtocols = []string{
	"2024-11-05",
	"2025-03-26",
	"2025-06-18",
	"2025-11-25",
}

// MCPHandler serves a personal, read-only Model Context Protocol server for the
// dnd (Villum) campaign manager. Access is authenticated by the shared
// MCP_TOKEN bearer secret, and every tool is scoped to one primary user: the
// user id in MCP_USER_ID when set, otherwise the oldest admin/owner account in
// the database. It never returns tokens, password hashes or other credentials.
type MCPHandler struct{}

// NewMCPHandler returns a handler for POST /api/mcp.
func NewMCPHandler() *MCPHandler { return &MCPHandler{} }

// RegisterMCPRoutes mounts the MCP endpoint on the engine. The route is
// intentionally outside the session/CSRF/API-token middleware stack: the
// handler enforces its own bearer-token authentication and answers non-POST
// requests with 405 + Allow: POST.
func RegisterMCPRoutes(r *gin.Engine) {
	r.Any("/api/mcp", NewMCPHandler().Handle)
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

var rpcNullID = json.RawMessage("null")

// Handle is the HTTP entry point for /api/mcp. It implements the JSON-RPC 2.0
// requests used by MCP Streamable HTTP: POST carries requests and
// notifications; GET/DELETE are not offered (405, as permitted by the spec).
func (h *MCPHandler) Handle(c *gin.Context) {
	if c.Request.Method != http.MethodPost {
		c.Header("Allow", "POST")
		c.JSON(http.StatusMethodNotAllowed, rpcResponse{
			JSONRPC: "2.0",
			ID:      rpcNullID,
			Error:   &rpcError{Code: -32600, Message: "method not allowed; use POST"},
		})
		return
	}

	// Authentication is enforced before any body or data access. MCP_TOKEN
	// unset means the endpoint is closed.
	if !mcpAuthorized(c) {
		c.Header("WWW-Authenticate", "Bearer")
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusUnauthorized, rpcResponse{
			JSONRPC: "2.0",
			ID:      rpcNullID,
			Error:   &rpcError{Code: -32001, Message: "unauthorized"},
		})
		return
	}

	c.Header("Cache-Control", "no-store")

	body, err := io.ReadAll(io.LimitReader(c.Request.Body, mcpMaxRequestBody+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, rpcResponse{
			JSONRPC: "2.0",
			ID:      rpcNullID,
			Error:   &rpcError{Code: -32700, Message: "failed to read request body"},
		})
		return
	}
	if len(body) > mcpMaxRequestBody {
		c.JSON(http.StatusRequestEntityTooLarge, rpcResponse{
			JSONRPC: "2.0",
			ID:      rpcNullID,
			Error:   &rpcError{Code: -32600, Message: "request body too large"},
		})
		return
	}

	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "[") {
		c.JSON(http.StatusBadRequest, rpcResponse{
			JSONRPC: "2.0",
			ID:      rpcNullID,
			Error:   &rpcError{Code: -32600, Message: "JSON-RPC batch requests are not supported"},
		})
		return
	}

	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		c.JSON(http.StatusBadRequest, rpcResponse{
			JSONRPC: "2.0",
			ID:      rpcNullID,
			Error:   &rpcError{Code: -32700, Message: "parse error"},
		})
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		id := req.ID
		if len(id) == 0 {
			id = rpcNullID
		}
		c.JSON(http.StatusBadRequest, rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error:   &rpcError{Code: -32600, Message: "invalid JSON-RPC request"},
		})
		return
	}

	c.Header("MCP-Protocol-Version", mcpNegotiateProtocol(req))

	// JSON-RPC notifications have no id and expect no response body.
	if len(req.ID) == 0 {
		c.Status(http.StatusAccepted)
		c.Writer.WriteHeaderNow()
		return
	}

	result, rpcErr := h.dispatch(c.Request.Context(), req)
	if rpcErr != nil {
		c.JSON(http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: rpcErr})
		return
	}
	c.JSON(http.StatusOK, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result})
}

// mcpAuthorized checks the Authorization header against MCP_TOKEN. Both values
// are hashed first so the constant-time comparison does not leak the length of
// the configured secret. An unset or empty MCP_TOKEN rejects every request.
func mcpAuthorized(c *gin.Context) bool {
	expected := strings.TrimSpace(os.Getenv("MCP_TOKEN"))
	if expected == "" {
		return false
	}
	auth := c.GetHeader("Authorization")
	const prefix = "Bearer "
	if len(auth) <= len(prefix) || !strings.EqualFold(auth[:len(prefix)], prefix) {
		return false
	}
	provided := strings.TrimSpace(auth[len(prefix):])
	if provided == "" {
		return false
	}
	expectedHash := sha256.Sum256([]byte(expected))
	providedHash := sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(expectedHash[:], providedHash[:]) == 1
}

func mcpSupportedProtocol(version string) bool {
	for _, v := range mcpSupportedProtocols {
		if version == v {
			return true
		}
	}
	return false
}

func mcpNegotiateProtocol(req rpcRequest) string {
	if req.Method == "initialize" && len(req.Params) > 0 {
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if json.Unmarshal(req.Params, &params) == nil && mcpSupportedProtocol(params.ProtocolVersion) {
			return params.ProtocolVersion
		}
	}
	return mcpLatestProtocol
}

func (h *MCPHandler) dispatch(ctx context.Context, req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		version := mcpLatestProtocol
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 && json.Unmarshal(req.Params, &params) == nil && mcpSupportedProtocol(params.ProtocolVersion) {
			version = params.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities": map[string]any{
				"tools": map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{
				"name":    mcpServerName,
				"version": mcpServerVersion,
			},
			"instructions": "Read-only access to one user's Villum/D&D data: characters, campaigns, one-shot adventures, encounter templates, combat entries, and the shared compendium. Use list_characters/get_character for characters, list_campaigns/get_campaign for campaigns the user owns or plays in, list_oneshot_adventures, list_encounters and list_combat_encounters for DM prep and active combat, and search_compendium for spells, monsters, equipment, races, classes, feats and backgrounds. Nothing here modifies data.",
		}, nil

	case "ping":
		return map[string]any{}, nil

	case "tools/list":
		return map[string]any{"tools": mcpToolDefinitions()}, nil

	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			return nil, &rpcError{Code: -32602, Message: "tools/call requires a tool name"}
		}
		if !mcpToolExists(params.Name) {
			return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool: %s", params.Name)}
		}
		result, err := h.callTool(ctx, params.Name, params.Arguments)
		if err != nil {
			return mcpToolErrorResult(err.Error()), nil
		}
		return mcpToolResult(result), nil

	case "notifications/initialized", "notifications/cancelled":
		return map[string]any{}, nil

	default:
		if strings.HasPrefix(req.Method, "notifications/") {
			return map[string]any{}, nil
		}
		return nil, &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)}
	}
}

func mcpToolErrorResult(message string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": message}},
		"isError": true,
	}
}

func mcpToolResult(v any) map[string]any {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcpToolErrorResult("failed to encode tool result")
	}
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": string(b)}},
		"structuredContent": v,
	}
}

func mcpInputSchema(props map[string]any, required ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	s := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func mcpLimitSchema() map[string]any {
	return map[string]any{
		"type":        "integer",
		"minimum":     1,
		"maximum":     mcpMaxListLimit,
		"description": "Maximum number of items to return (default 100, max 500).",
	}
}

func mcpToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_characters",
			"description": "List the primary user's player characters with race, class, level, hit points, armour class and the campaigns they belong to. Optionally filter by name.",
			"inputSchema": mcpInputSchema(map[string]any{
				"q":     map[string]any{"type": "string", "description": "Case-insensitive substring filter on character name."},
				"limit": mcpLimitSchema(),
			}),
		},
		{
			"name":        "get_character",
			"description": "Get one of the primary user's characters in detail: ability scores, hit points, backstory/personality fields, inventory, spells, features, classes and campaigns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":   map[string]any{"type": "integer", "minimum": 1, "description": "Character ID (alternative to name)."},
				"name": map[string]any{"type": "string", "description": "Character name (case-insensitive, alternative to id)."},
			}),
		},
		{
			"name":        "list_campaigns",
			"description": "List campaigns the primary user owns or is a member of, with party name, my role, member count and character count.",
			"inputSchema": mcpInputSchema(map[string]any{
				"q":     map[string]any{"type": "string", "description": "Case-insensitive substring filter on campaign or party name."},
				"limit": mcpLimitSchema(),
			}),
		},
		{
			"name":        "get_campaign",
			"description": "Get one campaign the primary user owns or belongs to, including its members (username, display name, role) and the characters attached to it.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":   map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to name)."},
				"name": map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to id)."},
			}),
		},
		{
			"name":        "list_oneshot_adventures",
			"description": "List the primary user's one-shot adventures with title, premise, hook, template, difficulty and estimated duration. Optionally filter to one campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only adventures attached to this campaign ID."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "list_encounters",
			"description": "List the primary user's saved encounter templates with environment, difficulty, XP budget and monster count. Optionally filter to one campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only encounters attached to this campaign ID."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "list_combat_encounters",
			"description": "List combat tracker entries for the primary user's campaigns and characters: initiative, hit points, armour class, turn order, active flag and conditions. Optionally filter by campaign or to active entries only.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only combat entries for this campaign ID."},
				"active_only": map[string]any{"type": "boolean", "description": "Only entries with is_active = true (default false)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "search_compendium",
			"description": "Search the shared D&D compendium by name for spells, equipment, monsters, races, classes, feats or backgrounds. Returns id, type, name, subtype (school/category/CR) and source.",
			"inputSchema": mcpInputSchema(map[string]any{
				"q":            map[string]any{"type": "string", "description": "Name search text (required)."},
				"type":         map[string]any{"type": "string", "enum": []string{"spell", "equipment", "monster", "race", "class", "feat", "background"}, "description": "Restrict results to one compendium kind."},
				"class":        map[string]any{"type": "string", "description": "Spell class list filter (e.g. Wizard)."},
				"level":        map[string]any{"type": "string", "description": "Spell level filter."},
				"school":       map[string]any{"type": "string", "description": "Spell school filter."},
				"cr":           map[string]any{"type": "string", "description": "Monster challenge rating filter."},
				"category":     map[string]any{"type": "string", "description": "Equipment category filter."},
				"monster_type": map[string]any{"type": "string", "description": "Monster type filter."},
				"limit":        mcpLimitSchema(),
			}, "q"),
		},
	}
}

func mcpToolExists(name string) bool {
	for _, t := range mcpToolDefinitions() {
		if t["name"] == name {
			return true
		}
	}
	return false
}

func decodeMCPArgs(raw json.RawMessage, dst any) error {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("invalid tool arguments: %v", err)
	}
	return nil
}

func clampMCPLimit(limit int) int {
	if limit <= 0 {
		return mcpDefaultListLimit
	}
	if limit > mcpMaxListLimit {
		return mcpMaxListLimit
	}
	return limit
}

// mcpPrimaryUserID resolves the single user all MCP tools are scoped to.
// MCP_USER_ID wins when set; otherwise the oldest admin/owner account is used
// (falling back to the oldest user when no admin exists yet).
func mcpPrimaryUserID(ctx context.Context) (int64, error) {
	if raw := strings.TrimSpace(os.Getenv("MCP_USER_ID")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return 0, fmt.Errorf("MCP_USER_ID must be a positive integer")
		}
		var found int64
		err = db.DB.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ?`, id).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("MCP_USER_ID %d does not match a user", id)
		}
		if err != nil {
			log.Printf("mcp: resolve primary user: %v", err)
			return 0, fmt.Errorf("failed to resolve primary user")
		}
		return found, nil
	}

	var id int64
	err := db.DB.QueryRowContext(ctx,
		`SELECT id FROM users ORDER BY CASE WHEN role IN ('admin','owner') THEN 0 ELSE 1 END, id ASC LIMIT 1`).
		Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("no users exist yet; create an admin user or set MCP_USER_ID")
	}
	if err != nil {
		log.Printf("mcp: resolve primary user: %v", err)
		return 0, fmt.Errorf("failed to resolve primary user")
	}
	return id, nil
}

func (h *MCPHandler) callTool(ctx context.Context, name string, rawArgs json.RawMessage) (any, error) {
	if db.DB == nil || db.Client == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	userID, err := mcpPrimaryUserID(ctx)
	if err != nil {
		return nil, err
	}
	switch name {
	case "list_characters":
		return h.toolListCharacters(ctx, userID, rawArgs)
	case "get_character":
		return h.toolGetCharacter(ctx, userID, rawArgs)
	case "list_campaigns":
		return h.toolListCampaigns(ctx, userID, rawArgs)
	case "get_campaign":
		return h.toolGetCampaign(ctx, userID, rawArgs)
	case "list_oneshot_adventures":
		return h.toolListOneShotAdventures(ctx, userID, rawArgs)
	case "list_encounters":
		return h.toolListEncounters(ctx, userID, rawArgs)
	case "list_combat_encounters":
		return h.toolListCombatEncounters(ctx, userID, rawArgs)
	case "search_compendium":
		return h.toolSearchCompendium(ctx, rawArgs)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// ─── Characters ───

type mcpCampaignRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type mcpCharacterSummary struct {
	ID            int64            `json:"id"`
	Name          string           `json:"name"`
	Race          string           `json:"race"`
	Class         string           `json:"class"`
	Subclass      string           `json:"subclass,omitempty"`
	Level         int              `json:"level"`
	Background    string           `json:"background,omitempty"`
	Alignment     string           `json:"alignment,omitempty"`
	CharacterType string           `json:"character_type"`
	XP            int              `json:"xp"`
	HPMax         int              `json:"hp_max"`
	HPCurrent     int              `json:"hp_current"`
	AC            int              `json:"ac"`
	PortraitURL   string           `json:"portrait_url,omitempty"`
	Campaigns     []mcpCampaignRef `json:"campaigns"`
}

type mcpInventoryItem struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Category string `json:"category"`
	Equipped bool   `json:"equipped"`
}

type mcpSpellSummary struct {
	Name     string `json:"name"`
	Level    int    `json:"level"`
	School   string `json:"school"`
	Prepared bool   `json:"prepared"`
}

type mcpFeatureSummary struct {
	Name        string `json:"name"`
	LevelGained int    `json:"level_gained"`
}

type mcpClassSummary struct {
	Class    string `json:"class"`
	Subclass string `json:"subclass,omitempty"`
	Level    int    `json:"level"`
}

func mcpCharacterCampaignRefs(ctx context.Context, ids []int64) (map[int64][]mcpCampaignRef, error) {
	out := make(map[int64][]mcpCampaignRef, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.DB.QueryContext(ctx,
		`SELECT cc.character_id, c.id, c.name
		 FROM campaign_characters cc
		 JOIN campaigns c ON c.id = cc.campaign_id
		 WHERE cc.character_id IN (`+placeholders+`)
		 ORDER BY c.name, c.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var charID int64
		var ref mcpCampaignRef
		if err := rows.Scan(&charID, &ref.ID, &ref.Name); err != nil {
			return nil, err
		}
		out[charID] = append(out[charID], ref)
	}
	return out, rows.Err()
}

func mcpToCharacterSummary(ch *ent.Character, refs []mcpCampaignRef) mcpCharacterSummary {
	if refs == nil {
		refs = []mcpCampaignRef{}
	}
	return mcpCharacterSummary{
		ID:            ch.ID,
		Name:          ch.Name,
		Race:          ch.Race,
		Class:         ch.Class,
		Subclass:      ch.Subclass,
		Level:         ch.Level,
		Background:    ch.Background,
		Alignment:     ch.Alignment,
		CharacterType: ch.CharacterType,
		XP:            ch.Xp,
		HPMax:         ch.HpMax,
		HPCurrent:     ch.HpCurrent,
		AC:            ch.Ac,
		PortraitURL:   ch.PortraitURL,
		Campaigns:     refs,
	}
}

func (h *MCPHandler) toolListCharacters(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Q     string `json:"q"`
		Limit int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}

	q := db.Client.Character.Query().
		Where(character.UserID(userID)).
		Order(ent.Asc(character.FieldName), ent.Asc(character.FieldID))
	if filter := strings.TrimSpace(args.Q); filter != "" {
		q = q.Where(character.NameContainsFold(filter))
	}
	chars, err := q.All(ctx)
	if err != nil {
		log.Printf("mcp: list_characters: %v", err)
		return nil, fmt.Errorf("failed to query characters")
	}
	total := len(chars)
	limit := clampMCPLimit(args.Limit)
	if len(chars) > limit {
		chars = chars[:limit]
	}

	ids := make([]int64, 0, len(chars))
	for _, ch := range chars {
		ids = append(ids, ch.ID)
	}
	refs, err := mcpCharacterCampaignRefs(ctx, ids)
	if err != nil {
		log.Printf("mcp: list_characters campaign refs: %v", err)
		return nil, fmt.Errorf("failed to query character campaigns")
	}
	items := make([]mcpCharacterSummary, 0, len(chars))
	for _, ch := range chars {
		items = append(items, mcpToCharacterSummary(ch, refs[ch.ID]))
	}
	return map[string]any{
		"characters":    items,
		"count":         len(items),
		"total_matched": total,
	}, nil
}

func (h *MCPHandler) findOwnedCharacter(ctx context.Context, userID int64, id int64, name string) (*ent.Character, error) {
	name = strings.TrimSpace(name)
	if id <= 0 && name == "" {
		return nil, fmt.Errorf("provide either id or name")
	}
	base := func() *ent.CharacterQuery {
		return db.Client.Character.Query().Where(character.UserID(userID))
	}
	if id > 0 {
		ch, err := base().Where(character.ID(id)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("character with id %d not found", id)
		}
		if err != nil {
			log.Printf("mcp: get_character: %v", err)
			return nil, fmt.Errorf("failed to query character")
		}
		return ch, nil
	}
	matches, err := base().Where(character.NameEqualFold(name)).Order(ent.Asc(character.FieldID)).Limit(2).All(ctx)
	if err != nil {
		log.Printf("mcp: get_character: %v", err)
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

func (h *MCPHandler) toolGetCharacter(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ch, err := h.findOwnedCharacter(ctx, userID, args.ID, args.Name)
	if err != nil {
		return nil, err
	}

	refs, err := mcpCharacterCampaignRefs(ctx, []int64{ch.ID})
	if err != nil {
		log.Printf("mcp: get_character campaigns: %v", err)
		return nil, fmt.Errorf("failed to query character campaigns")
	}

	inventory := make([]mcpInventoryItem, 0)
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT name, quantity, category, is_equipped FROM inventory WHERE character_id = ? ORDER BY name, id`, ch.ID); err != nil {
		log.Printf("mcp: get_character inventory: %v", err)
		return nil, fmt.Errorf("failed to query character inventory")
	} else {
		defer rows.Close()
		for rows.Next() {
			var item mcpInventoryItem
			var equipped int
			if err := rows.Scan(&item.Name, &item.Quantity, &item.Category, &equipped); err != nil {
				return nil, fmt.Errorf("failed to read character inventory")
			}
			item.Equipped = equipped == 1
			inventory = append(inventory, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("failed to read character inventory")
		}
	}

	spells := make([]mcpSpellSummary, 0)
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT name, level, school, prepared FROM spells WHERE character_id = ? ORDER BY level, name`, ch.ID); err != nil {
		log.Printf("mcp: get_character spells: %v", err)
		return nil, fmt.Errorf("failed to query character spells")
	} else {
		defer rows.Close()
		for rows.Next() {
			var sp mcpSpellSummary
			var prepared int
			if err := rows.Scan(&sp.Name, &sp.Level, &sp.School, &prepared); err != nil {
				return nil, fmt.Errorf("failed to read character spells")
			}
			sp.Prepared = prepared == 1
			spells = append(spells, sp)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("failed to read character spells")
		}
	}

	features := make([]mcpFeatureSummary, 0)
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT name, level_gained FROM character_features WHERE character_id = ? ORDER BY id`, ch.ID); err != nil {
		log.Printf("mcp: get_character features: %v", err)
		return nil, fmt.Errorf("failed to query character features")
	} else {
		defer rows.Close()
		for rows.Next() {
			var feat mcpFeatureSummary
			if err := rows.Scan(&feat.Name, &feat.LevelGained); err != nil {
				return nil, fmt.Errorf("failed to read character features")
			}
			features = append(features, feat)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("failed to read character features")
		}
	}

	classes := make([]mcpClassSummary, 0)
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT class, subclass, level FROM character_classes WHERE character_id = ? ORDER BY id`, ch.ID); err != nil {
		log.Printf("mcp: get_character classes: %v", err)
		return nil, fmt.Errorf("failed to query character classes")
	} else {
		defer rows.Close()
		for rows.Next() {
			var cl mcpClassSummary
			if err := rows.Scan(&cl.Class, &cl.Subclass, &cl.Level); err != nil {
				return nil, fmt.Errorf("failed to read character classes")
			}
			classes = append(classes, cl)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("failed to read character classes")
		}
	}

	return map[string]any{
		"character":          mcpToCharacterSummary(ch, refs[ch.ID]),
		"str":                ch.Str,
		"dex":                ch.Dex,
		"con":                ch.Con,
		"int":                ch.Int,
		"wis":                ch.Wis,
		"cha":                ch.Cha,
		"initiative":         ch.Initiative,
		"speed":              ch.Speed,
		"temp_hp":            ch.TempHp,
		"hit_dice":           ch.HitDice,
		"hit_dice_current":   ch.HitDiceCurrent,
		"proficiency_bonus":  ch.ProficiencyBonus,
		"inspiration":        ch.Inspiration,
		"passive_perception": ch.PassivePerception,
		"personality_traits": ch.PersonalityTraits,
		"ideals":             ch.Ideals,
		"bonds":              ch.Bonds,
		"flaws":              ch.Flaws,
		"appearance":         ch.Appearance,
		"backstory":          ch.Backstory,
		"inventory":          inventory,
		"inventory_count":    len(inventory),
		"spells":             spells,
		"spell_count":        len(spells),
		"features":           features,
		"feature_count":      len(features),
		"classes":            classes,
	}, nil
}

// ─── Campaigns ───

type mcpCampaignSummary struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	PartyName      string `json:"party_name,omitempty"`
	Description    string `json:"description,omitempty"`
	MyRole         string `json:"my_role"`
	MemberCount    int    `json:"member_count"`
	CharacterCount int    `json:"character_count"`
	CreatedAt      string `json:"created_at,omitempty"`
}

type mcpCampaignMember struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

type mcpCampaignCharacter struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Race      string `json:"race"`
	Class     string `json:"class"`
	Level     int    `json:"level"`
	HPMax     int    `json:"hp_max"`
	HPCurrent int    `json:"hp_current"`
}

func mcpCampaignMyRole(ctx context.Context, ca *ent.Campaign, userID int64) string {
	if ca.UserID == userID {
		return "dm"
	}
	var role string
	err := db.DB.QueryRowContext(ctx,
		`SELECT role FROM campaign_members WHERE campaign_id = ? AND user_id = ?`, ca.ID, userID).Scan(&role)
	if err != nil || role == "" {
		return "member"
	}
	return role
}

func mcpCampaignCounts(ctx context.Context, campaignID int64) (members int, characters int) {
	_ = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_members WHERE campaign_id = ?`, campaignID).Scan(&members)
	_ = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_characters WHERE campaign_id = ?`, campaignID).Scan(&characters)
	return members, characters
}

func (h *MCPHandler) ownedCampaignsQuery(userID int64) *ent.CampaignQuery {
	return db.Client.Campaign.Query().Where(campaign.Or(
		campaign.UserID(userID),
		campaign.HasMembersWith(campaignmember.UserID(userID)),
	))
}

func (h *MCPHandler) toolListCampaigns(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Q     string `json:"q"`
		Limit int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}

	q := h.ownedCampaignsQuery(userID).Order(ent.Asc(campaign.FieldName), ent.Asc(campaign.FieldID))
	if filter := strings.TrimSpace(args.Q); filter != "" {
		q = q.Where(campaign.Or(
			campaign.NameContainsFold(filter),
			campaign.PartyNameContainsFold(filter),
		))
	}
	camps, err := q.All(ctx)
	if err != nil {
		log.Printf("mcp: list_campaigns: %v", err)
		return nil, fmt.Errorf("failed to query campaigns")
	}
	total := len(camps)
	limit := clampMCPLimit(args.Limit)
	if len(camps) > limit {
		camps = camps[:limit]
	}
	items := make([]mcpCampaignSummary, 0, len(camps))
	for _, ca := range camps {
		members, characters := mcpCampaignCounts(ctx, ca.ID)
		items = append(items, mcpCampaignSummary{
			ID:             ca.ID,
			Name:           ca.Name,
			PartyName:      ca.PartyName,
			Description:    ca.Description,
			MyRole:         mcpCampaignMyRole(ctx, ca, userID),
			MemberCount:    members,
			CharacterCount: characters,
			CreatedAt:      ca.CreatedAt,
		})
	}
	return map[string]any{
		"campaigns":     items,
		"count":         len(items),
		"total_matched": total,
	}, nil
}

func (h *MCPHandler) findOwnedCampaign(ctx context.Context, userID int64, id int64, name string) (*ent.Campaign, error) {
	name = strings.TrimSpace(name)
	if id <= 0 && name == "" {
		return nil, fmt.Errorf("provide either id or name")
	}
	base := func() *ent.CampaignQuery {
		return h.ownedCampaignsQuery(userID)
	}
	if id > 0 {
		ca, err := base().Where(campaign.ID(id)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("campaign with id %d not found", id)
		}
		if err != nil {
			log.Printf("mcp: get_campaign: %v", err)
			return nil, fmt.Errorf("failed to query campaign")
		}
		return ca, nil
	}
	matches, err := base().Where(campaign.NameEqualFold(name)).Order(ent.Asc(campaign.FieldID)).Limit(2).All(ctx)
	if err != nil {
		log.Printf("mcp: get_campaign: %v", err)
		return nil, fmt.Errorf("failed to query campaign")
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("campaign %q not found", name)
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("campaign name %q is ambiguous; use id", name)
	}
	return matches[0], nil
}

func (h *MCPHandler) toolGetCampaign(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.ID, args.Name)
	if err != nil {
		return nil, err
	}

	members := make([]mcpCampaignMember, 0)
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT cm.user_id, COALESCE(u.username,''), COALESCE(u.display_name,''), COALESCE(cm.role,'')
		 FROM campaign_members cm
		 LEFT JOIN users u ON u.id = cm.user_id
		 WHERE cm.campaign_id = ?
		 ORDER BY cm.id`, ca.ID); err != nil {
		log.Printf("mcp: get_campaign members: %v", err)
		return nil, fmt.Errorf("failed to query campaign members")
	} else {
		defer rows.Close()
		for rows.Next() {
			var m mcpCampaignMember
			if err := rows.Scan(&m.UserID, &m.Username, &m.DisplayName, &m.Role); err != nil {
				return nil, fmt.Errorf("failed to read campaign members")
			}
			members = append(members, m)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("failed to read campaign members")
		}
	}

	characters := make([]mcpCampaignCharacter, 0)
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT ch.id, ch.name, ch.race, ch.class, ch.level, ch.hp_max, ch.hp_current
		 FROM campaign_characters cc
		 JOIN characters ch ON ch.id = cc.character_id
		 WHERE cc.campaign_id = ?
		 ORDER BY ch.name, ch.id`, ca.ID); err != nil {
		log.Printf("mcp: get_campaign characters: %v", err)
		return nil, fmt.Errorf("failed to query campaign characters")
	} else {
		defer rows.Close()
		for rows.Next() {
			var c mcpCampaignCharacter
			if err := rows.Scan(&c.ID, &c.Name, &c.Race, &c.Class, &c.Level, &c.HPMax, &c.HPCurrent); err != nil {
				return nil, fmt.Errorf("failed to read campaign characters")
			}
			characters = append(characters, c)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("failed to read campaign characters")
		}
	}

	return map[string]any{
		"campaign": mcpCampaignSummary{
			ID:             ca.ID,
			Name:           ca.Name,
			PartyName:      ca.PartyName,
			Description:    ca.Description,
			MyRole:         mcpCampaignMyRole(ctx, ca, userID),
			MemberCount:    len(members),
			CharacterCount: len(characters),
			CreatedAt:      ca.CreatedAt,
		},
		"members":         members,
		"member_count":    len(members),
		"characters":      characters,
		"character_count": len(characters),
	}, nil
}

// ─── One-shot adventures ───

type mcpOneShotAdventure struct {
	ID               int64  `json:"id"`
	UserID           int64  `json:"user_id"`
	CampaignID       int64  `json:"campaign_id,omitempty"`
	Title            string `json:"title"`
	Premise          string `json:"premise,omitempty"`
	Hook             string `json:"hook,omitempty"`
	Template         string `json:"template"`
	EstimatedMinutes int    `json:"estimated_minutes"`
	Difficulty       string `json:"difficulty"`
	Notes            string `json:"notes,omitempty"`
	IsMiniCampaign   bool   `json:"is_mini_campaign"`
	SortOrder        int    `json:"sort_order"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

func (h *MCPHandler) toolListOneShotAdventures(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64 `json:"campaign_id"`
		Limit      int   `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}

	query := `SELECT id, user_id, COALESCE(campaign_id,0), title, premise, hook, template,
	                 estimated_minutes, difficulty, notes, COALESCE(is_mini_campaign,0),
	                 COALESCE(sort_order,0), created_at, updated_at
	          FROM oneshot_adventures
	          WHERE user_id = ?`
	qargs := []any{userID}
	if args.CampaignID > 0 {
		query += " AND campaign_id = ?"
		qargs = append(qargs, args.CampaignID)
	}
	query += " ORDER BY sort_order ASC, updated_at DESC, id DESC LIMIT ?"
	qargs = append(qargs, clampMCPLimit(args.Limit))

	rows, err := db.DB.QueryContext(ctx, query, qargs...)
	if err != nil {
		log.Printf("mcp: list_oneshot_adventures: %v", err)
		return nil, fmt.Errorf("failed to query one-shot adventures")
	}
	defer rows.Close()

	items := make([]mcpOneShotAdventure, 0)
	for rows.Next() {
		var a mcpOneShotAdventure
		var mini int
		if err := rows.Scan(&a.ID, &a.UserID, &a.CampaignID, &a.Title, &a.Premise, &a.Hook, &a.Template,
			&a.EstimatedMinutes, &a.Difficulty, &a.Notes, &mini, &a.SortOrder, &a.CreatedAt, &a.UpdatedAt); err != nil {
			log.Printf("mcp: list_oneshot_adventures scan: %v", err)
			return nil, fmt.Errorf("failed to read one-shot adventures")
		}
		a.IsMiniCampaign = mini == 1
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read one-shot adventures")
	}
	return map[string]any{
		"adventures": items,
		"count":      len(items),
	}, nil
}

// ─── Encounters ───

type mcpEncounter struct {
	ID           int64  `json:"id"`
	CampaignID   int64  `json:"campaign_id,omitempty"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Environment  string `json:"environment,omitempty"`
	Difficulty   string `json:"difficulty"`
	XPBudget     int    `json:"xp_budget"`
	TotalXP      int    `json:"total_xp"`
	MonsterCount int    `json:"monster_count"`
	Notes        string `json:"notes,omitempty"`
	CreatedAt    string `json:"created_at"`
}

func (h *MCPHandler) toolListEncounters(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64 `json:"campaign_id"`
		Limit      int   `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}

	query := `SELECT e.id, COALESCE(e.campaign_id,0), e.name, e.description, e.environment,
	                 e.difficulty, e.xp_budget, e.total_xp, e.notes, e.created_at,
	                 (SELECT COUNT(*) FROM encounter_monsters m WHERE m.encounter_id = e.id)
	          FROM encounter_templates e
	          WHERE e.user_id = ?`
	qargs := []any{userID}
	if args.CampaignID > 0 {
		query += " AND e.campaign_id = ?"
		qargs = append(qargs, args.CampaignID)
	}
	query += " ORDER BY e.created_at DESC, e.id DESC LIMIT ?"
	qargs = append(qargs, clampMCPLimit(args.Limit))

	rows, err := db.DB.QueryContext(ctx, query, qargs...)
	if err != nil {
		log.Printf("mcp: list_encounters: %v", err)
		return nil, fmt.Errorf("failed to query encounters")
	}
	defer rows.Close()

	items := make([]mcpEncounter, 0)
	for rows.Next() {
		var e mcpEncounter
		if err := rows.Scan(&e.ID, &e.CampaignID, &e.Name, &e.Description, &e.Environment,
			&e.Difficulty, &e.XPBudget, &e.TotalXP, &e.Notes, &e.CreatedAt, &e.MonsterCount); err != nil {
			log.Printf("mcp: list_encounters scan: %v", err)
			return nil, fmt.Errorf("failed to read encounters")
		}
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read encounters")
	}
	return map[string]any{
		"encounters": items,
		"count":      len(items),
	}, nil
}

// ─── Combat tracker ───

type mcpCombatEntry struct {
	ID             int64  `json:"id"`
	CampaignID     int64  `json:"campaign_id,omitempty"`
	CharacterID    int64  `json:"character_id,omitempty"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	InitiativeRoll int    `json:"initiative_roll"`
	InitiativeMod  int    `json:"initiative_mod"`
	HPMax          int    `json:"hp_max"`
	HPCurrent      int    `json:"hp_current"`
	AC             int    `json:"ac"`
	IsActive       bool   `json:"is_active"`
	TurnOrder      int    `json:"turn_order"`
	ConditionIDs   string `json:"condition_ids"`
	Notes          string `json:"notes,omitempty"`
	CreatedAt      string `json:"created_at"`
}

func (h *MCPHandler) toolListCombatEncounters(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64 `json:"campaign_id"`
		ActiveOnly bool  `json:"active_only"`
		Limit      int   `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}

	// Combat entries belong to the user when they sit in a campaign the user
	// owns or plays in, or when they reference one of the user's characters.
	query := `SELECT ce.id, COALESCE(ce.campaign_id,0), COALESCE(ce.character_id,0),
	                 ce.name, ce.type, ce.initiative_roll, ce.initiative_mod,
	                 ce.hp_max, ce.hp_current, ce.ac, ce.is_active, ce.turn_order,
	                 ce.condition_ids, ce.notes, ce.created_at
	          FROM combat_entries ce
	          WHERE (
	              ce.campaign_id IN (
	                  SELECT c.id FROM campaigns c
	                  WHERE c.user_id = ?
	                     OR EXISTS (SELECT 1 FROM campaign_members cm WHERE cm.campaign_id = c.id AND cm.user_id = ?)
	              )
	              OR ce.character_id IN (SELECT ch.id FROM characters ch WHERE ch.user_id = ?)
	          )`
	qargs := []any{userID, userID, userID}
	if args.CampaignID > 0 {
		query += " AND ce.campaign_id = ?"
		qargs = append(qargs, args.CampaignID)
	}
	if args.ActiveOnly {
		query += " AND ce.is_active = 1"
	}
	query += " ORDER BY ce.initiative_roll DESC, ce.turn_order ASC, ce.id ASC LIMIT ?"
	qargs = append(qargs, clampMCPLimit(args.Limit))

	rows, err := db.DB.QueryContext(ctx, query, qargs...)
	if err != nil {
		log.Printf("mcp: list_combat_encounters: %v", err)
		return nil, fmt.Errorf("failed to query combat entries")
	}
	defer rows.Close()

	items := make([]mcpCombatEntry, 0)
	for rows.Next() {
		var e mcpCombatEntry
		var active int
		if err := rows.Scan(&e.ID, &e.CampaignID, &e.CharacterID, &e.Name, &e.Type,
			&e.InitiativeRoll, &e.InitiativeMod, &e.HPMax, &e.HPCurrent, &e.AC,
			&active, &e.TurnOrder, &e.ConditionIDs, &e.Notes, &e.CreatedAt); err != nil {
			log.Printf("mcp: list_combat_encounters scan: %v", err)
			return nil, fmt.Errorf("failed to read combat entries")
		}
		e.IsActive = active == 1
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read combat entries")
	}
	return map[string]any{
		"combat_entries": items,
		"count":          len(items),
	}, nil
}

// ─── Compendium ───

func (h *MCPHandler) toolSearchCompendium(ctx context.Context, rawArgs json.RawMessage) (any, error) {
	var args struct {
		Q           string `json:"q"`
		Type        string `json:"type"`
		Class       string `json:"class"`
		Level       string `json:"level"`
		School      string `json:"school"`
		Category    string `json:"category"`
		CR          string `json:"cr"`
		MonsterType string `json:"monster_type"`
		Limit       int    `json:"limit"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	query := strings.TrimSpace(args.Q)
	if query == "" {
		return nil, fmt.Errorf("q is required")
	}
	typeFilter := strings.ToLower(strings.TrimSpace(args.Type))
	switch typeFilter {
	case "", "spell", "equipment", "monster", "race", "class", "feat", "background":
	default:
		return nil, fmt.Errorf("type must be one of spell, equipment, monster, race, class, feat, background")
	}

	results, err := search.SearchCompendium(ctx, db.DB, search.CompendiumParams{
		Query:       query,
		TypeFilter:  typeFilter,
		Class:       strings.TrimSpace(args.Class),
		Level:       strings.TrimSpace(args.Level),
		School:      strings.TrimSpace(args.School),
		Category:    strings.TrimSpace(args.Category),
		CR:          strings.TrimSpace(args.CR),
		MonsterType: strings.TrimSpace(args.MonsterType),
		Limit:       clampMCPLimit(args.Limit),
	})
	if err != nil {
		log.Printf("mcp: search_compendium: %v", err)
		return nil, fmt.Errorf("failed to search compendium")
	}
	if results == nil {
		results = []search.CompendiumResult{}
	}
	return map[string]any{
		"query":   query,
		"type":    typeFilter,
		"results": results,
		"count":   len(results),
	}, nil
}
