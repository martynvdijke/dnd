package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"villum/db"
	"villum/ent"
)

func mcpObjInt(obj map[string]json.RawMessage, key string, required bool) (int64, bool, error) {
	raw, ok := obj[key]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		if required {
			return 0, false, fmt.Errorf("%s is required", key)
		}
		return 0, false, nil
	}
	var v int64
	if err := json.Unmarshal(raw, &v); err != nil {
		return 0, false, fmt.Errorf("%s must be an integer", key)
	}
	return v, true, nil
}

func mcpObjStr(obj map[string]json.RawMessage, key string) (string, bool, error) {
	raw, ok := obj[key]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		return "", false, nil
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", false, fmt.Errorf("%s must be a string", key)
	}
	return v, true, nil
}

func mcpObjBool(obj map[string]json.RawMessage, key string) (bool, bool, error) {
	raw, ok := obj[key]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		return false, false, nil
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, false, fmt.Errorf("%s must be a boolean", key)
	}
	return v, true, nil
}

func mcpCheckOnlyKeys(obj map[string]json.RawMessage, allowed ...string) error {
	set := map[string]bool{}
	for _, k := range allowed {
		set[k] = true
	}
	for k := range obj {
		if !set[k] {
			return fmt.Errorf("unknown field %q", k)
		}
	}
	return nil
}

func mcpResolveCampaignArgs(ctx context.Context, obj map[string]json.RawMessage, h *MCPHandler, userID int64) (*ent.Campaign, error) {
	cid, _, err := mcpObjInt(obj, "campaign_id", false)
	if err != nil {
		return nil, err
	}
	cname, _, err := mcpObjStr(obj, "campaign")
	if err != nil {
		return nil, err
	}
	if cid <= 0 && strings.TrimSpace(cname) == "" {
		return nil, fmt.Errorf("provide either campaign_id or campaign")
	}
	return h.findOwnedCampaign(ctx, userID, cid, cname)
}

func mcpRequireCampaignDM(ctx context.Context, userID, campaignID int64) error {
	ok, err := isCampaignDMForUser(ctx, userID, campaignID)
	if err != nil {
		return fmt.Errorf("failed to check campaign access")
	}
	if !ok {
		return fmt.Errorf("forbidden: campaign DM or admin required")
	}
	return nil
}

func mcpRequireCampaignMember(ctx context.Context, userID, campaignID int64) error {
	ok, err := isCampaignMemberForUser(ctx, userID, campaignID)
	if err != nil {
		return fmt.Errorf("failed to check campaign access")
	}
	if !ok {
		return fmt.Errorf("forbidden: campaign membership required")
	}
	return nil
}

