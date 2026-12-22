package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/ent"
	"villum/ent/campaignmap"
	"villum/ent/campaignmappin"
)

type CampaignMap struct {
	ID         int64  `json:"id"`
	CampaignID int64  `json:"campaign_id"`
	Name       string `json:"name"`
	ImageURL   string `json:"image_url"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	GridSize   int    `json:"grid_size"`
	GridUnits  string `json:"grid_units"`
	IsActive   bool   `json:"is_active"`
	FogOfWar   string `json:"fog_of_war"`
}

type MapPin struct {
	ID               int64   `json:"id"`
	MapID            int64   `json:"map_id"`
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	X                float64 `json:"x"`
	Y                float64 `json:"y"`
	Icon             string  `json:"icon"`
	Color            string  `json:"color"`
	Description      string  `json:"description"`
	LinkedEntityType string  `json:"linked_entity_type"`
	LinkedEntityID   *int64  `json:"linked_entity_id,omitempty"`
	IsHidden         bool    `json:"is_hidden"`
	SortOrder        int     `json:"sort_order"`
	SnapToGrid       bool    `json:"snap_to_grid"`
}

func campaignMapResponse(m *ent.CampaignMap) CampaignMap {
	return CampaignMap{
		ID: m.ID, CampaignID: m.CampaignID, Name: m.Name, ImageURL: m.ImageURL,
		Width: m.Width, Height: m.Height, GridSize: m.GridSize, GridUnits: m.GridUnits,
		IsActive: m.IsActive, FogOfWar: m.FogOfWar,
	}
}

func mapPinResponse(p *ent.CampaignMapPin) MapPin {
	out := MapPin{
		ID: p.ID, MapID: p.MapID, Name: p.Name, Type: p.Type, X: p.X, Y: p.Y,
		Icon: p.Icon, Color: p.Color, Description: p.Description,
		LinkedEntityType: p.LinkedEntityType,
		IsHidden:         p.IsHidden, SortOrder: p.SortOrder, SnapToGrid: p.SnapToGrid,
	}
	if p.LinkedEntityID != 0 {
		v := p.LinkedEntityID
		out.LinkedEntityID = &v
	}
	return out
}

// resolveCampaignMap fetches a map by id, writing 404 when missing.
func resolveCampaignMap(c *gin.Context, mapID int64) (*ent.CampaignMap, bool) {
	m, err := db.Client.CampaignMap.Get(c.Request.Context(), mapID)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "map not found")
			return nil, false
		}
		WriteError(c, http.StatusInternalServerError, err)
		return nil, false
	}
	return m, true
}

func resolveMapPin(c *gin.Context, pinID int64) (*ent.CampaignMapPin, bool) {
	p, err := db.Client.CampaignMapPin.Get(c.Request.Context(), pinID)
	if err != nil {
		if ent.IsNotFound(err) {
			WriteNotFound(c, "pin not found")
			return nil, false
		}
		WriteError(c, http.StatusInternalServerError, err)
		return nil, false
	}
	return p, true
}

func ListCampaignMaps(c *gin.Context) {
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
	rows, err := db.Client.CampaignMap.Query().
		Where(campaignmap.CampaignID(campaignID)).
		Order(campaignmap.ByName()).
		All(c.Request.Context())
	if err != nil {
		InternalError(c, err)
		return
	}
	out := make([]CampaignMap, 0, len(rows))
	for _, m := range rows {
		out = append(out, campaignMapResponse(m))
	}
	c.JSON(http.StatusOK, out)
}

func CreateCampaignMap(c *gin.Context) {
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
	var m CampaignMap
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if m.GridUnits == "" {
		m.GridUnits = "ft"
	}
	created, err := db.Client.CampaignMap.Create().
		SetCampaignID(campaignID).
		SetName(m.Name).
		SetImageURL(m.ImageURL).
		SetWidth(m.Width).
		SetHeight(m.Height).
		SetGridSize(m.GridSize).
		SetGridUnits(m.GridUnits).
		SetFogOfWar("[]").
		Save(c.Request.Context())
	if err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": created.ID})
}

func UpdateCampaignMap(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, id)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req CampaignMap
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.GridUnits == "" {
		req.GridUnits = "ft"
	}
	if _, err := db.Client.CampaignMap.UpdateOneID(id).
		SetName(req.Name).
		SetImageURL(req.ImageURL).
		SetWidth(req.Width).
		SetHeight(req.Height).
		SetGridSize(req.GridSize).
		SetGridUnits(req.GridUnits).
		SetIsActive(req.IsActive).
		SetFogOfWar(req.FogOfWar).
		Save(c.Request.Context()); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func DeleteCampaignMap(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, id)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	ctx := c.Request.Context()
	tx, err := db.Client.Tx(ctx)
	if err != nil {
		InternalError(c, err)
		return
	}
	if _, err := tx.CampaignMapPin.Delete().
		Where(campaignmappin.MapID(id)).
		Exec(ctx); err != nil {
		_ = tx.Rollback()
		InternalError(c, err)
		return
	}
	if err := tx.CampaignMap.DeleteOneID(id).Exec(ctx); err != nil {
		_ = tx.Rollback()
		InternalError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func SetActiveCampaignMap(c *gin.Context) {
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
	mapID, err := strconv.ParseInt(c.Param("mapId"), 10, 64)
	if err != nil || mapID == 0 {
		WriteNotFound(c, "map not found")
		return
	}
	m, ok := resolveCampaignMap(c, mapID)
	if !ok {
		return
	}
	if m.CampaignID != campaignID {
		WriteNotFound(c, "map not found")
		return
	}
	ctx := c.Request.Context()
	tx, err := db.Client.Tx(ctx)
	if err != nil {
		InternalError(c, err)
		return
	}
	if _, err := tx.CampaignMap.Update().
		Where(campaignmap.CampaignID(campaignID)).
		SetIsActive(false).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		InternalError(c, err)
		return
	}
	if _, err := tx.CampaignMap.UpdateOneID(mapID).SetIsActive(true).Save(ctx); err != nil {
		_ = tx.Rollback()
		InternalError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func UpdateFogOfWar(c *gin.Context) {
	mapID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, mapID)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req struct {
		FogOfWar string `json:"fog_of_war"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.Client.CampaignMap.UpdateOneID(mapID).
		SetFogOfWar(req.FogOfWar).
		Exec(c.Request.Context()); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GetMapWalls returns the line-of-sight wall segments for a map.
func GetMapWalls(c *gin.Context) {
	mapID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, mapID)
	if !ok {
		return
	}
	if !isCampaignMember(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	walls := m.Walls
	if walls == "" {
		walls = "[]"
	}
	c.JSON(http.StatusOK, gin.H{"walls": json.RawMessage(walls)})
}

// UpdateMapWalls replaces the wall segments for a map (DM only).
func UpdateMapWalls(c *gin.Context) {
	mapID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, mapID)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var req struct {
		Walls json.RawMessage `json:"walls"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteError(c, http.StatusBadRequest, strErr("invalid walls payload"))
		return
	}
	var segs []struct {
		X1 float64 `json:"x1"`
		Y1 float64 `json:"y1"`
		X2 float64 `json:"x2"`
		Y2 float64 `json:"y2"`
	}
	if err := json.Unmarshal(req.Walls, &segs); err != nil {
		WriteError(c, http.StatusBadRequest, strErr("walls must be an array of segments"))
		return
	}
	if err := db.Client.CampaignMap.UpdateOneID(mapID).
		SetWalls(string(req.Walls)).
		Exec(c.Request.Context()); err != nil {
		WriteError(c, http.StatusInternalServerError, strErr("could not save walls"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func ListMapPins(c *gin.Context) {
	mapID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, mapID)
	if !ok {
		return
	}
	if !isCampaignMember(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	rows, err := db.Client.CampaignMapPin.Query().
		Where(campaignmappin.MapID(mapID)).
		Order(campaignmappin.BySortOrder(), campaignmappin.ByName()).
		All(c.Request.Context())
	if err != nil {
		InternalError(c, err)
		return
	}
	out := make([]MapPin, 0, len(rows))
	for _, p := range rows {
		out = append(out, mapPinResponse(p))
	}
	c.JSON(http.StatusOK, out)
}

func CreateMapPin(c *gin.Context) {
	mapID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	m, ok := resolveCampaignMap(c, mapID)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var p MapPin
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	create := db.Client.CampaignMapPin.Create().
		SetMapID(mapID).
		SetName(p.Name).
		SetType(p.Type).
		SetX(p.X).
		SetY(p.Y).
		SetIcon(p.Icon).
		SetColor(p.Color).
		SetDescription(p.Description).
		SetLinkedEntityType(p.LinkedEntityType).
		SetIsHidden(p.IsHidden).
		SetSortOrder(p.SortOrder).
		SetSnapToGrid(p.SnapToGrid)
	if p.LinkedEntityID != nil {
		create.SetLinkedEntityID(*p.LinkedEntityID)
	}
	created, err := create.Save(c.Request.Context())
	if err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": created.ID})
}

func UpdateMapPin(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	pin, ok := resolveMapPin(c, id)
	if !ok {
		return
	}
	m, ok := resolveCampaignMap(c, pin.MapID)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	var p MapPin
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	upd := db.Client.CampaignMapPin.UpdateOneID(id).
		SetName(p.Name).
		SetType(p.Type).
		SetX(p.X).
		SetY(p.Y).
		SetIcon(p.Icon).
		SetColor(p.Color).
		SetDescription(p.Description).
		SetLinkedEntityType(p.LinkedEntityType).
		SetIsHidden(p.IsHidden).
		SetSortOrder(p.SortOrder).
		SetSnapToGrid(p.SnapToGrid)
	if p.LinkedEntityID != nil {
		upd.SetLinkedEntityID(*p.LinkedEntityID)
	} else {
		upd.ClearLinkedEntityID()
	}
	if err := upd.Exec(c.Request.Context()); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func DeleteMapPin(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	pin, ok := resolveMapPin(c, id)
	if !ok {
		return
	}
	m, ok := resolveCampaignMap(c, pin.MapID)
	if !ok {
		return
	}
	if !isCampaignDM(c, m.CampaignID) {
		WriteError(c, http.StatusForbidden, errAccessDenied)
		return
	}
	if err := db.Client.CampaignMapPin.DeleteOneID(id).Exec(c.Request.Context()); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func GetActiveCampaignMap(c *gin.Context) {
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
	ctx := c.Request.Context()
	rows, err := db.Client.CampaignMap.Query().
		Where(campaignmap.CampaignID(campaignID), campaignmap.IsActive(true)).
		Limit(1).
		All(ctx)
	if err != nil {
		InternalError(c, err)
		return
	}
	var active *ent.CampaignMap
	if len(rows) > 0 {
		active = rows[0]
	} else {
		// No active map, return first one.
		rows, err = db.Client.CampaignMap.Query().
			Where(campaignmap.CampaignID(campaignID)).
			Order(ent.Asc(campaignmap.FieldID)).
			Limit(1).
			All(ctx)
		if err != nil {
			InternalError(c, err)
			return
		}
		if len(rows) > 0 {
			active = rows[0]
		}
	}
	if active == nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	}

	var fog [][]any
	json.Unmarshal([]byte(active.FogOfWar), &fog)

	pinRows, err := db.Client.CampaignMapPin.Query().
		Where(campaignmappin.MapID(active.ID), campaignmappin.IsHidden(false)).
		Order(campaignmappin.BySortOrder(), campaignmappin.ByName()).
		All(ctx)
	var pins []MapPin
	if err != nil {
		WriteError(c, http.StatusInternalServerError, err)
		return
	}
	for _, p := range pinRows {
		pins = append(pins, mapPinResponse(p))
	}

	c.JSON(http.StatusOK, gin.H{
		"map":  campaignMapResponse(active),
		"fog":  fog,
		"pins": pins,
	})
}
