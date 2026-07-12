package uploads

import (
	"context"
	"io"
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
