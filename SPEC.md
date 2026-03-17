# SyncIt - File Synchronization Tool

## Project Overview

**Project Name:** SyncIt
**Type:** Web-based file synchronization tool
**Core Functionality:** Browse and sync files between removable drives (SSDs/HDDs) using rsync, with real-time progress tracking, command preview, sync profiles, and history.
**Target Users:** Users who need to sync files between external drives on Linux/macOS.

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Docker Container                        │
│  ┌─────────────────┐    ┌─────────────────────────────┐    │
│  │   Go Backend    │◄──►│   Rsync processes         │    │
│  │   (Gin + API)   │    │                             │    │
│  │        │        │    └─────────────────────────────┘    │
│  │   ┌────┴────┐   │                                       │
│  │   │ SQLite  │   │                                       │
│  │   │   DB    │   │                                       │
│  │   └─────────┘   │                                       │
│  └────────┬────────┘                                       │
│           │                                                │
│           ▼                                                │
│  ┌─────────────────┐                                       │
│  │  Static Files   │ (HTML/JS/CSS - served by Go)         │
│  └─────────────────┘                                       │
└─────────────────────────────────────────────────────────────┘
           │
           ▼
┌─────────────────────────────────────────────────────────────┐
│                     Host Machine                            │
│  - Removable drives mounted at configurable paths          │
│  - Docker volumes map host paths to container               │
└─────────────────────────────────────────────────────────────┘
```

---

## Technical Stack

- **Backend:** Go with Gin web framework
- **Database:** SQLite (for profiles, history, settings)
- **Frontend:** Vanilla JavaScript + HTMX (lightweight)
- **Sync Tool:** rsync (must be installed in container)
- **Container:** Docker + Docker Compose

---

## Functionality Specification

### 1. Drive Discovery
- **Input:** List of mount paths configured in docker-compose
- **Process:** Scan configured paths, detect if they exist and are accessible
- **Output:** Display available drives as source/destination options

### 2. Directory Browsing
- List subdirectories and files for selected source/destination
- Show file sizes and modification dates
- Navigate folder hierarchy (click to enter, breadcrumb to go back)
- Sort by name, size, date

### 3. Sync Preview ("Different Data")
- Run `rsync --dry-run --progress -av` to calculate differences
- Display:
  - Number of files to transfer
  - Total size to transfer
  - List of files that will be synced
- No actual data transfer in preview mode

### 4. rsync Command Display
- Show equivalent rsync command being executed
- Display all flags and options used
- Copy-to-clipboard button for the command

### 5. Sync Execution
- Execute actual rsync with progress
- Real-time progress updates via SSE:
  - Files transferred
  - Transfer speed (MB/s)
  - Current file being processed
  - Overall percentage
- Allow cancellation mid-sync

### 6. Sync Direction
- One-way sync per operation (user can reverse source/destination for opposite direction)
- Options:
  - Delete files in destination not in source (optional flag)
  - Preserve permissions, timestamps (default)

### 7. Sync Profiles (NEW)
- Save source/destination pairs as named profiles
- Quick-select from saved profiles
- Edit/delete existing profiles
- Profile stores: name, source path, destination path, rsync options

### 8. Sync History (NEW)
- Log of all past syncs
- Store: timestamp, source, destination, files transferred, bytes transferred, duration, status (success/failed)
- View history details
- Re-run previous sync with same settings

### 9. Resume Sync (NEW)
- Track sync state in SQLite
- Resume interrupted transfers (rsync --partial)
- Show partial progress on resume

### 10. Conflict Handling (NEW)
- Detect files that changed on both source and destination
- UI dialog to choose: keep source, keep destination, or keep both (rename)

### 11. Bandwidth Limit (NEW)
- Slider to throttle transfer speed (--bwlimit)
- Options: Unlimited, 1MB/s, 5MB/s, 10MB/s, 50MB/s, 100MB/s

### 12. Checksum Mode (NEW)
- Verify files byte-by-byte (rsync -c)
- Slower but more accurate
- Toggle in UI

### 13. Compression Toggle (NEW)
- Enable/disable rsync compression (-z)
- Default: enabled for remote, disabled for local

### 14. Include/Exclude Filters (NEW)
- Text patterns for filtering files
- Common presets: "Exclude .git", "Only Images", "Exclude node_modules"
- Custom pattern input

### 15. Theme Toggle (NEW)
- Dark/Light mode
- Persist preference in SQLite

### 16. Responsive UI (NEW)
- Works on tablets/phones
- Collapsible sidebar on small screens

### 17. Keyboard Shortcuts (NEW)
- Ctrl+P: Preview
- Ctrl+S: Sync
- Ctrl+H: Show history
- Ctrl+,: Settings

### 18. Scheduled Syncs (NEW)
- Create cron-style schedules
- Run sync automatically at set times
- Enable/disable schedules
- Stored in SQLite

### 19. Multiple Sync Queue (NEW)
- Queue several sync jobs
- Run sequentially
- View queue status
- Reorder queue

### 20. Notifications (NEW)
- Desktop notifications when sync completes
- Sound alert option

---

## rsync Flags UI

The UI will expose commonly used rsync flags as toggles and inputs. Each flag shows a tooltip with explanation.

### Basic Options

| Flag | Name | Description | Default |
|------|------|--------------|---------|
| `-a` | Archive Mode | Preserve permissions, timestamps, symlinks, etc. | ON |
| `-v` | Verbose | Show detailed output | ON |
| `-h` | Human Readable | Show sizes in KB/MB/GB | ON |
| `-z` | Compress | Compress data during transfer | ON |

### Transfer Options

| Flag | Name | Description | Default |
|------|------|--------------|---------|
| `--progress` | Progress | Show transfer progress | ON |
| `--partial` | Partial | Keep partially transferred files | ON |
| `--bwlimit=KBPS` | Bandwidth | Limit transfer speed (KB/s) | OFF (unlimited) |
| `-P` | Progress + Partial | Short for --progress --partial | OFF |

### Sync Behavior

| Flag | Name | Description | Default |
|------|------|--------------|---------|
| `--delete` | Delete | Remove files in dest not in source | OFF |
| `--delete-before` | Delete Before | Delete before transferring new | OFF |
| `--delete-after` | Delete After | Delete after transferring new | OFF |
| `--delete-excluded` | Delete Excluded | Also delete excluded files from dest | OFF |

### Comparison Options

| Flag | Name | Description | Default |
|------|------|--------------|---------|
| `-c` | Checksum | Use checksums instead of mod time/size | OFF |
| `-u` | Update | Skip files that are newer on receiver | OFF |
| `--size-only` | Size Only | Skip files based on size only | OFF |

### File Filtering

| Flag | Name | Description | Default |
|------|------|--------------|---------|
| `--exclude=PATTERN` | Exclude | Exclude files matching pattern | OFF |
| `--include=PATTERN` | Include | Include files matching pattern | OFF |
| `--filter=TYPE` | Filter | Custom filter rules | OFF |

### Other Options

| Flag | Name | Description | Default |
|------|------|--------------|---------|
| `-n` | Dry Run | Show what would be synced (Preview) | N/A |
| `--dry-run` | Dry Run | Same as -n | N/A |
| `--remove-source-files` | Remove Source | Delete source files after transfer | OFF |
| `--chmod=MODE` | Chmod | Change permissions | OFF |
| `--owner` | Owner | Preserve owner (needs root) | OFF |
| `--group` | Group | Preserve group | OFF |
| `--times` | Times | Preserve modification times | ON |
| `--perms` | Permissions | Preserve permissions | ON |

### UI Representation

```
┌─────────────────────────────────────────────────────────────┐
│  Sync Options                                              │
├─────────────────────────────────────────────────────────────┤
│  [✓] Archive Mode (-a)    [✓] Verbose (-v)                 │
│  [✓] Human Readable (-h)  [✓] Compression (-z)             │
│  [✓] Show Progress        [ ] Delete Files                 │
│  [ ] Checksum Mode       [ ] Keep Partial                  │
├─────────────────────────────────────────────────────────────┤
│  Bandwidth Limit: [Unlimited ▼]                            │
│  Exclude Pattern:  [________________] [+Add]               │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Excluded: .git/, node_modules/, *.tmp                │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

