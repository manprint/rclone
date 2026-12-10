package gofilefree

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/fserrors"
)

const (
	// throttlePause is how long calls stop after a rate limit error.
	//
	// Gofile refuses all calls for about a minute once the rate limit
	// is exceeded and retrying sooner doesn't help.
	throttlePause = 65 * time.Second
	// throttleMaxPause is the most the pause grows to as it doubles on
	// each rate limit error which isn't followed by an accepted call.
	throttleMaxPause = 10 * time.Minute
	// throttleMaxStrikes is the number of rate limit errors in a row
	// after which calls fail during the pause instead of waiting for it,
	// as Gofile may ban the IP address of a client which carries on.
	throttleMaxStrikes = 4
	// throttleMaxBlock is the longest calls are ever stopped for,
	// whatever Gofile asks for.
	throttleMaxBlock = time.Hour
	// throttleNetPause is how long API calls stop for when Gofile
	// didn't answer the last two, which is what a ban of the IP address
	// looks like.
	throttleNetPause = 30 * time.Second
	// throttleMaxInterval is the most the interval between calls grows to
	// after rate limit errors, unless the configured minimum is bigger.
	throttleMaxInterval = 10 * time.Second
	// throttleDecay is the fraction of the extra interval kept after each
	// successful call.
	throttleDecay = 0.99
	// throttleIdleReset is the time without calls after which the
	// interval and the pause start again from their minimum.
	throttleIdleReset = 10 * time.Minute
)

// errThrottled is returned for a call which wasn't made as Gofile
// keeps rate limiting them.
var errThrottled = errors.New("gofile keeps rate limiting")

// throttleState is the part of a throttle shared with other processes.
type throttleState struct {
	Next         time.Time     `json:"next"`         // earliest time the next call may start
	BlockedUntil time.Time     `json:"blockedUntil"` // end of the pause after a rate limit error
	Interval     time.Duration `json:"interval"`     // current minimum time between calls
	Strikes      int           `json:"strikes"`      // rate limit errors since Gofile last accepted a call
}

// throttle spaces out calls, adapting to rate limit errors.
//
// The rate limits Gofile applies aren't documented, so the interval
// between calls doubles on each rate limit error and decays slowly back
// to the configured minimum as calls succeed. Calls pause after each
// rate limit error, for twice as long each time until one is accepted.
//
// It is safe for concurrent use.
type throttle struct {
	name     string                                           // what is throttled, for the log
	netPause time.Duration                                    // pause when Gofile doesn't answer, 0 for none
	now      func() time.Time                                 // time.Now if nil
	sleep    func(ctx context.Context, d time.Duration) error // waits for d if nil

	mu          sync.Mutex
	minInterval time.Duration // configured minimum time between calls
	state       throttleState
	netFailures int          // calls in a row Gofile didn't answer
	shared      *sharedState // where state is shared with other processes
}

// The throttles are shared by all the remotes as Gofile rate limits each
// kind of call by IP address and by account rather than by connection.
var (
	apiThrottle      = &throttle{name: "API calls", netPause: throttleNetPause}
	downloadThrottle = &throttle{name: "downloads"}
	uploadThrottle   = &throttle{name: "uploads"}
)

// share makes t keep its state in shared.
func (t *throttle) share(shared *sharedState) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.shared = shared
}

// update calls fn to read or change the state with the mutex held,
// bringing in the state shared by the other processes first and
// sharing any change afterwards.
func (t *throttle) update(fn func(now time.Time)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if t.now != nil {
		now = t.now()
	}
	call := func() {
		t.settle(now)
		fn(now)
	}
	err := t.shared.update(func(saved *savedState) bool {
		other, found := saved.Throttles[t.name]
		if found {
			s := &t.state
			if other.Next.After(s.Next) {
				s.Next = other.Next
			}
			if other.BlockedUntil.After(s.BlockedUntil) {
				s.BlockedUntil = other.BlockedUntil
			}
			s.Interval, s.Strikes = other.Interval, other.Strikes
		}
		call()
		if found && t.state.equal(other) {
			return false
		}
		if saved.Throttles == nil {
			saved.Throttles = make(map[string]throttleState)
		}
		saved.Throttles[t.name] = t.state
		return true
	})
	if err != nil {
		call()
	}
}

// equal reports whether s and other are the same state.
func (s throttleState) equal(other throttleState) bool {
	return s.Next.Equal(other.Next) && s.BlockedUntil.Equal(other.BlockedUntil) && s.Interval == other.Interval && s.Strikes == other.Strikes
}

