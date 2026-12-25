package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/ent"
	"villum/ent/campaignlocationstate"
	"villum/ent/campaignmember"
	"villum/ent/campaignnote"
	"villum/ent/campaignquest"
)

// ─── Shared campaign quests ────────────────────────────────────────────────

type CampaignQuestResponse struct {
	ID                int64  `json:"id"`
	CampaignID        int64  `json:"campaign_id"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Status            string `json:"status"`
	Notes             string `json:"notes"`
	Objectives        string `json:"objectives"`
	Rewards           string `json:"rewards"`
	DueDate           string `json:"due_date"`
	LinkedNPCIDs      string `json:"linked_npc_ids"`
	LinkedLocationIDs string `json:"linked_location_ids"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

func campaignQuestResponse(q *ent.CampaignQuest) CampaignQuestResponse {
	return CampaignQuestResponse{
		ID: q.ID, CampaignID: q.CampaignID, Name: q.Name, Description: q.Description,
		Status: q.Status, Notes: q.Notes,
		Objectives: q.Objectives, Rewards: q.Rewards, DueDate: q.DueDate,
		LinkedNPCIDs: q.LinkedNpcIds, LinkedLocationIDs: q.LinkedLocationIds,
		CreatedAt: q.CreatedAt, UpdatedAt: q.UpdatedAt,
	}
}

type campaignQuestObjectiveInput struct {
	Text *string `json:"text"`
	Done *bool   `json:"done"`
}

func normalizeCampaignQuestObjectives(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "[]", nil
	}
	if !strings.HasPrefix(trimmed, "[") {
		return "", strErr("objectives must be a JSON array of objects with text and done")
	}
	var items []campaignQuestObjectiveInput
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return "", strErr("objectives must be a JSON array of objects with text and done")
	}
	for _, item := range items {
		if item.Text == nil {
			return "", strErr("objectives must be a JSON array of objects with text and done")
		}
	}
	return raw, nil
}

func normalizeCampaignQuestLinkedIDs(raw string, field string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "[]", nil
	}
	if !strings.HasPrefix(trimmed, "[") {
		return "", strErr(field + " must be a JSON array of integers")
	}
	var rawIDs []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &rawIDs); err != nil {
		return "", strErr(field + " must be a JSON array of integers")
	}
	for _, rawID := range rawIDs {
		item := strings.TrimSpace(string(rawID))
		if item == "" || item == "null" {
			return "", strErr(field + " must be a JSON array of integers")
		}
		var id int64
		if err := json.Unmarshal(rawID, &id); err != nil {
			return "", strErr(field + " must be a JSON array of integers")
		}
	}
	return raw, nil
}

func normalizeCampaignQuestDueDate(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	if _, err := time.Parse("2006-01-02", v); err != nil {
		return "", strErr("due_date must be YYYY-MM-DD")
	}
	return v, nil
}

func validCampaignQuestStatus(s string) bool {
	switch s {
	case "open", "in_progress", "done", "failed":
		return true
	}
	return false
}

func campaignQuestStatusRank(s string) int {
	switch s {
	case "open":
		return 0
	case "in_progress":
		return 1
	case "done":
		return 2
	case "failed":
		return 3
	}
	return 4
}

func sortCampaignQuests(items []CampaignQuestResponse) {
	sort.SliceStable(items, func(i, j int) bool {
		ri, rj := campaignQuestStatusRank(items[i].Status), campaignQuestStatusRank(items[j].Status)
		if ri != rj {
			return ri < rj
		}
		if items[i].UpdatedAt != items[j].UpdatedAt {
			return items[i].UpdatedAt > items[j].UpdatedAt
		}
		return items[i].ID > items[j].ID
	})
}

func campaignQuestResponses(c *gin.Context, campaignID int64) ([]CampaignQuestResponse, error) {
	rows, err := db.Client.CampaignQuest.Query().
		Where(campaignquest.CampaignID(campaignID)).
		All(c.Request.Context())
	if err != nil {
		return nil, err
	}
	out := make([]CampaignQuestResponse, 0, len(rows))
	for _, q := range rows {
		out = append(out, campaignQuestResponse(q))
	}
	sortCampaignQuests(out)
	return out, nil
}

func ListCampaignQuests(c *gin.Context) {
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
	out, err := campaignQuestResponses(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, out)
}

