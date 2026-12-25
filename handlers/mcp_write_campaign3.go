package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"villum/db"
	"villum/ent/campaignlocationstate"
	"villum/ent/campaignnpc"
	"villum/telegram"
)

func cmUpdateCampaignQuest(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_quests WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("campaign quest %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query campaign quest")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "description", "status", "notes", "objectives", "rewards", "due_date", "linked_npc_ids", "linked_location_ids"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "name"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("name cannot be empty")
		}
		sets, vals = append(sets, "name = ?"), append(vals, strings.TrimSpace(v))
	}
	for _, pair := range [][2]string{{"description", "description"}, {"notes", "notes"}, {"rewards", "rewards"}} {
		if v, ok, err := mcpObjStr(obj, pair[0]); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, pair[1]+" = ?"), append(vals, v)
		}
	}
	if v, ok, err := mcpObjStr(obj, "status"); err != nil {
		return nil, err
	} else if ok {
		v = strings.TrimSpace(v)
		if !validCampaignQuestStatus(v) {
			return nil, fmt.Errorf("status must be open, in_progress, done, or failed")
		}
		sets, vals = append(sets, "status = ?"), append(vals, v)
	}
	if rawV, ok := obj["objectives"]; ok {
		rawStr := strings.TrimSpace(string(rawV))
		if strings.HasPrefix(rawStr, "\"") {
			var s string
			if err := json.Unmarshal(rawV, &s); err != nil {
				return nil, fmt.Errorf("objectives must be a JSON array")
			}
			rawStr = s
		}
		norm, err := normalizeCampaignQuestObjectives(rawStr)
		if err != nil {
			return nil, err
		}
		sets, vals = append(sets, "objectives = ?"), append(vals, norm)
	}
	if v, ok, err := mcpObjStr(obj, "due_date"); err != nil {
		return nil, err
	} else if ok {
		norm, err := normalizeCampaignQuestDueDate(v)
		if err != nil {
			return nil, err
		}
		sets, vals = append(sets, "due_date = ?"), append(vals, norm)
	}
	if rawV, ok := obj["linked_npc_ids"]; ok {
		var ids []int64
		if err := json.Unmarshal(rawV, &ids); err != nil {
			return nil, fmt.Errorf("linked_npc_ids must be an array of positive integers")
		}
		if err := mcpValidateOwnedIDs(ctx, "npcs", userID, ids, "linked_npc_ids"); err != nil {
			return nil, err
		}
		data, _ := json.Marshal(ids)
		norm, err := normalizeCampaignQuestLinkedIDs(string(data), "linked_npc_ids")
		if err != nil {
			return nil, err
		}
		sets, vals = append(sets, "linked_npc_ids = ?"), append(vals, norm)
	}
	if rawV, ok := obj["linked_location_ids"]; ok {
		var ids []int64
		if err := json.Unmarshal(rawV, &ids); err != nil {
			return nil, fmt.Errorf("linked_location_ids must be an array of positive integers")
		}
		if err := mcpValidateOwnedIDs(ctx, "locations", userID, ids, "linked_location_ids"); err != nil {
			return nil, err
		}
		data, _ := json.Marshal(ids)
		norm, err := normalizeCampaignQuestLinkedIDs(string(data), "linked_location_ids")
		if err != nil {
			return nil, err
		}
		sets, vals = append(sets, "linked_location_ids = ?"), append(vals, norm)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	now := mcpNow()
	sets, vals = append(sets, "updated_at = ?"), append(vals, now, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_quests SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update campaign quest")
	}
	q, err := db.DB.QueryContext(ctx, `SELECT id, campaign_id, name, description, status, notes, objectives, rewards, due_date, linked_npc_ids, linked_location_ids, created_at, updated_at FROM campaign_quests WHERE id = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("failed to load campaign quest")
	}
	defer q.Close()
	if q.Next() {
		var out mcpCampaignQuest
		var objectives, linkedNPC, linkedLoc string
		if err := q.Scan(&out.ID, &out.CampaignID, &out.Name, &out.Description, &out.Status, &out.Notes, &objectives, &out.Rewards, &out.DueDate, &linkedNPC, &linkedLoc, &out.CreatedAt, &out.UpdatedAt); err == nil {
			out.Objectives = mcpDecodeQuestObjectives(objectives)
			out.LinkedNPCIDs = mcpDecodeLinkedIDs(linkedNPC)
			out.LinkedLocationIDs = mcpDecodeLinkedIDs(linkedLoc)
			return out, nil
		}
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func cmDeleteCampaignQuest(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_quests WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("campaign quest %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query campaign quest")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_quests WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete campaign quest")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmUpdateCampaignLocation(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID, locationID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, location_id FROM campaign_locations WHERE id = ?`, id).Scan(&campaignID, &locationID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("campaign location %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query campaign location")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "relationship", "notes", "visited_at", "location_id"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "relationship"); err != nil {
		return nil, err
	} else if ok {
		v = strings.TrimSpace(v)
		if !validCampaignLocationRelationship(v) {
			return nil, fmt.Errorf("relationship must be current, visited, plan, quest, or other")
		}
		if v == "current" {
			if err := mcpDemoteOtherCurrentLocations(ctx, campaignID, id); err != nil {
				return nil, fmt.Errorf("failed to update campaign locations")
			}
		}
		sets, vals = append(sets, "relationship = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "notes"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "notes = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "visited_at"); err != nil {
		return nil, err
	} else if ok {
		if v == "" {
			sets, vals = append(sets, "visited_at = NULL"), nil
		} else {
			if _, err := parseMCPTime(v); err != nil {
				return nil, fmt.Errorf("visited_at must be a timestamp (YYYY-MM-DD or RFC3339)")
			}
			sets, vals = append(sets, "visited_at = ?"), append(vals, v)
		}
	}
	if newLoc, ok, err := mcpObjInt(obj, "location_id", false); err != nil {
		return nil, err
	} else if ok {
		if newLoc <= 0 {
			return nil, fmt.Errorf("location_id must be positive")
		}
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations WHERE id = ? AND user_id = ?`, newLoc, userID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("location %d not found", newLoc)
		}
		var dup int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_locations WHERE campaign_id = ? AND location_id = ? AND id != ?`, campaignID, newLoc, id).Scan(&dup); err != nil || dup > 0 {
			return nil, fmt.Errorf("location %d is already linked to this campaign", newLoc)
		}
		sets, vals = append(sets, "location_id = ?"), append(vals, newLoc)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	now := mcpNow()
	sets, vals = append(sets, "updated_at = ?"), append(vals, now, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_locations SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update campaign location")
	}
	row, err := db.Client.CampaignLocationState.Query().Where(campaignlocationstate.ID(id)).WithLocation().Only(ctx)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return mcpLocationFromState(row, ""), nil
}

func cmDeleteCampaignLocation(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_locations WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("campaign location %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query campaign location")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_locations WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete campaign location")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmUpdateWikiPage(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	var visibility string
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, visibility FROM campaign_wiki_pages WHERE id = ?`, id).Scan(&campaignID, &visibility); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("wiki page %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query wiki page")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	dm, err := isCampaignDMForUser(ctx, userID, campaignID)
	if err != nil {
		return nil, fmt.Errorf("failed to check DM access")
	}
	if visibility == "dm-only" && !dm {
		return nil, fmt.Errorf("wiki page %d not found", id)
	}
	if err := mcpCheckOnlyKeys(obj, "id", "parent_id", "title", "content", "visibility", "tags", "sort_order"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "title"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		sets, vals = append(sets, "title = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "content"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "content = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "visibility"); err != nil {
		return nil, err
	} else if ok {
		if !mcnValidWikiVisibility(v) {
			return nil, fmt.Errorf("visibility must be public or dm-only")
		}
		if v == "dm-only" && !dm {
			return nil, fmt.Errorf("forbidden: only the campaign DM can create DM-only wiki pages")
		}
		sets, vals = append(sets, "visibility = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "tags"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			v = "[]"
		}
		if !json.Valid([]byte(v)) {
			return nil, fmt.Errorf("tags must be valid JSON")
		}
		sets, vals = append(sets, "tags = ?"), append(vals, v)
	}
	if pid, ok, err := mcpObjInt(obj, "parent_id", false); err != nil {
		return nil, err
	} else if ok {
		if pid <= 0 {
			return nil, fmt.Errorf("parent_id must be positive")
		}
		var parentCampaign int64
		if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_wiki_pages WHERE id = ?`, pid).Scan(&parentCampaign); err != nil || parentCampaign != campaignID {
			return nil, fmt.Errorf("parent page not found")
		}
		sets, vals = append(sets, "parent_id = ?"), append(vals, pid)
	}
	if rawV, ok := obj["sort_order"]; ok {
		var so int
		if err := json.Unmarshal(rawV, &so); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
		sets, vals = append(sets, "sort_order = ?"), append(vals, so)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_wiki_pages SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update wiki page")
	}
	p, err := mcnScanWikiPage(db.DB.QueryRowContext(ctx,
		`SELECT id,campaign_id,user_id,parent_id,title,content,visibility,tags,sort_order,created_at,updated_at FROM campaign_wiki_pages WHERE id=?`, id))
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return p, nil
}

