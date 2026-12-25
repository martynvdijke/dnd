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

func crLinkCharacterCompendium(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var kind string
	if rawV, ok := obj["kind"]; ok {
		if err := json.Unmarshal(rawV, &kind); err != nil {
			return nil, fmt.Errorf("kind must be a string")
		}
	}
	var compID int64
	if rawV, ok := obj["compendium_id"]; ok {
		if err := json.Unmarshal(rawV, &compID); err != nil || compID <= 0 {
			return nil, fmt.Errorf("compendium_id must be a positive integer")
		}
	}
	var targetID int64
	if rawV, ok := obj["target_id"]; ok {
		if err := json.Unmarshal(rawV, &targetID); err != nil || targetID <= 0 {
			return nil, fmt.Errorf("target_id must be a positive integer")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "kind", "compendium_id", "target_id":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	switch kind {
	case "race":
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_races WHERE id = ?`, compID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium race %d not found", compID)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET compendium_race_id = ? WHERE id = ?`, compID, ch.ID); err != nil {
			return nil, fmt.Errorf("failed to link race")
		}
	case "class":
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_classes WHERE id = ?`, compID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium class %d not found", compID)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET compendium_class_id = ? WHERE id = ?`, compID, ch.ID); err != nil {
			return nil, fmt.Errorf("failed to link class")
		}
	case "background":
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_backgrounds WHERE id = ?`, compID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium background %d not found", compID)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE characters SET compendium_background_id = ? WHERE id = ?`, compID, ch.ID); err != nil {
			return nil, fmt.Errorf("failed to link background")
		}
	case "spell":
		if targetID <= 0 {
			return nil, fmt.Errorf("target_id (character spell ID) is required for kind spell")
		}
		var ownerChar int64
		if err := db.DB.QueryRowContext(ctx, `SELECT character_id FROM spells WHERE id = ?`, targetID).Scan(&ownerChar); err != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("spell %d not found on this character", targetID)
		}
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_spells WHERE id = ?`, compID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium spell %d not found", compID)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE spells SET compendium_spell_id = ? WHERE id = ?`, compID, targetID); err != nil {
			return nil, fmt.Errorf("failed to link spell")
		}
	case "equipment":
		if targetID <= 0 {
			return nil, fmt.Errorf("target_id (inventory item ID) is required for kind equipment")
		}
		var ownerChar int64
		if err := db.DB.QueryRowContext(ctx, `SELECT character_id FROM inventory WHERE id = ?`, targetID).Scan(&ownerChar); err != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("inventory item %d not found on this character", targetID)
		}
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_equipment WHERE id = ?`, compID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium equipment %d not found", compID)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE inventory SET compendium_equipment_id = ? WHERE id = ?`, compID, targetID); err != nil {
			return nil, fmt.Errorf("failed to link equipment")
		}
	case "feature":
		if targetID <= 0 {
			return nil, fmt.Errorf("target_id (character feature ID) is required for kind feature")
		}
		var ownerChar int64
		if err := db.DB.QueryRowContext(ctx, `SELECT character_id FROM character_features WHERE id = ?`, targetID).Scan(&ownerChar); err != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("feature %d not found on this character", targetID)
		}
		var cnt int
		if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM compendium_entries WHERE id = ?`, compID).Scan(&cnt); err != nil || cnt == 0 {
			return nil, fmt.Errorf("compendium entry %d not found", compID)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE character_features SET compendium_entry_id = ? WHERE id = ?`, compID, targetID); err != nil {
			return nil, fmt.Errorf("failed to link feature")
		}
	default:
		return nil, fmt.Errorf("kind must be race, class, background, spell, equipment, or feature")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "kind": kind, "compendium_id": compID, "target_id": targetID}, nil
}

