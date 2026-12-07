// Test Gofile free filesystem interface
package gofilefree_test

import (
	"testing"

	"github.com/rclone/rclone/backend/gofilefree"
	"github.com/rclone/rclone/fstest/fstests"
)

// TestIntegration runs integration tests against the remote
func TestIntegration(t *testing.T) {
	fstests.Run(t, &fstests.Opt{
		RemoteName: "TestGoFileFree:",
		NilObject:  (*gofilefree.Object)(nil),
	})
}
