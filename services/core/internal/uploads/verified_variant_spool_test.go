package uploads

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestVerifiedVariantSpoolVerifiesBeforeExposureAndRemovesOnClose(t *testing.T) {
	body := []byte("verified variant")
	provider := &variantOriginProviderBody{Reader: bytes.NewReader(body)}
	directory := t.TempDir()
	spool, err := newVerifiedVariantSpool(processedVariantObject{
		ContentType: MIMEImagePNG, ContentLength: int64(len(body)), SHA256: variantOriginSHA256(body),
		ETag: `"etag"`, Body: provider,
	}, variantOriginSHA256(body), directory, defaultVariantSpoolOperations())
	if err != nil {
		t.Fatalf("newVerifiedVariantSpool: %v", err)
	}
	t.Cleanup(func() { _ = spool.Close() })
	if provider.closeCount != 1 {
		t.Fatalf("provider close count=%d", provider.closeCount)
	}
	info, err := os.Stat(spool.name)
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("spool mode=%v error=%v", info.Mode().Perm(), err)
	}
	got, err := io.ReadAll(spool)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("verified read=%q error=%v", got, err)
	}
	if err := spool.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := os.Stat(spool.name); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("spool still exists: %v", err)
	}
}

func TestVerifiedVariantSpoolRejectsBodyAndMetadataFailures(t *testing.T) {
	body := []byte("abc")
	tests := []struct {
		name       string
		object     processedVariantObject
		expected   string
		wantClosed bool
	}{
		{name: "short", object: spoolObject(body[:2], 3, variantOriginSHA256(body)), expected: variantOriginSHA256(body), wantClosed: true},
		{name: "extra", object: spoolObject(append(append([]byte(nil), body...), 'd'), 3, variantOriginSHA256(body)), expected: variantOriginSHA256(body), wantClosed: true},
		{name: "same length corruption", object: spoolObject([]byte("abd"), 3, variantOriginSHA256(body)), expected: variantOriginSHA256(body), wantClosed: true},
		{name: "metadata hash mismatch", object: spoolObject(body, 3, strings.Repeat("b", 64)), expected: variantOriginSHA256(body), wantClosed: true},
		{name: "oversized declaration", object: spoolObject(body, MaxProductImageBytes+1, variantOriginSHA256(body)), expected: variantOriginSHA256(body), wantClosed: true},
		{name: "missing body", object: processedVariantObject{ContentType: MIMEImagePNG, ContentLength: 3, SHA256: variantOriginSHA256(body), ETag: `"etag"`}, expected: variantOriginSHA256(body)},
		{name: "bad content type", object: processedVariantObject{ContentType: "text/plain", ContentLength: 3, SHA256: variantOriginSHA256(body), ETag: `"etag"`, Body: &variantOriginProviderBody{Reader: bytes.NewReader(body)}}, expected: variantOriginSHA256(body), wantClosed: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spool, err := newVerifiedVariantSpool(test.object, test.expected, t.TempDir(), defaultVariantSpoolOperations())
			if !errors.Is(err, ErrVariantOriginVerification) || spool != nil {
				t.Fatalf("spool=%#v error=%v", spool, err)
			}
			if body, ok := test.object.Body.(*variantOriginProviderBody); ok && test.wantClosed && body.closeCount != 1 {
				t.Fatalf("provider close count=%d", body.closeCount)
			}
		})
	}
}

func TestVerifiedVariantSpoolRejectsReadCloseAndFilesystemFailures(t *testing.T) {
	body := []byte("abc")
	t.Run("provider read error", func(t *testing.T) {
		provider := &variantOriginProviderBody{Reader: &variantOriginFailingReader{data: []byte("a"), err: errors.New("provider detail")}}
		object := spoolObject(body, 3, variantOriginSHA256(body))
		object.Body = provider
		assertVariantSpoolFailure(t, object, defaultVariantSpoolOperations())
		if provider.closeCount != 1 {
			t.Fatalf("provider close count=%d", provider.closeCount)
		}
	})
	t.Run("provider close error", func(t *testing.T) {
		object := spoolObject(body, 3, variantOriginSHA256(body))
		object.Body.(*variantOriginProviderBody).closeErr = errors.New("provider close detail")
		assertVariantSpoolFailure(t, object, defaultVariantSpoolOperations())
	})
	for _, test := range []struct {
		name   string
		mutate func(*memoryVariantSpoolFile, *variantSpoolOperations)
	}{
		{name: "create", mutate: func(_ *memoryVariantSpoolFile, ops *variantSpoolOperations) {
			ops.createTemp = func(string, string) (variantSpoolFile, error) { return nil, errors.New("create") }
		}},
		{name: "chmod", mutate: func(file *memoryVariantSpoolFile, _ *variantSpoolOperations) { file.chmodErr = errors.New("chmod") }},
		{name: "write", mutate: func(file *memoryVariantSpoolFile, _ *variantSpoolOperations) { file.writeErr = errors.New("write") }},
		{name: "sync", mutate: func(file *memoryVariantSpoolFile, _ *variantSpoolOperations) { file.syncErr = errors.New("sync") }},
		{name: "rewind", mutate: func(file *memoryVariantSpoolFile, _ *variantSpoolOperations) { file.seekErr = errors.New("seek") }},
		{name: "remove during cleanup", mutate: func(file *memoryVariantSpoolFile, ops *variantSpoolOperations) {
			file.writeErr = errors.New("write")
			ops.remove = func(string) error { return errors.New("remove") }
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			file := &memoryVariantSpoolFile{name: filepath.Join(t.TempDir(), "spool")}
			ops := variantSpoolOperations{
				createTemp: func(string, string) (variantSpoolFile, error) { return file, nil },
				remove:     func(string) error { file.removed = true; return nil },
			}
			test.mutate(file, &ops)
			assertVariantSpoolFailure(t, spoolObject(body, 3, variantOriginSHA256(body)), ops)
			if test.name != "create" && !file.closed {
				t.Fatal("failed spool file was not closed")
			}
		})
	}
}

