package gofilefree

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThrottleInterval(t *testing.T) {
	ctx := context.Background()
	th := &throttle{}
	th.setMinInterval(50 * time.Millisecond)
	th.setMinInterval(10 * time.Millisecond) // smaller value is ignored
	assert.Equal(t, 50*time.Millisecond, th.minInterval)
	assert.Equal(t, 50*time.Millisecond, th.interval)

	const calls = 5
	var (
		mu     sync.Mutex
		starts []time.Time
		wg     sync.WaitGroup
	)
	for range calls {
		wg.Go(func() {
			require.NoError(t, th.wait(ctx))
			mu.Lock()
			starts = append(starts, time.Now())
			mu.Unlock()
		})
	}
	wg.Wait()
	require.Len(t, starts, calls)
	first, last := starts[0], starts[0]
	for _, start := range starts {
		if start.Before(first) {
			first = start
		}
		if start.After(last) {
			last = start
		}
	}
	assert.GreaterOrEqual(t, last.Sub(first), (calls-1)*50*time.Millisecond)
}

func TestThrottleRateLimited(t *testing.T) {
	th := &throttle{}
	th.setMinInterval(time.Second)

	// A rate limit error pauses the calls and doubles the interval
	before := time.Now()
	th.done(true)
	assert.WithinDuration(t, before.Add(throttlePause), th.blockedUntil, time.Second)
	assert.Equal(t, 2*time.Second, th.interval)

	// Further errors while paused don't escalate
	th.done(true)
	assert.Equal(t, 2*time.Second, th.interval)

	// An error after the pause escalates again, up to the maximum
	for range 10 {
		th.blockedUntil = time.Time{}
		th.done(true)
	}
	assert.Equal(t, throttleMaxInterval, th.interval)

	// Successful calls decay the interval back to the minimum
	for range 5000 {
		th.done(false)
	}
	assert.InDelta(t, time.Second, th.interval, float64(time.Millisecond))
	assert.GreaterOrEqual(t, th.interval, time.Second)

	// Waits for the pause and can be cancelled
	th.blockedUntil = time.Now().Add(time.Hour)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, th.wait(ctx), context.DeadlineExceeded)
}

func TestThrottleMinIntervalAboveMax(t *testing.T) {
	th := &throttle{}
	th.setMinInterval(2 * throttleMaxInterval)
	th.done(true)
	assert.Equal(t, 2*throttleMaxInterval, th.interval, "should never go below the minimum")
	th.done(false)
	assert.Equal(t, 2*throttleMaxInterval, th.interval)
}

func TestThrottleZeroInterval(t *testing.T) {
	th := &throttle{}
	th.done(true)
	assert.Equal(t, time.Second, th.interval, "should escalate from a zero interval")
}
