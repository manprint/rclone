package gofilefree

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rclone/rclone/backend/gofile/api"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/rclone/rclone/fs/fserrors"
	"github.com/rclone/rclone/fs/object"
	"github.com/rclone/rclone/lib/dircache"
	"github.com/rclone/rclone/lib/pacer"
	"github.com/rclone/rclone/lib/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRequest is a request received by a fakeGofile
type fakeRequest struct {
	key    string // method and path
	query  url.Values
	header http.Header
	body   string
}

// fakeGofile is a server standing in for Gofile. Every request of the
// Fs made with it is sent to it whatever its host.
type fakeGofile struct {
	server *httptest.Server
	clock  *fakeClock // the time for the throttles and the listing cache

	mu       sync.Mutex
	handlers map[string]http.HandlerFunc // indexed by method and path
	requests []fakeRequest
}

// ServeHTTP answers with the handler for the method and path of r
func (g *fakeGofile) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	key := r.Method + " " + r.URL.Path
	g.mu.Lock()
	g.requests = append(g.requests, fakeRequest{key: key, query: r.URL.Query(), header: r.Header, body: string(body)})
	handler := g.handlers[key]
	g.mu.Unlock()
	if handler == nil {
		// Counted by unexpected
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	handler(w, r)
}

// handle sets the handler for the requests with key, which is a method and a path
func (g *fakeGofile) handle(key string, handler http.HandlerFunc) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.handlers[key] = handler
}

// reply makes the requests with key answer with status and body
func (g *fakeGofile) reply(key string, status int, body string) {
	g.handle(key, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
}

// received returns the requests with key received so far
func (g *fakeGofile) received(key string) (requests []fakeRequest) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, request := range g.requests {
		if request.key == key {
			requests = append(requests, request)
		}
	}
	return requests
}

// hits returns the number of requests with key received so far
func (g *fakeGofile) hits(key string) int {
	return len(g.received(key))
}

// unexpected returns the requests received which had no handler
func (g *fakeGofile) unexpected() (keys []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, request := range g.requests {
		if g.handlers[request.key] == nil {
			keys = append(keys, request.key)
		}
	}
	return keys
}

// redirectTransport sends every request to the server at to
type redirectTransport struct {
	to *url.URL
}

// RoundTrip sends req to r.to
func (r redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = r.to.Scheme, r.to.Host
	return http.DefaultTransport.RoundTrip(req)
}

// newFakeFs makes an Fs whose requests go to the fakeGofile returned,
// with its own listing cache, signer and throttles, which use the time
// of its fakeClock instead of waiting, and without shared state.
func newFakeFs(t *testing.T, cacheTime time.Duration) (*Fs, *fakeGofile) {
	g := &fakeGofile{
		clock:    newFakeClock(),
		handlers: make(map[string]http.HandlerFunc),
	}
	g.server = httptest.NewServer(g)
	g.reply("GET /js/wt.obf.js", http.StatusOK, fakeScript)
	to, err := url.Parse(g.server.URL)
	require.NoError(t, err)
	client := &http.Client{Transport: redirectTransport{to: to}}

	oldSigner, oldListings, oldShared := signer, listings, shared
	oldAPI, oldDownload, oldUpload := apiThrottle, downloadThrottle, uploadThrottle
	signer, listings, shared = newWebsiteTokenSigner(wtScriptURL), newListingCache(), nil
	listings.now = g.clock.Now
	apiThrottle = newTestThrottle("API calls", g.clock)
	downloadThrottle = newTestThrottle("downloads", g.clock)
	uploadThrottle = newTestThrottle("uploads", g.clock)
	t.Cleanup(func() {
		g.server.Close()
		assert.Empty(t, g.unexpected(), "requests which weren't expected")
		signer, listings, shared = oldSigner, oldListings, oldShared
		apiThrottle, downloadThrottle, uploadThrottle = oldAPI, oldDownload, oldUpload
	})

	ctx := context.Background()
	f := &Fs{
		name: "fake",
		opt: Options{
			AccessToken:      "account-token",
			AccountID:        "account-id",
			RootFolderID:     "root-id",
			ListChunk:        defaultListChunk,
			ListingCacheTime: fs.Duration(cacheTime),
		},
		client:    client,
		srv:       rest.NewClient(client).SetRoot(rootURL),
		pacer:     fs.NewPacer(ctx, pacer.NewDefault(pacer.MinSleep(time.Millisecond), pacer.MaxSleep(time.Millisecond))),
		userAgent: "test-agent",
		deletes:   new(deleteQueue),
		usage:     new(usageCache),
	}
	f.features = (&fs.Features{DuplicateFiles: true, CanHaveEmptyDirectories: true}).Fill(ctx, f)
	f.srv.SetErrorHandler(errorHandler)
	f.dirCache = dircache.New("", f.opt.RootFolderID, f)
	require.NoError(t, f.dirCache.FindRoot(ctx, false))
	return f, g
}

