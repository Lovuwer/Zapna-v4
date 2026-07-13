package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestReadyStockSheetSourceOpensEligibleVerifiedBytes(t *testing.T) {
	body := []byte("sku,stock\nA,2\n")
	candidate := readyStockSheetSourceCandidateForTest(body)
	store := &readyStockSheetSourceMemoryStore{candidate: candidate}
	providerBody := &trackedStockSheetBody{reader: bytes.NewReader(body)}
	storage := &readyStockSheetSourceStorage{body: providerBody}
	service := &ReadyStockSheetSourceService{store: store, storage: storage, now: func() time.Time { return candidate.ReadyAt.Add(time.Minute) }}

	result, err := service.Open(context.Background(), readyStockSheetSourceRequest(), candidate.UploadID)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if result.Readiness.UploadID != candidate.UploadID || result.Readiness.Scope != candidate.Scope || result.Readiness.Kind != KindStockSheet {
		t.Fatalf("readiness = %#v", result.Readiness)
	}
	got, err := io.ReadAll(result.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Fatalf("body = %q, want %q", got, body)
	}
	if err := result.Body.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if providerBody.closeCount != 1 || len(store.audits) != 1 {
		t.Fatalf("close/audits = %d/%d", providerBody.closeCount, len(store.audits))
	}
	if storage.openContext.Scope != candidate.Scope || storage.openContext.UploadID != candidate.UploadID ||
		storage.openContext.Kind != KindStockSheet || storage.openContext.Phase != storageReferenceFinalized ||
		storage.maximumBytes != candidate.FinalSizeBytes || !bytes.Equal(storage.sealedReference, candidate.SealedStorageReference) {
		t.Fatalf("storage open context/max/reference match = %#v/%d/%t", storage.openContext, storage.maximumBytes,
			bytes.Equal(storage.sealedReference, candidate.SealedStorageReference))
	}
}

func TestReadyStockSheetSourceRejectsIneligibleRowsBeforeStorage(t *testing.T) {
	body := []byte("sku,stock\nA,2\n")
	tests := []struct {
		name   string
		mutate func(*readyStockSheetSourceCandidate)
		want   error
	}{
		{name: "wrong scope", mutate: func(value *readyStockSheetSourceCandidate) {
			value.Scope.OutletID = "00000000-0000-4000-8000-000000000098"
		}, want: ErrUploadNotFound},
		{name: "wrong kind", mutate: func(value *readyStockSheetSourceCandidate) { value.Kind = KindProductImage }, want: ErrUploadNotFound},
		{name: "pending", mutate: func(value *readyStockSheetSourceCandidate) {
			value.State, value.ScanState, value.ProcessingState = StateScanning, ScanQueued, ProcessingNotStarted
		}, want: ProblemScanPending},
		{name: "infected", mutate: func(value *readyStockSheetSourceCandidate) {
			value.State, value.ScanState, value.ProcessingState = StateReady, ScanInfected, ProcessingComplete
		}, want: ProblemScanPending},
		{name: "quarantined", mutate: func(value *readyStockSheetSourceCandidate) {
			value.State, value.ScanState, value.ProcessingState = StateQuarantined, ScanFailed, ProcessingFailed
		}, want: ProblemQuarantined},
		{name: "failed validation", mutate: func(value *readyStockSheetSourceCandidate) {
			value.State, value.ScanState, value.ProcessingState = StateFailedValidation, ScanFailed, ProcessingFailed
		}, want: ProblemNotFinalized},
		{name: "failed processing", mutate: func(value *readyStockSheetSourceCandidate) {
			value.State, value.ScanState, value.ProcessingState = StateFailedProcessing, ScanClean, ProcessingFailed
		}, want: ProblemNotFinalized},
		{name: "cancelled", mutate: func(value *readyStockSheetSourceCandidate) {
			value.State, value.ScanState, value.ProcessingState = StateCancelled, ScanNotRequired, ProcessingNotStarted
		}, want: ProblemNotFinalized},
		{name: "deleted", mutate: func(value *readyStockSheetSourceCandidate) { value.State = StateDeleted }, want: ProblemDeleted},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := readyStockSheetSourceCandidateForTest(body)
			test.mutate(&candidate)
			store := &readyStockSheetSourceMemoryStore{candidate: candidate}
			storage := &readyStockSheetSourceStorage{}
			service := &ReadyStockSheetSourceService{store: store, storage: storage, now: time.Now}
			_, err := service.Open(context.Background(), readyStockSheetSourceRequest(), candidate.UploadID)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if storage.openCount != 0 || len(store.audits) != 0 {
				t.Fatalf("storage opens/audits = %d/%d", storage.openCount, len(store.audits))
			}
		})
	}
}

