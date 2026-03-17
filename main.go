package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"syncit/internal/config"
	"syncit/internal/database"
	"syncit/internal/handlers"
	"syncit/internal/rsync"
	"syncit/internal/sse"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	if err := database.Initialize(cfg.DBPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Initialize SSE manager
	sseManager := sse.NewManager()

	// Initialize rsync runner
	rsyncRunner := rsync.NewRunner(sseManager)

	// Set up Gin
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Serve static files
	router.Static("/static", "./static")
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/static/index.html")
	})

	// Initialize handlers
	drivesHandler := handlers.NewDrivesHandler(cfg.MountPaths)
	syncHandler := handlers.NewSyncHandler(rsyncRunner, sseManager, database.DB, cfg.MountPaths)
	profilesHandler := handlers.NewProfilesHandler(database.DB)
	historyHandler := handlers.NewHistoryHandler(database.DB)
	settingsHandler := handlers.NewSettingsHandler(database.DB)

	// API routes
	api := router.Group("/api")
	{
		// Drives
		api.GET("/drives", drivesHandler.ListDrives)
		api.GET("/browse", drivesHandler.Browse)

		// Sync
		api.POST("/sync/preview", syncHandler.Preview)
		api.POST("/sync/start", syncHandler.StartSync)
		api.DELETE("/sync", syncHandler.CancelSync)
		api.GET("/sync/stream", syncHandler.StreamProgress)
		api.GET("/sync/command", syncHandler.GetCommand)

		// Profiles
		api.GET("/profiles", profilesHandler.ListProfiles)
		api.GET("/profiles/:id", profilesHandler.GetProfile)
		api.POST("/profiles", profilesHandler.CreateProfile)
		api.PUT("/profiles/:id", profilesHandler.UpdateProfile)
		api.DELETE("/profiles/:id", profilesHandler.DeleteProfile)

		// History
		api.GET("/history", historyHandler.ListHistory)
		api.GET("/history/:id", historyHandler.GetHistory)
		api.DELETE("/history/:id", historyHandler.DeleteHistory)
		api.DELETE("/history", historyHandler.ClearHistory)

		// Settings
		api.GET("/settings", settingsHandler.GetSettings)
		api.PUT("/settings", settingsHandler.UpdateSetting)

		// Presets
		api.GET("/presets", settingsHandler.GetPresets)
		api.POST("/presets", settingsHandler.CreatePreset)
		api.DELETE("/presets/:id", settingsHandler.DeletePreset)
	}

	// Start server
	log.Printf("Starting SyncIt on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}