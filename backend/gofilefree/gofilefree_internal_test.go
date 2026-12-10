package gofilefree

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rclone/rclone/backend/gofile/api"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/object"
	"github.com/rclone/rclone/fstest/fstests"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// putUnchecked uploads contents to remote, possibly making a duplicate
func (f *Fs) putUnchecked(ctx context.Context, t *testing.T, remote, contents string) *Object {
	src := object.NewStaticObjectInfo(remote, time.Now(), int64(len(contents)), true, nil, nil)
	o, err := f.PutUnchecked(ctx, strings.NewReader(contents), src)
	require.NoError(t, err)
	return o.(*Object)
}

// objectIDs returns the IDs of the objects called remote in the root, read from Gofile
func (f *Fs) objectIDs(ctx context.Context, t *testing.T, remote string) (ids []string) {
	listings.flush()
	entries, err := f.List(ctx, "")
	require.NoError(t, err)
	for _, entry := range entries {
		if o, ok := entry.(*Object); ok && o.Remote() == remote {
			ids = append(ids, o.id)
		}
	}
	return ids
}

// A replacement which can't remove the old object removes the new one
func (f *Fs) internalTestRemoveReplaced(t *testing.T) {
	ctx := context.Background()
	const remote = "replaced.txt"
	old := f.putUnchecked(ctx, t, remote, "old")
	newer := f.putUnchecked(ctx, t, remote, "new")
	require.Len(t, f.objectIDs(ctx, t, remote), 2)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	err := f.removeReplaced(cancelled, old.dirID, old.id, &api.Item{ID: newer.id, ParentFolder: newer.dirID, Name: remote})
	require.Error(t, err)
	assert.Equal(t, []string{old.id}, f.objectIDs(ctx, t, remote), "only the old object should be left")

	// If the old object has gone anyway the replacement succeeds
	newer = f.putUnchecked(ctx, t, remote, "new")
	require.NoError(t, old.Remove(ctx))
	require.NoError(t, f.removeReplaced(ctx, old.dirID, old.id, &api.Item{ID: newer.id, ParentFolder: newer.dirID, Name: remote}))
	assert.Equal(t, []string{newer.id}, f.objectIDs(ctx, t, remote))
	require.NoError(t, newer.Remove(ctx))
}

// Looking up an object missing from an old cached listing reads it again
func (f *Fs) internalTestLookupRecheck(t *testing.T) {
	ctx := context.Background()
	const remote = "added-outside.txt"
	_, err := f.List(ctx, "")
	require.NoError(t, err)
	o := f.putUnchecked(ctx, t, remote, "outside")
	defer func() {
		require.NoError(t, o.Remove(ctx))
	}()
	// Pretend the object was added after the listing was cached
	listings.remove("", o.id)
	_, err = f.List(ctx, "")
	require.NoError(t, err)

	_, err = f.NewObject(ctx, remote)
	assert.ErrorIs(t, err, fs.ErrorObjectNotFound, "a recent listing should be trusted")

	oldNow := listings.now
	listings.now = func() time.Time { return oldNow().Add(lookupRecheckAge + time.Second) }
	defer func() { listings.now = oldNow }()
	found, err := f.NewObject(ctx, remote)
	require.NoError(t, err)
	assert.Equal(t, o.id, found.(*Object).id)
}

// Removing a directory doesn't trust a cached listing to check it is empty
func (f *Fs) internalTestRmdirAddedOutside(t *testing.T) {
	ctx := context.Background()
	const dir = "rmdir-outside"
	require.NoError(t, f.Mkdir(ctx, dir))
	defer func() {
		require.NoError(t, f.Purge(ctx, dir))
	}()
	entries, err := f.List(ctx, dir)
	require.NoError(t, err)
	require.Empty(t, entries)
	o := f.putUnchecked(ctx, t, dir+"/file.txt", "outside")
	// Pretend the file was added after the listing was cached
	listings.remove("", o.id)
	entries, err = f.List(ctx, dir)
	require.NoError(t, err)
	require.Empty(t, entries, "the cached listing should be used")

	assert.ErrorIs(t, f.Rmdir(ctx, dir), fs.ErrorDirectoryNotEmpty)
}

// InternalTest runs the internal tests
func (f *Fs) InternalTest(t *testing.T) {
	t.Run("RemoveReplaced", f.internalTestRemoveReplaced)
	t.Run("LookupRecheck", f.internalTestLookupRecheck)
	t.Run("RmdirAddedOutside", f.internalTestRmdirAddedOutside)
}

var _ fstests.InternalTester = (*Fs)(nil)
