package fixedwindow

import (
	"sync"
	"time"
)

type Window struct {
	Count      int
	Start      time.Time
	LastSeenAt time.Time
}

type Limiter struct {
	limit  int
	window time.Duration
	ttl    time.Duration

	users map[string]*Window

	mu sync.Mutex
}

func New(limit int, window time.Duration, ttl time.Duration) *Limiter {
	l := &Limiter{
		limit:  limit,
		window: window,
		ttl:    ttl,
		users:  make(map[string]*Window),
	}

	go l.cleanup()

	return l
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	window, exists := l.users[key]

	// First time client or completely new window entry
	if !exists {
		l.users[key] = &Window{
			Count:      1,
			Start:      now,
			LastSeenAt: now,
		}

		return true
	}

	// updating the last seen timestamp for the cleanup
	window.LastSeenAt = now

	// Clent window expired so reseting the fixed window boundary
	if now.Sub(window.Start) >= l.window {
		window.Count = 1
		window.Start = now

		return true
	}

	// rate limit exceeded
	if window.Count >= l.limit {
		return false
	}

	// client inside the current window
	window.Count++

	return true
}