// jsonOf returns v as JSON
func jsonOf(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// fakeItem is an item as Gofile returns it
type fakeItem map[string]any

// fakeFile returns a file in the folder parentID
func fakeFile(parentID, id, name string) fakeItem {
	return fakeItem{
		"id":           id,
		"type":         "file",
		"name":         name,
		"parentFolder": parentID,
		"size":         5,
		"link":         "https://store1.gofile.io/download/web/" + id + "/" + name,
	}
}

// fakeFolder returns a folder in the folder parentID
func fakeFolder(parentID, id, name string) fakeItem {
	return fakeItem{"id": id, "type": "folder", "name": name, "parentFolder": parentID}
}

// fakeOK returns the response to a call which worked, returning data
func fakeOK(data any) string {
	return jsonOf(map[string]any{"status": "ok", "data": data})
}

// fakeError returns the response to a call which failed with status
func fakeError(status string) string {
	return jsonOf(map[string]any{"status": status})
}

// fakeListing returns the response to a listing of the folder id
func fakeListing(id string, hasNextPage bool, children ...fakeItem) string {
	items := make(map[string]fakeItem, len(children))
	for _, child := range children {
		items[child["id"].(string)] = child
	}
	return jsonOf(map[string]any{
		"status":   "ok",
		"data":     fakeItem{"id": id, "type": "folder", "name": id, "children": items},
		"metadata": map[string]any{"hasNextPage": hasNextPage},
	})
}

// waitFor waits until cond returns true
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !cond(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// entryNames returns the sorted remotes of entries
func entryNames(entries fs.DirEntries) (names []string) {
	for _, entry := range entries {
		names = append(names, entry.Remote())
	}
	slices.Sort(names)
	return names
}

// upload uploads a file to remote without checking whether it exists
func (f *Fs) upload(ctx context.Context, remote string) (*Object, error) {
	src := object.NewStaticObjectInfo(remote, time.Unix(1700000000, 0), 5, true, nil, nil)
	o, err := f.PutUnchecked(ctx, strings.NewReader("hello"), src)
	return o.(*Object), err
}

const (
	fakeRootListing = "GET /contents/root-id"
	fakeDelete      = "DELETE /contents/"
	fakeUpload      = "POST /uploadfile"
	fakeCreate      = "POST /contents/createFolder"
	fakeAccount     = "GET /accounts/account-id"
	fakeAccountID   = "GET /accounts/getid"
)

// Listings are requested as the web client does
func TestFakeList(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false,
		fakeFile("root-id", "f1", "a.txt"), fakeFolder("root-id", "d1", "dir")))

	entries, err := f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"a.txt", "dir"}, entryNames(entries))
	requests := g.received(fakeRootListing)
	require.Len(t, requests, 1)
	assert.Equal(t, url.Values{"page": {"1"}, "pageSize": {"100"}, "sortField": {"name"}, "sortDirection": {"1"}}, requests[0].query)
	assert.Equal(t, tokenGood, requests[0].header.Get("X-Website-Token"))
	assert.Equal(t, wtLanguage, requests[0].header.Get("X-BL"))

	// The listing is cached
	_, err = f.List(ctx, "")
	require.NoError(t, err)
	_, err = f.NewObject(ctx, "a.txt")
	require.NoError(t, err)
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// Listings end even if Gofile gets its pages wrong
func TestFakeListPages(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.handle(fakeRootListing, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "1":
			_, _ = io.WriteString(w, fakeListing("root-id", true, fakeFile("root-id", "f1", "a.txt"), fakeFile("root-id", "f2", "b.txt")))
		case "2":
			// b.txt moved to this page as something was removed meanwhile
			_, _ = io.WriteString(w, fakeListing("root-id", true, fakeFile("root-id", "f2", "b.txt"), fakeFile("root-id", "f3", "c.txt")))
		default:
			_, _ = io.WriteString(w, fakeListing("root-id", true))
		}
	})
	entries, err := f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"a.txt", "b.txt", "c.txt"}, entryNames(entries))
	assert.Equal(t, 3, g.hits(fakeRootListing))
}

// A rate limit error with a successful HTTP status pauses the calls
func TestFakeRateLimitStatus(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.handle(fakeAccount, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(fakeAccount) == 1 {
			_, _ = io.WriteString(w, fakeError("error-rateLimit"))
			return
		}
		_, _ = io.WriteString(w, fakeOK(fakeItem{"statsCurrent": fakeItem{"storage": 7, "fileCount": 2}}))
	})
	usage, err := f.About(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(7), *usage.Used)
	assert.Equal(t, 2, g.hits(fakeAccount))
	assert.Equal(t, throttlePause, g.clock.Slept())
}

// The calls stop for good when Gofile keeps rate limiting them
func TestFakeRateLimitFatal(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.handle(fakeAccount, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "100")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, fakeError("error-rateLimit"))
	})
	_, err := f.About(ctx)
	assert.ErrorIs(t, err, errThrottled)
	assert.True(t, fserrors.IsFatalError(err))
	assert.Equal(t, throttleMaxStrikes, g.hits(fakeAccount))
	assert.Equal(t, 100*time.Second+2*throttlePause+4*throttlePause, g.clock.Slept(), "should wait as long as Gofile asks if longer")

	// Nothing else is called either
	_, err = f.List(ctx, "")
	assert.ErrorIs(t, err, errThrottled)
	assert.ErrorIs(t, f.Mkdir(ctx, "dir"), errThrottled)
	assert.Zero(t, g.clock.Slept())
}

// Gofile refusing the website token stops the listings
func TestFakeTokenRefused(t *testing.T) {
	ctx := context.Background()
	for _, status := range []string{"error-wrongToken", "error-notPremium"} {
		t.Run(status, func(t *testing.T) {
			f, g := newFakeFs(t, time.Minute)
			shared = newSharedState(t.TempDir())
			signer.share(shared)
			g.reply(fakeAccountID, http.StatusOK, fakeOK(fakeItem{"id": "account-id"}))
			g.reply(fakeRootListing, http.StatusUnauthorized, fakeError(status))
			for range 2 {
				_, err := f.List(ctx, "")
				assert.ErrorIs(t, err, errTokenRefused)
				assert.True(t, fserrors.IsNoRetryError(err))
			}
			assert.Equal(t, 1, g.hits(fakeRootListing))

			// in the other rclone processes too
			other := newWebsiteTokenSigner(wtScriptURL)
			other.share(shared)
			_, err := other.token(ctx, f.client, f.userAgent, f.opt.AccessToken)
			assert.ErrorIs(t, err, errTokenRefused)
			assert.Equal(t, 1, g.hits("GET /js/wt.obf.js"))
		})
	}
}

// Gofile not answering pauses the calls
func TestFakeNoAnswer(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	apiThrottle.netPause = throttleNetPause
	g.handle(fakeAccount, func(w http.ResponseWriter, r *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	})
	_, err := f.About(ctx)
	require.Error(t, err)
	assert.GreaterOrEqual(t, g.clock.Slept(), throttleNetPause)
	assert.Zero(t, apiThrottle.state.Strikes)

	// A caller giving up isn't Gofile not answering
	apiThrottle.netFailures = 0
	cancelled, cancel := context.WithCancel(ctx)
	g.handle(fakeAccount, func(w http.ResponseWriter, r *http.Request) {
		cancel()
		<-r.Context().Done()
	})
	_, err = f.About(cancelled)
	assert.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, apiThrottle.netFailures)
}

// Rate limited downloads pause without the API calls pausing
func TestFakeDownloadRateLimited(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	const download = "GET /download/web/f1/a.txt"
	o := &Object{fs: f, remote: "a.txt", id: "f1", dirID: "root-id", size: 5, url: "https://store1.gofile.io/download/web/f1/a.txt"}
	g.handle(download, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(download) == 1 {
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = io.WriteString(w, "hello")
	})
	in, err := o.Open(ctx)
	require.NoError(t, err)
	data, err := io.ReadAll(in)
	require.NoError(t, err)
	require.NoError(t, in.Close())
	assert.Equal(t, "hello", string(data))
	assert.Equal(t, 2*time.Minute, g.clock.Slept())
	assert.Zero(t, downloadThrottle.state.Strikes)

	// Downloads stop for good if Gofile keeps rate limiting them
	g.clock.Advance(time.Minute)
	g.reply(download, http.StatusTooManyRequests, "")
	_, err = o.Open(ctx)
	assert.ErrorIs(t, err, errThrottled)
	assert.True(t, fserrors.IsFatalError(err))
	assert.Equal(t, 2+throttleMaxStrikes, g.hits(download))
	assert.Equal(t, (1+2+4)*throttlePause, g.clock.Slept())

	// The API calls carry on
	assert.Zero(t, apiThrottle.state.Strikes)
	g.reply(fakeAccount, http.StatusOK, fakeOK(fakeItem{}))
	_, err = f.About(ctx)
	require.NoError(t, err)
	assert.Zero(t, g.clock.Slept())
}

