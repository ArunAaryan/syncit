// SyncIt Frontend Application

const API_BASE = '/api';

// State
let currentSource = '';
let currentDest = '';
let excludePatterns = [];
let sseConnected = false;
let eventSource = null;

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    loadDrives();
    loadPresets();
    loadSettings();
    setupEventListeners();
    loadProfiles();
    loadHistory();
});

// Event Listeners
function setupEventListeners() {
    // Drive selection
    document.getElementById('sourceSelect').addEventListener('change', onSourceChange);
    document.getElementById('destSelect').addEventListener('change', onDestChange);

    // Swap button
    document.getElementById('swapBtn').addEventListener('click', swapDrives);

    // Options panel
    document.getElementById('toggleOptions').addEventListener('click', toggleOptions);

    // Exclude patterns
    document.getElementById('addExclude').addEventListener('click', addExcludePattern);

    // Action buttons
    document.getElementById('previewBtn').addEventListener('click', previewChanges);
    document.getElementById('syncBtn').addEventListener('click', startSync);
    document.getElementById('commandBtn').addEventListener('click', showCommand);
    document.getElementById('cancelBtn').addEventListener('click', cancelSync);

    // Theme toggle
    document.getElementById('themeToggle').addEventListener('click', toggleTheme);

    // Modals
    setupModalListeners();
}

// Modal Setup
function setupModalListeners() {
    // Profiles Modal
    document.getElementById('profilesBtn').addEventListener('click', () => showModal('profilesModal'));
    document.getElementById('closeProfilesModal').addEventListener('click', () => hideModal('profilesModal'));
    document.getElementById('saveProfileBtn').addEventListener('click', saveProfile);

    // History Modal
    document.getElementById('historyBtn').addEventListener('click', () => showModal('historyModal'));
    document.getElementById('closeHistoryModal').addEventListener('click', () => hideModal('historyModal'));

    // Settings Modal
    document.getElementById('settingsBtn').addEventListener('click', () => showModal('settingsModal'));
    document.getElementById('closeSettingsModal').addEventListener('click', () => hideModal('settingsModal'));

    // Command Modal
    document.getElementById('closeCommandModal').addEventListener('click', () => hideModal('commandModal'));
    document.getElementById('copyCommand').addEventListener('click', copyCommand);

    // Close on backdrop click
    document.querySelectorAll('.modal').forEach(modal => {
        modal.addEventListener('click', (e) => {
            if (e.target === modal) hideModal(modal.id);
        });
    });
}

// API Functions
async function loadDrives() {
    try {
        const response = await fetch(`${API_BASE}/drives`);
        const data = await response.json();

        const sourceSelect = document.getElementById('sourceSelect');
        const destSelect = document.getElementById('destSelect');

        sourceSelect.innerHTML = '<option value="">Select source drive...</option>';
        destSelect.innerHTML = '<option value="">Select destination drive...</option>';

        data.drives.forEach(drive => {
            const option = `<option value="${drive.path}" ${!drive.accessible ? 'disabled' : ''}>${drive.name} (${drive.path})${!drive.accessible ? ' - Inaccessible' : ''}</option>`;
            sourceSelect.innerHTML += option;
            destSelect.innerHTML += option;
        });
    } catch (error) {
        console.error('Failed to load drives:', error);
    }
}

async function loadPresets() {
    try {
        const response = await fetch(`${API_BASE}/presets`);
        const data = await response.json();

        excludePatterns = data.presets
            .filter(p => p.type === 'exclude')
            .map(p => p.pattern);

        renderExcludeList();
    } catch (error) {
        console.error('Failed to load presets:', error);
    }
}

async function loadSettings() {
    try {
        const response = await fetch(`${API_BASE}/settings`);
        const data = await response.json();

        if (data.settings.theme === 'dark') {
            document.body.setAttribute('data-theme', 'dark');
        }
        if (data.settings.default_options) {
            document.getElementById('defaultOptions').value = data.settings.default_options;
        }
    } catch (error) {
        console.error('Failed to load settings:', error);
    }
}

async function loadProfiles() {
    try {
        const response = await fetch(`${API_BASE}/profiles`);
        const data = await response.json();
        renderProfiles(data.profiles);
    } catch (error) {
        console.error('Failed to load profiles:', error);
    }
}

async function loadHistory() {
    try {
        const response = await fetch(`${API_BASE}/history`);
        const data = await response.json();
        renderHistory(data.history);
    } catch (error) {
        console.error('Failed to load history:', error);
    }
}