func cmDeleteWikiPage(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	var visibility string
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, visibility FROM campaign_wiki_pages WHERE id = ?`, id).Scan(&campaignID, &visibility); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("wiki page %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query wiki page")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if visibility == "dm-only" {
		dm, err := isCampaignDMForUser(ctx, userID, campaignID)
		if err != nil || !dm {
			return nil, fmt.Errorf("forbidden: only the campaign DM can delete DM-only wiki pages")
		}
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_wiki_pages WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete wiki page")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmUpdateCampaignNPC(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_npcs WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("campaign NPC %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query campaign NPC")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "npc_id", "role", "notes"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "role"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "role = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "notes"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "notes = ?"), append(vals, v)
	}
	if npcID, ok, err := mcpObjInt(obj, "npc_id", false); err != nil {
		return nil, err
	} else if ok {
		if npcID <= 0 {
			return nil, fmt.Errorf("npc_id must be positive")
		}
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM npcs WHERE id = ? AND user_id = ?`, npcID, userID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("npc %d not found", npcID)
		}
		var dup int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_npcs WHERE campaign_id = ? AND npc_id = ? AND id != ?`, campaignID, npcID, id).Scan(&dup); err != nil || dup > 0 {
			return nil, fmt.Errorf("NPC is already linked to this campaign")
		}
		sets, vals = append(sets, "npc_id = ?"), append(vals, npcID)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_npcs SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update campaign NPC")
	}
	link, err := db.Client.CampaignNPC.Query().Where(campaignnpc.ID(id)).WithNpc().Only(ctx)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return mcnCampaignNPCResponse(link, link.Edges.Npc), nil
}

func cmDeleteCampaignNPC(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_npcs WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("campaign NPC %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query campaign NPC")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_npcs WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to unlink campaign NPC")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmUpdateCampaignKnowledge(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	var oldStatus, oldHist string
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, status, status_history FROM campaign_knowledge WHERE id = ?`, id).Scan(&campaignID, &oldStatus, &oldHist); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("knowledge %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query knowledge")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "content", "source", "status", "shared"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "title"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		sets, vals = append(sets, "title = ?"), append(vals, v)
	}
	for _, k := range []string{"content", "source"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if rawV, ok := obj["shared"]; ok {
		var shared bool
		if err := json.Unmarshal(rawV, &shared); err != nil {
			return nil, fmt.Errorf("shared must be a boolean")
		}
		sv := 0
		if shared {
			sv = 1
		}
		sets, vals = append(sets, "shared = ?"), append(vals, sv)
	}
	if v, ok, err := mcpObjStr(obj, "status"); err != nil {
		return nil, err
	} else if ok {
		v = strings.TrimSpace(v)
		if !validStatuses[v] {
			return nil, fmt.Errorf("status must be rumor, confirmed, revealed, or false")
		}
		if v != oldStatus {
			var hist []map[string]string
			_ = json.Unmarshal([]byte(oldHist), &hist)
			hist = append(hist, map[string]string{"status": v, "at": mcpNow()})
			data, _ := json.Marshal(hist)
			sets, vals = append(sets, "status_history = ?"), append(vals, string(data))
		}
		sets, vals = append(sets, "status = ?"), append(vals, v)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_knowledge SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update knowledge")
	}
	k, err := knowledgeRowToStruct(id)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return k, nil
}

