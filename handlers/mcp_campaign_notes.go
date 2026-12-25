package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"villum/db"
	"villum/ent"
	"villum/ent/campaignnote"
	"villum/ent/campaignnpc"
	"villum/models"
	"villum/telegram"
)

// mcpCampaignNotesToolDefinitions returns the MCP tool definitions for
// campaign notes, wiki pages, campaign NPCs, knowledge and recaps.
func mcpCampaignNotesToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "list_campaign_notes",
			"description": "List shared campaign notes for campaigns the primary user owns or plays in, with title, content, visibility, status, linked type/id, created_by and timestamps. DM-only notes are hidden unless the user is the campaign's DM. Filter by campaign; without a campaign filter, lists across all owned/member campaigns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only notes in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_campaign_note",
			"description": "Create a shared note in a campaign the primary user owns or plays in. Returns the created note. visibility defaults to party; status defaults to open; DM-only notes require campaign DM access.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":       map[string]any{"type": "string", "description": "Note title (required)."},
				"content":     map[string]any{"type": "string", "description": "Note content."},
				"visibility":  map[string]any{"type": "string", "enum": []string{"party", "dm"}, "description": "Note visibility (default party)."},
				"status":      map[string]any{"type": "string", "enum": []string{"open", "resolved"}, "description": "Note status (default open)."},
				"linked_type": map[string]any{"type": "string", "description": "Optional loose entity type this note links to."},
				"linked_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Optional loose entity ID this note links to."},
			}, "title"),
		},
		{
			"name":        "list_wiki_pages",
			"description": "List campaign wiki pages for campaigns the primary user owns or plays in, with title, content, visibility, tags, sort order, parent and timestamps. Filter by campaign; without a campaign filter, lists across all owned/member campaigns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only wiki pages in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_wiki_page",
			"description": "Create a wiki page in a campaign the primary user owns or plays in. Returns the created page. visibility defaults to public; tags defaults to []; sort_order defaults to 0.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"parent_id":   map[string]any{"type": "integer", "minimum": 1, "description": "Optional parent wiki page ID in the same campaign."},
				"title":       map[string]any{"type": "string", "description": "Wiki page title (required)."},
				"content":     map[string]any{"type": "string", "description": "Wiki page content."},
				"visibility":  map[string]any{"type": "string", "enum": []string{"public", "dm-only"}, "description": "Wiki page visibility (default public)."},
				"tags":        map[string]any{"type": "string", "description": "JSON array of tags (default [])."},
				"sort_order":  map[string]any{"type": "integer", "description": "Sort order (default 0)."},
			}, "title"),
		},
		{
			"name":        "list_campaign_npcs",
			"description": "List NPCs linked to campaigns the primary user owns or plays in, with campaign link role, notes, NPC name, race, race colour and class. Filter by campaign; without a campaign filter, lists across all owned/member campaigns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only NPC links in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_campaign_npc",
			"description": "Add an NPC to a campaign the primary user owns or plays in: link an existing user NPC by npc_id, or create a new NPC and link it by name. Returns the created campaign NPC link with NPC details.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"npc_id":      map[string]any{"type": "integer", "minimum": 1, "description": "Existing NPC owned by the primary user to link (alternative to name)."},
				"name":        map[string]any{"type": "string", "description": "Name for a newly created NPC (required when npc_id is omitted)."},
				"race":        map[string]any{"type": "string", "description": "Race for a newly created NPC."},
				"class":       map[string]any{"type": "string", "description": "Class for a newly created NPC."},
				"description": map[string]any{"type": "string", "description": "Description for a newly created NPC."},
				"role":        map[string]any{"type": "string", "description": "Campaign-specific role (e.g. ally, enemy)."},
				"notes":       map[string]any{"type": "string", "description": "Campaign-specific notes."},
			}),
		},
		{
			"name":        "list_campaign_knowledge",
			"description": "List campaign knowledge entries for campaigns the primary user owns or plays in, with title, content, source, status, shared flag and status history. Non-DM users only see shared entries. Optionally filter by campaign and status.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only knowledge in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"status":      map[string]any{"type": "string", "enum": []string{"rumor", "confirmed", "revealed", "false"}, "description": "Only knowledge with this status."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_campaign_knowledge",
			"description": "Create a knowledge entry in a campaign the primary user owns or is the DM of. Returns the created entry. status defaults to rumor; shared defaults to false.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":       map[string]any{"type": "string", "description": "Knowledge title (required)."},
				"content":     map[string]any{"type": "string", "description": "Knowledge content."},
				"source":      map[string]any{"type": "string", "description": "Where the knowledge came from."},
				"status":      map[string]any{"type": "string", "enum": []string{"rumor", "confirmed", "revealed", "false"}, "description": "Knowledge status (default rumor)."},
				"shared":      map[string]any{"type": "boolean", "description": "Whether players can see this entry (default false)."},
			}, "title"),
		},
		{
			"name":        "list_campaign_recaps",
			"description": "List session recaps for campaigns the primary user owns or plays in, with title, content, session date range, word count and edited/sent flags. Filter by campaign; without a campaign filter, lists across all owned/member campaigns.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Only recaps in this campaign ID."},
				"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"limit":       mcpLimitSchema(),
			}),
		},
		{
			"name":        "create_campaign_recap",
			"description": "Create a session recap in a campaign the primary user owns or is the DM of. Returns the created recap. title defaults to Session Recap; word_count is computed from content.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":        map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
				"campaign":           map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
				"title":              map[string]any{"type": "string", "description": "Recap title (default Session Recap)."},
				"content":            map[string]any{"type": "string", "description": "Recap content."},
				"session_start_date": map[string]any{"type": "string", "description": "Session start date (e.g. YYYY-MM-DD)."},
				"session_end_date":   map[string]any{"type": "string", "description": "Session end date (e.g. YYYY-MM-DD)."},
				"media_upload_ids":   map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}, "description": "Uploaded media IDs to attach to the posted recap."},
			}),
		},
	}
}

