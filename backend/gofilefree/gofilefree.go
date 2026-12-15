// Package gofilefree provides an interface to the Gofile
// object storage system for accounts without Premium.
//
// It uses the same API as the gofile backend, but lists content the way
// the Gofile web client does, as direct API access to listings needs a
// Premium account.
package gofilefree

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rclone/rclone/backend/gofile/api"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/rclone/rclone/fs/config/configstruct"
	"github.com/rclone/rclone/fs/fserrors"
	"github.com/rclone/rclone/fs/fshttp"
	"github.com/rclone/rclone/fs/hash"
	"github.com/rclone/rclone/lib/dircache"
	"github.com/rclone/rclone/lib/encoder"
	"github.com/rclone/rclone/lib/pacer"
	"github.com/rclone/rclone/lib/rest"
	"golang.org/x/sync/singleflight"
)

const (
	minSleep             = 10 * time.Millisecond
	maxSleep             = 20 * time.Second
	decayConstant        = 2 // bigger for slower decay, exponential
	rootURL              = "https://api.gofile.io"
	webOrigin            = "https://gofile.io"
	defaultUserAgent     = "Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0"
	defaultListChunk     = 100 // the most the web client asks for without Premium
	defaultPacerMinSleep = fs.Duration(2 * time.Second)
	defaultListingCache  = fs.Duration(time.Minute)
	// lookupRecheckAge is the age, for each page, after which a cached
	// listing which doesn't contain an item being looked up is fetched again.
	lookupRecheckAge = 30 * time.Second
	// deleteBatchSize is the most items removed with one API call.
	deleteBatchSize = 100
	// linkFrozen and linkOverloaded are the download links given to the
	// files Gofile says can't be downloaded, as it isn't always known
	// from their links.
	linkFrozen     = "frozen:"
	linkOverloaded = "overloaded:"
)

// listingGroup makes concurrent listings of the same folder share API calls
var listingGroup singleflight.Group

// Register with Fs
func init() {
	fs.Register(&fs.RegInfo{
		Name:        "gofilefree",
		Description: "Gofile (accounts without Premium)",
		NewFs:       NewFs,
		Options: []fs.Option{{
			Name: "access_token",
			Help: `API Access token

You can get this from the web control panel.`,
			Required:  true,
			Sensitive: true,
		}, {
			Name: "root_folder_id",
			Help: `ID of the root folder

Leave this blank normally, rclone will fill it in automatically.

If you want rclone to be restricted to a particular folder you can
fill it in - see the docs for more info.
`,
			Default:   "",
			Advanced:  true,
			Sensitive: true,
			Written:   true,
		}, {
			Name: "account_id",
			Help: `Account ID

Leave this blank normally, rclone will fill it in automatically.
`,
			Default:   "",
			Advanced:  true,
			Sensitive: true,
			Written:   true,
		}, {
			Name: "list_chunk",
			Help: `Number of items to list in each call

The Gofile web site lists 100 items in each call for accounts without
Premium, as bigger pages are a Premium feature. Bigger values are
accepted at the moment but may be refused in future, which would stop
listings for the rest of the run.`,
			Default:  defaultListChunk,
			Advanced: true,
		}, {
			Name: "user_agent",
			Help: `HTTP user agent

Gofile checks the website token against the user agent, so it is
sent with every request instead of the one set with --user-agent.`,
			Default:  defaultUserAgent,
			Advanced: true,
		}, {
			Name: "pacer_min_sleep",
			Help: `Minimum time to sleep between API calls

Gofile rate limits by IP address and by account, and refuses all calls
for about a minute once the limit is exceeded. Repeatedly exceeding it
may get the IP address banned.

When Gofile reports the limit was exceeded, rclone pauses API calls for
a minute and makes them less often for a while. The pause doubles each
time the limit is exceeded again straight after it, and after 4 times
in a row the calls fail instead of waiting.

This is shared by all the gofilefree remotes in use, including those of
other rclone processes using the same cache directory, the largest
value wins. Uploads and downloads are not limited by it, but they pause
in the same way if Gofile rate limits them.`,
			Default:  defaultPacerMinSleep,
			Advanced: true,
		}, {
			Name: "listing_cache_time",
			Help: `How long to cache folder listings

Listing a folder needs API calls, which Gofile rate limits heavily, so
listings are cached and kept up to date with the changes rclone makes.

Changes made outside rclone show up in listings once the cached listing
expires. Looking up a file or directory which isn't in a cached listing
fetched more than 30 seconds ago (for each call the listing took) reads
the listing again, so files added outside rclone aren't duplicated.
Removing a directory always asks Gofile whether it is empty.

The usage rclone about shows is cached for the same time.

Set to 0 to disable the cache.`,
			Default:  defaultListingCache,
			Advanced: true,
		}, {
			Name:     config.ConfigEncoding,
			Help:     config.ConfigEncodingHelp,
			Advanced: true,
			Default: (encoder.Display | // Slash Control Delete Dot
				encoder.EncodeDoubleQuote |
				encoder.EncodeAsterisk |
				encoder.EncodeColon |
				encoder.EncodeLtGt |
				encoder.EncodeQuestion |
				encoder.EncodeBackSlash |
				encoder.EncodePipe |
				encoder.EncodeExclamation |
				encoder.EncodeLeftPeriod |
				encoder.EncodeRightPeriod |
				encoder.EncodeInvalidUtf8),
		}},
	})
}

// Options defines the configuration for this backend
type Options struct {
	AccessToken      string               `config:"access_token"`
	RootFolderID     string               `config:"root_folder_id"`
	AccountID        string               `config:"account_id"`
	ListChunk        int                  `config:"list_chunk"`
	UserAgent        string               `config:"user_agent"`
	PacerMinSleep    fs.Duration          `config:"pacer_min_sleep"`
	ListingCacheTime fs.Duration          `config:"listing_cache_time"`
	Enc              encoder.MultiEncoder `config:"encoding"`
}

// Fs represents a remote gofile
type Fs struct {
	name      string             // name of this remote
	root      string             // the path we are working on
	opt       Options            // parsed options
	features  *fs.Features       // optional features
	client    *http.Client       // the http client
	srv       *rest.Client       // the connection to the server
	dirCache  *dircache.DirCache // Map of directory path to directory id
	pacer     *fs.Pacer          // pacer for API calls
	userAgent string             // user agent sent with every request
	deletes   *deleteQueue       // items waiting to be removed
	usage     *usageCache        // usage returned by About
}

// deleteRequest is an item waiting to be removed
type deleteRequest struct {
	id    string
	dirID string        // folder the item is in, "" if not known or the item is a folder
	done  chan struct{} // closed once err is set
	err   error
}

// deleteQueue collects the items to remove so they share API calls,
// which accept a list of IDs.
type deleteQueue struct {
	mu      sync.Mutex
	waiting []*deleteRequest
	running bool // set while a goroutine is removing the items
}