func cmDeleteCampaignKnowledge(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_knowledge WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("knowledge %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query knowledge")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_knowledge WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete knowledge")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmAddKnowledgeKnownBy(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "knowledge_id", "character_id"); err != nil {
		return nil, err
	}
	kid, _, err := mcpObjInt(obj, "knowledge_id", true)
	if err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_knowledge WHERE id = ?`, kid).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("knowledge %d not found", kid)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query knowledge")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	var inCamp int
	if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_characters WHERE campaign_id = ? AND character_id = ?`, campaignID, cid).Scan(&inCamp); err != nil || inCamp == 0 {
		return nil, fmt.Errorf("character %d is not in this campaign", cid)
	}
	if _, err := db.DB.ExecContext(ctx, `INSERT OR IGNORE INTO campaign_knowledge_known_by(knowledge_id, character_id) VALUES(?,?)`, kid, cid); err != nil {
		return nil, fmt.Errorf("failed to add known-by character")
	}
	return map[string]any{"ok": true, "knowledge_id": kid, "character_id": cid}, nil
}

func cmRemoveKnowledgeKnownBy(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "knowledge_id", "character_id"); err != nil {
		return nil, err
	}
	kid, _, err := mcpObjInt(obj, "knowledge_id", true)
	if err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_knowledge WHERE id = ?`, kid).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("knowledge %d not found", kid)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query knowledge")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_knowledge_known_by WHERE knowledge_id = ? AND character_id = ?`, kid, cid)
	if err != nil {
		return nil, fmt.Errorf("failed to remove known-by character")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("known-by entry not found")
	}
	return map[string]any{"ok": true, "knowledge_id": kid, "character_id": cid, "removed": true}, nil
}

