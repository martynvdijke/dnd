package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"villum/db"
)

func wdOneShotAccess(ctx context.Context, userID, adventureID int64) (bool, int64, error) {
	var ownerID int64
	var campaignID sql.NullInt64
	if err := db.DB.QueryRowContext(ctx, `SELECT user_id, campaign_id FROM oneshot_adventures WHERE id = ?`, adventureID).Scan(&ownerID, &campaignID); errors.Is(err, sql.ErrNoRows) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return false, 0, err
	}
	if admin || ownerID == userID {
		return true, adventureID, nil
	}
	if campaignID.Valid {
		dm, err := isCampaignDMForUser(ctx, userID, campaignID.Int64)
		if err != nil {
			return false, 0, err
		}
		if dm {
			return true, adventureID, nil
		}
	}
	return false, 0, nil
}

func wdAdventureIDFor(ctx context.Context, table string, id int64) (int64, error) {
	switch table {
	case "oneshot_acts":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT adventure_id FROM oneshot_acts WHERE id = ?`, id).Scan(&aid)
		return aid, err
	case "oneshot_scenes":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT a.adventure_id FROM oneshot_scenes s JOIN oneshot_acts a ON a.id = s.act_id WHERE s.id = ?`, id).Scan(&aid)
		return aid, err
	case "oneshot_scene_dialogs":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT a.adventure_id FROM oneshot_scene_dialogs d JOIN oneshot_scenes s ON s.id = d.scene_id JOIN oneshot_acts a ON a.id = s.act_id WHERE d.id = ?`, id).Scan(&aid)
		return aid, err
	case "clues":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT adventure_id FROM clues WHERE id = ?`, id).Scan(&aid)
		return aid, err
	case "prep_checklist":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT adventure_id FROM prep_checklist WHERE id = ?`, id).Scan(&aid)
		return aid, err
	case "dm_notes":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT adventure_id FROM dm_notes WHERE id = ?`, id).Scan(&aid)
		return aid, err
	case "oneshot_items":
		var aid int64
		err := db.DB.QueryRowContext(ctx, `SELECT adventure_id FROM oneshot_items WHERE id = ?`, id).Scan(&aid)
		return aid, err
	}
	return 0, fmt.Errorf("unsupported table")
}

func wdRequireOneShotAccess(ctx context.Context, userID, adventureID int64) error {
	ok, _, err := wdOneShotAccess(ctx, userID, adventureID)
	if err != nil {
		return fmt.Errorf("failed to check adventure access")
	}
	if !ok {
		return fmt.Errorf("one-shot adventure %d not found or access denied", adventureID)
	}
	return nil
}

func wdRequireOneShotChild(ctx context.Context, userID int64, table string, id int64) error {
	aid, err := wdAdventureIDFor(ctx, table, id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("row %d not found", id)
	}
	if err != nil {
		return fmt.Errorf("failed to look up row")
	}
	return wdRequireOneShotAccess(ctx, userID, aid)
}