// mcpCampaignNotesCallTool dispatches the campaign-notes lane's MCP tools.
func mcpCampaignNotesCallTool(ctx context.Context, h *MCPHandler, userID int64, name string, rawArgs json.RawMessage) (any, bool, error) {
	switch name {
	case "list_campaign_notes":
		v, err := h.mcnListCampaignNotes(ctx, userID, rawArgs)
		return v, true, err
	case "create_campaign_note":
		v, err := h.mcnCreateCampaignNote(ctx, userID, rawArgs)
		return v, true, err
	case "list_wiki_pages":
		v, err := h.mcnListWikiPages(ctx, userID, rawArgs)
		return v, true, err
	case "create_wiki_page":
		v, err := h.mcnCreateWikiPage(ctx, userID, rawArgs)
		return v, true, err
	case "list_campaign_npcs":
		v, err := h.mcnListCampaignNPCs(ctx, userID, rawArgs)
		return v, true, err
	case "create_campaign_npc":
		v, err := h.mcnCreateCampaignNPC(ctx, userID, rawArgs)
		return v, true, err
	case "list_campaign_knowledge":
		v, err := h.mcnListCampaignKnowledge(ctx, userID, rawArgs)
		return v, true, err
	case "create_campaign_knowledge":
		v, err := h.mcnCreateCampaignKnowledge(ctx, userID, rawArgs)
		return v, true, err
	case "list_campaign_recaps":
		v, err := h.mcnListCampaignRecaps(ctx, userID, rawArgs)
		return v, true, err
	case "create_campaign_recap":
		v, err := h.mcnCreateCampaignRecap(ctx, userID, rawArgs)
		return v, true, err
	}
	return nil, false, nil
}

// mcnIsCampaignDM reports whether userID is a DM of the campaign (site admin,
// campaign owner, or a member with role dm).
func mcnIsCampaignDM(ctx context.Context, userID, campaignID int64) bool {
	ok, err := isCampaignDMForUser(ctx, userID, campaignID)
	return err == nil && ok
}

func mcnRequireCampaignArg(campaignID int64, campaign string) error {
	if campaignID <= 0 && strings.TrimSpace(campaign) == "" {
		return fmt.Errorf("provide either campaign_id or campaign")
	}
	return nil
}

func mcnPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

// ─── Campaign notes ──────────────────────────────────────────────────────

