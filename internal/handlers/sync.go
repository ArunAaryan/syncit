package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"syncit/internal/rsync"
	"syncit/internal/sse"
)

type SyncHandler struct {
	rsyncRunner  *rsync.Runner
	sseManager   *sse.Manager
	db           *sql.DB
	mountPaths   []string
}

func NewSyncHandler(runner *rsync.Runner, mgr *sse.Manager, db *sql.DB, paths []string) *SyncHandler {
	return &SyncHandler{
		rsyncRunner: runner,
		sseManager:   mgr,
		db:           db,
		mountPaths:   paths,
	}
}

type SyncRequest struct {
	Source      string `json:"source" binding:"required"`
	Destination string `json:"destination" binding:"required"`
	Options     string `json:"options"`
}

// Preview runs rsync in dry-run mode
func (h *SyncHandler) Preview(c *gin.Context) {
	var req SyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !isPathAllowed(req.Source, h.mountPaths) || !isPathAllowed(req.Destination, h.mountPaths) {
		c.JSON(http.StatusForbidden, gin.H{"error": "path not allowed"})
		return
	}

	options := req.Options
	if options == "" {
		options = "-avh --progress"
	}

	syncReq := &rsync.SyncRequest{
		Source:      req.Source,
		Destination: req.Destination,
		Options:     options,
		DryRun:      true,
	}

	result, err := h.rsyncRunner.GetPreview(syncReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"files_to_transfer": result.FilesToTransfer,
		"files":            result.Files,
		"command":          rsync.GetCommandString(req.Source, req.Destination, options, true),
	})
}

// StartSync executes the actual sync
func (h *SyncHandler) StartSync(c *gin.Context) {
	var req SyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !isPathAllowed(req.Source, h.mountPaths) || !isPathAllowed(req.Destination, h.mountPaths) {
		c.JSON(http.StatusForbidden, gin.H{"error": "path not allowed"})
		return
	}

	options := req.Options
	if options == "" {
		options = "-avh --progress"
	}

	// Record in history
	historyID := h.recordHistory(req, "running")

	// Run sync in background
	go func() {
		syncReq := &rsync.SyncRequest{
			Source:      req.Source,
			Destination: req.Destination,
			Options:     options,
			DryRun:      false,
		}

		err := h.rsyncRunner.Run(syncReq)

		// Update history
		status := "success"
		errMsg := ""
		if err != nil {
			status = "failed"
			errMsg = err.Error()
		}
		h.updateHistory(historyID, status, errMsg)
	}()

	c.JSON(http.StatusOK, gin.H{
		"message":  "Sync started",
		"command":  rsync.GetCommandString(req.Source, req.Destination, options, false),
		"history_id": historyID,
	})
}

// CancelSync cancels the current sync operation
func (h *SyncHandler) CancelSync(c *gin.Context) {
	err := h.rsyncRunner.Cancel()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sync cancelled"})
}

// StreamProgress returns SSE endpoint for progress updates
func (h *SyncHandler) StreamProgress(c *gin.Context) {
	h.sseManager.ServeHTTP(c.Writer, c.Request)
}

// GetCommand returns the rsync command that would be executed
func (h *SyncHandler) GetCommand(c *gin.Context) {
	source := c.Query("source")
	destination := c.Query("destination")
	options := c.Query("options")

	if options == "" {
		options = "-avh --progress"
	}

	command := rsync.GetCommandString(source, destination, options, false)
	c.JSON(http.StatusOK, gin.H{"command": command})
}

func (h *SyncHandler) recordHistory(req SyncRequest, status string) int64 {
	startedAt := time.Now()
	result, err := h.db.Exec(
		`INSERT INTO sync_history (source_path, destination_path, options, status, started_at)
		 VALUES (?, ?, ?, ?, ?)`,
		req.Source, req.Destination, req.Options, status, startedAt,
	)
	if err != nil {
		return 0
	}

	id, _ := result.LastInsertId()
	return id
}

func (h *SyncHandler) updateHistory(id int64, status, errMsg string) {
	completedAt := time.Now()
	_, err := h.db.Exec(
		`UPDATE sync_history SET status = ?, error_message = ?, completed_at = ? WHERE id = ?`,
		status, errMsg, completedAt, id,
	)
	if err != nil {
		fmt.Printf("Failed to update history: %v\n", err)
	}
}