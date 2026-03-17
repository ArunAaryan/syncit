package sse

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Event struct {
	Type string
	Data interface{}
}

type Manager struct {
	clients map[chan *Event]bool
	mu      sync.RWMutex
}

var sseManager *Manager

func NewManager() *Manager {
	return &Manager{
		clients: make(map[chan *Event]bool),
	}
}

func GetManager() *Manager {
	if sseManager == nil {
		sseManager = NewManager()
	}
	return sseManager
}

// AddClient registers a new client and returns a channel to receive events
func (m *Manager) AddClient() chan *Event {
	eventChan := make(chan *Event, 100)

	m.mu.Lock()
	m.clients[eventChan] = true
	m.mu.Unlock()

	log.Printf("SSE client added. Total clients: %d", len(m.clients))
	return eventChan
}

// RemoveClient unregisters a client
func (m *Manager) RemoveClient(eventChan chan *Event) {
	m.mu.Lock()
	if _, ok := m.clients[eventChan]; ok {
		delete(m.clients, eventChan)
		close(eventChan)
	}
	m.mu.Unlock()

	log.Printf("SSE client removed. Total clients: %d", len(m.clients))
}

// Broadcast sends an event to all connected clients
func (m *Manager) Broadcast(event *Event) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for client := range m.clients {
		select {
		case client <- event:
		default:
			// Client buffer full, skip
		}
	}
}

// Handler returns an HTTP handler for SSE
func (m *Manager) Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Create client channel
	clientChan := m.AddClient()
	defer m.RemoveClient(clientChan)

	// Keep connection open
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Send initial comment to keep connection alive
	fmt.Fprintf(w, ": %s\n\n", "connected")
	flusher.Flush()

	// Stream events to client
	for {
		select {
		case event, ok := <-clientChan:
			if !ok {
				// Channel closed
				return
			}

			data, err := json.Marshal(event.Data)
			if err != nil {
				log.Printf("Failed to marshal event: %v", err)
				continue
			}

			fmt.Fprintf(w, "event: %s\n", event.Type)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()

		case <-r.Context().Done():
			// Client disconnected
			return
		}
	}
}

// ServeHTTP provides an http.Handler for SSE endpoint
func (m *Manager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.Handler(w, r)
}