---

## Database Schema (SQLite)

```sql
-- Sync Profiles
CREATE TABLE profiles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    source_path TEXT NOT NULL,
    destination_path TEXT NOT NULL,
    options TEXT DEFAULT '-avh --progress',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Sync History
CREATE TABLE sync_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    profile_id INTEGER,
    source_path TEXT NOT NULL,
    destination_path TEXT NOT NULL,
    options TEXT,
    files_transferred INTEGER DEFAULT 0,
    bytes_transferred INTEGER DEFAULT 0,
    duration_seconds INTEGER DEFAULT 0,
    status TEXT CHECK(status IN ('success', 'failed', 'cancelled')),
    error_message TEXT,
    started_at DATETIME,
    completed_at DATETIME,
    FOREIGN KEY (profile_id) REFERENCES profiles(id)
);

-- Sync State (for resume)
CREATE TABLE sync_state (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_path TEXT NOT NULL,
    destination_path TEXT NOT NULL,
    options TEXT,
    last_file TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Schedules
CREATE TABLE schedules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    profile_id INTEGER,
    cron_expression TEXT NOT NULL,
    enabled BOOLEAN DEFAULT 1,
    last_run DATETIME,
    next_run DATETIME,
    FOREIGN KEY (profile_id) REFERENCES profiles(id)
);

-- Settings
CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT
);

-- Include/Exclude Presets
CREATE TABLE presets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    type TEXT CHECK(type IN ('include', 'exclude')),
    pattern TEXT NOT NULL,
    is_default BOOLEAN DEFAULT 0
);
```

