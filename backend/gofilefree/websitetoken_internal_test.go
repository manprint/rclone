package gofilefree

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rclone/rclone/fs/fserrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	tokenGood = strings.Repeat("ab", 32)
	tokenBad  = strings.Repeat("cd", 32)
)

// fakeScript returns tokenGood only if the navigator and token are as expected
const fakeScript = `
window.generateWT = function(accountToken) {
	if (navigator.userAgent === "test-agent" && navigator.language === "en-US" && accountToken === "account-token") {
		return "` + "abababababababababababababababababababababababababababababababab" + `";
	}
	return "` + "cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd" + `";
};
`

type fakeServer struct {
	*httptest.Server
	fetches atomic.Int32
	script  atomic.Value // string
	status  atomic.Int32
}

func newFakeServer(t *testing.T) *fakeServer {
	s := &fakeServer{}
	s.script.Store(fakeScript)
	s.status.Store(http.StatusOK)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.fetches.Add(1)
		w.WriteHeader(int(s.status.Load()))
		_, _ = w.Write([]byte(s.script.Load().(string)))
	}))
	t.Cleanup(s.Close)
	return s
}

func newTestSigner(url string) (*websiteTokenSigner, *time.Time) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	s := newWebsiteTokenSigner(url)
	s.now = func() time.Time { return now }
	return s, &now
}

func TestWebsiteTokenSigner(t *testing.T) {
	ctx := context.Background()
	srv := newFakeServer(t)
	s, now := newTestSigner(srv.URL)

	token, err := s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, tokenGood, token)
	assert.Equal(t, int32(1), srv.fetches.Load())

	// The navigator is updated on every call
	token, err = s.token(ctx, srv.Client(), "other-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, tokenBad, token)
	assert.Equal(t, int32(1), srv.fetches.Load(), "script should be cached")

	// The script is fetched again once it is old
	*now = now.Add(wtRefreshAfter + time.Second)
	_, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, int32(2), srv.fetches.Load())

	// A failed refresh keeps using the previous script
	srv.status.Store(http.StatusInternalServerError)
	*now = now.Add(wtRefreshAfter + time.Second)
	token, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, tokenGood, token)
	assert.Equal(t, int32(3), srv.fetches.Load())

	// and doesn't fetch again straight away
	*now = now.Add(time.Second)
	_, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, int32(3), srv.fetches.Load())

	// until wtRetryFetchAfter has passed
	*now = now.Add(wtRetryFetchAfter)
	_, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, int32(4), srv.fetches.Load())

	// A script which is too old is never used
	*now = now.Add(wtMaxScriptAge)
	_, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load website token script")
	assert.Equal(t, int32(5), srv.fetches.Load())

	// Without a script fetches are retried more often, but not on every call
	*now = now.Add(time.Second)
	_, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.Error(t, err)
	assert.Equal(t, int32(5), srv.fetches.Load())

	// Recovers once the script can be fetched again
	srv.status.Store(http.StatusOK)
	*now = now.Add(wtRetryFetchNoScript)
	token, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, tokenGood, token)
	assert.Equal(t, int32(6), srv.fetches.Load())
}

func TestWebsiteTokenSignerCancelled(t *testing.T) {
	srv := newFakeServer(t)
	s, now := newTestSigner(srv.URL)

	// A caller giving up while fetching the script doesn't count as a
	// failed fetch, so the next caller fetches it straight away
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.token(ctx, srv.Client(), "test-agent", "account-token")
	assert.ErrorIs(t, err, context.Canceled)
	*now = now.Add(time.Second)
	token, err := s.token(context.Background(), srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, tokenGood, token)
}

func TestElapsed(t *testing.T) {
	then := time.Now()
	now := then.Add(time.Hour)
	assert.Equal(t, time.Hour, elapsed(now, then))
	// Without monotonic clock readings the wall clock is used
	assert.Equal(t, 2*time.Hour, elapsed(then.Round(0).Add(2*time.Hour), then.Round(0)))
	assert.Equal(t, 2*time.Hour, elapsed(then.Add(2*time.Hour).Round(0), then))
}