func CreateCampaignQuest(c *gin.Context) {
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
	var req struct {
		Name              string `json:"name"`
		Description       string `json:"description"`
		Status            string `json:"status"`
		Notes             string `json:"notes"`
		Objectives        string `json:"objectives"`
		Rewards           string `json:"rewards"`
		DueDate           string `json:"due_date"`
		LinkedNPCIDs      string `json:"linked_npc_ids"`
		LinkedLocationIDs string `json:"linked_location_ids"`
	}
	if !BindOr400(c, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		WriteError(c, http.StatusBadRequest, strErr("name is required"))
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "open"
	}
	if !validCampaignQuestStatus(status) {
		WriteError(c, http.StatusBadRequest, strErr("status must be open, in_progress, done, or failed"))
		return
	}
	objectives, err := normalizeCampaignQuestObjectives(req.Objectives)
	if err != nil {
		WriteError(c, http.StatusBadRequest, err)
		return
	}
	linkedNPCIDs, err := normalizeCampaignQuestLinkedIDs(req.LinkedNPCIDs, "linked_npc_ids")
	if err != nil {
		WriteError(c, http.StatusBadRequest, err)
		return
	}
	linkedLocationIDs, err := normalizeCampaignQuestLinkedIDs(req.LinkedLocationIDs, "linked_location_ids")
	if err != nil {
		WriteError(c, http.StatusBadRequest, err)
		return
	}
	dueDate, err := normalizeCampaignQuestDueDate(req.DueDate)
	if err != nil {
		WriteError(c, http.StatusBadRequest, err)
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	q, err := db.Client.CampaignQuest.Create().
		SetCampaignID(campaignID).
		SetName(req.Name).
		SetDescription(req.Description).
		SetStatus(status).
		SetNotes(req.Notes).
		SetObjectives(objectives).
		SetRewards(req.Rewards).
		SetDueDate(dueDate).
		SetLinkedNpcIds(linkedNPCIDs).
		SetLinkedLocationIds(linkedLocationIDs).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(c.Request.Context())
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusCreated, campaignQuestResponse(q))
}

func UpdateCampaignQuest(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid quest id"))
		return
	}
	q, err := db.Client.CampaignQuest.Get(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign quest not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, q.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req struct {
		Name              *string `json:"name"`
		Description       *string `json:"description"`
		Status            *string `json:"status"`
		Notes             *string `json:"notes"`
		Objectives        *string `json:"objectives"`
		Rewards           *string `json:"rewards"`
		DueDate           *string `json:"due_date"`
		LinkedNPCIDs      *string `json:"linked_npc_ids"`
		LinkedLocationIDs *string `json:"linked_location_ids"`
	}
	if !BindOr400(c, &req) {
		return
	}
	upd := db.Client.CampaignQuest.UpdateOneID(id).
		SetUpdatedAt(time.Now().UTC().Format(time.RFC3339))
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			WriteError(c, http.StatusBadRequest, strErr("name is required"))
			return
		}
		upd.SetName(name)
	}
	if req.Description != nil {
		upd.SetDescription(*req.Description)
	}
	if req.Status != nil {
		status := strings.TrimSpace(*req.Status)
		if !validCampaignQuestStatus(status) {
			WriteError(c, http.StatusBadRequest, strErr("status must be open, in_progress, done, or failed"))
			return
		}
		upd.SetStatus(status)
	}
	if req.Notes != nil {
		upd.SetNotes(*req.Notes)
	}
	if req.Objectives != nil {
		objectives, err := normalizeCampaignQuestObjectives(*req.Objectives)
		if err != nil {
			WriteError(c, http.StatusBadRequest, err)
			return
		}
		upd.SetObjectives(objectives)
	}
	if req.Rewards != nil {
		upd.SetRewards(*req.Rewards)
	}
	if req.DueDate != nil {
		dueDate, err := normalizeCampaignQuestDueDate(*req.DueDate)
		if err != nil {
			WriteError(c, http.StatusBadRequest, err)
			return
		}
		upd.SetDueDate(dueDate)
	}
	if req.LinkedNPCIDs != nil {
		linkedNPCIDs, err := normalizeCampaignQuestLinkedIDs(*req.LinkedNPCIDs, "linked_npc_ids")
		if err != nil {
			WriteError(c, http.StatusBadRequest, err)
			return
		}
		upd.SetLinkedNpcIds(linkedNPCIDs)
	}
	if req.LinkedLocationIDs != nil {
		linkedLocationIDs, err := normalizeCampaignQuestLinkedIDs(*req.LinkedLocationIDs, "linked_location_ids")
		if err != nil {
			WriteError(c, http.StatusBadRequest, err)
			return
		}
		upd.SetLinkedLocationIds(linkedLocationIDs)
	}
	updated, err := upd.Save(c.Request.Context())
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, campaignQuestResponse(updated))
}