---

## User Interface

### Layout (Desktop)
```
┌──────────────────────────────────────────────────────────────────┐
│  SyncIt          [Profiles ▼] [History] [Settings]    [🌙/☀️]  │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐      ┌─────────────┐      ┌─────────────┐     │
│  │   Source    │  ➜   │  Direction  │  ➜   │Destination  │     │
│  │  [Select ▼] │      │    [→]     │      │ [Select ▼]  │     │
│  └─────────────┘      └─────────────┘      └─────────────┘     │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │  Options: [⚙️ Configure]   [Save Profile] [Load Profile]  │  │
│  └──────────────────────────────────────────────────────────┘  │
├──────────────────────────────────────────────────────────────────┤
│  [Browse Source]    [Browse Destination]                        │
│                                                                  │
│  ┌──────────────────────┐  ┌────────────────────────────────┐  │
│  │ Source Contents      │  │ Destination Contents           │  │
│  │ 📁 folder1/          │  │ 📁 folder1/                     │  │
│  │ 📁 folder2/          │  │ 📁 folder2/                     │  │
│  │ 📄 file1.txt  1.2MB  │  │ 📄 file1.txt  1.2MB             │  │
│  └──────────────────────┘  └────────────────────────────────┘  │
├──────────────────────────────────────────────────────────────────┤
│  [Preview Changes]  [Sync Now]  [Show Command]  [Queue]        │
├──────────────────────────────────────────────────────────────────┤
│  ┌────────────────────────────────────────────────────────────┐│
│  │ Preview / Progress Output                                   ││
│  │ ...                                                         ││
│  └────────────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘
```