// usageCache caches the account info About returns the usage from
type usageCache struct {
	mu      sync.Mutex
	account *api.AccountsGet // nil if not cached
	expires time.Time
	changes int // number of changes rclone made to what the account stores
}

// changed forgets the cached usage as rclone changed what the account stores
func (c *usageCache) changed() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.account = nil
	c.changes++
}

// Object describes a gofile object
//
// The full set of metadata will always be present
type Object struct {
	fs       *Fs       // what this object is part of
	remote   string    // The remote path
	size     int64     // size of the object
	modTime  time.Time // modification time of the object
	id       string    // ID of the object
	dirID    string    // ID of the object's directory
	mimeType string    // mime type of the object
	md5      string    // MD5 of the object content
	url      string    // where to download this object
}

// Directory describes a gofile directory
type Directory struct {
	Object
	items int64 // number of items in the directory
}

// ------------------------------------------------------------

// Name of the remote (as passed into NewFs)
func (f *Fs) Name() string {
	return f.name
}

// Root of the remote (as passed into NewFs)
func (f *Fs) Root() string {
	return f.root
}

// String converts this Fs to a string
func (f *Fs) String() string {
	return fmt.Sprintf("gofilefree root '%s'", f.root)
}

// Features returns the optional features of this Fs
func (f *Fs) Features() *fs.Features {
	return f.features
}

// parsePath parses a gofile 'url'
func parsePath(path string) (root string) {
	root = strings.Trim(path, "/")
	return
}

// retryErrorCodes is a slice of error codes that we will retry
var retryErrorCodes = []int{
	429, // Too Many Requests.
	500, // Internal Server Error
	502, // Bad Gateway
	503, // Service Unavailable
	504, // Gateway Timeout
	509, // Bandwidth Limit Exceeded
}

// Return true if the api error has the status given
func isAPIErr(err error, status string) bool {
	if apiErr, ok := errors.AsType[api.Error](err); ok {
		return apiErr.Status == status
	}
	return false
}

// shouldRetry returns a boolean as to whether this resp and err
// deserve to be retried.  It returns the err as a convenience
func shouldRetry(ctx context.Context, resp *http.Response, err error) (bool, error) {
	if fserrors.ContextError(ctx, &err) {
		return false, err
	}
	if isRateLimited(resp, err) {
		// API calls are delayed by apiThrottle
		return true, err
	}
	return fserrors.ShouldRetry(err) || fserrors.ShouldRetryHTTP(resp, retryErrorCodes), err
}

// isRateLimited returns true if the call was refused by the rate limiter
func isRateLimited(resp *http.Response, err error) bool {
	return isAPIErr(err, "error-rateLimit") || (resp != nil && resp.StatusCode == http.StatusTooManyRequests)
}

// refused returns true if resp and err are Gofile refusing a call,
// which therefore changed nothing. resp may be nil.
func refused(resp *http.Response, err error) bool {
	if resp != nil && resp.StatusCode >= 500 {
		return false
	}
	if isRateLimited(resp, err) {
		return true
	}
	apiErr, ok := errors.AsType[api.Error](err)
	return ok && strings.HasPrefix(apiErr.Status, "error-")
}

// limitError makes err fatal if it is Gofile refusing to store more, as
// it would refuse everything else too.
func limitError(err error) error {
	if isAPIErr(err, "error-limits") {
		return fserrors.FatalError(fmt.Errorf("the account reached a limit of Gofile, which is 10,000 files and folders without Premium: %w", err))
	}
	return err
}

// retryAfter returns how long Gofile asked to wait before the next
// call, or 0 if it didn't.
func retryAfter(resp *http.Response) time.Duration {
	if resp == nil {
		return 0
	}
	header := resp.Header.Get("Retry-After")
	if seconds, err := strconv.Atoi(header); err == nil {
		return time.Duration(max(seconds, 0)) * time.Second
	}
	if date, err := http.ParseTime(header); err == nil {
		return max(time.Until(date), 0)
	}
	return 0
}

// recordCall tells t how the call which returned resp and err went.
func recordCall(ctx context.Context, t *throttle, resp *http.Response, err error) {
	switch {
	case isRateLimited(resp, err):
		t.rateLimited(retryAfter(resp))
	case resp == nil:
		// Giving up on a call says nothing about Gofile
		if err != nil && ctx.Err() == nil {
			t.failed()
		}
	case resp.StatusCode < 500:
		t.succeeded()
	}
}

// statusResponse is implemented by the responses of the API
type statusResponse interface {
	Err(err error) error
}

// call calls the API with CallJSON without waiting for apiThrottle.
//
// Gofile reports some errors with a successful HTTP status, so the
// status of the response is returned as an error.
func (f *Fs) call(ctx context.Context, opts *rest.Opts, request any, response statusResponse) (*http.Response, error) {
	resp, err := f.srv.CallJSON(ctx, opts, request, response)
	err = response.Err(err)
	recordCall(ctx, apiThrottle, resp, err)
	return resp, err
}

// callAPI calls the API with call once apiThrottle allows it
func (f *Fs) callAPI(ctx context.Context, opts *rest.Opts, request any, response statusResponse) (*http.Response, error) {
	if err := apiThrottle.wait(ctx); err != nil {
		return nil, err
	}
	return f.call(ctx, opts, request, response)
}

// change calls the API with callAPI to change something in the folder
// dirID, which is "" if not known, retrying if needed.
//
// What is cached about the folder is forgotten if the calls failed and
// one of them may have changed it without saying so.
//
// made is for the changes which mustn't be made twice, nil otherwise.
// It is called before trying again after such a call, and returns true
// if it found the change was made, having set response.
func (f *Fs) change(ctx context.Context, dirID string, opts *rest.Opts, request any, response statusResponse, made func() (bool, error)) error {
	unknown := false
	err := f.pacer.Call(func() (bool, error) {
		if unknown && made != nil {
			// What is cached doesn't have what the call did
			listings.invalidate(dirID)
			found, err := made()
			if found || err != nil {
				return false, err
			}
			unknown = false
		}
		if err := apiThrottle.wait(ctx); err != nil {
			return false, err
		}
		resp, err := f.call(ctx, opts, request, response)
		unknown = unknown || (err != nil && !refused(resp, err))
		return shouldRetry(ctx, resp, err)
	})
	if err != nil && unknown {
		listings.invalidate(dirID)
	}
	return err
}

// contents decodes the response to getContents into an api.Contents,
// replacing the links of the files Gofile says can't be downloaded
// with linkFrozen or linkOverloaded.
type contents struct {
	*api.Contents
}

// noDownload is why an item can't be downloaded. The values are read
// as the web client does, which only checks whether they are set.
type noDownload struct {
	IsFrozen   any `json:"isFrozen"`
	Overloaded any `json:"overloaded"`
}

