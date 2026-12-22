package gofilefree

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/dop251/goja"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/fserrors"
)

const (
	// wtScriptURL is the script the Gofile web client uses to sign
	// content listings.
	wtScriptURL = "https://gofile.io/js/wt.obf.js"
	// wtFunction is the global function wtScriptURL defines.
	wtFunction = "generateWT"
	// wtLanguage is hashed into the token and must be sent as the X-BL header.
	wtLanguage = "en-US"
	// wtRefreshAfter is how long a fetched script is used before it is
	// fetched again.
	//
	// Gofile rotates the secret baked into the script and retired secrets
	// get the client IP banned. The web client stops signing 6 hours after
	// the page was loaded and Gofile keeps accepting the previous secret for
	// longer than that, so refreshing well within that time is safe.
	wtRefreshAfter = time.Hour
	// wtMaxScriptAge is the age after which a script is never used again,
	// even if fetching a new one fails.
	wtMaxScriptAge = 6 * time.Hour
	// wtRetryFetchAfter limits how often a failed script fetch is retried
	// while the previous script is still usable.
	wtRetryFetchAfter = 5 * time.Minute
	// wtRetryFetchNoScript limits how often a failed script fetch is
	// retried when there is no usable script.
	wtRetryFetchNoScript = 10 * time.Second
	// wtRunTimeout limits how long the script may run.
	wtRunTimeout = 10 * time.Second
	// wtMaxScriptSize limits the size of the downloaded script.
	wtMaxScriptSize = 4 << 20
	// wtRefusedPause is how long no tokens are issued for after Gofile
	// refused one.
	wtRefusedPause = 10 * time.Minute
)

// errTokenRefused is returned instead of a token after Gofile refused one.
var errTokenRefused = errors.New("gofile refused the website token")

// websiteTokenSigner generates the X-Website-Token header which Gofile
// requires on content listings made by accounts without Premium.
//
// The token is computed by an obfuscated script served by Gofile whose
// secret is rotated, so the script is downloaded and run in a JavaScript
// sandbox rather than reimplemented.
//
// It is safe for concurrent use.
type websiteTokenSigner struct {
	scriptURL string
	now       func() time.Time

	mu         sync.Mutex
	vm         *goja.Runtime
	navigator  *goja.Object
	generate   goja.Callable
	fetched    time.Time    // when the script in use was fetched
	lastFetch  time.Time    // when a fetch was last attempted
	fetchErr   error        // error from the last fetch attempt
	rejected   error        // set for wtRefusedPause after Gofile rejected a token
	rejectedAt time.Time    // when rejected was set
	shared     *sharedState // where the script and refusals are shared with other processes
}

// newWebsiteTokenSigner makes a signer which loads its script from scriptURL.
func newWebsiteTokenSigner(scriptURL string) *websiteTokenSigner {
	return &websiteTokenSigner{
		scriptURL: scriptURL,
		now:       time.Now,
	}
}

// signer is shared by all the remotes so the script is only fetched once
// and a rejected token stops every remote from sending more.
var signer = newWebsiteTokenSigner(wtScriptURL)

// share makes s share its script and refused tokens through shared.
func (s *websiteTokenSigner) share(shared *sharedState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shared = shared
}

