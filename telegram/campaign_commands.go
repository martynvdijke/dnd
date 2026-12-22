package telegram

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"villum/db"
)

const (
	campaignNPCCap      = 30
	campaignLocationCap = 30
	campaignMapPinCap   = 25
	sharedQuestCap      = 10
)

// runSaveCommand backs the registry entry for /save. Normal dispatch keeps the
// special-case handler in bot.go; this path covers keyboard navigation.
func runSaveCommand(c *cmdContext) botReply {
	c.name = "save"
	handleSaveCommand(c)
	return botReply{}
}

// resolveCampaignForList picks the campaign for a read command that takes an
// optional filter. A chat binding always wins and leaves every argument as the
// filter. In a private chat with a single campaign the arguments stay as the
// filter; with several campaigns the first argument may name or id the
// campaign, and the rest becomes the filter.
func resolveCampaignForList(c *cmdContext, command string) (campaignContext, []string, botReply, bool) {
	if cc, ok := boundCampaign(c.chatID); ok {
		return cc, c.args, botReply{}, true
	}
	if isGroupChat(c.chatID) {
		return campaignContext{}, nil, botReply{Text: groupBindingHelpText()}, false
	}
	uid, ok := linkedUser(c)
	if !ok {
		return campaignContext{}, nil, botReply{}, false
	}
	ids := memberCampaignIDs(uid)
	if len(ids) == 0 {
		return campaignContext{}, nil, botReply{Text: "No campaigns found."}, false
	}
	if len(ids) == 1 {
		name, _ := campaignName(ids[0])
		return campaignContext{ID: ids[0], Name: name}, c.args, botReply{}, true
	}
	if len(c.args) > 0 {
		if id, ok := resolveMemberCampaign(uid, c.args[:1]); ok {
			name, _ := campaignName(id)
			return campaignContext{ID: id, Name: name}, c.args[1:], botReply{}, true
		}
	}
	return campaignContext{}, nil, botReply{Text: campaignPickerTextFor(uid, command)}, false
}

