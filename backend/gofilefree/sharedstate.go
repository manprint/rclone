package gofilefree

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
)

const (
	// sharedStateDir is the directory in the rclone cache directory
	// holding the files below.
	sharedStateDir = "gofilefree"
	// sharedStateFile holds a savedState.
	sharedStateFile = "state.json"
	// sharedScriptFile holds the website token script.
	sharedScriptFile = "wt.obf.js"
	// sharedLockStale is the age after which a lock file is taken to
	// have been left by a process which died.
	sharedLockStale = 2 * time.Second
	// sharedLockTimeout is how long to wait for another process to
	// release the lock file.
	sharedLockTimeout = 5 * time.Second
	// sharedLockErrorTimeout is how long to retry creating the lock
	// file, when it fails for a reason other than another process
	// holding it, and replacing a file.
	sharedLockErrorTimeout = 200 * time.Millisecond
	// sharedLockPoll is how often the lock file is tried.
	sharedLockPoll = 5 * time.Millisecond
	// sharedRetryAfter is how long the files aren't used for after they
	// couldn't be.
	sharedRetryAfter = 5 * time.Minute
)

// errNoSharedState is returned when there is no file to share state in.
var errNoSharedState = errors.New("no shared state")

// savedState is the state shared by the rclone processes using Gofile.
type savedState struct {
	// Throttles is indexed by the name of the throttle
	Throttles map[string]throttleState `json:"throttles,omitempty"`
	// Accounts is indexed by a hash of the access token
	Accounts map[string]savedAccount `json:"accounts,omitempty"`
	// TokenRefused is when Gofile last refused a website token
	TokenRefused      time.Time `json:"tokenRefused"`
	TokenRefusedError string    `json:"tokenRefusedError,omitempty"`
	// ScriptFetched is when the script in sharedScriptFile was fetched from ScriptURL
	ScriptFetched time.Time `json:"scriptFetched"`
	ScriptURL     string    `json:"scriptURL,omitempty"`
}

// savedAccount is what is known about the account of an access token.
type savedAccount struct {
	ID         string `json:"id,omitempty"`
	RootFolder string `json:"rootFolder,omitempty"`
}

// sharedState keeps a savedState in a file so every rclone process
// respects the same rate limits, which Gofile applies by IP address and
// by account rather than by process.
//
// The file is protected from concurrent use by a lock file. If it
// can't be used the state is only kept in memory until it can.
//
// A nil sharedState shares nothing. It is safe for concurrent use.
type sharedState struct {
	dir    string
	mu     sync.Mutex
	err    error     // set if the files can't be used
	failed time.Time // when err was set, they are tried again after sharedRetryAfter
}

// newSharedState makes a sharedState keeping its files in dir.
func newSharedState(dir string) *sharedState {
	return &sharedState{dir: dir}
}

var (
	sharedOnce sync.Once
	// shared is used by all the remotes. It is nil until the first
	// remote is made.
	shared *sharedState
)

// initShared makes the throttles and the signer share their state with
// the other rclone processes.
func initShared() {
	sharedOnce.Do(func() {
		shared = newSharedState(filepath.Join(config.GetCacheDir(), sharedStateDir))
		for _, t := range []*throttle{apiThrottle, downloadThrottle, uploadThrottle} {
			t.share(shared)
		}
		signer.share(shared)
	})
}

// accountKey returns the index in savedState.Accounts for accessToken,
// which doesn't give the token away.
func accountKey(accessToken string) string {
	sum := sha256.Sum256([]byte(accessToken))
	return hex.EncodeToString(sum[:8])
}

// account returns what is saved about the account of accessToken.
func (s *sharedState) account(accessToken string) (account savedAccount) {
	_ = s.update(func(state *savedState) bool {
		account = state.Accounts[accountKey(accessToken)]
		return false
	})
	return account
}

