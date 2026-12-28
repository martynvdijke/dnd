package handlers

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes registers admin-only routes.
func RegisterAdminRoutes(r *gin.RouterGroup) {
	// User management
	r.GET("/users", AdminListUsers)
	r.POST("/users", AdminCreateUser)
	r.PUT("/users/:id", AdminUpdateUser)
	r.DELETE("/users/:id", AdminDeleteUser)
	r.PUT("/users/:id/password", AdminResetPassword)

	// Email settings
	r.GET("/email-settings", GetEmailSettings)
	r.POST("/email-settings", SaveEmailSettings)
	r.POST("/test-email", TestEmail)
	r.POST("/campaign-highlights", SendCampaignHighlights)

	// Web Push settings
	r.GET("/push-settings", GetPushSettings)
	r.POST("/push-settings", SavePushSettings)
	r.POST("/test-push", TestPush)
	r.POST("/test-fcm", TestFCM)

	// WLED smart-light integration
	r.GET("/wled-settings", GetWLEDSettings)
	r.POST("/wled-settings", SaveWLEDSettings)
	r.POST("/test-wled", TestWLED)

	// Shop management (admin access — global)
	r.POST("/shops", CreateShop)
	r.PUT("/shops/:id", UpdateShop)
	r.DELETE("/shops/:id", DeleteShop)
	r.POST("/shops/:id/items", CreateShopItem)
	r.PUT("/shop-items/:id", UpdateShopItem)
	r.DELETE("/shop-items/:id", DeleteShopItem)
	r.DELETE("/shop-items/:id/link", UnlinkShopItem)

	// Umami analytics
	r.GET("/umami-settings", GetUmamiSettings)
	r.POST("/umami-settings", SaveUmamiSettings)

	// OTel telemetry
	r.GET("/otel-settings", GetOTelSettings)
	r.POST("/otel-settings", SaveOTelSettings)

	// Audit trail (account/auth + mutating operations)
	r.GET("/audit-log", ListAuditLog)

	// Application Logs
	r.GET("/logs", ListLogs)
	r.GET("/log-sources", ListLogSources)
	r.GET("/log-level", GetLogLevel)
	r.PUT("/log-level", SetLogLevel)

	// Events Settings
	r.GET("/events-settings", GetEventsSettings)
	r.POST("/events-settings", SaveEventsSettings)
	r.PUT("/events-settings", SaveEventsSettings)
	r.POST("/events-settings/clear-cache", ClearEventsCache)
	r.POST("/events-cache/clear", ClearEventsCache)
	r.GET("/events-oauth/status", GoogleOAuthStatus)
	r.GET("/events-oauth/start", GoogleOAuthStart)
	r.GET("/events-oauth/callback", GoogleOAuthCallback)

	// Events Share Link & QR
	r.GET("/events/public-link", EventsPublicLink)
	r.GET("/events/qr", EventsQRCode)

	// Campaign Event Settings
	r.GET("/events-campaigns", ListCampaignEventSettings)
	r.GET("/events-campaigns/:id", GetCampaignEventSetting)
	r.POST("/events-campaigns", SaveCampaignEventSetting)
	r.PUT("/events-campaigns/:id", SaveCampaignEventSetting)
	r.DELETE("/events-campaigns/:id", DeleteCampaignEventSetting)
	r.POST("/events-campaigns/:id/clear-cache", ClearCampaignCache)

	// Search index management
	r.GET("/search/resync", HandleAdminResyncSearchIndex)

	// Site-wide settings
	r.GET("/settings/eink", GetEinkSetting)
	r.PUT("/settings/eink", SetEinkSetting)
	r.GET("/settings/ai", GetAISetting)
	r.PUT("/settings/ai", SetAISetting)
	r.GET("/settings/autosave", GetAutoSaveSetting)
	r.PUT("/settings/autosave", SetAutoSaveSetting)
}
