package rsync

import (
	"bufio"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"syncit/internal/sse"
)

import "syscall"

var (
	currentProcess *exec.Cmd
	processMutex   sync.Mutex
)

type Runner struct {
	sseManager *sse.Manager
}

func NewRunner(sseMgr *sse.Manager) *Runner {
	return &Runner{sseManager: sseMgr}
}

type SyncRequest struct {
	Source      string
	Destination string
	Options     string
	DryRun      bool
}

// Run executes rsync with the given options
func (r *Runner) Run(req *SyncRequest) error {
	// Build command
	args := []string{}

	// Parse options
	opts := strings.Fields(req.Options)
	args = append(args, opts...)

	// Add flags
	args = append(args, "-v", "--progress")
	if req.DryRun {
		args = append(args, "--dry-run")
	}

	// Add source and destination
	args = append(args, req.Source+"/", req.Destination+"/")

	// Create command
	cmd := exec.Command("rsync", args...)

	// Store for cancellation
	processMutex.Lock()
	currentProcess = cmd
	processMutex.Unlock()

	// Set up process group for proper cleanup
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	// Start time for duration tracking
	startTime := time.Now()

	// Create pipes for stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start rsync: %w", err)
	}

	// Broadcast calculating phase
	r.sseManager.Broadcast(&sse.Event{
		Type: "progress",
		Data: map[string]interface{}{
			"phase":   "calculating",
			"message": "Building file list...",
		},
	})

	// Track progress
	var totalFiles int
	var transferredFiles int
	var currentSpeed string

	// Parse rsync output in a separate goroutine
	var wg sync.WaitGroup
	wg.Add(2)

	// Read stdout
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			r.parseOutput(line, &totalFiles, &transferredFiles, &currentSpeed)
		}
	}()

	// Read stderr
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			r.parseOutput(line, &totalFiles, &transferredFiles, &currentSpeed)
		}
	}()

	// Wait for output parsing to complete
	wg.Wait()

	// Wait for command to finish
	err = cmd.Wait()

	// Calculate duration
	duration := int(time.Since(startTime).Seconds())

	if err != nil {
		// Check if it was killed (cancellation)
		if err.Error() == "signal: killed" || err.Error() == "os: process already finished" {
			r.sseManager.Broadcast(&sse.Event{
				Type: "progress",
				Data: map[string]interface{}{
					"phase":    "cancelled",
					"duration": duration,
				},
			})
			return fmt.Errorf("sync cancelled")
		}

		r.sseManager.Broadcast(&sse.Event{
			Type: "progress",
			Data: map[string]interface{}{
				"phase":       "error",
				"message":     err.Error(),
				"duration":    duration,
				"transferred": transferredFiles,
				"total":       totalFiles,
			},
		})
		return fmt.Errorf("rsync error: %w", err)
	}

	// Broadcast completion
	r.sseManager.Broadcast(&sse.Event{
		Type: "progress",
		Data: map[string]interface{}{
			"phase":       "complete",
			"total_files": totalFiles,
			"transferred": transferredFiles,
			"duration":    duration,
		},
	})

	log.Printf("Sync completed: %d files transferred in %d seconds", transferredFiles, duration)
	return nil
}

// Cancel stops the currently running rsync process
func (r *Runner) Cancel() error {
	processMutex.Lock()
	defer processMutex.Unlock()

	if currentProcess != nil {
		// Kill the process and its children
		pgid, err := syscall.Getpgid(currentProcess.Process.Pid)
		if err == nil {
			syscall.Kill(-pgid, syscall.SIGKILL)
		}
		currentProcess = nil
		log.Println("Sync cancelled by user")
	}
	return nil
}

// parseOutput parses rsync output and extracts progress information
func (r *Runner) parseOutput(line string, totalFiles *int, transferred *int, speed *string) {
	// Skip empty lines
	if strings.TrimSpace(line) == "" {
		return
	}

	// Skip non-progress lines
	if !strings.Contains(line, "%") && !strings.Contains(line, "files...") {
		// Could still be file transfer info
		if strings.HasPrefix(line, "f+") || strings.HasPrefix(line, "cd") || strings.HasPrefix(line, ">f") {
			*transferred++
			r.sseManager.Broadcast(&sse.Event{
				Type: "progress",
				Data: map[string]interface{}{
					"phase":       "syncing",
					"file":        strings.TrimSpace(line),
					"transferred": *transferred,
					"total":       *totalFiles,
					"speed":       *speed,
				},
			})
		}
		return
	}

	// Try to extract percentage and speed
	// Example: "  0%   12.35MB   0:00:15 (12.34MB/s)"
	percentRe := regexp.MustCompile(`(\d+)%`)
	speedRe := regexp.MustCompile(`\(([\d.]+\s*[KMGT]?B/s)\)`)
	filesRe := regexp.MustCompile(`files\/s\)|to-check`)

	if match := percentRe.FindStringSubmatch(line); match != nil {
		progress, _ := strconv.Atoi(match[1])

		if match := speedRe.FindStringSubmatch(line); match != nil {
			*speed = match[1]
		}

		// Check for file count
		if match := filesRe.FindString(line); match != "" {
			// Extract total files estimate
			*totalFiles = *transferred + 100 // Estimate
		}

		r.sseManager.Broadcast(&sse.Event{
			Type: "progress",
			Data: map[string]interface{}{
				"phase":       "syncing",
				"progress":    progress,
				"transferred": *transferred,
				"total":       *totalFiles,
				"speed":       *speed,
				"file":        extractCurrentFile(line),
			},
		})
	}
}

func extractCurrentFile(line string) string {
	// Try to extract the filename from the line
	// Usually after the percentage and speed info
	re := regexp.MustCompile(`(\S+\.\S+)`)
	matches := re.FindAllString(line, -1)
	if len(matches) > 0 {
		return matches[len(matches)-1]
	}
	return ""
}

// GetCommandString returns the rsync command that would be run
func GetCommandString(source, dest, opts string, dryRun bool) string {
	cmd := "rsync " + opts
	if dryRun {
		cmd += " --dry-run"
	}
	cmd += " " + source + "/ " + dest + "/"
	return cmd
}

// GetPreview runs rsync in dry-run mode and returns the preview
func (r *Runner) GetPreview(req *SyncRequest) (*PreviewResult, error) {
	args := strings.Fields(req.Options)
	args = append(args, "--dry-run", "-v", "--progress")
	args = append(args, req.Source+"/", req.Destination+"/")

	cmd := exec.Command("rsync", args...)

	output, err := cmd.Output()
	if err != nil {
		// rsync returns exit code 1 for dry-run with differences
		// So we need to handle that case
		if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() != 1 && exitErr.ExitCode() != 0 {
				return nil, fmt.Errorf("rsync error: %w", err)
			}
		} else {
			return nil, fmt.Errorf("rsync error: %w", err)
		}
	}

	// Parse output to get file list
	lines := strings.Split(string(output), "\n")
	var files []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "sending") ||
			strings.HasPrefix(line, "receiving") ||
			strings.HasPrefix(line, "total") ||
			strings.HasPrefix(line, "cd") ||
			strings.HasPrefix(line, "total size") {
			continue
		}

		// Extract filename (last field)
		fields := strings.Fields(line)
		if len(fields) > 0 {
			files = append(files, fields[len(fields)-1])
		}
	}

	return &PreviewResult{
		FilesToTransfer: len(files),
		Files:           files,
	}, nil
}

type PreviewResult struct {
	FilesToTransfer int
	TotalSize       string
	Files           []string
}