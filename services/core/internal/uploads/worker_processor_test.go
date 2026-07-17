package uploads

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestUploadWorkerProcessorConfigurationMatchesDatabaseTimingPolicy(t *testing.T) {
	valid := UploadWorkerProcessorConfig{
		Storage: &finalizerUploadStorage{}, Scanner: workerProcessorScannerStub{}, AuditWriter: &audit.MemoryWriter{},
		LeaseDuration: 2 * time.Minute, RetryDelay: 5 * time.Second, PolicyRecheck: 30 * time.Second,
	}
	if _, err := NewUploadWorkerProcessor(valid); err != nil {
		t.Fatalf("valid timing policy rejected: %v", err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*UploadWorkerProcessorConfig)
	}{
		{name: "lease below exact policy", mutate: func(config *UploadWorkerProcessorConfig) { config.LeaseDuration-- }},
		{name: "lease above exact policy", mutate: func(config *UploadWorkerProcessorConfig) { config.LeaseDuration++ }},
		{name: "retry below base", mutate: func(config *UploadWorkerProcessorConfig) { config.RetryDelay-- }},
		{name: "retry above base", mutate: func(config *UploadWorkerProcessorConfig) { config.RetryDelay++ }},
		{name: "policy below database minimum", mutate: func(config *UploadWorkerProcessorConfig) { config.PolicyRecheck = 5*time.Second - 1 }},
		{name: "policy above database maximum", mutate: func(config *UploadWorkerProcessorConfig) { config.PolicyRecheck = 5*time.Minute + 1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if _, err := NewUploadWorkerProcessor(candidate); err == nil {
				t.Fatal("database-incompatible timing policy accepted")
			}
		})
	}
}

func TestUploadWorkerProcessorPersistsVariantAuthorityAtomically(t *testing.T) {
	writes := []processedVariantWriteResult{
		{PublicReference: "/variants/staging/" + strings.Repeat("a", 64), OpaqueReference: strings.Repeat("a", 64), StorageReferenceEnvelope: bytes.Repeat([]byte{0x91}, 96)},
		{PublicReference: "https://images.example.test/assets/variants/staging/" + strings.Repeat("b", 64), OpaqueReference: strings.Repeat("b", 64), StorageReferenceEnvelope: bytes.Repeat([]byte{0x92}, 97)},
	}
	references, opaque, sealed, err := processedVariantAuthorityColumns(writes)
	if err != nil {
		t.Fatalf("processedVariantAuthorityColumns: %v", err)
	}
	if len(references) != 2 || len(opaque) != 2 || len(sealed) != 2 ||
		references[0] != writes[0].PublicReference || opaque[1] != writes[1].OpaqueReference || !bytes.Equal(sealed[0], writes[0].StorageReferenceEnvelope) {
		t.Fatalf("authority columns refs=%v opaque=%v sealed lengths=%d/%d", references, opaque, len(sealed[0]), len(sealed[1]))
	}
	sealed[0][0] ^= 0xff
	if bytes.Equal(sealed[0], writes[0].StorageReferenceEnvelope) {
		t.Fatal("authority columns alias storage result envelope")
	}
}

func TestUploadWorkerProcessorRejectsVariantAuthorityMissingAnyAtomicField(t *testing.T) {
	valid := processedVariantWriteResult{
		PublicReference: "/variants/staging/" + strings.Repeat("a", 64),
		OpaqueReference: strings.Repeat("a", 64), StorageReferenceEnvelope: bytes.Repeat([]byte{0x93}, 96),
	}
	for _, test := range []struct {
		name   string
		mutate func(*processedVariantWriteResult)
	}{
		{name: "public reference", mutate: func(value *processedVariantWriteResult) { value.PublicReference = "" }},
		{name: "relative prefixed pathname", mutate: func(value *processedVariantWriteResult) { value.PublicReference = "/assets/variants/staging/" + value.OpaqueReference }},
		{name: "dot segment pathname", mutate: func(value *processedVariantWriteResult) { value.PublicReference = "https://images.example.test/assets/../variants/staging/" + value.OpaqueReference }},
		{name: "wrong pathname", mutate: func(value *processedVariantWriteResult) { value.PublicReference = "https://images.example.test/assets/staging/" + value.OpaqueReference }},
		{name: "oversized safe reference", mutate: func(value *processedVariantWriteResult) { value.PublicReference = "https://images.example.test/" + strings.Repeat("a", 2000) + "/variants/staging/" + value.OpaqueReference }},
		{name: "opaque reference", mutate: func(value *processedVariantWriteResult) { value.OpaqueReference = "" }},
		{name: "sealed envelope", mutate: func(value *processedVariantWriteResult) { value.StorageReferenceEnvelope = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if _, _, _, err := processedVariantAuthorityColumns([]processedVariantWriteResult{candidate}); err == nil {
				t.Fatal("missing authority field accepted")
			}
		})
	}
}

func TestUploadWorkerRetryDelayUsesBoundedExponentialBackoff(t *testing.T) {
	processor := &UploadWorkerProcessor{retryDelay: 5 * time.Second}
	for _, test := range []struct {
		attempt int32
		want    time.Duration
	}{
		{attempt: 1, want: 5 * time.Second},
		{attempt: 2, want: 10 * time.Second},
		{attempt: 6, want: 160 * time.Second},
		{attempt: 7, want: 5 * time.Minute},
		{attempt: 100, want: 5 * time.Minute},
	} {
		if got := processor.retryDelayForAttempt(test.attempt); got != test.want {
			t.Fatalf("attempt %d delay=%s want=%s", test.attempt, got, test.want)
		}
	}
}

type workerProcessorScannerStub struct{}

func (workerProcessorScannerStub) Scan(context.Context, io.Reader) (ScanResult, error) {
	return ScanResult{Outcome: ScannerClean}, nil
}