// matchesFilter reports whether any field contains the filter, ignoring case.
// An empty filter matches everything.
func matchesFilter(filter string, fields ...string) bool {
	needle := strings.ToLower(strings.TrimSpace(filter))
	if needle == "" {
		return true
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	return false
}

// --- /npcs ----------------------------------------------------------------

type campaignNPC struct {
	ID          int64
	Name        string
	Race        string
	Class       string
	Role        string
	Notes       string
	Description string
}

func campaignNPCs(campaignID int64) ([]campaignNPC, error) {
	rows, err := db.DB.Query(`
		SELECT n.id, n.name, COALESCE(n.race, ''), COALESCE(n.class, ''),
		       COALESCE(cn.role, ''), COALESCE(cn.notes, ''), COALESCE(n.description, '')
		FROM campaign_npcs cn
		JOIN npcs n ON n.id = cn.npc_id
		WHERE cn.campaign_id = ?
		ORDER BY n.name COLLATE NOCASE, n.id`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []campaignNPC
	for rows.Next() {
		var n campaignNPC
		if err := rows.Scan(&n.ID, &n.Name, &n.Race, &n.Class, &n.Role, &n.Notes, &n.Description); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func runNPCs(c *cmdContext) botReply {
	cc, filterArgs, reply, ok := resolveCampaignForList(c, "npcs")
	if !ok {
		return reply
	}
	filter := strings.TrimSpace(strings.Join(filterArgs, " "))
	npcs, err := campaignNPCs(cc.ID)
	if err != nil {
		return botReply{Text: "Could not load campaign NPCs right now."}
	}
	if len(npcs) == 0 {
		return botReply{Text: fmt.Sprintf("<b>%s — NPCs</b>\n\nNo campaign NPCs linked yet.", escapeHTML(cc.Name))}
	}
	matched := make([]campaignNPC, 0, len(npcs))
	for _, n := range npcs {
		if matchesFilter(filter, n.Name, n.Race, n.Class, n.Role, n.Notes, n.Description) {
			matched = append(matched, n)
		}
	}
	if len(matched) == 0 {
		return botReply{Text: fmt.Sprintf("<b>%s — NPCs</b>\n\nNo NPCs match %s.", escapeHTML(cc.Name), escapeHTML(filter))}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>%s — NPCs</b>\n\n", escapeHTML(cc.Name))
	shown := matched
	more := 0
	if len(shown) > campaignNPCCap {
		more = len(matched) - campaignNPCCap
		shown = shown[:campaignNPCCap]
	}
	for _, n := range shown {
		line := "• <b>" + escapeHTML(n.Name) + "</b>"
		var traits []string
		if n.Race != "" {
			traits = append(traits, n.Race)
		}
		if n.Class != "" {
			traits = append(traits, n.Class)
		}
		if n.Role != "" {
			traits = append(traits, n.Role)
		}
		if len(traits) > 0 {
			line += " — " + escapeHTML(strings.Join(traits, " / "))
		}
		summary := n.Notes
		if summary == "" {
			summary = n.Description
		}
		if summary != "" {
			line += "\n  " + escapeHTML(truncateRunes(summary, 100))
		}
		b.WriteString(line + "\n")
	}
	if more > 0 {
		fmt.Fprintf(&b, "\n…and %d more.", more)
	}
	return botReply{Text: strings.TrimRight(b.String(), "\n")}
}

// --- /location (alias /places) --------------------------------------------

type campaignLocation struct {
	ID           int64
	Name         string
	Type         string
	Relationship string
	Notes        string
	Description  string
}

func campaignLocations(campaignID int64) ([]campaignLocation, error) {
	rows, err := db.DB.Query(`
		SELECT l.id, l.name, COALESCE(l.type, ''), COALESCE(cl.relationship, ''),
		       COALESCE(cl.notes, ''), COALESCE(l.description, '')
		FROM campaign_locations cl
		JOIN locations l ON l.id = cl.location_id
		WHERE cl.campaign_id = ?
		ORDER BY l.name COLLATE NOCASE, l.id`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []campaignLocation
	for rows.Next() {
		var l campaignLocation
		if err := rows.Scan(&l.ID, &l.Name, &l.Type, &l.Relationship, &l.Notes, &l.Description); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func runLocation(c *cmdContext) botReply {
	cc, filterArgs, reply, ok := resolveCampaignForList(c, "location")
	if !ok {
		return reply
	}
	filter := strings.TrimSpace(strings.Join(filterArgs, " "))
	locations, err := campaignLocations(cc.ID)
	if err != nil {
		return botReply{Text: "Could not load campaign locations right now."}
	}
	if len(locations) == 0 {
		return botReply{Text: fmt.Sprintf("<b>%s — Locations</b>\n\nNo campaign locations linked yet.", escapeHTML(cc.Name))}
	}
	matched := make([]campaignLocation, 0, len(locations))
	for _, l := range locations {
		if matchesFilter(filter, l.Name, l.Type, l.Relationship, l.Notes, l.Description) {
			matched = append(matched, l)
		}
	}
	if len(matched) == 0 {
		return botReply{Text: fmt.Sprintf("<b>%s — Locations</b>\n\nNo locations match %s.", escapeHTML(cc.Name), escapeHTML(filter))}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>%s — Locations</b>\n\n", escapeHTML(cc.Name))
	shown := matched
	more := 0
	if len(shown) > campaignLocationCap {
		more = len(matched) - campaignLocationCap
		shown = shown[:campaignLocationCap]
	}
	for _, l := range shown {
		marker := "•"
		if strings.EqualFold(l.Relationship, "current") {
			marker = "⭐"
		}
		line := fmt.Sprintf("%s <b>%s</b>", marker, escapeHTML(l.Name))
		if l.Type != "" {
			line += " (" + escapeHTML(l.Type) + ")"
		}
		if l.Relationship != "" {
			line += " — " + escapeHTML(l.Relationship)
			if strings.EqualFold(l.Relationship, "current") {
				line += " (current location)"
			}
		}
		summary := l.Notes
		if summary == "" {
			summary = l.Description
		}
		if summary != "" {
			line += "\n  " + escapeHTML(truncateRunes(summary, 100))
		}
		b.WriteString(line + "\n")
	}
	if more > 0 {
		fmt.Fprintf(&b, "\n…and %d more.", more)
	}
	return botReply{Text: strings.TrimRight(b.String(), "\n")}
}

// --- /map -----------------------------------------------------------------

type campaignMapInfo struct {
	ID        int64
	Name      string
	Width     int
	Height    int
	GridSize  int
	GridUnits string
	FogOfWar  string
}

func activeCampaignMap(campaignID int64) (campaignMapInfo, bool, error) {
	var m campaignMapInfo
	err := db.DB.QueryRow(`
		SELECT id, name, width, height, grid_size, COALESCE(grid_units, 'ft'), COALESCE(fog_of_war, '[]')
		FROM campaign_maps
		WHERE campaign_id = ?
		ORDER BY is_active DESC, id
		LIMIT 1`, campaignID).Scan(&m.ID, &m.Name, &m.Width, &m.Height, &m.GridSize, &m.GridUnits, &m.FogOfWar)
	if err == sql.ErrNoRows {
		return m, false, nil
	}
	if err != nil {
		return m, false, err
	}
	return m, true, nil
}

type campaignMapPin struct {
	Name string
	Type string
	X    float64
	Y    float64
}

func visibleMapPins(mapID int64) ([]campaignMapPin, error) {
	rows, err := db.DB.Query(`
		SELECT name, COALESCE(type, ''), x, y
		FROM campaign_map_pins
		WHERE map_id = ? AND is_hidden = 0
		ORDER BY sort_order, name`, mapID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []campaignMapPin
	for rows.Next() {
		var p campaignMapPin
		if err := rows.Scan(&p.Name, &p.Type, &p.X, &p.Y); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// fogCellCount reports how many fog-of-war cells are marked. It supports both
// the current 2D 0/1 grid and legacy arrays of cell objects. A non-empty fog
// payload that cannot be parsed as JSON counts as one.
func fogCellCount(raw string) int {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" || trimmed == "[]" || trimmed == "{}" {
		return 0
	}
	var v any
	if err := json.Unmarshal([]byte(trimmed), &v); err != nil {
		return 1
	}
	return countFogCells(v)
}

func countFogCells(v any) int {
	switch t := v.(type) {
	case []any:
		total := 0
		for _, item := range t {
			total += countFogCells(item)
		}
		return total
	case float64:
		if t != 0 {
			return 1
		}
		return 0
	case bool:
		if t {
			return 1
		}
		return 0
	default:
		return 1
	}
}

func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func runMap(c *cmdContext) botReply {
	cc, _, reply, ok := resolveCampaignForList(c, "map")
	if !ok {
		return reply
	}
	m, found, err := activeCampaignMap(cc.ID)
	if err != nil {
		return botReply{Text: "Could not load the campaign map right now."}
	}
	if !found {
		return botReply{Text: fmt.Sprintf("<b>%s — Map</b>\n\nNo campaign maps yet.", escapeHTML(cc.Name))}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>%s — Map</b>\n\n", escapeHTML(cc.Name))
	fmt.Fprintf(&b, "<b>%s</b>\n", escapeHTML(m.Name))
	if m.GridSize > 0 {
		fmt.Fprintf(&b, "Dimensions: %d × %d, grid %d %s\n", m.Width, m.Height, m.GridSize, escapeHTML(m.GridUnits))
	} else {
		fmt.Fprintf(&b, "Dimensions: %d × %d\n", m.Width, m.Height)
	}
	if cells := fogCellCount(m.FogOfWar); cells > 0 {
		fmt.Fprintf(&b, "Fog of war: %d cells\n", cells)
	} else {
		b.WriteString("Fog of war: none\n")
	}
	pins, err := visibleMapPins(m.ID)
	if err != nil {
		return botReply{Text: "Could not load map pins right now."}
	}
	if len(pins) == 0 {
		b.WriteString("\nNo visible pins.")
	} else {
		b.WriteString("\n<b>Visible pins</b>\n")
		shown := pins
		more := 0
		if len(shown) > campaignMapPinCap {
			more = len(pins) - campaignMapPinCap
			shown = shown[:campaignMapPinCap]
		}
		for _, p := range shown {
			line := fmt.Sprintf("• <b>%s</b>", escapeHTML(p.Name))
			if p.Type != "" {
				line += " (" + escapeHTML(p.Type) + ")"
			}
			line += fmt.Sprintf(" at (%s, %s)", formatCoord(p.X), formatCoord(p.Y))
			b.WriteString(line + "\n")
		}
		if more > 0 {
			fmt.Fprintf(&b, "\n…and %d more.", more)
		}
	}
	return botReply{Text: strings.TrimRight(b.String(), "\n")}
}

// --- /quest ---------------------------------------------------------------

type campaignQuest struct {
	ID                int64
	Name              string
	Description       string
	Status            string
	Notes             string
	Objectives        string
	Rewards           string
	DueDate           string
	LinkedNPCIDs      string
	LinkedLocationIDs string
}

type campaignQuestObjective struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func campaignQuests(campaignID int64) ([]campaignQuest, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, COALESCE(description, ''), COALESCE(status, ''),
		       COALESCE(notes, ''), COALESCE(objectives, '[]'), COALESCE(rewards, ''),
		       COALESCE(due_date, ''), COALESCE(linked_npc_ids, '[]'), COALESCE(linked_location_ids, '[]')
		FROM campaign_quests
		WHERE campaign_id = ?
		ORDER BY CASE status
			WHEN 'open' THEN 0
			WHEN 'in_progress' THEN 1
			WHEN 'done' THEN 2
			WHEN 'failed' THEN 3
			ELSE 4
		END, updated_at DESC, id DESC`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []campaignQuest
	for rows.Next() {
		var q campaignQuest
		if err := rows.Scan(&q.ID, &q.Name, &q.Description, &q.Status, &q.Notes, &q.Objectives,
			&q.Rewards, &q.DueDate, &q.LinkedNPCIDs, &q.LinkedLocationIDs); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func parseQuestObjectives(raw string) ([]campaignQuestObjective, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" {
		return nil, true
	}
	var items []campaignQuestObjective
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return nil, false
	}
	return items, true
}

func parseLinkedIDs(raw string) []int64 {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" {
		return nil
	}
	var ids []int64
	if err := json.Unmarshal([]byte(trimmed), &ids); err != nil {
		return nil
	}
	return ids
}

func formatIDList(ids []int64) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, ", ")
}

func questStatusLabel(s string) string {
	switch s {
	case "open":
		return "Open"
	case "in_progress":
		return "In progress"
	case "done":
		return "Done"
	case "failed":
		return "Failed"
	case "":
		return "Unknown"
	}
	return s
}

func campaignQuestMatches(q campaignQuest, filter string) bool {
	fields := []string{q.Name, q.Description, q.Status, q.Notes, q.Rewards, q.DueDate}
	if objs, ok := parseQuestObjectives(q.Objectives); ok {
		for _, o := range objs {
			fields = append(fields, o.Text)
		}
	} else {
		fields = append(fields, q.Objectives)
	}
	return matchesFilter(filter, fields...)
}

func renderCampaignQuestDetail(cc campaignContext, q campaignQuest) botReply {
	var b strings.Builder
	fmt.Fprintf(&b, "<b>%s — %s</b>\n", escapeHTML(cc.Name), escapeHTML(q.Name))
	fmt.Fprintf(&b, "Quest #%d — %s", q.ID, escapeHTML(questStatusLabel(q.Status)))
	if q.DueDate != "" {
		b.WriteString(" — due " + escapeHTML(q.DueDate))
	}
	b.WriteString("\n")
	if desc := strings.TrimSpace(q.Description); desc != "" {
		b.WriteString("\n" + escapeHTML(truncateRunes(desc, 1000)) + "\n")
	}
	objs, ok := parseQuestObjectives(q.Objectives)
	if ok && len(objs) > 0 {
		done := 0
		for _, o := range objs {
			if o.Done {
				done++
			}
		}
		fmt.Fprintf(&b, "\n<b>Objectives</b> (%d/%d)\n", done, len(objs))
		for _, o := range objs {
			mark := "☐"
			if o.Done {
				mark = "☑"
			}
			fmt.Fprintf(&b, "%s %s\n", mark, escapeHTML(truncateRunes(o.Text, 160)))
		}
	} else if !ok && strings.TrimSpace(q.Objectives) != "" {
		b.WriteString("\n<b>Objectives</b>\n" + escapeHTML(truncateRunes(q.Objectives, 500)) + "\n")
	}
	if strings.TrimSpace(q.Rewards) != "" {
		b.WriteString("\n<b>Rewards:</b> " + escapeHTML(truncateRunes(q.Rewards, 300)) + "\n")
	}
	if ids := parseLinkedIDs(q.LinkedNPCIDs); len(ids) > 0 {
		b.WriteString("\n<b>Linked NPCs:</b> " + escapeHTML(formatIDList(ids)))
	}
	if ids := parseLinkedIDs(q.LinkedLocationIDs); len(ids) > 0 {
		b.WriteString("\n<b>Linked locations:</b> " + escapeHTML(formatIDList(ids)))
	}
	text := strings.TrimRight(b.String(), "\n")
	if runeCount(text) > 4000 {
		text = truncateRunes(text, 3999) + "…"
	}
	return botReply{Text: text}
}

func runCampaignQuest(c *cmdContext) botReply {
	cc, filterArgs, reply, ok := resolveCampaignForList(c, "quest")
	if !ok {
		return reply
	}
	filter := strings.TrimSpace(strings.Join(filterArgs, " "))
	quests, err := campaignQuests(cc.ID)
	if err != nil {
		return botReply{Text: "Could not load campaign quests right now."}
	}
	if len(quests) == 0 {
		return botReply{Text: fmt.Sprintf("<b>%s — Shared quests</b>\n\nNo shared campaign quests yet.", escapeHTML(cc.Name))}
	}
	if filter != "" {
		if id, err := strconv.ParseInt(filter, 10, 64); err == nil {
			for _, q := range quests {
				if q.ID == id {
					return renderCampaignQuestDetail(cc, q)
				}
			}
		}
	}
	matched := make([]campaignQuest, 0, len(quests))
	for _, q := range quests {
		if campaignQuestMatches(q, filter) {
			matched = append(matched, q)
		}
	}
	if len(matched) == 0 {
		return botReply{Text: fmt.Sprintf("<b>%s — Shared quests</b>\n\nNo shared quests match %s.", escapeHTML(cc.Name), escapeHTML(filter))}
	}
	if filter != "" && len(matched) == 1 {
		return renderCampaignQuestDetail(cc, matched[0])
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>%s — Shared quests</b>\n\n", escapeHTML(cc.Name))
	shown := matched
	more := 0
	if len(shown) > sharedQuestCap {
		more = len(matched) - sharedQuestCap
		shown = shown[:sharedQuestCap]
	}
	for _, q := range shown {
		line := fmt.Sprintf("• <b>#%d %s</b> — %s", q.ID, escapeHTML(q.Name), escapeHTML(questStatusLabel(q.Status)))
		if q.DueDate != "" {
			line += ", due " + escapeHTML(q.DueDate)
		}
		if objs, ok := parseQuestObjectives(q.Objectives); ok && len(objs) > 0 {
			done := 0
			for _, o := range objs {
				if o.Done {
					done++
				}
			}
			line += fmt.Sprintf("\n  Objectives: %d/%d", done, len(objs))
		} else if !ok && strings.TrimSpace(q.Objectives) != "" {
			line += "\n  Objectives: " + escapeHTML(truncateRunes(q.Objectives, 80))
		}
		if strings.TrimSpace(q.Rewards) != "" {
			line += "\n  Reward: " + escapeHTML(truncateRunes(q.Rewards, 80))
		}
		b.WriteString(line + "\n")
	}
	if more > 0 {
		fmt.Fprintf(&b, "\n…and %d more.", more)
	}
	b.WriteString("\nUse /quest <id> for details.")
	return botReply{Text: strings.TrimRight(b.String(), "\n")}
}