func DeleteCampaignQuest(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid quest id"))
		return
	}
	q, err := db.Client.CampaignQuest.Get(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign quest not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, q.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if err := db.Client.CampaignQuest.DeleteOneID(id).Exec(c.Request.Context()); err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, gin.H{"ok": true})
}

// ─── Campaign locations / travel tracking ──────────────────────────────────

type CampaignLocationResponse struct {
	ID           int64    `json:"id"`
	CampaignID   int64    `json:"campaign_id"`
	LocationID   int64    `json:"location_id"`
	Relationship string   `json:"relationship"`
	Notes        string   `json:"notes"`
	VisitedAt    *string  `json:"visited_at"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
	LocationName string   `json:"location_name"`
	LocationType string   `json:"location_type"`
	Latitude     *float64 `json:"latitude"`
	Longitude    *float64 `json:"longitude"`
	Description  string   `json:"description"`
}

func nullableTimeString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func campaignLocationResponse(state *ent.CampaignLocationState) CampaignLocationResponse {
	resp := CampaignLocationResponse{
		ID: state.ID, CampaignID: state.CampaignID, LocationID: state.LocationID,
		Relationship: state.Relationship, Notes: state.Notes,
		VisitedAt: nullableTimeString(state.VisitedAt),
		CreatedAt: state.CreatedAt, UpdatedAt: state.UpdatedAt,
	}
	if loc := state.Edges.Location; loc != nil {
		resp.LocationName = loc.Name
		resp.LocationType = loc.Type
		resp.Description = loc.Description
		if loc.Latitude != 0 {
			v := loc.Latitude
			resp.Latitude = &v
		}
		if loc.Longitude != 0 {
			v := loc.Longitude
			resp.Longitude = &v
		}
	}
	return resp
}

func validCampaignLocationRelationship(s string) bool {
	switch s {
	case "current", "visited", "plan", "quest", "other":
		return true
	}
	return false
}

func sortCampaignLocations(items []CampaignLocationResponse) {
	sort.SliceStable(items, func(i, j int) bool {
		ci, cj := items[i].Relationship == "current", items[j].Relationship == "current"
		if ci != cj {
			return ci
		}
		if items[i].UpdatedAt != items[j].UpdatedAt {
			return items[i].UpdatedAt > items[j].UpdatedAt
		}
		return items[i].ID > items[j].ID
	})
}

func campaignLocationResponses(c *gin.Context, campaignID int64) ([]CampaignLocationResponse, error) {
	rows, err := db.Client.CampaignLocationState.Query().
		Where(campaignlocationstate.CampaignID(campaignID)).
		WithLocation().
		All(c.Request.Context())
	if err != nil {
		return nil, err
	}
	out := make([]CampaignLocationResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, campaignLocationResponse(row))
	}
	sortCampaignLocations(out)
	return out, nil
}

func demoteOtherCurrentLocations(c *gin.Context, campaignID, exceptID int64) error {
	upd := db.Client.CampaignLocationState.Update().
		Where(
			campaignlocationstate.CampaignID(campaignID),
			campaignlocationstate.Relationship("current"),
		).
		SetRelationship("visited").
		SetUpdatedAt(time.Now().UTC().Format(time.RFC3339))
	if exceptID != 0 {
		upd = upd.Where(campaignlocationstate.IDNEQ(exceptID))
	}
	_, err := upd.Save(c.Request.Context())
	return err
}

func loadCampaignLocationResponse(c *gin.Context, id int64) (*CampaignLocationResponse, error) {
	row, err := db.Client.CampaignLocationState.Query().
		Where(campaignlocationstate.ID(id)).
		WithLocation().
		Only(c.Request.Context())
	if err != nil {
		return nil, err
	}
	resp := campaignLocationResponse(row)
	return &resp, nil
}

func ListCampaignLocations(c *gin.Context) {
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
	out, err := campaignLocationResponses(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, out)
}

func CreateCampaignLocation(c *gin.Context) {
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
	var req struct {
		LocationID   int64   `json:"location_id"`
		Relationship *string `json:"relationship"`
		Notes        *string `json:"notes"`
	}
	if !BindOr400(c, &req) {
		return
	}
	if req.LocationID == 0 {
		WriteError(c, http.StatusBadRequest, strErr("location_id is required"))
		return
	}
	ctx := c.Request.Context()
	if _, err := db.Client.Location.Get(ctx, req.LocationID); err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "location not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	relationship := "visited"
	if req.Relationship != nil && strings.TrimSpace(*req.Relationship) != "" {
		relationship = strings.TrimSpace(*req.Relationship)
	}
	if !validCampaignLocationRelationship(relationship) {
		WriteError(c, http.StatusBadRequest, strErr("relationship must be current, visited, plan, quest, or other"))
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	existing, err := db.Client.CampaignLocationState.Query().
		Where(
			campaignlocationstate.CampaignID(campaignID),
			campaignlocationstate.LocationID(req.LocationID),
		).
		Order(ent.Asc(campaignlocationstate.FieldID)).
		Limit(1).
		All(ctx)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if len(existing) > 0 {
		row := existing[0]
		if relationship == "current" {
			if err := demoteOtherCurrentLocations(c, campaignID, row.ID); err != nil {
				WriteError(c, http.StatusInternalServerError, err)
				return
			}
		}
		upd := db.Client.CampaignLocationState.UpdateOneID(row.ID).
			SetRelationship(relationship).
			SetUpdatedAt(now)
		if req.Notes != nil {
			upd.SetNotes(*req.Notes)
		}
		if _, err := upd.Save(ctx); err != nil {
			WriteError(c, http.StatusInternalServerError, err)
			return
		}
		resp, err := loadCampaignLocationResponse(c, row.ID)
		if err != nil {
			WriteError(c, http.StatusInternalServerError, err)
			return
		}
		WriteJSON(c, http.StatusOK, resp)
		return
	}
	if relationship == "current" {
		if err := demoteOtherCurrentLocations(c, campaignID, 0); err != nil {
			WriteError(c, http.StatusInternalServerError, err)
			return
		}
	}
	notes := ""
	if req.Notes != nil {
		notes = *req.Notes
	}
	created, err := db.Client.CampaignLocationState.Create().
		SetCampaignID(campaignID).
		SetLocationID(req.LocationID).
		SetRelationship(relationship).
		SetNotes(notes).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	resp, err := loadCampaignLocationResponse(c, created.ID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusCreated, resp)
}

func UpdateCampaignLocation(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid location state id"))
		return
	}
	ctx := c.Request.Context()
	row, err := db.Client.CampaignLocationState.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign location not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, row.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req struct {
		LocationID   *int64  `json:"location_id"`
		Relationship *string `json:"relationship"`
		Notes        *string `json:"notes"`
		VisitedAt    *string `json:"visited_at"`
	}
	if !BindOr400(c, &req) {
		return
	}
	upd := db.Client.CampaignLocationState.UpdateOneID(id).
		SetUpdatedAt(time.Now().UTC().Format(time.RFC3339))
	if req.LocationID != nil {
		if *req.LocationID <= 0 {
			WriteError(c, http.StatusBadRequest, strErr("location_id must be positive"))
			return
		}
		if _, err := db.Client.Location.Get(ctx, *req.LocationID); err != nil {
			if ent.IsNotFound(err) {
				WriteNotFound(c, "location not found")
				return
			}
			WriteError(c, http.StatusInternalServerError, err)
			return
		}
		existing, err := db.Client.CampaignLocationState.Query().
			Where(
				campaignlocationstate.CampaignID(row.CampaignID),
				campaignlocationstate.LocationID(*req.LocationID),
				campaignlocationstate.IDNEQ(id),
			).
			Limit(1).
			All(ctx)
		if err != nil {
			WriteError(c, http.StatusInternalServerError, err)
			return
		}
		if len(existing) > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "location is already linked to this campaign"})
			return
		}
		upd.SetLocationID(*req.LocationID)
	}
	if req.Relationship != nil {
		relationship := strings.TrimSpace(*req.Relationship)
		if !validCampaignLocationRelationship(relationship) {
			WriteError(c, http.StatusBadRequest, strErr("relationship must be current, visited, plan, quest, or other"))
			return
		}
		if relationship == "current" {
			if err := demoteOtherCurrentLocations(c, row.CampaignID, id); err != nil {
				WriteError(c, http.StatusInternalServerError, err)
				return
			}
		}
		upd.SetRelationship(relationship)
	}
	if req.Notes != nil {
		upd.SetNotes(*req.Notes)
	}
	if req.VisitedAt != nil {
		raw := strings.TrimSpace(*req.VisitedAt)
		if raw == "" {
			upd.ClearVisitedAt()
		} else {
			t, ok := parseFlexibleTime(raw)
			if !ok {
				WriteError(c, http.StatusBadRequest, strErr("visited_at must be an ISO 8601 timestamp"))
				return
			}
			upd.SetVisitedAt(t)
		}
	}
	if _, err := upd.Save(ctx); err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	resp, err := loadCampaignLocationResponse(c, id)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, resp)
}

func DeleteCampaignLocation(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid location state id"))
		return
	}
	row, err := db.Client.CampaignLocationState.Get(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign location not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, row.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if err := db.Client.CampaignLocationState.DeleteOneID(id).Exec(c.Request.Context()); err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, gin.H{"ok": true})
}

// ─── Shared campaign notes ─────────────────────────────────────────────────

type CampaignNoteResponse struct {
	ID         int64  `json:"id"`
	CampaignID int64  `json:"campaign_id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Visibility string `json:"visibility"`
	Status     string `json:"status"`
	LinkedType string `json:"linked_type"`
	LinkedID   *int64 `json:"linked_id"`
	CreatedBy  int64  `json:"created_by"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

func campaignNoteResponse(n *ent.CampaignNote) CampaignNoteResponse {
	return CampaignNoteResponse{
		ID: n.ID, CampaignID: n.CampaignID, Title: n.Title, Content: n.Content,
		Visibility: n.Visibility, Status: n.Status, LinkedType: n.LinkedType,
		LinkedID: n.LinkedID, CreatedBy: n.CreatedBy, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
	}
}

func validCampaignNoteVisibility(s string) bool {
	return s == "party" || s == "dm"
}

func validCampaignNoteStatus(s string) bool {
	return s == "open" || s == "resolved"
}

func sortCampaignNotes(items []CampaignNoteResponse) {
	sort.SliceStable(items, func(i, j int) bool {
		ri, rj := 0, 0
		if items[i].Status == "resolved" {
			ri = 1
		}
		if items[j].Status == "resolved" {
			rj = 1
		}
		if ri != rj {
			return ri < rj
		}
		if items[i].UpdatedAt != items[j].UpdatedAt {
			return items[i].UpdatedAt > items[j].UpdatedAt
		}
		return items[i].ID > items[j].ID
	})
}

func visibleCampaignNoteResponses(c *gin.Context, campaignID int64, includeDM bool) ([]CampaignNoteResponse, error) {
	q := db.Client.CampaignNote.Query().Where(campaignnote.CampaignID(campaignID))
	if !includeDM {
		q = q.Where(campaignnote.VisibilityNEQ("dm"))
	}
	rows, err := q.All(c.Request.Context())
	if err != nil {
		return nil, err
	}
	out := make([]CampaignNoteResponse, 0, len(rows))
	for _, n := range rows {
		out = append(out, campaignNoteResponse(n))
	}
	sortCampaignNotes(out)
	return out, nil
}

func ListCampaignNotes(c *gin.Context) {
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
	out, err := visibleCampaignNoteResponses(c, campaignID, isCampaignDM(c, campaignID))
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, out)
}

func CreateCampaignNote(c *gin.Context) {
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
	var req struct {
		Title      string `json:"title"`
		Content    string `json:"content"`
		Visibility string `json:"visibility"`
		Status     string `json:"status"`
		LinkedType string `json:"linked_type"`
		LinkedID   *int64 `json:"linked_id"`
	}
	if !BindOr400(c, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		WriteError(c, http.StatusBadRequest, strErr("title is required"))
		return
	}
	visibility := strings.TrimSpace(req.Visibility)
	if visibility == "" {
		visibility = "party"
	}
	if !validCampaignNoteVisibility(visibility) {
		WriteError(c, http.StatusBadRequest, strErr("visibility must be party or dm"))
		return
	}
	if visibility == "dm" && !isCampaignDM(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "open"
	}
	if !validCampaignNoteStatus(status) {
		WriteError(c, http.StatusBadRequest, strErr("status must be open or resolved"))
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	createdBy, _ := MustGetUserID(c)
	create := db.Client.CampaignNote.Create().
		SetCampaignID(campaignID).
		SetTitle(req.Title).
		SetContent(req.Content).
		SetVisibility(visibility).
		SetStatus(status).
		SetLinkedType(req.LinkedType).
		SetCreatedBy(createdBy).
		SetCreatedAt(now).
		SetUpdatedAt(now)
	if req.LinkedID != nil {
		create.SetLinkedID(*req.LinkedID)
	}
	n, err := create.Save(c.Request.Context())
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusCreated, campaignNoteResponse(n))
}

func UpdateCampaignNote(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid note id"))
		return
	}
	ctx := c.Request.Context()
	n, err := db.Client.CampaignNote.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign note not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, n.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	dm := isCampaignDM(c, n.CampaignID)
	if n.Visibility == "dm" && !dm {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req struct {
		Title      *string `json:"title"`
		Content    *string `json:"content"`
		Visibility *string `json:"visibility"`
		Status     *string `json:"status"`
		LinkedType *string `json:"linked_type"`
		LinkedID   *int64  `json:"linked_id"`
	}
	if !BindOr400(c, &req) {
		return
	}
	upd := db.Client.CampaignNote.UpdateOneID(id).
		SetUpdatedAt(time.Now().UTC().Format(time.RFC3339))
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			WriteError(c, http.StatusBadRequest, strErr("title is required"))
			return
		}
		upd.SetTitle(title)
	}
	if req.Content != nil {
		upd.SetContent(*req.Content)
	}
	if req.Visibility != nil {
		visibility := strings.TrimSpace(*req.Visibility)
		if !validCampaignNoteVisibility(visibility) {
			WriteError(c, http.StatusBadRequest, strErr("visibility must be party or dm"))
			return
		}
		if visibility == "dm" && !dm {
			WriteError(c, http.StatusForbidden, errAccessDenied)
			return
		}
		upd.SetVisibility(visibility)
	}
	if req.Status != nil {
		status := strings.TrimSpace(*req.Status)
		if !validCampaignNoteStatus(status) {
			WriteError(c, http.StatusBadRequest, strErr("status must be open or resolved"))
			return
		}
		upd.SetStatus(status)
	}
	if req.LinkedType != nil {
		upd.SetLinkedType(*req.LinkedType)
	}
	if req.LinkedID != nil {
		upd.SetLinkedID(*req.LinkedID)
	}
	updated, err := upd.Save(ctx)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, campaignNoteResponse(updated))
}

func DeleteCampaignNote(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid note id"))
		return
	}
	n, err := db.Client.CampaignNote.Get(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign note not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, n.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if n.Visibility == "dm" && !isCampaignDM(c, n.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if err := db.Client.CampaignNote.DeleteOneID(id).Exec(c.Request.Context()); err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, gin.H{"ok": true})
}

// ─── Campaign hub aggregate ────────────────────────────────────────────────

type CampaignHubCampaign struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	PartyName   string `json:"party_name"`
	Description string `json:"description"`
	MyRole      string `json:"my_role"`
}

type CampaignHistoryItem struct {
	Type   string `json:"type"`
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Date   string `json:"date"`
}

type CampaignHubStats struct {
	Members          int `json:"members"`
	Characters       int `json:"characters"`
	OpenQuests       int `json:"open_quests"`
	OpenTodos        int `json:"open_todos"`
	VisitedLocations int `json:"visited_locations"`
	OpenNotes        int `json:"open_notes"`
}

type CampaignHubResponse struct {
	Campaign        CampaignHubCampaign        `json:"campaign"`
	CurrentLocation *CampaignLocationResponse  `json:"current_location"`
	Locations       []CampaignLocationResponse `json:"locations"`
	SharedQuests    []CampaignQuestResponse    `json:"shared_quests"`
	Todos           []CampaignTodoResponse     `json:"todos"`
	Notes           []CampaignNoteResponse     `json:"notes"`
	RecentHistory   []CampaignHistoryItem      `json:"recent_history"`
	Stats           CampaignHubStats           `json:"stats"`
}

func campaignHistoryItems(c *gin.Context, campaignID int64) ([]CampaignHistoryItem, error) {
	ctx := c.Request.Context()
	items := make([]CampaignHistoryItem, 0)

	// Timeline events
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT id, title, COALESCE(description,''), COALESCE(event_date,''), COALESCE(created_at,'')
		 FROM campaign_timeline_events WHERE campaign_id=?
		 ORDER BY event_date DESC, id DESC LIMIT 12`, campaignID); err == nil {
		for rows.Next() {
			var id int64
			var title, detail, date, created string
			if rows.Scan(&id, &title, &detail, &date, &created) == nil {
				if date == "" {
					date = created
				}
				items = append(items, CampaignHistoryItem{Type: "timeline", ID: id, Title: title, Detail: detail, Date: date})
			}
		}
		rows.Close()
	}

	// Recaps
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT id, title, COALESCE(content,''), COALESCE(created_at,''), COALESCE(session_start_date,'')
		 FROM campaign_recaps WHERE campaign_id=?
		 ORDER BY created_at DESC, id DESC LIMIT 12`, campaignID); err == nil {
		for rows.Next() {
			var id int64
			var title, detail, date, sessionDate string
			if rows.Scan(&id, &title, &detail, &date, &sessionDate) == nil {
				if date == "" {
					date = sessionDate
				}
				items = append(items, CampaignHistoryItem{Type: "recap", ID: id, Title: title, Detail: detail, Date: date})
			}
		}
		rows.Close()
	}

	// Character sessions
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT s.id, COALESCE(s.title,''), COALESCE(s.notes,''), COALESCE(s.session_date,''), COALESCE(s.created_at,'')
		 FROM sessions s JOIN characters c ON s.character_id=c.id `+campaignCharacterJoinSQL+`
		 WHERE cm.campaign_id=? ORDER BY s.session_date DESC, s.id DESC LIMIT 12`, campaignID); err == nil {
		for rows.Next() {
			var id int64
			var title, detail, date, created string
			if rows.Scan(&id, &title, &detail, &date, &created) == nil {
				if date == "" {
					date = created
				}
				items = append(items, CampaignHistoryItem{Type: "session", ID: id, Title: title, Detail: detail, Date: date})
			}
		}
		rows.Close()
	}

	// Character journal entries
	if rows, err := db.DB.QueryContext(ctx,
		`SELECT j.id, COALESCE(j.title,''), COALESCE(j.entry,''), COALESCE(j.entry_date,''), COALESCE(j.created_at,'')
		 FROM journal j JOIN characters c ON j.character_id=c.id `+campaignCharacterJoinSQL+`
		 WHERE cm.campaign_id=? ORDER BY j.entry_date DESC, j.id DESC LIMIT 12`, campaignID); err == nil {
		for rows.Next() {
			var id int64
			var title, detail, date, created string
			if rows.Scan(&id, &title, &detail, &date, &created) == nil {
				if date == "" {
					date = created
				}
				items = append(items, CampaignHistoryItem{Type: "journal", ID: id, Title: title, Detail: detail, Date: date})
			}
		}
		rows.Close()
	}

	sort.SliceStable(items, func(i, j int) bool {
		ti, oki := parseFlexibleTime(items[i].Date)
		tj, okj := parseFlexibleTime(items[j].Date)
		if oki && okj {
			if !ti.Equal(tj) {
				return ti.After(tj)
			}
		} else if oki != okj {
			return oki
		}
		if items[i].Date != items[j].Date {
			return items[i].Date > items[j].Date
		}
		if items[i].Type != items[j].Type {
			return items[i].Type < items[j].Type
		}
		return items[i].ID > items[j].ID
	})
	if len(items) > 12 {
		items = items[:12]
	}
	return items, nil
}

