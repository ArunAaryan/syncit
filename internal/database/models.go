package database

import "time"

// Profile represents a sync profile
type Profile struct {
	ID              int       `json:"id"`
	Name            string    `json:"name"`
	SourcePath      string    `json:"source_path"`
	DestinationPath string    `json:"destination_path"`
	Options         string    `json:"options"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SyncHistory represents a sync operation history
type SyncHistory struct {
	ID                int        `json:"id"`
	ProfileID         *int       `json:"profile_id"`
	SourcePath        string     `json:"source_path"`
	DestinationPath   string     `json:"destination_path"`
	Options           string     `json:"options"`
	FilesTransferred  int        `json:"files_transferred"`
	BytesTransferred  int64      `json:"bytes_transferred"`
	DurationSeconds   int        `json:"duration_seconds"`
	Status            string     `json:"status"`
	ErrorMessage      *string    `json:"error_message"`
	StartedAt         *time.Time `json:"started_at"`
	CompletedAt       *time.Time `json:"completed_at"`
}

// SyncState represents the current sync state for resume
type SyncState struct {
	ID            int       `json:"id"`
	SourcePath    string    `json:"source_path"`
	DestinationPath string   `json:"destination_path"`
	Options       string    `json:"options"`
	LastFile      *string   `json:"last_file"`
	CreatedAt     time.Time `json:"created_at"`
}

// Schedule represents a scheduled sync
type Schedule struct {
	ID             int        `json:"id"`
	ProfileID      *int       `json:"profile_id"`
	CronExpression string     `json:"cron_expression"`
	Enabled        bool       `json:"enabled"`
	LastRun        *time.Time `json:"last_run"`
	NextRun        *time.Time `json:"next_run"`
}

// Setting represents a key-value setting
type Setting struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Preset represents a file filter preset
type Preset struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"` // "include" or "exclude"
	Pattern   string `json:"pattern"`
	IsDefault bool   `json:"is_default"`
}

// Queue represents a queued sync job
type Queue struct {
	ID              int       `json:"id"`
	SourcePath      string    `json:"source_path"`
	DestinationPath string    `json:"destination_path"`
	Options         string    `json:"options"`
	Position        int       `json:"position"`
	Status          string    `json:"status"` // pending, running, completed, failed
	CreatedAt       time.Time `json:"created_at"`
}

// Drive represents an available drive
type Drive struct {
	Path        string `json:"path"`
	Name        string `json:"name"`
	Accessible  bool   `json:"accessible"`
	TotalSpace  string `json:"total_space,omitempty"`
	UsedSpace   string `json:"used_space,omitempty"`
}

// FileEntry represents a file or directory
type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time"`
}

// SyncPreview represents preview results
type SyncPreview struct {
	FilesToTransfer int           `json:"files_to_transfer"`
	TotalSize       string        `json:"total_size"`
	Files           []PreviewFile `json:"files"`
}

// PreviewFile represents a file in preview
type PreviewFile struct {
	Path   string `json:"path"`
	Size   string `json:"size"`
	Action string `json:"action"` // update, new, delete
}

// ProgressEvent represents a sync progress event
type ProgressEvent struct {
	Phase       string `json:"phase"` // calculating, syncing, complete, error
	Message     string `json:"message"`
	File        string `json:"file,omitempty"`
	Progress    int    `json:"progress,omitempty"`
	Speed       string `json:"speed,omitempty"`
	Transferred int    `json:"transferred,omitempty"`
	Total       int    `json:"total,omitempty"`
	Duration    int    `json:"duration,omitempty"`
}

// RsyncOptions represents the rsync configuration
type RsyncOptions struct {
	Archive        bool     `json:"archive"`         // -a
	Verbose        bool     `json:"verbose"`         // -v
	HumanReadable  bool     `json:"human_readable"` // -h
	Compress       bool     `json:"compress"`       // -z
	Progress       bool     `json:"progress"`       // --progress
	Delete         bool     `json:"delete"`         // --delete
	DeleteBefore   bool     `json:"delete_before"`  // --delete-before
	DeleteAfter    bool     `json:"delete_after"`   // --delete-after
	DeleteExcluded bool     `json:"delete_excluded"` // --delete-excluded
	Checksum       bool     `json:"checksum"`       // -c
	Update         bool     `json:"update"`         // -u
	SizeOnly       bool     `json:"size_only"`      // --size-only
	Partial        bool     `json:"partial"`        // --partial
	RemoveSource   bool     `json:"remove_source"` // --remove-source-files
	BandwidthLimit string   `json:"bandwidth_limit"` // --bwlimit
	Exclude        []string `json:"exclude"`
	Include        []string `json:"include"`
}

// ToCommand converts options to rsync command string
func (o *RsyncOptions) ToCommand(source, dest string, dryRun bool) string {
	cmd := "rsync "

	if o.Archive {
		cmd += "-a "
	}
	if o.Verbose {
		cmd += "-v "
	}
	if o.HumanReadable {
		cmd += "-h "
	}
	if o.Compress {
		cmd += "-z "
	}
	if o.Progress || !dryRun {
		cmd += "--progress "
	}
	if o.Partial {
		cmd += "--partial "
	}
	if o.Delete {
		cmd += "--delete "
	}
	if o.DeleteBefore {
		cmd += "--delete-before "
	}
	if o.DeleteAfter {
		cmd += "--delete-after "
	}
	if o.DeleteExcluded {
		cmd += "--delete-excluded "
	}
	if o.Checksum {
		cmd += "-c "
	}
	if o.Update {
		cmd += "-u "
	}
	if o.SizeOnly {
		cmd += "--size-only "
	}
	if o.RemoveSource {
		cmd += "--remove-source-files "
	}
	if o.BandwidthLimit != "" && o.BandwidthLimit != "0" {
		cmd += "--bwlimit=" + o.BandwidthLimit + " "
	}

	// Add excludes
	for _, pattern := range o.Exclude {
		cmd += "--exclude='" + pattern + "' "
	}

	// Add includes
	for _, pattern := range o.Include {
		cmd += "--include='" + pattern + "' "
	}

	if dryRun {
		cmd += "--dry-run "
	}

	// Add source and destination
	cmd += source + "/ " + dest + "/"

	return cmd
}