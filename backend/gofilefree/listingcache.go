package gofilefree

import (
	"sync"
	"time"

	"github.com/rclone/rclone/backend/gofile/api"
)

// listingCacheMaxEntries limits the number of folders cached.
const listingCacheMaxEntries = 1000

// listingCache caches folder listings to save API calls, which are
// heavily rate limited.
//
// Listings are kept up to date with the changes made by rclone rather
// than fetched again, so it is shared by all the remotes. Changes made
// elsewhere show up once the cached listing expires.
//
// Items are stored as returned by the API, with names not decoded.
//
// It is safe for concurrent use.
type listingCache struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]*listingEntry // indexed by folder ID
	gen     uint64                   // bumped by changes to unknown folders
	dirGen  map[string]uint64        // bumped by changes to a folder
}

// listingGen identifies the state of the cache for a folder so a
// listing fetched while the folder changed isn't cached.
type listingGen struct {
	gen    uint64
	dirGen uint64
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

// generation returns the state of the cache for dirID. Read it before
// fetching a listing to pass to put.
func (c *listingCache) generation(dirID string) listingGen {
	c.mu.Lock()
	defer c.mu.Unlock()
	return listingGen{gen: c.gen, dirGen: c.dirGen[dirID]}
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
// The listing isn't cached if anything changed since gen was read as
// it may not include the change.
func (c *listingCache) put(dirID, parentID string, items []api.Item, pages int, ttl time.Duration, gen listingGen) {
	if ttl <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != (listingGen{gen: c.gen, dirGen: c.dirGen[dirID]}) {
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
	entry, ok := c.entries[dirID]
	if !ok {
		return false
	}
	return c.now().Sub(entry.fetched) > perPage*time.Duration(max(entry.pages, 1))
}

// drop removes the cached listing of dirID.
func (c *listingCache) drop(dirID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dirGen[dirID]++
	delete(c.entries, dirID)
}

// add adds item to the cached listing of its parent folder dirID, if cached.
//
// Gofile sets the modification time of dirID to the creation time of
// item, so that and the number of children of dirID are updated in the
// cached listing of the parent of dirID.
func (c *listingCache) add(dirID string, item *api.Item) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dirGen[dirID]++
	if entry, ok := c.entries[dirID]; ok {
		newItem := *item
		newItem.Children = nil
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

// update calls fn on every cached item with ID id.
func (c *listingCache) update(id string, fn func(item *api.Item)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed()
	for _, entry := range c.entries {
		for i := range entry.items {
			if entry.items[i].ID == id {
				fn(&entry.items[i])
			}
		}
	}
}

// remove removes the items with ID id from all the cached listings, and
// the listings of id and its subfolders if it is a folder.
//
// Gofile sets the modification time of the parent of id to the time of
// removal, which isn't known, so the listings showing the parent are
// removed too.
func (c *listingCache) remove(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed()
	parents := map[string]bool{}
	if entry, ok := c.entries[id]; ok && entry.parent != "" {
		parents[entry.parent] = true
	}
	removed := map[string]bool{id: true}
	for found := true; found; {
		found = false
		for dirID, entry := range c.entries {
			if removed[dirID] || removed[entry.parent] {
				removed[dirID] = true
				delete(c.entries, dirID)
				found = true
			}
		}
	}
	for dirID, entry := range c.entries {
		items := entry.items[:0]
		for _, item := range entry.items {
			if item.ID == id {
				parents[dirID] = true
			} else {
				items = append(items, item)
			}
		}
		entry.items = items
	}
	for dirID, entry := range c.entries {
		for _, item := range entry.items {
			if parents[item.ID] {
				delete(c.entries, dirID)
				break
			}
		}
	}
}

// flush removes all the cached listings.
func (c *listingCache) flush() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed()
	clear(c.entries)
}