func GetCampaignHub(c *gin.Context) {
	campaignID, ok := ParseCampaignID(c)
	if !ok {
		WriteError(c, http.StatusBadRequest, strErr("invalid campaign id"))
		return
	}
	ctx := c.Request.Context()
	ca, err := db.Client.Campaign.Get(ctx, campaignID)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, campaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	locations, err := campaignLocationResponses(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	quests, err := campaignQuestResponses(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	todos, err := campaignTodoResponses(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	includeDM := isCampaignDM(c, campaignID)
	notes, err := visibleCampaignNoteResponses(c, campaignID, includeDM)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	history, err := campaignHistoryItems(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}

	var current *CampaignLocationResponse
	for i := range locations {
		if locations[i].Relationship == "current" {
			copy := locations[i]
			current = &copy
			break
		}
	}
	openQuests := 0
	for _, q := range quests {
		if q.Status == "open" || q.Status == "in_progress" {
			openQuests++
		}
	}
	openNotes := 0
	for _, n := range notes {
		if n.Status == "open" {
			openNotes++
		}
	}
	openTodos := 0
	for _, t := range todos {
		if !t.IsDone {
			openTodos++
		}
	}
	resp := CampaignHubResponse{
		Campaign: CampaignHubCampaign{
			ID: ca.ID, Name: ca.Name, PartyName: ca.PartyName,
			Description: ca.Description, MyRole: campaignMyRole(c, campaignID),
		},
		CurrentLocation: current,
		Locations:       locations,
		SharedQuests:    quests,
		Todos:           todos,
		Notes:           notes,
		RecentHistory:   history,
		Stats: CampaignHubStats{
			Members:          campaignMemberCount(ctx, campaignID),
			Characters:       campaignCharacterCount(ctx, campaignID),
			OpenQuests:       openQuests,
			OpenTodos:        openTodos,
			VisitedLocations: len(locations),
			OpenNotes:        openNotes,
		},
	}
	WriteJSON(c, http.StatusOK, resp)
}

// ─── Shared helpers ────────────────────────────────────────────────────────

func ensureCampaignExists(c *gin.Context, campaignID int64) bool {
	if _, err := db.Client.Campaign.Get(c.Request.Context(), campaignID); err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign not found")
			return false
		}
		WriteError(c, http.StatusInternalServerError, err)
		return false
	}
	return true
}

func campaignMyRole(c *gin.Context, campaignID int64) string {
	if isCampaignDM(c, campaignID) {
		return "dm"
	}
	uid, ok := MustGetUserID(c)
	if !ok {
		return "player"
	}
	ms, err := db.Client.CampaignMember.Query().
		Where(campaignmember.CampaignID(campaignID), campaignmember.UserID(uid)).
		Limit(1).
		All(c.Request.Context())
	if err == nil && len(ms) > 0 {
		return ms[0].Role
	}
	return "player"
}

func campaignMemberCount(ctx context.Context, campaignID int64) int {
	var n int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM (
			SELECT user_id FROM campaign_members WHERE campaign_id=?
			UNION
			SELECT user_id FROM campaigns WHERE id=?
		)`, campaignID, campaignID).Scan(&n); err != nil {
		return 0
	}
	return n
}

func campaignCharacterCount(ctx context.Context, campaignID int64) int {
	var n int
	if err := db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM campaign_characters WHERE campaign_id=?`, campaignID).Scan(&n); err != nil {
		return 0
	}
	return n
}