// setAccount calls fn to change what is saved about the account of accessToken.
func (s *sharedState) setAccount(accessToken string, fn func(account *savedAccount)) {
	_ = s.update(func(state *savedState) bool {
		key := accountKey(accessToken)
		account := state.Accounts[key]
		fn(&account)
		if state.Accounts == nil {
			state.Accounts = make(map[string]savedAccount)
		}
		state.Accounts[key] = account
		return true
	})
}

// update calls fn with the saved state while holding the lock file,
// then saves the state if fn returns true.
//
// It returns an error without calling fn if the state can't be used.
func (s *sharedState) update(fn func(state *savedState) (save bool)) error {
	if s == nil {
		return errNoSharedState
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil && time.Since(s.failed) < sharedRetryAfter {
		return s.err
	}
	unlock, err := s.lock()
	if err != nil {
		s.disable(err)
		return err
	}
	defer unlock()
	state := s.read()
	if fn(state) {
		if err := s.write(state); err != nil {
			// fn was called so this isn't an error for the caller
			s.disable(err)
			return nil
		}
		s.err = nil
	}
	return nil
}

// disable stops the files being used for sharedRetryAfter after err.
//
// Call with the mutex held.
func (s *sharedState) disable(err error) {
	first := s.err == nil
	s.err, s.failed = err, time.Now()
	if !first {
		return
	}
	fs.Logf(nil, "gofilefree: not sharing rate limits with other rclone processes: %v", err)
}

// lock creates the lock file, waiting for another process to remove it
// if needed. Call unlock to remove it.
func (s *sharedState) lock() (unlock func(), err error) {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(s.dir, sharedStateFile+".lock")
	start := time.Now()
	var failing time.Time // when creating the lock file started failing
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			// Windows may refuse to create a file which is being removed
			if failing.IsZero() {
				failing = time.Now()
			} else if time.Since(failing) > sharedLockErrorTimeout {
				return nil, err
			}
		} else {
			failing = time.Time{}
			if info, statErr := os.Stat(path); statErr == nil {
				if age := time.Since(info.ModTime()); age > sharedLockStale || age < -sharedLockStale {
					_ = os.Remove(path)
					continue
				}
			}
		}
		if time.Since(start) > sharedLockTimeout {
			return nil, fmt.Errorf("timed out waiting for %s", path)
		}
		time.Sleep(sharedLockPoll)
	}
}

// read returns the saved state, which is empty if there is none or it
// can't be understood.
//
// Call with the lock file held.
func (s *sharedState) read() *savedState {
	state := new(savedState)
	data, err := os.ReadFile(filepath.Join(s.dir, sharedStateFile))
	if err != nil {
		return state
	}
	if err := json.Unmarshal(data, state); err != nil {
		fs.Debugf(nil, "gofilefree: ignoring shared state: %v", err)
		return new(savedState)
	}
	return state
}

// write saves state.
//
// Call with the lock file held.
func (s *sharedState) write(state *savedState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return s.replace(sharedStateFile, data)
}

// replace writes data to the file name, which is never seen partly
// written.
//
// Call with the lock file held.
func (s *sharedState) replace(name string, data []byte) (err error) {
	path := filepath.Join(s.dir, name)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	// Windows refuses to replace a file while another program, such as
	// a virus scanner, has it open
	for start := time.Now(); ; time.Sleep(sharedLockPoll) {
		err = os.Rename(tmp, path)
		if err == nil || time.Since(start) > sharedLockErrorTimeout {
			return err
		}
	}
}

// readScript returns the saved website token script.
//
// Call with the lock file held.
func (s *sharedState) readScript() ([]byte, error) {
	return os.ReadFile(filepath.Join(s.dir, sharedScriptFile))
}

// writeScript saves the website token script, or removes it if src is nil.
//
// Call with the lock file held.
func (s *sharedState) writeScript(src []byte) error {
	if src == nil {
		err := os.Remove(filepath.Join(s.dir, sharedScriptFile))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return s.replace(sharedScriptFile, src)
}