// Rate limited uploads pause the next ones
func TestFakeUploadRateLimited(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	g.reply(fakeUpload, http.StatusTooManyRequests, "")
	_, err := f.List(ctx, "")
	require.NoError(t, err)
	_, err = f.upload(ctx, "a.txt")
	require.Error(t, err)
	assert.Equal(t, 1, g.hits(fakeUpload))
	assert.Zero(t, g.clock.Slept())
	// Being rate limited changed nothing so the listing is still cached
	_, err = f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, 1, g.hits(fakeRootListing))

	g.handle(fakeUpload, func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("folderId") != "root-id" || r.FormValue("modTime") != "1700000000" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, fakeOK(fakeFile("root-id", "f1", "a.txt")))
	})
	o, err := f.upload(ctx, "a.txt")
	require.NoError(t, err)
	assert.Equal(t, "f1", o.id)
	assert.Equal(t, throttlePause, g.clock.Slept())
	assert.Zero(t, apiThrottle.state.Strikes)
}

// Reaching the limits of the account stops the sync
func TestFakeLimits(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	g.reply(fakeUpload, http.StatusForbidden, fakeError("error-limits"))
	g.reply(fakeCreate, http.StatusForbidden, fakeError("error-limits"))

	_, err := f.upload(ctx, "a.txt")
	assert.True(t, fserrors.IsFatalError(err), err)
	err = f.Mkdir(ctx, "dir")
	assert.True(t, fserrors.IsFatalError(err), err)
	assert.Equal(t, 1, g.hits(fakeCreate))

	// Being refused changed nothing so the listing is still cached
	_, err = f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// fakeDeleteHandler removes the items asked for, except those called
// "missing", after waiting for release for the first call if not nil
func fakeDeleteHandler(g *fakeGofile, release chan struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if release != nil && g.hits(fakeDelete) == 1 {
			<-release
		}
		var request api.DeleteRequest
		_ = json.NewDecoder(r.Body).Decode(&request)
		data := map[string]fakeItem{}
		for id := range strings.SplitSeq(request.ContentsID, ",") {
			data[id] = fakeItem{"status": "ok"}
			if id == "missing" {
				data[id] = fakeItem{"status": "error-notFound"}
			}
		}
		_, _ = io.WriteString(w, fakeOK(data))
	}
}

// Items removed at the same time share the API calls
func TestFakeDeleteBatch(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	g.handle(fakeDelete, fakeDeleteHandler(g, release))
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false,
		fakeFile("root-id", "first", "first"), fakeFile("root-id", "a", "a"), fakeFile("root-id", "b", "b"), fakeFile("root-id", "kept", "kept")))
	_, err := f.List(ctx, "")
	require.NoError(t, err)

	var mu sync.Mutex
	errs := map[string]error{}
	var wg sync.WaitGroup
	remove := func(ctx context.Context, id string) {
		wg.Go(func() {
			err := f.deleteObject(ctx, "root-id", id)
			mu.Lock()
			defer mu.Unlock()
			errs[id] = err
		})
	}
	queued := func() int {
		f.deletes.mu.Lock()
		defer f.deletes.mu.Unlock()
		return len(f.deletes.waiting)
	}
	remove(ctx, "first")
	waitFor(t, "the first call", func() bool { return g.hits(fakeDelete) == 1 })
	for _, id := range []string{"a", "b", "missing"} {
		remove(ctx, id)
	}
	cancelled, cancel := context.WithCancel(ctx)
	remove(cancelled, "kept")
	waitFor(t, "the items to be queued", func() bool { return queued() == 4 })
	// An item whose caller gave up before it was sent isn't removed
	cancel()
	waitFor(t, "the cancelled item to leave the queue", func() bool { return queued() == 3 })
	unblock()
	wg.Wait()

	requests := g.received(fakeDelete)
	require.Len(t, requests, 2)
	var request api.DeleteRequest
	require.NoError(t, json.Unmarshal([]byte(requests[1].body), &request))
	ids := strings.Split(request.ContentsID, ",")
	slices.Sort(ids)
	assert.Equal(t, []string{"a", "b", "missing"}, ids)
	for _, id := range []string{"first", "a", "b"} {
		assert.NoError(t, errs[id], id)
	}
	assert.ErrorIs(t, errs["kept"], context.Canceled)
	assert.True(t, isAPIErr(errs["missing"], "error-notFound"), errs["missing"])

	// The cached listing was kept up to date
	entries, err := f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"kept"}, entryNames(entries))
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// Items are removed one at a time when Gofile doesn't say which one of
// a batch it couldn't find
func TestFakeDeleteBatchNotFound(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	single := fakeDeleteHandler(g, release)
	g.handle(fakeDelete, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(fakeDelete) > 1 && strings.Contains(g.received(fakeDelete)[g.hits(fakeDelete)-1].body, ",") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, fakeError("error-notFound"))
			return
		}
		single(w, r)
	})
	errs := make(chan error, 3)
	go func() { errs <- f.deleteObject(ctx, "", "first") }()
	waitFor(t, "the first call", func() bool { return g.hits(fakeDelete) == 1 })
	for _, id := range []string{"a", "missing"} {
		go func() { errs <- f.deleteObject(ctx, "", id) }()
	}
	waitFor(t, "the items to be queued", func() bool {
		f.deletes.mu.Lock()
		defer f.deletes.mu.Unlock()
		return len(f.deletes.waiting) == 2
	})
	unblock()
	for range 3 {
		// The item not found may have been removed by the call for both
		assert.NoError(t, <-errs)
	}
	assert.Equal(t, 4, g.hits(fakeDelete))
}

// An item which a retried call doesn't find was removed by the first try
func TestFakeDeleteRetried(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.handle(fakeDelete, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(fakeDelete) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = io.WriteString(w, fakeOK(map[string]fakeItem{"f1": {"status": "error-notFound"}}))
	})
	require.NoError(t, f.deleteObject(ctx, "root-id", "f1"))
	assert.Equal(t, 2, g.hits(fakeDelete))

	// but not one which the first try doesn't find
	err := f.deleteObject(ctx, "root-id", "f1")
	assert.True(t, isAPIErr(err, "error-notFound"), err)
	assert.Equal(t, 3, g.hits(fakeDelete))
}

