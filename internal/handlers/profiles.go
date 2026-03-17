package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"syncit/internal/database"
)

type ProfilesHandler struct {
	db *sql.DB
}

func NewProfilesHandler(db *sql.DB) *ProfilesHandler {
	return &ProfilesHandler{db: db}
}

// ListProfiles returns all profiles
func (h *ProfilesHandler) ListProfiles(c *gin.Context) {
	rows, err := h.db.Query(`
		SELECT id, name, source_path, destination_path, options, created_at, updated_at
		FROM profiles ORDER BY name
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var profiles []database.Profile
	for rows.Next() {
		var p database.Profile
		err := rows.Scan(&p.ID, &p.Name, &p.SourcePath, &p.DestinationPath, &p.Options, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			continue
		}
		profiles = append(profiles, p)
	}

	c.JSON(http.StatusOK, gin.H{"profiles": profiles})
}

// GetProfile returns a single profile
func (h *ProfilesHandler) GetProfile(c *gin.Context) {
	id := c.Param("id")
	var p database.Profile
	err := h.db.QueryRow(`
		SELECT id, name, source_path, destination_path, options, created_at, updated_at
		FROM profiles WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.SourcePath, &p.DestinationPath, &p.Options, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"profile": p})
}

type ProfileRequest struct {
	Name            string `json:"name" binding:"required"`
	SourcePath      string `json:"source_path" binding:"required"`
	DestinationPath string `json:"destination_path" binding:"required"`
	Options         string `json:"options"`
}

// CreateProfile creates a new profile
func (h *ProfilesHandler) CreateProfile(c *gin.Context) {
	var req ProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	options := req.Options
	if options == "" {
		options = "-avh --progress"
	}

	result, err := h.db.Exec(`
		INSERT INTO profiles (name, source_path, destination_path, options)
		VALUES (?, ?, ?, ?)
	`, req.Name, req.SourcePath, req.DestinationPath, options)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Profile created"})
}

// UpdateProfile updates an existing profile
func (h *ProfilesHandler) UpdateProfile(c *gin.Context) {
	id := c.Param("id")
	var req ProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	options := req.Options
	if options == "" {
		options = "-avh --progress"
	}

	_, err := h.db.Exec(`
		UPDATE profiles
		SET name = ?, source_path = ?, destination_path = ?, options = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, req.Name, req.SourcePath, req.DestinationPath, options, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile updated"})
}

// DeleteProfile deletes a profile
func (h *ProfilesHandler) DeleteProfile(c *gin.Context) {
	id := c.Param("id")
	_, err := h.db.Exec("DELETE FROM profiles WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile deleted"})
}