func crUnlinkCharacterCompendium(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var kind string
	if rawV, ok := obj["kind"]; ok {
		if err := json.Unmarshal(rawV, &kind); err != nil {
			return nil, fmt.Errorf("kind must be a string")
		}
	}
	var targetID int64
	if rawV, ok := obj["target_id"]; ok {
		if err := json.Unmarshal(rawV, &targetID); err != nil || targetID <= 0 {
			return nil, fmt.Errorf("target_id must be a positive integer")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "kind", "target_id":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	switch kind {
	case "race":
		_, err = db.DB.ExecContext(ctx, `UPDATE characters SET compendium_race_id = NULL WHERE id = ?`, ch.ID)
	case "class":
		_, err = db.DB.ExecContext(ctx, `UPDATE characters SET compendium_class_id = NULL WHERE id = ?`, ch.ID)
	case "background":
		_, err = db.DB.ExecContext(ctx, `UPDATE characters SET compendium_background_id = NULL WHERE id = ?`, ch.ID)
	case "spell":
		var ownerChar int64
		if e := db.DB.QueryRowContext(ctx, `SELECT character_id FROM spells WHERE id = ?`, targetID).Scan(&ownerChar); e != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("spell %d not found on this character", targetID)
		}
		_, err = db.DB.ExecContext(ctx, `UPDATE spells SET compendium_spell_id = NULL WHERE id = ?`, targetID)
	case "equipment":
		var ownerChar int64
		if e := db.DB.QueryRowContext(ctx, `SELECT character_id FROM inventory WHERE id = ?`, targetID).Scan(&ownerChar); e != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("inventory item %d not found on this character", targetID)
		}
		_, err = db.DB.ExecContext(ctx, `UPDATE inventory SET compendium_equipment_id = NULL WHERE id = ?`, targetID)
	case "feature":
		var ownerChar int64
		if e := db.DB.QueryRowContext(ctx, `SELECT character_id FROM character_features WHERE id = ?`, targetID).Scan(&ownerChar); e != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("feature %d not found on this character", targetID)
		}
		_, err = db.DB.ExecContext(ctx, `UPDATE character_features SET compendium_entry_id = NULL WHERE id = ?`, targetID)
	default:
		return nil, fmt.Errorf("kind must be race, class, background, spell, equipment, or feature")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to unlink compendium entry")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "character_id": ch.ID, "kind": kind, "target_id": targetID}, nil
}

