package sse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/The-40-Thieves/morgiana/internal/auth"
)

// Event is a real-time Server-Sent Event pushed to connected browsers and Android apps.
type Event struct {
	Type string `json:"type"`
	TS   int64  `json:"ts"`
	Data any    `json:"data"`
}

type subscriber struct {
	workspaceID string
	ch          chan []byte
}

// Broker fans out workspace-scoped SSE messages without blocking producers.
type Broker struct {
	mu   sync.RWMutex
	subs map[*subscriber]struct{}
}

// New creates a new SSE broker.
func New() *Broker {
	return &Broker{subs: make(map[*subscriber]struct{})}
}

// Publish encodes and broadcasts an event to matching workspace subscribers.
func (b *Broker) Publish(workspaceID, eventType string, data any) {
	if b == nil {
		return
	}
	payload, err := json.Marshal(Event{
		Type: eventType,
		TS:   time.Now().UnixMilli(),
		Data: data,
	})
	if err != nil {
		return
	}
	frame := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, payload))

	b.mu.RLock()
	for sub := range b.subs {
		if workspaceID != "" && sub.workspaceID != workspaceID {
			continue
		}
		select {
		case sub.ch <- frame:
		default:
			// Drop slow client frames instead of stalling the Hub.
		}
	}
	b.mu.RUnlock()
}

// ServeHTTP streams Server-Sent Events until the client disconnects.
func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	sub := &subscriber{
		workspaceID: auth.WorkspaceID(r.Context()),
		ch:          make(chan []byte, 32),
	}
	b.mu.Lock()
	b.subs[sub] = struct{}{}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.subs, sub)
		b.mu.Unlock()
		close(sub.ch)
	}()

	_, _ = fmt.Fprintf(w, "event: connected\ndata: {\"ts\":%d}\n\n", time.Now().UnixMilli())
	flusher.Flush()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case frame := <-sub.ch:
			_, _ = w.Write(frame)
			flusher.Flush()
		case <-ticker.C:
			_, _ = w.Write([]byte(": keepalive\n\n"))
			flusher.Flush()
		}
	}
}
