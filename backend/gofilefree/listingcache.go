package gofilefree

import (
	"slices"
	"sync"
	"time"

	"github.com/rclone/rclone/backend/gofile/api"
)

const (
	// listingCacheMaxEntries limits the number of folders cached.
	listingCacheMaxEntries = 1000
	// listingCacheMaxGens limits the number of folders whose changes
	// are counted apart from those of the others.
	listingCacheMaxGens = 10 * listingCacheMaxEntries
)

// listingCache caches folder listings to save API calls, which are
// heavily rate limited.
//
// Listings are kept up to date with the changes made by rclone rather
// than fetched again, so it is shared by all the remotes. Changes made
// elsewhere show up once the cached listing expires.
//
// A listing fetched while rclone changed the folder may not include the
// change. Items added meanwhile are added to it, as that is all there is
// to know about them. After any other change it isn't cached.
//
// Items are stored as returned by the API, with names not decoded.
//
// It is safe for concurrent use.
type listingCache struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]*listingEntry // indexed by folder ID
	gen     uint64                   // bumped by changes to unknown folders
	dirGen  map[string]uint64        // bumped by changes to a folder other than added items, cleared when gen is bumped
	adds    uint64                   // number of items added so far
	fetches map[string]int           // number of listings being fetched, indexed by folder ID
	added   map[string][]addedItem   // items added to the folders in fetches
}

// listingGen identifies the state of the cache for a folder when the
// fetch of its listing started.
type listingGen struct {
	gen    uint64
	dirGen uint64
	adds   uint64
}

// addedItem is an item added to a folder while its listing was fetched
type addedItem struct {
	adds uint64 // value of listingCache.adds after it was added
	item api.Item
}

// listingEntry is a cached folder listing
type listingEntry struct {
	fetched time.Time
	expires time.Time
	parent  string // ID of the parent folder
	pages   int    // number of API calls the listing took
	items   []api.Item
}

// listings is shared by all the remotes. Folder IDs are UUIDs so they
// don't clash between accounts.
var listings = newListingCache()

// newListingCache makes an empty listingCache
func newListingCache() *listingCache {
	return &listingCache{
		now:     time.Now,
		entries: make(map[string]*listingEntry),
		dirGen:  make(map[string]uint64),
		fetches: make(map[string]int),
		added:   make(map[string][]addedItem),
	}
}

// get returns a copy of the cached listing of dirID if it hasn't expired.
func (c *listingCache) get(dirID string) (items []api.Item, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[dirID]
	if !ok {
		return nil, false
	}
	if !c.now().Before(entry.expires) {
		delete(c.entries, dirID)
		return nil, false
	}
	return append([]api.Item(nil), entry.items...), true
}

// generation returns the state of the cache for dirID, to pass to put
// with a listing which is fetched after reading it.
func (c *listingCache) generation(dirID string) listingGen {
	c.mu.Lock()
	defer c.mu.Unlock()
	return listingGen{gen: c.gen, dirGen: c.dirGen[dirID], adds: c.adds}
}

// fetching is generation for a listing whose fetch is starting, to pass
// to fetched. Call done when the fetch is over, whether it worked or not.
func (c *listingCache) fetching(dirID string) (gen listingGen, done func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fetches[dirID]++
	return listingGen{gen: c.gen, dirGen: c.dirGen[dirID], adds: c.adds}, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.fetches[dirID]--; c.fetches[dirID] <= 0 {
			delete(c.fetches, dirID)
			delete(c.added, dirID)
		}
	}
}

// merge returns the listing of dirID to use given items were fetched
// since fetching or generation returned gen.
//
// It is items without the ones listed twice, which happens when the
// folder changes between its pages, and with the items added since.
func (c *listingCache) merge(dirID string, items []api.Item, gen listingGen) []api.Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.merged(dirID, items, gen)
}

