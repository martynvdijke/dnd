package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/ent"
	"villum/ent/campaigntodo"
)

type CampaignTodoResponse struct {
	ID         int64  `json:"id"`
	CampaignID int64  `json:"campaign_id"`
	Title      string `json:"title"`
	Notes      string `json:"notes"`
	IsDone     bool   `json:"is_done"`
	DueDate    string `json:"due_date"`
	SortOrder  int    `json:"sort_order"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

func campaignTodoResponse(t *ent.CampaignTodo) CampaignTodoResponse {
	return CampaignTodoResponse{
		ID:         t.ID,
		CampaignID: t.CampaignID,
		Title:      t.Title,
		Notes:      t.Notes,
		IsDone:     t.IsDone,
		DueDate:    t.DueDate,
		SortOrder:  t.SortOrder,
		CreatedAt:  t.CreatedAt,
		UpdatedAt:  t.UpdatedAt,
	}
}

func sortCampaignTodos(items []CampaignTodoResponse) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].IsDone != items[j].IsDone {
			return !items[i].IsDone
		}
		if items[i].SortOrder != items[j].SortOrder {
			return items[i].SortOrder < items[j].SortOrder
		}
		return items[i].ID < items[j].ID
	})
}

func campaignTodoResponses(c *gin.Context, campaignID int64) ([]CampaignTodoResponse, error) {
	rows, err := db.Client.CampaignTodo.Query().
		Where(campaigntodo.CampaignID(campaignID)).
		All(c.Request.Context())
	if err != nil {
		return nil, err
	}
	out := make([]CampaignTodoResponse, 0, len(rows))
	for _, t := range rows {
		out = append(out, campaignTodoResponse(t))
	}
	sortCampaignTodos(out)
	return out, nil
}

func ListCampaignTodos(c *gin.Context) {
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
	out, err := campaignTodoResponses(c, campaignID)
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, out)
}

func CreateCampaignTodo(c *gin.Context) {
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
		Title     string `json:"title"`
		Notes     string `json:"notes"`
		DueDate   string `json:"due_date"`
		SortOrder int    `json:"sort_order"`
	}
	if !BindOr400(c, &req) {
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		WriteError(c, http.StatusBadRequest, strErr("title is required"))
		return
	}
	dueDate, err := normalizeCampaignQuestDueDate(req.DueDate)
	if err != nil {
		WriteError(c, http.StatusBadRequest, err)
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	t, err := db.Client.CampaignTodo.Create().
		SetCampaignID(campaignID).
		SetTitle(title).
		SetNotes(req.Notes).
		SetIsDone(false).
		SetDueDate(dueDate).
		SetSortOrder(req.SortOrder).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(c.Request.Context())
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusCreated, campaignTodoResponse(t))
}

func UpdateCampaignTodo(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid todo id"))
		return
	}
	t, err := db.Client.CampaignTodo.Get(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign todo not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, t.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req struct {
		Title     *string `json:"title"`
		Notes     *string `json:"notes"`
		IsDone    *bool   `json:"is_done"`
		DueDate   *string `json:"due_date"`
		SortOrder *int    `json:"sort_order"`
	}
	if !BindOr400(c, &req) {
		return
	}
	upd := db.Client.CampaignTodo.UpdateOneID(id).
		SetUpdatedAt(time.Now().UTC().Format(time.RFC3339))
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			WriteError(c, http.StatusBadRequest, strErr("title is required"))
			return
		}
		upd.SetTitle(title)
	}
	if req.Notes != nil {
		upd.SetNotes(*req.Notes)
	}
	if req.IsDone != nil {
		upd.SetIsDone(*req.IsDone)
	}
	if req.DueDate != nil {
		dueDate, err := normalizeCampaignQuestDueDate(*req.DueDate)
		if err != nil {
			WriteError(c, http.StatusBadRequest, err)
			return
		}
		upd.SetDueDate(dueDate)
	}
	if req.SortOrder != nil {
		upd.SetSortOrder(*req.SortOrder)
	}
	updated, err := upd.Save(c.Request.Context())
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, campaignTodoResponse(updated))
}

func DeleteCampaignTodo(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		WriteError(c, http.StatusBadRequest, strErr("invalid todo id"))
		return
	}
	t, err := db.Client.CampaignTodo.Get(c.Request.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "campaign todo not found")
			return
		}
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	if !isCampaignMember(c, t.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if err := db.Client.CampaignTodo.DeleteOneID(id).Exec(c.Request.Context()); err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(c, http.StatusOK, gin.H{"ok": true})
}
