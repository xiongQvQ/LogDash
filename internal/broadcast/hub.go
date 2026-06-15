package broadcast

import (
	"sync"

	"github.com/xiongQvQ/LogDash/internal/model"
)

type Message struct {
	Type      string         `json:"type"`
	ProjectID string         `json:"-"`
	LogEntry  model.LogEntry `json:"data,omitempty"`
	Error     string         `json:"error,omitempty"`
}

type Hub struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan Message]struct{}
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[string]map[chan Message]struct{}),
	}
}

// Subscribe returns a channel that receives broadcast messages for the given project,
// and an unsubscribe function.
func (h *Hub) Subscribe(projectID string) (chan Message, func()) {
	ch := make(chan Message, 256)

	h.mu.Lock()
	if h.subscribers[projectID] == nil {
		h.subscribers[projectID] = make(map[chan Message]struct{})
	}
	h.subscribers[projectID][ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if chans, ok := h.subscribers[projectID]; ok {
			delete(chans, ch)
			close(ch)
			if len(chans) == 0 {
				delete(h.subscribers, projectID)
			}
		}
	}
	return ch, unsubscribe
}

// Broadcast sends a message to all subscribers of the given project. Non-blocking.
func (h *Hub) Broadcast(msg Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subscribers[msg.ProjectID] {
		select {
		case ch <- msg:
		default:
			// slow consumer, drop
		}
	}
}