// link returns the link to use for an item whose link is link.
func (n noDownload) link(link string) string {
	isSet := func(value any) bool {
		return value != nil && value != false && value != 0.0 && value != ""
	}
	switch {
	case isSet(n.IsFrozen):
		return linkFrozen
	case isSet(n.Overloaded):
		return linkOverloaded
	}
	return link
}

// UnmarshalJSON decodes data into c
func (c contents) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, c.Contents); err != nil {
		return err
	}
	var state struct {
		Data struct {
			noDownload
			Children map[string]noDownload `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	c.Data.Link = state.Data.link(c.Data.Link)
	for id, child := range c.Data.Children {
		if child != nil {
			child.Link = state.Data.Children[id].link(child.Link)
		}
	}
	return nil
}

// getContents calls GET /contents/{id} signed with the website token
// as the Gofile web client does.
//
// Only the parameters the web client sends should be used: the
// Premium only ones (eg maxdepth) and contentFilter seem to trip the
// rate limiter much sooner.
//
// Gofile answers error-notPremium or error-wrongToken when it doesn't
// accept the token. This stops any further listings rather than risk
// the IP being banned.
func (f *Fs) getContents(ctx context.Context, id string, params url.Values, result *api.Contents, retryNotFound bool) error {
	params.Set("sortField", "name")
	params.Set("sortDirection", "1")
	opts := rest.Opts{
		Method:     "GET",
		Path:       "/contents/" + id,
		Parameters: params,
	}
	err := f.pacer.Call(func() (bool, error) {
		err := apiThrottle.wait(ctx)
		if err != nil {
			return false, err
		}
		// Sign each attempt just before sending as the token depends on the time
		wt, err := signer.token(ctx, f.client, f.userAgent, f.opt.AccessToken)
		if err != nil {
			return false, err
		}
		opts.ExtraHeaders = map[string]string{
			"X-Website-Token": wt,
			"X-BL":            wtLanguage,
			"Origin":          webOrigin,
			"Referer":         webOrigin + "/",
		}
		*result = api.Contents{}
		resp, err := f.call(ctx, &opts, nil, &contents{result})
		if isAPIErr(err, "error-notPremium") || isAPIErr(err, "error-wrongToken") {
			return false, signer.reject(err)
		}
		// Retry not found errors - when looking for an ID it should really exist
		if retryNotFound && isAPIErr(err, "error-notFound") {
			return true, err
		}
		return shouldRetry(ctx, resp, err)
	})
	return err
}

// readMetaDataForPath reads the metadata from the path
func (f *Fs) readMetaDataForPath(ctx context.Context, path string) (info *api.Item, err error) {
	// defer log.Trace(f, "path=%q", path)("info=%+v, err=%v", &info, &err)
	leaf, directoryID, err := f.dirCache.FindPath(ctx, path, false)
	if err != nil {
		if err == fs.ErrorDirNotFound {
			return nil, fs.ErrorObjectNotFound
		}
		return nil, err
	}

	found, err := f.findInDir(ctx, directoryID, false, true, func(item *api.Item) bool {
		if item.Name == leaf {
			info = item
			return true
		}
		return false
	})
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fs.ErrorObjectNotFound
	}
	return info, nil
}

// readMetaDataForID reads the metadata for the ID given
func (f *Fs) readMetaDataForID(ctx context.Context, id string) (info *api.Item, err error) {
	params := url.Values{
		"page":     {"1"},
		"pageSize": {"1"}, // not interested in children so just ask for 1
	}
	var result api.Contents
	err = f.getContents(ctx, id, params, &result, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get item info: %w", err)
	}
	return &result.Data.Item, nil
}

// errorHandler parses a non 2xx error response into an error
func errorHandler(resp *http.Response) error {
	body, err := rest.ReadBody(resp)
	if err != nil {
		fs.Debugf(nil, "Couldn't read error out of body: %v", err)
		body = nil
	}
	// Decode error response if there was one - they can be blank
	var errResponse api.Error
	if len(body) > 0 {
		err = json.Unmarshal(body, &errResponse)
		if err != nil {
			fs.Debugf(nil, "Couldn't decode error response: %v", err)
		}
	}
	if errResponse.Status == "" {
		errResponse.Status = fmt.Sprintf("%s (%d): %s", resp.Status, resp.StatusCode, string(body))
	}
	return errResponse
}

// NewFs constructs an Fs from the path, container:path
func NewFs(ctx context.Context, name, root string, m configmap.Mapper) (fs.Fs, error) {
	// Parse config into Options struct
	opt := new(Options)
	err := configstruct.Set(m, opt)
	if err != nil {
		return nil, err
	}
	if opt.AccessToken == "" {
		return nil, errors.New("access_token not set")
	}
	if opt.UserAgent == "" {
		return nil, errors.New("user_agent not set")
	}
	if opt.ListChunk < 1 {
		return nil, errors.New("list_chunk must be at least 1")
	}

	root = parsePath(root)

	// The website token is computed from the user agent so it must be
	// the one the server sees.
	clientCtx, ci := fs.AddConfig(ctx)
	ci.UserAgent = opt.UserAgent
	userAgent := opt.UserAgent
	for _, header := range ci.Headers {
		if strings.EqualFold(header.Key, "User-Agent") {
			userAgent = header.Value
		}
	}
	client := fshttp.NewClient(clientCtx)
	initShared()
	apiThrottle.setMinInterval(time.Duration(opt.PacerMinSleep))

	f := &Fs{
		name:      name,
		root:      root,
		opt:       *opt,
		client:    client,
		srv:       rest.NewClient(client).SetRoot(rootURL),
		pacer:     fs.NewPacer(ctx, pacer.NewDefault(pacer.MinSleep(minSleep), pacer.MaxSleep(maxSleep), pacer.DecayConstant(decayConstant))),
		userAgent: userAgent,
		deletes:   new(deleteQueue),
		usage:     new(usageCache),
	}
	f.features = (&fs.Features{
		CaseInsensitive:          false,
		CanHaveEmptyDirectories:  true,
		DuplicateFiles:           true,
		ReadMimeType:             true,
		WriteMimeType:            false,
		WriteDirSetModTime:       true,
		DirModTimeUpdatesOnWrite: true,
	}).Fill(ctx, f)
	f.srv.SetErrorHandler(errorHandler)
	f.srv.SetHeader("Authorization", "Bearer "+f.opt.AccessToken)

	// Read account ID if not present
	err = f.readAccountID(ctx, m)
	if err != nil {
		return nil, err
	}

	// Read Root Folder ID if not present
	err = f.readRootFolderID(ctx, m)
	if err != nil {
		return nil, err
	}

	// Get rootFolderID
	rootID := f.opt.RootFolderID
	f.dirCache = dircache.New(root, rootID, f)

	// Find the current root
	err = f.dirCache.FindRoot(ctx, false)
	if err != nil {
		// Assume it is a file
		newRoot, remote := dircache.SplitPath(root)
		tempF := *f
		tempF.dirCache = dircache.New(newRoot, rootID, &tempF)
		tempF.root = newRoot
		// Make new Fs which is the parent
		err = tempF.dirCache.FindRoot(ctx, false)
		if err != nil {
			// No root so return old f
			return f, nil
		}
		_, err := tempF.newObjectWithInfo(ctx, remote, nil)
		if err != nil {
			if err == fs.ErrorObjectNotFound {
				// File doesn't exist so return old f
				return f, nil
			}
			return nil, err
		}
		f.features.Fill(ctx, &tempF)
		// XXX: update the old f here instead of returning tempF, since
		// `features` were already filled with functions having *f as a receiver.
		// See https://github.com/rclone/rclone/issues/2182
		f.dirCache = tempF.dirCache
		f.root = tempF.root
		// return an error with an fs which points to the parent
		return f, fs.ErrorIsFile
	}
	return f, nil
}

// Read the AccountID into f.opt if not set and cache in the config file as account_id
//
// It is saved in the shared state too as not every config can be written to.
func (f *Fs) readAccountID(ctx context.Context, m configmap.Mapper) (err error) {
	if f.opt.AccountID != "" {
		return nil
	}
	if f.opt.AccountID = shared.account(f.opt.AccessToken).ID; f.opt.AccountID != "" {
		m.Set("account_id", f.opt.AccountID)
		return nil
	}
	opts := rest.Opts{
		Method: "GET",
		Path:   "/accounts/getid",
	}
	var result api.AccountsGetID
	var resp *http.Response
	err = f.pacer.Call(func() (bool, error) {
		resp, err = f.callAPI(ctx, &opts, nil, &result)
		return shouldRetry(ctx, resp, err)
	})
	if err = result.Err(err); err != nil {
		return fmt.Errorf("failed to read account ID: %w", err)
	}
	f.opt.AccountID = result.Data.ID
	m.Set("account_id", f.opt.AccountID)
	shared.setAccount(f.opt.AccessToken, func(account *savedAccount) {
		account.ID = f.opt.AccountID
	})
	return nil
}

// Read the Accounts info
func (f *Fs) getAccounts(ctx context.Context) (result *api.AccountsGet, err error) {
	opts := rest.Opts{
		Method: "GET",
		Path:   "/accounts/" + f.opt.AccountID,
	}
	result = new(api.AccountsGet)
	var resp *http.Response
	err = f.pacer.Call(func() (bool, error) {
		resp, err = f.callAPI(ctx, &opts, nil, result)
		return shouldRetry(ctx, resp, err)
	})
	if err = result.Err(err); err != nil {
		return nil, fmt.Errorf("failed to read account info: %w", err)
	}
	return result, nil
}

// Read the RootFolderID into f.opt if not set and cache in the config file as root_folder_id
//
// It is saved in the shared state too as not every config can be written to.
func (f *Fs) readRootFolderID(ctx context.Context, m configmap.Mapper) (err error) {
	if f.opt.RootFolderID != "" {
		return nil
	}
	if f.opt.RootFolderID = shared.account(f.opt.AccessToken).RootFolder; f.opt.RootFolderID != "" {
		m.Set("root_folder_id", f.opt.RootFolderID)
		return nil
	}
	result, err := f.getAccounts(ctx)
	if err != nil {
		return err
	}
	f.opt.RootFolderID = result.Data.RootFolder
	m.Set("root_folder_id", f.opt.RootFolderID)
	shared.setAccount(f.opt.AccessToken, func(account *savedAccount) {
		account.RootFolder = f.opt.RootFolderID
	})
	return nil
}

// Return an Object from a path
//
// If it can't be found it returns the error fs.ErrorObjectNotFound.
func (f *Fs) newObjectWithInfo(ctx context.Context, remote string, info *api.Item) (fs.Object, error) {
	o := &Object{
		fs:     f,
		remote: remote,
	}
	var err error
	if info != nil {
		// Set info
		err = o.setMetaData(info)
	} else {
		err = o.readMetaData(ctx) // reads info and meta, returning an error
	}
	if err != nil {
		return nil, err
	}
	return o, nil
}

// NewObject finds the Object at remote.  If it can't be found
// it returns the error fs.ErrorObjectNotFound.
func (f *Fs) NewObject(ctx context.Context, remote string) (fs.Object, error) {
	return f.newObjectWithInfo(ctx, remote, nil)
}

// FindLeaf finds a directory of name leaf in the folder with ID pathID
func (f *Fs) FindLeaf(ctx context.Context, pathID, leaf string) (pathIDOut string, found bool, err error) {
	// Find the leaf in pathID
	found, err = f.findInDir(ctx, pathID, true, false, func(item *api.Item) bool {
		if item.Name == leaf {
			pathIDOut = item.ID
			return true
		}
		return false
	})
	return pathIDOut, found, err
}

// createDir makes a directory with pathID as parent and name leaf and modTime
func (f *Fs) createDir(ctx context.Context, pathID, leaf string, modTime time.Time) (item *api.Item, err error) {
	var result api.CreateFolderResponse
	opts := rest.Opts{
		Method: "POST",
		Path:   "/contents/createFolder",
	}
	mkdir := api.CreateFolderRequest{
		FolderName:     f.opt.Enc.FromStandardName(leaf),
		ParentFolderID: pathID,
		ModTime:        api.ToNativeTime(modTime),
	}
	// Gofile makes another folder with the same name if asked again, so
	// look for the folder a call may have made without saying so
	found := false
	err = f.change(ctx, pathID, &opts, &mkdir, &result, func() (bool, error) {
		var err error
		found, err = f.listAll(ctx, pathID, true, false, func(item *api.Item) bool {
			if item.Name != leaf {
				return false
			}
			result.Data = *item
			return true
		})
		return found, err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create folder: %w", limitError(err))
	}
	f.usage.changed()
	if found {
		// It may be a folder made outside rclone, with something in
		return &result.Data, nil
	}
	listings.add(pathID, &result.Data)
	// The new folder is empty so it doesn't need listing
	listings.put(result.Data.ID, pathID, nil, 1, time.Duration(f.opt.ListingCacheTime), listings.generation(result.Data.ID))
	return &result.Data, nil
}

// CreateDir makes a directory with pathID as parent and name leaf
func (f *Fs) CreateDir(ctx context.Context, pathID, leaf string) (newID string, err error) {
	item, err := f.createDir(ctx, pathID, leaf, time.Now())
	if err != nil {
		return "", err
	}
	return item.ID, nil
}

// User function to process a File item from listAll
//
// Should return true to finish processing
type listAllFn func(*api.Item) bool

// fetchListing reads the whole listing of dirID from the API, using
// the listing cache if possible.
//
// The items returned are a copy which can be modified.
func (f *Fs) fetchListing(ctx context.Context, dirID string) (items []api.Item, err error) {
	ttl := time.Duration(f.opt.ListingCacheTime)
	if ttl > 0 {
		if items, ok := listings.get(dirID); ok {
			return items, nil
		}
	}
	// Concurrent listings of the same folder share one set of API calls,
	// unless something which may be missing from the one being fetched
	// changed since it started
	start := listings.generation(dirID)
	key := fmt.Sprintf("%s/%d/%d", dirID, start.gen, start.dirGen)
	results := listingGroup.DoChan(key, func() (any, error) {
		// The listing carries on if the caller which started it gives up
		// as other callers may be sharing it
		ctx := context.WithoutCancel(ctx)
		gen, done := listings.fetching(dirID)
		defer done()
		var items []api.Item
		var parentID string
		params := url.Values{}
		page := 1
		for ; ; page++ {
			params.Set("page", strconv.Itoa(page))
			params.Set("pageSize", strconv.Itoa(f.opt.ListChunk))
			var result api.Contents
			err := f.getContents(ctx, dirID, params, &result, false)
			if err != nil {
				return nil, err
			}
			parentID = result.Data.ParentFolder
			for _, item := range result.Data.Children {
				items = append(items, *item)
			}
			// An empty page is the end whatever Gofile says, so a
			// listing can't go on for ever
			if !result.Metadata.HasNextPage || len(result.Data.Children) == 0 {
				break
			}
		}
		return listings.fetched(dirID, parentID, items, page, ttl, gen), nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-results:
		if result.Err != nil {
			return nil, result.Err
		}
		return append([]api.Item(nil), result.Val.([]api.Item)...), nil
	}
}

// Lists the directory required calling the user function on each item found
//
// If the user fn ever returns true then it early exits with found = true
func (f *Fs) listAll(ctx context.Context, dirID string, directoriesOnly bool, filesOnly bool, fn listAllFn) (found bool, err error) {
	items, err := f.fetchListing(ctx, dirID)
	if err != nil {
		if isAPIErr(err, "error-notFound") {
			return false, fs.ErrorDirNotFound
		}
		return false, fmt.Errorf("couldn't list files: %w", err)
	}
	for i := range items {
		item := &items[i]
		if item.Type == api.ItemTypeFolder {
			if filesOnly {
				continue
			}
		} else if item.Type == api.ItemTypeFile {
			if directoriesOnly {
				continue
			}
		} else {
			fs.Debugf(f, "Ignoring %q - unknown type %q", item.Name, item.Type)
			continue
		}
		item.Name = f.opt.Enc.ToStandardName(item.Name)
		if fn(item) {
			return true, nil
		}
	}
	return false, nil
}

// findInDir looks for an item in dirID with listAll.
//
// If it isn't found in a cached listing older than lookupRecheckAge for
// each page, the listing is fetched again, so items added outside rclone
// are found before they are duplicated. Big listings are rechecked less
// often to limit the API calls they use.
func (f *Fs) findInDir(ctx context.Context, dirID string, directoriesOnly bool, filesOnly bool, fn listAllFn) (found bool, err error) {
	old := f.opt.ListingCacheTime > 0 && listings.recheckDue(dirID, lookupRecheckAge)
	found, err = f.listAll(ctx, dirID, directoriesOnly, filesOnly, fn)
	if found || err != nil || !old {
		return found, err
	}
	// Only a listing which is still old is removed, so concurrent
	// lookups share the new one
	listings.expire(dirID, lookupRecheckAge)
	return f.listAll(ctx, dirID, directoriesOnly, filesOnly, fn)
}

// Convert a list item into a DirEntry
func (f *Fs) itemToDirEntry(ctx context.Context, remote string, info *api.Item) (entry fs.DirEntry, err error) {
	if info.Type == api.ItemTypeFolder {
		// cache the directory ID for later lookups
		f.dirCache.Put(remote, info.ID)
		d := &Directory{
			Object: Object{
				fs:     f,
				remote: remote,
			},
			items: int64(info.ChildrenCount),
		}
		d.setMetaDataAny(info)
		entry = d
	} else if info.Type == api.ItemTypeFile {
		entry, err = f.newObjectWithInfo(ctx, remote, info)
		if err != nil {
			return nil, err
		}
	}
	return entry, nil
}

// List the objects and directories in dir into entries.  The
// entries can be returned in any order but should be for a
// complete directory.
//
// dir should be "" to list the root, and should not have
// trailing slashes.
//
// This should return ErrDirNotFound if the directory isn't
// found.
func (f *Fs) List(ctx context.Context, dir string) (entries fs.DirEntries, err error) {
	directoryID, err := f.dirCache.FindDir(ctx, dir, false)
	if err != nil {
		return nil, err
	}
	var iErr error
	_, err = f.listAll(ctx, directoryID, false, false, func(info *api.Item) bool {
		remote := path.Join(dir, info.Name)
		entry, err := f.itemToDirEntry(ctx, remote, info)
		if err != nil {
			iErr = err
			return true
		}
		entries = append(entries, entry)
		return false
	})
	if err != nil {
		return nil, err
	}
	if iErr != nil {
		return nil, iErr
	}
	return entries, nil
}

// Put the object
//
// Copy the reader in to the new object which is returned.
//
// The new object may have been created if an error is returned
func (f *Fs) Put(ctx context.Context, in io.Reader, src fs.ObjectInfo, options ...fs.OpenOption) (fs.Object, error) {
	existingObj, err := f.NewObject(ctx, src.Remote())
	switch err {
	case nil:
		return existingObj, existingObj.Update(ctx, in, src, options...)
	case fs.ErrorObjectNotFound:
		// Not found so create it
		return f.PutUnchecked(ctx, in, src, options...)
	default:
		return nil, err
	}
}

// PutStream uploads to the remote path with the modTime given of indeterminate size
func (f *Fs) PutStream(ctx context.Context, in io.Reader, src fs.ObjectInfo, options ...fs.OpenOption) (fs.Object, error) {
	return f.Put(ctx, in, src, options...)
}

// PutUnchecked the object into the container
//
// This will produce a duplicate if the object already exists.
//
// Copy the reader in to the new object which is returned.
//
// The new object may have been created if an error is returned
func (f *Fs) PutUnchecked(ctx context.Context, in io.Reader, src fs.ObjectInfo, options ...fs.OpenOption) (fs.Object, error) {
	o := &Object{
		fs:     f,
		remote: src.Remote(),
	}
	return o, o.Update(ctx, in, src, options...)
}

// Mkdir creates the container if it doesn't exist
func (f *Fs) Mkdir(ctx context.Context, dir string) error {
	_, err := f.dirCache.FindDir(ctx, dir, true)
	return err
}

// DirSetModTime sets the directory modtime for dir
func (f *Fs) DirSetModTime(ctx context.Context, dir string, modTime time.Time) error {
	dirID, err := f.dirCache.FindDir(ctx, dir, false)
	if err != nil {
		return err
	}
	_, err = f.setModTime(ctx, "", dirID, modTime)
	return err
}

// deleteObject removes an item by ID, sharing the API call with the
// other items being removed at the same time.
//
// dirID is the folder the item is in. Pass "" if it isn't known or if
// the item is a folder.
func (f *Fs) deleteObject(ctx context.Context, dirID, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	req := &deleteRequest{id: id, dirID: dirID, done: make(chan struct{})}
	q := f.deletes
	q.mu.Lock()
	q.waiting = append(q.waiting, req)
	start := !q.running
	q.running = true
	q.mu.Unlock()
	if start {
		// Not cancelled with ctx as it removes the items of other callers too
		go f.runDeletes(context.WithoutCancel(ctx))
	}
	select {
	case <-req.done:
	case <-ctx.Done():
		q.mu.Lock()
		i := slices.Index(q.waiting, req)
		if i >= 0 {
			q.waiting = slices.Delete(q.waiting, i, i+1)
		}
		q.mu.Unlock()
		if i >= 0 {
			return ctx.Err()
		}
		// Too late to stop it being removed
		<-req.done
	}
	return req.err
}

// runDeletes removes the items in the queue until it is empty.
func (f *Fs) runDeletes(ctx context.Context) {
	q := f.deletes
	for {
		q.mu.Lock()
		if len(q.waiting) == 0 {
			q.running = false
			q.mu.Unlock()
			return
		}
		q.mu.Unlock()
		// The items queued while waiting share the call
		waitErr := apiThrottle.wait(ctx)
		q.mu.Lock()
		n := min(len(q.waiting), deleteBatchSize)
		batch := slices.Clone(q.waiting[:n])
		q.waiting = slices.Delete(q.waiting, 0, n)
		q.mu.Unlock()
		if len(batch) > 0 {
			f.deleteBatch(ctx, batch, waitErr, false)
		}
	}
}

// deleteBatch removes the items in batch with one API call and tells
// their callers how it went.
//
// apiThrottle must have been waited for, returning waitErr. unknown is
// set if an earlier call may have removed the items without saying so.
func (f *Fs) deleteBatch(ctx context.Context, batch []*deleteRequest, waitErr error, unknown bool) {
	ids := make([]string, len(batch))
	for i, req := range batch {
		ids[i] = req.id
	}
	opts := rest.Opts{
		Method: "DELETE",
		Path:   "/contents/",
	}
	request := api.DeleteRequest{
		ContentsID: strings.Join(ids, ","),
	}
	var result api.DeleteResponse
	err := waitErr
	if err == nil {
		waited := true
		err = f.pacer.Call(func() (bool, error) {
			if !waited {
				if err := apiThrottle.wait(ctx); err != nil {
					return false, err
				}
			}
			waited = false
			result = api.DeleteResponse{}
			resp, err := f.call(ctx, &opts, &request, &result)
			unknown = unknown || (err != nil && !refused(resp, err))
			return shouldRetry(ctx, resp, err)
		})
	}
	if len(batch) > 1 && refused(nil, err) && !isRateLimited(nil, err) {
		// Gofile doesn't say which item the error is about, nor whether
		// it removed the others
		unknown = true
		if isAPIErr(err, "error-notFound") {
			for _, req := range batch {
				f.deleteBatch(ctx, []*deleteRequest{req}, apiThrottle.wait(ctx), true)
			}
			return
		}
	}
	// An error for an ID which wasn't asked for could be about any item
	var stray error
	for id, status := range result.Data {
		if status.IsError() && !slices.Contains(ids, id) {
			stray = status
		}
	}
	for _, req := range batch {
		itemErr := err
		if itemErr == nil {
			if status, ok := result.Data[req.id]; ok {
				itemErr = status.Err(nil)
			} else {
				itemErr = stray
			}
		}
		notFound := isAPIErr(itemErr, "error-notFound")
		if notFound && unknown {
			// An earlier try removed it
			itemErr = nil
		}
		switch {
		case itemErr == nil:
			f.usage.changed()
			listings.remove(req.dirID, req.id)
		case notFound:
			listings.remove(req.dirID, req.id)
		case unknown:
			// Don't know what state the item is in
			listings.invalidate(req.dirID)
		}
		if itemErr != nil {
			itemErr = fmt.Errorf("failed to delete item: %w", itemErr)
		}
		req.err = itemErr
		close(req.done)
	}
}

// purgeCheck removes the root directory, if check is set then it
// refuses to do so if it has anything in
func (f *Fs) purgeCheck(ctx context.Context, dir string, check bool) error {
	root := path.Join(f.root, dir)
	if root == "" {
		return errors.New("can't purge root directory")
	}
	dc := f.dirCache
	rootID, err := dc.FindDir(ctx, dir, false)
	if err != nil {
		return err
	}

	// Check to see if there is contents in the directory
	if check {
		// Something may have been added outside rclone since the listing
		// was cached so ask Gofile, for one item as that is enough to know
		var result api.Contents
		err := f.getContents(ctx, rootID, url.Values{"page": {"1"}, "pageSize": {"1"}}, &result, false)
		if isAPIErr(err, "error-notFound") {
			return fs.ErrorDirNotFound
		}
		if err != nil {
			return fmt.Errorf("couldn't list files: %w", err)
		}
		if len(result.Data.Children) > 0 {
			return fs.ErrorDirectoryNotEmpty
		}
	}

	// Delete the directory
	err = f.deleteObject(ctx, "", rootID)
	if err != nil {
		return err
	}

	f.dirCache.FlushDir(dir)
	return nil
}

// Rmdir deletes the root folder
//
// Returns an error if it isn't empty
func (f *Fs) Rmdir(ctx context.Context, dir string) error {
	return f.purgeCheck(ctx, dir, true)
}

// Precision return the precision of this Fs
func (f *Fs) Precision() time.Duration {
	return time.Second
}

// Purge deletes all the files and the container
//
// Optional interface: Only implement this if you have a way of
// deleting all the files quicker than just running Remove() on the
// result of List()
func (f *Fs) Purge(ctx context.Context, dir string) error {
	return f.purgeCheck(ctx, dir, false)
}

// About gets quota information
//
// It is cached for the listing cache time unless rclone changes what
// the account stores.
func (f *Fs) About(ctx context.Context) (usage *fs.Usage, err error) {
	c := f.usage
	c.mu.Lock()
	result, changes := c.account, c.changes
	if !time.Now().Before(c.expires) {
		result = nil
	}
	c.mu.Unlock()
	if result == nil {
		result, err = f.getAccounts(ctx)
		if err != nil {
			return nil, err
		}
		c.mu.Lock()
		// What was read may not include a change made meanwhile
		if changes == c.changes {
			c.account, c.expires = result, time.Now().Add(time.Duration(f.opt.ListingCacheTime))
		}
		c.mu.Unlock()
	}
	used := result.Data.StatsCurrent.Storage
	files := result.Data.StatsCurrent.FileCount
	usage = &fs.Usage{
		Used:    fs.NewUsageValue(used),  // bytes in use
		Objects: fs.NewUsageValue(files), // total objects
	}
	// Accounts without Premium have no storage limit
	if total := result.Data.SubscriptionLimitStorage; total > 0 {
		usage.Total = fs.NewUsageValue(total)
		usage.Free = fs.NewUsageValue(total - used)
	}
	return usage, nil
}

// patch an attribute on the object id to value
//
// dirID is the folder the object is in, or "" if not known.
func (f *Fs) patch(ctx context.Context, dirID, id, attribute string, value any) (item *api.Item, err error) {
	var request = api.UpdateItemRequest{
		Attribute: attribute,
		Value:     value,
	}
	var result api.UpdateItemResponse
	opts := rest.Opts{
		Method: "PUT",
		Path:   "/contents/" + id + "/update",
	}
	err = f.change(ctx, dirID, &opts, &request, &result, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to patch item %q to %v: %w", attribute, value, err)
	}
	listings.update(cmp.Or(dirID, result.Data.ParentFolder), id, func(item *api.Item) {
		if result.Data.Name != "" && result.Data.Name != item.Name {
			item.Name = result.Data.Name
			// The link has the name in it
			item.Link = result.Data.Link
		}
		if result.Data.ModTime != 0 {
			item.ModTime = result.Data.ModTime
		}
	})
	return &result.Data, nil
}

// rename the file or folder id in the folder dirID
func (f *Fs) rename(ctx context.Context, dirID, id, newLeaf string) (item *api.Item, err error) {
	return f.patch(ctx, dirID, id, "name", f.opt.Enc.FromStandardName(newLeaf))
}

// setModTime sets the modification time of the file or folder id in
// the folder dirID, which is "" if not known
func (f *Fs) setModTime(ctx context.Context, dirID, id string, modTime time.Time) (item *api.Item, err error) {
	return f.patch(ctx, dirID, id, "modTime", api.ToNativeTime(modTime))
}

// Move src to this remote using server-side move operations.
//
// Moving between directories needs Premium, so only renames within
// the same directory are done server-side.
//
// This is stored with the remote path given.
//
// It returns the destination Object and a possible error.
//
// Will only be called if src.Fs().Name() == f.Name()
//
// If it isn't possible then return fs.ErrorCantMove
func (f *Fs) Move(ctx context.Context, src fs.Object, remote string) (fs.Object, error) {
	srcObj, ok := src.(*Object)
	if !ok {
		fs.Debugf(src, "Can't move - not same remote type")
		return nil, fs.ErrorCantMove
	}

	_, srcDirectoryID, err := srcObj.fs.dirCache.FindPath(ctx, srcObj.remote, false)
	if err != nil {
		return nil, err
	}
	dstLeaf, dstDirectoryID, err := f.dirCache.FindPath(ctx, remote, false)
	if err == fs.ErrorDirNotFound {
		fs.Debugf(src, "Can't move - destination directory doesn't exist")
		return nil, fs.ErrorCantMove
	}
	if err != nil {
		return nil, err
	}
	if srcDirectoryID != dstDirectoryID {
		fs.Debugf(src, "Can't move - moving between directories needs Premium")
		return nil, fs.ErrorCantMove
	}

	info, err := f.rename(ctx, srcDirectoryID, srcObj.id, dstLeaf)
	if err != nil {
		return nil, err
	}
	dstObj := &Object{
		fs:     f,
		remote: remote,
	}
	err = dstObj.setMetaData(info)
	if err != nil {
		return nil, err
	}
	return dstObj, nil
}

// DirCacheFlush resets the directory cache - used in testing as an
// optional interface
func (f *Fs) DirCacheFlush() {
	f.dirCache.ResetRoot()
	listings.flush()
}

// Hashes returns the supported hash sets.
func (f *Fs) Hashes() hash.Set {
	return hash.Set(hash.MD5)
}

// ------------------------------------------------------------

// Fs returns the parent Fs
func (o *Object) Fs() fs.Info {
	return o.fs
}

// Return a string version
func (o *Object) String() string {
	if o == nil {
		return "<nil>"
	}
	return o.remote
}

// Remote returns the remote path
func (o *Object) Remote() string {
	return o.remote
}

// Hash returns the MD5 of an object returning a lowercase hex string
func (o *Object) Hash(ctx context.Context, t hash.Type) (string, error) {
	if t != hash.MD5 {
		return "", hash.ErrUnsupported
	}
	return o.md5, nil
}

// Size returns the size of an object in bytes
func (o *Object) Size() int64 {
	return o.size
}

// setMetaDataAny sets the metadata from info but doesn't check the type
func (o *Object) setMetaDataAny(info *api.Item) {
	o.size = info.Size
	o.modTime = api.FromNativeTime(info.ModTime)
	o.id = info.ID
	o.dirID = info.ParentFolder
	o.mimeType = info.MimeType
	o.md5 = info.MD5
	o.url = info.Link
}

// setMetaData sets the metadata from info
func (o *Object) setMetaData(info *api.Item) (err error) {
	if info.Type == api.ItemTypeFolder {
		return fs.ErrorIsDir
	}
	if info.Type != api.ItemTypeFile {
		return fmt.Errorf("%q is %q: %w", o.remote, info.Type, fs.ErrorNotAFile)
	}
	if info.ID == "" {
		return fmt.Errorf("ID not found in response")
	}
	o.setMetaDataAny(info)
	return nil
}

// readMetaData gets the metadata unconditionally as we expect Object
// to always have the full set of metadata
func (o *Object) readMetaData(ctx context.Context) (err error) {
	var info *api.Item
	if o.id != "" {
		info, err = o.fs.readMetaDataForID(ctx, o.id)
	} else {
		info, err = o.fs.readMetaDataForPath(ctx, o.remote)
	}
	if err != nil {
		if isAPIErr(err, "error-notFound") {
			return fs.ErrorObjectNotFound
		}
		return err
	}
	return o.setMetaData(info)
}

// ModTime returns the modification time of the object
func (o *Object) ModTime(ctx context.Context) time.Time {
	return o.modTime
}

// SetModTime sets the modification time of the local fs object
func (o *Object) SetModTime(ctx context.Context, modTime time.Time) error {
	info, err := o.fs.setModTime(ctx, o.dirID, o.id, modTime)
	if err != nil {
		return err
	}
	return o.setMetaData(info)
}

// Storable returns a boolean showing whether this object storable
func (o *Object) Storable() bool {
	return true
}

// Open an object for read
func (o *Object) Open(ctx context.Context, options ...fs.OpenOption) (in io.ReadCloser, err error) {
	if o.id == "" {
		return nil, errors.New("can't download - no id")
	}
	if o.url == "" {
		// Uploads and renames return an Object with no url, so find it
		// here if needed, in a cached listing to save an API call if possible
		o.url = listings.link(o.dirID, o.id)
	}
	if o.url == "" {
		err = o.readMetaData(ctx)
		if err != nil {
			return nil, fmt.Errorf("read metadata: %w", err)
		}
		listings.setLink(o.id, o.url)
	}
	switch o.url {
	case "":
		return nil, errors.New("can't download - Gofile gave no link for the file")
	case linkFrozen:
		return nil, fserrors.NoRetryError(errors.New("can't download - Gofile moved the file to cold storage as it wasn't downloaded for too long, and only gives it back with Premium"))
	case linkOverloaded:
		// Looked up again by the next Open as it may be over by then
		o.url = ""
		return nil, errors.New("can't download - the Gofile server holding the file is overloaded so downloads without Premium are paused, try again later")
	}
	fs.FixRangeOption(options, o.size)
	var resp *http.Response
	opts := rest.Opts{
		Method:  "GET",
		RootURL: o.url,
		Options: options,
	}

	err = o.fs.pacer.Call(func() (bool, error) {
		if err := downloadThrottle.wait(ctx); err != nil {
			return false, err
		}
		resp, err = o.fs.srv.Call(ctx, &opts)
		recordCall(ctx, downloadThrottle, resp, err)
		return shouldRetry(ctx, resp, err)
	})
	if err != nil {
		return nil, err
	}
	return resp.Body, err
}

// removeReplaced removes the object oldID which newItem was uploaded to
// replace, as Gofile can't overwrite files.
//
// oldDirID is the folder oldID is in, or "" if not known.
//
// If oldID can't be removed and is still there, newItem is removed
// instead so a failed or cancelled replacement doesn't leave two files.
func (f *Fs) removeReplaced(ctx context.Context, oldDirID, oldID string, newItem *api.Item) error {
	err := f.deleteObject(ctx, oldDirID, oldID)
	if err == nil {
		return nil
	}
	err = fmt.Errorf("failed to delete existing object: %w", err)
	// Clean up even if ctx was cancelled
	ctx = context.WithoutCancel(ctx)
	var result api.Contents
	existsErr := f.getContents(ctx, oldID, url.Values{"page": {"1"}, "pageSize": {"1"}}, &result, false)
	if isAPIErr(existsErr, "error-notFound") {
		// It was removed after all
		return nil
	}
	if existsErr != nil {
		return err
	}
	if removeErr := f.deleteObject(ctx, newItem.ParentFolder, newItem.ID); removeErr != nil {
		fs.Errorf(f, "%s: failed to remove new upload after failing to remove the file it replaces, there are now two: %v", newItem.Name, removeErr)
	}
	return err
}

// Update the object with the contents of the io.Reader, modTime and size
//
// If existing is set then it updates the object rather than creating a new one.
//
// The new object may have been created if an error is returned.
func (o *Object) Update(ctx context.Context, in io.Reader, src fs.ObjectInfo, options ...fs.OpenOption) (err error) {
	remote := o.Remote()
	modTime := src.ModTime(ctx)

	// Create the directory for the object if it doesn't exist
	leaf, directoryID, err := o.fs.dirCache.FindPath(ctx, remote, true)
	if err != nil {
		return err
	}

	// Do the upload
	var resp *http.Response
	var result api.UploadResponse
	opts := rest.Opts{
		Method: "POST",
		Body:   in,
		MultipartParams: url.Values{
			"folderId": {directoryID},
			"modTime":  {strconv.FormatInt(modTime.Unix(), 10)},
		},
		MultipartContentName: "file",
		MultipartFileName:    o.fs.opt.Enc.FromStandardName(leaf),
		RootURL:              api.DirectUploadURL(),
		Options:              options,
	}
	sent := false
	err = o.fs.pacer.CallNoRetry(func() (bool, error) {
		if err := uploadThrottle.wait(ctx); err != nil {
			return false, err
		}
		sent = true
		resp, err = o.fs.srv.CallJSON(ctx, &opts, nil, &result)
		err = result.Err(err)
		recordCall(ctx, uploadThrottle, resp, err)
		return shouldRetry(ctx, resp, err)
	})
	if err != nil {
		if sent && !refused(resp, err) {
			// The file may have been uploaded
			listings.invalidate(directoryID)
		}
		return fmt.Errorf("failed to upload file: %w", limitError(err))
	}
	o.fs.usage.changed()
	listings.add(directoryID, &result.Data)
	if o.id != "" {
		fs.Debugf(o, "Removing old object on successful upload")
		err = o.fs.removeReplaced(ctx, o.dirID, o.id, &result.Data)
		if err != nil {
			return err
		}
	}
	return o.setMetaData(&result.Data)
}

// Remove an object
func (o *Object) Remove(ctx context.Context) error {
	return o.fs.deleteObject(ctx, o.dirID, o.id)
}

// ID returns the ID of the Object if known, or "" if not
func (o *Object) ID() string {
	return o.id
}

// MimeType returns the content type of the Object if known, or "" if not
func (o *Object) MimeType(ctx context.Context) string {
	return o.mimeType
}

// ParentID returns the ID of the Object parent if known, or "" if not
func (o *Object) ParentID() string {
	return o.dirID
}

// setMetaData sets the metadata from info for a directory
func (d *Directory) setMetaData(info *api.Item) (err error) {
	if info.Type == api.ItemTypeFile {
		return fs.ErrorIsFile
	}
	if info.Type != api.ItemTypeFolder {
		return fmt.Errorf("%q is not a directory (type %q)", d.remote, info.Type)
	}
	if info.ID == "" {
		return fmt.Errorf("ID not found in response")
	}
	d.setMetaDataAny(info)
	return nil
}

// SetModTime sets the modification time of the directory
func (d *Directory) SetModTime(ctx context.Context, modTime time.Time) error {
	info, err := d.fs.setModTime(ctx, d.dirID, d.id, modTime)
	if err != nil {
		return err
	}
	return d.setMetaData(info)
}

// Items returns the count of items in this directory or this
// directory and subdirectories if known, -1 for unknown
func (d *Directory) Items() int64 {
	return d.items
}

// Hash does nothing on a directory
//
// This method is implemented with the incorrect type signature to
// stop the Directory type asserting to fs.Object or fs.ObjectInfo
func (d *Directory) Hash() {
	// Does nothing
}

// Check the interfaces are satisfied
var (
	_ fs.Fs              = (*Fs)(nil)
	_ fs.Purger          = (*Fs)(nil)
	_ fs.PutStreamer     = (*Fs)(nil)
	_ fs.PutUncheckeder  = (*Fs)(nil)
	_ fs.Abouter         = (*Fs)(nil)
	_ fs.Mover           = (*Fs)(nil)
	_ fs.DirCacheFlusher = (*Fs)(nil)
	_ fs.DirSetModTimer  = (*Fs)(nil)
	_ fs.Object          = (*Object)(nil)
	_ fs.IDer            = (*Object)(nil)
	_ fs.MimeTyper       = (*Object)(nil)
	_ fs.ParentIDer      = (*Object)(nil)
	_ fs.Directory       = (*Directory)(nil)
	_ fs.SetModTimer     = (*Directory)(nil)
	_ fs.ParentIDer      = (*Directory)(nil)
)
