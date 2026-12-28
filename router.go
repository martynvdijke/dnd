package main

import (
	"context"
	"log"
	"log/slog"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"villum/handlers"
	"villum/middleware"
)

// setupRouter creates the Gin engine, attaches middleware, and registers
// all route groups. mediaPath is used for static file serving.
// It returns the engine and a shutdown func that flushes telemetry
// (callers running a server must defer shutdown()).
func setupRouter(mediaPath string) (*gin.Engine, func()) {
	shutdown := func() {}
	r := gin.New()
	// Trust X-Forwarded-For only from configured proxies (loopback by default;
	// override with TRUSTED_PROXIES). Done before routes so ClientIP() is sane
	// for sessions, rate limits and audit records alike.
	middleware.ConfigureTrustedProxies(r)
	r.Use(middleware.RequestLogger(), gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	// Safe fallback audit for every mutating request; explicit audit calls in
	// handlers mark the request so no duplicate fallback row is written.
	r.Use(middleware.AuditMiddleware())

	// Initialize structured application logger
	middleware.InitAppLoggerFromEnv()
	handlers.InitLogSettings()
	if middleware.AppLog != nil {
		middleware.AppLog.Info("system", "AppLogger initialized")
	}

	tp, promExporter, lp, err := initTelemetry()
	if err != nil {
		log.Printf("Warning: telemetry init failed (%v), running without OTel", err)
	}
	if tp != nil {
		r.Use(otelgin.Middleware("villum"))
		shutdown = func() {
			shutdownTelemetry(tp, lp)
		}
		if lp != nil && middleware.AppLog != nil {
			otelHandler := otelslog.NewHandler("villum", otelslog.WithLoggerProvider(lp))
			middleware.AppLog.Handler().SetExportFn(func(ctx context.Context, rec slog.Record) {
				_ = otelHandler.Handle(ctx, rec)
			})
			middleware.AppLog.Info("system", "OTel log bridge enabled")
		}
	}
	om := initOTelMetrics()
	r.Use(newOTelMetricsMiddleware(om))
	_ = promExporter

	// Public routes
	handlers.RegisterPublicRoutes(r)
	handlers.RegisterTelegramPublicRoutes(r)
	handlers.RegisterLegalRoutes(r)

	// Personal MCP server (Streamable HTTP, JSON-RPC 2.0). Registered outside
	// the session/CSRF/API-token stack: the handler authenticates its own
	// MCP_TOKEN bearer secret and scopes every read-only tool to one user.
	handlers.RegisterMCPRoutes(r)

	// Signed-in HTML pages: account settings and account closure. The group
	// supplies auth + CSRF; the JSON equivalent lives under /api.
	accountPages := r.Group("/")
	accountPages.Use(middleware.AuthRequired(), middleware.CSRFRequired())
	handlers.RegisterAccountRoutes(accountPages)

	// WebSocket (auth required, no CSRF)
	ws := r.Group("/api")
	ws.Use(middleware.AuthRequired())
	handlers.RegisterWebSocketRoutes(ws)

	// HTMX endpoints (auth + CSRF + API token on mutations)
	htmxGroup := r.Group("/")
	htmxGroup.Use(middleware.AuthRequired(), middleware.APITokenRequired(), middleware.CSRFRequired())
	handlers.HtmxRegisterRoutes(htmxGroup)

	// Authenticated routes
	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired(), middleware.APITokenRequired(), middleware.CSRFRequired())
	{
		handlers.RegisterAuthBoilerplate(auth)
		handlers.RegisterCharacterRoutes(auth)
		handlers.RegisterCombatRoutes(auth)
		handlers.RegisterEncounterRoutes(auth)
		handlers.RegisterCompendiumRoutes(auth)
		handlers.RegisterCampaignRoutes(auth)
		handlers.RegisterShopRoutes(auth)
		handlers.RegisterBackupRoutes(auth)
		handlers.RegisterMiscAuthRoutes(auth)
		handlers.RegisterTransferRoutes(auth)
		handlers.RegisterLinkRoutes(auth)
		handlers.RegisterTelegramRoutes(auth)
		handlers.RegisterAccountAPIRoutes(auth)
	}

	// API token lifecycle (session + CSRF protected, but NOT API-token protected)
	tokenGroup := r.Group("/api")
	tokenGroup.Use(middleware.AuthRequired(), middleware.CSRFRequired())
	handlers.RegisterTokenRoutes(tokenGroup)

	// DM / One-Shot routes (DM or admin only)
	dm := r.Group("/api")
	dm.Use(middleware.AuthRequired(), middleware.DMRequired(), middleware.APITokenRequired(), middleware.CSRFRequired())
	{
		handlers.RegisterDMCharacterRoutes(dm)
		handlers.RegisterDMCompendiumRoutes(dm)
		handlers.RegisterDMOneShotRoutes(dm)
		handlers.RegisterDMCampaignRoutes(dm)
		handlers.RegisterDMARoutes(dm)
	}

	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired(), middleware.APITokenRequired(), middleware.CSRFRequired())
	{
		handlers.RegisterAdminRoutes(admin)
		handlers.RegisterAdminAIRoutes(admin)
		handlers.RegisterAdminCompendiumRoutes(admin)
		handlers.RegisterTelegramAdminRoutes(admin)
	}

	// Static & HTML page serving
	handlers.RegisterStaticRoutes(r, staticFiles, mediaPath, Version)

	return r, shutdown
}
