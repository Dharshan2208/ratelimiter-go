package leakybucket

import (
	"sync"
	"time"
)

type Bucket struct {
	Water      float64
	LastLeakAt time.Time
	LastSeenAt time.Time
}

type Limiter struct {
	capacity float64
	leakRate float64

	users map[string]*Bucket

	mu sync.Mutex
}

func New(capacity int, leakRate float64) *Limiter {
	l := &Limiter{
		capacity: float64(capacity),
		leakRate: leakRate,
		users:    make(map[string]*Bucket),
	}

	return l
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	bucket, exists := l.users[key]

	if !exists {
		l.users[key] = &Bucket{
			Water:      1,
			LastLeakAt: now,
			LastSeenAt: now,
		}

		return true
	}

	elapsed := now.Sub(bucket.LastLeakAt).Seconds()

	// leaking water over time
	bucket.Water -= elapsed * l.leakRate

	// not allwing negative water

	if bucket.Water < 0 {
		bucket.Water = 0
	}

	bucket.LastLeakAt = now
	bucket.LastSeenAt = now

	// reject if adding this request would overflow
	if bucket.Water+1 > l.capacity {
		return false
	}

	bucket.Water++

	return true
}