func cmRevealKnowledge(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "knowledge_id"); err != nil {
		return nil, err
	}
	kid, _, err := mcpObjInt(obj, "knowledge_id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	var oldHist string
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, status_history FROM campaign_knowledge WHERE id = ?`, kid).Scan(&campaignID, &oldHist); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("knowledge %d not found", kid)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query knowledge")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	var hist []map[string]string
	_ = json.Unmarshal([]byte(oldHist), &hist)
	hist = append(hist, map[string]string{"status": "revealed", "at": mcpNow()})
	data, _ := json.Marshal(hist)
	now := mcpNow()
	if _, err := db.DB.ExecContext(ctx, `UPDATE campaign_knowledge SET status = 'revealed', shared = 1, status_history = ?, updated_at = ? WHERE id = ?`, string(data), now, kid); err != nil {
		return nil, fmt.Errorf("failed to reveal knowledge")
	}
	k, err := knowledgeRowToStruct(kid)
	if err != nil {
		return map[string]any{"ok": true, "knowledge_id": kid, "status": "revealed", "shared": true}, nil
	}
	return k, nil
}

func cmGetCampaignRecap(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_recaps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("recap %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query recap")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	r, err := mcnScanCampaignRecap(db.DB.QueryRowContext(ctx,
		`SELECT id,campaign_id,title,content,session_start_date,session_end_date,word_count,is_edited,is_sent FROM campaign_recaps WHERE id=?`, id))
	if err != nil {
		return nil, fmt.Errorf("recap %d not found", id)
	}
	return r, nil
}

func cmUpdateCampaignRecap(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	var oldContent, oldTitle string
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, title, content FROM campaign_recaps WHERE id = ?`, id).Scan(&campaignID, &oldTitle, &oldContent); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("recap %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query recap")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "content", "session_start_date", "session_end_date"); err != nil {
		return nil, err
	}
	title, content := oldTitle, oldContent
	if v, ok, err := mcpObjStr(obj, "title"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		title = v
	}
	if v, ok, err := mcpObjStr(obj, "content"); err != nil {
		return nil, err
	} else if ok {
		content = v
	}
	var start, end any
	var haveStart, haveEnd bool
	if rawV, ok := obj["session_start_date"]; ok {
		var v string
		if err := json.Unmarshal(rawV, &v); err != nil {
			return nil, fmt.Errorf("session_start_date must be a string")
		}
		start, haveStart = v, true
	}
	if rawV, ok := obj["session_end_date"]; ok {
		var v string
		if err := json.Unmarshal(rawV, &v); err != nil {
			return nil, fmt.Errorf("session_end_date must be a string")
		}
		end, haveEnd = v, true
	}
	if !haveStart {
		_ = db.DB.QueryRowContext(ctx, `SELECT session_start_date FROM campaign_recaps WHERE id = ?`, id).Scan(&start)
	}
	if !haveEnd {
		_ = db.DB.QueryRowContext(ctx, `SELECT session_end_date FROM campaign_recaps WHERE id = ?`, id).Scan(&end)
	}
	wordCount := len(strings.Fields(content))
	if _, err := db.DB.ExecContext(ctx,
		`UPDATE campaign_recaps SET title = ?, content = ?, session_start_date = ?, session_end_date = ?, word_count = ?, is_edited = 1 WHERE id = ?`,
		title, content, start, end, wordCount, id); err != nil {
		return nil, fmt.Errorf("failed to update recap")
	}
	r, err := mcnScanCampaignRecap(db.DB.QueryRowContext(ctx,
		`SELECT id,campaign_id,title,content,session_start_date,session_end_date,word_count,is_edited,is_sent FROM campaign_recaps WHERE id=?`, id))
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return r, nil
}