// Removing a directory asks Gofile for one item to check it is empty
func TestFakeRmdir(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	const dirListing = "GET /contents/d1"
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFolder("root-id", "d1", "dir")))
	g.reply(dirListing, http.StatusOK, fakeListing("d1", false))
	g.handle(fakeDelete, fakeDeleteHandler(g, nil))
	entries, err := f.List(ctx, "dir")
	require.NoError(t, err)
	assert.Empty(t, entries)

	// A file added outside rclone since the listing was cached
	g.reply(dirListing, http.StatusOK, fakeListing("d1", true, fakeFile("d1", "f1", "a.txt")))
	assert.ErrorIs(t, f.Rmdir(ctx, "dir"), fs.ErrorDirectoryNotEmpty)
	requests := g.received(dirListing)
	require.Len(t, requests, 2)
	assert.Equal(t, "1", requests[1].query.Get("pageSize"))
	assert.Zero(t, g.hits(fakeDelete))

	g.reply(dirListing, http.StatusOK, fakeListing("d1", false))
	require.NoError(t, f.Rmdir(ctx, "dir"))
	assert.Equal(t, 3, g.hits(dirListing))
	requests = g.received(fakeDelete)
	require.Len(t, requests, 1)
	assert.JSONEq(t, `{"contentsId":"d1"}`, requests[0].body)

	g.reply(dirListing, http.StatusNotFound, fakeError("error-notFound"))
	f.dirCache.Put("gone", "d1")
	assert.ErrorIs(t, f.Rmdir(ctx, "gone"), fs.ErrorDirNotFound)
}

// A directory rclone made is known to be empty
func TestFakeMkdir(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	g.reply(fakeCreate, http.StatusOK, fakeOK(fakeFolder("root-id", "d1", "dir")))
	require.NoError(t, f.Mkdir(ctx, "dir"))
	requests := g.received(fakeCreate)
	require.Len(t, requests, 1)
	var request api.CreateFolderRequest
	require.NoError(t, json.Unmarshal([]byte(requests[0].body), &request))
	assert.Equal(t, "dir", request.FolderName)
	assert.Equal(t, "root-id", request.ParentFolderID)

	// Neither the new directory nor its parent are listed again
	entries, err := f.List(ctx, "dir")
	require.NoError(t, err)
	assert.Empty(t, entries)
	entries, err = f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"dir"}, entryNames(entries))
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// What is cached is forgotten when it isn't known whether a call changed it
func TestFakeChangeUnknown(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	f.pacer.SetRetries(2)
	const update = "PUT /contents/f1/update"
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
	list := func() int {
		_, err := f.List(ctx, "")
		require.NoError(t, err)
		return g.hits(fakeRootListing)
	}
	require.Equal(t, 1, list())

	// Gofile refusing a call changed nothing
	g.reply(fakeCreate, http.StatusBadRequest, fakeError("error-folderName"))
	g.reply(fakeUpload, http.StatusBadRequest, fakeError("error-folderId"))
	g.reply(update, http.StatusNotFound, fakeError("error-notFound"))
	require.Error(t, f.Mkdir(ctx, "dir"))
	_, err := f.upload(ctx, "b.txt")
	require.Error(t, err)
	_, err = f.setModTime(ctx, "root-id", "f1", time.Unix(1700000000, 0))
	require.Error(t, err)
	assert.Equal(t, 1, g.hits(fakeCreate))
	assert.Equal(t, 1, g.hits(update))
	assert.Equal(t, 1, list())

	// A call which failed in another way may have worked
	g.reply(fakeUpload, http.StatusInternalServerError, fakeError("error-internal"))
	_, err = f.upload(ctx, "b.txt")
	require.Error(t, err)
	assert.Equal(t, 2, list())
	g.reply(update, http.StatusBadGateway, "")
	_, err = f.setModTime(ctx, "root-id", "f1", time.Unix(1700000000, 0))
	require.Error(t, err)
	assert.Equal(t, 3, g.hits(update))
	assert.Equal(t, 3, list())
	g.reply(fakeCreate, http.StatusBadGateway, "")
	require.Error(t, f.Mkdir(ctx, "dir"))
	assert.Equal(t, 3, g.hits(fakeCreate))
	assert.Equal(t, 4, g.hits(fakeRootListing), "should look for the directory before trying to make it again")
	assert.Equal(t, 5, list())

	// What a call which worked when tried again did is known
	g.handle(update, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(update) == 4 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = io.WriteString(w, fakeOK(fakeFile("root-id", "f1", "c.txt")))
	})
	_, err = f.rename(ctx, "root-id", "f1", "c.txt")
	require.NoError(t, err)
	assert.Equal(t, 5, g.hits(update))
	entries, err := f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"c.txt"}, entryNames(entries))
	assert.Equal(t, 5, g.hits(fakeRootListing))
}

// The usage is cached until rclone changes it
func TestFakeAbout(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeAccount, http.StatusOK, fakeOK(fakeItem{"statsCurrent": fakeItem{"storage": 7, "fileCount": 2}}))
	g.reply(fakeUpload, http.StatusOK, fakeOK(fakeFile("root-id", "f1", "a.txt")))
	g.handle(fakeDelete, fakeDeleteHandler(g, nil))
	about := func(f *Fs) int {
		usage, err := f.About(ctx)
		require.NoError(t, err)
		assert.Equal(t, int64(7), *usage.Used)
		assert.Equal(t, int64(2), *usage.Objects)
		assert.Nil(t, usage.Total)
		// Callers may change what they get
		*usage.Used = 0
		return g.hits(fakeAccount)
	}
	assert.Equal(t, 1, about(f))
	assert.Equal(t, 1, about(f))

	o, err := f.upload(ctx, "a.txt")
	require.NoError(t, err)
	assert.Equal(t, 2, about(f))
	assert.Equal(t, 2, about(f))
	require.NoError(t, o.Remove(ctx))
	assert.Equal(t, 3, about(f))

	// Nothing is cached without a cache time
	f.opt.ListingCacheTime = 0
	f.usage.changed()
	assert.Equal(t, 4, about(f))
	assert.Equal(t, 5, about(f))
}

