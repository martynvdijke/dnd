package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"villum/db"
)

func wdShopItemMap(scanner interface{ Scan(dest ...any) error }) (map[string]any, error) {
	var id, shopID, qty int64
	var name, cat, desc, notes, rarity string
	var price, weight float64
	var mag, att int
	var comp sql.NullInt64
	if err := scanner.Scan(&id, &shopID, &name, &cat, &price, &qty, &desc, &mag, &att, &notes, &weight, &rarity, &comp); err != nil {
		return nil, err
	}
	m := map[string]any{
		"id": id, "shop_id": shopID, "item_name": name, "category": cat, "price_gp": price,
		"quantity_available": qty, "description": desc, "is_magical": mag == 1,
		"attunement_required": att == 1, "notes": notes, "weight": weight, "item_rarity": rarity,
	}
	if comp.Valid {
		m["compendium_equipment_id"] = comp.Int64
	}
	return m, nil
}

func wdRequireShopOwner(ctx context.Context, userID, shopID int64) error {
	var owner int64
	if err := db.DB.QueryRowContext(ctx, `SELECT user_id FROM shops WHERE id = ?`, shopID).Scan(&owner); errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("shop %d not found", shopID)
	} else if err != nil {
		return fmt.Errorf("failed to query shop")
	}
	admin, err := isAdminUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to check access")
	}
	if owner != userID && !admin {
		return fmt.Errorf("shop %d not found", shopID)
	}
	return nil
}

func wdListShopItems(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "shop_id", "limit"); err != nil {
		return nil, err
	}
	shopID, _, err := mcpObjInt(obj, "shop_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireShopOwner(ctx, userID, shopID); err != nil {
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
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id, shop_id, item_name, category, price_gp, quantity_available, description, is_magical, attunement_required, notes, COALESCE(weight,0), COALESCE(item_rarity,''), compendium_equipment_id
		 FROM shop_items WHERE shop_id = ? ORDER BY item_name, id LIMIT ?`, shopID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query shop items")
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		m, err := wdShopItemMap(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to read shop items")
		}
		items = append(items, m)
	}
	return map[string]any{"shop_id": shopID, "items": items, "count": len(items)}, nil
}

func wdUpdateShop(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireShopOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "description", "markup_percent", "markup_buy_percent", "location_id"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"name", "description"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			if k == "name" && strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("name cannot be empty")
			}
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	for _, k := range []string{"markup_percent", "markup_buy_percent"} {
		if rawV, ok := obj[k]; ok {
			var n float64
			if err := json.Unmarshal(rawV, &n); err != nil || n < 0 || n > 10000 {
				return nil, fmt.Errorf("%s must be between 0 and 10000", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	if rawV, ok := obj["location_id"]; ok {
		if strings.TrimSpace(string(rawV)) == "null" {
			sets, vals = append(sets, "location_id = NULL"), nil
		} else {
			var lid int64
			if err := json.Unmarshal(rawV, &lid); err != nil || lid <= 0 {
				return nil, fmt.Errorf("location_id must be a positive integer")
			}
			var cnt int
			if err := db.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations WHERE id = ? AND user_id = ?`, lid, userID).Scan(&cnt); err != nil || cnt == 0 {
				return nil, fmt.Errorf("location %d not found", lid)
			}
			sets, vals = append(sets, "location_id = ?"), append(vals, lid)
		}
	}
	if len(sets) == 0 {
		return nil, fmt.Errorf("provide at least one field to update")
	}
	vals = append(vals, id)
	if _, err := db.DB.ExecContext(ctx, "UPDATE shops SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update shop")
	}
	s, err := scanShop(db.DB.QueryRowContext(ctx, "SELECT "+shopColumns+" "+shopFrom+" WHERE s.id = ?", id))
	if err != nil {
		return map[string]any{"ok": true, "id": id}, nil
	}
	return s, nil
}