func TestReadyStockSheetSourceRejectsMalformedReferenceAndAuditFailureBeforeStorage(t *testing.T) {
	body := []byte("sku,stock\nA,2\n")
	t.Run("malformed sealed reference", func(t *testing.T) {
		candidate := readyStockSheetSourceCandidateForTest(body)
		candidate.SealedStorageReference = nil
		providerBody := &trackedStockSheetBody{reader: bytes.NewReader(body)}
		storage := &readyStockSheetSourceStorage{body: providerBody, rejectEmptyReference: true}
		store := &readyStockSheetSourceMemoryStore{candidate: candidate}
		service := &ReadyStockSheetSourceService{store: store, storage: storage, now: time.Now}

		_, err := service.Open(context.Background(), readyStockSheetSourceRequest(), candidate.UploadID)
		if !errors.Is(err, ErrReadyStockSheetSourceVerification) {
			t.Fatalf("error = %v, want stable verification failure", err)
		}
		if storage.openCount != 1 || providerBody.closeCount != 0 || len(store.audits) != 1 {
			t.Fatalf("storage opens/provider closes/audits = %d/%d/%d", storage.openCount, providerBody.closeCount, len(store.audits))
		}
	})

	t.Run("audit failure", func(t *testing.T) {
		candidate := readyStockSheetSourceCandidateForTest(body)
		store := &readyStockSheetSourceMemoryStore{candidate: candidate, auditErr: errors.New("audit unavailable")}
		storage := &readyStockSheetSourceStorage{body: &trackedStockSheetBody{reader: bytes.NewReader(body)}}
		service := &ReadyStockSheetSourceService{store: store, storage: storage, now: time.Now}

		_, err := service.Open(context.Background(), readyStockSheetSourceRequest(), candidate.UploadID)
		if !errors.Is(err, ErrUploadDependency) {
			t.Fatalf("error = %v, want upload dependency", err)
		}
		if storage.openCount != 0 || len(store.audits) != 0 {
			t.Fatalf("storage opens/audits = %d/%d", storage.openCount, len(store.audits))
		}
	})
}

func TestReadyStockSheetSourceClosesProviderBodyReturnedWithError(t *testing.T) {
	body := []byte("sku,stock\nA,2\n")
	candidate := readyStockSheetSourceCandidateForTest(body)
	providerBody := &trackedStockSheetBody{reader: bytes.NewReader(body)}
	storage := &readyStockSheetSourceStorage{body: providerBody, openErr: errors.New("provider endpoint bucket/key detail")}
	service := &ReadyStockSheetSourceService{store: &readyStockSheetSourceMemoryStore{candidate: candidate}, storage: storage, now: time.Now}

	_, err := service.Open(context.Background(), readyStockSheetSourceRequest(), candidate.UploadID)
	if !errors.Is(err, ErrReadyStockSheetSourceVerification) {
		t.Fatalf("error = %v, want stable verification failure", err)
	}
	if providerBody.closeCount != 1 {
		t.Fatalf("provider body close count = %d, want 1", providerBody.closeCount)
	}
	if strings.Contains(err.Error(), "endpoint") || strings.Contains(err.Error(), "bucket") || strings.Contains(err.Error(), "key") {
		t.Fatalf("error leaked provider authority: %v", err)
	}
}