### Components
1. **Top Bar:** Logo, Profile dropdown, History, Settings, Theme toggle
2. **Drive Selectors:** Dropdowns to pick source and destination from configured paths
3. **Direction Toggle:** Button to swap source/destination
4. **Options Panel:** Expandable rsync flags configuration
5. **Directory Browsers:** Two panels showing file trees
6. **Action Buttons:** Preview, Sync, Command, Queue
7. **Output Panel:** Shows preview results, progress, or command

### Settings Modal
```
┌─────────────────────────────────────────────────────────────┐
│  Settings                                              [X] │
├─────────────────────────────────────────────────────────────┤
│  Theme: [Light] [Dark]                                    │
│  Default Options: [-avh --progress]                       │
│  Notifications: [✓] Enable Desktop Notifications          │
│  Sound: [✓] Play sound on complete                       │
│  ─────────────────────────────────────────────────────── │
│  Bandwidth Limit: [Unlimited ▼]                          │
│  ─────────────────────────────────────────────────────── │
│  Exclude Presets:                                         │
│  [✓] .git/                                                │
│  [✓] node_modules/                                        │
│  [ ] *.tmp                                                │
│  [+ Add Custom]                                           │
└─────────────────────────────────────────────────────────────┘
```

### History Modal
```
┌─────────────────────────────────────────────────────────────┐
│  Sync History                                          [X] │
├─────────────────────────────────────────────────────────────┤
│  ┌────────────────────────────────────────────────────────┐ │
│  │ 🔄 Mar 17 2026 10:30 AM  | disk1 → backup  | 150 files │ │
│  │    Status: ✅ Success | 2.3 GB | 5m 23s               │ │
│  ├────────────────────────────────────────────────────────┤ │
│  │ 🔄 Mar 16 2026 02:15 PM  | disk2 → disk1   | 45 files  │ │
│  │    Status: ✅ Success | 800 MB | 2m 10s               │ │
│  ├────────────────────────────────────────────────────────┤ │
│  │ 🔄 Mar 15 2026 09:00 AM  | backup → disk1  | Failed    │ │
│  │    Status: ❌ Failed | Error: Connection lost           │ │
│  └────────────────────────────────────────────────────────┘ │
│  [Re-run] [View Details] [Delete]                          │
└─────────────────────────────────────────────────────────────┘
```

---

## Configuration (docker-compose)

```yaml
services:
  syncit:
    image: syncit:latest
    container_name: syncit
    ports:
      - "8080:8080"
    volumes:
      - /path/to/disk1:/mnt/disk1:ro
      - /path/to/disk2:/mnt/disk2:ro
      - /path/to/backup:/mnt/backup:ro
      - syncit_data:/data
    environment:
      - MOUNT_PATHS=/mnt/disk1,/mnt/disk2,/mnt/backup
      - RSYNC_OPTIONS=-avh --progress
      - PORT=8080
    restart: unless-stopped

volumes:
  syncit_data:
```

### Environment Variables
| Variable | Description | Default |
|----------|-------------|---------|
| `MOUNT_PATHS` | Comma-separated list of paths to scan | `/mnt/*` |
| `RSYNC_OPTIONS` | Default rsync flags | `-avh --progress` |
| `PORT` | HTTP server port | `8080` |
| `DB_PATH` | SQLite database path | `/data/syncit.db` |

---

## API Endpoints

### Drives
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/drives` | List available drives |
| GET | `/api/browse` | List directory contents |
| GET | `/api/drives/stats` | Get drive usage stats |

### Sync
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/sync/preview` | Run rsync dry-run |
| POST | `/api/sync/start` | Execute actual rsync |
| GET | `/api/sync/stream` | SSE for progress updates |
| DELETE | `/api/sync` | Cancel ongoing sync |

### Profiles
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/profiles` | List all profiles |
| POST | `/api/profiles` | Create new profile |
| PUT | `/api/profiles/:id` | Update profile |
| DELETE | `/api/profiles/:id` | Delete profile |

### History
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/history` | List sync history |
| GET | `/api/history/:id` | Get history details |
| POST | `/api/history/:id/rerun` | Re-run past sync |
| DELETE | `/api/history/:id` | Delete history entry |

