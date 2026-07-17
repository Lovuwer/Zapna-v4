package uploads

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilesystemRecoveryInputOpensOnlyCanonicalRecoveryArtifacts(t *testing.T) {
	root := t.TempDir()
	for _, name := range recoveryArtifactFilenames() {
		if err := os.WriteFile(filepath.Join(root, name), []byte("verified"), 0o600); err != nil {
			t.Fatalf("write %q: %v", name, err)
		}
	}
	source, err := NewFilesystemRecoveryInput(root)
	if err != nil {
		t.Fatalf("new source: %v", err)
	}
	for _, name := range recoveryArtifactFilenames() {
		reader, openErr := source.OpenRecoveryArtifact(t.Context(), name)
		if openErr != nil {
			t.Fatalf("open %q: %v", name, openErr)
		}
		_ = reader.Close()
	}
	for _, name := range []string{
		"recovery-manifest.json",
		"../postgres.dump",
		"objects/aa/" + strings.Repeat("a", 64),
	} {
		if _, err := source.OpenRecoveryArtifact(context.Background(), name); err == nil {
			t.Fatalf("unsafe artifact accepted: %q", name)
		}
	}
}

func TestFilesystemRecoveryInputOpensOnlyCanonicalRegularObjects(t *testing.T) {
	root := t.TempDir()
	logicalID := strings.Repeat("ab", 32)
	relative, err := recoveryBackupPath(logicalID)
	if err != nil {
		t.Fatalf("backup path: %v", err)
	}
	target := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(target, []byte("recovered"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	source, err := NewFilesystemRecoveryInput(root)
	if err != nil {
		t.Fatalf("new source: %v", err)
	}
	reader, err := source.OpenRecoveryObject(t.Context(), relative)
	if err != nil {
		t.Fatalf("open canonical object: %v", err)
	}
	body, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil || closeErr != nil || string(body) != "recovered" {
		t.Fatalf("body=%q read=%v close=%v", body, readErr, closeErr)
	}
	for _, path := range []string{
		"../objects/" + logicalID[:2] + "/" + logicalID,
		"objects/ff/" + logicalID,
		"objects/" + logicalID[:2] + "/" + logicalID + "/extra",
	} {
		if _, err := source.OpenRecoveryObject(t.Context(), path); err == nil {
			t.Fatalf("unsafe path accepted: %q", path)
		}
	}
}

func TestFilesystemRecoveryInputRejectsSymlinkedObjectsAndArtifacts(t *testing.T) {
	root := t.TempDir()
	logicalID := strings.Repeat("cd", 32)
	relative, err := recoveryBackupPath(logicalID)
	if err != nil {
		t.Fatalf("backup path: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	target := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	source, err := NewFilesystemRecoveryInput(root)
	if err != nil {
		t.Fatalf("new source: %v", err)
	}
	if _, err := source.OpenRecoveryObject(t.Context(), relative); err == nil {
		t.Fatal("symlinked recovery object accepted")
	}
	artifact := filepath.Join(root, recoveryDatabaseFilename)
	if err := os.Symlink(outside, artifact); err != nil {
		t.Skipf("artifact symlink unavailable: %v", err)
	}
	if _, err := source.OpenRecoveryArtifact(t.Context(), recoveryDatabaseFilename); err == nil {
		t.Fatal("symlinked recovery artifact accepted")
	}
}
