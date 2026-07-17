package uploads

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var errFilesystemRecoveryInput = errors.New("filesystem recovery input is invalid")

type FilesystemRecoveryInput struct {
	root     string
	rootInfo os.FileInfo
}

func NewFilesystemRecoveryInput(root string) (*FilesystemRecoveryInput, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) != root || strings.ContainsRune(root, '\x00') {
		return nil, errFilesystemRecoveryInput
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errFilesystemRecoveryInput
	}
	return &FilesystemRecoveryInput{root: root, rootInfo: info}, nil
}

func (source *FilesystemRecoveryInput) OpenRecoveryObject(ctx context.Context, path string) (io.ReadCloser, error) {
	parts := strings.Split(path, "/")
	if len(parts) != 3 || parts[0] != "objects" || !validLowercaseSHA256(parts[2]) ||
		parts[1] != parts[2][:2] {
		return nil, errFilesystemRecoveryInput
	}
	expected, err := recoveryBackupPath(parts[2])
	if err != nil || path != expected {
		return nil, errFilesystemRecoveryInput
	}
	return source.openRegular(ctx, filepath.FromSlash(path), true)
}

func (source *FilesystemRecoveryInput) OpenRecoveryArtifact(ctx context.Context, name string) (io.ReadCloser, error) {
	if !knownRecoveryArtifact(name) {
		return nil, errFilesystemRecoveryInput
	}
	return source.openRegular(ctx, name, false)
}

func (source *FilesystemRecoveryInput) openRegular(
	ctx context.Context,
	relative string,
	requireObjectDirectories bool,
) (io.ReadCloser, error) {
	if source == nil || ctx == nil {
		return nil, errFilesystemRecoveryInput
	}
	root, err := os.OpenRoot(source.root)
	if err != nil {
		return nil, errFilesystemRecoveryInput
	}
	defer root.Close()
	rootInfo, err := root.Stat(".")
	if err != nil || !os.SameFile(source.rootInfo, rootInfo) {
		return nil, errFilesystemRecoveryInput
	}
	if requireObjectDirectories {
		for _, current := range []string{
			filepath.Dir(filepath.Dir(relative)),
			filepath.Dir(relative),
		} {
			info, statErr := root.Lstat(current)
			if statErr != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, errFilesystemRecoveryInput
			}
		}
	}
	info, err := root.Lstat(relative)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errFilesystemRecoveryInput
	}
	file, err := root.Open(relative)
	if err != nil {
		return nil, errFilesystemRecoveryInput
	}
	openedInfo, err := file.Stat()
	if err != nil || !os.SameFile(info, openedInfo) {
		_ = file.Close()
		return nil, errFilesystemRecoveryInput
	}
	select {
	case <-ctx.Done():
		_ = file.Close()
		return nil, ctx.Err()
	default:
		return file, nil
	}
}