// merged does the work of merge.
//
// Call with the mutex held.
func (c *listingCache) merged(dirID string, items []api.Item, gen listingGen) []api.Item {
	listed := make(map[string]bool, len(items))
	merged := make([]api.Item, 0, len(items))
	merge := func(item *api.Item) {
		if !listed[item.ID] {
			listed[item.ID] = true
			merged = append(merged, *item)
		}
	}
	for i := range items {
		merge(&items[i])
	}
	for i := range c.added[dirID] {
		if added := &c.added[dirID][i]; added.adds > gen.adds {
			merge(&added.item)
		}
	}
	return merged
}

// fetched is merge for a listing which took pages API calls to fetch,
// which it caches as put does.
func (c *listingCache) fetched(dirID, parentID string, items []api.Item, pages int, ttl time.Duration, gen listingGen) []api.Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	merged := c.merged(dirID, items, gen)
	c.store(dirID, parentID, merged, pages, ttl, gen)
	return merged
}

// changed records a change to an unknown folder.
//
// Call with the mutex held.
func (c *listingCache) changed() {
	c.gen++
	clear(c.dirGen)
}

// put caches the listing of dirID, whose parent is parentID, fetched
// with pages API calls, for ttl.
//
// The listing isn't cached if rclone changed dirID or added an item to
// any folder since gen was read, as it may not include the change. Use
// fetching and fetched instead for a listing which takes time to fetch.
func (c *listingCache) put(dirID, parentID string, items []api.Item, pages int, ttl time.Duration, gen listingGen) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen.adds == c.adds {
		c.store(dirID, parentID, items, pages, ttl, gen)
	}
}

// store caches a listing as put does, unless anything but added items
// changed since gen was read.
//
// Call with the mutex held.
func (c *listingCache) store(dirID, parentID string, items []api.Item, pages int, ttl time.Duration, gen listingGen) {
	if ttl <= 0 || gen.gen != c.gen || gen.dirGen != c.dirGen[dirID] {
		return
	}
	now := c.now()
	if len(c.entries) >= listingCacheMaxEntries {
		for id, entry := range c.entries {
			if !now.Before(entry.expires) {
				delete(c.entries, id)
			}
		}
		// Still full so drop an arbitrary entry
		for id := range c.entries {
			if len(c.entries) < listingCacheMaxEntries {
				break
			}
			delete(c.entries, id)
		}
	}
	c.entries[dirID] = &listingEntry{
		fetched: now,
		expires: now.Add(ttl),
		parent:  parentID,
		pages:   pages,
		items:   append([]api.Item(nil), items...),
	}
}

// recheckDue reports whether the listing of dirID is cached and was
// fetched more than perPage for each of its pages ago.
func (c *listingCache) recheckDue(dirID string, perPage time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.due(dirID, perPage)
}

// due does the work of recheckDue.
//
// Call with the mutex held.
func (c *listingCache) due(dirID string, perPage time.Duration) bool {
	entry, ok := c.entries[dirID]
	if !ok {
		return false
	}
	return c.now().Sub(entry.fetched) > perPage*time.Duration(max(entry.pages, 1))
}

// expire removes the cached listing of dirID if recheckDue, so it is
// fetched again. A listing being fetched is still cached.
func (c *listingCache) expire(dirID string, perPage time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.due(dirID, perPage) {
		delete(c.entries, dirID)
	}
}

// add adds item to the cached listing of its parent folder dirID, if cached.
//
// Gofile sets the modification time of dirID to the creation time of
// item, so that and the number of children of dirID are updated in the
// cached listing of the parent of dirID.
//
// A cached listing which already has item was fetched after it was added.
func (c *listingCache) add(dirID string, item *api.Item) {
	c.mu.Lock()
	defer c.mu.Unlock()
	newItem := *item
	newItem.Children = nil
	c.adds++
	if c.fetches[dirID] > 0 {
		c.added[dirID] = append(c.added[dirID], addedItem{adds: c.adds, item: newItem})
	}
	if entry, ok := c.entries[dirID]; ok {
		if slices.ContainsFunc(entry.items, func(listed api.Item) bool { return listed.ID == item.ID }) {
			return
		}
		entry.items = append(entry.items, newItem)
	}
	for _, entry := range c.entries {
		for i := range entry.items {
			dir := &entry.items[i]
			if dir.ID != dirID {
				continue
			}
			dir.ChildrenCount++
			if dir.ModTime < item.CreateTime {
				dir.ModTime = item.CreateTime
			}
		}
	}
}