func mcpRequireCampaignOwner(ctx context.Context, userID, campaignID int64) error {
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to check access")
	}
	if admin {
		return nil
	}
	var ownerID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM campaigns WHERE id = ?`, campaignID).Scan(&ownerID); err != nil {
		return fmt.Errorf("campaign %d not found", campaignID)
	}
	if ownerID != userID {
		return fmt.Errorf("forbidden: only the campaign owner or admin can do this")
	}
	return nil
}

func cmUpdateCampaign(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "id", false)
	if err != nil {
		return nil, err
	}
	cname, _, err := mcpObjStr(obj, "name")
	if err != nil {
		return nil, err
	}
	if cid <= 0 && strings.TrimSpace(cname) == "" {
		return nil, fmt.Errorf("provide either id or name")
	}
	ca, err := h.findOwnedCampaign(ctx, userID, cid, cname)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, ca.ID); err != nil {
		return nil, err
	}
	delete(obj, "id")
	delete(obj, "name")
	if err := mcpCheckOnlyKeys(obj, "new_name", "party_name", "description", "dm_notes"); err != nil {
		return nil, err
	}
	sets := []string{}
	args := []any{}
	add := func(key, col string, nonEmpty bool) error {
		v, ok, err := mcpObjStr(obj, key)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		if nonEmpty && strings.TrimSpace(v) == "" {
			return fmt.Errorf("%s cannot be empty", key)
		}
		sets = append(sets, col+" = ?")
		args = append(args, v)
		return nil
	}
	if err := add("new_name", "name", true); err != nil {
		return nil, err
	}
	if err := add("party_name", "party_name", false); err != nil {
		return nil, err
	}
	if err := add("description", "description", false); err != nil {
		return nil, err
	}
	if err := add("dm_notes", "dm_notes", false); err != nil {
		return nil, err
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	args = append(args, ca.ID)
	if _, err := db.DB.ExecContext(ctx, "UPDATE campaigns SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...); err != nil {
		return nil, fmt.Errorf("failed to update campaign")
	}
	return map[string]any{"ok": true, "id": ca.ID}, nil
}

func cmDeleteCampaign(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "id", false)
	if err != nil {
		return nil, err
	}
	cname, _, err := mcpObjStr(obj, "name")
	if err != nil {
		return nil, err
	}
	if cid <= 0 && strings.TrimSpace(cname) == "" {
		return nil, fmt.Errorf("provide either id or name")
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name"); err != nil {
		return nil, err
	}
	ca, err := h.findOwnedCampaign(ctx, userID, cid, cname)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignOwner(ctx, userID, ca.ID); err != nil {
		return nil, err
	}
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to delete campaign")
	}
	defer func() { _ = tx.Rollback() }()
	tables := []string{
		"campaign_characters", "campaign_members", "campaign_invitations", "campaign_quests",
		"campaign_locations", "campaign_notes", "campaign_wiki_pages", "campaign_npcs",
		"campaign_knowledge", "campaign_recaps", "campaign_timeline_events", "campaign_maps",
		"campaign_map_pins", "session_plans", "session_rsvps", "party_items", "combat_entries",
		"combat_log_entries", "campaign_monster_roster", "battlemap_tokens", "push_mutes",
	}
	for _, table := range tables {
		var col string
		switch table {
		case "campaign_map_pins":
			col = "map_id"
			if _, err := tx.ExecContext(ctx, `DELETE FROM campaign_map_pins WHERE map_id IN (SELECT id FROM campaign_maps WHERE campaign_id = ?)`, ca.ID); err != nil {
				return nil, fmt.Errorf("failed to delete campaign")
			}
			continue
		case "session_rsvps":
			col = "campaign_id"
		default:
			col = "campaign_id"
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+col+" = ?", ca.ID); err != nil {
			return nil, fmt.Errorf("failed to delete campaign")
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM campaigns WHERE id = ?`, ca.ID); err != nil {
		return nil, fmt.Errorf("failed to delete campaign")
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to delete campaign")
	}
	return map[string]any{"ok": true, "id": ca.ID, "deleted": true}, nil
}

func cmAddCampaignMember(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "username", "user_id", "role"); err != nil {
		return nil, err
	}
	ca, err := mcpResolveCampaignArgs(ctx, obj, h, userID)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignOwner(ctx, userID, ca.ID); err != nil {
		return nil, err
	}
	targetID, _, err := mcpObjInt(obj, "user_id", false)
	if err != nil {
		return nil, err
	}
	username, _, err := mcpObjStr(obj, "username")
	if err != nil {
		return nil, err
	}
	if targetID <= 0 && strings.TrimSpace(username) == "" {
		return nil, fmt.Errorf("provide username or user_id")
	}
	if targetID <= 0 {
		if err := db.DB.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ?`, strings.TrimSpace(username)).Scan(&targetID); err != nil {
			return nil, fmt.Errorf("user %q not found", username)
		}
	} else {
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, targetID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("user %d not found", targetID)
		}
	}
	role := "player"
	if rawV, ok := obj["role"]; ok {
		if err := json.Unmarshal(rawV, &role); err != nil || (role != "player" && role != "dm") {
			return nil, fmt.Errorf("role must be dm or player")
		}
	}
	res, err := db.DB.ExecContext(ctx, `INSERT OR IGNORE INTO campaign_members(campaign_id, user_id, role) VALUES(?,?,?)`, ca.ID, targetID, role)
	if err != nil {
		return nil, fmt.Errorf("failed to add campaign member")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var existing string
		_ = db.DB.QueryRowContext(ctx, `SELECT role FROM campaign_members WHERE campaign_id = ? AND user_id = ?`, ca.ID, targetID).Scan(&existing)
		if existing == "" {
			return nil, fmt.Errorf("failed to add campaign member")
		}
	}
	return map[string]any{"ok": true, "campaign_id": ca.ID, "user_id": targetID, "role": role}, nil
}

func cmSetCampaignMemberRole(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "user_id", "role"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if cid <= 0 {
		return nil, fmt.Errorf("campaign_id must be positive")
	}
	if err := mcpRequireCampaignOwner(ctx, userID, cid); err != nil {
		return nil, err
	}
	targetID, _, err := mcpObjInt(obj, "user_id", true)
	if err != nil {
		return nil, err
	}
	role, _, err := mcpObjStr(obj, "role")
	if err != nil {
		return nil, err
	}
	if role != "dm" && role != "player" {
		return nil, fmt.Errorf("role must be dm or player")
	}
	res, err := db.DB.ExecContext(ctx, `UPDATE campaign_members SET role = ? WHERE campaign_id = ? AND user_id = ?`, role, cid, targetID)
	if err != nil {
		return nil, fmt.Errorf("failed to update role")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("campaign member not found")
	}
	return map[string]any{"ok": true, "campaign_id": cid, "user_id": targetID, "role": role}, nil
}

func cmRemoveCampaignMember(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "user_id"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignOwner(ctx, userID, cid); err != nil {
		return nil, err
	}
	targetID, _, err := mcpObjInt(obj, "user_id", true)
	if err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_members WHERE campaign_id = ? AND user_id = ?`, cid, targetID)
	if err != nil {
		return nil, fmt.Errorf("failed to remove campaign member")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("campaign member not found")
	}
	return map[string]any{"ok": true, "campaign_id": cid, "user_id": targetID, "removed": true}, nil
}

func cmAddCampaignCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "character_id", "character"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	chID, _, err := mcpObjInt(obj, "character_id", false)
	if err != nil {
		return nil, err
	}
	chName, _, err := mcpObjStr(obj, "character")
	if err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, chID, chName)
	if err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `INSERT OR IGNORE INTO campaign_characters(campaign_id, character_id) VALUES(?,?)`, cid, ch.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to add character to campaign")
	}
	_ = res
	return map[string]any{"ok": true, "campaign_id": cid, "character_id": ch.ID}, nil
}

func cmRemoveCampaignCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "character_id"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	chID, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignMember(ctx, userID, cid); err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, chID, "")
	if err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_characters WHERE campaign_id = ? AND character_id = ?`, cid, ch.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to remove character from campaign")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("character is not attached to this campaign")
	}
	return map[string]any{"ok": true, "campaign_id": cid, "character_id": ch.ID, "removed": true}, nil
}

func cmCreateCampaignInvitation(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "email", "role", "expires_at"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	email, _, err := mcpObjStr(obj, "email")
	if err != nil {
		return nil, err
	}
	email = strings.TrimSpace(email)
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("valid email required")
	}
	role := "player"
	if rawV, ok := obj["role"]; ok {
		if err := json.Unmarshal(rawV, &role); err != nil || (role != "player" && role != "dm") {
			return nil, fmt.Errorf("role must be dm or player")
		}
	}
	var expires any
	if rawV, ok := obj["expires_at"]; ok {
		var s string
		if err := json.Unmarshal(rawV, &s); err != nil {
			return nil, fmt.Errorf("expires_at must be a string")
		}
		expires = s
	}
	token := generateToken()
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO campaign_invitations(token, campaign_id, email, role, invited_by, expires_at) VALUES(?,?,?,?,?,?)`,
		token, cid, email, role, userID, expires)
	if err != nil {
		return nil, fmt.Errorf("failed to create invitation")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"ok": true, "id": id, "campaign_id": cid, "email": email, "role": role, "token": token}, nil
}

