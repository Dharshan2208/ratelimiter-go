package slidingcounter

import (
	"sync"
	"time"
)

type Window struct {
	CurrentCount  int
	PreviousCount int

	CurrentStart time.Time
	LastSeenAt   time.Time
}

type Limiter struct {
	limit  int
	window time.Duration

	users map[string]*Window

	mu sync.Mutex
}

func New(limit int, window, ttl time.Duration) *Limiter {
	return &Limiter{
		limit:  limit,
		window: window,
		users:  make(map[string]*Window),
	}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	w, exists := l.users[key]
	if !exists {
		l.users[key] = &Window{
			CurrentCount: 1,
			CurrentStart: now,
			LastSeenAt:   now,
		}
		return true
	}

	w.LastSeenAt = now

	// Move to the next window if needed.
	if now.Sub(w.CurrentStart) >= l.window {
		w.PreviousCount = w.CurrentCount
		w.CurrentCount = 0
		w.CurrentStart = now
	}

	elapsed := now.Sub(w.CurrentStart)
	remaining := l.window - elapsed

	weight := remaining.Seconds() / l.window.Seconds()

	estimated := float64(w.CurrentCount) +
		float64(w.PreviousCount)*weight

	if estimated >= float64(l.limit) {
		return false
	}

	w.CurrentCount++

	return true
}