func TestReadyStockSheetSourceVerifiedStreamHandlesTerminalBytesAndEarlyClose(t *testing.T) {
	body := []byte("abc")
	t.Run("n plus EOF verifies", func(t *testing.T) {
		underlying := &trackedStockSheetBody{reader: &terminalEOFReader{body: body}}
		reader := newReadyStockSheetVerifiedBody(underlying, int64(len(body)), stockSheetSHA256(body))
		got, err := io.ReadAll(reader)
		if err != nil || !bytes.Equal(got, body) {
			t.Fatalf("ReadAll = %q, %v", got, err)
		}
		if err := reader.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if underlying.closeCount != 1 {
			t.Fatalf("underlying close count = %d", underlying.closeCount)
		}
	})

	t.Run("early close is stable and closes once", func(t *testing.T) {
		underlying := &trackedStockSheetBody{reader: bytes.NewReader(body)}
		reader := newReadyStockSheetVerifiedBody(underlying, int64(len(body)), stockSheetSHA256(body))
		one := make([]byte, 1)
		if _, err := reader.Read(one); err != nil {
			t.Fatalf("first Read: %v", err)
		}
		first := reader.Close()
		second := reader.Close()
		if !errors.Is(first, ErrReadyStockSheetSourceVerification) || !errors.Is(second, ErrReadyStockSheetSourceVerification) || first.Error() != second.Error() {
			t.Fatalf("Close errors = %v / %v", first, second)
		}
		if underlying.closeCount != 1 {
			t.Fatalf("underlying close count = %d, want 1", underlying.closeCount)
		}
		if _, err := reader.Read(one); !errors.Is(err, ErrReadyStockSheetSourceVerification) || err.Error() != first.Error() {
			t.Fatalf("Read after failure = %v, want %v", err, first)
		}
	})
}

func TestReadyStockSheetSourceVerifiedStreamFailsClosed(t *testing.T) {
	body := []byte("abc")
	tests := []struct {
		name       string
		underlying *trackedStockSheetBody
		size       int64
		hash       string
	}{
		{name: "overflow", underlying: &trackedStockSheetBody{reader: bytes.NewReader(append(append([]byte(nil), body...), 'd'))}, size: int64(len(body)), hash: stockSheetSHA256(body)},
		{name: "short", underlying: &trackedStockSheetBody{reader: bytes.NewReader(body[:2])}, size: int64(len(body)), hash: stockSheetSHA256(body)},
		{name: "hash mismatch", underlying: &trackedStockSheetBody{reader: bytes.NewReader(body)}, size: int64(len(body)), hash: stockSheetSHA256([]byte("abd"))},
		{name: "read error", underlying: &trackedStockSheetBody{reader: &stockSheetErrorReader{body: body[:1], err: errors.New("provider read detail")}}, size: int64(len(body)), hash: stockSheetSHA256(body)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := newReadyStockSheetVerifiedBody(test.underlying, test.size, test.hash)
			_, first := io.ReadAll(reader)
			if !errors.Is(first, ErrReadyStockSheetSourceVerification) {
				t.Fatalf("ReadAll error = %v, want stable verification failure", first)
			}
			second := reader.Close()
			third := reader.Close()
			if !errors.Is(second, ErrReadyStockSheetSourceVerification) || first.Error() != second.Error() || second.Error() != third.Error() {
				t.Fatalf("stable errors = %v / %v / %v", first, second, third)
			}
			if test.underlying.closeCount != 1 {
				t.Fatalf("underlying close count = %d, want 1", test.underlying.closeCount)
			}
		})
	}

	t.Run("underlying close error", func(t *testing.T) {
		underlying := &trackedStockSheetBody{reader: bytes.NewReader(body), closeErr: errors.New("provider close detail")}
		reader := newReadyStockSheetVerifiedBody(underlying, int64(len(body)), stockSheetSHA256(body))
		if _, err := io.ReadAll(reader); err != nil {
			t.Fatalf("ReadAll before close = %v", err)
		}
		first := reader.Close()
		second := reader.Close()
		if !errors.Is(first, ErrReadyStockSheetSourceVerification) || first.Error() != second.Error() || strings.Contains(first.Error(), "provider") {
			t.Fatalf("stable close errors = %v / %v", first, second)
		}
		if underlying.closeCount != 1 {
			t.Fatalf("underlying close count = %d, want 1", underlying.closeCount)
		}
	})
}