func cmDeleteCampaignRecap(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_recaps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("recap %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query recap")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_recaps WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete recap")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmMarkCampaignRecapSent(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "media_upload_ids"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	var title string
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, title FROM campaign_recaps WHERE id = ?`, id).Scan(&campaignID, &title); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("recap %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query recap")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	var mediaIDs []int64
	if rawV, ok := obj["media_upload_ids"]; ok {
		if err := json.Unmarshal(rawV, &mediaIDs); err != nil {
			return nil, fmt.Errorf("media_upload_ids must be an array of integers")
		}
		if err := mcpValidateUploadIDs(ctx, userID, mediaIDs); err != nil {
			return nil, err
		}
	}
	NotifyCampaignRecapPublished(campaignID, id, title)
	if len(mediaIDs) > 0 {
		telegram.DeliverRecapWithMedia(id, "manual", mediaIDs)
	} else {
		telegram.DeliverRecap(id, "manual")
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE campaign_recaps SET is_sent = 1 WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to mark recap sent")
	}
	return map[string]any{"ok": true, "id": id, "is_sent": true}, nil
}

func cmUpdateSessionPlan(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM session_plans WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("session plan %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query session plan")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "session_date", "status", "dm_notes", "planned_encounters", "npc_ids", "player_goals", "expected_duration"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "title"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		sets, vals = append(sets, "title = ?"), append(vals, v)
	}
	for _, k := range []string{"session_date", "dm_notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if v, ok, err := mcpObjStr(obj, "status"); err != nil {
		return nil, err
	} else if ok {
		if !validSessionPlanStatus(v) {
			return nil, fmt.Errorf("status must be draft, planned, ready, completed, or cancelled")
		}
		sets, vals = append(sets, "status = ?"), append(vals, v)
	}
	for _, k := range []string{"planned_encounters", "npc_ids", "player_goals"} {
		if rawV, ok := obj[k]; ok {
			str, err := cplJSONColumn(rawV, "[]", k)
			if err != nil {
				return nil, err
			}
			if err := mcpRequireJSONArray(str, k); err != nil {
				return nil, err
			}
			if k == "npc_ids" {
				if err := mcpValidateJSONIDArray(str, "npc_ids"); err != nil {
					return nil, err
				}
				if ids, err := mcpDecodeIDArray(str); err == nil && len(ids) > 0 {
					if err := mcpValidateOwnedIDs(ctx, "npcs", userID, ids, "npc_ids"); err != nil {
						return nil, err
					}
				}
			}
			sets, vals = append(sets, k+" = ?"), append(vals, str)
		}
	}
	if rawV, ok := obj["expected_duration"]; ok {
		var d int
		if err := json.Unmarshal(rawV, &d); err != nil || d < 0 {
			return nil, fmt.Errorf("expected_duration must be a non-negative integer")
		}
		sets, vals = append(sets, "expected_duration = ?"), append(vals, d)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpSQLNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE session_plans SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update session plan")
	}
	sp, err := db.Client.SessionPlan.Get(ctx, id)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return cplSessionPlanFromEnt(sp, ""), nil
}

func cmDeleteSessionPlan(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM session_plans WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("session plan %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query session plan")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM session_plans WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete session plan")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmSetSessionPlanRSVP(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "session_plan_id", "status", "note"); err != nil {
		return nil, err
	}
	spID, _, err := mcpObjInt(obj, "session_plan_id", true)
	if err != nil {
		return nil, err
	}
	status, _, err := mcpObjStr(obj, "status")
	if err != nil {
		return nil, err
	}
	if status != "yes" && status != "maybe" && status != "no" {
		return nil, fmt.Errorf("status must be yes, maybe, or no")
	}
	note := ""
	if v, ok, err := mcpObjStr(obj, "note"); err != nil {
		return nil, err
	} else if ok {
		note = v
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM session_plans WHERE id = ?`, spID).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("session plan %d not found", spID)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query session plan")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	now := mcpSQLNow()
	res, err := db.DB.ExecContext(ctx, `UPDATE session_rsvps SET status = ?, note = ?, updated_at = ? WHERE session_plan_id = ? AND user_id = ?`, status, note, now, spID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to save rsvp")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, err := db.DB.ExecContext(ctx, `INSERT INTO session_rsvps(session_plan_id, user_id, campaign_id, status, note, updated_at) VALUES(?,?,?,?,?,?)`, spID, userID, campaignID, status, note, now); err != nil {
			return nil, fmt.Errorf("failed to save rsvp")
		}
	}
	return map[string]any{"ok": true, "session_plan_id": spID, "user_id": userID, "status": status, "note": note}, nil
}

