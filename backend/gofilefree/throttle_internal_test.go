package gofilefree

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/rclone/rclone/fs/fserrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeClock is a clock which only moves when something sleeps
type fakeClock struct {
	mu    sync.Mutex
	now   time.Time
	slept time.Duration
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	c.slept += d
	return nil
}

// Slept returns the time slept since it was last called
func (c *fakeClock) Slept() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	slept := c.slept
	c.slept = 0
	return slept
}

// newTestThrottle makes a throttle which uses clock instead of waiting
func newTestThrottle(name string, clock *fakeClock) *throttle {
	return &throttle{name: name, now: clock.Now, sleep: clock.Sleep}
}

func TestThrottleInterval(t *testing.T) {
	ctx := context.Background()
	th := &throttle{}
	th.setMinInterval(50 * time.Millisecond)
	th.setMinInterval(10 * time.Millisecond) // smaller value is ignored
	assert.Equal(t, 50*time.Millisecond, th.minInterval)
	assert.Equal(t, 50*time.Millisecond, th.state.Interval)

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

	// Can be cancelled
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	require.NoError(t, th.wait(ctx))
	assert.ErrorIs(t, th.wait(cancelled), context.Canceled)
}

func TestThrottleRateLimited(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	th := newTestThrottle("test", clock)
	th.setMinInterval(time.Second)
	require.NoError(t, th.wait(ctx))
	clock.Slept()

	// A rate limit error pauses the calls and doubles the interval
	th.rateLimited(0)
	assert.Equal(t, 2*time.Second, th.state.Interval)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, throttlePause, clock.Slept())

	// Further errors while paused, from calls made together, don't escalate
	th.rateLimited(0)
	th.rateLimited(0)
	th.rateLimited(0)
	assert.Equal(t, 2, th.state.Strikes)
	assert.Equal(t, 4*time.Second, th.state.Interval)

	// The pause doubles until Gofile accepts a call
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, 2*throttlePause, clock.Slept())
	th.rateLimited(0)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, 4*throttlePause, clock.Slept())

	// then the calls fail rather than wait
	th.rateLimited(0)
	err := th.wait(ctx)
	assert.ErrorIs(t, err, errThrottled)
	assert.True(t, fserrors.IsFatalError(err))
	assert.Zero(t, clock.Slept())

	// until the pause is over
	clock.Advance(8 * throttlePause)
	require.NoError(t, th.wait(ctx))
	th.rateLimited(0)
	assert.Equal(t, throttleMaxInterval, th.state.Interval)
	assert.ErrorIs(t, th.wait(ctx), errThrottled)
	clock.Advance(throttleMaxPause - time.Second)
	assert.ErrorIs(t, th.wait(ctx), errThrottled)
	clock.Advance(time.Second)
	require.NoError(t, th.wait(ctx))

	// A call accepted before the pause is over says nothing
	th.rateLimited(0)
	th.succeeded()
	assert.Equal(t, 6, th.state.Strikes)

	// One accepted after it starts the pauses from the beginning
	clock.Advance(throttleMaxPause)
	require.NoError(t, th.wait(ctx))
	th.succeeded()
	assert.Zero(t, th.state.Strikes)
	th.rateLimited(0)
	clock.Slept()
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, throttlePause, clock.Slept())

	// Successful calls decay the interval back to the minimum
	for range 5000 {
		th.succeeded()
	}
	assert.InDelta(t, time.Second, th.state.Interval, float64(time.Millisecond))
	assert.GreaterOrEqual(t, th.state.Interval, time.Second)

	// The wait for the pause can be cancelled
	th.rateLimited(0)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assert.ErrorIs(t, th.wait(cancelled), context.Canceled)
}

func TestThrottleRetryAfter(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	th := newTestThrottle("test", clock)

	// Gofile asking for a longer pause gets it
	th.rateLimited(3 * time.Minute)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, 3*time.Minute, clock.Slept())
	th.succeeded()

	// but not a shorter one
	th.rateLimited(time.Second)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, throttlePause, clock.Slept())
	th.succeeded()

	// A pause too long to wait for fails the calls, for an hour at most
	th.rateLimited(24 * time.Hour)
	assert.ErrorIs(t, th.wait(ctx), errThrottled)
	clock.Advance(throttleMaxBlock)
	require.NoError(t, th.wait(ctx))
	assert.Zero(t, clock.Slept())
}

