// Test Gofile free filesystem interface
package gofilefree_test

import (
	"context"
	"testing"

	"github.com/rclone/rclone/backend/gofilefree"
	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fstest/fstests"
)

// TestIntegration runs integration tests against the remote
func TestIntegration(t *testing.T) {
	// The DirMove test moves between directories, which needs Premium
	ci := fs.GetConfig(context.Background())
	ci.DisableFeatures = append(ci.DisableFeatures, "DirMove")
	fstests.Run(t, &fstests.Opt{
		RemoteName: "TestGoFileFree:",
		NilObject:  (*gofilefree.Object)(nil),
	})
}