func cmSetSessionPlanAttendance(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "session_plan_id", "user_id", "attended"); err != nil {
		return nil, err
	}
	spID, _, err := mcpObjInt(obj, "session_plan_id", true)
	if err != nil {
		return nil, err
	}
	targetID, _, err := mcpObjInt(obj, "user_id", true)
	if err != nil {
		return nil, err
	}
	attended := true
	if v, ok, err := mcpObjBool(obj, "attended"); err != nil {
		return nil, err
	} else if ok {
		attended = v
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM session_plans WHERE id = ?`, spID).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("session plan %d not found", spID)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query session plan")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	av := 0
	if attended {
		av = 1
	}
	now := mcpSQLNow()
	res, err := db.DB.ExecContext(ctx, `UPDATE session_rsvps SET attended = ?, updated_at = ? WHERE session_plan_id = ? AND user_id = ?`, av, now, spID, targetID)
	if err != nil {
		return nil, fmt.Errorf("failed to update attendance")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, err := db.DB.ExecContext(ctx, `INSERT INTO session_rsvps(session_plan_id, user_id, campaign_id, status, attended, updated_at) VALUES(?,?,?,'maybe',?,?)`, spID, targetID, campaignID, av, now); err != nil {
			return nil, fmt.Errorf("failed to record attendance")
		}
	}
	return map[string]any{"ok": true, "session_plan_id": spID, "user_id": targetID, "attended": attended}, nil
}

func cmUpdatePartyItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM party_items WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("party item %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query party item")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "quantity", "notes"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "name"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("name cannot be empty")
		}
		sets, vals = append(sets, "name = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "notes"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "notes = ?"), append(vals, v)
	}
	if rawV, ok := obj["quantity"]; ok {
		var q int
		if err := json.Unmarshal(rawV, &q); err != nil || q < 0 {
			return nil, fmt.Errorf("quantity must be a non-negative integer")
		}
		sets, vals = append(sets, "quantity = ?"), append(vals, q)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE party_items SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update party item")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func cmDeletePartyItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM party_items WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("party item %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query party item")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM party_items WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete party item")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmClaimPartyItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "item_id", "character_id", "quantity"); err != nil {
		return nil, err
	}
	itemID, _, err := mcpObjInt(obj, "item_id", true)
	if err != nil {
		return nil, err
	}
	charID, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	qty := 0
	if rawV, ok := obj["quantity"]; ok {
		if err := json.Unmarshal(rawV, &qty); err != nil || qty < 1 {
			return nil, fmt.Errorf("quantity must be a positive integer")
		}
	}
	var campaignID int64
	var name, notes string
	var available int
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id, name, quantity, COALESCE(notes,'') FROM party_items WHERE id = ?`, itemID).Scan(&campaignID, &name, &available, &notes); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("party item %d not found", itemID)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query party item")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	var inCamp int
	if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_characters WHERE campaign_id = ? AND character_id = ?`, campaignID, charID).Scan(&inCamp); err != nil || inCamp == 0 {
		return nil, fmt.Errorf("character %d is not in this campaign", charID)
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if ch, err := resolveMCPCharacterAny(ctx, charID, ""); err != nil {
		return nil, fmt.Errorf("character %d not found", charID)
	} else if _, err := canEditCharacterForUser(ctx, userID, ch); err != nil {
		return nil, fmt.Errorf("failed to check character access")
	} else if false {
		_ = ch
	}
	if available <= 0 {
		return nil, fmt.Errorf("party item has no quantity available")
	}
	if qty <= 0 || qty > available {
		qty = available
	}
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to claim party item")
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE party_items SET quantity = quantity - ? WHERE id = ?`, qty, itemID); err != nil {
		return nil, fmt.Errorf("failed to update party item")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM party_items WHERE id = ? AND quantity <= 0`, itemID); err != nil {
		return nil, fmt.Errorf("failed to clean up party item")
	}
	var invID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM inventory WHERE character_id = ? AND name = ? AND category = 'gear' LIMIT 1`, charID, name).Scan(&invID); err == nil && invID > 0 {
		if _, err := tx.ExecContext(ctx, `UPDATE inventory SET quantity = quantity + ? WHERE id = ?`, qty, invID); err != nil {
			return nil, fmt.Errorf("failed to update inventory")
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory(character_id, name, quantity, category, description, notes) VALUES(?,?,?,?,?,?)`,
			charID, name, qty, "gear", "", notes); err != nil {
			return nil, fmt.Errorf("failed to add to inventory")
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to claim party item")
	}
	return map[string]any{"ok": true, "item_id": itemID, "character_id": charID, "quantity": qty}, nil
}

func cmUpdateTimelineEvent(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_timeline_events WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("timeline event %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query timeline event")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "description", "event_date", "event_type", "importance", "icon", "linked_entity_type", "linked_entity_id"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "title"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		sets, vals = append(sets, "title = ?"), append(vals, v)
	}
	for _, k := range []string{"description", "event_date", "icon", "linked_entity_type"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if v, ok, err := mcpObjStr(obj, "event_type"); err != nil {
		return nil, err
	} else if ok {
		if !validTimelineEventType(v) {
			return nil, fmt.Errorf("event_type must be session, quest, combat, discovery, npc, location, milestone, or other")
		}
		sets, vals = append(sets, "event_type = ?"), append(vals, v)
	}
	if rawV, ok := obj["importance"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil || n < 1 || n > 5 {
			return nil, fmt.Errorf("importance must be between 1 and 5")
		}
		sets, vals = append(sets, "importance = ?"), append(vals, n)
	}
	if lid, ok, err := mcpObjInt(obj, "linked_entity_id", false); err != nil {
		return nil, err
	} else if ok {
		if lid <= 0 {
			return nil, fmt.Errorf("linked_entity_id must be positive")
		}
		var etype string
		if rawV, ok := obj["linked_entity_type"]; ok {
			_ = json.Unmarshal(rawV, &etype)
		} else {
			_ = db.DB.QueryRowContext(ctx, `SELECT linked_entity_type FROM campaign_timeline_events WHERE id = ?`, id).Scan(&etype)
		}
		if err := mcpValidateLinkedEntity(ctx, userID, campaignID, etype, lid); err != nil {
			return nil, err
		}
		sets, vals = append(sets, "linked_entity_id = ?"), append(vals, lid)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_timeline_events SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update timeline event")
	}
	ev, err := db.Client.CampaignTimelineEvent.Get(ctx, id)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return cplTimelineEventFromEnt(ev, ""), nil
}

func cmDeleteTimelineEvent(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_timeline_events WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("timeline event %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query timeline event")
	}
	if err := mcpRequireCampaignMember(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_timeline_events WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete timeline event")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmUpdateCampaignMap(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_maps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "image_url", "width", "height", "grid_size", "grid_units"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "name"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("name cannot be empty")
		}
		sets, vals = append(sets, "name = ?"), append(vals, v)
	}
	for _, k := range []string{"image_url", "grid_units"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"width", "height", "grid_size"} {
		if rawV, ok := obj[k]; ok {
			var n int
			if err := json.Unmarshal(rawV, &n); err != nil {
				return nil, fmt.Errorf("%s must be an integer", k)
			}
			switch k {
			case "width", "height":
				if n < 100 || n > 20000 {
					return nil, fmt.Errorf("%s must be between 100 and 20000", k)
				}
			case "grid_size":
				if n < 5 || n > 500 {
					return nil, fmt.Errorf("grid_size must be between 5 and 500")
				}
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_maps SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update campaign map")
	}
	m, err := db.Client.CampaignMap.Get(ctx, id)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return cplCampaignMapFromEnt(m, ""), nil
}

func cmDeleteCampaignMap(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_maps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_map_pins WHERE map_id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete map pins")
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_maps WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete map")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmActivateCampaignMap(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "map_id"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "map_id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_maps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE campaign_maps SET is_active = CASE WHEN id = ? THEN 1 ELSE 0 END WHERE campaign_id = ?`, id, campaignID); err != nil {
		return nil, fmt.Errorf("failed to activate map")
	}
	return map[string]any{"ok": true, "map_id": id, "campaign_id": campaignID, "is_active": true}, nil
}

