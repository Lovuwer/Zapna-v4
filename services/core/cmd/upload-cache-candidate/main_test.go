package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/uploadrc"
	"github.com/zapna/core/internal/uploads"
)

func TestRunCLIEmitsOnlyBoundedCandidateEvidence(t *testing.T) {
	values := validCandidateEnvironment()
	var stdout, stderr strings.Builder
	code := runCLI(context.Background(), nil, func(name string) string { return values[name] }, &stdout, &stderr,
		func(_ context.Context, requestID string, config uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			if requestID == "" || config.DatabaseURL != values["ZAPNA_DATABASE_URL"] {
				t.Fatalf("seed request/config = %q/%#v", requestID, config)
			}
			return uploadrc.CandidateEvidence{SchemaVersion: "v2-029.cache-candidate.v1", UploadIDHash: strings.Repeat("a", 64), State: "scan_queued"}, nil
		})
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("runCLI code/stderr = %d/%q", code, stderr.String())
	}
	if stdout.String() != `{"schema_version":"v2-029.cache-candidate.v1","upload_id_hash":"`+strings.Repeat("a", 64)+`","state":"scan_queued"}`+"\n" || strings.Contains(stdout.String(), "postgres://") {
		t.Fatalf("candidate output = %q", stdout.String())
	}
}

func TestRunCLIFailsClosedWithOneAllowlistedStageAndNoWrappedCause(t *testing.T) {
	secretCause := errors.New("postgres://user:secret-bearing-password@database/provider-detail")
	for _, test := range []struct {
		stage  string
		args   []string
		mutate func(map[string]string)
		seed   candidateSeeder
	}{
		{stage: "configuration", args: []string{"unexpected"}, mutate: func(map[string]string) {}, seed: func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			return uploadrc.CandidateEvidence{}, nil
		}},
		{stage: "bootstrap", mutate: func(map[string]string) {}, seed: workflowFailureSeeder("bootstrap", secretCause)},
		{stage: "create", mutate: func(map[string]string) {}, seed: workflowFailureSeeder("create", secretCause)},
		{stage: "transfer", mutate: func(map[string]string) {}, seed: workflowFailureSeeder("transfer", secretCause)},
		{stage: "finalize", mutate: func(map[string]string) {}, seed: workflowFailureSeeder("finalize", secretCause)},
		{stage: "evidence", mutate: func(map[string]string) {}, seed: func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			return uploadrc.CandidateEvidence{}, nil
		}},
		{stage: "unknown", mutate: func(map[string]string) {}, seed: func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			return uploadrc.CandidateEvidence{}, secretCause
		}},
	} {
		t.Run(test.stage, func(t *testing.T) {
			values := validCandidateEnvironment()
			test.mutate(values)
			var stdout, stderr strings.Builder
			if code := runCLI(context.Background(), test.args, func(name string) string { return values[name] }, &stdout, &stderr, test.seed); code == 0 {
				t.Fatal("runCLI unexpectedly succeeded")
			}
			if stdout.Len() != 0 || stderr.String() != "cache candidate failed stage="+test.stage+"\n" || strings.Contains(stderr.String(), "provider-detail") || strings.Contains(stderr.String(), "secret-bearing-password") {
				t.Fatalf("failure output stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

func workflowFailureSeeder(stage string, cause error) candidateSeeder {
	return func(ctx context.Context, requestID string, _ uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
		dependencies := uploadrc.CandidateDependencies{
			Bootstrap: func(context.Context, uploads.Scope, string) error { return nil },
			Create: func(context.Context, uploads.CreateUploadCommand) (uploads.CreateUploadResult, error) {
				return uploads.CreateUploadResult{
					UploadID: "018f5ce2-3154-7d01-8000-000000000029",
					Transfer: uploads.UploadTransferTarget{URL: "https://storage.example.test/upload", Fields: map[string]string{"policy": "opaque"}},
				}, nil
			},
			Transfer: func(context.Context, uploads.UploadTransferTarget, []byte) error { return nil },
			Finalize: func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
				return uploads.FinalizeUploadResult{Metadata: uploads.SafeMetadata{State: uploads.StateScanQueued}}, nil
			},
		}
		switch stage {
		case "bootstrap":
			dependencies.Bootstrap = func(context.Context, uploads.Scope, string) error { return cause }
		case "create":
			dependencies.Create = func(context.Context, uploads.CreateUploadCommand) (uploads.CreateUploadResult, error) {
				return uploads.CreateUploadResult{}, cause
			}
		case "transfer":
			dependencies.Transfer = func(context.Context, uploads.UploadTransferTarget, []byte) error { return cause }
		case "finalize":
			dependencies.Finalize = func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
				return uploads.FinalizeUploadResult{}, cause
			}
		}
		return uploadrc.SeedCacheCandidate(ctx, requestID, dependencies)
	}
}

func validCandidateEnvironment() map[string]string {
	return map[string]string{
		"ZAPNA_UPLOAD_RC_SYNTHETIC": "true", "ZAPNA_DATABASE_URL": "postgres://opaque", "ZAPNA_CORE_ENVIRONMENT": "local",
		"ZAPNA_CORE_UPLOAD_S3_REGION": "self-hosted-region", "ZAPNA_CORE_UPLOAD_S3_BUCKET": "zapna-private-uploads", "ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID": "zapna-v2-029-upload",
		"ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX": "raw", "ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX": "variants", "ZAPNA_CORE_UPLOAD_S3_ENDPOINT": "https://storage-ingress:8333",
		"ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE": "path", "ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE": "/run/secrets/internal_ca_cert", "ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL": "https://images.example.test",
		"ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE": "/run/secrets/upload_storage_ref_keyring", "ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID": "44444444-4444-4444-8444-444444444444",
	}
}
