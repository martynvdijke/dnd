package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/models"
)

var homebrewSources = []string{"homebrew", "srd"}
var homebrewSystems = []string{"dnd5e", "pf2e", "generic"}

// homebrewColumns is the per-table allowlist of columns clients may write.
// Column names are never taken straight from the request body: every key is
// looked up here before being interpolated into SQL, and values are always
// bound as parameters. `id` and `source` are intentionally absent — `id` is
// managed by the database and `source` is forced to 'homebrew'.
var homebrewColumns = map[string]map[string]bool{
	"races": {
		"name": true, "description": true, "speed": true, "size": true,
		"ability_bonuses": true, "traits": true, "languages": true,
		"source_page": true, "system": true, "category": true,
		"expansion": true, "publisher": true,
	},
	"classes": {
		"name": true, "description": true, "hit_die": true,
		"primary_ability": true, "saving_throws": true, "proficiencies": true,
		"spellcasting_ability": true, "source_page": true, "system": true,
		"category": true, "expansion": true, "publisher": true,
	},
	"spells": {
		"name": true, "level": true, "school": true, "casting_time": true,
		"range": true, "components": true, "duration": true,
		"description": true, "higher_levels": true, "classes": true,
		"source_page": true, "system": true, "publisher": true,
	},
	"feats": {
		"name": true, "description": true, "prerequisites": true,
		"source_page": true, "system": true,
	},
	"backgrounds": {
		"name": true, "description": true, "feature_name": true,
		"feature_description": true, "proficiencies": true, "source_page": true,
		"system": true, "category": true, "data_list": true,
		"data_bonds": true, "data_flaws": true, "data_ideals": true,
		"data_equipment": true, "data_starting_gold": true,
		"data_personality_traits": true, "publisher": true,
	},
	"equipment": {
		"name": true, "category": true, "cost": true, "weight": true,
		"description": true, "source_page": true, "system": true,
		"item_type": true, "item_rarity": true, "publisher": true,
	},
	"monsters": {
		"name": true, "type": true, "size": true, "ac": true, "hp": true,
		"str": true, "dex": true, "con": true, "int_": true, "wis": true,
		"cha": true, "cr": true, "is_full": true, "saves": true,
		"skills": true, "damage_vulnerabilities": true,
		"damage_resistances": true, "damage_immunities": true,
		"condition_immunities": true, "senses": true, "languages": true,
		"special_abilities": true, "actions": true, "legendary_actions": true,
		"description": true, "alignment": true, "expansion": true,
		"publisher": true,
	},
}

func isHomebrewType(t string) bool {
	_, ok := homebrewColumns[t]
	return ok
}

func homebrewTable(t string) string {
	return "compendium_" + t
}

func homebrewHasSystem(t string) bool {
	return homebrewColumns[t]["system"]
}

// homebrewColumn maps a client JSON key to an allowlisted column for the
// given content type. For monsters the stat abbreviation is accepted both as
// `int_` (the real column name) and `int` (the natural JSON spelling).
func homebrewColumn(contentType, key string) (string, bool) {
	if homebrewColumns[contentType][key] {
		return key, true
	}
	if contentType == "monsters" && key == "int" && homebrewColumns[contentType]["int_"] {
		return "int_", true
	}
	return "", false
}

// buildHomebrewValues validates the request payload against the per-type
// column allowlist and returns the column→value map to write. Unknown columns
// are rejected rather than silently ignored. `source` is always forced to
// 'homebrew'; `system` defaults to 'dnd5e' on create when the table has one.
func buildHomebrewValues(contentType string, data map[string]any, create bool) (map[string]any, error) {
	if data == nil {
		return nil, fmt.Errorf("invalid JSON body")
	}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	values := make(map[string]any, len(data)+1)
	for _, key := range keys {
		value := data[key]
		switch key {
		case "source":
			// Accepted for compatibility, but the value is ignored: homebrew
			// rows always carry source='homebrew'.
			continue
		case "name":
			name, ok := value.(string)
			if !ok || strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("name is required")
			}
			values["name"] = strings.TrimSpace(name)
			continue
		}

		col, ok := homebrewColumn(contentType, key)
		if !ok {
			return nil, fmt.Errorf("unknown column: %s", key)
		}
		if col == "system" {
			sys, ok := value.(string)
			if !ok || !isOneOf(sys, homebrewSystems) {
				return nil, fmt.Errorf("invalid system")
			}
			values[col] = sys
			continue
		}
		values[col] = value
	}

	if create {
		if _, ok := values["name"]; !ok {
			return nil, fmt.Errorf("name is required")
		}
	}
	values["source"] = "homebrew"
	if create && homebrewHasSystem(contentType) {
		if _, ok := values["system"]; !ok {
			values["system"] = "dnd5e"
		}
	}
	return values, nil
}

