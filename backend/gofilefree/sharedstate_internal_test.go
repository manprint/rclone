package gofilefree

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSharedStateUpdate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub", "gofilefree")
	s := newSharedState(dir)

	// Nothing is saved unless asked for
	require.NoError(t, s.update(func(state *savedState) bool {
		state.ScriptURL = "not saved"
		return false
	}))
	require.NoError(t, s.update(func(state *savedState) bool {
		assert.Equal(t, "", state.ScriptURL)
		state.ScriptURL = "saved"
		return true
	}))

	// Another process sees what was saved
	other := newSharedState(dir)
	called := false
	require.NoError(t, other.update(func(state *savedState) bool {
		called = true
		assert.Equal(t, "saved", state.ScriptURL)
		return false
	}))
	assert.True(t, called)

	// Only the state is left behind
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, sharedStateFile, entries[0].Name())

	// A file which can't be understood is taken as empty
	require.NoError(t, os.WriteFile(filepath.Join(dir, sharedStateFile), []byte("{not json"), 0600))
	require.NoError(t, s.update(func(state *savedState) bool {
		assert.Equal(t, savedState{}, *state)
		return false
	}))
}

func TestSharedStateNil(t *testing.T) {
	var s *sharedState
	err := s.update(func(*savedState) bool {
		t.Error("shouldn't be called")
		return true
	})
	assert.Equal(t, errNoSharedState, err)
	assert.Equal(t, savedAccount{}, s.account("token"))
	s.setAccount("token", func(*savedAccount) { t.Error("shouldn't be called") })
}

func TestSharedStateAccount(t *testing.T) {
	dir := t.TempDir()
	s := newSharedState(dir)
	assert.Equal(t, savedAccount{}, s.account("secret1"))
	s.setAccount("secret1", func(account *savedAccount) { account.ID = "id" })
	s.setAccount("secret1", func(account *savedAccount) { account.RootFolder = "root" })
	s.setAccount("secret2", func(account *savedAccount) { account.ID = "other id" })

	other := newSharedState(dir)
	assert.Equal(t, savedAccount{ID: "id", RootFolder: "root"}, other.account("secret1"))
	assert.Equal(t, savedAccount{ID: "other id"}, other.account("secret2"))

	// The access tokens aren't saved
	data, err := os.ReadFile(filepath.Join(dir, sharedStateFile))
	require.NoError(t, err)
	assert.NotContains(t, string(data), "secret")
}

func TestSharedStateScript(t *testing.T) {
	s := newSharedState(t.TempDir())
	require.NoError(t, s.update(func(*savedState) bool {
		_, err := s.readScript()
		assert.Error(t, err)
		require.NoError(t, s.writeScript(nil), "removing a missing script isn't an error")
		require.NoError(t, s.writeScript([]byte("script")))
		src, err := s.readScript()
		require.NoError(t, err)
		assert.Equal(t, "script", string(src))
		require.NoError(t, s.writeScript(nil))
		_, err = s.readScript()
		assert.Error(t, err)
		return false
	}))
}

func TestSharedStateLock(t *testing.T) {
	dir := t.TempDir()
	s := newSharedState(dir)
	lock := filepath.Join(dir, sharedStateFile+".lock")

	// A lock left by a process which died is removed
	require.NoError(t, os.WriteFile(lock, nil, 0600))
	old := time.Now().Add(-2 * sharedLockStale)
	require.NoError(t, os.Chtimes(lock, old, old))
	start := time.Now()
	require.NoError(t, s.update(func(*savedState) bool { return true }))
	assert.Less(t, time.Since(start), sharedLockTimeout)

	// A lock held by another process is waited for
	unlock, err := s.lock()
	require.NoError(t, err)
	released := make(chan struct{})
	go func() {
		time.Sleep(10 * sharedLockPoll)
		close(released)
		unlock()
	}()
	require.NoError(t, newSharedState(dir).update(func(*savedState) bool {
		select {
		case <-released:
		default:
			t.Error("called while the lock was held")
		}
		return false
	}))
}