func cmUpdateMapFog(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "map_id", "fog"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "map_id", true)
	if err != nil {
		return nil, err
	}
	fogRaw, ok := obj["fog"]
	if !ok {
		return nil, fmt.Errorf("fog is required")
	}
	fog, err := cplJSONColumn(fogRaw, "[]", "fog")
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_maps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE campaign_maps SET fog_of_war = ? WHERE id = ?`, fog, id); err != nil {
		return nil, fmt.Errorf("failed to update fog of war")
	}
	return map[string]any{"ok": true, "map_id": id, "fog_of_war": fog}, nil
}

func cmUpdateMapWalls(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "map_id", "walls"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "map_id", true)
	if err != nil {
		return nil, err
	}
	wallsRaw, ok := obj["walls"]
	if !ok {
		return nil, fmt.Errorf("walls is required")
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(wallsRaw, &arr); err != nil {
		return nil, fmt.Errorf("walls must be an array of segments")
	}
	walls := strings.TrimSpace(string(wallsRaw))
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM campaign_maps WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE campaign_maps SET walls = ? WHERE id = ?`, walls, id); err != nil {
		return nil, fmt.Errorf("failed to update walls")
	}
	return map[string]any{"ok": true, "map_id": id, "walls": json.RawMessage(walls)}, nil
}