// Drive Selection
function onSourceChange(e) {
    currentSource = e.target.value;
    if (currentSource) {
        browseDirectory(currentSource, 'sourceBrowser', 'sourcePath');
    }
}

function onDestChange(e) {
    currentDest = e.target.value;
    if (currentDest) {
        browseDirectory(currentDest, 'destBrowser', 'destPath');
    }
}

function swapDrives() {
    const sourceSelect = document.getElementById('sourceSelect');
    const destSelect = document.getElementById('destSelect');

    const temp = sourceSelect.value;
    sourceSelect.value = destSelect.value;
    destSelect.value = temp;

    currentSource = sourceSelect.value;
    currentDest = destSelect.value;

    if (currentSource) browseDirectory(currentSource, 'sourceBrowser', 'sourcePath');
    if (currentDest) browseDirectory(currentDest, 'destBrowser', 'destPath');
}

// Browse Directory
async function browseDirectory(path, containerId, pathDisplayId) {
    try {
        const response = await fetch(`${API_BASE}/browse?path=${encodeURIComponent(path)}`);
        const data = await response.json();

        renderFiles(data.files, containerId, path);
        document.getElementById(pathDisplayId).textContent = path;
    } catch (error) {
        console.error('Failed to browse directory:', error);
    }
}

function renderFiles(files, containerId, basePath) {
    const container = document.getElementById(containerId);

    if (!files || files.length === 0) {
        container.innerHTML = '<div class="empty-state">No files found</div>';
        return;
    }

    let html = '<div class="breadcrumb"><span class="breadcrumb-item" onclick="navigateUp(\'' + basePath + '\', \'' + containerId + '\')">..</span></div>';

    // Sort: directories first, then files
    const sorted = [...files].sort((a, b) => {
        if (a.is_dir && !b.is_dir) return -1;
        if (!a.is_dir && b.is_dir) return 1;
        return a.name.localeCompare(b.name);
    });

    sorted.forEach(file => {
        const icon = file.is_dir ? '📁' : '📄';
        const size = file.is_dir ? '' : formatSize(file.size);
        html += `
            <div class="file-item ${file.is_dir ? 'directory' : ''}" onclick="${file.is_dir ? `browseDirectory('${file.path}', '${containerId}', '${containerId === 'sourceBrowser' ? 'sourcePath' : 'destPath'}')` : ''}">
                <span>${icon}</span>
                <span class="name">${file.name}</span>
                <span class="size">${size}</span>
                <span class="date">${file.mod_time}</span>
            </div>
        `;
    });

    container.innerHTML = html;
}

function navigateUp(path, containerId) {
    const parent = path.split('/').slice(0, -1).join('/') || '/';
    const pathDisplay = containerId === 'sourceBrowser' ? 'sourcePath' : 'destPath';
    browseDirectory(parent, containerId, pathDisplay);
}

// Options Panel
function toggleOptions() {
    document.getElementById('optionsContent').classList.toggle('show');
}

function addExcludePattern() {
    const input = document.getElementById('excludePattern');
    const pattern = input.value.trim();

    if (pattern && !excludePatterns.includes(pattern)) {
        excludePatterns.push(pattern);
        renderExcludeList();
        input.value = '';
    }
}

function removeExcludePattern(index) {
    excludePatterns.splice(index, 1);
    renderExcludeList();
}

function renderExcludeList() {
    const container = document.getElementById('excludeList');
    container.innerHTML = excludePatterns.map((p, i) => `
        <span class="exclude-tag">
            ${p}
            <button onclick="removeExcludePattern(${i})">&times;</button>
        </span>
    `).join('');
}

// Build Options String
function buildOptionsString() {
    let opts = [];

    if (document.getElementById('optArchive').checked) opts.push('-a');
    if (document.getElementById('optVerbose').checked) opts.push('-v');
    if (document.getElementById('optHuman').checked) opts.push('-h');
    if (document.getElementById('optCompress').checked) opts.push('-z');
    if (document.getElementById('optProgress').checked) opts.push('--progress');
    if (document.getElementById('optDelete').checked) opts.push('--delete');
    if (document.getElementById('optChecksum').checked) opts.push('-c');
    if (document.getElementById('optPartial').checked) opts.push('--partial');

    const bandwidth = document.getElementById('bandwidthLimit').value;
    if (bandwidth) opts.push(`--bwlimit=${bandwidth}`);

    excludePatterns.forEach(p => opts.push(`--exclude=${p}`));

    return opts.join(' ');
}