func wdRequireEncounterOwner(ctx context.Context, userID, encounterID int64) error {
	var owner int64
	if err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM encounter_templates WHERE id = ?`, encounterID).Scan(&owner); errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("encounter %d not found", encounterID)
	} else if err != nil {
		return fmt.Errorf("failed to query encounter")
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to check access")
	}
	if owner != userID && !admin {
		return fmt.Errorf("encounter %d not found", encounterID)
	}
	return nil
}

func wdGetEncounter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var e mcpEncounter
	var count int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT e.id, COALESCE(e.campaign_id,0), e.name, e.description, e.environment, e.difficulty, e.xp_budget, e.total_xp, e.notes, e.created_at,
		 (SELECT COUNT(*) FROM encounter_monsters m WHERE m.encounter_id = e.id) FROM encounter_templates e WHERE e.id = ? AND e.user_id = ?`, id, userID).
		Scan(&e.ID, &e.CampaignID, &e.Name, &e.Description, &e.Environment, &e.Difficulty, &e.XPBudget, &e.TotalXP, &e.Notes, &e.CreatedAt, &count); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("encounter %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query encounter")
	}
	e.MonsterCount = count
	rows, err := db.DB.QueryContext(ctx, `SELECT id, encounter_id, name, count, cr, xp, ac, hp, initiative_mod, source, notes, compendium_monster_id FROM encounter_monsters WHERE encounter_id = ? ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("failed to query encounter monsters")
	}
	defer rows.Close()
	monsters := make([]map[string]any, 0)
	for rows.Next() {
		m, err := scanEncounterMonster(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to read encounter monsters")
		}
		monsters = append(monsters, m)
	}
	return map[string]any{"encounter": e, "monsters": monsters, "monster_count": len(monsters)}, nil
}

func scanEncounterMonster(scanner interface{ Scan(dest ...any) error }) (map[string]any, error) {
	var id, eid, count, xp, ac, hp, mod int64
	var name, cr, source, notes string
	var comp sql.NullInt64
	if err := scanner.Scan(&id, &eid, &name, &count, &cr, &xp, &ac, &hp, &mod, &source, &notes, &comp); err != nil {
		return nil, err
	}
	m := map[string]any{
		"id": id, "encounter_id": eid, "name": name, "count": count, "cr": cr,
		"xp": xp, "ac": ac, "hp": hp, "initiative_mod": mod, "source": source, "notes": notes,
	}
	if comp.Valid {
		m["compendium_monster_id"] = comp.Int64
	}
	return m, nil
}

func wdUpdateEncounter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireEncounterOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "description", "environment", "difficulty", "xp_budget", "total_xp", "notes"); err != nil {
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
	for _, k := range []string{"description", "environment", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if v, ok, err := mcpObjStr(obj, "difficulty"); err != nil {
		return nil, err
	} else if ok {
		if !wpValidEncounterDifficulty(v) {
			return nil, fmt.Errorf("difficulty must be easy, medium, hard, or deadly")
		}
		sets, vals = append(sets, "difficulty = ?"), append(vals, v)
	}
	for _, k := range []string{"xp_budget", "total_xp"} {
		if rawV, ok := obj[k]; ok {
			var n int
			if err := json.Unmarshal(rawV, &n); err != nil || n < 0 {
				return nil, fmt.Errorf("%s must be a non-negative integer", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE encounter_templates SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update encounter")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteEncounter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireEncounterOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM encounter_monsters WHERE encounter_id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete encounter monsters")
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM encounter_templates WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete encounter")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdListEncounterMonsters(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "encounter_id", "limit"); err != nil {
		return nil, err
	}
	eid, _, err := mcpObjInt(obj, "encounter_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireEncounterOwner(ctx, userID, eid); err != nil {
		return nil, err
	}
	limit := 100
	if rawV, ok := obj["limit"]; ok {
		var l int
		if err := json.Unmarshal(rawV, &l); err != nil || l < 1 {
			return nil, fmt.Errorf("limit must be a positive integer")
		}
		limit = clampMCPLimit(l)
	}
	rows, err := db.DB.QueryContext(ctx, `SELECT id, encounter_id, name, count, cr, xp, ac, hp, initiative_mod, source, notes, compendium_monster_id FROM encounter_monsters WHERE encounter_id = ? ORDER BY id LIMIT ?`, eid, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query encounter monsters")
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		m, err := scanEncounterMonster(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to read encounter monsters")
		}
		items = append(items, m)
	}
	return map[string]any{"encounter_id": eid, "monsters": items, "count": len(items)}, nil
}

func wdUpdateEncounterMonster(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	var eid int64
	if err := db.DB.QueryRowContext(ctx, `SELECT encounter_id FROM encounter_monsters WHERE id = ?`, id).Scan(&eid); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("encounter monster %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query encounter monster")
	}
	if err := wdRequireEncounterOwner(ctx, userID, eid); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "count", "cr", "xp", "ac", "hp", "initiative_mod", "source", "notes"); err != nil {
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
	for _, k := range []string{"cr", "source", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"count", "xp", "ac", "hp", "initiative_mod"} {
		if rawV, ok := obj[k]; ok {
			var n int
			if err := json.Unmarshal(rawV, &n); err != nil {
				return nil, fmt.Errorf("%s must be an integer", k)
			}
			if k == "count" && n < 1 {
				return nil, fmt.Errorf("count must be at least 1")
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE encounter_monsters SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update encounter monster")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteEncounterMonster(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var eid int64
	if err := db.DB.QueryRowContext(ctx, `SELECT encounter_id FROM encounter_monsters WHERE id = ?`, id).Scan(&eid); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("encounter monster %d not found", id)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query encounter monster")
	}
	if err := wdRequireEncounterOwner(ctx, userID, eid); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM encounter_monsters WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete encounter monster")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdGetOneShot(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotAccess(ctx, userID, id); err != nil {
		return nil, err
	}
	var a mcpOneShotAdventure
	var mini int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT id, user_id, COALESCE(campaign_id,0), title, premise, hook, template, estimated_minutes, difficulty, notes, COALESCE(is_mini_campaign,0), COALESCE(sort_order,0), created_at, updated_at FROM oneshot_adventures WHERE id = ?`, id).
		Scan(&a.ID, &a.UserID, &a.CampaignID, &a.Title, &a.Premise, &a.Hook, &a.Template, &a.EstimatedMinutes, &a.Difficulty, &a.Notes, &mini, &a.SortOrder, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, fmt.Errorf("one-shot adventure %d not found", id)
	}
	a.IsMiniCampaign = mini == 1
	acts := make([]map[string]any, 0)
	rows, err := db.DB.QueryContext(ctx, `SELECT id, number, title, description, estimated_minutes, COALESCE(notes,''), COALESCE(sort_order,0) FROM oneshot_acts WHERE adventure_id = ? ORDER BY sort_order, number, id`, id)
	if err != nil {
		return nil, fmt.Errorf("failed to query acts")
	}
	defer rows.Close()
	for rows.Next() {
		var aid int64
		var number, mins, sortOrder int
		var title, desc, notes string
		if err := rows.Scan(&aid, &number, &title, &desc, &mins, &notes, &sortOrder); err != nil {
			return nil, fmt.Errorf("failed to read acts")
		}
		scenes := make([]map[string]any, 0)
		srows, err := db.DB.QueryContext(ctx, `SELECT id, number, title, description, scene_type, estimated_minutes, COALESCE(notes,''), COALESCE(sort_order,0) FROM oneshot_scenes WHERE act_id = ? ORDER BY sort_order, number, id`, aid)
		if err == nil {
			for srows.Next() {
				var sid int64
				var snum, smins, ssort int
				var stitle, sdesc, stype, snotes string
				if srows.Scan(&sid, &snum, &stitle, &sdesc, &stype, &smins, &snotes, &ssort) == nil {
					scenes = append(scenes, map[string]any{"id": sid, "number": snum, "title": stitle, "description": sdesc, "scene_type": stype, "estimated_minutes": smins, "notes": snotes, "sort_order": ssort})
				}
			}
			srows.Close()
		}
		acts = append(acts, map[string]any{"id": aid, "number": number, "title": title, "description": desc, "estimated_minutes": mins, "notes": notes, "sort_order": sortOrder, "scenes": scenes})
	}
	clues := make([]map[string]any, 0)
	if crows, err := db.DB.QueryContext(ctx, `SELECT id, title, description, clue_type, is_red_herring, is_revealed, sort_order, notes FROM clues WHERE adventure_id = ? ORDER BY sort_order, id`, id); err == nil {
		for crows.Next() {
			var cid int64
			var red, rev, so int
			var title, desc, ctype, notes string
			if crows.Scan(&cid, &title, &desc, &ctype, &red, &rev, &so, &notes) == nil {
				clues = append(clues, map[string]any{"id": cid, "title": title, "description": desc, "clue_type": ctype, "is_red_herring": red == 1, "is_revealed": rev == 1, "sort_order": so, "notes": notes})
			}
		}
		crows.Close()
	}
	checklist := make([]map[string]any, 0)
	if krows, err := db.DB.QueryContext(ctx, `SELECT id, item, category, is_checked, sort_order FROM prep_checklist WHERE adventure_id = ? ORDER BY sort_order, id`, id); err == nil {
		for krows.Next() {
			var kid int64
			var checked, so int
			var item, cat string
			if krows.Scan(&kid, &item, &cat, &checked, &so) == nil {
				checklist = append(checklist, map[string]any{"id": kid, "item": item, "category": cat, "is_checked": checked == 1, "sort_order": so})
			}
		}
		krows.Close()
	}
	return map[string]any{"adventure": a, "acts": acts, "clues": clues, "checklist": checklist}, nil
}