func wdDeleteShop(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if err := wdRequireShopOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM shop_items WHERE shop_id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete shop items")
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM shop_transactions WHERE shop_id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete shop transactions")
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM shops WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete shop")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdRequireShopItemOwner(ctx context.Context, userID, itemID int64) (int64, error) {
	var shopID int64
	if err := db.DB.QueryRowContext(ctx, `SELECT shop_id FROM shop_items WHERE id = ?`, itemID).Scan(&shopID); errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("shop item %d not found", itemID)
	} else if err != nil {
		return 0, fmt.Errorf("failed to query shop item")
	}
	if err := wdRequireShopOwner(ctx, userID, shopID); err != nil {
		return 0, err
	}
	return shopID, nil
}

func wdUpdateShopItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	if _, err := wdRequireShopItemOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "item_name", "category", "price_gp", "quantity_available", "description", "is_magical", "attunement_required", "notes", "weight", "item_rarity"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"item_name", "category", "description", "notes", "item_rarity"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			if k == "item_name" && strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("item_name cannot be empty")
			}
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if rawV, ok := obj["price_gp"]; ok {
		var n float64
		if err := json.Unmarshal(rawV, &n); err != nil || n < 0 {
			return nil, fmt.Errorf("price_gp must be a non-negative number")
		}
		sets, vals = append(sets, "price_gp = ?"), append(vals, n)
	}
	if rawV, ok := obj["weight"]; ok {
		var n float64
		if err := json.Unmarshal(rawV, &n); err != nil || n < 0 {
			return nil, fmt.Errorf("weight must be a non-negative number")
		}
		sets, vals = append(sets, "weight = ?"), append(vals, n)
	}
	if rawV, ok := obj["quantity_available"]; ok {
		var n int
		if err := json.Unmarshal(rawV, &n); err != nil || n < -1 {
			return nil, fmt.Errorf("quantity_available must be -1 or greater")
		}
		sets, vals = append(sets, "quantity_available = ?"), append(vals, n)
	}
	for _, k := range []string{"is_magical", "attunement_required"} {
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
	if _, err := db.DB.ExecContext(ctx, "UPDATE shop_items SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update shop item")
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteShopItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if _, err := wdRequireShopItemOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM shop_items WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete shop item")
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdUnlinkShopItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	if _, err := wdRequireShopItemOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE shop_items SET compendium_equipment_id = NULL WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to unlink shop item")
	}
	return map[string]any{"ok": true, "id": id, "unlinked": true}, nil
}

func wdBuyShopItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "shop_id", "item_id", "character_id", "quantity"); err != nil {
		return nil, err
	}
	shopID, _, err := mcpObjInt(obj, "shop_id", true)
	if err != nil {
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
	qty := 1
	if rawV, ok := obj["quantity"]; ok {
		if err := json.Unmarshal(rawV, &qty); err != nil || qty < 1 {
			return nil, fmt.Errorf("quantity must be a positive integer")
		}
	}
	if err := wdRequireShopOwner(ctx, userID, shopID); err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, charID, "")
	if err != nil {
		return nil, err
	}
	var sName string
	var markup float64
	if err := db.DB.QueryRowContext(ctx, `SELECT name, markup_percent FROM shops WHERE id = ?`, shopID).Scan(&sName, &markup); err != nil {
		return nil, fmt.Errorf("shop %d not found", shopID)
	}
	var itemName string
	var price float64
	var avail int
	if err := db.DB.QueryRowContext(ctx, `SELECT item_name, price_gp, quantity_available FROM shop_items WHERE id = ? AND shop_id = ?`, itemID, shopID).Scan(&itemName, &price, &avail); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("shop item %d not found", itemID)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query shop item")
	}
	if avail != -1 && avail < qty {
		return nil, fmt.Errorf("only %d available", avail)
	}
	unit := price * markup / 100.0
	if markup == 0 {
		unit = price
	}
	cost := unit * float64(qty)
	var gp int
	_ = db.DB.QueryRowContext(ctx, `SELECT COALESCE(gp,0) FROM character_currency WHERE character_id = ?`, ch.ID).Scan(&gp)
	if float64(gp) < cost {
		return nil, fmt.Errorf("insufficient gold: need %.2f gp, have %d gp", cost, gp)
	}
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to buy item")
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO character_currency(character_id, gp) VALUES(?,0)`, ch.ID); err != nil {
		_ = err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE character_currency SET gp = gp - ? WHERE character_id = ?`, int(cost), ch.ID); err != nil {
		return nil, fmt.Errorf("failed to deduct gold")
	}
	if avail != -1 {
		if _, err := tx.ExecContext(ctx, `UPDATE shop_items SET quantity_available = quantity_available - ? WHERE id = ?`, qty, itemID); err != nil {
			return nil, fmt.Errorf("failed to update stock")
		}
	}
	var invID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM inventory WHERE character_id = ? AND name = ? LIMIT 1`, ch.ID, itemName).Scan(&invID); err == nil && invID > 0 {
		if _, err := tx.ExecContext(ctx, `UPDATE inventory SET quantity = quantity + ? WHERE id = ?`, qty, invID); err != nil {
			return nil, fmt.Errorf("failed to update inventory")
		}
	} else {
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory(character_id, name, quantity, category, description) SELECT ?, item_name, ?, category, description FROM shop_items WHERE id = ?`, ch.ID, qty, itemID); err != nil {
			return nil, fmt.Errorf("failed to add to inventory")
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO shop_transactions(shop_id, character_id, item_name, quantity, price_gp, transaction_type) VALUES(?,?,?,?,?,'buy')`,
		shopID, ch.ID, itemName, qty, cost); err != nil {
		return nil, fmt.Errorf("failed to record transaction")
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to buy item")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "shop_id": shopID, "item_id": itemID, "character_id": ch.ID, "item_name": itemName, "quantity": qty, "cost_gp": cost, "gp_remaining": gp - int(cost)}, nil
}

func wdSellShopItem(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "shop_id", "character_id", "item_name", "quantity", "price_gp"); err != nil {
		return nil, err
	}
	shopID, _, err := mcpObjInt(obj, "shop_id", true)
	if err != nil {
		return nil, err
	}
	charID, _, err := mcpObjInt(obj, "character_id", true)
	if err != nil {
		return nil, err
	}
	itemName, _, err := mcpObjStr(obj, "item_name")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(itemName) == "" {
		return nil, fmt.Errorf("item_name is required")
	}
	qty := 1
	if rawV, ok := obj["quantity"]; ok {
		if err := json.Unmarshal(rawV, &qty); err != nil || qty < 1 {
			return nil, fmt.Errorf("quantity must be a positive integer")
		}
	}
	if err := wdRequireShopOwner(ctx, userID, shopID); err != nil {
		return nil, err
	}
	ch, err := mcpResolveCharacterForEdit(ctx, userID, charID, "")
	if err != nil {
		return nil, err
	}
	var markupBuy float64
	_ = db.DB.QueryRowContext(ctx, `SELECT markup_buy_percent FROM shops WHERE id = ?`, shopID).Scan(&markupBuy)
	pricePer := 0.0
	if rawV, ok := obj["price_gp"]; ok {
		if err := json.Unmarshal(rawV, &pricePer); err != nil || pricePer < 0 {
			return nil, fmt.Errorf("price_gp must be a non-negative number")
		}
	}
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to sell item")
	}
	defer func() { _ = tx.Rollback() }()
	var invID int64
	var invQty int
	if err := tx.QueryRowContext(ctx, `SELECT id, quantity FROM inventory WHERE character_id = ? AND name = ? LIMIT 1`, ch.ID, itemName).Scan(&invID, &invQty); errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("item %q not found in character inventory", itemName)
	} else if err != nil {
		return nil, fmt.Errorf("failed to query inventory")
	}
	if invQty < qty {
		return nil, fmt.Errorf("character has only %d of %q", invQty, itemName)
	}
	if pricePer == 0 {
		var itemPrice float64
		if err := tx.QueryRowContext(ctx, `SELECT price_gp FROM shop_items WHERE shop_id = ? AND item_name = ? LIMIT 1`, shopID, itemName).Scan(&itemPrice); err == nil {
			pricePer = itemPrice * markupBuy / 100.0
			if pricePer == 0 {
				pricePer = itemPrice
			}
		}
	}
	total := pricePer * float64(qty)
	if invQty == qty {
		if _, err := tx.ExecContext(ctx, `DELETE FROM inventory WHERE id = ?`, invID); err != nil {
			return nil, fmt.Errorf("failed to update inventory")
		}
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE inventory SET quantity = quantity - ? WHERE id = ?`, qty, invID); err != nil {
			return nil, fmt.Errorf("failed to update inventory")
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO character_currency(character_id, gp) VALUES(?,0)`, ch.ID); err != nil {
		_ = err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE character_currency SET gp = gp + ? WHERE character_id = ?`, int(total), ch.ID); err != nil {
		return nil, fmt.Errorf("failed to credit gold")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO shop_transactions(shop_id, character_id, item_name, quantity, price_gp, transaction_type) VALUES(?,?,?,?,?,'sell')`,
		shopID, ch.ID, itemName, qty, total); err != nil {
		return nil, fmt.Errorf("failed to record transaction")
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to sell item")
	}
	SendCharacterUpdate(ch.ID)
	return map[string]any{"ok": true, "shop_id": shopID, "character_id": ch.ID, "item_name": itemName, "quantity": qty, "paid_gp": total}, nil
}

func wdListShopTransactions(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "shop_id", "limit"); err != nil {
		return nil, err
	}
	shopID, _, err := mcpObjInt(obj, "shop_id", true)
	if err != nil {
		return nil, err
	}
	if err := wdRequireShopOwner(ctx, userID, shopID); err != nil {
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
	rows, err := db.DB.QueryContext(ctx, `SELECT id, shop_id, character_id, item_name, quantity, price_gp, transaction_type, timestamp FROM shop_transactions WHERE shop_id = ? ORDER BY timestamp DESC, id DESC LIMIT ?`, shopID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query transactions")
	}
	defer rows.Close()
	items := make([]ShopTransaction, 0)
	for rows.Next() {
		var t ShopTransaction
		if err := rows.Scan(&t.ID, &t.ShopID, &t.CharacterID, &t.ItemName, &t.Quantity, &t.PriceGP, &t.TransactionType, &t.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to read transactions")
		}
		items = append(items, t)
	}
	return map[string]any{"shop_id": shopID, "transactions": items, "count": len(items)}, nil
}

// ─── Combat ──────────────────────────────────────────────────────────────

func wdCombatEntryAccess(ctx context.Context, userID, id int64) (campaignID, characterID int64, ok bool, err error) {
	var camp, char sql.NullInt64
	err = db.DB.QueryRowContext(ctx, `SELECT campaign_id, character_id FROM combat_entries WHERE id = ?`, id).Scan(&camp, &char)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, err
	}
	if camp.Valid && camp.Int64 > 0 {
		campaignID = camp.Int64
		member, err := isCampaignMemberForUser(ctx, userID, campaignID)
		if err != nil {
			return 0, 0, false, err
		}
		if member {
			return campaignID, characterID, true, nil
		}
	}
	if char.Valid && char.Int64 > 0 {
		characterID = char.Int64
		ch, err := db.Client.Character.Get(ctx, characterID)
		if err == nil {
			allowed, err := canEditCharacterForUser(ctx, userID, ch)
			if err != nil {
				return 0, 0, false, err
			}
			if allowed {
				return campaignID, characterID, true, nil
			}
		}
	}
	return campaignID, characterID, false, nil
}

func wdUpdateCombatEntry(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	campID, _, ok, err := wdCombatEntryAccess(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to check access")
	}
	if !ok {
		return nil, fmt.Errorf("combat entry %d not found or access denied", id)
	}
	if err := mcpCheckOnlyKeys(obj, "id", "name", "initiative_roll", "initiative_mod", "hp_max", "hp_current", "ac", "turn_order", "is_active", "condition_ids", "notes", "action_used", "bonus_action_used", "reaction_used", "movement_used", "movement_max"); err != nil {
		return nil, err
	}
	sets := []string{}
	vals := []any{}
	for _, k := range []string{"name", "notes"} {
		if v, ok, err := mcpObjStr(obj, k); err != nil {
			return nil, err
		} else if ok {
			if k == "name" && strings.TrimSpace(v) == "" {
				return nil, fmt.Errorf("name cannot be empty")
			}
			sets, vals = append(sets, k+" = ?"), append(vals, v)
		}
	}
	if rawV, ok := obj["condition_ids"]; ok {
		var ids []int64
		if err := json.Unmarshal(rawV, &ids); err != nil {
			rawStr := strings.TrimSpace(string(rawV))
			if strings.HasPrefix(rawStr, "\"") {
				var s string
				if err := json.Unmarshal(rawV, &s); err != nil {
					return nil, fmt.Errorf("condition_ids must be a JSON array of integers")
				}
				if err := json.Unmarshal([]byte(s), &ids); err != nil {
					return nil, fmt.Errorf("condition_ids must be a JSON array of integers")
				}
			} else {
				return nil, fmt.Errorf("condition_ids must be a JSON array of integers")
			}
		}
		for _, cid := range ids {
			if cid <= 0 {
				return nil, fmt.Errorf("condition_ids must contain positive ids")
			}
		}
		data, _ := json.Marshal(ids)
		sets, vals = append(sets, "condition_ids = ?"), append(vals, string(data))
	}
	for _, k := range []string{"initiative_roll", "initiative_mod", "hp_max", "hp_current", "ac", "turn_order", "movement_used", "movement_max"} {
		if rawV, ok := obj[k]; ok {
			var n int
			if err := json.Unmarshal(rawV, &n); err != nil {
				return nil, fmt.Errorf("%s must be an integer", k)
			}
			if (k == "hp_max" || k == "hp_current" || k == "ac" || k == "movement_used" || k == "movement_max") && n < 0 {
				return nil, fmt.Errorf("%s must not be negative", k)
			}
			sets, vals = append(sets, k+" = ?"), append(vals, n)
		}
	}
	for _, k := range []string{"is_active", "action_used", "bonus_action_used", "reaction_used"} {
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
	if _, err := db.DB.ExecContext(ctx, "UPDATE combat_entries SET "+strings.Join(sets, ", ")+" WHERE id = ?", vals...); err != nil {
		return nil, fmt.Errorf("failed to update combat entry")
	}
	if campID > 0 {
		SendCombatUpdate(campID)
	}
	return map[string]any{"ok": true, "id": id}, nil
}

func wdDeleteCombatEntry(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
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
	campID, _, ok, err := wdCombatEntryAccess(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to check access")
	}
	if !ok {
		return nil, fmt.Errorf("combat entry %d not found or access denied", id)
	}
	if _, err := db.DB.ExecContext(ctx, `DELETE FROM combat_entries WHERE id = ?`, id); err != nil {
		return nil, fmt.Errorf("failed to delete combat entry")
	}
	if campID > 0 {
		SendCombatUpdate(campID)
	}
	return map[string]any{"ok": true, "id": id, "deleted": true}, nil
}

func wdRollCombatInitiative(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "id"); err != nil {
		return nil, err
	}
	campID, hasCamp, err := mcpObjInt(obj, "campaign_id", false)
	if err != nil {
		return nil, err
	}
	var singleID int64
	if rawV, ok := obj["id"]; ok {
		if err := json.Unmarshal(rawV, &singleID); err != nil || singleID <= 0 {
			return nil, fmt.Errorf("id must be a positive integer")
		}
	}
	if !hasCamp && singleID == 0 {
		return nil, fmt.Errorf("provide campaign_id or id")
	}
	if singleID > 0 {
		campID, _, ok, err := wdCombatEntryAccess(ctx, userID, singleID)
		if err != nil || !ok {
			return nil, fmt.Errorf("combat entry %d not found or access denied", singleID)
		}
		_ = campID
	} else {
		if err := mcpRequireCampaignMember(ctx, userID, campID); err != nil {
			return nil, err
		}
	}
	query := "SELECT id, COALESCE(initiative_mod,0) FROM combat_entries WHERE is_active=1"
	args := []any{}
	if singleID > 0 {
		query += " AND id = ?"
		args = append(args, singleID)
	} else {
		query += " AND campaign_id = ?"
		args = append(args, campID)
	}
	rows, err := db.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query combat entries")
	}
	type roll struct {
		ID    int64 `json:"id"`
		Total int   `json:"total"`
	}
	rolls := make([]roll, 0)
	for rows.Next() {
		var id int64
		var mod int
		if err := rows.Scan(&id, &mod); err != nil {
			continue
		}
		d20 := rand.New(rand.NewSource(time.Now().UnixNano()+id)).Intn(20) + 1
		rolls = append(rolls, roll{ID: id, Total: d20 + mod})
	}
	rows.Close()
	for i := 1; i < len(rolls); i++ {
		for j := i; j > 0 && rolls[j].Total > rolls[j-1].Total; j-- {
			rolls[j], rolls[j-1] = rolls[j-1], rolls[j]
		}
	}
	for i, r := range rolls {
		if _, err := db.DB.ExecContext(ctx, `UPDATE combat_entries SET initiative_roll = ?, turn_order = ? WHERE id = ?`, r.Total, i+1, r.ID); err != nil {
			return nil, fmt.Errorf("failed to update initiative")
		}
	}
	if campID > 0 {
		SendCombatUpdate(campID)
	}
	return map[string]any{"ok": true, "entries": rolls}, nil
}

func wdClearCombat(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id"); err != nil {
		return nil, err
	}
	campID, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignMember(ctx, userID, campID); err != nil {
		return nil, err
	}
	res, err := db.DB.ExecContext(ctx, `DELETE FROM combat_entries WHERE campaign_id = ?`, campID)
	if err != nil {
		return nil, fmt.Errorf("failed to clear combat")
	}
	deleted, _ := res.RowsAffected()
	SendCombatUpdate(campID)
	return map[string]any{"ok": true, "campaign_id": campID, "deleted": deleted}, nil
}

func wdNextTurnCombat(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id"); err != nil {
		return nil, err
	}
	campID, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignMember(ctx, userID, campID); err != nil {
		return nil, err
	}
	var maxOrder int
	if err := db.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(turn_order),0) FROM combat_entries WHERE campaign_id = ? AND is_active = 1`, campID).Scan(&maxOrder); err != nil {
		return nil, fmt.Errorf("failed to query combat entries")
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE combat_entries SET turn_order = CASE WHEN turn_order >= ? THEN 0 ELSE turn_order + 1 END WHERE campaign_id = ? AND is_active = 1`, maxOrder, campID); err != nil {
		return nil, fmt.Errorf("failed to advance turn")
	}
	var curID int64
	var curName string
	var curChar sql.NullInt64
	if err := db.DB.QueryRowContext(ctx, `SELECT id, name, character_id FROM combat_entries WHERE campaign_id = ? AND is_active = 1 ORDER BY turn_order DESC, id DESC LIMIT 1`, campID).Scan(&curID, &curName, &curChar); err != nil {
		SendCombatUpdate(campID)
		return map[string]any{"ok": true, "current_entry": nil}, nil
	}
	if _, err := db.DB.ExecContext(ctx, `UPDATE combat_entries SET action_used=0, bonus_action_used=0, reaction_used=0, movement_used=0 WHERE id = ?`, curID); err != nil {
		return nil, fmt.Errorf("failed to reset action economy")
	}
	if curChar.Valid && curChar.Int64 > 0 {
		_, _ = db.DB.ExecContext(ctx, `UPDATE character_conditions SET duration = duration - 1 WHERE character_id = ? AND duration_type = 'round' AND duration > 0`, curChar.Int64)
		_, _ = db.DB.ExecContext(ctx, `DELETE FROM character_conditions WHERE character_id = ? AND duration_type = 'round' AND duration <= 0`, curChar.Int64)
	}
	SendCombatUpdate(campID)
	return map[string]any{"ok": true, "campaign_id": campID, "current_entry": map[string]any{"id": curID, "name": curName}}, nil
}

func wdGetCurrentTurn(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id"); err != nil {
		return nil, err
	}
	campID, _, err := mcpObjInt(obj, "campaign_id", true)
	if err != nil {
		return nil, err
	}
	if err := mcpRequireCampaignMember(ctx, userID, campID); err != nil {
		return nil, err
	}
	var id int64
	var name, ctype string
	var initRoll, hpCur, hpMax, ac, turnOrder int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT id, name, type, initiative_roll, hp_current, hp_max, ac, turn_order FROM combat_entries WHERE campaign_id = ? AND is_active = 1 ORDER BY turn_order DESC, id DESC LIMIT 1`, campID).
		Scan(&id, &name, &ctype, &initRoll, &hpCur, &hpMax, &ac, &turnOrder); err != nil {
		return map[string]any{"current": nil}, nil
	}
	return map[string]any{"current": map[string]any{"id": id, "name": name, "type": ctype, "initiative_roll": initRoll, "hp_current": hpCur, "hp_max": hpMax, "ac": ac, "turn_order": turnOrder}}, nil
}

