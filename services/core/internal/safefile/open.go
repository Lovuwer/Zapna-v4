// Package safefile provides a narrow boundary for opening configured files
// without permitting the final path component to escape its parent directory.
package safefile

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

var errUnsafePath = errors.New("configured file path is unsafe")

// OpenWithinParent opens an absolute, clean, regular file through an os.Root
// anchored at its parent directory. The final component must not be a symlink.
func OpenWithinParent(path string) (*os.File, error) {
	return openWithinParent(path, nil)
}

// ReadExactLineWithinParent reads one bounded, non-empty, canonical UTF-8
// line. A single final LF is accepted for mounted-secret compatibility.
func ReadExactLineWithinParent(path string, maximum int) ([]byte, error) {
	if maximum <= 0 || maximum > 1<<20 {
		return nil, errUnsafePath
	}
	file, err := OpenWithinParent(path)
	if err != nil {
		return nil, errUnsafePath
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(maximum)+2))
	if err != nil || len(data) == 0 || len(data) > maximum+1 || bytes.IndexByte(data, 0) >= 0 || bytes.IndexByte(data, '\r') >= 0 {
		return nil, errUnsafePath
	}
	if data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
	}
	if len(data) == 0 || len(data) > maximum || bytes.IndexByte(data, '\n') >= 0 || !utf8.Valid(data) || !bytes.Equal(data, bytes.TrimSpace(data)) {
		return nil, errUnsafePath
	}
	return append([]byte(nil), data...), nil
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
