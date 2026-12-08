package gofilefree

import (
	"context"
	"sync"
	"time"

	"github.com/rclone/rclone/fs"
)

const (
	// throttlePause is how long calls stop after a rate limit error.
	//
	// Gofile refuses all calls for about a minute once the rate limit
	// is exceeded and retrying sooner doesn't help.
	throttlePause = 65 * time.Second
	// throttleMaxInterval is the most the interval between calls grows to
	// after rate limit errors, unless the configured minimum is bigger.
	throttleMaxInterval = 10 * time.Second
	// throttleDecay is the fraction of the extra interval kept after each
	// successful call.
	throttleDecay = 0.99
)

// throttle spaces out calls, adapting to rate limit errors.
//
// The rate limits Gofile applies aren't documented, so the interval
// between calls doubles on each rate limit error and decays slowly back
// to the configured minimum as calls succeed.
//
// It is safe for concurrent use.
type throttle struct {
	mu           sync.Mutex
	minInterval  time.Duration // configured minimum time between calls
	interval     time.Duration // current minimum time between calls
	next         time.Time     // earliest time the next call may start
	blockedUntil time.Time     // no calls may start before this
}

// apiThrottle is shared by all the remotes as Gofile rate limits by IP
// address and by account rather than by connection.
var apiThrottle = &throttle{}

// setMinInterval makes sure calls are spaced at least interval apart.
func (t *throttle) setMinInterval(interval time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.minInterval = max(t.minInterval, interval)
	t.interval = max(t.interval, t.minInterval)
}

// wait blocks until a call may start or ctx is cancelled.
func (t *throttle) wait(ctx context.Context) error {
	for {
		t.mu.Lock()
		now := time.Now()
		var sleep time.Duration
		switch {
		case now.Before(t.blockedUntil):
			sleep = t.blockedUntil.Sub(now)
		case now.Before(t.next):
			sleep = t.next.Sub(now)
		default:
			t.next = now.Add(t.interval)
			t.mu.Unlock()
			return nil
		}
		t.mu.Unlock()
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// done records the outcome of a call started after wait.
func (t *throttle) done(rateLimited bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !rateLimited {
		extra := t.interval - t.minInterval
		t.interval = t.minInterval + time.Duration(float64(extra)*throttleDecay)
		return
	}
	now := time.Now()
	if now.Before(t.blockedUntil) {
		// Already paused by another call which hit the limit
		return
	}
	t.blockedUntil = now.Add(throttlePause)
	t.interval = max(min(max(2*t.interval, time.Second), throttleMaxInterval), t.minInterval)
	fs.Logf(nil, "gofilefree: rate limited by Gofile, pausing API calls for %v then making them at most every %v", throttlePause, t.interval)
}
