package handlers

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"syncit/internal/database"
)

type DrivesHandler struct {
	mountPaths []string
}

func NewDrivesHandler(paths []string) *DrivesHandler {
	return &DrivesHandler{mountPaths: paths}
}

// ListDrives returns available drives
func (h *DrivesHandler) ListDrives(c *gin.Context) {
	var drives []database.Drive

	for _, path := range h.mountPaths {
		name := filepath.Base(path)
		if name == "/" || name == "" {
			name = path
		}

		accessible := false

		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			accessible = true
		}

		drives = append(drives, database.Drive{
			Path:       path,
			Name:       name,
			Accessible: accessible,
		})
	}

	c.JSON(http.StatusOK, gin.H{"drives": drives})
}

// Browse returns directory contents
func (h *DrivesHandler) Browse(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path is required"})
		return
	}

	if !isPathAllowed(path, h.mountPaths) {
		c.JSON(http.StatusForbidden, gin.H{"error": "path not allowed"})
		return
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var files []database.FileEntry
	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())
		info, err := os.Stat(fullPath)
		if err != nil {
			continue
		}

		files = append(files, database.FileEntry{
			Name:    entry.Name(),
			Path:    fullPath,
			IsDir:   entry.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format("2006-01-02 15:04"),
		})
	}

	c.JSON(http.StatusOK, gin.H{"files": files, "path": path})
}

func isPathAllowed(path string, allowedPaths []string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	for _, allowed := range allowedPaths {
		absAllowed, err := filepath.Abs(allowed)
		if err != nil {
			continue
		}
		if absPath == absAllowed || (len(absPath) > len(absAllowed) && absPath[:len(absAllowed)+1] == absAllowed+"/") {
			return true
		}
	}
	return false
}