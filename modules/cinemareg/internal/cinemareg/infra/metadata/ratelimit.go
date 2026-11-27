package metadata

import (
	"context"
	"sync"
	"time"
)

// rateLimiter is a simple sliding-window limiter shared by all provider requests (FR-26).
type rateLimiter struct {
	interval time.Duration
	mu       sync.Mutex
	last     time.Time
}

func newRateLimiter(perSecond int) *rateLimiter {
	if perSecond <= 0 {
		perSecond = 1
	}
	return &rateLimiter{
		interval: time.Second / time.Duration(perSecond),
	}
}

func (l *rateLimiter) wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	next := l.last.Add(l.interval)
	if next.After(now) {
		delay := next.Sub(now)
		l.last = next
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		return nil
	}
	l.last = now
	l.mu.Unlock()
	return nil
}
