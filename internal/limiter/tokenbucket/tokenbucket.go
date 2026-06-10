package tokenbucket

import (
	"sync"
	"time"
)

type Bucket struct {
	Tokens     float64
	LastRefill time.Time
	LastSeenAt time.Time
}

type Limiter struct {
	capacity   float64
	refillRate float64 // tokens per second

	users map[string]*Bucket

	mu sync.Mutex
}

func New(capacity int, refillRate float64) *Limiter {
	return &Limiter{
		capacity:   float64(capacity),
		refillRate: refillRate,
		users:      make(map[string]*Bucket),
	}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	bucket, exists := l.users[key]

	if !exists {
		l.users[key] = &Bucket{
			Tokens:     l.capacity - 1,
			LastRefill: now,
			LastSeenAt: now,
		}

		return true
	}

	// refile based on elapsed time
	elapsed := now.Sub(bucket.LastRefill).Seconds()
	refilled := elapsed * l.refillRate

	bucket.Tokens += refilled

	if bucket.Tokens > l.capacity {
		bucket.Tokens = l.capacity
	}

	bucket.LastRefill = now
	bucket.LastSeenAt = now

	if bucket.Tokens < 1 {
		return false
	}

	bucket.Tokens--

	return true
}