// The account of an access token is only read once by all the rclone processes
func TestFakeAccount(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	for _, test := range []struct {
		accessToken string
		calls       int
	}{
		{"account-token", 1},
		{"account-token", 0},
		{"other-token", 1},
	} {
		f, g := newFakeFs(t, time.Minute)
		shared = newSharedState(dir)
		f.opt.AccessToken, f.opt.AccountID, f.opt.RootFolderID = test.accessToken, "", ""
		g.reply(fakeAccountID, http.StatusOK, fakeOK(fakeItem{"id": "account-id"}))
		g.reply(fakeAccount, http.StatusOK, fakeOK(fakeItem{"rootFolder": "root-id"}))
		m := configmap.Simple{}
		require.NoError(t, f.readAccountID(ctx, m))
		require.NoError(t, f.readRootFolderID(ctx, m))
		assert.Equal(t, "account-id", f.opt.AccountID)
		assert.Equal(t, "root-id", f.opt.RootFolderID)
		assert.Equal(t, configmap.Simple{"account_id": "account-id", "root_folder_id": "root-id"}, m)
		assert.Equal(t, test.calls, g.hits(fakeAccountID))
		assert.Equal(t, test.calls, g.hits(fakeAccount))
	}
}

// Files are downloaded with the links in the cached listings
func TestFakeOpen(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	frozen, busy, noLink := fakeFile("root-id", "f2", "frozen.txt"), fakeFile("root-id", "f3", "busy.txt"), fakeFile("root-id", "f4", "nolink.txt")
	frozen["isFrozen"] = true
	busy["overloaded"] = true
	delete(noLink, "link")
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt"), frozen, busy, noLink))
	g.reply("GET /download/web/f1/a.txt", http.StatusOK, "hello")
	g.reply("GET /contents/f4", http.StatusOK, fakeOK(noLink))
	_, err := f.List(ctx, "")
	require.NoError(t, err)

	// An object from an upload has no link
	o := &Object{fs: f, remote: "a.txt", id: "f1", dirID: "root-id", size: 5}
	in, err := o.Open(ctx)
	require.NoError(t, err)
	data, err := io.ReadAll(in)
	require.NoError(t, err)
	require.NoError(t, in.Close())
	assert.Equal(t, "hello", string(data))

	for _, test := range []struct {
		remote  string
		want    string
		noRetry bool
	}{
		{"frozen.txt", "cold storage", true},
		{"busy.txt", "overloaded", false},
		{"nolink.txt", "gave no link", false},
	} {
		o, err := f.NewObject(ctx, test.remote)
		require.NoError(t, err)
		_, err = o.Open(ctx)
		require.Error(t, err, test.remote)
		assert.Contains(t, err.Error(), test.want)
		assert.Equal(t, test.noRetry, fserrors.IsNoRetryError(err), test.remote)
	}
	assert.Equal(t, 1, g.hits("GET /contents/f4"), "should ask Gofile for the missing link")
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// The link of a renamed file is read again as it has the name in it
func TestFakeRename(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	renamed := fakeFile("root-id", "f1", "b.txt")
	delete(renamed, "link")
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
	g.reply("PUT /contents/f1/update", http.StatusOK, fakeOK(renamed))
	g.reply("GET /contents/f1", http.StatusOK, fakeOK(fakeFile("root-id", "f1", "b.txt")))
	g.reply("GET /download/web/f1/b.txt", http.StatusOK, "hello")
	src, err := f.NewObject(ctx, "a.txt")
	require.NoError(t, err)

	dst, err := f.Move(ctx, src, "b.txt")
	require.NoError(t, err)
	assert.JSONEq(t, `{"attribute":"name","attributeValue":"b.txt"}`, g.received("PUT /contents/f1/update")[0].body)
	entries, err := f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"b.txt"}, entryNames(entries))
	assert.Equal(t, 1, g.hits(fakeRootListing), "the listing should be kept up to date")

	in, err := dst.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, in.Close())
	assert.Equal(t, 1, g.hits("GET /contents/f1"))

	// then it is cached
	found, err := f.NewObject(ctx, "b.txt")
	require.NoError(t, err)
	in, err = found.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, in.Close())
	assert.Equal(t, 1, g.hits("GET /contents/f1"))
	assert.Equal(t, 2, g.hits("GET /download/web/f1/b.txt"))
}

