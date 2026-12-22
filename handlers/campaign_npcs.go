package handlers

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/ent"
	"villum/ent/campaignnpc"
	"villum/models"
)

func campaignNPCResponse(link *ent.CampaignNPC) models.CampaignNPC {
	out := models.CampaignNPC{
		ID: link.ID, CampaignID: link.CampaignID, NPCID: link.NpcID,
		Role: link.Role, Notes: link.Notes, CreatedAt: link.CreatedAt,
	}
	if npc := link.Edges.Npc; npc != nil {
		out.NPCName = npc.Name
		out.NPCRace = npc.Race
		out.NPCClass = npc.Class
	}
	return out
}

func loadCampaignNPCs(ctx context.Context, campaignID int64) ([]models.CampaignNPC, error) {
	rows, err := db.Client.CampaignNPC.Query().
		Where(campaignnpc.CampaignID(campaignID)).
		WithNpc().
		All(ctx)
	if err != nil {
		return nil, err
	}
	raceColors := GetRaceColorMap()
	out := make([]models.CampaignNPC, 0, len(rows))
	for _, link := range rows {
		npc := campaignNPCResponse(link)
		npc.NPCRaceColor = raceColors[npc.NPCRace]
		out = append(out, npc)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].NPCName != out[j].NPCName {
			return out[i].NPCName < out[j].NPCName
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func ListCampaignNPCs(c *gin.Context) {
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
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func LinkNPCCampaign(c *gin.Context) {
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
	var req struct {
		NPCID int64  `json:"npc_id"`
		Role  string `json:"role"`
		Notes string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.NPCID == 0 {
		WriteError(c, http.StatusBadRequest, strErr("npc_id is required"))
		return
	}
	ctx := c.Request.Context()
	npcRow, err := db.Client.NPC.Get(ctx, req.NPCID)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "npc not found")
			return
		}
		InternalError(c, err)
		return
	}
	role, _ := c.Get("role")
	if role != "admin" {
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
	link, err := db.Client.CampaignNPC.Create().
		SetCampaignID(campaignID).
		SetNpcID(req.NPCID).
		SetRole(req.Role).
		SetNotes(req.Notes).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) || strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
			c.JSON(http.StatusConflict, gin.H{"error": "NPC is already linked to this campaign"})
			return
		}
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": link.ID})
}

func UpdateCampaignNPC(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ctx := c.Request.Context()
	link, err := db.Client.CampaignNPC.Get(ctx, id)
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
	var req struct {
		Role  string `json:"role"`
		Notes string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.Client.CampaignNPC.UpdateOneID(id).
		SetRole(req.Role).
		SetNotes(req.Notes).
		Exec(ctx); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func UnlinkCampaignNPC(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ctx := c.Request.Context()
	link, err := db.Client.CampaignNPC.Get(ctx, id)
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
	if err := db.Client.CampaignNPC.DeleteOneID(id).Exec(ctx); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func CreateAndLinkCampaignNPC(c *gin.Context) {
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
	var req struct {
		Name        string `json:"name"`
		Race        string `json:"race"`
		Class       string `json:"class"`
		Description string `json:"description"`
		Role        string `json:"role"`
		Notes       string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		WriteError(c, http.StatusBadRequest, strErr("name is required"))
		return
	}
	uid, ok := MustGetUserID(c)
	if !ok {
		WriteError(c, http.StatusUnauthorized, strErr("authentication required"))
		return
	}
	ctx := c.Request.Context()
	tx, err := db.Client.Tx(ctx)
	if err != nil {
		InternalError(c, err)
		return
	}
	createdNPC, err := tx.NPC.Create().
		SetUserID(uid).
		SetName(req.Name).
		SetRace(req.Race).
		SetClass(req.Class).
		SetDescription(req.Description).
		SetNotes("").
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		InternalError(c, err)
		return
	}
	link, err := tx.CampaignNPC.Create().
		SetCampaignID(campaignID).
		SetNpcID(createdNPC.ID).
		SetRole(req.Role).
		SetNotes(req.Notes).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		if ent.IsConstraintError(err) || strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
			c.JSON(http.StatusConflict, gin.H{"error": "NPC is already linked to this campaign"})
			return
		}
		InternalError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"npc_id": createdNPC.ID, "link_id": link.ID})
}
