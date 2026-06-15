package broadcast

import (
	"testing"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
)

func TestSubscribeBroadcast(t *testing.T) {
	hub := NewHub()

	ch, unsub := hub.Subscribe("project-a")
	defer unsub()

	hub.Broadcast(Message{Type: "log", ProjectID: "project-a", LogEntry: model.LogEntry{Message: "hello"}})

	select {
	case msg := <-ch:
		if msg.LogEntry.Message != "hello" {
			t.Errorf("expected 'hello', got %q", msg.LogEntry.Message)
		}
	case <-time.After(time.Second):
		t.Error("timed out waiting for broadcast")
	}
}

func TestBroadcastDifferentProject(t *testing.T) {
	hub := NewHub()

	ch, unsub := hub.Subscribe("project-a")
	defer unsub()

	// Broadcast to different project
	hub.Broadcast(Message{Type: "log", ProjectID: "project-b"})

	select {
	case <-ch:
		t.Error("should not receive broadcast for different project")
	case <-time.After(100 * time.Millisecond):
		// expected
	}
}

func TestUnsubscribe(t *testing.T) {
	hub := NewHub()

	ch, unsub := hub.Subscribe("project-a")
	unsub()

	hub.Broadcast(Message{Type: "log", ProjectID: "project-a"})

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("channel should be closed after unsubscribe")
		}
	case <-time.After(100 * time.Millisecond):
		// ok, no message
	}
}

func TestNonBlockingBroadcast(t *testing.T) {
	hub := NewHub()

	// Create a subscriber with a full channel (buffer size 256)
	ch, unsub := hub.Subscribe("project-a")
	defer unsub()

	// Fill the channel
	for i := 0; i < 256; i++ {
		ch <- Message{Type: "log", ProjectID: "project-a"}
	}

	// This broadcast should not block (channel is full, message dropped silently)
	done := make(chan bool)
	go func() {
		hub.Broadcast(Message{Type: "log", ProjectID: "project-a"})
		done <- true
	}()

	select {
	case <-done:
		// ok, non-blocking
	case <-time.After(time.Second):
		t.Error("broadcast blocked on full channel")
	}
}