func cmRevokeCampaignInvitation(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "invite_id"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	inviteID, _, err := mcpObjInt(obj, "invite_id", true)
	if err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_invitations WHERE id = ? AND campaign_id = ?`, inviteID, cid)
	if err != nil {
		return nil, fmt.Errorf("failed to revoke invitation")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("invitation not found")
	}
	return map[string]any{"ok": true, "id": inviteID, "revoked": true}, nil
}

func cmReorderCampaignOneShots(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "adventure_ids"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	rawIDs, ok := obj["adventure_ids"]
	if !ok {
		return nil, fmt.Errorf("adventure_ids is required")
	}
	var ids []int64
	if err := json.Unmarshal(rawIDs, &ids); err != nil || len(ids) == 0 {
		return nil, fmt.Errorf("adventure_ids must be a non-empty array of integers")
	}
	for i, id := range ids {
		if id <= 0 {
			return nil, fmt.Errorf("adventure_ids must contain positive ids")
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE oneshot_adventures SET sort_order = ?, updated_at = ? WHERE id = ? AND campaign_id = ? AND user_id = ?`,
			i, mcpSQLNow(), id, cid, userID); err != nil {
			return nil, fmt.Errorf("failed to reorder one-shots")
		}
	}
	return map[string]any{"ok": true, "campaign_id": cid, "ordered": ids}, nil
}

func cmSetCampaignAmbience(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "track", "action"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	track, _, err := mcpObjStr(obj, "track")
	if err != nil {
		return nil, err
	}
	action, _, err := mcpObjStr(obj, "action")
	if err != nil {
		return nil, err
	}
	validTrack := false
	for _, t := range ambienceTracks {
		if track == t {
			validTrack = true
			break
		}
	}
	if !validTrack {
		return nil, fmt.Errorf("unknown ambience track")
	}
	if action != "play" && action != "stop" {
		return nil, fmt.Errorf("action must be play or stop")
	}
	lastAmbience.Store(cid, ambienceState{Track: track, Action: action})
	SendAmbience(cid, track, action, 0)
	return map[string]any{"ok": true, "campaign_id": cid, "track": track, "action": action}, nil
}

func cmSetCampaignPushMute(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "muted"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignMember(ctx, userID, cid); err != nil {
		return nil, err
	}
	muted := true
	if v, ok, err := mcpObjBool(obj, "muted"); err != nil {
		return nil, err
	} else if ok {
		muted = v
	}
	if muted {
		if _, err := db.DB.ExecContext(ctx, `INSERT OR IGNORE INTO push_mutes (user_id, campaign_id) VALUES (?, ?)`, userID, cid); err != nil {
			return nil, fmt.Errorf("failed to mute campaign")
		}
	} else {
		if _, err := db.DB.ExecContext(ctx, `DELETE FROM push_mutes WHERE user_id = ? AND campaign_id = ?`, userID, cid); err != nil {
			return nil, fmt.Errorf("failed to unmute campaign")
		}
	}
	return map[string]any{"ok": true, "campaign_id": cid, "muted": muted}, nil
}

func cmAddCampaignMonsterRoster(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "compendium_monster_id"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	mid, _, err := mcpObjInt(obj, "compendium_monster_id", true)
	if err != nil {
		return nil, err
	}
	var name, cr string
	var ac, hp, str, dex, con, intel, wis, cha int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT name, ac, hp, COALESCE(str,10), COALESCE(dex,10), COALESCE(con,10), COALESCE(int_,10), COALESCE(wis,10), COALESCE(cha,10), COALESCE(cr,'0') FROM compendium_monsters WHERE id = ?`, mid).
		Scan(&name, &ac, &hp, &str, &dex, &con, &intel, &wis, &cha, &cr); err != nil {
		return nil, fmt.Errorf("compendium monster %d not found", mid)
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO campaign_monster_roster(campaign_id, compendium_monster_id, name, ac, hp, str, dex, con, int_, wis, cha, cr) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		cid, mid, name, ac, hp, str, dex, con, intel, wis, cha, cr)
	if err != nil {
		return nil, fmt.Errorf("failed to add monster to roster")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"ok": true, "id": id, "campaign_id": cid, "compendium_monster_id": mid, "name": name, "ac": ac, "hp": hp, "cr": cr}, nil
}

func cmRemoveCampaignMonsterRoster(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "roster_id"); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignDM(ctx, userID, cid); err != nil {
		return nil, err
	}
	rid, _, err := mcpObjInt(obj, "roster_id", true)
	if err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM campaign_monster_roster WHERE id = ? AND campaign_id = ?`, rid, cid)
	if err != nil {
		return nil, fmt.Errorf("failed to remove roster entry")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("roster entry not found")
	}
	return map[string]any{"ok": true, "id": rid, "removed": true}, nil
}

var _ = sql.ErrNoRows
var _ = time.Now
