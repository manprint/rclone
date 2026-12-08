package all

import (
	// Backends maintained by the fork, registered outside all.go so syncing
	// with upstream never conflicts with them
	_ "github.com/rclone/rclone/backend/gofilefree"
)