func campaignActiveQuestCount(ctx context.Context, campaignID int64) int {
	var charQuests, shared int
	_ = db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM quests q
		 JOIN characters c ON q.character_id=c.id `+campaignCharacterJoinSQL+`
		 WHERE cm.campaign_id=? AND q.status IN ('active','available')`, campaignID).Scan(&charQuests)
	shared, _ = db.Client.CampaignQuest.Query().
		Where(
			campaignquest.CampaignID(campaignID),
			campaignquest.StatusIn("open", "in_progress"),
		).
		Count(ctx)
	return charQuests + shared
}

func campaignCurrentLocationName(ctx context.Context, campaignID int64) *string {
	rows, err := db.Client.CampaignLocationState.Query().
		Where(
			campaignlocationstate.CampaignID(campaignID),
			campaignlocationstate.Relationship("current"),
		).
		WithLocation().
		Order(ent.Desc(campaignlocationstate.FieldUpdatedAt), ent.Desc(campaignlocationstate.FieldID)).
		Limit(1).
		All(ctx)
	if err != nil || len(rows) == 0 || rows[0].Edges.Location == nil {
		return nil
	}
	name := rows[0].Edges.Location.Name
	return &name
}

var flexibleTimeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02",
}

func parseFlexibleTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	for _, layout := range flexibleTimeLayouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func campaignLastActivityAt(ctx context.Context, campaignID int64, createdAt string) *string {
	var latest time.Time
	found := false
	consider := func(raw string) {
		if t, ok := parseFlexibleTime(raw); ok {
			if !found || t.After(latest) {
				latest = t
				found = true
			}
		}
	}
	consider(createdAt)

	collect := func(query string) {
		rows, err := db.DB.QueryContext(ctx, query, campaignID)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var a, b string
			if rows.Scan(&a, &b) == nil {
				consider(a)
				consider(b)
			}
		}
	}
	collect(`SELECT COALESCE(event_date,''), COALESCE(created_at,'') FROM campaign_timeline_events WHERE campaign_id=?`)
	collect(`SELECT COALESCE(created_at,''), '' FROM campaign_recaps WHERE campaign_id=?`)
	collect(`SELECT COALESCE(s.session_date,''), COALESCE(s.created_at,'')
		FROM sessions s JOIN characters c ON s.character_id=c.id ` + campaignCharacterJoinSQL + `
		WHERE cm.campaign_id=?`)
	collect(`SELECT COALESCE(j.entry_date,''), COALESCE(j.created_at,'')
		FROM journal j JOIN characters c ON j.character_id=c.id ` + campaignCharacterJoinSQL + `
		WHERE cm.campaign_id=?`)

	if !found {
		return nil
	}
	formatted := latest.UTC().Format(time.RFC3339)
	return &formatted
}
