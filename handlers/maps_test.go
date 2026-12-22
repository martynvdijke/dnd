package handlers

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/handlers/testutil"
)

func TestCampaignMapsFullCycle(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "MapCamp", "Testers", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/campaigns/:id/maps", CreateCampaignMap)
		auth.GET("/campaigns/:id/maps", ListCampaignMaps)
		auth.PUT("/maps/:id", UpdateCampaignMap)
		auth.DELETE("/maps/:id", DeleteCampaignMap)
		auth.POST("/campaigns/:id/maps/:mapId/activate", SetActiveCampaignMap)
		auth.GET("/campaigns/:id/maps/active", GetActiveCampaignMap)
		auth.POST("/maps/:id/pins", CreateMapPin)
		auth.GET("/maps/:id/pins", ListMapPins)
		auth.PUT("/map-pins/:id", UpdateMapPin)
		auth.DELETE("/map-pins/:id", DeleteMapPin)
		auth.PUT("/maps/:id/fog", UpdateFogOfWar)
	})

	t.Run("create map returns 201", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/maps", map[string]any{
			"name": "World Map", "width": 1000, "height": 800, "grid_size": 50,
		})
		testutil.AssertStatus(t, w, 201)
	})

	t.Run("list maps returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/campaigns/1/maps")
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("activate and get active map returns 200", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/maps/1/activate", nil)
		testutil.AssertStatus(t, w, 200)

		w = testutil.Get(t, r, "/api/campaigns/1/maps/active")
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("create pin returns 201", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/maps/1/pins", map[string]any{
			"name": "Waterdeep", "type": "city", "x": 500, "y": 300,
			"icon": "fa-city", "description": "City of Splendors",
		})
		testutil.AssertStatus(t, w, 201)
	})

	t.Run("list pins returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/maps/1/pins")
		testutil.AssertStatus(t, w, 200)
	})

	t.Run("update fog of war returns 200", func(t *testing.T) {
		w := testutil.PutJSON(t, r, "/api/maps/1/fog", map[string]any{
			"fog_of_war": `[]`,
		})
		testutil.AssertStatus(t, w, 200)
	})
}

func TestMapsEdgeCases(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 1, "EdgeMap", "Edgers", 1)

	r := testutil.NewRouter(func(auth *gin.RouterGroup) {
		auth.POST("/campaigns/:id/maps/:mapId/activate", SetActiveCampaignMap)
		auth.GET("/campaigns/:id/maps/active", GetActiveCampaignMap)
	})

	t.Run("activate non-existent map returns 404", func(t *testing.T) {
		w := testutil.PostJSON(t, r, "/api/campaigns/1/maps/999/activate", nil)
		testutil.AssertStatus(t, w, 404)
	})

	t.Run("get active with no maps returns 200", func(t *testing.T) {
		w := testutil.Get(t, r, "/api/campaigns/1/maps/active")
		testutil.AssertStatus(t, w, 200)
	})
}

