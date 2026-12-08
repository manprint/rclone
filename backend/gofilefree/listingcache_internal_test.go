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
	c.add("other", &api.Item{ID: "1"})
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok = c.get("dir")
	assert.True(t, ok)

	// Changes to unknown folders stop anything being cached
	for _, change := range []func(){
		func() { c.update("1", func(*api.Item) {}) },
		func() { c.remove("1") },
		c.flush,
	} {
		c.flush()
		gen = c.generation("dir")
		change()
		c.put("dir", "", nil, 1, time.Minute, gen)
		_, ok = c.get("dir")
		assert.False(t, ok)
	}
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
	c.remove("f7")
	_, ok = c.get("root")
	assert.False(t, ok)
	items, _ = c.get("a")
	assert.Equal(t, []string{"b", "f6"}, names(items))
	c.put("root", "", []api.Item{{ID: "a", Name: "a", Type: api.ItemTypeFolder}, {ID: "f1", Name: "f1"}, {ID: "f4", Name: "f4"}}, 1, time.Minute, c.generation("root"))

	c.update("f1", func(item *api.Item) { item.Name = "renamed" })
	items, _ = c.get("root")
	assert.Equal(t, []string{"a", "renamed", "f4"}, names(items))

	c.remove("f4")
	items, _ = c.get("root")
	assert.Equal(t, []string{"a", "renamed"}, names(items))

	// Removing a folder removes its listing and the listings of its
	// subfolders, and of folders showing its parent
	c.put("up", "", []api.Item{{ID: "root", Name: "root", Type: api.ItemTypeFolder}}, 1, time.Minute, c.generation("up"))
	c.remove("a")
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

func TestListingCacheRecheckDrop(t *testing.T) {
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

	// Dropping a listing stops a fetch in progress from caching it
	gen := c.generation("dir")
	c.drop("dir")
	_, ok := c.get("dir")
	assert.False(t, ok)
	c.put("dir", "", nil, 1, time.Minute, gen)
	_, ok = c.get("dir")
	assert.False(t, ok)
}
