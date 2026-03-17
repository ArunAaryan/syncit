package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"syncit/internal/database"
)

type HistoryHandler struct {
	db *sql.DB
}

func NewHistoryHandler(db *sql.DB) *HistoryHandler {
	return &HistoryHandler{db: db}
}

// ListHistory returns sync history
func (h *HistoryHandler) ListHistory(c *gin.Context) {
	limit := c.DefaultQuery("limit", "50")
	offset := c.DefaultQuery("offset", "0")

	rows, err := h.db.Query(`
		SELECT id, profile_id, source_path, destination_path, options,
		       files_transferred, bytes_transferred, duration_seconds,
		       status, error_message, started_at, completed_at
		FROM sync_history
		ORDER BY started_at DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var history []database.SyncHistory
	for rows.Next() {
		var h database.SyncHistory
		err := rows.Scan(
			&h.ID, &h.ProfileID, &h.SourcePath, &h.DestinationPath, &h.Options,
			&h.FilesTransferred, &h.BytesTransferred, &h.DurationSeconds,
			&h.Status, &h.ErrorMessage, &h.StartedAt, &h.CompletedAt,
		)
		if err != nil {
			continue
		}
		history = append(history, h)
	}

	c.JSON(http.StatusOK, gin.H{"history": history})
}

// GetHistory returns a single history entry
func (h *HistoryHandler) GetHistory(c *gin.Context) {
	id := c.Param("id")
	var hist database.SyncHistory
	err := h.db.QueryRow(`
		SELECT id, profile_id, source_path, destination_path, options,
		       files_transferred, bytes_transferred, duration_seconds,
		       status, error_message, started_at, completed_at
		FROM sync_history WHERE id = ?
	`, id).Scan(
		&hist.ID, &hist.ProfileID, &hist.SourcePath, &hist.DestinationPath, &hist.Options,
		&hist.FilesTransferred, &hist.BytesTransferred, &hist.DurationSeconds,
		&hist.Status, &hist.ErrorMessage, &hist.StartedAt, &hist.CompletedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "history not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"history": hist})
}

// DeleteHistory deletes a history entry
func (h *HistoryHandler) DeleteHistory(c *gin.Context) {
	id := c.Param("id")
	_, err := h.db.Exec("DELETE FROM sync_history WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "History entry deleted"})
}

// ClearHistory clears all history
func (h *HistoryHandler) ClearHistory(c *gin.Context) {
	_, err := h.db.Exec("DELETE FROM sync_history")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "History cleared"})
}