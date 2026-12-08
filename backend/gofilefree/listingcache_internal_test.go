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

	c.put("dir", "parent", []api.Item{{ID: "1", Name: "one"}}, time.Minute, c.generation("dir"))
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
	c.put("dir", "parent", []api.Item{{ID: "1"}}, 0, c.generation("dir"))
	_, ok = c.get("dir")
	assert.False(t, ok)
}

func TestListingCacheGeneration(t *testing.T) {
	c, _ := newTestListingCache()

	// A change to the folder while fetching stops it being cached
	gen := c.generation("dir")
	c.add("dir", &api.Item{ID: "1"})
	c.put("dir", "", nil, time.Minute, gen)
	_, ok := c.get("dir")
	assert.False(t, ok)

	// but a change to another folder doesn't
	gen = c.generation("dir")
	c.add("other", &api.Item{ID: "1"})
	c.put("dir", "", nil, time.Minute, gen)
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
		c.put("dir", "", nil, time.Minute, gen)
		_, ok = c.get("dir")
		assert.False(t, ok)
	}
}

func TestListingCacheChanges(t *testing.T) {
	c, _ := newTestListingCache()
	c.put("root", "", []api.Item{{ID: "a", Name: "a", Type: api.ItemTypeFolder}, {ID: "f1", Name: "f1"}}, time.Minute, c.generation("root"))
	c.put("a", "root", []api.Item{{ID: "b", Name: "b", Type: api.ItemTypeFolder}}, time.Minute, c.generation("a"))
	c.put("b", "a", []api.Item{{ID: "f2", Name: "f2"}}, time.Minute, c.generation("b"))
	c.put("other", "root2", []api.Item{{ID: "f3", Name: "f3"}}, time.Minute, c.generation("other"))

	// add only changes cached listings
	c.add("root", &api.Item{ID: "f4", Name: "f4", Children: map[string]*api.Item{"x": nil}})
	c.add("notcached", &api.Item{ID: "f5", Name: "f5"})
	items, _ := c.get("root")
	assert.Equal(t, []string{"a", "f1", "f4"}, names(items))
	assert.Nil(t, items[2].Children)
	_, ok := c.get("notcached")
	assert.False(t, ok)

	// Adding to a folder updates its modification time in its parent
	c.add("a", &api.Item{ID: "f6", Name: "f6", CreateTime: 100})
	c.add("a", &api.Item{ID: "f7", Name: "f7", CreateTime: 50})
	items, _ = c.get("root")
	assert.Equal(t, int64(100), items[0].ModTime)
	items, _ = c.get("a")
	assert.Equal(t, []string{"b", "f6", "f7"}, names(items))

	c.update("f1", func(item *api.Item) { item.Name = "renamed" })
	items, _ = c.get("root")
	assert.Equal(t, []string{"a", "renamed", "f4"}, names(items))

	c.remove("f4")
	items, _ = c.get("root")
	assert.Equal(t, []string{"a", "renamed"}, names(items))

	// Removing a folder removes its listing and the listings of its subfolders
	c.remove("a")
	items, _ = c.get("root")
	assert.Equal(t, []string{"renamed"}, names(items))
	for _, dirID := range []string{"a", "b"} {
		_, ok = c.get(dirID)
		assert.False(t, ok, dirID)
	}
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
		c.put(dirID, "", nil, time.Minute, c.generation(dirID))
	}
	assert.Equal(t, listingCacheMaxEntries, len(c.entries))
	_, ok := c.get(fmt.Sprint(listingCacheMaxEntries + 9))
	assert.True(t, ok, "newest entry should be cached")
}

func TestListingCacheAgeDrop(t *testing.T) {
	c, now := newTestListingCache()
	_, ok := c.age("dir")
	assert.False(t, ok)

	c.put("dir", "", []api.Item{{ID: "1"}}, time.Minute, c.generation("dir"))
	*now = now.Add(15 * time.Second)
	c.add("dir", &api.Item{ID: "2"}) // changes don't refresh the age
	age, ok := c.age("dir")
	require.True(t, ok)
	assert.Equal(t, 15*time.Second, age)

	// Dropping a listing stops a fetch in progress from caching it
	gen := c.generation("dir")
	c.drop("dir")
	_, ok = c.get("dir")
	assert.False(t, ok)
	c.put("dir", "", nil, time.Minute, gen)
	_, ok = c.get("dir")
	assert.False(t, ok)
}
