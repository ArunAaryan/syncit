package config

import (
	"os"
	"strings"
)

type Config struct {
	Port        string
	MountPaths  []string
	RsyncOpts   string
	DBPath      string
}

func Load() *Config {
	port := getEnv("PORT", "8080")
	mountPathsStr := getEnv("MOUNT_PATHS", "/mnt/disk1,/mnt/disk2")
	rsyncOpts := getEnv("RSYNC_OPTIONS", "-avh --progress")
	dbPath := getEnv("DB_PATH", "/data/syncit.db")

	// Parse mount paths
	var mountPaths []string
	if mountPathsStr != "" {
		mountPaths = strings.Split(mountPathsStr, ",")
	}

	return &Config{
		Port:       port,
		MountPaths: mountPaths,
		RsyncOpts:  rsyncOpts,
		DBPath:     dbPath,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}