func crLinkCharacterLocation(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var locID int64
	if rawV, ok := obj["location_id"]; ok {
		if err := json.Unmarshal(rawV, &locID); err != nil || locID <= 0 {
			return nil, fmt.Errorf("location_id must be a positive integer")
		}
	} else {
		return nil, fmt.Errorf("location_id is required")
	}
	relationship := "visited"
	if rawV, ok := obj["relationship"]; ok {
		if err := json.Unmarshal(rawV, &relationship); err != nil {
			return nil, fmt.Errorf("relationship must be a string")
		}
		switch relationship {
		case "current", "hometown", "visited", "headquarters", "quest", "other":
		default:
			return nil, fmt.Errorf("relationship must be current, hometown, visited, headquarters, quest, or other")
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
		case "character_id", "character", "location_id", "relationship", "notes":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	var cnt int
	if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations WHERE id = ? AND user_id = ?`, locID, userID).Scan(&cnt); err != nil || cnt == 0 {
		return nil, fmt.Errorf("location %d not found", locID)
	}
	var linkID int64
	err = db.DB.QueryRowContext(ctx, `SELECT id FROM character_locations WHERE character_id = ? AND location_id = ?`, ch.ID, locID).Scan(&linkID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := db.DB.ExecContext(ctx, `INSERT INTO character_locations(character_id, location_id, relationship, notes) VALUES(?,?,?,?)`, ch.ID, locID, relationship, notes)
		if err != nil {
			return nil, fmt.Errorf("failed to link location")
		}
		linkID, _ = res.LastInsertId()
	} else if err != nil {
		return nil, fmt.Errorf("failed to link location")
	} else {
		if _, err := db.DB.ExecContext(ctx, `UPDATE character_locations SET relationship = ?, notes = ? WHERE id = ?`, relationship, notes, linkID); err != nil {
			return nil, fmt.Errorf("failed to link location")
		}
	}
	return map[string]any{"ok": true, "character_id": ch.ID, "location_id": locID, "relationship": relationship, "notes": notes, "id": linkID}, nil
}

func crLinkCharacterNPC(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var npcID int64
	if rawV, ok := obj["npc_id"]; ok {
		if err := json.Unmarshal(rawV, &npcID); err != nil || npcID <= 0 {
			return nil, fmt.Errorf("npc_id must be a positive integer")
		}
	} else {
		return nil, fmt.Errorf("npc_id is required")
	}
	relationship := "acquaintance"
	if rawV, ok := obj["relationship"]; ok {
		if err := json.Unmarshal(rawV, &relationship); err != nil {
			return nil, fmt.Errorf("relationship must be a string")
		}
		switch relationship {
		case "ally", "enemy", "family", "contact", "acquaintance", "pet", "deity", "other":
		default:
			return nil, fmt.Errorf("relationship must be ally, enemy, family, contact, acquaintance, pet, deity, or other")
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
		case "character_id", "character", "npc_id", "relationship", "notes":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	var cnt int
	if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM npcs WHERE id = ? AND user_id = ?`, npcID, userID).Scan(&cnt); err != nil || cnt == 0 {
		return nil, fmt.Errorf("npc %d not found", npcID)
	}
	var linkID int64
	err = db.DB.QueryRowContext(ctx, `SELECT id FROM character_npcs WHERE character_id = ? AND npc_id = ?`, ch.ID, npcID).Scan(&linkID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := db.DB.ExecContext(ctx, `INSERT INTO character_npcs(character_id, npc_id, relationship, notes) VALUES(?,?,?,?)`, ch.ID, npcID, relationship, notes)
		if err != nil {
			return nil, fmt.Errorf("failed to link npc")
		}
		linkID, _ = res.LastInsertId()
	} else if err != nil {
		return nil, fmt.Errorf("failed to link npc")
	} else if _, err := db.DB.ExecContext(ctx, `UPDATE character_npcs SET relationship = ?, notes = ? WHERE id = ?`, relationship, notes, linkID); err != nil {
		return nil, fmt.Errorf("failed to link npc")
	}
	return map[string]any{"ok": true, "id": linkID, "character_id": ch.ID, "npc_id": npcID, "relationship": relationship, "notes": notes}, nil
}

func crLogNPCInteraction(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	var npcID int64
	if rawV, ok := obj["npc_id"]; ok {
		if err := json.Unmarshal(rawV, &npcID); err != nil || npcID <= 0 {
			return nil, fmt.Errorf("npc_id must be a positive integer")
		}
	} else {
		return nil, fmt.Errorf("npc_id is required")
	}
	var notes string
	if rawV, ok := obj["notes"]; ok {
		if err := json.Unmarshal(rawV, &notes); err != nil || strings.TrimSpace(notes) == "" {
			return nil, fmt.Errorf("notes must be a non-empty string")
		}
	} else {
		return nil, fmt.Errorf("notes is required")
	}
	for k := range obj {
		if k != "npc_id" && k != "notes" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	var owner int64
	if err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM npcs WHERE id = ?`, npcID).Scan(&owner); err != nil || owner != userID {
		return nil, fmt.Errorf("npc %d not found", npcID)
	}
	entry := fmt.Sprintf("[%s] %s", mcpSQLNow(), notes)
	if _, err := db.DB.ExecContext(ctx, `UPDATE npcs SET notes = CASE WHEN notes = '' THEN ? ELSE notes || char(10) || ? END WHERE id = ?`, entry, entry, npcID); err != nil {
		return nil, fmt.Errorf("failed to log npc interaction")
	}
	return map[string]any{"ok": true, "npc_id": npcID, "entry": entry}, nil
}

func crRecoverCharacterResources(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var restType string
	if rawV, ok := obj["rest_type"]; ok {
		_ = json.Unmarshal(rawV, &restType)
	}
	if restType != "short" && restType != "long" {
		return nil, fmt.Errorf("rest_type must be short or long")
	}
	for k := range obj {
		if k != "character_id" && k != "character" && k != "rest_type" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	var errExec error
	if restType == "long" {
		_, errExec = db.DB.ExecContext(ctx, `UPDATE character_resources SET current = max WHERE character_id = ?`, ch.ID)
		_, _ = db.DB.ExecContext(ctx, `UPDATE character_spellcasting SET slots_1_used=0, slots_2_used=0, slots_3_used=0, slots_4_used=0, slots_5_used=0, slots_6_used=0, slots_7_used=0, slots_8_used=0, slots_9_used=0 WHERE character_id = ?`, ch.ID)
	} else {
		_, errExec = db.DB.ExecContext(ctx, `UPDATE character_resources SET current = MIN(max, current + short_rest_recovery) WHERE character_id = ?`, ch.ID)
	}
	if errExec != nil {
		return nil, fmt.Errorf("failed to recover resources")
	}
	return map[string]any{"ok": true, "character_id": ch.ID, "rest_type": restType}, nil
}

func crAdvanceDowntime(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	var id int64
	if rawV, ok := obj["id"]; ok {
		if err := json.Unmarshal(rawV, &id); err != nil || id <= 0 {
			return nil, fmt.Errorf("id must be a positive integer")
		}
	} else {
		return nil, fmt.Errorf("id is required")
	}
	for k := range obj {
		if k != "id" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	exists, _, _, err := mcpEntityRowScope(ctx, userID, mcpEntitySpecs["downtime_activity"], id)
	if err != nil {
		return nil, fmt.Errorf("failed to check access")
	}
	if !exists {
		return nil, fmt.Errorf("downtime activity %d not found or access denied", id)
	}
	var required, completed int
	var status string
	if err := db.DB.QueryRowContext(ctx, `SELECT days_required, days_completed, status FROM downtime_activities WHERE id = ?`, id).Scan(&required, &completed, &status); err != nil {
		return nil, fmt.Errorf("downtime activity %d not found", id)
	}
	if status != "in-progress" {
		return nil, fmt.Errorf("downtime activity is not in progress")
	}
	completed++
	if completed >= required && required > 0 {
		status = "complete"
	}
	now := mcpSQLNow()
	if _, err := db.DB.ExecContext(ctx, `UPDATE downtime_activities SET days_completed = ?, status = ?, updated_at = ? WHERE id = ?`, completed, status, now, id); err != nil {
		return nil, fmt.Errorf("failed to advance downtime")
	}
	return map[string]any{"ok": true, "id": id, "days_completed": completed, "days_required": required, "status": status}, nil
}

func crBatchPrepareSpells(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var spellIDs []int64
	if rawV, ok := obj["spell_ids"]; ok {
		if err := json.Unmarshal(rawV, &spellIDs); err != nil || len(spellIDs) == 0 {
			return nil, fmt.Errorf("spell_ids must be a non-empty array of integers")
		}
	} else {
		return nil, fmt.Errorf("spell_ids is required")
	}
	prepared := true
	if rawV, ok := obj["prepared"]; ok {
		if err := json.Unmarshal(rawV, &prepared); err != nil {
			return nil, fmt.Errorf("prepared must be a boolean")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "spell_ids", "prepared":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	pv := 0
	if prepared {
		pv = 1
	}
	updated := 0
	for _, sid := range spellIDs {
		if sid <= 0 {
			return nil, fmt.Errorf("spell_ids must contain positive integers")
		}
		var ownerChar int64
		if err := db.DB.QueryRowContext(ctx, `SELECT character_id FROM spells WHERE id = ?`, sid).Scan(&ownerChar); err != nil || ownerChar != ch.ID {
			return nil, fmt.Errorf("spell %d not found on this character", sid)
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE spells SET prepared = ? WHERE id = ?`, pv, sid); err != nil {
			return nil, fmt.Errorf("failed to update spell %d", sid)
		}
		updated++
	}
	return map[string]any{"ok": true, "character_id": ch.ID, "updated": updated, "prepared": prepared}, nil
}