func TestWebsiteTokenSignerReject(t *testing.T) {
	ctx := context.Background()
	srv := newFakeServer(t)
	s, now := newTestSigner(srv.URL)

	_, err := s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)

	cause := errors.New("error-notPremium")
	rejected := s.reject(cause)
	assert.ErrorIs(t, rejected, cause)
	assert.True(t, fserrors.IsNoRetryError(rejected))

	_, err = s.token(ctx, srv.Client(), "test-agent", "account-token")
	assert.Equal(t, rejected, err)
	assert.Equal(t, int32(1), srv.fetches.Load())

	// It tries again later with a new script
	*now = now.Add(wtRefusedPause)
	token, err := s.token(ctx, srv.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, tokenGood, token)
	assert.Equal(t, int32(2), srv.fetches.Load())
}

func TestWebsiteTokenSignerBadScript(t *testing.T) {
	ctx := context.Background()
	for _, test := range []struct {
		name   string
		script string
		want   string
	}{
		{"SyntaxError", "function {", "running"},
		{"NoFunction", "var x = 1;", "doesn't define generateWT()"},
		{"NotHex", `window.generateWT = function() { return "not a token"; };`, "unexpected token"},
		{"ShortHex", `window.generateWT = function() { return "abcd"; };`, "unexpected token"},
		{"Throws", `window.generateWT = function() { throw new Error("boom"); };`, "boom"},
		{"Promise", `window.generateWT = function() { return Promise.resolve("` + tokenGood + `"); };`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			srv := newFakeServer(t)
			srv.script.Store(test.script)
			s, _ := newTestSigner(srv.URL)
			token, err := s.token(ctx, srv.Client(), "test-agent", "account-token")
			if test.want == "" {
				require.NoError(t, err)
				assert.Equal(t, tokenGood, token)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.want)
			assert.Equal(t, "", token)
		})
	}
}

// Signers of different processes share the script and the refused tokens
func TestWebsiteTokenSignerShared(t *testing.T) {
	ctx := context.Background()
	srv := newFakeServer(t)
	dir := t.TempDir()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	newProcess := func() *websiteTokenSigner {
		s := newWebsiteTokenSigner(srv.URL)
		s.now = func() time.Time { return now }
		s.share(newSharedState(dir))
		return s
	}
	token := func(s *websiteTokenSigner) error {
		token, err := s.token(ctx, srv.Client(), "test-agent", "account-token")
		if err == nil {
			assert.Equal(t, tokenGood, token)
		}
		return err
	}

	// The script fetched by one process is used by the others
	s1 := newProcess()
	require.NoError(t, token(s1))
	assert.Equal(t, int32(1), srv.fetches.Load())
	now = now.Add(wtRefreshAfter / 2)
	s2 := newProcess()
	require.NoError(t, token(s2))
	assert.Equal(t, int32(1), srv.fetches.Load())

	// for as long as the process which fetched it uses it
	now = now.Add(wtRefreshAfter/2 + time.Second)
	require.NoError(t, token(s2))
	assert.Equal(t, int32(2), srv.fetches.Load())
	require.NoError(t, token(s1))
	assert.Equal(t, int32(2), srv.fetches.Load(), "should use the script the other process fetched")
	require.NoError(t, token(newProcess()))
	assert.Equal(t, int32(2), srv.fetches.Load())

	// A script from somewhere else isn't used
	other := newFakeServer(t)
	s := newProcess()
	s.scriptURL = other.URL
	_, err := s.token(ctx, other.Client(), "test-agent", "account-token")
	require.NoError(t, err)
	assert.Equal(t, int32(1), other.fetches.Load())
	require.NoError(t, token(newProcess()))
	assert.Equal(t, int32(3), srv.fetches.Load())

	// A token refused in one process stops the others issuing them
	cause := errors.New("error-wrongToken")
	rejected := s1.reject(cause)
	assert.ErrorIs(t, rejected, errTokenRefused)
	now = now.Add(time.Minute)
	for _, s := range []*websiteTokenSigner{s2, newProcess()} {
		err := token(s)
		assert.ErrorIs(t, err, errTokenRefused)
		assert.True(t, fserrors.IsNoRetryError(err))
		assert.Contains(t, err.Error(), "error-wrongToken")
	}
	assert.Equal(t, int32(3), srv.fetches.Load())

	// for a while, then they fetch the script again as it may have changed
	now = now.Add(wtRefusedPause)
	require.NoError(t, token(s2))
	assert.Equal(t, int32(4), srv.fetches.Load())
	require.NoError(t, token(newProcess()))
	assert.Equal(t, int32(4), srv.fetches.Load())

	// including the process whose token was refused
	require.NoError(t, token(s1))
	assert.Equal(t, int32(4), srv.fetches.Load())
}
