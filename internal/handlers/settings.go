package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"syncit/internal/database"
)

type SettingsHandler struct {
	db *sql.DB
}

func NewSettingsHandler(db *sql.DB) *SettingsHandler {
	return &SettingsHandler{db: db}
}

// GetSettings returns all settings
func (h *SettingsHandler) GetSettings(c *gin.Context) {
	rows, err := h.db.Query("SELECT key, value FROM settings")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	settings := make(map[string]string)
	for rows.Next() {
		var s database.Setting
		if err := rows.Scan(&s.Key, &s.Value); err == nil {
			settings[s.Key] = s.Value
		}
	}

	c.JSON(http.StatusOK, gin.H{"settings": settings})
}

type SettingsRequest struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
}

// UpdateSetting updates a setting
func (h *SettingsHandler) UpdateSetting(c *gin.Context) {
	var req SettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := h.db.Exec(`
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, req.Key, req.Value)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Setting updated"})
}

// GetPresets returns all presets
func (h *SettingsHandler) GetPresets(c *gin.Context) {
	rows, err := h.db.Query(`
		SELECT id, name, type, pattern, is_default FROM presets ORDER BY is_default DESC, name
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var presets []database.Preset
	for rows.Next() {
		var p database.Preset
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Pattern, &p.IsDefault); err == nil {
			presets = append(presets, p)
		}
	}

	c.JSON(http.StatusOK, gin.H{"presets": presets})
}

type PresetRequest struct {
	Name    string `json:"name" binding:"required"`
	Type    string `json:"type" binding:"required"` // include or exclude
	Pattern string `json:"pattern" binding:"required"`
}

// CreatePreset creates a new preset
func (h *SettingsHandler) CreatePreset(c *gin.Context) {
	var req PresetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := h.db.Exec(`
		INSERT INTO presets (name, type, pattern, is_default)
		VALUES (?, ?, ?, 0)
	`, req.Name, req.Type, req.Pattern)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Preset created"})
}

// DeletePreset deletes a preset
func (h *SettingsHandler) DeletePreset(c *gin.Context) {
	id := c.Param("id")
	_, err := h.db.Exec("DELETE FROM presets WHERE id = ? AND is_default = 0", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Preset deleted"})
}