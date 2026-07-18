package uploads

import (
	"context"
	"io"
	"time"
)

type uploadTransferConstraints struct {
	ContentType string
	SizeBytes   int64
	SHA256      string
}

type signedTransferTarget struct {
	URL       string            `json:"url"`
	Fields    map[string]string `json:"fields"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type uploadObjectInspection struct {
	VersionID            string
	ContentLength        int64
	DeclaredContentType  string
	DeclaredChecksum     string
	ServerSideEncryption string
	KMSKeyID             string
	DeclaredMetadata     map[string]string
}

type processedVariantWrite struct {
	Name        VariantName
	ContentType string
	SizeBytes   int64
	SHA256      string
	Body        io.Reader
}

// processedVariantWriteResult keeps provider cleanup authority inside the
// upload storage boundary. Public references alone must never be parsed back
// into bucket keys or versions by worker code.
type processedVariantWriteResult struct {
	PublicReference          string
	OpaqueReference          string
	StorageReferenceEnvelope []byte
	Created                  bool
	retentionDisposition     processedVariantRetentionDisposition
}

type processedVariantObject struct {
	ContentType   string
	ContentLength int64
	SHA256        string
	ETag          string
	Body          io.ReadCloser
}

type processedVariantRetentionDisposition uint8

const (
	processedVariantRetentionNone processedVariantRetentionDisposition = iota
	processedVariantPossiblyRetained
)

func (result processedVariantWriteResult) possiblyRetained() bool {
	return result.retentionDisposition == processedVariantPossiblyRetained
}

// UploadStorage is the only upload-domain boundary that may turn a sealed
// storage reference into provider authority. Signed material is returned only
// by SignTransferTarget and is never represented by safe metadata.
type UploadStorage interface {
	CreatePendingReference(ctx context.Context, referenceContext storageReferenceContext) ([]byte, error)
	SignTransferTarget(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte, constraints uploadTransferConstraints) (signedTransferTarget, error)
	InspectPending(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte) (uploadObjectInspection, error)
	SealFinalizedReference(pendingContext storageReferenceContext, finalizedContext storageReferenceContext, sealedPending []byte, versionID string) ([]byte, error)
	OpenFinalized(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte, maximumBytes int64) (io.ReadCloser, error)
	PutProcessedVariant(ctx context.Context, referenceContext storageReferenceContext, variant processedVariantWrite) (processedVariantWriteResult, error)
	OpenProcessedVariant(ctx context.Context, referenceContext variantStorageReferenceContext, sealedReference []byte, maximumBytes int64) (processedVariantObject, error)
	AbandonPending(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte, versionID string) error
	DeleteFinalized(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte) error
}