func isOneOf(v string, allowed []string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

type HomebrewRace struct {
	models.CompendiumRace
	IsHomebrew bool `json:"is_homebrew"`
}

// scanHomebrewRows drains rows into maps, adding is_homebrew=true so list and
// single-row responses share one shape.
func scanHomebrewRows(rows *sql.Rows) ([]map[string]any, error) {
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0)
	for rows.Next() {
		vals := make([]any, len(cols))
		valPtrs := make([]any, len(cols))
		for i := range cols {
			valPtrs[i] = &vals[i]
		}
		if err := rows.Scan(valPtrs...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols)+1)
		for i, col := range cols {
			if vals[i] != nil {
				row[col] = vals[i]
			}
		}
		row["is_homebrew"] = true
		out = append(out, row)
	}
	return out, rows.Err()
}

func getHomebrewRow(table string, id int64) (map[string]any, error) {
	rows, err := db.DB.Query("SELECT * FROM "+table+" WHERE id=? AND source='homebrew'", id)
	if err != nil {
		return nil, err
	}
	items, err := scanHomebrewRows(rows)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, sql.ErrNoRows
	}
	return items[0], nil
}

func ListHomebrewContent(c *gin.Context) {
	contentType := c.Param("type")
	if !isHomebrewType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type"})
		return
	}

	table := homebrewTable(contentType)
	rows, err := db.DB.Query("SELECT * FROM " + table + " WHERE source='homebrew' ORDER BY name")
	if err != nil {
		InternalError(c, err)
		return
	}
	out, err := scanHomebrewRows(rows)
	if err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func CreateHomebrewContent(c *gin.Context) {
	contentType := c.Param("type")
	if !isHomebrewType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type"})
		return
	}
	table := homebrewTable(contentType)

	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	values, err := buildHomebrewValues(contentType, data, true)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Static identifiers come from the allowlist; every value is a bound
	// parameter. Sorted columns keep the generated SQL deterministic.
	cols := make([]string, 0, len(values))
	for k := range values {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	args := make([]any, 0, len(cols))
	placeholders := make([]string, 0, len(cols))
	for _, col := range cols {
		args = append(args, values[col])
		placeholders = append(placeholders, "?")
	}

	query := "INSERT INTO " + table + "(" + strings.Join(cols, ",") + ") VALUES(" + strings.Join(placeholders, ",") + ")"
	result, err := db.DB.Exec(query, args...)
	if err != nil {
		InternalError(c, err)
		return
	}
	id, _ := result.LastInsertId()

	row, err := getHomebrewRow(table, id)
	if err != nil {
		// The insert succeeded; fall back to the id-only shape if the row
		// cannot be re-read.
		c.JSON(http.StatusCreated, gin.H{"id": id, "source": "homebrew"})
		return
	}
	c.JSON(http.StatusCreated, row)
}

func UpdateHomebrewContent(c *gin.Context) {
	contentType := c.Param("type")
	if !isHomebrewType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	table := homebrewTable(contentType)
	var exists int
	if err := db.DB.QueryRow("SELECT 1 FROM "+table+" WHERE id=? AND source='homebrew'", id).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		InternalError(c, err)
		return
	}

	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	values, err := buildHomebrewValues(contentType, data, false)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cols := make([]string, 0, len(values))
	for k := range values {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	setClauses := make([]string, 0, len(cols))
	args := make([]any, 0, len(cols)+1)
	for _, col := range cols {
		setClauses = append(setClauses, col+"=?")
		args = append(args, values[col])
	}
	args = append(args, id)

	query := "UPDATE " + table + " SET " + strings.Join(setClauses, ", ") + " WHERE id=? AND source='homebrew'"
	if _, err := db.DB.Exec(query, args...); err != nil {
		InternalError(c, err)
		return
	}

	row, err := getHomebrewRow(table, id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": true, "id": id})
		return
	}
	row["ok"] = true
	c.JSON(http.StatusOK, row)
}

func DeleteHomebrewContent(c *gin.Context) {
	contentType := c.Param("type")
	if !isHomebrewType(contentType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	table := homebrewTable(contentType)
	res, err := db.DB.Exec("DELETE FROM "+table+" WHERE id=? AND source='homebrew'", id)
	if err != nil {
		InternalError(c, err)
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "id": id})
}
