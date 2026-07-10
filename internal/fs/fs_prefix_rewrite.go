package fs

import (
	"os"
	"strings"
)

// syntheticDirMode is the mode reported for the directory nodes that
// --add-prefix introduces above the real content (e.g. "/Volumes" when
// recording under "/Volumes/data"). These paths have no on-disk counterpart, so
// rather than borrowing the metadata of an unrelated directory (which could be
// world-accessible, e.g. a /tmp staging dir) they are given a fixed,
// owner-only directory mode.
const syntheticDirMode = os.ModeDir | 0700

// prefixRewrite is an FS decorator that presents the subtree under a "from"
// prefix as if it lived under a "to" prefix. A path P handed to this FS lives in
// the presented ("to") namespace and is served from Join(from, P-without-to) on
// the wrapped FS. This lets `backup` record files under a different path than
// they are read from:
//
//   - --strip-prefix /mnt/snap      (from=/mnt/snap, to=/) stores /mnt/snap/etc as /etc
//   - --add-prefix   /Volumes/data  (from=/, to=/Volumes/data) prepends the prefix
//   - both together rewrite one prefix into another: read /tmp/restore/x,
//     record /Volumes/data/x.
//
// Only OpenFile and Lstat touch the underlying filesystem and therefore remap;
// every other FS method is pure path manipulation and operates in the presented
// ("to") namespace, so it passes straight through via embedding.
type prefixRewrite struct {
	FS
	from string
	to   string
}

// NewPrefixRewrite returns an FS that serves paths presented under "to" from
// their real location under "from" on the wrapped FS. Both must be absolute,
// cleaned paths in the wrapped FS's namespace; the filesystem root means "no
// prefix" on that side.
func NewPrefixRewrite(fs FS, from, to string) FS {
	return &prefixRewrite{FS: fs, from: from, to: to}
}

// real maps a path in the presented ("to") namespace to its location on the
// wrapped FS. It returns ok==false for paths that are strict ancestors of the
// "to" prefix (e.g. "/" or "/Volumes" when to="/Volumes/data"): those are
// synthetic directory nodes introduced by --add-prefix with no real counterpart.
//
// A path at or below "to" maps by stripping "to" and re-rooting the remainder
// under "from"; Join cleans the result, so a leading separator is absorbed and
// name == to maps to from itself.
func (f *prefixRewrite) real(name string) (string, bool) {
	sep := f.FS.Separator()
	if f.to == sep || name == f.to || strings.HasPrefix(name, f.to+sep) {
		return f.FS.Join(f.from, strings.TrimPrefix(name, f.to)), true
	}
	return "", false
}

// syntheticDirInfo returns the metadata for a synthetic --add-prefix ancestor.
func (f *prefixRewrite) syntheticDirInfo(name string) *ExtendedFileInfo {
	return &ExtendedFileInfo{Name: f.FS.Base(name), Mode: syntheticDirMode}
}

func (f *prefixRewrite) OpenFile(name string, flag int, metadataOnly bool) (File, error) {
	if real, ok := f.real(name); ok {
		return f.FS.OpenFile(real, flag, metadataOnly)
	}
	// The archiver only reads metadata for these parent nodes (dirPathToNode),
	// so a fakeFile that answers Stat/ToNode is sufficient.
	return fakeFile{name: name, fi: f.syntheticDirInfo(name)}, nil
}

func (f *prefixRewrite) Lstat(name string) (*ExtendedFileInfo, error) {
	if real, ok := f.real(name); ok {
		return f.FS.Lstat(real)
	}
	return f.syntheticDirInfo(name), nil
}