// A file uploaded while its folder is listed is in the listing, which
// is shared by the lookups made meanwhile
func TestFakeListWhileUploading(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	g.handle(fakeRootListing, func(w http.ResponseWriter, r *http.Request) {
		<-release
		_, _ = io.WriteString(w, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
	})
	g.reply(fakeUpload, http.StatusOK, fakeOK(fakeFile("root-id", "f2", "new.txt")))

	errs := make(chan error, 2)
	go func() {
		entries, err := f.List(ctx, "")
		if err == nil && !slices.Equal(entryNames(entries), []string{"a.txt", "new.txt"}) {
			err = fmt.Errorf("listed %v", entryNames(entries))
		}
		errs <- err
	}()
	waitFor(t, "the listing to start", func() bool { return g.hits(fakeRootListing) == 1 })
	_, err := f.upload(ctx, "new.txt")
	require.NoError(t, err)
	go func() {
		_, err := f.NewObject(ctx, "new.txt")
		errs <- err
	}()
	// Give the lookup time to join the listing
	time.Sleep(20 * time.Millisecond)
	unblock()
	require.NoError(t, <-errs)
	require.NoError(t, <-errs)

	// and the listing is cached
	_, err = f.NewObject(ctx, "new.txt")
	require.NoError(t, err)
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// Only the changes to a folder stop its listing being cached
func TestFakeListWhileChanging(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	release := make(chan struct{}, 1)
	g.handle(fakeRootListing, func(w http.ResponseWriter, r *http.Request) {
		<-release
		_, _ = io.WriteString(w, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
	})
	g.reply("PUT /contents/f1/update", http.StatusOK, fakeOK(fakeFile("root-id", "f1", "a.txt")))
	g.reply("PUT /contents/f9/update", http.StatusOK, fakeOK(fakeFile("d9", "f9", "z.txt")))
	listWhile := func(change func()) int {
		before := g.hits(fakeRootListing)
		errs := make(chan error, 1)
		go func() {
			_, err := f.List(ctx, "")
			errs <- err
		}()
		waitFor(t, "the listing to start", func() bool { return g.hits(fakeRootListing) == before+1 })
		change()
		release <- struct{}{}
		require.NoError(t, <-errs)
		// Not blocked if it needs listing again
		release <- struct{}{}
		_, err := f.List(ctx, "")
		require.NoError(t, err)
		select {
		case <-release:
		default:
		}
		return g.hits(fakeRootListing) - before
	}

	assert.Equal(t, 1, listWhile(func() {
		_, err := f.setModTime(ctx, "d9", "f9", time.Now())
		require.NoError(t, err)
	}), "a change to another folder shouldn't stop the listing being cached")

	listings.flush()
	assert.Equal(t, 2, listWhile(func() {
		_, err := f.setModTime(ctx, "root-id", "f1", time.Now())
		require.NoError(t, err)
	}), "a listing which may not have a change shouldn't be cached")
}

// A lookup made after a change doesn't share a listing started before it
func TestFakeLookupAfterChange(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	g.handle(fakeRootListing, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(fakeRootListing) == 1 {
			<-release
			_, _ = io.WriteString(w, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
			return
		}
		_, _ = io.WriteString(w, fakeListing("root-id", false, fakeFile("root-id", "f1", "b.txt")))
	})
	g.reply("PUT /contents/f1/update", http.StatusOK, fakeOK(fakeFile("root-id", "f1", "b.txt")))

	listed := make(chan error, 1)
	go func() {
		_, err := f.List(ctx, "")
		listed <- err
	}()
	waitFor(t, "the listing to start", func() bool { return g.hits(fakeRootListing) == 1 })
	_, err := f.rename(ctx, "root-id", "f1", "b.txt")
	require.NoError(t, err)
	found := make(chan error, 1)
	go func() {
		_, err := f.NewObject(ctx, "b.txt")
		found <- err
	}()
	select {
	case err := <-found:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("the lookup is waiting for the listing started before the change")
	}
	unblock()
	require.NoError(t, <-listed)

	// The listing which may not have the change isn't cached over the other
	_, err = f.NewObject(ctx, "b.txt")
	require.NoError(t, err)
	assert.Equal(t, 2, g.hits(fakeRootListing))
}

// A lookup which doesn't find the item reads a listing which is old again
func TestFakeLookupRecheck(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Hour)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
	_, err := f.List(ctx, "")
	require.NoError(t, err)

	// A file added outside rclone
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false,
		fakeFile("root-id", "f1", "a.txt"), fakeFile("root-id", "f2", "b.txt")))
	g.clock.Advance(lookupRecheckAge)
	_, err = f.NewObject(ctx, "b.txt")
	assert.ErrorIs(t, err, fs.ErrorObjectNotFound)
	assert.Equal(t, 1, g.hits(fakeRootListing), "a recent listing shouldn't be read again")

	g.clock.Advance(time.Second)
	_, err = f.NewObject(ctx, "a.txt")
	require.NoError(t, err)
	assert.Equal(t, 1, g.hits(fakeRootListing), "a listing with the item shouldn't be read again")
	_, err = f.NewObject(ctx, "b.txt")
	require.NoError(t, err)
	assert.Equal(t, 2, g.hits(fakeRootListing))

	_, err = f.NewObject(ctx, "c.txt")
	assert.ErrorIs(t, err, fs.ErrorObjectNotFound)
	assert.Equal(t, 2, g.hits(fakeRootListing), "the listing just read shouldn't be read again")

	// Without a cache the listing read by the lookup is never old
	f, g = newFakeFs(t, 0)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFile("root-id", "f1", "a.txt")))
	_, err = f.NewObject(ctx, "b.txt")
	assert.ErrorIs(t, err, fs.ErrorObjectNotFound)
	assert.Equal(t, 1, g.hits(fakeRootListing))
}

// A folder isn't made twice when Gofile made it without saying so
func TestFakeMkdirRetried(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	var made atomic.Bool
	g.handle(fakeRootListing, func(w http.ResponseWriter, r *http.Request) {
		if made.Load() {
			_, _ = io.WriteString(w, fakeListing("root-id", false, fakeFolder("root-id", "d1", "dir")))
			return
		}
		_, _ = io.WriteString(w, fakeListing("root-id", false))
	})
	g.handle(fakeCreate, func(w http.ResponseWriter, r *http.Request) {
		made.Store(true)
		w.WriteHeader(http.StatusBadGateway)
	})
	require.NoError(t, f.Mkdir(ctx, "dir"))
	assert.Equal(t, 1, g.hits(fakeCreate))
	assert.Equal(t, 2, g.hits(fakeRootListing))
	id, err := f.dirCache.FindDir(ctx, "dir", false)
	require.NoError(t, err)
	assert.Equal(t, "d1", id)

	// The folder found is listed as it may not be the one rclone made
	g.reply("GET /contents/d1", http.StatusOK, fakeListing("d1", false))
	_, err = f.List(ctx, "dir")
	require.NoError(t, err)
	assert.Equal(t, 1, g.hits("GET /contents/d1"))
	assert.Equal(t, 2, g.hits(fakeRootListing), "the listing read to check should be cached")

	// A folder which wasn't made is made by trying again
	g.handle(fakeCreate, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(fakeCreate) == 2 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = io.WriteString(w, fakeOK(fakeFolder("root-id", "d2", "other")))
	})
	require.NoError(t, f.Mkdir(ctx, "other"))
	assert.Equal(t, 3, g.hits(fakeCreate))
	id, err = f.dirCache.FindDir(ctx, "other", false)
	require.NoError(t, err)
	assert.Equal(t, "d2", id)
}

// Gofile refusing the access token says nothing about the website token
func TestFakeAccessTokenRefused(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	refused := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, fakeError("error-wrongToken"))
	}
	g.handle(fakeRootListing, refused)
	g.handle(fakeAccountID, refused)
	_, err := f.List(ctx, "")
	assert.ErrorIs(t, err, errAccessToken)
	assert.NotErrorIs(t, err, errTokenRefused)
	assert.True(t, fserrors.IsNoRetryError(err))
	assert.Equal(t, 1, g.hits(fakeRootListing))

	// The other remotes carry on
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	_, err = f.List(ctx, "")
	require.NoError(t, err)
}

// A folder Gofile doesn't give access to isn't an empty one
func TestFakeNoAccess(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFolder("root-id", "d1", "dir")))
	g.reply("GET /contents/d1", http.StatusOK, fakeOK(fakeItem{"id": "d1", "type": "folder", "canAccess": false, "public": false}))
	_, err := f.List(ctx, "dir")
	assert.ErrorIs(t, err, fs.ErrorPermissionDenied)
	assert.ErrorIs(t, f.Rmdir(ctx, "dir"), fs.ErrorPermissionDenied)
	assert.Zero(t, g.hits(fakeDelete))
}

