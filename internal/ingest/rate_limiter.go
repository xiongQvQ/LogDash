package ingest

import (
	"sync"
	"time"
)

type TokenBucketStore struct {
	mu       sync.Mutex
	buckets  map[string]*tokenBucket
	burst    int
	rate     float64
	stopCh   chan struct{}
}

type tokenBucket struct {
	tokens   float64
	lastTime time.Time
}

func NewTokenBucketStore(burst int, sustainedRate float64) *TokenBucketStore {
	s := &TokenBucketStore{
		buckets: make(map[string]*tokenBucket),
		burst:   burst,
		rate:    sustainedRate,
		stopCh:  make(chan struct{}),
	}
	go s.cleanup()
	return s
}

func (s *TokenBucketStore) Allow(projectID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, ok := s.buckets[projectID]
	if !ok {
		b = &tokenBucket{tokens: float64(s.burst), lastTime: time.Now()}
		s.buckets[projectID] = b
	}

	now := time.Now()
	elapsed := now.Sub(b.lastTime).Seconds()
	b.tokens += elapsed * s.rate
	if b.tokens > float64(s.burst) {
		b.tokens = float64(s.burst)
	}
	b.lastTime = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func (s *TokenBucketStore) Shutdown() {
	close(s.stopCh)
}

func (s *TokenBucketStore) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.mu.Lock()
			threshold := time.Now().Add(-10 * time.Minute)
			for id, b := range s.buckets {
				if b.lastTime.Before(threshold) {
					delete(s.buckets, id)
				}
			}
			s.mu.Unlock()
		}
	}
}