func (h *MCPHandler) mcnListCampaignNotes(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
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
		return map[string]any{"notes": []CampaignNoteResponse{}, "count": 0}, nil
	}
	dmByCampaign := make(map[int64]bool, len(ids))
	for _, id := range ids {
		dmByCampaign[id] = mcnIsCampaignDM(ctx, userID, id)
	}
	rows, err := db.Client.CampaignNote.Query().
		Where(campaignnote.CampaignIDIn(ids...)).
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_campaign_notes: %v", err)
		return nil, fmt.Errorf("failed to query campaign notes")
	}
	items := make([]CampaignNoteResponse, 0, len(rows))
	for _, n := range rows {
		if n.Visibility == "dm" && !dmByCampaign[n.CampaignID] {
			continue
		}
		items = append(items, campaignNoteResponse(n))
	}
	multi := len(ids) > 1
	sort.SliceStable(items, func(i, j int) bool {
		if multi && items[i].CampaignID != items[j].CampaignID {
			return items[i].CampaignID < items[j].CampaignID
		}
		ri, rj := 0, 0
		if items[i].Status == "resolved" {
			ri = 1
		}
		if items[j].Status == "resolved" {
			rj = 1
		}
		if ri != rj {
			return ri < rj
		}
		if items[i].UpdatedAt != items[j].UpdatedAt {
			return items[i].UpdatedAt > items[j].UpdatedAt
		}
		return items[i].ID > items[j].ID
	})
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"notes": items, "count": len(items)}, nil
}