// A listing whose folder changed between its pages is read again
func TestFakeListShrank(t *testing.T) {
	ctx := context.Background()
	page := func(w http.ResponseWriter, total int, hasNextPage bool, names ...string) {
		children := map[string]any{"null": nil}
		for _, name := range names {
			children[name] = fakeFile("root-id", name, name)
		}
		_, _ = io.WriteString(w, jsonOf(map[string]any{
			"status":   "ok",
			"data":     fakeItem{"id": "root-id", "type": "folder", "children": children},
			"metadata": map[string]any{"hasNextPage": hasNextPage, "totalCount": total},
		}))
	}
	for _, test := range []struct {
		name  string
		reply func(w http.ResponseWriter, try int, first bool)
		want  []string // nil for errListingChanged
		calls int
	}{{
		name: "Removed",
		reply: func(w http.ResponseWriter, try int, first bool) {
			switch {
			case try == 1 && first:
				page(w, 4, true, "a", "b")
			case try == 1:
				// a was removed so c moved to the first page
				page(w, 3, false, "d")
			case first:
				page(w, 3, true, "b", "c")
			default:
				page(w, 3, false, "d")
			}
		},
		want:  []string{"b", "c", "d"},
		calls: 4,
	}, {
		name: "NotListed",
		reply: func(w http.ResponseWriter, try int, first bool) {
			// Gofile counts an item it doesn't list
			if first {
				page(w, 4, true, "a", "b")
			} else {
				page(w, 4, false, "c")
			}
		},
		want:  []string{"a", "b", "c"},
		calls: 4,
	}, {
		name: "KeepsChanging",
		reply: func(w http.ResponseWriter, try int, first bool) {
			if first {
				page(w, 10-2*try, true, "a", "b")
			} else {
				page(w, 9-2*try, false, "c")
			}
		},
		calls: 2 * listingTries,
	}} {
		t.Run(test.name, func(t *testing.T) {
			f, g := newFakeFs(t, time.Minute)
			g.handle(fakeRootListing, func(w http.ResponseWriter, r *http.Request) {
				test.reply(w, (g.hits(fakeRootListing)+1)/2, r.URL.Query().Get("page") == "1")
			})
			entries, err := f.List(ctx, "")
			if test.want == nil {
				assert.ErrorIs(t, err, errListingChanged)
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.want, entryNames(entries))
				_, err = f.List(ctx, "")
				require.NoError(t, err)
			}
			assert.Equal(t, test.calls, g.hits(fakeRootListing))
		})
	}
}

// Failing to fetch the website token script is retried
func TestFakeScriptRetried(t *testing.T) {
	ctx := context.Background()
	const script = "GET /js/wt.obf.js"
	f, g := newFakeFs(t, time.Minute)
	signer.now = g.clock.Now
	apiThrottle.setMinInterval(2 * time.Second)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	g.handle(script, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(script) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = io.WriteString(w, fakeScript)
	})
	_, err := f.List(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, 2, g.hits(script))
	assert.GreaterOrEqual(t, g.clock.Slept(), wtRetryFetchNoScript)

	// but not if trying again won't help
	f, g = newFakeFs(t, time.Minute)
	g.reply(script, http.StatusNotFound, "")
	_, err = f.List(ctx, "")
	require.Error(t, err)
	assert.Equal(t, 1, g.hits(script))
	assert.Zero(t, g.clock.Slept())
}

// The status is the error even if the data isn't what was expected
func TestFakeErrorWithMessage(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	g.reply(fakeUpload, http.StatusOK, `{"data":"You reached the limit","status":"error-limits"}`)
	_, err := f.upload(ctx, "a.txt")
	assert.True(t, fserrors.IsFatalError(err), err)

	g.handle(fakeAccount, func(w http.ResponseWriter, r *http.Request) {
		if g.hits(fakeAccount) == 1 {
			_, _ = io.WriteString(w, `{"data":"Slow down","status":"error-rateLimit"}`)
			return
		}
		_, _ = io.WriteString(w, fakeOK(fakeItem{}))
	})
	_, err = f.About(ctx)
	require.NoError(t, err)
	assert.Equal(t, throttlePause, g.clock.Slept())
}

// A page of the web site isn't taken for the file
func TestFakeOpenWebPage(t *testing.T) {
	ctx := context.Background()
	const link, download = "https://store1.gofile.io/download/web/f1/a.txt", "GET /download/web/f1/a.txt"
	for _, host := range []string{"gofile.io", "www.gofile.io"} {
		f, g := newFakeFs(t, time.Minute)
		g.reply("GET /contents/f1", http.StatusOK, fakeOK(fakeFile("root-id", "f1", "a.txt")))
		g.handle(download, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+host+"/d/f1", http.StatusFound)
		})
		o := &Object{fs: f, remote: "a.txt", id: "f1", dirID: "root-id", size: 5, url: link}
		_, err := o.Open(ctx)
		assert.ErrorIs(t, err, errWebPage)
		assert.Equal(t, 1, g.hits(download), "the same link shouldn't be tried again")
		assert.Equal(t, 1, g.hits("GET /contents/f1"))
	}

	// Another server is followed
	f, g := newFakeFs(t, time.Minute)
	g.handle(download, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://store2.gofile.io/other", http.StatusFound)
	})
	g.reply("GET /other", http.StatusOK, "hello")
	o := &Object{fs: f, remote: "a.txt", id: "f1", dirID: "root-id", size: 5, url: link}
	in, err := o.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, in.Close())
}

// A link which stopped working is looked up again
func TestFakeOpenStaleLink(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply("GET /download/web/f1/old.txt", http.StatusNotFound, "File not found")
	g.reply("GET /download/web/f1/new.txt", http.StatusOK, "hello")
	g.reply("GET /contents/f1", http.StatusOK, fakeOK(fakeFile("root-id", "f1", "new.txt")))
	stale := func() *Object {
		return &Object{fs: f, remote: "old.txt", id: "f1", dirID: "root-id", size: 5, url: "https://store1.gofile.io/download/web/f1/old.txt"}
	}
	o := stale()
	for range 2 {
		in, err := o.Open(ctx)
		require.NoError(t, err)
		require.NoError(t, in.Close())
	}
	assert.Equal(t, 1, g.hits("GET /download/web/f1/old.txt"))
	assert.Equal(t, 1, g.hits("GET /contents/f1"))

	// The file was removed
	g.reply("GET /contents/f1", http.StatusOK, fakeError("error-notFound"))
	_, err := stale().Open(ctx)
	assert.ErrorIs(t, err, fs.ErrorObjectNotFound)
	assert.Equal(t, 2, g.hits("GET /contents/f1"))
}

