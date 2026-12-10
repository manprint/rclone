package gofilefree

import (
	"fmt"
	"testing"
	"time"

	"github.com/rclone/rclone/backend/gofile/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestListingCache() (*listingCache, *time.Time) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	c := newListingCache()
	c.now = func() time.Time { return now }
	return c, &now
}

func names(items []api.Item) (out []string) {
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out
}

func TestListingCacheGetPut(t *testing.T) {
	c, now := newTestListingCache()

	_, ok := c.get("dir")
	assert.False(t, ok)

	c.put("dir", "parent", []api.Item{{ID: "1", Name: "one"}}, 1, time.Minute, c.generation("dir"))
	items, ok := c.get("dir")
	require.True(t, ok)
	assert.Equal(t, []string{"one"}, names(items))

	// The items returned are a copy
	items[0].Name = "changed"
	items, _ = c.get("dir")
	assert.Equal(t, []string{"one"}, names(items))

	// Entries expire
	*now = now.Add(time.Minute)
	_, ok = c.get("dir")
	assert.False(t, ok)

	// A zero ttl disables the cache
	c.put("dir", "parent", []api.Item{{ID: "1"}}, 1, 0, c.generation("dir"))
	_, ok = c.get("dir")
	assert.False(t, ok)
}

func TestListingCacheGeneration(t *testing.T) {
	c, _ := newTestListingCache()

	// A change to the folder while fetching stops it being cached
	gen := c.generation("dir")
	c.add("dir", &api.Item{ID: "1"})
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok := c.get("dir")
	assert.False(t, ok)

	// but a change to another folder doesn't
	gen = c.generation("dir")
	c.update("other", "1", func(*api.Item) {})
	c.remove("other", "1")
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok = c.get("dir")
	assert.True(t, ok)

	// Changes to unknown folders stop anything being cached
	for _, change := range []func(){
		func() { c.update("", "1", func(*api.Item) {}) },
		func() { c.remove("", "1") },
		func() { c.invalidate("") },
		c.flush,
	} {
		c.flush()
		gen = c.generation("dir")
		change()
		c.put("dir", "", nil, 1, time.Minute, gen)
		_, ok = c.get("dir")
		assert.False(t, ok)
	}

	// Changes to a known folder only stop that folder being cached
	for _, change := range []func(){
		func() { c.update("dir", "1", func(*api.Item) {}) },
		func() { c.remove("dir", "1") },
		func() { c.invalidate("dir") },
	} {
		c.flush()
		gen = c.generation("dir")
		otherGen := c.generation("other")
		change()
		c.put("dir", "", nil, 1, time.Minute, gen)
		c.put("other", "", nil, 1, time.Minute, otherGen)
		_, ok = c.get("dir")
		assert.False(t, ok)
		_, ok = c.get("other")
		assert.True(t, ok)
	}
}

// A listing fetched after an item was added already has it
func TestListingCacheAddListed(t *testing.T) {
	c, _ := newTestListingCache()
	c.put("root", "", []api.Item{{ID: "dir", Name: "dir", Type: api.ItemTypeFolder, ChildrenCount: 1}}, 1, time.Minute, c.generation("root"))
	c.put("dir", "root", []api.Item{{ID: "f1", Name: "f1", Link: "link"}}, 1, time.Minute, c.generation("dir"))
	c.add("dir", &api.Item{ID: "f1", Name: "f1"})
	items, _ := c.get("dir")
	require.Len(t, items, 1)
	assert.Equal(t, "link", items[0].Link)
	items, _ = c.get("root")
	assert.Equal(t, 1, items[0].ChildrenCount)
}

func TestListingCacheLink(t *testing.T) {
	c, now := newTestListingCache()
	c.put("dir", "", []api.Item{{ID: "f1", Link: "link1"}, {ID: "f2"}}, 1, time.Minute, c.generation("dir"))
	assert.Equal(t, "link1", c.link("dir", "f1"))
	assert.Equal(t, "link1", c.link("", "f1"), "should look in every folder")
	assert.Equal(t, "", c.link("other", "f1"))
	assert.Equal(t, "", c.link("dir", "f2"))
	assert.Equal(t, "", c.link("dir", "f3"))

	// Setting a link isn't a change to the folder
	gen := c.generation("dir")
	c.setLink("f2", "link2")
	assert.Equal(t, gen, c.generation("dir"))
	assert.Equal(t, "link2", c.link("dir", "f2"))

	// Links in expired listings aren't used
	*now = now.Add(time.Minute)
	assert.Equal(t, "", c.link("dir", "f1"))
}

