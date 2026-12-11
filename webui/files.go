package webui

import (
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/vfs"
)

// serveFileRaw replies to a GET or HEAD request with the file remote of
// the VFS
//
// Range, conditional and HEAD requests are handled. A remote which isn't a
// file is a 404. The files which a browser would run scripts from are
// sandboxed.
func (u *UI) serveFileRaw(w http.ResponseWriter, r *http.Request, VFS *vfs.VFS, remote string) {
	node, err := u.lookups.stat(r.Context(), VFS, remote)
	if err != nil {
		vfsError(w, remote, err)
		return
	}
	file, ok := node.(*vfs.File)
	if !ok {
		httpError(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
		return
	}
	h, err := file.Open(os.O_RDONLY)
	if err != nil {
		vfsError(w, remote, err)
		return
	}
	defer func() {
		if err := h.Close(); err != nil {
			fs.Debugf(remote, "webui: failed to close file: %v", err)
		}
	}()
	if activeExts[strings.ToLower(path.Ext(remote))] {
		w.Header().Set("Content-Security-Policy", "sandbox")
	}
	revalidate(w)
	var modTime time.Time
	if !VFS.Opt.NoModTime {
		modTime = file.ModTime()
	}
	http.ServeContent(w, r, path.Base(remote), modTime, h)
}

// revalidate makes a browser check with the server before it uses the copy
// it has of what is being served
//
// Left to itself a browser decides for how long a copy is fresh from the
// age of the file, so one changed by another client would be shown, edited
// and downloaded as it was: for days, if it was months old. The check
// costs a 304 when the file hasn't changed, and it is what lets a player
// keep the ranges it has downloaded.
//
// A Cache-Control set with --header is the operator's choice and is kept.
func revalidate(w http.ResponseWriter) {
	if header := w.Header(); header.Get("Cache-Control") == "" {
		header.Set("Cache-Control", "no-cache")
	}
}

// revalidateFile is revalidate for the GET or HEAD request of a file which
// is served by the next handler
func revalidateFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return
	}
	if strings.HasSuffix(r.URL.Path, "/") {
		return
	}
	revalidate(w)
}
