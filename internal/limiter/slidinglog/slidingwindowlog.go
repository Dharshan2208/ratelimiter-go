package slidinglog

import (
	"sync"
	"time"
)

type Limiter struct {
	limit  int
	window time.Duration

	users map[string][]time.Time

	mu sync.Mutex
}

func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit:  limit,
		window: window,
		users:  make(map[string][]time.Time),
	}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	// getting the exisiting request log
	timestamps := l.users[key]

	// oldest timestamp that is still valid
	cutoff := now.Add(-l.window)

	// finding the first timestamp that is still inside the window
	firstValid := 0
	for firstValid < len(timestamps) &&
		timestamps[firstValid].Before(cutoff) {
		firstValid++
	}

	// keeping only the valid timestamps
	timestamps = timestamps[firstValid:]

	// checking the limit
	if len(timestamps) >= l.limit {
		l.users[key] = timestamps
		return false
	}

	// recording the current user
	timestamps = append(timestamps, now)
	l.users[key] = timestamps

	return true
}