func TestListingCacheInvalidate(t *testing.T) {
	c, _ := newTestListingCache()
	c.put("root", "", []api.Item{{ID: "a", Type: api.ItemTypeFolder}, {ID: "b", Type: api.ItemTypeFolder}}, 1, time.Minute, c.generation("root"))
	c.put("a", "root", []api.Item{{ID: "sub", Type: api.ItemTypeFolder}}, 1, time.Minute, c.generation("a"))
	c.put("sub", "a", nil, 1, time.Minute, c.generation("sub"))
	c.put("b", "root", nil, 1, time.Minute, c.generation("b"))

	// The listing of the folder goes, and the one showing the folder as
	// its modification time may have changed
	c.invalidate("a")
	for dirID, want := range map[string]bool{"root": false, "a": false, "sub": true, "b": true} {
		_, ok := c.get(dirID)
		assert.Equal(t, want, ok, dirID)
	}

	c.invalidate("")
	assert.Empty(t, c.entries)
}

func TestListingCacheChanges(t *testing.T) {
	c, _ := newTestListingCache()
	c.put("root", "", []api.Item{{ID: "a", Name: "a", Type: api.ItemTypeFolder}, {ID: "f1", Name: "f1"}}, 1, time.Minute, c.generation("root"))
	c.put("a", "root", []api.Item{{ID: "b", Name: "b", Type: api.ItemTypeFolder}}, 1, time.Minute, c.generation("a"))
	c.put("b", "a", []api.Item{{ID: "f2", Name: "f2"}}, 1, time.Minute, c.generation("b"))
	c.put("other", "root2", []api.Item{{ID: "f3", Name: "f3"}}, 1, time.Minute, c.generation("other"))

	// add only changes cached listings
	c.add("root", &api.Item{ID: "f4", Name: "f4", Children: map[string]*api.Item{"x": nil}})
	c.add("notcached", &api.Item{ID: "f5", Name: "f5"})
	items, _ := c.get("root")
	assert.Equal(t, []string{"a", "f1", "f4"}, names(items))
	assert.Nil(t, items[2].Children)
	_, ok := c.get("notcached")
	assert.False(t, ok)

	// Adding to a folder updates its modification time and number of
	// children in its parent
	c.add("a", &api.Item{ID: "f6", Name: "f6", CreateTime: 100})
	c.add("a", &api.Item{ID: "f7", Name: "f7", CreateTime: 50})
	items, _ = c.get("root")
	assert.Equal(t, int64(100), items[0].ModTime)
	assert.Equal(t, 2, items[0].ChildrenCount)
	items, _ = c.get("a")
	assert.Equal(t, []string{"b", "f6", "f7"}, names(items))

	// Removing from a folder removes the listings showing the folder, as
	// its modification time changed
	c.remove("a", "f7")
	_, ok = c.get("root")
	assert.False(t, ok)
	items, _ = c.get("a")
	assert.Equal(t, []string{"b", "f6"}, names(items))
	c.put("root", "", []api.Item{{ID: "a", Name: "a", Type: api.ItemTypeFolder}, {ID: "f1", Name: "f1"}, {ID: "f4", Name: "f4"}}, 1, time.Minute, c.generation("root"))

	c.update("root", "f1", func(item *api.Item) { item.Name = "renamed" })
	items, _ = c.get("root")
	assert.Equal(t, []string{"a", "renamed", "f4"}, names(items))

	c.remove("", "f4")
	items, _ = c.get("root")
	assert.Equal(t, []string{"a", "renamed"}, names(items))

	// Removing a folder removes its listing and the listings of its
	// subfolders, and of folders showing its parent
	c.put("up", "", []api.Item{{ID: "root", Name: "root", Type: api.ItemTypeFolder}}, 1, time.Minute, c.generation("up"))
	c.remove("", "a")
	items, _ = c.get("root")
	assert.Equal(t, []string{"renamed"}, names(items))
	for _, dirID := range []string{"a", "b"} {
		_, ok = c.get(dirID)
		assert.False(t, ok, dirID)
	}
	_, ok = c.get("up")
	assert.False(t, ok)
	_, ok = c.get("other")
	assert.True(t, ok)

	c.flush()
	_, ok = c.get("root")
	assert.False(t, ok)
}

func TestListingCacheMaxEntries(t *testing.T) {
	c, _ := newTestListingCache()
	for i := range listingCacheMaxEntries + 10 {
		dirID := fmt.Sprint(i)
		c.put(dirID, "", nil, 1, time.Minute, c.generation(dirID))
	}
	assert.Equal(t, listingCacheMaxEntries, len(c.entries))
	_, ok := c.get(fmt.Sprint(listingCacheMaxEntries + 9))
	assert.True(t, ok, "newest entry should be cached")
}

