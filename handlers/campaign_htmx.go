package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/ent"
	"villum/ent/npc"
	"villum/middleware"
	"villum/models"
)

// ─── Campaign NPCs Section (HTMX) ───

type htmxCampaignNPCData struct {
	CampaignID int64
	NPCs       []models.CampaignNPC
}

func HtmxCampaignNPCsSection(c *gin.Context) {
	campaignID, ok := ParseCampaignID(c)
	if !ok {
		WriteError(c, http.StatusBadRequest, strErr("invalid campaign id"))
		return
	}
	if !ensureCampaignExists(c, campaignID) {
		return
	}
	if !isCampaignMember(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	out, err := loadCampaignNPCs(c.Request.Context(), campaignID)
	if err != nil {
		c.String(http.StatusInternalServerError, "query error")
		return
	}
	renderTemplate(c, "campaign_npcs_section", htmxCampaignNPCData{
		CampaignID: campaignID,
		NPCs:       out,
	})
}

// ─── Campaign Encounters Section (HTMX) ───

type htmxCampaignEncounterData struct {
	CampaignID int64
	Encounters []models.EncounterTemplate
}

func HtmxCampaignEncountersSection(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rows, err := db.DB.Query("SELECT id, campaign_id, user_id, name, description, environment, difficulty, xp_budget, total_xp, notes, created_at FROM encounter_templates WHERE campaign_id=? ORDER BY created_at DESC", campaignID)
	if err != nil {
		c.String(http.StatusInternalServerError, "query error")
		return
	}
	defer rows.Close()
	out := make([]models.EncounterTemplate, 0)
	for rows.Next() {
		var e models.EncounterTemplate
		rows.Scan(&e.ID, &e.CampaignID, &e.UserID, &e.Name, &e.Description, &e.Environment, &e.Difficulty, &e.XPBudget, &e.TotalXP, &e.Notes, &e.CreatedAt)
		// Load monsters for count display
		mrows, err2 := db.DB.Query("SELECT id, encounter_id, name, count, cr, xp, ac, hp, initiative_mod, source, notes, compendium_monster_id FROM encounter_monsters WHERE encounter_id=?", e.ID)
		if err2 != nil {
			middleware.LogWarn("campaign", "query failed", "error", err2)
		} else {
			func() {
				defer mrows.Close()
				e.Monsters = make([]models.EncounterMonster, 0)
				for mrows.Next() {
					var m models.EncounterMonster
					mrows.Scan(&m.ID, &m.EncounterID, &m.Name, &m.Count, &m.CR, &m.XP, &m.AC, &m.HP, &m.InitiativeMod, &m.Source, &m.Notes, &m.CompendiumMonsterID)
					e.Monsters = append(e.Monsters, m)
				}
				if err := mrows.Err(); err != nil {
					middleware.LogWarn("campaign", "rows iteration failed", "error", err)
				}
			}()
		}
		out = append(out, e)
	}
	renderTemplate(c, "campaign_encounters_section", htmxCampaignEncounterData{
		CampaignID: campaignID,
		Encounters: out,
	})
}

// ─── Campaign Encounter Monsters (HTMX) ───

type htmxEncounterMonsterData struct {
	CampaignID    int64
	EncounterID   int64
	EncounterName string
	Monsters      []models.EncounterMonster
}

func HtmxCampaignEncounterMonsters(c *gin.Context) {
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	campaignIDStr := c.Query("campaign_id")
	campaignID, _ := strconv.ParseInt(campaignIDStr, 10, 64)

	var encounterName string
	db.DB.QueryRow("SELECT name FROM encounter_templates WHERE id=?", encounterID).Scan(&encounterName)

	rows, err := db.DB.Query("SELECT id, encounter_id, name, count, cr, xp, ac, hp, initiative_mod, source, notes, compendium_monster_id FROM encounter_monsters WHERE encounter_id=? ORDER BY id", encounterID)
	if err != nil {
		c.String(http.StatusInternalServerError, "query error")
		return
	}
	defer rows.Close()
	out := make([]models.EncounterMonster, 0)
	for rows.Next() {
		var m models.EncounterMonster
		rows.Scan(&m.ID, &m.EncounterID, &m.Name, &m.Count, &m.CR, &m.XP, &m.AC, &m.HP, &m.InitiativeMod, &m.Source, &m.Notes, &m.CompendiumMonsterID)
		out = append(out, m)
	}
	renderTemplate(c, "campaign_encounter_monsters", htmxEncounterMonsterData{
		CampaignID:    campaignID,
		EncounterID:   encounterID,
		EncounterName: encounterName,
		Monsters:      out,
	})
}

// ─── Campaign Encounter Monsters List (HTMX) ───

type htmxCampaignEncounterMonsterListData struct {
	CampaignID int64
	Monsters   []models.EncounterMonster
}

func HtmxCampaignEncounterMonsterList(c *gin.Context) {
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	campaignIDStr := c.Query("campaign_id")
	campaignID, _ := strconv.ParseInt(campaignIDStr, 10, 64)

	rows, err := db.DB.Query("SELECT id, encounter_id, name, count, cr, xp, ac, hp, initiative_mod, source, notes, compendium_monster_id FROM encounter_monsters WHERE encounter_id=? ORDER BY id", encounterID)
	if err != nil {
		c.String(http.StatusInternalServerError, "query error")
		return
	}
	defer rows.Close()
	out := make([]models.EncounterMonster, 0)
	for rows.Next() {
		var m models.EncounterMonster
		rows.Scan(&m.ID, &m.EncounterID, &m.Name, &m.Count, &m.CR, &m.XP, &m.AC, &m.HP, &m.InitiativeMod, &m.Source, &m.Notes, &m.CompendiumMonsterID)
		out = append(out, m)
	}
	renderTemplate(c, "campaign_encounter_monsters", htmxEncounterMonsterData{
		CampaignID:  campaignID,
		EncounterID: encounterID,
		Monsters:    out,
	})
}

// ─── New Encounter Form (HTMX) ───

type htmxNewEncounterFormData struct {
	CampaignID int64
}

func HtmxNewEncounterForm(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	renderTemplate(c, "encounter_form", htmxNewEncounterFormData{CampaignID: campaignID})
}

// ─── Create Encounter (HTMX) ───

func HtmxCreateEncounter(c *gin.Context) {
	userID, _ := c.Get("user_id")
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	name := c.PostForm("name")
	if name == "" {
		c.String(http.StatusBadRequest, "name required")
		return
	}
	_, err := db.DB.Exec("INSERT INTO encounter_templates(campaign_id,user_id,name,description,environment,difficulty,xp_budget,total_xp,notes) VALUES(?,?,?,?,?,?,?,?,?)",
		campaignID, userID, name, c.PostForm("description"), c.PostForm("environment"), c.PostForm("difficulty"), 0, 0, c.PostForm("notes"))
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	// Re-render the encounters section
	c.Request.URL.RawQuery = ""
	HtmxCampaignEncountersSection(c)
}

// ─── Delete Encounter (HTMX) ───

func HtmxDeleteEncounter(c *gin.Context) {
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	db.DB.Exec("DELETE FROM encounter_templates WHERE id=?", encounterID)
	c.Request.URL.RawQuery = ""
	HtmxCampaignEncountersSection(c)
}

// ─── Add Encounter Monster (HTMX) ───

type htmxMonsterFormData struct {
	EncounterID int64
	CampaignID  int64
	MonsterID   int64
	Monster     *models.EncounterMonster
}

func HtmxAddEncounterMonsterForm(c *gin.Context) {
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	campaignID, _ := strconv.ParseInt(c.Query("campaign_id"), 10, 64)
	renderTemplate(c, "encounter_monster_form", htmxMonsterFormData{
		EncounterID: encounterID,
		CampaignID:  campaignID,
	})
}

func HtmxCreateEncounterMonster(c *gin.Context) {
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	campaignID, _ := strconv.ParseInt(c.PostForm("campaign_id"), 10, 64)
	name := c.PostForm("name")
	if name == "" {
		c.String(http.StatusBadRequest, "name required")
		return
	}
	cr := c.PostForm("cr")
	source := c.PostForm("source")
	if source == "" {
		source = "homebrew"
	}
	_, err := db.DB.Exec("INSERT INTO encounter_monsters(encounter_id,name,count,cr,xp,ac,hp,initiative_mod,source,notes) VALUES(?,?,?,?,?,?,?,?,?,?)",
		encounterID, name, getIntParam(c, "count", 1), cr, getIntParam(c, "xp", 0), getIntParam(c, "ac", 10), getIntParam(c, "hp", 10), getIntParam(c, "initiative_mod", 0), source, c.PostForm("notes"))
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	c.Request.URL.RawQuery = "campaign_id=" + strconv.FormatInt(campaignID, 10)
	HtmxCampaignEncounterMonsters(c)
}

// ─── Edit Encounter Monster Form (HTMX) ───

func HtmxEditEncounterMonsterForm(c *gin.Context) {
	monsterID, _ := strconv.ParseInt(c.Param("mid"), 10, 64)
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	campaignID, _ := strconv.ParseInt(c.Query("campaign_id"), 10, 64)

	var m models.EncounterMonster
	err := db.DB.QueryRow("SELECT id, encounter_id, name, count, cr, xp, ac, hp, initiative_mod, source, notes, compendium_monster_id FROM encounter_monsters WHERE id=?", monsterID).
		Scan(&m.ID, &m.EncounterID, &m.Name, &m.Count, &m.CR, &m.XP, &m.AC, &m.HP, &m.InitiativeMod, &m.Source, &m.Notes, &m.CompendiumMonsterID)
	if err != nil {
		c.String(http.StatusNotFound, "not found")
		return
	}
	renderTemplate(c, "encounter_monster_form", htmxMonsterFormData{
		MonsterID:   monsterID,
		EncounterID: encounterID,
		CampaignID:  campaignID,
		Monster:     &m,
	})
}

func HtmxUpdateEncounterMonster(c *gin.Context) {
	monsterID, _ := strconv.ParseInt(c.Param("mid"), 10, 64)
	campaignID, _ := strconv.ParseInt(c.PostForm("campaign_id"), 10, 64)
	name := c.PostForm("name")
	if name == "" {
		c.String(http.StatusBadRequest, "name required")
		return
	}
	db.DB.Exec("UPDATE encounter_monsters SET name=?, count=?, cr=?, xp=?, ac=?, hp=?, initiative_mod=?, source=?, notes=? WHERE id=?",
		name, getIntParam(c, "count", 1), c.PostForm("cr"), getIntParam(c, "xp", 0), getIntParam(c, "ac", 10), getIntParam(c, "hp", 10), getIntParam(c, "initiative_mod", 0), c.PostForm("source"), c.PostForm("notes"), monsterID)
	c.Request.URL.RawQuery = "campaign_id=" + strconv.FormatInt(campaignID, 10)
	HtmxCampaignEncounterMonsters(c)
}

func HtmxDeleteEncounterMonster(c *gin.Context) {
	monsterID, _ := strconv.ParseInt(c.Param("mid"), 10, 64)
	campaignID, _ := strconv.ParseInt(c.Query("campaign_id"), 10, 64)
	db.DB.Exec("DELETE FROM encounter_monsters WHERE id=?", monsterID)
	c.Request.URL.RawQuery = "campaign_id=" + strconv.FormatInt(campaignID, 10)
	HtmxCampaignEncounterMonsters(c)
}

// ─── Campaign NPC Link Form (HTMX) ───

type htmxCampaignNPCLinkData struct {
	CampaignID int64
	AllNPCs    []models.NPC
}

func HtmxCampaignNPCLinkForm(c *gin.Context) {
	campaignID, ok := ParseCampaignID(c)
	if !ok {
		WriteError(c, http.StatusBadRequest, strErr("invalid campaign id"))
		return
	}
	if !ensureCampaignExists(c, campaignID) {
		return
	}
	if !isCampaignDM(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	uid, ok := MustGetUserID(c)
	if !ok {
		WriteError(c, http.StatusUnauthorized, strErr("authentication required"))
		return
	}
	rows, err := db.Client.NPC.Query().
		Where(npc.UserID(uid)).
		Order(npc.ByName()).
		All(c.Request.Context())
	if err != nil {
		c.String(http.StatusInternalServerError, "query error")
		return
	}
	all := make([]models.NPC, 0, len(rows))
	for _, n := range rows {
		all = append(all, models.NPC{
			ID: n.ID, Name: n.Name, Race: n.Race, Class: n.Class,
			Description: n.Description, Notes: n.Notes,
		})
	}
	renderTemplate(c, "campaign_npc_link_form", htmxCampaignNPCLinkData{
		CampaignID: campaignID,
		AllNPCs:    all,
	})
}

func HtmxCampaignLinkNPC(c *gin.Context) {
	campaignID, ok := ParseCampaignID(c)
	if !ok {
		WriteError(c, http.StatusBadRequest, strErr("invalid campaign id"))
		return
	}
	if !ensureCampaignExists(c, campaignID) {
		return
	}
	if !isCampaignDM(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	npcIDStr := c.PostForm("npc_id")
	role := c.PostForm("role")
	if npcIDStr != "" {
		npcID, err := strconv.ParseInt(npcIDStr, 10, 64)
		if err != nil || npcID == 0 {
			c.String(http.StatusBadRequest, "invalid npc id")
			return
		}
		ctx := c.Request.Context()
		npcRow, err := db.Client.NPC.Get(ctx, npcID)
		if err != nil {
			if ent.IsNotFound(err) {
				c.String(http.StatusNotFound, "npc not found")
				return
			}
			InternalErrorText(c, err)
			return
		}
		campaignRole, _ := c.Get("role")
		if campaignRole != "admin" {
			uid, ok := MustGetUserID(c)
			if !ok {
				WriteError(c, http.StatusForbidden, errAccessDenied)
				return
			}
			if npcRow.UserID != uid {
				WriteError(c, http.StatusForbidden, strErr("you can only link your own NPCs"))
				return
			}
		}
		if _, err := db.Client.CampaignNPC.Create().
			SetCampaignID(campaignID).
			SetNpcID(npcID).
			SetRole(role).
			Save(ctx); err != nil {
			if ent.IsConstraintError(err) || strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
				c.String(http.StatusConflict, "NPC is already linked to this campaign")
				return
			}
			InternalErrorText(c, err)
			return
		}
	}
	HtmxCampaignNPCsSection(c)
}

func HtmxCampaignUnlinkNPC(c *gin.Context) {
	linkID, _ := strconv.ParseInt(c.Param("nid"), 10, 64)
	ctx := c.Request.Context()
	link, err := db.Client.CampaignNPC.Get(ctx, linkID)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign NPC link not found")
			return
		}
		InternalError(c, err)
		return
	}
	if !isCampaignDM(c, link.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if err := db.Client.CampaignNPC.DeleteOneID(linkID).Exec(ctx); err != nil {
		InternalError(c, err)
		return
	}
	c.Request.URL.RawQuery = ""
	HtmxCampaignNPCsSection(c)
}

// ─── Campaign NPC Create Form (HTMX) ───

type htmxCampaignNPCCreateData struct {
	CampaignID int64
}

func HtmxCampaignNPCCreateForm(c *gin.Context) {
	campaignID, ok := ParseCampaignID(c)
	if !ok {
		WriteError(c, http.StatusBadRequest, strErr("invalid campaign id"))
		return
	}
	if !ensureCampaignExists(c, campaignID) {
		return
	}
	if !isCampaignDM(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	renderTemplate(c, "campaign_npc_create_form", htmxCampaignNPCCreateData{CampaignID: campaignID})
}

func HtmxCampaignCreateAndLinkNPC(c *gin.Context) {
	campaignID, ok := ParseCampaignID(c)
	if !ok {
		WriteError(c, http.StatusBadRequest, strErr("invalid campaign id"))
		return
	}
	if !ensureCampaignExists(c, campaignID) {
		return
	}
	if !isCampaignDM(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	userID, ok := MustGetUserID(c)
	if !ok {
		WriteError(c, http.StatusUnauthorized, strErr("authentication required"))
		return
	}
	name := c.PostForm("name")
	if name == "" {
		c.String(http.StatusBadRequest, "name required")
		return
	}
	ctx := c.Request.Context()
	tx, err := db.Client.Tx(ctx)
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	createdNPC, err := tx.NPC.Create().
		SetUserID(userID).
		SetName(name).
		SetRace(c.PostForm("race")).
		SetClass(c.PostForm("class")).
		SetDescription(c.PostForm("description")).
		SetNotes("").
		SetCreatedAt(time.Now().UTC().Format(time.RFC3339)).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		InternalErrorText(c, err)
		return
	}
	if _, err := tx.CampaignNPC.Create().
		SetCampaignID(campaignID).
		SetNpcID(createdNPC.ID).
		SetRole(c.PostForm("role")).
		SetNotes(c.PostForm("notes")).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		InternalErrorText(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		InternalErrorText(c, err)
		return
	}
	HtmxCampaignNPCsSection(c)
}

// ─── Import Compendium Monster to Encounter (HTMX) ───

func HtmxImportCompendiumMonsterToEncounter(c *gin.Context) {
	encounterID, _ := strconv.ParseInt(c.Param("eid"), 10, 64)
	compendiumID, _ := strconv.ParseInt(c.PostForm("compendium_monster_id"), 10, 64)
	campaignID, _ := strconv.ParseInt(c.PostForm("campaign_id"), 10, 64)
	count := getIntParam(c, "count", 1)

	// Fetch compendium monster
	var name, cr, source string
	var ac, hp int
	err := db.DB.QueryRow("SELECT name, ac, hp, cr, source FROM compendium_monsters WHERE id=?", compendiumID).
		Scan(&name, &ac, &hp, &cr, &source)
	if err != nil {
		c.String(http.StatusNotFound, "compendium monster not found")
		return
	}

	_, err = db.DB.Exec("INSERT INTO encounter_monsters(encounter_id, name, count, cr, ac, hp, source, notes, compendium_monster_id) VALUES(?,?,?,?,?,?,?,?,?)",
		encounterID, name, count, cr, ac, hp, source, "", compendiumID)
	if err != nil {
		InternalErrorText(c, err)
		return
	}

	c.Request.URL.RawQuery = "campaign_id=" + strconv.FormatInt(campaignID, 10)
	HtmxCampaignEncounterMonsters(c)
}

// ─── Import Compendium Monster to One-Shot (HTMX) ───

func HtmxImportCompendiumMonsterToOneShot(c *gin.Context) {
	adventureID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	compendiumID, _ := strconv.ParseInt(c.PostForm("compendium_monster_id"), 10, 64)

	var cm models.CompendiumMonster
	var isFull int
	err := db.DB.QueryRow("SELECT id,name,type,size,ac,hp,str,dex,con,int_,wis,cha,cr,source,is_full,saves,skills,damage_vulnerabilities,damage_resistances,damage_immunities,condition_immunities,senses,languages,special_abilities,actions,legendary_actions,description FROM compendium_monsters WHERE id=?", compendiumID).
		Scan(&cm.ID, &cm.Name, &cm.Type, &cm.Size, &cm.AC, &cm.HP,
			&cm.Str, &cm.Dex, &cm.Con, &cm.Int, &cm.Wis, &cm.Cha,
			&cm.CR, &cm.Source, &isFull,
			&cm.Saves, &cm.Skills, &cm.DamageVulnerabilities, &cm.DamageResistances, &cm.DamageImmunities, &cm.ConditionImmunities,
			&cm.Senses, &cm.Languages, &cm.SpecialAbilities, &cm.Actions, &cm.LegendaryActions, &cm.Description)
	if err != nil {
		c.String(http.StatusNotFound, "compendium monster not found")
		return
	}

	isFullVal := 0
	if isFull == 1 {
		isFullVal = 1
	}

	_, err = db.DB.Exec(`INSERT INTO oneshot_monsters(adventure_id, name, ac, hp, str, dex, con, int_, wis, cha, cr, source, is_full,
		saves, skills, damage_vulnerabilities, damage_resistances, damage_immunities, condition_immunities, senses, languages,
		special_abilities, actions, legendary_actions, compendium_monster_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		adventureID, cm.Name, cm.AC, cm.HP, cm.Str, cm.Dex, cm.Con, cm.Int, cm.Wis, cm.Cha,
		cm.CR, cm.Source, isFullVal,
		cm.Saves, cm.Skills, cm.DamageVulnerabilities, cm.DamageResistances, cm.DamageImmunities, cm.ConditionImmunities,
		cm.Senses, cm.Languages, cm.SpecialAbilities, cm.Actions, cm.LegendaryActions, compendiumID)
	if err != nil {
		InternalErrorText(c, err)
		return
	}

	// Re-render the monsters section
	HtmxOneShotMonsters(c)
}

// ─── Campaign Monster Roster (HTMX) ───

type htmxCampaignRosterData struct {
	CampaignID int64
	Monsters   []models.CampaignMonsterRoster
	CanAdd     bool
}

type htmxCampaignRosterAddData struct {
	CampaignID        int64
	CompendiumMonster models.CompendiumMonster
}

// HtmxCampaignMonsterRoster lists all monsters in a campaign's roster
func HtmxCampaignMonsterRoster(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rows, err := db.DB.Query(`
		SELECT id, campaign_id, COALESCE(compendium_monster_id,0), COALESCE(library_monster_id,0),
		       name, ac, hp, str, dex, con, int_, wis, cha, cr, is_full,
		       saves, skills, damage_vulnerabilities, damage_resistances, damage_immunities,
		       condition_immunities, senses, languages, special_abilities, actions, legendary_actions,
		       description, source, notes, created_at
		FROM campaign_monster_roster
		WHERE campaign_id=? ORDER BY name`, campaignID)
	if err != nil {
		c.String(http.StatusInternalServerError, "query error")
		return
	}
	defer rows.Close()

	out := make([]models.CampaignMonsterRoster, 0)
	for rows.Next() {
		var m models.CampaignMonsterRoster
		var isFull int
		rows.Scan(&m.ID, &m.CampaignID, &m.CompendiumMonsterID, &m.LibraryMonsterID,
			&m.Name, &m.AC, &m.HP, &m.Str, &m.Dex, &m.Con, &m.Int, &m.Wis, &m.Cha,
			&m.CR, &isFull,
			&m.Saves, &m.Skills, &m.DamageVulnerabilities, &m.DamageResistances, &m.DamageImmunities,
			&m.ConditionImmunities, &m.Senses, &m.Languages, &m.SpecialAbilities, &m.Actions, &m.LegendaryActions,
			&m.Description, &m.Source, &m.Notes, &m.CreatedAt)
		m.IsFull = isFull == 1
		if m.CompendiumMonsterID != nil && *m.CompendiumMonsterID == 0 {
			m.CompendiumMonsterID = nil
		}
		if m.LibraryMonsterID != nil && *m.LibraryMonsterID == 0 {
			m.LibraryMonsterID = nil
		}
		out = append(out, m)
	}

	renderTemplate(c, "campaign_monster_roster", htmxCampaignRosterData{
		CampaignID: campaignID,
		Monsters:   out,
		CanAdd:     true,
	})
}

// HtmxAddCampaignMonster adds a compendium or library monster to the campaign roster
func HtmxAddCampaignMonster(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	compendiumID, _ := strconv.ParseInt(c.PostForm("compendium_monster_id"), 10, 64)
	libraryID, _ := strconv.ParseInt(c.PostForm("library_monster_id"), 10, 64)

	var table, idCol string
	var id int64
	if compendiumID > 0 {
		table = "compendium_monsters"
		idCol = "id"
		id = compendiumID
	} else if libraryID > 0 {
		table = "monster_library"
		idCol = "id"
		id = libraryID
	} else {
		c.String(http.StatusBadRequest, "must provide compendium_monster_id or library_monster_id")
		return
	}

	// Fetch monster fields
	var name, cr, source, saves, skills, dv, dr, di, ci, senses, lang, sa, actions, la, desc string
	var ac, hp, str, dex, con, int_, wis, cha, isFull int
	err := db.DB.QueryRow(fmt.Sprintf(`
		SELECT name, ac, hp, str, dex, con, int_, wis, cha, cr, source, is_full,
		       saves, skills, damage_vulnerabilities, damage_resistances, damage_immunities,
		       condition_immunities, senses, languages, special_abilities, actions, legendary_actions, description
		FROM %s WHERE %s=?`, table, idCol), id).
		Scan(&name, &ac, &hp, &str, &dex, &con, &int_, &wis, &cha,
			&cr, &source, &isFull,
			&saves, &skills, &dv, &dr, &di, &ci,
			&senses, &lang, &sa, &actions, &la, &desc)
	if err != nil {
		c.String(http.StatusNotFound, "monster not found")
		return
	}

	var libMonID any
	if libraryID > 0 {
		libMonID = libraryID
	} else {
		libMonID = nil
	}

	var compMonID any
	if compendiumID > 0 {
		compMonID = compendiumID
	} else {
		compMonID = nil
	}

	_, err = db.DB.Exec(`
		INSERT INTO campaign_monster_roster(campaign_id, compendium_monster_id, library_monster_id,
			name, ac, hp, str, dex, con, int_, wis, cha, cr, is_full,
			saves, skills, damage_vulnerabilities, damage_resistances, damage_immunities,
			condition_immunities, senses, languages, special_abilities, actions, legendary_actions,
			description, source, notes)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'')`,
		campaignID, compMonID, libMonID,
		name, ac, hp, str, dex, con, int_, wis, cha, cr, isFull,
		saves, skills, dv, dr, di, ci,
		senses, lang, sa, actions, la, desc, source)
	if err != nil {
		InternalErrorText(c, err)
		return
	}

	HtmxCampaignMonsterRoster(c)
}

// HtmxRemoveCampaignMonster removes a monster from the campaign roster
func HtmxRemoveCampaignMonster(c *gin.Context) {
	campaignID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rosterID, _ := strconv.ParseInt(c.Param("rid"), 10, 64)

	_, err := db.DB.Exec("DELETE FROM campaign_monster_roster WHERE id=? AND campaign_id=?", rosterID, campaignID)
	if err != nil {
		InternalErrorText(c, err)
		return
	}

	HtmxCampaignMonsterRoster(c)
}

// NullInt64 helper
func nullInt64(ni sql.NullInt64) *int64 {
	if ni.Valid {
		return &ni.Int64
	}
	return nil
}

// NullString helper
func nullString(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}