// Concurrent downloads of an object share the lookup of its link
func TestFakeOpenConcurrent(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply("GET /contents/f1", http.StatusOK, fakeOK(fakeFile("root-id", "f1", "a.txt")))
	g.reply("GET /download/web/f1/a.txt", http.StatusOK, "hello")
	o := &Object{fs: f, remote: "a.txt", id: "f1", dirID: "root-id", size: 5}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			in, err := o.Open(ctx, &fs.RangeOption{Start: 0, End: 1})
			if assert.NoError(t, err) {
				assert.NoError(t, in.Close())
			}
		})
	}
	wg.Wait()
	assert.Equal(t, 1, g.hits("GET /contents/f1"))
}

// Directories are renamed server-side within the same directory
func TestFakeDirMove(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false,
		fakeFolder("root-id", "d1", "dir"), fakeFolder("root-id", "d2", "other")))
	g.reply("GET /contents/d1", http.StatusOK, fakeListing("d1", false, fakeFile("d1", "f1", "a.txt")))
	g.reply("PUT /contents/d1/update", http.StatusOK, fakeOK(fakeFolder("root-id", "d1", "renamed")))
	_, err := f.List(ctx, "dir")
	require.NoError(t, err)

	assert.Equal(t, fs.ErrorDirExists, f.DirMove(ctx, f, "dir", "other"))
	assert.Equal(t, fs.ErrorCantDirMove, f.DirMove(ctx, f, "dir", "other/dir"))
	assert.Equal(t, fs.ErrorCantDirMove, f.DirMove(ctx, f, "dir", "new/dir"))
	assert.Zero(t, g.hits(fakeCreate), "directories shouldn't be made for a move which can't be done")
	assert.Equal(t, fs.ErrorDirNotFound, f.DirMove(ctx, f, "missing", "renamed"))
	assert.Zero(t, g.hits("PUT /contents/d1/update"))

	require.NoError(t, f.DirMove(ctx, f, "dir", "renamed"))
	assert.JSONEq(t, `{"attribute":"name","attributeValue":"renamed"}`, g.received("PUT /contents/d1/update")[0].body)
	_, err = f.List(ctx, "dir")
	assert.ErrorIs(t, err, fs.ErrorDirNotFound)
	entries, err := f.List(ctx, "renamed")
	require.NoError(t, err)
	assert.Equal(t, []string{"renamed/a.txt"}, entryNames(entries))
	assert.Equal(t, 1, g.hits(fakeRootListing), "the listing should be kept up to date")
}

// A directory removed outside rclone is made again when needed
func TestFakeDirRemovedElsewhere(t *testing.T) {
	ctx := context.Background()
	newRemoved := func(t *testing.T) (*Fs, *fakeGofile) {
		f, g := newFakeFs(t, time.Minute)
		g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false, fakeFolder("root-id", "d1", "dir")))
		g.reply("GET /contents/d1", http.StatusOK, fakeListing("d1", false))
		_, err := f.List(ctx, "dir")
		require.NoError(t, err)
		g.clock.Advance(time.Hour)
		g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
		g.reply("GET /contents/d1", http.StatusOK, fakeError("error-notFound"))
		g.handle(fakeCreate, func(w http.ResponseWriter, r *http.Request) {
			var request api.CreateFolderRequest
			_ = json.NewDecoder(r.Body).Decode(&request)
			if request.ParentFolderID == "d1" {
				_, _ = io.WriteString(w, fakeError("error-notFound"))
				return
			}
			_, _ = io.WriteString(w, fakeOK(fakeFolder(request.ParentFolderID, "new-"+request.FolderName, request.FolderName)))
		})
		g.handle(fakeUpload, func(w http.ResponseWriter, r *http.Request) {
			if r.FormValue("folderId") == "d1" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"data":"The destination folder does not exist","status":"error-notFound"}`)
				return
			}
			_, _ = io.WriteString(w, fakeOK(fakeFile(r.FormValue("folderId"), "f1", "a.txt")))
		})
		return f, g
	}

	t.Run("List", func(t *testing.T) {
		f, g := newRemoved(t)
		_, err := f.List(ctx, "dir")
		assert.ErrorIs(t, err, fs.ErrorDirNotFound)
		require.NoError(t, f.Mkdir(ctx, "dir"))
		assert.Equal(t, 1, g.hits(fakeCreate))
	})
	t.Run("NewObject", func(t *testing.T) {
		f, _ := newRemoved(t)
		_, err := f.NewObject(ctx, "dir/a.txt")
		assert.ErrorIs(t, err, fs.ErrorObjectNotFound)
		o, err := f.upload(ctx, "dir/a.txt")
		require.NoError(t, err)
		assert.Equal(t, "new-dir", o.dirID)
	})
	t.Run("Upload", func(t *testing.T) {
		f, _ := newRemoved(t)
		_, err := f.upload(ctx, "dir/a.txt")
		assert.True(t, fserrors.IsRetryError(err), err)
		o, err := f.upload(ctx, "dir/a.txt")
		require.NoError(t, err)
		assert.Equal(t, "new-dir", o.dirID)
	})
	t.Run("MkdirIn", func(t *testing.T) {
		f, g := newRemoved(t)
		require.NoError(t, f.Mkdir(ctx, "dir/sub"))
		id, err := f.dirCache.FindDir(ctx, "dir/sub", false)
		require.NoError(t, err)
		assert.Equal(t, "new-sub", id)
		assert.Equal(t, 2, g.hits(fakeCreate))
	})
}

// Gofile takes a modification time of 0 as not set when uploading
func TestFakeUploadEpoch(t *testing.T) {
	ctx := context.Background()
	f, g := newFakeFs(t, time.Minute)
	uploaded, updated := fakeFile("root-id", "f1", "a.txt"), fakeFile("root-id", "f1", "a.txt")
	uploaded["modTime"], updated["modTime"] = 1700000000, 0
	g.reply(fakeRootListing, http.StatusOK, fakeListing("root-id", false))
	g.reply(fakeUpload, http.StatusOK, fakeOK(uploaded))
	g.reply("PUT /contents/f1/update", http.StatusOK, fakeOK(updated))
	_, err := f.List(ctx, "")
	require.NoError(t, err)

	epoch := time.Unix(0, 0)
	src := object.NewStaticObjectInfo("a.txt", epoch, 5, true, nil, nil)
	o, err := f.PutUnchecked(ctx, strings.NewReader("hello"), src)
	require.NoError(t, err)
	assert.True(t, epoch.Equal(o.ModTime(ctx)), o.ModTime(ctx))
	assert.JSONEq(t, `{"attribute":"modTime","attributeValue":0}`, g.received("PUT /contents/f1/update")[0].body)
	o, err = f.NewObject(ctx, "a.txt")
	require.NoError(t, err)
	assert.True(t, epoch.Equal(o.ModTime(ctx)), "the cached listing should be kept up to date")
}