// Preview Changes
async function previewChanges() {
    if (!currentSource || !currentDest) {
        output('Please select both source and destination drives');
        return;
    }

    output('Running preview (dry-run)...\n');

    try {
        const response = await fetch(`${API_BASE}/sync/preview`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                source: currentSource,
                destination: currentDest,
                options: buildOptionsString()
            })
        });

        const data = await response.json();

        output(`Preview Results:
==================
Files to transfer: ${data.files_to_transfer}
Command: ${data.command}

Files:
${data.files ? data.files.slice(0, 20).join('\n') : 'No files to sync'}
${data.files && data.files.length > 20 ? `\n... and ${data.files.length - 20} more files` : ''}`);
    } catch (error) {
        output(`Error: ${error.message}`);
    }
}

// Start Sync
async function startSync() {
    if (!currentSource || !currentDest) {
        output('Please select both source and destination drives');
        return;
    }

    output('Starting sync...\n');

    // Show cancel button
    document.getElementById('cancelBtn').style.display = 'inline-flex';

    // Connect to SSE for progress updates
    connectSSE();

    try {
        const response = await fetch(`${API_BASE}/sync/start`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                source: currentSource,
                destination: currentDest,
                options: buildOptionsString()
            })
        });

        const data = await response.json();
        output(`Sync started!\nCommand: ${data.command}\n\nWaiting for progress...`);
    } catch (error) {
        output(`Error: ${error.message}`);
        document.getElementById('cancelBtn').style.display = 'none';
    }
}

// SSE Connection
function connectSSE() {
    if (eventSource) {
        eventSource.close();
    }

    eventSource = new EventSource(`${API_BASE}/sync/stream`);

    eventSource.onmessage = (event) => {
        const data = JSON.parse(event.data);
        handleProgress(data);
    };

    eventSource.onerror = () => {
        sseConnected = false;
    };
}

function handleProgress(data) {
    const outputEl = document.getElementById('output');

    switch (data.phase) {
        case 'calculating':
            outputEl.innerHTML += `\n${data.message}`;
            break;
        case 'syncing':
            const progressHtml = `
                <div class="progress-container">
                    <div class="progress-bar">
                        <div class="progress-fill" style="width: ${data.progress || 0}%"></div>
                    </div>
                    <div class="progress-info">
                        <span>${data.file || 'Transferring...'}</span>
                        <span>${data.speed || ''} - ${data.transferred || 0}/${data.total || '?'} files</span>
                    </div>
                </div>
            `;
            outputEl.innerHTML = progressHtml;
            break;
        case 'complete':
            outputEl.innerHTML += `\n\n✅ Sync completed!
   Files transferred: ${data.transferred}
   Duration: ${formatDuration(data.duration)}`;
            document.getElementById('cancelBtn').style.display = 'none';
            if (eventSource) {
                eventSource.close();
            }
            // Show notification
            if (document.getElementById('enableNotifications').checked) {
                showNotification('Sync Complete', `${data.transferred} files transferred`);
            }
            break;
        case 'error':
            outputEl.innerHTML += `\n❌ Error: ${data.message}`;
            document.getElementById('cancelBtn').style.display = 'none';
            break;
        case 'cancelled':
            outputEl.innerHTML += `\n⚠️ Sync cancelled`;
            document.getElementById('cancelBtn').style.display = 'none';
            break;
    }

    outputEl.scrollTop = outputEl.scrollHeight;
}

// Cancel Sync
async function cancelSync() {
    try {
        await fetch(`${API_BASE}/sync`, { method: 'DELETE' });
        output('\nCancelling sync...');
    } catch (error) {
        console.error('Failed to cancel sync:', error);
    }
}

