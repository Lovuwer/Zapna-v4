package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"time"

	"github.com/zapna/core/internal/audit"
)

var ErrReadyStockSheetSourceVerification = errors.New("ready stock-sheet source verification failed")

type ReadyStockSheetSource struct {
	Readiness StockSheetReadiness
	Body      io.ReadCloser
}

type ReadyStockSheetSourceStore interface {
	WithReadyStockSheetSourceTenant(context.Context, UploadRequestContext, func(context.Context, readyStockSheetSourceTransaction) error) error
}

type readyStockSheetSourceTransaction interface {
	GetReadyStockSheetSourceCandidate(context.Context, Scope, string) (readyStockSheetSourceCandidate, error)
	WriteAudit(context.Context, audit.Entry) error
}

type readyStockSheetSourceCandidate struct {
	cleanStockSheetEligibility
	SealedStorageReference []byte
}

type ReadyStockSheetSourceService struct {
	store   ReadyStockSheetSourceStore
	storage UploadStorage
	now     func() time.Time
}

func NewReadyStockSheetSourceService(store ReadyStockSheetSourceStore, storage UploadStorage, now func() time.Time) *ReadyStockSheetSourceService {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &ReadyStockSheetSourceService{store: store, storage: storage, now: now}
}

func (service *ReadyStockSheetSourceService) Open(
	ctx context.Context,
	request UploadRequestContext,
	uploadID string,
) (ReadyStockSheetSource, error) {
	if service == nil || service.store == nil || service.storage == nil || service.now == nil {
		return ReadyStockSheetSource{}, ErrUploadConfiguration
	}
	if err := validateUploadRequestContext(request, uploadID); err != nil {
		return ReadyStockSheetSource{}, err
	}

	var candidate readyStockSheetSourceCandidate
	var readiness StockSheetReadiness
	err := service.store.WithReadyStockSheetSourceTenant(ctx, request, func(ctx context.Context, tx readyStockSheetSourceTransaction) error {
		loaded, err := tx.GetReadyStockSheetSourceCandidate(ctx, request.Scope, uploadID)
		if err != nil {
			return err
		}
		eligible := loaded.cleanStockSheetEligibility
		readiness, err = evaluateCleanStockSheetReadiness(eligible, request.Scope, uploadID)
		if err != nil {
			return err
		}
		candidate = loaded
		return tx.WriteAudit(ctx, readinessAudit(
			request,
			readinessSubjectFromCleanStockSheet(eligible),
			"upload.ready_stock_sheet_source.open",
			"openReadyStockSheetSource",
			service.now().UTC(),
			nil,
		))
	})
	if err != nil {
		return ReadyStockSheetSource{}, mapReadinessError(err)
	}

	body, err := service.storage.OpenFinalized(ctx, storageReferenceContext{
		Scope: candidate.Scope, UploadID: candidate.UploadID, Kind: candidate.Kind, Phase: storageReferenceFinalized,
	}, append([]byte(nil), candidate.SealedStorageReference...), candidate.FinalSizeBytes)
	if err != nil || body == nil {
		if body != nil {
			_ = body.Close()
		}
		return ReadyStockSheetSource{}, ErrReadyStockSheetSourceVerification
	}
	return ReadyStockSheetSource{
		Readiness: readiness,
		Body:      newReadyStockSheetVerifiedBody(body, candidate.FinalSizeBytes, candidate.ContentSHA256),
	}, nil
}

type verifiedReadCloser struct {
	body         io.ReadCloser
	hasher       hash.Hash
	expectedSize int64
	expectedHash string
	readBytes    int64
	verified     bool
	closed       bool
	failure      error
}

func newReadyStockSheetVerifiedBody(body io.ReadCloser, expectedSize int64, expectedHash string) *verifiedReadCloser {
	return &verifiedReadCloser{
		body: body, hasher: sha256.New(), expectedSize: expectedSize, expectedHash: expectedHash,
	}
}

func (body *verifiedReadCloser) Read(buffer []byte) (int, error) {
	if body == nil || body.body == nil || body.hasher == nil {
		return 0, ErrReadyStockSheetSourceVerification
	}
	if body.failure != nil {
		return 0, body.failure
	}
	if body.closed {
		return 0, io.EOF
	}
	if body.verified {
		return 0, io.EOF
	}
	if len(buffer) == 0 {
		return 0, nil
	}
	remaining := body.expectedSize + 1 - body.readBytes
	if remaining <= 0 {
		return 0, body.fail()
	}
	if int64(len(buffer)) > remaining {
		buffer = buffer[:remaining]
	}

	n, readErr := body.body.Read(buffer)
	if n < 0 || n > len(buffer) {
		return 0, body.fail()
	}
	if n > 0 {
		_, _ = body.hasher.Write(buffer[:n])
		body.readBytes += int64(n)
	}
	if body.readBytes > body.expectedSize {
		return n, body.fail()
	}
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return n, body.fail()
	}
	if errors.Is(readErr, io.EOF) {
		if body.readBytes != body.expectedSize || !sameSHA256(body.expectedHash, hex.EncodeToString(body.hasher.Sum(nil))) {
			return n, body.fail()
		}
		body.verified = true
		return n, io.EOF
	}
	return n, nil
}

func (body *verifiedReadCloser) Close() error {
	if body == nil {
		return ErrReadyStockSheetSourceVerification
	}
	if body.closed {
		return body.failure
	}
	body.closed = true
	if !body.verified && body.failure == nil {
		body.failure = ErrReadyStockSheetSourceVerification
	}
	if body.body == nil || body.body.Close() != nil {
		body.failure = ErrReadyStockSheetSourceVerification
	}
	return body.failure
}

func (body *verifiedReadCloser) fail() error {
	if body.failure == nil {
		body.failure = ErrReadyStockSheetSourceVerification
	}
	return body.failure
}