func (h *MCPHandler) mcnCreateCampaignNote(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Title      string `json:"title"`
		Content    string `json:"content"`
		Visibility string `json:"visibility"`
		Status     string `json:"status"`
		LinkedType string `json:"linked_type"`
		LinkedID   *int64 `json:"linked_id"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if err := mcnRequireCampaignArg(args.CampaignID, args.Campaign); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	visibility := strings.TrimSpace(args.Visibility)
	if visibility == "" {
		visibility = "party"
	}
	if !validCampaignNoteVisibility(visibility) {
		return nil, fmt.Errorf("visibility must be party or dm")
	}
	if visibility == "dm" && !mcnIsCampaignDM(ctx, userID, ca.ID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can create DM-only notes")
	}
	status := strings.TrimSpace(args.Status)
	if status == "" {
		status = "open"
	}
	if !validCampaignNoteStatus(status) {
		return nil, fmt.Errorf("status must be open or resolved")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	create := db.Client.CampaignNote.Create().
		SetCampaignID(ca.ID).
		SetTitle(title).
		SetContent(args.Content).
		SetVisibility(visibility).
		SetStatus(status).
		SetLinkedType(args.LinkedType).
		SetCreatedBy(userID).
		SetCreatedAt(now).
		SetUpdatedAt(now)
	if args.LinkedID != nil {
		if *args.LinkedID <= 0 {
			return nil, fmt.Errorf("linked_id must be a positive integer")
		}
		create.SetLinkedID(*args.LinkedID)
	}
	n, err := create.Save(ctx)
	if err != nil {
		log.Printf("mcp: create_campaign_note: %v", err)
		return nil, fmt.Errorf("failed to create campaign note")
	}
	return campaignNoteResponse(n), nil
}

// ─── Wiki pages ──────────────────────────────────────────────────────────

func mcnScanWikiPage(scanner interface{ Scan(dest ...any) error }) (WikiPage, error) {
	var p WikiPage
	err := scanner.Scan(&p.ID, &p.CampaignID, &p.UserID, &p.ParentID, &p.Title, &p.Content, &p.Visibility, &p.Tags, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func mcnValidWikiVisibility(s string) bool {
	return s == "public" || s == "dm-only"
}

func (h *MCPHandler) mcnListWikiPages(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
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
		return map[string]any{"pages": []WikiPage{}, "count": 0}, nil
	}
	limit := clampMCPLimit(args.Limit)
	sqlArgs := make([]any, 0, len(ids)+1)
	for _, id := range ids {
		sqlArgs = append(sqlArgs, id)
	}
	sqlArgs = append(sqlArgs, limit)
	query := `SELECT id,campaign_id,user_id,parent_id,title,content,visibility,tags,sort_order,created_at,updated_at FROM campaign_wiki_pages WHERE campaign_id IN (` + mcnPlaceholders(len(ids)) + `) ORDER BY campaign_id, sort_order, title LIMIT ?`
	rows, err := db.DB.QueryContext(ctx, query, sqlArgs...)
	if err != nil {
		log.Printf("mcp: list_wiki_pages: %v", err)
		return nil, fmt.Errorf("failed to query wiki pages")
	}
	defer rows.Close()
	all, err := mcnReadWikiPages(rows)
	if err != nil {
		log.Printf("mcp: list_wiki_pages: %v", err)
		return nil, fmt.Errorf("failed to query wiki pages")
	}
	dmByCampaign := make(map[int64]bool, len(ids))
	for _, id := range ids {
		dmByCampaign[id] = mcnIsCampaignDM(ctx, userID, id)
	}
	items := make([]WikiPage, 0, len(all))
	for _, p := range all {
		if p.Visibility == "dm-only" && !dmByCampaign[p.CampaignID] {
			continue
		}
		items = append(items, p)
	}
	return map[string]any{"pages": items, "count": len(items)}, nil
}

func mcnReadWikiPages(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]WikiPage, error) {
	items := []WikiPage{}
	for rows.Next() {
		p, err := mcnScanWikiPage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (h *MCPHandler) mcnCreateWikiPage(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		ParentID   int64  `json:"parent_id"`
		Title      string `json:"title"`
		Content    string `json:"content"`
		Visibility string `json:"visibility"`
		Tags       string `json:"tags"`
		SortOrder  int    `json:"sort_order"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if err := mcnRequireCampaignArg(args.CampaignID, args.Campaign); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	visibility := strings.TrimSpace(args.Visibility)
	if visibility == "" {
		visibility = "public"
	}
	if !mcnValidWikiVisibility(visibility) {
		return nil, fmt.Errorf("visibility must be public or dm-only")
	}
	if visibility == "dm-only" && !mcnIsCampaignDM(ctx, userID, ca.ID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can create DM-only wiki pages")
	}
	tags := strings.TrimSpace(args.Tags)
	if tags == "" {
		tags = "[]"
	}
	if !json.Valid([]byte(tags)) {
		return nil, fmt.Errorf("tags must be valid JSON")
	}
	var parentID any
	if args.ParentID > 0 {
		var parentCampaignID int64
		err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_wiki_pages WHERE id=?`, args.ParentID).Scan(&parentCampaignID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("parent page not found")
			}
			log.Printf("mcp: create_wiki_page parent: %v", err)
			return nil, fmt.Errorf("failed to query parent page")
		}
		if parentCampaignID != ca.ID {
			return nil, fmt.Errorf("parent page not found")
		}
		parentID = args.ParentID
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO campaign_wiki_pages(campaign_id,user_id,parent_id,title,content,visibility,tags,sort_order) VALUES(?,?,?,?,?,?,?,?)`,
		ca.ID, userID, parentID, title, args.Content, visibility, tags, args.SortOrder)
	if err != nil {
		log.Printf("mcp: create_wiki_page: %v", err)
		return nil, fmt.Errorf("failed to create wiki page")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_wiki_page: %v", err)
		return nil, fmt.Errorf("failed to create wiki page")
	}
	p, err := mcnScanWikiPage(db.DB.QueryRowContext(ctx,
		`SELECT id,campaign_id,user_id,parent_id,title,content,visibility,tags,sort_order,created_at,updated_at FROM campaign_wiki_pages WHERE id=?`, id))
	if err != nil {
		log.Printf("mcp: create_wiki_page: %v", err)
		return nil, fmt.Errorf("failed to load created wiki page")
	}
	return p, nil
}

// ─── Campaign NPCs ───────────────────────────────────────────────────────

func mcnCampaignNPCResponse(link *ent.CampaignNPC, npc *ent.NPC) models.CampaignNPC {
	out := models.CampaignNPC{
		ID:         link.ID,
		CampaignID: link.CampaignID,
		NPCID:      link.NpcID,
		Role:       link.Role,
		Notes:      link.Notes,
		CreatedAt:  link.CreatedAt,
	}
	if npc != nil {
		out.NPCName = npc.Name
		out.NPCRace = npc.Race
		out.NPCClass = npc.Class
		out.NPCRaceColor = GetRaceColorMap()[out.NPCRace]
	}
	return out
}