func crCreateCharacterClass(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var class string
	if rawV, ok := obj["class"]; ok {
		if err := json.Unmarshal(rawV, &class); err != nil || strings.TrimSpace(class) == "" {
			return nil, fmt.Errorf("class is required")
		}
	} else {
		return nil, fmt.Errorf("class is required")
	}
	subclass := ""
	level := 1
	hitDice := "d10"
	if rawV, ok := obj["subclass"]; ok {
		if err := json.Unmarshal(rawV, &subclass); err != nil {
			return nil, fmt.Errorf("subclass must be a string")
		}
	}
	if rawV, ok := obj["level"]; ok {
		if err := json.Unmarshal(rawV, &level); err != nil || level < 1 || level > 20 {
			return nil, fmt.Errorf("level must be between 1 and 20")
		}
	}
	if rawV, ok := obj["hit_dice"]; ok {
		if err := json.Unmarshal(rawV, &hitDice); err != nil {
			return nil, fmt.Errorf("hit_dice must be a string")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "class", "subclass", "level", "hit_dice":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	res, err := db.DB.ExecContext(ctx, `INSERT INTO character_classes(character_id, class, subclass, level, hit_dice) VALUES(?,?,?,?,?)`,
		ch.ID, strings.TrimSpace(class), subclass, level, hitDice)
	if err != nil {
		return nil, fmt.Errorf("failed to create character class")
	}
	cid, _ := res.LastInsertId()
	return map[string]any{"id": cid, "character_id": ch.ID, "class": class, "subclass": subclass, "level": level, "hit_dice": hitDice}, nil
}

func crCreateCharacterProficiency(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var profType string
	if rawV, ok := obj["type"]; ok {
		if err := json.Unmarshal(rawV, &profType); err != nil {
			return nil, fmt.Errorf("type must be a string")
		}
	}
	if profType == "" {
		profType = "skill"
	}
	switch profType {
	case "skill", "save", "tool", "weapon", "armor", "language", "other":
	default:
		return nil, fmt.Errorf("type must be skill, save, tool, weapon, armor, language, or other")
	}
	var profName string
	if rawV, ok := obj["name"]; ok {
		if err := json.Unmarshal(rawV, &profName); err != nil || strings.TrimSpace(profName) == "" {
			return nil, fmt.Errorf("name is required")
		}
	} else {
		return nil, fmt.Errorf("name is required")
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "type", "name":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	res, err := db.DB.ExecContext(ctx, `INSERT INTO character_proficiencies(character_id, type, name) VALUES(?,?,?)`, ch.ID, profType, strings.TrimSpace(profName))
	if err != nil {
		return nil, fmt.Errorf("failed to create proficiency")
	}
	pid, _ := res.LastInsertId()
	return map[string]any{"id": pid, "character_id": ch.ID, "type": profType, "name": profName}, nil
}

func crCreateCharacterCrafting(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	var recipeID int64
	var recipeName string
	var totalHours float64
	var dc int
	if rawV, ok := obj["recipe_id"]; ok {
		if err := json.Unmarshal(rawV, &recipeID); err != nil || recipeID <= 0 {
			return nil, fmt.Errorf("recipe_id must be a positive integer")
		}
		var rName string
		var rHours float64
		var rDC int
		if err := db.DB.QueryRowContext(ctx, `SELECT name, crafting_time_hours, difficulty_dc FROM crafting_recipes WHERE id = ? AND (user_id IS NULL OR user_id = ?)`, recipeID, userID).Scan(&rName, &rHours, &rDC); err != nil {
			return nil, fmt.Errorf("crafting recipe %d not found", recipeID)
		}
		recipeName, totalHours, dc = rName, rHours, rDC
	}
	projName := recipeName
	if rawV, ok := obj["name"]; ok {
		if err := json.Unmarshal(rawV, &projName); err != nil {
			return nil, fmt.Errorf("name must be a string")
		}
	}
	if strings.TrimSpace(projName) == "" {
		return nil, fmt.Errorf("name is required")
	}
	if rawV, ok := obj["total_hours_required"]; ok {
		if err := json.Unmarshal(rawV, &totalHours); err != nil || totalHours < 0 {
			return nil, fmt.Errorf("total_hours_required must be a non-negative number")
		}
	}
	if totalHours == 0 {
		totalHours = 1
	}
	if rawV, ok := obj["dc"]; ok {
		if err := json.Unmarshal(rawV, &dc); err != nil || dc < 0 {
			return nil, fmt.Errorf("dc must be a non-negative integer")
		}
	}
	if dc == 0 {
		dc = 10
	}
	notes := ""
	if rawV, ok := obj["notes"]; ok {
		if err := json.Unmarshal(rawV, &notes); err != nil {
			return nil, fmt.Errorf("notes must be a string")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "recipe_id", "name", "total_hours_required", "dc", "notes":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	var recipeArg any
	if recipeID > 0 {
		recipeArg = recipeID
	}
	res, err := db.DB.ExecContext(ctx,
		`INSERT INTO character_crafting(character_id, recipe_id, name, progress_hours, total_hours_required, dc, status, materials_allocated, notes, started_at) VALUES(?,?,?,0,?,?,'in-progress','[]',?,?)`,
		ch.ID, recipeArg, strings.TrimSpace(projName), totalHours, dc, notes, mcpSQLNow())
	if err != nil {
		return nil, fmt.Errorf("failed to create crafting project")
	}
	cid, _ := res.LastInsertId()
	return map[string]any{"id": cid, "character_id": ch.ID, "recipe_id": recipeID, "name": projName, "progress_hours": 0, "total_hours_required": totalHours, "dc": dc, "status": "in-progress", "materials_allocated": "[]", "notes": notes}, nil
}

func crListCharacterCrafting(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	limit := 100
	if rawV, ok := obj["limit"]; ok {
		var l int
		if err := json.Unmarshal(rawV, &l); err != nil || l < 1 {
			return nil, fmt.Errorf("limit must be a positive integer")
		}
		limit = clampMCPLimit(l)
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "limit":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id, character_id, COALESCE(recipe_id,0), name, progress_hours, total_hours_required, dc, status, materials_allocated, notes, started_at
		 FROM character_crafting WHERE character_id = ? ORDER BY id LIMIT ?`, ch.ID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query crafting projects")
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var pid, cid, rid int64
		var rname, status, mats, notes, started string
		var progress, total float64
		var dc int
		if err := rows.Scan(&pid, &cid, &rid, &rname, &progress, &total, &dc, &status, &mats, &notes, &started); err != nil {
			return nil, fmt.Errorf("failed to read crafting projects")
		}
		items = append(items, map[string]any{
			"id": pid, "character_id": cid, "recipe_id": rid, "name": rname,
			"progress_hours": progress, "total_hours_required": total, "dc": dc,
			"status": status, "materials_allocated": mats, "notes": notes, "started_at": started,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read crafting projects")
	}
	return map[string]any{"character_id": ch.ID, "crafting": items, "count": len(items)}, nil
}

func crSaveCharacterLevelPlan(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	target := 20
	if rawV, ok := obj["target_level"]; ok {
		if err := json.Unmarshal(rawV, &target); err != nil || target < 1 || target > 20 {
			return nil, fmt.Errorf("target_level must be between 1 and 20")
		}
	}
	planData := "[]"
	if rawV, ok := obj["plan_data"]; ok {
		if err := json.Unmarshal(rawV, &planData); err != nil {
			return nil, fmt.Errorf("plan_data must be a string")
		}
		if !json.Valid([]byte(planData)) {
			return nil, fmt.Errorf("plan_data must be valid JSON")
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
		case "character_id", "character", "target_level", "plan_data", "notes":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	now := mcpSQLNow()
	_, err = db.DB.ExecContext(ctx,
		`INSERT INTO level_up_plans(character_id, target_level, plan_data, notes, created_at, updated_at) VALUES(?,?,?,?,?,?)
		 ON CONFLICT(character_id) DO UPDATE SET target_level=excluded.target_level, plan_data=excluded.plan_data, notes=excluded.notes, updated_at=excluded.updated_at`,
		ch.ID, target, planData, notes, now, now)
	if err != nil {
		// no unique constraint on character_id: replace existing rows
		if _, err2 := db.DB.ExecContext(ctx, `DELETE FROM level_up_plans WHERE character_id = ?`, ch.ID); err2 != nil {
			return nil, fmt.Errorf("failed to save level plan")
		}
		if _, err2 := db.DB.ExecContext(ctx, `INSERT INTO level_up_plans(character_id, target_level, plan_data, notes, created_at, updated_at) VALUES(?,?,?,?,?,?)`, ch.ID, target, planData, notes, now, now); err2 != nil {
			return nil, fmt.Errorf("failed to save level plan")
		}
	}
	var pid int64
	_ = db.DB.QueryRowContext(ctx, `SELECT id FROM level_up_plans WHERE character_id = ? ORDER BY id DESC LIMIT 1`, ch.ID).Scan(&pid)
	return map[string]any{"ok": true, "id": pid, "character_id": ch.ID, "target_level": target, "plan_data": planData, "notes": notes}, nil
}

func crTickConditions(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	amount := 1
	if rawV, ok := obj["amount"]; ok {
		if err := json.Unmarshal(rawV, &amount); err != nil || amount < 1 {
			return nil, fmt.Errorf("amount must be a positive integer")
		}
	}
	for k := range obj {
		switch k {
		case "character_id", "character", "amount":
		default:
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	// decrement timed conditions, then expire any that reached zero
	if _, err := db.DB.ExecContext(ctx,
		`UPDATE character_conditions SET duration = duration - ? WHERE character_id = ? AND duration_type != 'permanent' AND duration > 0`,
		amount, ch.ID); err != nil {
		return nil, fmt.Errorf("failed to tick conditions")
	}
	res, err := db.DB.ExecContext(ctx,
		`DELETE FROM character_conditions WHERE character_id = ? AND duration_type != 'permanent' AND duration <= 0`, ch.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to expire conditions")
	}
	expired, _ := res.RowsAffected()
	return map[string]any{"ok": true, "character_id": ch.ID, "expired": expired, "amount": amount}, nil
}

func crGetConditionTypes(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if len(obj) > 0 {
		return nil, fmt.Errorf("unknown field %q", firstMapKey(obj))
	}
	return map[string]any{
		"types":          []string{"blinded", "charmed", "deafened", "exhaustion", "frightened", "grappled", "incapacitated", "invisible", "paralyzed", "petrified", "poisoned", "prone", "restrained", "stunned", "unconscious", "concentration", "other"},
		"duration_types": []string{"round", "minute", "hour", "day", "permanent"},
	}, nil
}

func firstMapKey(m map[string]json.RawMessage) string {
	for k := range m {
		return k
	}
	return ""
}

func crGetConditionSummary(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	charIDs := []int64{}
	if _, okID := obj["character_id"]; okID {
		id, name, err := mcpCharArgIDAlt(obj)
		if err != nil {
			return nil, err
		}
		ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
		if err != nil {
			return nil, err
		}
		charIDs = []int64{ch.ID}
	} else if _, okName := obj["character"]; okName {
		id, name, err := mcpCharArgIDAlt(obj)
		if err != nil {
			return nil, err
		}
		ch, err := mcpResolveCharacterForEdit(ctx, userID, id, name)
		if err != nil {
			return nil, err
		}
		charIDs = []int64{ch.ID}
	} else {
		chars, err := db.Client.Character.Query().All(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to query characters")
		}
		for _, ch := range chars {
			ok, _ := canEditCharacterForUser(ctx, userID, ch)
			if ok {
				charIDs = append(charIDs, ch.ID)
			}
		}
	}
	for k := range obj {
		if k != "character_id" && k != "character" {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	summary := map[string]int{}
	total := 0
	for _, cid := range charIDs {
		rows, err := db.DB.QueryContext(ctx, `SELECT type, COUNT(*) FROM character_conditions WHERE character_id = ? GROUP BY type`, cid)
		if err != nil {
			return nil, fmt.Errorf("failed to summarize conditions")
		}
		for rows.Next() {
			var typ string
			var n int
			if err := rows.Scan(&typ, &n); err == nil {
				summary[typ] += n
				total += n
			}
		}
		rows.Close()
	}
	return map[string]any{"summary": summary, "total": total}, nil
}

var _ = sql.ErrNoRows