func cmUpdateMapPin(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT m.campaign_id FROM campaign_map_pins p JOIN campaign_maps m ON m.id = p.map_id WHERE p.id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map pin %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map pin")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "type", "x", "y", "icon", "color", "description", "linked_entity_type", "linked_entity_id", "is_hidden", "sort_order", "snap_to_grid"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "name"); err != nil {
		return nil, err
	} else if ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("name cannot be empty")
		}
		sets, vals = append(sets, "name = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "type"); err != nil {
		return nil, err
	} else if ok {
		switch v {
		case "poi", "city", "dungeon", "town", "landmark", "spawn", "custom":
		default:
			return nil, fmt.Errorf("type must be poi, city, dungeon, town, landmark, spawn, or custom")
		}
		sets, vals = append(sets, "type = ?"), append(vals, v)
	}
	for _, k := range []string{"icon", "color", "description", "linked_entity_type"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"x", "y"} {
		if rawV, ok := obj[k]; ok {
			var n float64
			if err := json.Unmarshal(rawV, &n); err != nil {
				return nil, fmt.Errorf("%s must be a number", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	for _, k := range []string{"is_hidden", "snap_to_grid"} {
		if rawV, ok := obj[k]; ok {
			var b bool
			if err := json.Unmarshal(rawV, &b); err != nil {
				return nil, fmt.Errorf("%s must be a boolean", k)
			}
			iv := 0
			if b {
				iv = 1
			}
			sets, vals = append(sets, k+" = ?"), append(vals, iv)
		}
	}
	if rawV, ok := obj["sort_order"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
		sets, vals = append(sets, "sort_order = ?"), append(vals, n)
	}
	if lid, ok, err := mcpObjInt(obj, "linked_entity_id", false); err != nil {
		return nil, err
	} else if ok {
		if lid <= 0 {
			return nil, fmt.Errorf("linked_entity_id must be positive")
		}
		var etype string
		if rawV, ok := obj["linked_entity_type"]; ok {
			_ = json.Unmarshal(rawV, &etype)
		} else {
			_ = db.DB.QueryRowContext(ctx, `SELECT linked_entity_type FROM campaign_map_pins WHERE id = ?`, id).Scan(&etype)
		}
		if err := mcpValidateLinkedEntity(ctx, userID, campaignID, etype, lid); err != nil {
			return nil, err
		}
		sets, vals = append(sets, "linked_entity_id = ?"), append(vals, lid)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaign_map_pins SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update map pin")
	}
	pin, err := db.Client.CampaignMapPin.Get(ctx, id)
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return mapPinResponse(pin), nil
}

func cmDeleteMapPin(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT m.campaign_id FROM campaign_map_pins p JOIN campaign_maps m ON m.id = p.map_id WHERE p.id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("map pin %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query map pin")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_map_pins WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete map pin")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func cmUpdateBattlemapToken(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM battlemap_tokens WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("battlemap token %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query battlemap token")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "x", "y", "color", "size"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	if v, ok, err := mcpObjStr(obj, "name"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "name = ?"), append(vals, v)
	}
	if v, ok, err := mcpObjStr(obj, "color"); err != nil {
		return nil, err
	} else if ok {
		sets, vals = append(sets, "color = ?"), append(vals, v)
	}
	for _, k := range []string{"x", "y"} {
		if rawV, ok := obj[k]; ok {
			var n float64
			if err := json.Unmarshal(rawV, &n); err != nil {
				return nil, fmt.Errorf("%s must be a number", k)
			}
			if n < 0 || n > 1 {
				return nil, fmt.Errorf("%s must be between 0 and 1", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if rawV, ok := obj["size"]; ok {
		var n float64
		if err := json.Unmarshal(rawV, &n); err != nil || n < 0.25 || n > 20 {
			return nil, fmt.Errorf("size must be between 0.25 and 20")
		}
		sets, vals = append(sets, "size = ?"), append(vals, n)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpSQLNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE battlemap_tokens SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update battlemap token")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func cmDeleteBattlemapToken(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id"); err != nil {
		return nil, err
	}
	var campaignID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT campaign_id FROM battlemap_tokens WHERE id = ?`, id).Scan(&campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("battlemap token %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query battlemap token")
	}
	if err := mcpRequireCampaignDM(ctx, userID, campaignID); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM battlemap_tokens WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete battlemap token")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}