// settle makes the state sane for now, as it may have been saved by
// another process or a long time ago.
//
// Call with the mutex held.
func (t *throttle) settle(now time.Time) {
	s := &t.state
	s.Interval = max(min(s.Interval, max(throttleMaxInterval, t.minInterval)), t.minInterval)
	s.Strikes = max(s.Strikes, 0)
	// Don't wait for ever if the clock was put back since the state was saved
	if limit := now.Add(max(s.Interval, t.netPause)); s.Next.After(limit) {
		s.Next = limit.Round(0)
	}
	if limit := now.Add(throttleMaxBlock); s.BlockedUntil.After(limit) {
		s.BlockedUntil = limit.Round(0)
	}
	if now.Sub(s.Next) > throttleIdleReset && now.Sub(s.BlockedUntil) > throttleIdleReset {
		s.Interval, s.Strikes = t.minInterval, 0
	}
}

// setMinInterval makes sure calls are spaced at least interval apart.
func (t *throttle) setMinInterval(interval time.Duration) {
	t.update(func(time.Time) {
		t.minInterval = max(t.minInterval, interval)
		t.state.Interval = max(t.state.Interval, t.minInterval)
	})
}

// wait blocks until a call may start or ctx is cancelled.
//
// It returns errThrottled as a fatal error instead of waiting if Gofile
// keeps rate limiting the calls.
func (t *throttle) wait(ctx context.Context) error {
	for {
		var (
			sleep time.Duration
			err   error
		)
		t.update(func(now time.Time) {
			s := &t.state
			switch {
			case now.Before(s.BlockedUntil):
				sleep = s.BlockedUntil.Sub(now)
				if s.Strikes >= throttleMaxStrikes || sleep > throttleMaxPause {
					err = fserrors.FatalError(fmt.Errorf("%w: not making %s until %s, as carrying on may get the IP address banned", errThrottled, t.name, s.BlockedUntil.Local().Format("15:04:05")))
				}
			case now.Before(s.Next):
				sleep = s.Next.Sub(now)
			case s.Interval > 0:
				s.Next = now.Round(0).Add(s.Interval)
			}
		})
		if err != nil {
			return err
		}
		if sleep <= 0 {
			return nil
		}
		if t.sleep != nil {
			err = t.sleep(ctx, sleep)
		} else {
			timer := time.NewTimer(sleep)
			select {
			case <-ctx.Done():
				timer.Stop()
				err = ctx.Err()
			case <-timer.C:
			}
		}
		if err != nil {
			return err
		}
	}
}

// succeeded records that Gofile accepted a call started after wait.
func (t *throttle) succeeded() {
	t.update(func(now time.Time) {
		s := &t.state
		t.netFailures = 0
		if !now.Before(s.BlockedUntil) {
			// A call started before the pause says nothing about the limit
			s.Strikes = 0
		}
		extra := s.Interval - t.minInterval
		s.Interval = t.minInterval + time.Duration(float64(extra)*throttleDecay)
	})
}

// failed records that Gofile didn't answer a call started after wait.
func (t *throttle) failed() {
	t.update(func(now time.Time) {
		s := &t.state
		t.netFailures++
		if t.netPause <= 0 || t.netFailures < 2 || s.Next.Sub(now) > t.netPause/2 {
			// Not pausing, or already pausing for another call
			return
		}
		s.Next = now.Round(0).Add(t.netPause)
		fs.Logf(nil, "gofilefree: no answer from Gofile, waiting %v before making more %s", t.netPause, t.name)
	})
}

// rateLimited records that Gofile refused a call started after wait
// because of the rate limit, asking to wait for retryAfter if not 0.
func (t *throttle) rateLimited(retryAfter time.Duration) {
	t.update(func(now time.Time) {
		s := &t.state
		t.netFailures = 0
		if s.Strikes > 0 && now.Before(s.BlockedUntil) {
			// Already pausing for another call which was refused
			return
		}
		s.Strikes++
		pause := throttleMaxPause
		if doublings := s.Strikes - 1; doublings < 8 {
			pause = min(throttlePause<<doublings, throttleMaxPause)
		}
		pause = min(max(pause, retryAfter), throttleMaxBlock)
		s.BlockedUntil = now.Round(0).Add(pause)
		s.Interval = max(min(max(2*s.Interval, time.Second), throttleMaxInterval), t.minInterval)
		if s.Strikes >= throttleMaxStrikes || pause > throttleMaxPause {
			fs.Errorf(nil, "gofilefree: Gofile rate limited %s %d times in a row, not making any for %v", t.name, s.Strikes, pause)
		} else {
			fs.Logf(nil, "gofilefree: Gofile rate limited %s, pausing them for %v then making them at most every %v", t.name, pause, s.Interval)
		}
	})
}
