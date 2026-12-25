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

func wdCreateSceneDialog(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "scene_id", "sort_order", "speaker", "dialog_text", "dm_notes", "player_handout", "condition"); err != nil {
		return nil, err
	}
	sid, _, err := mcpObjInt(obj, "scene_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_scenes", sid); err != nil {
		return nil, err
	}
	sortOrder := 0
	if rawV, ok := obj["sort_order"]; ok {
		if err := json.Unmarshal(rawV, &sortOrder); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
	}
	speaker, _, _ := mcpObjStr(obj, "speaker")
	dialog, _, _ := mcpObjStr(obj, "dialog_text")
	dmNotes, _, _ := mcpObjStr(obj, "dm_notes")
	handout, _, _ := mcpObjStr(obj, "player_handout")
	cond, _, _ := mcpObjStr(obj, "condition")
	res, err := db.DB.ExecContext(ctx, `INSERT INTO oneshot_scene_dialogs(scene_id, sort_order, speaker, dialog_text, dm_notes, player_handout, condition) VALUES(?,?,?,?,?,?,?)`,
		sid, sortOrder, speaker, dialog, dmNotes, handout, cond)
	if err != nil {
		return nil, fmt.Errorf("failed to create scene dialog")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "scene_id": sid, "sort_order": sortOrder, "speaker": speaker, "dialog_text": dialog, "dm_notes": dmNotes, "player_handout": handout, "condition": cond}, nil
}

func wdUpdateSceneDialog(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_scene_dialogs", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "sort_order", "speaker", "dialog_text", "dm_notes", "player_handout", "condition"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"speaker", "dialog_text", "dm_notes", "player_handout", "condition"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if rawV, ok := obj["sort_order"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
		sets, vals = append(sets, "sort_order = ?"), append(vals, n)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE oneshot_scene_dialogs SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update scene dialog")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteSceneDialog(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_scene_dialogs", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM oneshot_scene_dialogs WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete scene dialog")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdCreateClue(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "title", "description", "clue_type", "is_red_herring", "sort_order", "notes"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	title, _, err := mcpObjStr(obj, "title")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("title is required")
	}
	desc, _, _ := mcpObjStr(obj, "description")
	ctype := "direct"
	if v, ok, err := mcpObjStr(obj, "clue_type"); err != nil {
		return nil, err
	} else if ok {
		ctype = v
	}
	switch ctype {
	case "direct", "witness", "object", "location":
	default:
		return nil, fmt.Errorf("clue_type must be direct, witness, object, or location")
	}
	red := 0
	if rawV, ok := obj["is_red_herring"]; ok {
		var b bool
		if err := json.Unmarshal(rawV, &b); err != nil {
			return nil, fmt.Errorf("is_red_herring must be a boolean")
		}
		if b {
			red = 1
		}
	}
	so := 0
	if rawV, ok := obj["sort_order"]; ok {
		if err := json.Unmarshal(rawV, &so); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
	}
	notes, _, _ := mcpObjStr(obj, "notes")
	res, err := db.DB.ExecContext(ctx, `INSERT INTO clues(adventure_id, title, description, clue_type, is_red_herring, sort_order, notes) VALUES(?,?,?,?,?,?,?)`,
		aid, strings.TrimSpace(title), desc, ctype, red, so, notes)
	if err != nil {
		return nil, fmt.Errorf("failed to create clue")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "adventure_id": aid, "title": title, "description": desc, "clue_type": ctype, "is_red_herring": red == 1, "is_revealed": false, "sort_order": so, "notes": notes}, nil
}