// Creating the lock file may fail for a moment after another process
// removed it, however long it was waited for
func TestSharedStateLockRetried(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gofilefree")
	unlock, err := newSharedState(dir).lock()
	require.NoError(t, err)
	defer unlock()
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() {
		time.Sleep(sharedLockErrorTimeout + 10*sharedLockPoll)
		// Without the directory the lock file can't be created
		away := dir + ".away"
		if !assert.NoError(t, os.Rename(dir, away)) {
			return
		}
		time.Sleep(10 * sharedLockPoll)
		assert.NoError(t, os.Mkdir(dir, 0700))
		assert.NoError(t, os.RemoveAll(away))
	})
	start := time.Now()
	unlock2, err := newSharedState(dir).lock()
	require.NoError(t, err)
	unlock2()
	assert.Greater(t, time.Since(start), sharedLockErrorTimeout)
}

// Replacing the state may fail for a moment, as it does on Windows
// while another program reads the file
func TestSharedStateReplaceRetried(t *testing.T) {
	dir := t.TempDir()
	s := newSharedState(dir)
	// A directory with something in it can't be replaced
	path := filepath.Join(dir, sharedStateFile)
	require.NoError(t, os.MkdirAll(filepath.Join(path, "sub"), 0700))
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() {
		time.Sleep(10 * sharedLockPoll)
		assert.NoError(t, os.RemoveAll(path))
	})
	require.NoError(t, s.update(func(state *savedState) bool {
		state.ScriptURL = "saved"
		return true
	}))
	called := false
	require.NoError(t, s.update(func(state *savedState) bool {
		called = true
		assert.Equal(t, "saved", state.ScriptURL)
		return false
	}), "the state should still be shared")
	assert.True(t, called)
}

// The updates of different processes don't get lost
func TestSharedStateConcurrent(t *testing.T) {
	dir := t.TempDir()
	const processes, updates = 4, 25
	var wg sync.WaitGroup
	for range processes {
		wg.Go(func() {
			s := newSharedState(dir)
			for range updates {
				assert.NoError(t, s.update(func(state *savedState) bool {
					if state.Throttles == nil {
						state.Throttles = make(map[string]throttleState)
					}
					counter := state.Throttles["counter"]
					counter.Strikes++
					state.Throttles["counter"] = counter
					return true
				}))
			}
		})
	}
	wg.Wait()
	require.NoError(t, newSharedState(dir).update(func(state *savedState) bool {
		assert.Equal(t, processes*updates, state.Throttles["counter"].Strikes)
		return false
	}))
}

// State which can't be shared is kept in memory without trying the files
// again for a while
func TestSharedStateDisabled(t *testing.T) {
	// A file where the directory should be
	dir := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(dir, nil, 0600))
	s := newSharedState(dir)
	err := s.update(func(*savedState) bool {
		t.Error("shouldn't be called")
		return true
	})
	require.Error(t, err)
	require.NoError(t, os.Remove(dir))
	assert.Equal(t, err, s.update(func(*savedState) bool {
		t.Error("shouldn't be called")
		return true
	}))
	_, statErr := os.Stat(dir)
	assert.True(t, os.IsNotExist(statErr), "the files shouldn't be tried again")

	// A throttle carries on without it
	clock := newFakeClock()
	th := newTestThrottle("test", clock)
	th.share(s)
	th.setMinInterval(time.Second)
	require.NoError(t, th.wait(t.Context()))
	require.NoError(t, th.wait(t.Context()))
	assert.Equal(t, time.Second, clock.Slept())

	// It is shared again once the files can be used
	s.failed = s.failed.Add(-sharedRetryAfter)
	require.NoError(t, s.update(func(*savedState) bool { return true }))
	assert.NoError(t, s.err)
	assert.FileExists(t, filepath.Join(dir, sharedStateFile))
}