// link returns the download link of the file id in the cached listing
// of dirID, or of any folder if dirID is "". It returns "" if the
// link isn't cached.
func (c *listingCache) link(dirID, id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for entryID, entry := range c.entries {
		if (dirID != "" && entryID != dirID) || !now.Before(entry.expires) {
			continue
		}
		if i := slices.IndexFunc(entry.items, func(item api.Item) bool { return item.ID == id }); i >= 0 {
			return entry.items[i].Link
		}
	}
	return ""
}

// setLink sets the download link of the file id in the cached listings.
func (c *listingCache) setLink(id, link string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.each(id, func(item *api.Item) { item.Link = link })
}

// changedIn records a change to the folder dirID, or to an unknown
// folder if dirID is "".
//
// Call with the mutex held.
func (c *listingCache) changedIn(dirID string) {
	if dirID == "" || len(c.dirGen) >= listingCacheMaxGens {
		c.changed()
	} else {
		c.dirGen[dirID]++
	}
}

// dropShowing removes the cached listings which have one of the folders
// in dirIDs as an item.
//
// Call with the mutex held.
func (c *listingCache) dropShowing(dirIDs map[string]bool) {
	for dirID, entry := range c.entries {
		if slices.ContainsFunc(entry.items, func(item api.Item) bool { return dirIDs[item.ID] }) {
			c.changedIn(dirID)
			delete(c.entries, dirID)
		}
	}
}

// invalidate removes what is cached about the folder dirID after a
// change to its items which isn't known, or all the cached listings if
// dirID is "".
func (c *listingCache) invalidate(dirID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if dirID == "" {
		c.changed()
		clear(c.entries)
		return
	}
	c.changedIn(dirID)
	delete(c.entries, dirID)
	c.dropShowing(map[string]bool{dirID: true})
}

// each calls fn on every item with ID id which is cached or was added
// to a folder being fetched.
//
// Call with the mutex held.
func (c *listingCache) each(id string, fn func(item *api.Item)) {
	for _, entry := range c.entries {
		for i := range entry.items {
			if entry.items[i].ID == id {
				fn(&entry.items[i])
			}
		}
	}
	for _, added := range c.added {
		for i := range added {
			if added[i].item.ID == id {
				fn(&added[i].item)
			}
		}
	}
}

// update calls fn on every cached item with ID id, which is in the
// folder dirID if known.
func (c *listingCache) update(dirID, id string, fn func(item *api.Item)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changedIn(dirID)
	c.each(id, fn)
}

// remove removes the items with ID id from all the cached listings, and
// the listings of id and its subfolders if it is a folder.
//
// dirID is the folder id was in. Pass "" if it isn't known or if id is
// a folder, as the listings of its subfolders being fetched mustn't be
// cached.
//
// Gofile sets the modification time of the parent of id to the time of
// removal, which isn't known, so the listings showing the parent are
// removed too.
func (c *listingCache) remove(dirID, id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changedIn(dirID)
	parents := map[string]bool{}
	if dirID != "" {
		parents[dirID] = true
	}
	if entry, ok := c.entries[id]; ok && entry.parent != "" {
		parents[entry.parent] = true
	}
	removed := map[string]bool{id: true}
	for found := true; found; {
		found = false
		for entryID, entry := range c.entries {
			if removed[entryID] || removed[entry.parent] {
				removed[entryID] = true
				delete(c.entries, entryID)
				found = true
			}
		}
	}
	for entryID, entry := range c.entries {
		items := entry.items[:0]
		for _, item := range entry.items {
			if item.ID == id {
				parents[entryID] = true
			} else {
				items = append(items, item)
			}
		}
		entry.items = items
	}
	for fetchingID, added := range c.added {
		c.added[fetchingID] = slices.DeleteFunc(added, func(a addedItem) bool { return a.item.ID == id })
	}
	c.dropShowing(parents)
}

// flush removes all the cached listings.
func (c *listingCache) flush() {
	c.invalidate("")
}