func wdUpdateClue(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "clues", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "description", "clue_type", "is_red_herring", "is_revealed", "sort_order", "notes"); err != nil {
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
	if v, ok, err := mcpObjStr(obj, "clue_type"); err != nil {
		return nil, err
	} else if ok {
		switch v {
		case "direct", "witness", "object", "location":
		default:
			return nil, fmt.Errorf("clue_type must be direct, witness, object, or location")
		}
		sets, vals = append(sets, "clue_type = ?"), append(vals, v)
	}
	for _, k := range []string{"is_red_herring", "is_revealed"} {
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
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpSQLNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE clues SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update clue")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteClue(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "clues", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM clues WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete clue")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdSetClueRevealed(revealed bool) mcpWriteHandler {
	return func(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
		if err := wdRequireOneShotChild(ctx, userID, "clues", id); err != nil {
			return nil, err
		}
		iv := 0
		if revealed {
			iv = 1
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE clues SET is_revealed = ?, updated_at = ? WHERE id = ?`, iv, mcpSQLNow(), id); err != nil {
			return nil, fmt.Errorf("failed to update clue visibility")
		}
		return map[string]any{"ok": true, "id": id, "is_revealed": revealed}, nil
	}
}

func wdCreateChecklistItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "item", "category", "sort_order"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	item, _, err := mcpObjStr(obj, "item")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(item) == "" {
		return nil, fmt.Errorf("item is required")
	}
	category := "general"
	if v, ok, err := mcpObjStr(obj, "category"); err != nil {
		return nil, err
	} else if ok && strings.TrimSpace(v) != "" {
		category = v
	}
	so := 0
	if rawV, ok := obj["sort_order"]; ok {
		if err := json.Unmarshal(rawV, &so); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
	}
	res, err := db.DB.ExecContext(ctx, `INSERT INTO prep_checklist(adventure_id, item, category, sort_order) VALUES(?,?,?,?)`, aid, strings.TrimSpace(item), category, so)
	if err != nil {
		return nil, fmt.Errorf("failed to create checklist item")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "adventure_id": aid, "item": item, "category": category, "is_checked": false, "sort_order": so}, nil
}

func wdUpdateChecklistItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "prep_checklist", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "item", "category", "is_checked", "sort_order"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"item", "category"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if rawV, ok := obj["is_checked"]; ok {
		var b bool
		if err := json.Unmarshal(rawV, &b); err != nil {
			return nil, fmt.Errorf("is_checked must be a boolean")
		}
		iv := 0
		if b {
			iv = 1
		}
		sets, vals = append(sets, "is_checked = ?"), append(vals, iv)
	}
	if rawV, ok := obj["sort_order"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil {
			return nil, fmt.Errorf("sort_order must be an integer")
		}
		sets, vals = append(sets, "sort_order = ?"), append(vals, n)
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE prep_checklist SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update checklist item")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdToggleChecklistItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", false)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, fmt.Errorf("id is required")
	}
	if err := wdRequireOneShotChild(ctx, userID, "prep_checklist", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "is_checked"); err != nil {
		return nil, err
	}
	var checked int
	if rawV, ok := obj["is_checked"]; ok {
		var b bool
		if err := json.Unmarshal(rawV, &b); err != nil {
			return nil, fmt.Errorf("is_checked must be a boolean")
		}
		if b {
			checked = 1
		}
	} else {
		if err := db.DB.QueryRowContext(ctx, `SELECT COALESCE(is_checked,0) FROM prep_checklist WHERE id = ?`, id).Scan(&checked); err != nil {
			return nil, fmt.Errorf("checklist item not found")
		}
		if checked == 1 {
			checked = 0
		} else {
			checked = 1
		}
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE prep_checklist SET is_checked = ? WHERE id = ?`, checked, id); err != nil {
		return nil, fmt.Errorf("failed to toggle checklist item")
	}
	return map[string]any{"ok": true, "id": id, "is_checked": checked == 1}, nil
}

func wdDeleteChecklistItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "prep_checklist", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM prep_checklist WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete checklist item")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdCreateDMNote(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "title", "content"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	title, _, _ := mcpObjStr(obj, "title")
	content, _, _ := mcpObjStr(obj, "content")
	now := mcpSQLNow()
	res, err := db.DB.ExecContext(ctx, `INSERT INTO dm_notes(adventure_id, user_id, title, content, created_at, updated_at) VALUES(?,?,?,?,?,?)`, aid, userID, title, content, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create dm note")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "adventure_id": aid, "title": title, "content": content}, nil
}

func wdUpdateDMNote(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "dm_notes", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "title", "content"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"title", "content"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	sets, vals = append(sets, "updated_at = ?"), append(vals, mcpSQLNow(), id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE dm_notes SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update dm note")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteDMNote(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "dm_notes", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM dm_notes WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete dm note")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdCreateOneShotItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "name", "description", "category", "quantity", "weight", "price_gp", "is_magical", "attunement", "notes"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	name, _, err := mcpObjStr(obj, "name")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	desc, _, _ := mcpObjStr(obj, "description")
	cat := "gear"
	if v, ok, err := mcpObjStr(obj, "category"); err != nil {
		return nil, err
	} else if ok && v != "" {
		cat = v
	}
	qty := 1
	if rawV, ok := obj["quantity"]; ok {
		if err := json.Unmarshal(rawV, &qty); err != nil || qty < 0 {
			return nil, fmt.Errorf("quantity must be a non-negative integer")
		}
	}
	weight, price := 0.0, 0.0
	if rawV, ok := obj["weight"]; ok {
		if err := json.Unmarshal(rawV, &weight); err != nil || weight < 0 {
			return nil, fmt.Errorf("weight must be a non-negative number")
		}
	}
	if rawV, ok := obj["price_gp"]; ok {
		if err := json.Unmarshal(rawV, &price); err != nil || price < 0 {
			return nil, fmt.Errorf("price_gp must be a non-negative number")
		}
	}
	mag, att := 0, 0
	if rawV, ok := obj["is_magical"]; ok {
		var b bool
		if err := json.Unmarshal(rawV, &b); err != nil {
			return nil, fmt.Errorf("is_magical must be a boolean")
		}
		if b {
			mag = 1
		}
	}
	if rawV, ok := obj["attunement"]; ok {
		var b bool
		if err := json.Unmarshal(rawV, &b); err != nil {
			return nil, fmt.Errorf("attunement must be a boolean")
		}
		if b {
			att = 1
		}
	}
	notes, _, _ := mcpObjStr(obj, "notes")
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO oneshot_items(adventure_id, name, description, category, quantity, weight, price_gp, is_magical, attunement, notes) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		aid, strings.TrimSpace(name), desc, cat, qty, weight, price, mag, att, notes)
	if err != nil {
		return nil, fmt.Errorf("failed to create one-shot item")
	}
	id, _ := res.LastInsertId()
	return map[string]any{"id": id, "adventure_id": aid, "name": name, "description": desc, "category": cat, "quantity": qty, "weight": weight, "price_gp": price, "is_magical": mag == 1, "attunement": att == 1, "notes": notes}, nil
}

func wdUpdateOneShotItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_items", id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "description", "category", "quantity", "weight", "price_gp", "is_magical", "attunement", "notes"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"name", "description", "category", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			if k == "name" && strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("name cannot be empty")
			}
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"quantity", "weight", "price_gp"} {
		if rawV, ok := obj[k]; ok {
			var n float64
			if err := json.Unmarshal(rawV, &n); err != nil || n < 0 {
				return nil, fmt.Errorf("%s must be a non-negative number", k)
			}
			if k == "quantity" {
				sets, vals = append(sets, k+" = ?"), append(vals, int(n))
			} else {
				sets, vals = append(sets, k+" = ?"), append(vals, n)
			}
		}
	}
	for _, k := range []string{"is_magical", "attunement"} {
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
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE oneshot_items SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update one-shot item")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteOneShotItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireOneShotChild(ctx, userID, "oneshot_items", id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM oneshot_items WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete one-shot item")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdLinkOneShotCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "character_id", "role", "notes"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	if _, err := mcpResolveCharacterForEdit(ctx, userID, cid, ""); err != nil {
		// allow if character is in a campaign the user is a member of
		inCamp := 0
		_ = db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_characters cc JOIN campaigns c ON c.id = cc.campaign_id WHERE cc.character_id = ? AND (c.user_id = ? OR EXISTS (SELECT 1 FROM campaign_members cm WHERE cm.campaign_id = c.id AND cm.user_id = ?))`, cid, userID, userID).Scan(&inCamp)
		if inCamp == 0 {
			return nil, fmt.Errorf("character %d not found or access denied", cid)
		}
	}
	role, _, _ := mcpObjStr(obj, "role")
	notes, _, _ := mcpObjStr(obj, "notes")
	var linkID int64
	err = db.DB.QueryRowContext(ctx, `SELECT id FROM oneshot_player_characters WHERE adventure_id = ? AND character_id = ?`, aid, cid).Scan(&linkID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := db.DB.ExecContext(ctx, `INSERT INTO oneshot_player_characters(adventure_id, character_id, role, notes) VALUES(?,?,?,?)`, aid, cid, role, notes)
		if err != nil {
			return nil, fmt.Errorf("failed to link character")
		}
		linkID, _ = res.LastInsertId()
	} else if err != nil {
		return nil, fmt.Errorf("failed to link character")
	} else if _, err := db.DB.ExecContext(ctx, `UPDATE oneshot_player_characters SET role = ?, notes = ? WHERE id = ?`, role, notes, linkID); err != nil {
		return nil, fmt.Errorf("failed to link character")
	}
	return map[string]any{"ok": true, "id": linkID, "adventure_id": aid, "character_id": cid, "role": role, "notes": notes}, nil
}

func wdUnlinkOneShotCharacter(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "adventure_id", "character_id"); err != nil {
		return nil, err
	}
	aid, _, err := mcpObjInt(obj, "adventure_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireOneShotAccess(ctx, userID, aid); err != nil {
		return nil, err
	}
	cid, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM oneshot_player_characters WHERE adventure_id = ? AND character_id = ?`, aid, cid)
	if err != nil {
		return nil, fmt.Errorf("failed to unlink character")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, fmt.Errorf("character link not found")
	}
	return map[string]any{"ok": true, "adventure_id": aid, "character_id": cid, "removed": true}, nil
}

var _ = sql.ErrNoRows
var _ = errors.Is