// token returns the website token for accountToken when requests are sent
// with userAgent and the X-BL header set to wtLanguage.
//
// client is used to fetch the script when needed. A failure to fetch it
// which may be temporary is returned as a retriable error.
func (s *websiteTokenSigner) token(ctx context.Context, client *http.Client, userAgent, accountToken string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.rejected != nil {
		if elapsed(now, s.rejectedAt) < wtRefusedPause {
			return "", s.rejected
		}
		// The script may be what Gofile didn't accept so fetch it again
		s.rejected, s.generate, s.fetchErr = nil, nil, nil
	}
	if err := s.refusedElsewhere(now); err != nil {
		// The script may be what Gofile no longer accepts
		s.generate = nil
		return "", err
	}
	age := elapsed(now, s.fetched)
	usable := s.generate != nil && age <= wtMaxScriptAge
	if !usable {
		s.generate = nil
	}
	if !usable || age > wtRefreshAfter {
		retryAfter := wtRetryFetchAfter
		if !usable {
			retryAfter = wtRetryFetchNoScript
		}
		if s.fetchErr == nil || now.Sub(s.lastFetch) >= retryAfter {
			err := s.load(ctx, client)
			if err != nil && ctx.Err() != nil {
				// Not a failed fetch, so the next caller tries again
				return "", err
			}
			s.lastFetch = now
			s.fetchErr = err
			if s.fetchErr != nil && usable {
				fs.Logf(nil, "gofilefree: failed to refresh website token script, using the one fetched %v ago: %v", age.Truncate(time.Second), s.fetchErr)
			}
		}
		if s.generate == nil {
			return "", fmt.Errorf("failed to load website token script: %w", s.fetchErr)
		}
	}
	return s.run(userAgent, accountToken)
}

// elapsed returns the time from then to now.
//
// The monotonic clock doesn't count the time the system was suspended on
// some systems, so the wall clock is used too, as the Gofile web client
// does, to make sure an old script is never taken for a recent one.
func elapsed(now, then time.Time) time.Duration {
	return max(now.Sub(then), now.Round(0).Sub(then.Round(0)))
}

// reject stops the signer issuing any more tokens for wtRefusedPause.
//
// It is called when Gofile refuses a token: sending more requests with
// tokens it doesn't accept risks getting the IP banned. The other
// rclone processes are told, so they don't issue tokens either.
func (s *websiteTokenSigner) reject(err error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rejected == nil {
		s.rejected = fserrors.NoRetryError(fmt.Errorf("%w so no listings will be attempted for %v (this happens if the token algorithm changed or if gofile blocks this IP address): %w", errTokenRefused, wtRefusedPause, err))
		now := s.now()
		s.rejectedAt = now
		_ = s.shared.update(func(saved *savedState) bool {
			saved.TokenRefused, saved.TokenRefusedError = now, err.Error()
			// The script may be what Gofile no longer accepts
			saved.ScriptFetched = time.Time{}
			_ = s.shared.writeScript(nil)
			return true
		})
	}
	return s.rejected
}

// refusedElsewhere returns errTokenRefused if Gofile refused a token of
// another rclone process less than wtRefusedPause before now.
//
// Call with the mutex held.
func (s *websiteTokenSigner) refusedElsewhere(now time.Time) (err error) {
	_ = s.shared.update(func(saved *savedState) bool {
		if age := elapsed(now, saved.TokenRefused); age >= 0 && age < wtRefusedPause {
			err = fserrors.NoRetryError(fmt.Errorf("%w %v ago so no listings will be attempted for %v: %s", errTokenRefused, age.Round(time.Second), (wtRefusedPause - age).Round(time.Second), saved.TokenRefusedError))
		}
		return false
	})
	return err
}

// load makes the script ready to run, fetching it unless another rclone
// process did less than wtRefreshAfter ago.
//
// Call with the mutex held.
func (s *websiteTokenSigner) load(ctx context.Context, client *http.Client) (err error) {
	now := s.now()
	var src []byte
	fetched := now
	_ = s.shared.update(func(saved *savedState) bool {
		if age := elapsed(now, saved.ScriptFetched); saved.ScriptURL == s.scriptURL && age >= 0 && age <= wtRefreshAfter {
			if data, readErr := s.shared.readScript(); readErr == nil {
				src, fetched = data, saved.ScriptFetched
			}
		}
		return false
	})
	if src != nil && s.compile(src) == nil {
		s.fetched = fetched
		fs.Debugf(nil, "gofilefree: using the website token script fetched %v ago", elapsed(now, fetched).Round(time.Second))
		return nil
	}
	src, err = s.fetch(ctx, client)
	if err != nil {
		return err
	}
	if err = s.compile(src); err != nil {
		return err
	}
	s.fetched = now
	_ = s.shared.update(func(saved *savedState) bool {
		if s.shared.writeScript(src) != nil {
			return false
		}
		saved.ScriptFetched, saved.ScriptURL = now, s.scriptURL
		return true
	})
	fs.Debugf(nil, "gofilefree: loaded website token script from %s", s.scriptURL)
	return nil
}