func (h *MCPHandler) mcnListCampaignNPCs(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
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
		return map[string]any{"npcs": []models.CampaignNPC{}, "count": 0}, nil
	}
	rows, err := db.Client.CampaignNPC.Query().
		Where(campaignnpc.CampaignIDIn(ids...)).
		WithNpc().
		All(ctx)
	if err != nil {
		log.Printf("mcp: list_campaign_npcs: %v", err)
		return nil, fmt.Errorf("failed to query campaign npcs")
	}
	items := make([]models.CampaignNPC, 0, len(rows))
	for _, link := range rows {
		items = append(items, mcnCampaignNPCResponse(link, link.Edges.Npc))
	}
	multi := len(ids) > 1
	sort.SliceStable(items, func(i, j int) bool {
		if multi && items[i].CampaignID != items[j].CampaignID {
			return items[i].CampaignID < items[j].CampaignID
		}
		if items[i].NPCName != items[j].NPCName {
			return items[i].NPCName < items[j].NPCName
		}
		return items[i].ID < items[j].ID
	})
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"npcs": items, "count": len(items)}, nil
}

func mcnNPCAlreadyLinkedErr(err error) bool {
	if err == nil {
		return false
	}
	return ent.IsConstraintError(err) || strings.Contains(strings.ToUpper(err.Error()), "UNIQUE")
}

