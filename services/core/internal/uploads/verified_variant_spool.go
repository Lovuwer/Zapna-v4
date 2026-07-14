package uploads

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"sync"
)

type variantSpoolFile interface {
	io.Reader
	io.Writer
	io.Seeker
	io.Closer
	Name() string
	Chmod(os.FileMode) error
	Sync() error
}

type variantSpoolOperations struct {
	createTemp func(string, string) (variantSpoolFile, error)
	remove     func(string) error
}

func defaultVariantSpoolOperations() variantSpoolOperations {
	return variantSpoolOperations{
		createTemp: func(directory string, pattern string) (variantSpoolFile, error) {
			return os.CreateTemp(directory, pattern)
		},
		remove: os.Remove,
	}
}

// verifiedVariantSpool is the only body returned by the variant origin. The
// provider body has already reached its terminal result and closed before this
// seekable file can be observed by an HTTP adapter.
type verifiedVariantSpool struct {
	mu      sync.Mutex
	file    variantSpoolFile
	remove  func(string) error
	name    string
	closed  bool
	failure error
}

func newVerifiedVariantSpool(
	object processedVariantObject,
	expectedSHA256 string,
	directory string,
	operations variantSpoolOperations,
) (*verifiedVariantSpool, error) {
	if operations.createTemp == nil || operations.remove == nil || object.Body == nil {
		closeProcessedVariantObjectBody(object)
		return nil, ErrVariantOriginVerification
	}
	providerBody := object.Body
	providerClosed := false
	closeProvider := func() error {
		if providerClosed {
			return nil
		}
		providerClosed = true
		if providerBody.Close() != nil {
			return ErrVariantOriginVerification
		}
		return nil
	}
	defer func() { _ = closeProvider() }()

	if directory == "" || !validProcessedVariantContentType(object.ContentType) ||
		!validProcessedVariantContentLength(object.ContentLength, MaxProductImageBytes) ||
		!validLowercaseSHA256(expectedSHA256) || object.SHA256 != expectedSHA256 ||
		!validProcessedVariantStrongEntityTag(object.ETag) {
		return nil, ErrVariantOriginVerification
	}

	file, err := operations.createTemp(directory, "zapna-variant-*.spool")
	if err != nil || file == nil || file.Name() == "" {
		if file != nil {
			_ = file.Close()
			_ = operations.remove(file.Name())
		}
		return nil, ErrVariantOriginVerification
	}
	spool := &verifiedVariantSpool{file: file, remove: operations.remove, name: file.Name()}
	cleanupFailure := func() (*verifiedVariantSpool, error) {
		_ = spool.closeAndRemove()
		return nil, ErrVariantOriginVerification
	}

	if err := file.Chmod(0o600); err != nil {
		return cleanupFailure()
	}
	hasher := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(file, hasher), io.LimitReader(providerBody, object.ContentLength+1))
	providerCloseErr := closeProvider()
	if copyErr != nil || providerCloseErr != nil || written != object.ContentLength ||
		!sameSHA256(expectedSHA256, hex.EncodeToString(hasher.Sum(nil))) {
		return cleanupFailure()
	}
	if err := file.Sync(); err != nil {
		return cleanupFailure()
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return cleanupFailure()
	}
	return spool, nil
}

func closeProcessedVariantObjectBody(object processedVariantObject) {
	if object.Body != nil {
		_ = object.Body.Close()
	}
}

func (spool *verifiedVariantSpool) Read(buffer []byte) (int, error) {
	if spool == nil {
		return 0, ErrVariantOriginVerification
	}
	spool.mu.Lock()
	defer spool.mu.Unlock()
	if spool.file == nil || spool.closed {
		if spool.failure != nil {
			return 0, spool.failure
		}
		return 0, ErrVariantOriginVerification
	}
	n, err := spool.file.Read(buffer)
	if n < 0 || n > len(buffer) || (err != nil && !errors.Is(err, io.EOF)) {
		spool.failure = ErrVariantOriginVerification
		_ = spool.closeAndRemoveLocked()
		if n < 0 {
			n = 0
		}
		return n, ErrVariantOriginVerification
	}
	return n, err
}

func (spool *verifiedVariantSpool) Close() error {
	if spool == nil {
		return ErrVariantOriginVerification
	}
	spool.mu.Lock()
	defer spool.mu.Unlock()
	return spool.closeAndRemoveLocked()
}

func (spool *verifiedVariantSpool) closeAndRemove() error {
	spool.mu.Lock()
	defer spool.mu.Unlock()
	return spool.closeAndRemoveLocked()
}

func (spool *verifiedVariantSpool) closeAndRemoveLocked() error {
	if spool.closed {
		return spool.failure
	}
	spool.closed = true
	var closeErr error
	if spool.file == nil || spool.file.Close() != nil {
		closeErr = ErrVariantOriginVerification
	}
	var removeErr error
	if spool.remove == nil || spool.name == "" || spool.remove(spool.name) != nil {
		removeErr = ErrVariantOriginVerification
	}
	if errors.Join(closeErr, removeErr) != nil {
		spool.failure = ErrVariantOriginVerification
	}
	return spool.failure
}