func TestListingCacheRecheckExpire(t *testing.T) {
	c, now := newTestListingCache()
	assert.False(t, c.recheckDue("dir", time.Second))

	c.put("dir", "", []api.Item{{ID: "1"}}, 1, time.Minute, c.generation("dir"))
	c.put("big", "", []api.Item{{ID: "1"}}, 3, time.Minute, c.generation("big"))
	*now = now.Add(time.Second)
	assert.False(t, c.recheckDue("dir", time.Second))
	*now = now.Add(time.Second)
	c.add("dir", &api.Item{ID: "2"}) // changes don't refresh the age
	assert.True(t, c.recheckDue("dir", time.Second))
	// Listings which took more calls are rechecked less often
	assert.False(t, c.recheckDue("big", time.Second))
	*now = now.Add(2 * time.Second)
	assert.True(t, c.recheckDue("big", time.Second))

	// Only listings due a recheck are expired
	c.put("new", "", nil, 1, time.Minute, c.generation("new"))
	c.expire("new", time.Second)
	_, ok := c.get("new")
	assert.True(t, ok)

	// which doesn't stop a fetch in progress from being cached
	gen := c.generation("dir")
	c.expire("dir", time.Second)
	_, ok = c.get("dir")
	assert.False(t, ok)
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok = c.get("dir")
	assert.True(t, ok)
}

// A listing fetched while items were added to the folder has them
func TestListingCacheFetched(t *testing.T) {
	c, _ := newTestListingCache()
	c.add("dir", &api.Item{ID: "before", Name: "before"})

	gen, done := c.fetching("dir")
	c.add("dir", &api.Item{ID: "listed", Name: "added"})
	c.add("dir", &api.Item{ID: "missed", Name: "missed", Link: "old", Children: map[string]*api.Item{"x": nil}})
	c.add("other", &api.Item{ID: "elsewhere", Name: "elsewhere"})
	c.setLink("missed", "link")
	// Items listed twice, as happens when the folder changes between its pages, are listed once
	items := c.fetched("dir", "", []api.Item{{ID: "f1", Name: "f1"}, {ID: "listed", Name: "listed"}, {ID: "f1", Name: "again"}}, 2, time.Minute, gen)
	assert.Equal(t, []string{"f1", "listed", "missed"}, names(items))
	assert.Equal(t, "link", items[2].Link)
	assert.Nil(t, items[2].Children)
	cached, ok := c.get("dir")
	require.True(t, ok)
	assert.Equal(t, items, cached)

	// Changing the listing returned doesn't change the cached one
	items[0].Name = "changed"
	cached, _ = c.get("dir")
	assert.Equal(t, []string{"f1", "listed", "missed"}, names(cached))

	// A slower fetch started at the same time has them too
	items = c.fetched("dir", "", nil, 1, time.Minute, gen)
	assert.Equal(t, []string{"added", "missed"}, names(items))
	done()
	assert.Empty(t, c.fetches)
	assert.Empty(t, c.added)

	// Only what was added since the fetch started is added
	c.add("dir", &api.Item{ID: "f2", Name: "f2"})
	gen, done = c.fetching("dir")
	gen2, done2 := c.fetching("dir")
	c.add("dir", &api.Item{ID: "f3", Name: "f3"})
	gen3, done3 := c.fetching("dir")
	assert.Equal(t, []string{"f3"}, names(c.fetched("dir", "", nil, 1, time.Minute, gen)))
	done()
	assert.Equal(t, []string{"f3"}, names(c.fetched("dir", "", nil, 1, time.Minute, gen2)), "should be kept for the fetches not over")
	done2()
	assert.Empty(t, c.fetched("dir", "", nil, 1, time.Minute, gen3))
	done3()
	assert.Empty(t, c.added)

	// Items changed or removed since they were added are returned as they are now
	c.flush()
	gen, done = c.fetching("dir")
	c.add("dir", &api.Item{ID: "f4", Name: "f4"})
	c.add("dir", &api.Item{ID: "f5", Name: "f5"})
	c.update("dir", "f4", func(item *api.Item) { item.Name = "renamed" })
	c.remove("dir", "f5")
	items = c.fetched("dir", "", nil, 1, time.Minute, gen)
	assert.Equal(t, []string{"renamed"}, names(items))
	// but the listing isn't cached as it may not have the other changes
	_, ok = c.get("dir")
	assert.False(t, ok)
	done()

	// Nothing is cached without a cache time
	gen, done = c.fetching("dir")
	c.add("dir", &api.Item{ID: "f6", Name: "f6"})
	assert.Equal(t, []string{"f6"}, names(c.fetched("dir", "", nil, 1, 0, gen)))
	_, ok = c.get("dir")
	assert.False(t, ok)
	done()

	// put doesn't cache a listing which may be missing an added item
	c.flush()
	gen = c.generation("dir")
	c.add("other", &api.Item{ID: "f7", Name: "f7"})
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok = c.get("dir")
	assert.False(t, ok)
}

// The changes to very many folders are counted together
func TestListingCacheManyFolders(t *testing.T) {
	c, _ := newTestListingCache()
	gen := c.generation("dir")
	for i := range listingCacheMaxGens + 1 {
		c.update(fmt.Sprintf("dir%d", i), "1", func(*api.Item) {})
	}
	assert.LessOrEqual(t, len(c.dirGen), listingCacheMaxGens)
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok := c.get("dir")
	assert.False(t, ok, "a change which isn't counted apart must stop every listing being cached")
}