func (h *MCPHandler) mcnCreateCampaignNPC(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID  int64  `json:"campaign_id"`
		Campaign    string `json:"campaign"`
		NPCID       int64  `json:"npc_id"`
		Name        string `json:"name"`
		Race        string `json:"race"`
		Class       string `json:"class"`
		Description string `json:"description"`
		Role        string `json:"role"`
		Notes       string `json:"notes"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	if err := mcnRequireCampaignArg(args.CampaignID, args.Campaign); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if !mcnIsCampaignDM(ctx, userID, ca.ID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can add NPCs to a campaign")
	}

	if args.NPCID > 0 {
		npcRow, err := db.Client.NPC.Get(ctx, args.NPCID)
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("npc not found")
		}
		if err != nil {
			log.Printf("mcp: create_campaign_npc: %v", err)
			return nil, fmt.Errorf("failed to query npc")
		}
		if npcRow.UserID != userID {
			return nil, fmt.Errorf("npc not found")
		}
		link, err := db.Client.CampaignNPC.Create().
			SetCampaignID(ca.ID).
			SetNpcID(npcRow.ID).
			SetRole(args.Role).
			SetNotes(args.Notes).
			Save(ctx)
		if err != nil {
			if mcnNPCAlreadyLinkedErr(err) {
				return nil, fmt.Errorf("NPC is already linked to this campaign")
			}
			log.Printf("mcp: create_campaign_npc: %v", err)
			return nil, fmt.Errorf("failed to link npc to campaign")
		}
		return mcnCampaignNPCResponse(link, npcRow), nil
	}

	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	tx, err := db.Client.Tx(ctx)
	if err != nil {
		log.Printf("mcp: create_campaign_npc: %v", err)
		return nil, fmt.Errorf("failed to create campaign npc")
	}
	createdNPC, err := tx.NPC.Create().
		SetUserID(userID).
		SetName(name).
		SetRace(args.Race).
		SetClass(args.Class).
		SetDescription(args.Description).
		SetNotes("").
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		log.Printf("mcp: create_campaign_npc npc: %v", err)
		return nil, fmt.Errorf("failed to create npc")
	}
	link, err := tx.CampaignNPC.Create().
		SetCampaignID(ca.ID).
		SetNpcID(createdNPC.ID).
		SetRole(args.Role).
		SetNotes(args.Notes).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		if mcnNPCAlreadyLinkedErr(err) {
			return nil, fmt.Errorf("NPC is already linked to this campaign")
		}
		log.Printf("mcp: create_campaign_npc link: %v", err)
		return nil, fmt.Errorf("failed to link npc to campaign")
	}
	if err := tx.Commit(); err != nil {
		log.Printf("mcp: create_campaign_npc commit: %v", err)
		return nil, fmt.Errorf("failed to create campaign npc")
	}
	return mcnCampaignNPCResponse(link, createdNPC), nil
}

// ─── Campaign knowledge ──────────────────────────────────────────────────

func (h *MCPHandler) mcnListCampaignKnowledge(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Status     string `json:"status"`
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
		return map[string]any{"knowledge": []Knowledge{}, "count": 0}, nil
	}
	dmByCampaign := make(map[int64]bool, len(ids))
	sqlArgs := make([]any, 0, len(ids)+1)
	for _, id := range ids {
		dmByCampaign[id] = mcnIsCampaignDM(ctx, userID, id)
		sqlArgs = append(sqlArgs, id)
	}
	query := `SELECT id,campaign_id,title,content,source,status,shared,status_history,created_at,updated_at FROM campaign_knowledge WHERE campaign_id IN (` + mcnPlaceholders(len(ids)) + `)`
	if status := strings.TrimSpace(args.Status); status != "" {
		query += ` AND status=?`
		sqlArgs = append(sqlArgs, status)
	}
	query += ` ORDER BY created_at DESC, id DESC`
	rows, err := db.DB.QueryContext(ctx, query, sqlArgs...)
	if err != nil {
		log.Printf("mcp: list_campaign_knowledge: %v", err)
		return nil, fmt.Errorf("failed to query campaign knowledge")
	}
	defer rows.Close()
	items := []Knowledge{}
	for rows.Next() {
		var k Knowledge
		var shared int
		if err := rows.Scan(&k.ID, &k.CampaignID, &k.Title, &k.Content, &k.Source, &k.Status, &shared, &k.StatusHistory, &k.CreatedAt, &k.UpdatedAt); err != nil {
			log.Printf("mcp: list_campaign_knowledge: %v", err)
			return nil, fmt.Errorf("failed to query campaign knowledge")
		}
		k.Shared = shared != 0
		if !k.Shared && !dmByCampaign[k.CampaignID] {
			continue
		}
		items = append(items, k)
	}
	if err := rows.Err(); err != nil {
		log.Printf("mcp: list_campaign_knowledge: %v", err)
		return nil, fmt.Errorf("failed to query campaign knowledge")
	}
	limit := clampMCPLimit(args.Limit)
	if len(items) > limit {
		items = items[:limit]
	}
	return map[string]any{"knowledge": items, "count": len(items)}, nil
}

func (h *MCPHandler) mcnCreateCampaignKnowledge(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID int64  `json:"campaign_id"`
		Campaign   string `json:"campaign"`
		Title      string `json:"title"`
		Content    string `json:"content"`
		Source     string `json:"source"`
		Status     string `json:"status"`
		Shared     *bool  `json:"shared"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(args.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if err := mcnRequireCampaignArg(args.CampaignID, args.Campaign); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if !mcnIsCampaignDM(ctx, userID, ca.ID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can create knowledge entries")
	}
	status := strings.TrimSpace(args.Status)
	if status == "" {
		status = "rumor"
	}
	if !validStatuses[status] {
		return nil, fmt.Errorf("status must be rumor, confirmed, revealed, or false")
	}
	shared := 0
	if args.Shared != nil && *args.Shared {
		shared = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	hist, err := json.Marshal([]map[string]string{{"status": status, "at": now}})
	if err != nil {
		return nil, fmt.Errorf("failed to encode status_history")
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO campaign_knowledge(campaign_id,title,content,source,status,shared,status_history,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		ca.ID, title, args.Content, args.Source, status, shared, string(hist), now, now)
	if err != nil {
		log.Printf("mcp: create_campaign_knowledge: %v", err)
		return nil, fmt.Errorf("failed to create campaign knowledge")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_campaign_knowledge: %v", err)
		return nil, fmt.Errorf("failed to create campaign knowledge")
	}
	k, err := knowledgeRowToStruct(id)
	if err != nil {
		log.Printf("mcp: create_campaign_knowledge: %v", err)
		return nil, fmt.Errorf("failed to load created campaign knowledge")
	}
	return k, nil
}

// ─── Campaign recaps ─────────────────────────────────────────────────────

func mcnScanCampaignRecap(scanner interface{ Scan(dest ...any) error }) (CampaignRecap, error) {
	var r CampaignRecap
	err := scanner.Scan(&r.ID, &r.CampaignID, &r.Title, &r.Content, &r.SessionStartDate, &r.SessionEndDate, &r.WordCount, &r.IsEdited, &r.IsSent)
	return r, err
}

func (h *MCPHandler) mcnListCampaignRecaps(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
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
		return map[string]any{"recaps": []CampaignRecap{}, "count": 0}, nil
	}
	limit := clampMCPLimit(args.Limit)
	sqlArgs := make([]any, 0, len(ids)+1)
	for _, id := range ids {
		sqlArgs = append(sqlArgs, id)
	}
	sqlArgs = append(sqlArgs, limit)
	query := `SELECT id,campaign_id,title,content,session_start_date,session_end_date,word_count,is_edited,is_sent FROM campaign_recaps WHERE campaign_id IN (` + mcnPlaceholders(len(ids)) + `) ORDER BY created_at DESC, id DESC LIMIT ?`
	rows, err := db.DB.QueryContext(ctx, query, sqlArgs...)
	if err != nil {
		log.Printf("mcp: list_campaign_recaps: %v", err)
		return nil, fmt.Errorf("failed to query campaign recaps")
	}
	defer rows.Close()
	items := []CampaignRecap{}
	for rows.Next() {
		r, err := mcnScanCampaignRecap(rows)
		if err != nil {
			log.Printf("mcp: list_campaign_recaps: %v", err)
			return nil, fmt.Errorf("failed to query campaign recaps")
		}
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		log.Printf("mcp: list_campaign_recaps: %v", err)
		return nil, fmt.Errorf("failed to query campaign recaps")
	}
	return map[string]any{"recaps": items, "count": len(items)}, nil
}

func (h *MCPHandler) mcnCreateCampaignRecap(ctx context.Context, userID int64, rawArgs json.RawMessage) (any, error) {
	var args struct {
		CampaignID       int64   `json:"campaign_id"`
		Campaign         string  `json:"campaign"`
		Title            string  `json:"title"`
		Content          string  `json:"content"`
		SessionStartDate *string `json:"session_start_date"`
		SessionEndDate   *string `json:"session_end_date"`
		MediaUploadIDs   []int64 `json:"media_upload_ids"`
	}
	if err := decodeMCPArgs(rawArgs, &args); err != nil {
		return nil, err
	}
	if err := mcnRequireCampaignArg(args.CampaignID, args.Campaign); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, args.CampaignID, args.Campaign)
	if err != nil {
		return nil, err
	}
	if !mcnIsCampaignDM(ctx, userID, ca.ID) {
		return nil, fmt.Errorf("forbidden: only the campaign DM can create recaps")
	}
	if err := mcpValidateUploadIDs(ctx, userID, args.MediaUploadIDs); err != nil {
		return nil, err
	}
	title := args.Title
	if title == "" {
		title = "Session Recap"
	}
	wordCount := len(strings.Fields(args.Content))
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO campaign_recaps(campaign_id,title,content,session_start_date,session_end_date,word_count) VALUES(?,?,?,?,?,?)`,
		ca.ID, title, args.Content, args.SessionStartDate, args.SessionEndDate, wordCount)
	if err != nil {
		log.Printf("mcp: create_campaign_recap: %v", err)
		return nil, fmt.Errorf("failed to create campaign recap")
	}
	id, err := res.LastInsertId()
	if err != nil {
		log.Printf("mcp: create_campaign_recap: %v", err)
		return nil, fmt.Errorf("failed to create campaign recap")
	}
	r, err := mcnScanCampaignRecap(db.DB.QueryRowContext(ctx,
		`SELECT id,campaign_id,title,content,session_start_date,session_end_date,word_count,is_edited,is_sent FROM campaign_recaps WHERE id=?`, id))
	if err != nil {
		log.Printf("mcp: create_campaign_recap: %v", err)
		return nil, fmt.Errorf("failed to load created campaign recap")
	}
	NotifyCampaignRecapPublished(ca.ID, id, title)
	if len(args.MediaUploadIDs) > 0 {
		telegram.DeliverRecapWithMedia(id, "manual", args.MediaUploadIDs)
	} else {
		telegram.DeliverRecap(id, "manual")
	}
	return r, nil
}