func TestVerifiedVariantSpoolCloseReportsCloseAndRemoveFailuresStably(t *testing.T) {
	for _, test := range []struct {
		name      string
		closeErr  error
		removeErr error
	}{
		{name: "close", closeErr: errors.New("close")},
		{name: "remove", removeErr: errors.New("remove")},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := []byte("abc")
			file := &memoryVariantSpoolFile{name: "memory", closeErr: test.closeErr}
			ops := variantSpoolOperations{
				createTemp: func(string, string) (variantSpoolFile, error) { return file, nil },
				remove:     func(string) error { file.removed = true; return test.removeErr },
			}
			spool, err := newVerifiedVariantSpool(spoolObject(body, 3, variantOriginSHA256(body)), variantOriginSHA256(body), "ignored", ops)
			if err != nil {
				t.Fatalf("create spool: %v", err)
			}
			first := spool.Close()
			second := spool.Close()
			if !errors.Is(first, ErrVariantOriginVerification) || first.Error() != second.Error() || !file.removed {
				t.Fatalf("close errors=%v/%v removed=%v", first, second, file.removed)
			}
		})
	}
}

func TestVerifiedVariantSpoolReadFailureIsGenericAndRemovesSpool(t *testing.T) {
	body := []byte("abc")
	file := &memoryVariantSpoolFile{name: "memory", readErr: errors.New("local spool path detail")}
	ops := variantSpoolOperations{
		createTemp: func(string, string) (variantSpoolFile, error) { return file, nil },
		remove:     func(string) error { file.removed = true; return nil },
	}
	spool, err := newVerifiedVariantSpool(spoolObject(body, 3, variantOriginSHA256(body)), variantOriginSHA256(body), "ignored", ops)
	if err != nil {
		t.Fatalf("create spool: %v", err)
	}
	buffer := make([]byte, 3)
	_, first := spool.Read(buffer)
	second := spool.Close()
	if !errors.Is(first, ErrVariantOriginVerification) || first.Error() != second.Error() ||
		strings.Contains(first.Error(), "path") || !file.closed || !file.removed {
		t.Fatalf("read/close=%v/%v closed=%v removed=%v", first, second, file.closed, file.removed)
	}
}

func assertVariantSpoolFailure(t *testing.T, object processedVariantObject, ops variantSpoolOperations) {
	t.Helper()
	spool, err := newVerifiedVariantSpool(object, variantOriginSHA256([]byte("abc")), t.TempDir(), ops)
	if !errors.Is(err, ErrVariantOriginVerification) || spool != nil || strings.Contains(err.Error(), "provider") {
		t.Fatalf("spool=%#v error=%v", spool, err)
	}
}

func spoolObject(body []byte, length int64, digest string) processedVariantObject {
	return processedVariantObject{
		ContentType: MIMEImagePNG, ContentLength: length, SHA256: digest, ETag: `"etag"`,
		Body: &variantOriginProviderBody{Reader: bytes.NewReader(body)},
	}
}

func variantOriginSHA256(body []byte) string {
	digest := sha256Bytes(body)
	return digest
}

func sha256Bytes(body []byte) string {
	hash := sha256.Sum256(body)
	return hex.EncodeToString(hash[:])
}

type variantOriginFailingReader struct {
	data []byte
	err  error
	done bool
}

func (reader *variantOriginFailingReader) Read(buffer []byte) (int, error) {
	if !reader.done {
		reader.done = true
		return copy(buffer, reader.data), nil
	}
	return 0, reader.err
}

type memoryVariantSpoolFile struct {
	bytes.Reader
	contents bytes.Buffer
	name     string
	writeErr error
	readErr  error
	syncErr  error
	seekErr  error
	chmodErr error
	closeErr error
	closed   bool
	removed  bool
}

func (file *memoryVariantSpoolFile) Read(buffer []byte) (int, error) {
	if file.readErr != nil {
		return 0, file.readErr
	}
	return file.Reader.Read(buffer)
}

func (file *memoryVariantSpoolFile) Write(buffer []byte) (int, error) {
	if file.writeErr != nil {
		return 0, file.writeErr
	}
	return file.contents.Write(buffer)
}

func (file *memoryVariantSpoolFile) Sync() error { return file.syncErr }

func (file *memoryVariantSpoolFile) Seek(offset int64, whence int) (int64, error) {
	if file.seekErr != nil {
		return 0, file.seekErr
	}
	file.Reader.Reset(file.contents.Bytes())
	return file.Reader.Seek(offset, whence)
}

func (file *memoryVariantSpoolFile) Close() error            { file.closed = true; return file.closeErr }
func (file *memoryVariantSpoolFile) Name() string            { return file.name }
func (file *memoryVariantSpoolFile) Chmod(os.FileMode) error { return file.chmodErr }
