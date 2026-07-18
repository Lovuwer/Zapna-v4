package safefile

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenWithinParentAcceptsOnlyAbsoluteRegularFiles(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "provider.env")
	if err := os.WriteFile(path, []byte("bounded"), 0o600); err != nil {
		t.Fatal(err)
	}

	file, err := OpenWithinParent(path)
	if err != nil {
		t.Fatalf("OpenWithinParent() error = %v", err)
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "bounded" {
		t.Fatalf("content = %q", content)
	}

	if _, err := OpenWithinParent("provider.env"); err == nil {
		t.Fatal("OpenWithinParent() accepted a relative path")
	}
	if _, err := OpenWithinParent(directory); err == nil {
		t.Fatal("OpenWithinParent() accepted a directory")
	}
}

func TestOpenWithinParentRejectsSymlinkEscape(t *testing.T) {
	directory := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.env")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(directory, "provider.env")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if _, err := OpenWithinParent(link); err == nil {
		t.Fatal("OpenWithinParent() followed a symlink outside its parent")
	}
}

func TestOpenWithinParentRejectsFinalComponentSwap(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "provider.env")
	replacement := filepath.Join(directory, "replacement.env")
	retained := filepath.Join(directory, "retained.env")
	if err := os.WriteFile(path, []byte("expected"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(replacement, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := openWithinParent(path, func() {
		if renameErr := os.Rename(path, retained); renameErr != nil {
			t.Fatal(renameErr)
		}
		if renameErr := os.Rename(replacement, path); renameErr != nil {
			t.Fatal(renameErr)
		}
	})
	if err == nil {
		t.Fatal("OpenWithinParent() accepted a swapped final component")
	}
}