func TestCampaignMapsAuthorizationAndExtensions(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "dm", "user")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "outsider", "user")
	testutil.SeedUser(t, 4, "otherdm", "user")
	testutil.SeedCampaign(t, 1, "CampA", "Party", 1)
	testutil.SeedCampaignMember(t, 1, 2, "player")
	testutil.SeedCampaign(t, 2, "CampB", "Other", 4)

	routes := func(auth *gin.RouterGroup) {
		auth.POST("/campaigns/:id/maps", CreateCampaignMap)
		auth.GET("/campaigns/:id/maps", ListCampaignMaps)
		auth.PUT("/maps/:id", UpdateCampaignMap)
		auth.DELETE("/maps/:id", DeleteCampaignMap)
		auth.POST("/campaigns/:id/maps/:mapId/activate", SetActiveCampaignMap)
		auth.GET("/campaigns/:id/maps/active", GetActiveCampaignMap)
		auth.GET("/maps/:id/walls", GetMapWalls)
		auth.PUT("/maps/:id/walls", UpdateMapWalls)
		auth.POST("/maps/:id/pins", CreateMapPin)
		auth.GET("/maps/:id/pins", ListMapPins)
		auth.PUT("/map-pins/:id", UpdateMapPin)
		auth.DELETE("/map-pins/:id", DeleteMapPin)
		auth.PUT("/maps/:id/fog", UpdateFogOfWar)
	}
	dm := testutil.NewRouterWithUser(routes, 1, "user")
	player := testutil.NewRouterWithUser(routes, 2, "user")
	outsider := testutil.NewRouterWithUser(routes, 3, "user")
	otherDM := testutil.NewRouterWithUser(routes, 4, "user")

	// DM creates map with grid_units.
	w := testutil.PostJSON(t, dm, "/api/campaigns/1/maps", map[string]any{
		"name": "World", "width": 1000, "height": 800, "grid_size": 50, "grid_units": "km",
	})
	testutil.AssertStatus(t, w, 201)
	var created map[string]any
	testutil.ParseJSON(t, w, &created)
	mapID := int64(created["id"].(float64))

	// Outsider cannot read or write.
	for _, path := range []string{
		"/api/campaigns/1/maps",
		"/api/campaigns/1/maps/active",
		fmt.Sprintf("/api/maps/%d/pins", mapID),
		fmt.Sprintf("/api/maps/%d/walls", mapID),
	} {
		testutil.AssertStatus(t, testutil.Get(t, outsider, path), 403)
	}
	testutil.AssertStatus(t, testutil.PostJSON(t, outsider, "/api/campaigns/1/maps", map[string]any{"name": "x"}), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, outsider, fmt.Sprintf("/api/maps/%d", mapID), map[string]any{"name": "x"}), 403)
	testutil.AssertStatus(t, testutil.Delete(t, outsider, fmt.Sprintf("/api/maps/%d", mapID)), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, outsider, fmt.Sprintf("/api/campaigns/1/maps/%d/activate", mapID), nil), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, outsider, fmt.Sprintf("/api/maps/%d/fog", mapID), map[string]any{"fog_of_war": "[]"}), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, outsider, fmt.Sprintf("/api/maps/%d/walls", mapID), map[string]any{"walls": []any{}}), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, outsider, fmt.Sprintf("/api/maps/%d/pins", mapID), map[string]any{"name": "x"}), 403)

	// Player member can read but cannot mutate.
	for _, path := range []string{
		"/api/campaigns/1/maps",
		"/api/campaigns/1/maps/active",
		fmt.Sprintf("/api/maps/%d/pins", mapID),
		fmt.Sprintf("/api/maps/%d/walls", mapID),
	} {
		testutil.AssertStatus(t, testutil.Get(t, player, path), 200)
	}
	testutil.AssertStatus(t, testutil.PostJSON(t, player, "/api/campaigns/1/maps", map[string]any{"name": "x"}), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, player, fmt.Sprintf("/api/maps/%d", mapID), map[string]any{"name": "x"}), 403)
	testutil.AssertStatus(t, testutil.Delete(t, player, fmt.Sprintf("/api/maps/%d", mapID)), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, player, fmt.Sprintf("/api/campaigns/1/maps/%d/activate", mapID), nil), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, player, fmt.Sprintf("/api/maps/%d/fog", mapID), map[string]any{"fog_of_war": "[]"}), 403)
	testutil.AssertStatus(t, testutil.PutJSON(t, player, fmt.Sprintf("/api/maps/%d/walls", mapID), map[string]any{"walls": []any{}}), 403)
	testutil.AssertStatus(t, testutil.PostJSON(t, player, fmt.Sprintf("/api/maps/%d/pins", mapID), map[string]any{"name": "x"}), 403)

	// DM saves walls, then updates map; walls must be preserved.
	w = testutil.PutJSON(t, dm, fmt.Sprintf("/api/maps/%d/walls", mapID), map[string]any{
		"walls": []map[string]float64{{"x1": 0.1, "y1": 0.2, "x2": 0.3, "y2": 0.4}},
	})
	testutil.AssertStatus(t, w, 200)
	w = testutil.PutJSON(t, dm, fmt.Sprintf("/api/maps/%d", mapID), map[string]any{
		"name": "World Updated", "image_url": "img.png", "width": 1200, "height": 900,
		"grid_size": 60, "grid_units": "m", "is_active": false, "fog_of_war": "[]",
	})
	testutil.AssertStatus(t, w, 200)
	w = testutil.Get(t, dm, fmt.Sprintf("/api/maps/%d/walls", mapID))
	testutil.AssertStatus(t, w, 200)
	var walls struct {
		Walls []map[string]float64 `json:"walls"`
	}
	testutil.ParseJSON(t, w, &walls)
	if len(walls.Walls) != 1 {
		t.Fatalf("walls after map update = %+v, want 1 segment", walls.Walls)
	}
	w = testutil.Get(t, dm, "/api/campaigns/1/maps")
	testutil.AssertStatus(t, w, 200)
	var maps []CampaignMap
	testutil.ParseJSON(t, w, &maps)
	if len(maps) != 1 || maps[0].GridUnits != "m" || maps[0].Name != "World Updated" {
		t.Fatalf("unexpected maps: %+v", maps)
	}

	// DM creates a pin with snap_to_grid and a hidden pin.
	w = testutil.PostJSON(t, dm, fmt.Sprintf("/api/maps/%d/pins", mapID), map[string]any{
		"name": "Pin1", "type": "poi", "x": 10, "y": 20, "snap_to_grid": true, "sort_order": 1,
	})
	testutil.AssertStatus(t, w, 201)
	var pinCreated map[string]any
	testutil.ParseJSON(t, w, &pinCreated)
	pinID := int64(pinCreated["id"].(float64))
	w = testutil.PostJSON(t, dm, fmt.Sprintf("/api/maps/%d/pins", mapID), map[string]any{
		"name": "Hidden", "is_hidden": true,
	})
	testutil.AssertStatus(t, w, 201)

	// Player still cannot update/delete pins.
	testutil.AssertStatus(t, testutil.PutJSON(t, player, fmt.Sprintf("/api/map-pins/%d", pinID), map[string]any{"name": "x"}), 403)
	testutil.AssertStatus(t, testutil.Delete(t, player, fmt.Sprintf("/api/map-pins/%d", pinID)), 403)

	// Pin round-trip.
	w = testutil.Get(t, dm, fmt.Sprintf("/api/maps/%d/pins", mapID))
	testutil.AssertStatus(t, w, 200)
	var pins []MapPin
	testutil.ParseJSON(t, w, &pins)
	if len(pins) != 2 {
		t.Fatalf("unexpected pins: %+v", pins)
	}
	foundPin := false
	for _, p := range pins {
		if p.ID == pinID {
			foundPin = true
			if !p.SnapToGrid || p.Name != "Pin1" {
				t.Fatalf("unexpected pin round-trip: %+v", p)
			}
		}
	}
	if !foundPin {
		t.Fatalf("created pin missing: %+v", pins)
	}

	// DM updates pin; snap_to_grid flips.
	w = testutil.PutJSON(t, dm, fmt.Sprintf("/api/map-pins/%d", pinID), map[string]any{
		"name": "Pin1b", "type": "city", "x": 11, "y": 21, "snap_to_grid": false, "sort_order": 1,
	})
	testutil.AssertStatus(t, w, 200)

	// Active map response includes grid_units and non-hidden pins only.
	w = testutil.PostJSON(t, dm, fmt.Sprintf("/api/campaigns/1/maps/%d/activate", mapID), nil)
	testutil.AssertStatus(t, w, 200)
	w = testutil.Get(t, player, "/api/campaigns/1/maps/active")
	testutil.AssertStatus(t, w, 200)
	var active struct {
		Map  CampaignMap `json:"map"`
		Pins []MapPin    `json:"pins"`
	}
	testutil.ParseJSON(t, w, &active)
	if active.Map.GridUnits != "m" || len(active.Pins) != 1 || active.Pins[0].SnapToGrid {
		t.Fatalf("unexpected active map: %+v", active)
	}

	// Cross-campaign activation returns 404 and changes nothing.
	w = testutil.PostJSON(t, otherDM, "/api/campaigns/2/maps", map[string]any{"name": "OtherMap"})
	testutil.AssertStatus(t, w, 201)
	var otherMap struct {
		ID int64 `json:"id"`
	}
	testutil.ParseJSON(t, w, &otherMap)
	w = testutil.PostJSON(t, dm, fmt.Sprintf("/api/campaigns/1/maps/%d/activate", otherMap.ID), nil)
	testutil.AssertStatus(t, w, 404)
	w = testutil.Get(t, otherDM, "/api/campaigns/2/maps")
	var otherMaps []CampaignMap
	testutil.ParseJSON(t, w, &otherMaps)
	if len(otherMaps) != 1 || otherMaps[0].IsActive {
		t.Fatalf("cross-campaign activation changed map: %+v", otherMaps)
	}

	// Missing maps return 404 for read/update/delete/pin routes.
	testutil.AssertStatus(t, testutil.PutJSON(t, dm, "/api/maps/9999", map[string]any{"name": "x"}), 404)
	testutil.AssertStatus(t, testutil.Delete(t, dm, "/api/maps/9999"), 404)
	testutil.AssertStatus(t, testutil.Get(t, dm, "/api/maps/9999/pins"), 404)
	testutil.AssertStatus(t, testutil.Get(t, dm, "/api/maps/9999/walls"), 404)
	testutil.AssertStatus(t, testutil.PutJSON(t, dm, "/api/map-pins/9999", map[string]any{"name": "x"}), 404)
	testutil.AssertStatus(t, testutil.Delete(t, dm, "/api/map-pins/9999"), 404)
}