func TestThrottleNoAnswer(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	th := newTestThrottle("test", clock)
	th.netPause = throttleNetPause
	th.setMinInterval(time.Second)
	require.NoError(t, th.wait(ctx))

	// One call Gofile didn't answer changes nothing
	th.failed()
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, time.Second, clock.Slept())

	// Two in a row pause the calls, once however many calls failed together
	th.failed()
	th.failed()
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, throttleNetPause, clock.Slept())
	assert.Equal(t, time.Second, th.state.Interval, "the interval shouldn't change")

	// until Gofile answers
	th.succeeded()
	th.failed()
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, time.Second, clock.Slept())

	// Throttles without a pause ignore it
	th = newTestThrottle("test", clock)
	th.failed()
	th.failed()
	require.NoError(t, th.wait(ctx))
	assert.Zero(t, clock.Slept())
}

func TestThrottleIdleReset(t *testing.T) {
	ctx := context.Background()
	clock := newFakeClock()
	th := newTestThrottle("test", clock)
	th.setMinInterval(time.Second)
	th.rateLimited(0)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, 2*time.Second, th.state.Interval)
	assert.Equal(t, 1, th.state.Strikes)

	// What was learnt is kept while calls are made
	clock.Advance(throttleIdleReset)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, 2*time.Second, th.state.Interval)

	// and forgotten after a long time without any
	clock.Advance(throttleIdleReset + 3*time.Second)
	require.NoError(t, th.wait(ctx))
	assert.Equal(t, time.Second, th.state.Interval)
	assert.Zero(t, th.state.Strikes)
}

func TestThrottleMinIntervalAboveMax(t *testing.T) {
	th := &throttle{}
	th.setMinInterval(2 * throttleMaxInterval)
	th.rateLimited(0)
	assert.Equal(t, 2*throttleMaxInterval, th.state.Interval, "should never go below the minimum")
	th.succeeded()
	assert.Equal(t, 2*throttleMaxInterval, th.state.Interval)
}

func TestThrottleZeroInterval(t *testing.T) {
	th := &throttle{}
	th.rateLimited(0)
	assert.Equal(t, time.Second, th.state.Interval, "should escalate from a zero interval")
}

// Throttles of different processes respect the same limits
func TestThrottleShared(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	clock := newFakeClock()
	newProcess := func(name string) *throttle {
		th := newTestThrottle(name, clock)
		th.share(newSharedState(dir))
		th.setMinInterval(time.Second)
		return th
	}
	th1, th2 := newProcess("test"), newProcess("test")

	// Calls are spaced out whichever process makes them
	require.NoError(t, th1.wait(ctx))
	assert.Zero(t, clock.Slept())
	require.NoError(t, th2.wait(ctx))
	assert.Equal(t, time.Second, clock.Slept())
	require.NoError(t, th1.wait(ctx))
	assert.Equal(t, time.Second, clock.Slept())

	// but not those of another kind
	other := newProcess("other")
	require.NoError(t, other.wait(ctx))
	assert.Zero(t, clock.Slept())

	// A rate limit error pauses every process
	th1.rateLimited(0)
	require.NoError(t, th2.wait(ctx))
	assert.Equal(t, throttlePause, clock.Slept())
	assert.Equal(t, 2*time.Second, th2.state.Interval)
	require.NoError(t, other.wait(ctx))
	assert.Zero(t, clock.Slept())

	// including the ones started later
	th2.rateLimited(0)
	th3 := newProcess("test")
	assert.Equal(t, 2, th3.state.Strikes)
	require.NoError(t, th3.wait(ctx))
	assert.Equal(t, 2*throttlePause, clock.Slept())

	// and the errors add up whichever process gets them
	th3.rateLimited(0)
	require.NoError(t, th1.wait(ctx))
	clock.Slept()
	th1.rateLimited(0)
	for _, th := range []*throttle{th1, th2, th3, newProcess("test")} {
		assert.ErrorIs(t, th.wait(ctx), errThrottled)
	}
	assert.Zero(t, clock.Slept())

	// A call accepted from one process is good news for all of them
	clock.Advance(throttleMaxPause)
	require.NoError(t, th2.wait(ctx))
	th2.succeeded()
	th1.rateLimited(0)
	assert.Equal(t, 1, th1.state.Strikes)

	// A process with a bigger minimum interval keeps to it for its calls
	clock.Advance(throttleMaxPause)
	slow := newTestThrottle("test", clock)
	slow.share(newSharedState(dir))
	slow.setMinInterval(2 * throttleMaxInterval)
	require.NoError(t, slow.wait(ctx))
	clock.Slept()
	require.NoError(t, slow.wait(ctx))
	assert.Equal(t, 2*throttleMaxInterval, clock.Slept())
}