func wdCombatAttack(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "attacker_name", "attack_bonus", "damage_dice", "damage_type"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	attacker, _, err := mcpObjStr(obj, "attacker_name")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(attacker) == "" {
		return nil, fmt.Errorf("attacker_name is required")
	}
	campID, _, ok, err := wdCombatEntryAccess(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to check access")
	}
	if !ok {
		return nil, fmt.Errorf("combat entry %d not found or access denied", id)
	}
	var targetName string
	var ac, hp int
	if err := db.DB.QueryRowContext(ctx, `SELECT name, ac, hp_current FROM combat_entries WHERE id = ?`, id).Scan(&targetName, &ac, &hp); err != nil {
		return nil, fmt.Errorf("combat entry %d not found", id)
	}
	attackBonus := 0
	if rawV, ok := obj["attack_bonus"]; ok {
		if err := json.Unmarshal(rawV, &attackBonus); err != nil {
			return nil, fmt.Errorf("attack_bonus must be an integer")
		}
	}
	dice := "1d6"
	if v, ok, err := mcpObjStr(obj, "damage_dice"); err != nil {
		return nil, err
	} else if ok && strings.TrimSpace(v) != "" {
		dice = v
	}
	dtype, _, _ := mcpObjStr(obj, "damage_type")
	pool := getDicePool()
	d20 := rand.New(rand.NewSource(time.Now().UnixNano())).Intn(20) + 1
	total := d20 + attackBonus
	hit := d20 == 20 || (d20 != 1 && total >= ac)
	crit := d20 == 20
	damage := 0
	rollTotal := total
	if hit {
		if res, err := pool.Roll(dice); err == nil {
			if n, err := strconv.Atoi(string(res.Total)); err == nil {
				damage = n
			}
		}
		if damage <= 0 {
			damage = 1
		}
		if crit {
			damage *= 2
		}
		newHP := hp - damage
		if newHP < 0 {
			newHP = 0
		}
		if _, err := db.DB.ExecContext(ctx, `UPDATE combat_entries SET hp_current = ? WHERE id = ?`, newHP, id); err != nil {
			return nil, fmt.Errorf("failed to apply damage")
		}
		hp = newHP
	}
	if campID > 0 {
		if _, err := db.DB.ExecContext(ctx,
			`INSERT INTO combat_log_entries(campaign_id, combat_entry_id, actor_name, action, target_name, damage, damage_type, roll_expression, roll_total, is_critical, description) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			campID, id, strings.TrimSpace(attacker), "attack", targetName, damage, dtype, dice, rollTotal, boolToInt(crit), ""); err != nil {
			log.Printf("mcp: combat_attack log: %v", err)
			return nil, fmt.Errorf("failed to log attack")
		}
	}
	if campID > 0 {
		SendCombatUpdate(campID)
	}
	return map[string]any{"ok": true, "target_id": id, "target_name": targetName, "d20": d20, "attack_total": total, "hit": hit, "critical": crit, "damage": damage, "target_hp": hp}, nil
}

func wdUpdateCombatEconomy(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "id", "action", "bonus_action", "reaction", "movement"); err != nil {
		return nil, err
	}
	id, _, err := mcpObjInt(obj, "id", true)
	if err != nil {
		return nil, err
	}
	campID, _, ok, err := wdCombatEntryAccess(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to check access")
	}
	if !ok {
		return nil, fmt.Errorf("combat entry %d not found or access denied", id)
	}
	var actionUsed, bonusUsed, reactionUsed, movementUsed, movementMax int
	if err := db.DB.QueryRowContext(ctx, `SELECT action_used, bonus_action_used, reaction_used, movement_used, movement_max FROM combat_entries WHERE id = ?`, id).
		Scan(&actionUsed, &bonusUsed, &reactionUsed, &movementUsed, &movementMax); err != nil {
		return nil, fmt.Errorf("combat entry not found")
	}
	action, _, _ := mcpObjBool(obj, "action")
	bonus, _, _ := mcpObjBool(obj, "bonus_action")
	reaction, _, _ := mcpObjBool(obj, "reaction")
	movement := 0
	if rawV, ok := obj["movement"]; ok {
		if err := json.Unmarshal(rawV, &movement); err != nil || movement < 0 {
			return nil, fmt.Errorf("movement must be a non-negative integer")
		}
	}
	if action && actionUsed == 1 {
		return nil, fmt.Errorf("action already used this turn")
	}
	if bonus && bonusUsed == 1 {
		return nil, fmt.Errorf("bonus action already used this turn")
	}
	if reaction && reactionUsed == 1 {
		return nil, fmt.Errorf("reaction already used this turn")
	}
	if movementUsed+movement > movementMax {
		return nil, fmt.Errorf("not enough movement remaining")
	}
	if action {
		actionUsed = 1
	}
	if bonus {
		bonusUsed = 1
	}
	if reaction {
		reactionUsed = 1
	}
	movementUsed += movement
	if _, err := db.DB.ExecContext(ctx, `UPDATE combat_entries SET action_used=?, bonus_action_used=?, reaction_used=?, movement_used=? WHERE id=?`, actionUsed, bonusUsed, reactionUsed, movementUsed, id); err != nil {
		return nil, fmt.Errorf("failed to update combat economy")
	}
	if campID > 0 {
		SendCombatUpdate(campID)
	}
	return map[string]any{"ok": true, "id": id, "action_used": actionUsed == 1, "bonus_action_used": bonusUsed == 1, "reaction_used": reactionUsed == 1, "movement_used": movementUsed, "movement_max": movementMax}, nil
}

func wdGetCombatLogStats(ctx context.Context, h *MCPHandler, userID int64, raw json.RawMessage) (any, error) {
	obj, err := mcpDecodeRawObject(raw)
	if err != nil {
		return nil, err
	}
	if err := mcpCheckOnlyKeys(obj, "campaign_id", "campaign"); err != nil {
		return nil, err
	}
	cid, hasCID, err := mcpObjInt(obj, "campaign_id", false)
	if err != nil {
		return nil, err
	}
	cname, _, err := mcpObjStr(obj, "campaign")
	if err != nil {
		return nil, err
	}
	ids, _, err := h.mcpCampaignScope(ctx, userID, cid, cname)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return map[string]any{"entries": 0, "total_damage": 0, "total_healing": 0, "critical_hits": 0, "by_actor": []any{}}, nil
	}
	query := `SELECT COUNT(*), COALESCE(SUM(damage),0), COALESCE(SUM(healing),0), COALESCE(SUM(is_critical),0) FROM combat_log_entries WHERE campaign_id IN (` + woPlaceholders(len(ids)) + `)`
	qargs := woArgs(ids)
	if hasCID {
		query += ` AND campaign_id = ?`
		qargs = append(qargs, cid)
	}
	var count, totalDamage, totalHealing, crits int64
	if err := db.DB.QueryRowContext(ctx, query, qargs...).Scan(&count, &totalDamage, &totalHealing, &crits); err != nil {
		return nil, fmt.Errorf("failed to aggregate combat log")
	}
	actorQuery := `SELECT actor_name, COUNT(*), COALESCE(SUM(damage),0) FROM combat_log_entries WHERE campaign_id IN (` + woPlaceholders(len(ids)) + `)`
	actorArgs := woArgs(ids)
	if hasCID {
		actorQuery += ` AND campaign_id = ?`
		actorArgs = append(actorArgs, cid)
	}
	actorQuery += ` GROUP BY actor_name ORDER BY SUM(damage) DESC, COUNT(*) DESC LIMIT 10`
	rows, err := db.DB.QueryContext(ctx, actorQuery, actorArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate combat log")
	}
	defer rows.Close()
	actors := make([]map[string]any, 0)
	for rows.Next() {
		var name string
		var n, dmg int64
		if err := rows.Scan(&name, &n, &dmg); err == nil {
			actors = append(actors, map[string]any{"actor_name": name, "actions": n, "damage": dmg})
		}
	}
	return map[string]any{"entries": count, "total_damage": totalDamage, "total_healing": totalHealing, "critical_hits": crits, "by_actor": actors}, nil
}