func wdUpdateOneShot(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "premise", "hook", "template", "estimated_minutes", "difficulty", "notes", "is_mini_campaign"); err != nil {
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
	for _, k := range []string{"premise", "hook", "template", "difficulty", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if rawV, ok := obj["estimated_minutes"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil || n < 1 {
			return nil, fmt.Errorf("estimated_minutes must be a positive integer")
		}
		sets, vals = append(sets, "estimated_minutes = ?"), append(vals, n)
	}
	if rawV, ok := obj["is_mini_campaign"]; ok {
		var b bool
		if err := json.Unmarshal(rawV, &b); err != nil {
			return nil, fmt.Errorf("is_mini_campaign must be a boolean")
		}
		iv := 0
		if b {
			iv = 1
		}
		sets, vals = append(sets, "is_mini_campaign = ?"), append(vals, iv)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpSQLNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE oneshot_adventures SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update one-shot adventure")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteOneShot(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotAccess(ctx, userID, id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM oneshot_adventures WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete one-shot adventure")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdCreateOneShotAct(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "number", "title", "description", "estimated_minutes"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	number := 1
	if rawV, ok := obj["number"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil || n < 1 {
			return nil, fmt.Errorf("number must be a positive integer")
		}
		number = n
	} else {
		_ = db.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(number),0)+1 FROM oneshot_acts WHERE adventure_id = ?`, aid).Scan(&number)
	}
	title, _, err := mcpObjStr(obj, "title")
	if err != nil {
		return nil, err
	}
	desc, _, err := mcpObjStr(obj, "description")
	if err != nil {
		return nil, err
	}
	mins := 30
	if rawV, ok := obj["estimated_minutes"]; ok {
		if err := json.Unmarshal(rawV, &mins); err != nil || mins < 0 {
			return nil, fmt.Errorf("estimated_minutes must be a non-negative integer")
		}
	}
	res, err := db.DB.ExecContext(ctx, `INSERT INTO oneshot_acts(adventure_id, number, title, description, estimated_minutes, sort_order) VALUES(?,?,?,?,?,?)`, aid, number, title, desc, mins, number)
	if err != nil {
		return nil, fmt.Errorf("failed to create act")
	}
	actID, _ := res.LastInsertId()
	return map[string]any{"id": actID, "adventure_id": aid, "number": number, "title": title, "description": desc, "estimated_minutes": mins}, nil
}

func wdUpdateOneShotAct(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_acts", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "number", "title", "description", "estimated_minutes", "notes"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"title", "description", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"number", "estimated_minutes"} {
		if rawV, ok := obj[k]; ok {
			var n int
			if err := json.Unmarshal(rawV, &n); err != nil || n < 0 || (k == "number" && n < 1) {
				return nil, fmt.Errorf("%s is out of range", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE oneshot_acts SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update act")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteOneShotAct(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_acts", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM oneshot_acts WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete act")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdCreateOneShotScene(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "act_id", "number", "title", "description", "scene_type", "estimated_minutes", "notes"); err != nil {
		return nil, err
	}
	actID, _, err := mcpObjInt(obj, "act_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_acts", actID); err != nil {
		return nil, err
	}
	number := 1
	if rawV, ok := obj["number"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil || n < 1 {
			return nil, fmt.Errorf("number must be a positive integer")
		}
		number = n
	} else {
		_ = db.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(number),0)+1 FROM oneshot_scenes WHERE act_id = ?`, actID).Scan(&number)
	}
	title, _, _ := mcpObjStr(obj, "title")
	desc, _, _ := mcpObjStr(obj, "description")
	sceneType, _, _ := mcpObjStr(obj, "scene_type")
	if sceneType == "" {
		sceneType = "roleplay"
	}
	notes, _, _ := mcpObjStr(obj, "notes")
	mins := 15
	if rawV, ok := obj["estimated_minutes"]; ok {
		if err := json.Unmarshal(rawV, &mins); err != nil || mins < 0 {
			return nil, fmt.Errorf("estimated_minutes must be a non-negative integer")
		}
	}
	res, err := db.DB.ExecContext(ctx, `INSERT INTO oneshot_scenes(act_id, number, title, description, scene_type, estimated_minutes, notes, sort_order) VALUES(?,?,?,?,?,?,?,?)`,
		actID, number, title, desc, sceneType, mins, notes, number)
	if err != nil {
		return nil, fmt.Errorf("failed to create scene")
	}
	sid, _ := res.LastInsertId()
	return map[string]any{"id": sid, "act_id": actID, "number": number, "title": title, "description": desc, "scene_type": sceneType, "estimated_minutes": mins, "notes": notes}, nil
}

func wdUpdateOneShotScene(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_scenes", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "number", "title", "description", "scene_type", "estimated_minutes", "notes"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"title", "description", "scene_type", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"number", "estimated_minutes"} {
		if rawV, ok := obj[k]; ok {
			var n int
			if err := json.Unmarshal(rawV, &n); err != nil || n < 0 || (k == "number" && n < 1) {
				return nil, fmt.Errorf("%s is out of range", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE oneshot_scenes SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update scene")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteOneShotScene(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_scenes", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM oneshot_scenes WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete scene")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}
