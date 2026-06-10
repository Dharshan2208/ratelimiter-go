package fixedwindow

import "time"

func (l *Limiter) cleanup() {
	ticker := time.NewTicker(time.Minute)

	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()
		now := time.Now()

		for key, window := range l.users {
			if now.Sub(window.LastSeenAt) > l.ttl {
				delete(l.users, key)
			}
		}

		// defer l.mu.Unlock()
		l.mu.Unlock()
	}
}
