// Package safefile provides a narrow boundary for opening configured files
// without permitting the final path component to escape its parent directory.
package safefile

import (
	"errors"
	"os"
	"path/filepath"
)

var errUnsafePath = errors.New("configured file path is unsafe")

// OpenWithinParent opens an absolute, clean, regular file through an os.Root
// anchored at its parent directory. The final component must not be a symlink.
func OpenWithinParent(path string) (*os.File, error) {
	return openWithinParent(path, nil)
}

func openWithinParent(path string, beforeOpen func()) (*os.File, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.Base(path) == "." {
		return nil, errUnsafePath
	}

	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, errUnsafePath
	}
	defer root.Close()

	info, err := root.Lstat(filepath.Base(path))
	if err != nil || !info.Mode().IsRegular() {
		return nil, errUnsafePath
	}
	if beforeOpen != nil {
		beforeOpen()
	}
	file, err := root.Open(filepath.Base(path))
	if err != nil {
		return nil, errUnsafePath
	}
	openedInfo, err := file.Stat()
	if err != nil || !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
		_ = file.Close()
		return nil, errUnsafePath
	}
	return file, nil
}