### Schedules
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/schedules` | List schedules |
| POST | `/api/schedules` | Create schedule |
| PUT | `/api/schedules/:id` | Update schedule |
| DELETE | `/api/schedules/:id` | Delete schedule |

### Settings
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/settings` | Get all settings |
| PUT | `/api/settings` | Update settings |

### Queue
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/queue` | List queued jobs |
| POST | `/api/queue` | Add job to queue |
| DELETE | `/api/queue/:id` | Remove from queue |
| PUT | `/api/queue/reorder` | Reorder queue |

### Request/Response Examples

**GET /api/drives**
```json
{
  "drives": [
    {"path": "/mnt/disk1", "name": "disk1", "accessible": true, "total_space": "500GB", "used_space": "200GB"},
    {"path": "/mnt/disk2", "name": "disk2", "accessible": false}
  ]
}
```

**POST /api/sync/preview**
```json
{
  "source": "/mnt/disk1",
  "destination": "/mnt/disk2",
  "options": "-avh --progress --dry-run"
}
```

**Response:**
```json
{
  "files_to_transfer": 150,
  "total_size": "2.3 GB",
  "files": [
    {"path": "folder1/file.txt", "size": "1.2 MB", "action": "update"}
  ]
}
```

**GET /api/sync/stream (SSE)**
```
data: {"phase": "calculating", "message": "Building file list..."}
data: {"phase": "syncing", "file": "file1.txt", "progress": 45, "speed": "15.2 MB/s", "transferred": 45, "total": 100}
data: {"phase": "complete", "total_files": 100, "transferred": 100, "duration": 120}
```

**GET /api/profiles**
```json
{
  "profiles": [
    {"id": 1, "name": "Backup Photos", "source": "/mnt/disk1/photos", "destination": "/mnt/backup/photos"},
    {"id": 2, "name": "Work Files", "source": "/mnt/disk2/work", "destination": "/mnt/backup/work"}
  ]
}
```

---

## File Structure

```
syncit/
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   ├── database.go
│   │   ├── migrations.go
│   │   └── models.go
│   ├── handlers/
│   │   ├── drives.go
│   │   ├── browse.go
│   │   ├── sync.go
│   │   ├── profiles.go
│   │   ├── history.go
│   │   ├── schedules.go
│   │   └── settings.go
│   ├── rsync/
│   │   └── runner.go
│   ├── sse/
│   │   └── manager.go
│   └── scheduler/
│       └── cron.go
├── static/
│   ├── index.html
│   ├── styles.css
│   └── app.js
└── README.md
```

---

## Acceptance Criteria

### Must Have
- [ ] Docker container runs on Linux/macOS
- [ ] Configured mount paths appear in UI as selectable drives
- [ ] Can browse directories within selected drives
- [ ] Preview shows files that would be synced (dry-run)
- [ ] Sync executes and shows real-time progress
- [ ] rsync command is displayed with copy button
- [ ] SQLite database for persistent storage

### Should Have
- [ ] Progress shows transfer speed and percentage
- [ ] Cancel button stops ongoing sync
- [ ] Error handling for inaccessible paths
- [ ] Sync profiles (save/load)
- [ ] Sync history with re-run option
- [ ] Dark/Light theme toggle
- [ ] Bandwidth limit option

### Nice to Have
- [ ] Conflict handling UI
- [ ] Scheduled syncs (cron)
- [ ] Multiple sync queue
- [ ] Desktop notifications
- [ ] Keyboard shortcuts
- [ ] Responsive mobile UI

---

## Notes

- rsync must be installed in the Docker image
- Container runs in read-only mode by default (volumes mounted as `:ro`)
- For cancellation, use process group kill
- SSE for progress is simpler than WebSocket for this use case
- SQLite database stored in mounted volume for persistence
- Default presets can be seeded on first run