// fetch returns the script read from scriptURL.
func (s *websiteTokenSigner) fetch(ctx context.Context, client *http.Client) (src []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.scriptURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fserrors.RetryError(err)
	}
	defer fs.CheckClose(resp.Body, &err)
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("fetching %s: HTTP status %s", s.scriptURL, resp.Status)
		if fserrors.ShouldRetryHTTP(resp, retryErrorCodes) {
			err = fserrors.RetryError(err)
		}
		return nil, err
	}
	src, err = io.ReadAll(io.LimitReader(resp.Body, wtMaxScriptSize+1))
	if err != nil {
		return nil, fserrors.RetryError(fmt.Errorf("reading %s: %w", s.scriptURL, err))
	}
	if len(src) > wtMaxScriptSize {
		return nil, fmt.Errorf("%s is bigger than %d bytes", s.scriptURL, wtMaxScriptSize)
	}
	return src, nil
}

// compile makes the script src ready to run.
//
// Call with the mutex held.
func (s *websiteTokenSigner) compile(src []byte) error {
	vm := goja.New()
	navigator := vm.NewObject()
	for _, name := range []string{"window", "self"} {
		if err := vm.Set(name, vm.GlobalObject()); err != nil {
			return err
		}
	}
	if err := vm.Set("navigator", navigator); err != nil {
		return err
	}
	err := withTimeout(vm, func() error {
		_, err := vm.RunScript(s.scriptURL, string(src))
		return err
	})
	if err != nil {
		return fmt.Errorf("running %s: %w", s.scriptURL, err)
	}
	generate, ok := goja.AssertFunction(vm.Get(wtFunction))
	if !ok {
		return fmt.Errorf("%s doesn't define %s()", s.scriptURL, wtFunction)
	}
	s.vm, s.navigator, s.generate = vm, navigator, generate
	return nil
}

// run computes the token with the loaded script.
//
// Call with the mutex held.
func (s *websiteTokenSigner) run(userAgent, accountToken string) (token string, err error) {
	if err := s.navigator.Set("userAgent", userAgent); err != nil {
		return "", err
	}
	if err := s.navigator.Set("language", wtLanguage); err != nil {
		return "", err
	}
	err = withTimeout(s.vm, func() error {
		result, err := s.generate(goja.Undefined(), s.vm.ToValue(accountToken))
		if err != nil {
			return err
		}
		if promise, ok := result.Export().(*goja.Promise); ok {
			if promise.State() != goja.PromiseStateFulfilled {
				return fmt.Errorf("%s() promise is %v", wtFunction, promise.State())
			}
			result = promise.Result()
		}
		token = result.String()
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("running %s(): %w", wtFunction, err)
	}
	// The token is a hex encoded SHA-256 - don't send anything else
	if decoded, err := hex.DecodeString(token); err != nil || len(decoded) != 32 {
		return "", errors.New("website token script returned an unexpected token")
	}
	return token, nil
}

// withTimeout runs fn interrupting the JavaScript in vm if it takes
// longer than wtRunTimeout.
func withTimeout(vm *goja.Runtime, fn func() error) error {
	timer := time.AfterFunc(wtRunTimeout, func() {
		vm.Interrupt("timeout")
	})
	defer func() {
		timer.Stop()
		vm.ClearInterrupt()
	}()
	return fn()
}
