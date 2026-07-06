package fs

// prefixStrip is an FS decorator that presents the subtree under a prefix as if
// it were rooted at the filesystem root. A path P handed to this FS is served
// from Join(prefix, P) on the wrapped FS. This lets `backup --strip-prefix`
// record files without their mount-point/prefix (e.g. an LVM snapshot mounted
// at /mnt/snap is stored as /etc rather than /mnt/snap/etc).
//
// Only OpenFile and Lstat touch the underlying filesystem and therefore remap;
// every other FS method is pure path manipulation and operates in the
// presented (stripped) namespace, so it passes straight through via embedding.
type prefixStrip struct {
	FS
	prefix string
}

// NewPrefixStrip returns an FS that serves the wrapped FS as if rooted at prefix.
// prefix must be an absolute, cleaned path in the wrapped FS's namespace.
func NewPrefixStrip(fs FS, prefix string) FS {
	return &prefixStrip{FS: fs, prefix: prefix}
}

// real maps a path in the presented namespace to its location on the wrapped
// FS. Join cleans the result, so a leading separator on name is absorbed and
// "/" maps to prefix itself.
func (f *prefixStrip) real(name string) string {
	return f.FS.Join(f.prefix, name)
}

func (f *prefixStrip) OpenFile(name string, flag int, metadataOnly bool) (File, error) {
	return f.FS.OpenFile(f.real(name), flag, metadataOnly)
}

func (f *prefixStrip) Lstat(name string) (*ExtendedFileInfo, error) {
	return f.FS.Lstat(f.real(name))
}