type v2033StockSheetUploadReader interface {
	Open(context.Context, UploadRequestContext, string) (ReadyStockSheetSource, error)
}

var _ v2033StockSheetUploadReader = (*ReadyStockSheetSourceService)(nil)

type readyStockSheetSourceMemoryStore struct {
	candidate readyStockSheetSourceCandidate
	audits    []audit.Entry
	auditErr  error
}

func (store *readyStockSheetSourceMemoryStore) WithReadyStockSheetSourceTenant(ctx context.Context, _ UploadRequestContext, fn func(context.Context, readyStockSheetSourceTransaction) error) error {
	before := append([]audit.Entry(nil), store.audits...)
	if err := fn(ctx, store); err != nil {
		store.audits = before
		return err
	}
	return nil
}

func (store *readyStockSheetSourceMemoryStore) GetReadyStockSheetSourceCandidate(_ context.Context, _ Scope, _ string) (readyStockSheetSourceCandidate, error) {
	return store.candidate, nil
}

func (store *readyStockSheetSourceMemoryStore) WriteAudit(_ context.Context, entry audit.Entry) error {
	if store.auditErr != nil {
		return store.auditErr
	}
	store.audits = append(store.audits, entry)
	return nil
}

type readyStockSheetSourceStorage struct {
	UploadStorage
	body                 io.ReadCloser
	openErr              error
	openCount            int
	openContext          storageReferenceContext
	sealedReference      []byte
	maximumBytes         int64
	rejectEmptyReference bool
}

func (storage *readyStockSheetSourceStorage) OpenFinalized(_ context.Context, referenceContext storageReferenceContext, sealedReference []byte, maximumBytes int64) (io.ReadCloser, error) {
	storage.openCount++
	storage.openContext = referenceContext
	storage.sealedReference = append([]byte(nil), sealedReference...)
	storage.maximumBytes = maximumBytes
	if storage.rejectEmptyReference && len(sealedReference) == 0 {
		return nil, errors.New("malformed sealed reference")
	}
	return storage.body, storage.openErr
}

type trackedStockSheetBody struct {
	reader     io.Reader
	closeCount int
	closeErr   error
}

func (body *trackedStockSheetBody) Read(buffer []byte) (int, error) { return body.reader.Read(buffer) }
func (body *trackedStockSheetBody) Close() error {
	body.closeCount++
	return body.closeErr
}

type stockSheetErrorReader struct {
	body []byte
	err  error
	done bool
}

func (reader *stockSheetErrorReader) Read(buffer []byte) (int, error) {
	if reader.done {
		return 0, reader.err
	}
	reader.done = true
	return copy(buffer, reader.body), reader.err
}

type terminalEOFReader struct {
	body []byte
	done bool
}

func (reader *terminalEOFReader) Read(buffer []byte) (int, error) {
	if reader.done {
		return 0, io.EOF
	}
	reader.done = true
	return copy(buffer, reader.body), io.EOF
}

func readyStockSheetSourceRequest() UploadRequestContext {
	request := validFinalizeCommand().Request
	request.ActorType = "service"
	request.ActorID = "service:v2-033-parser"
	return request
}

func readyStockSheetSourceCandidateForTest(body []byte) readyStockSheetSourceCandidate {
	record := readyUploadRecord(KindStockSheet, time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC))
	return readyStockSheetSourceCandidate{
		cleanStockSheetEligibility: cleanStockSheetEligibility{
			Scope: record.Scope, UploadID: record.UploadID, Kind: record.Kind,
			State: record.State, ScanState: record.ScanState, ProcessingState: record.ProcessingState,
			DetectedContentType: record.DetectedContentType, FinalSizeBytes: int64(len(body)),
			ContentSHA256: stockSheetSHA256(body), ReadyAt: record.ReadyAt,
		},
		SealedStorageReference: []byte("sealed-storage-reference"),
	}
}

func stockSheetSHA256(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