// Show Command
async function showCommand() {
    if (!currentSource || !currentDest) {
        output('Please select both source and destination drives');
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/sync/command?source=${encodeURIComponent(currentSource)}&destination=${encodeURIComponent(currentDest)}&options=${encodeURIComponent(buildOptionsString())}`);
        const data = await response.json();

        document.getElementById('commandDisplay').textContent = data.command;
        showModal('commandModal');
    } catch (error) {
        console.error('Failed to get command:', error);
    }
}

// Output
function output(text) {
    document.getElementById('output').innerHTML = text;
}

// Theme Toggle
function toggleTheme() {
    const isDark = document.body.getAttribute('data-theme') === 'dark';
    document.body.setAttribute('data-theme', isDark ? 'light' : 'dark');

    fetch(`${API_BASE}/settings`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            key: 'theme',
            value: isDark ? 'light' : 'dark'
        })
    });
}

// Modals
function showModal(id) {
    document.getElementById(id).classList.add('show');
}

function hideModal(id) {
    document.getElementById(id).classList.remove('show');
}

// Render Profiles
function renderProfiles(profiles) {
    const container = document.getElementById('profilesList');

    if (!profiles || profiles.length === 0) {
        container.innerHTML = '<div class="empty-state">No profiles saved</div>';
        return;
    }

    container.innerHTML = profiles.map(p => `
        <div class="profile-item">
            <div class="profile-info" onclick="loadProfile(${p.id})">
                <div class="profile-name">${p.name}</div>
                <div class="profile-paths">${p.source_path} → ${p.destination_path}</div>
            </div>
            <div class="profile-actions">
                <button class="btn btn-small btn-danger" onclick="deleteProfile(${p.id})">Delete</button>
            </div>
        </div>
    `).join('');
}

// Save Profile
async function saveProfile() {
    const name = document.getElementById('profileName').value.trim();

    if (!name || !currentSource || !currentDest) {
        alert('Please enter a name and select source/destination');
        return;
    }

    try {
        await fetch(`${API_BASE}/profiles`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                name,
                source_path: currentSource,
                destination_path: currentDest,
                options: buildOptionsString()
            })
        });

        document.getElementById('profileName').value = '';
        loadProfiles();
        hideModal('profilesModal');
    } catch (error) {
        console.error('Failed to save profile:', error);
    }
}

// Load Profile
async function loadProfile(id) {
    try {
        const response = await fetch(`${API_BASE}/profiles/${id}`);
        const data = await response.json();

        document.getElementById('sourceSelect').value = data.profile.source_path;
        document.getElementById('destSelect').value = data.profile.destination_path;
        currentSource = data.profile.source_path;
        currentDest = data.profile.destination_path;

        hideModal('profilesModal');

        if (currentSource) browseDirectory(currentSource, 'sourceBrowser', 'sourcePath');
        if (currentDest) browseDirectory(currentDest, 'destBrowser', 'destPath');
    } catch (error) {
        console.error('Failed to load profile:', error);
    }
}

// Delete Profile
async function deleteProfile(id) {
    if (!confirm('Are you sure you want to delete this profile?')) return;

    try {
        await fetch(`${API_BASE}/profiles/${id}`, { method: 'DELETE' });
        loadProfiles();
    } catch (error) {
        console.error('Failed to delete profile:', error);
    }
}

// Render History
function renderHistory(history) {
    const container = document.getElementById('historyList');

    if (!history || history.length === 0) {
        container.innerHTML = '<div class="empty-state">No sync history</div>';
        return;
    }

    container.innerHTML = history.map(h => `
        <div class="history-item">
            <div class="history-info">
                <div class="history-status ${h.status}">${h.status}</div>
                <div class="history-meta">
                    ${h.source_path} → ${h.destination_path}<br>
                    ${h.files_transferred} files | ${formatDuration(h.duration_seconds)} | ${new Date(h.started_at).toLocaleString()}
                </div>
            </div>
            <button class="btn btn-small btn-secondary" onclick="rerunHistory(${h.id})">Re-run</button>
        </div>
    `).join('');
}

// Rerun History
async function rerunHistory(id) {
    try {
        const response = await fetch(`${API_BASE}/history/${id}`);
        const data = await response.json();

        document.getElementById('sourceSelect').value = data.history.source_path;
        document.getElementById('destSelect').value = data.history.destination_path;
        currentSource = data.history.source_path;
        currentDest = data.history.destination_path;

        hideModal('historyModal');

        startSync();
    } catch (error) {
        console.error('Failed to re-run history:', error);
    }
}

// Copy Command
function copyCommand() {
    const command = document.getElementById('commandDisplay').textContent;
    navigator.clipboard.writeText(command).then(() => {
        alert('Command copied to clipboard!');
    });
}

// Notifications
function showNotification(title, body) {
    if ('Notification' in window && Notification.permission === 'granted') {
        new Notification(title, { body });
    } else if ('Notification' in window && Notification.permission !== 'denied') {
        Notification.requestPermission().then(permission => {
            if (permission === 'granted') {
                new Notification(title, { body });
            }
        });
    }
}

// Utility Functions
function formatSize(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

function formatDuration(seconds) {
    if (!seconds) return '0s';
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return m > 0 ? `${m}m ${s}s` : `${s}s`;
}

// Make functions available globally
window.browseDirectory = browseDirectory;
window.navigateUp = navigateUp;
window.removeExcludePattern = removeExcludePattern;
window.loadProfile = loadProfile;
window.deleteProfile = deleteProfile;
window.rerunHistory = rerunHistory;