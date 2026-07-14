package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/uploadrc"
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

func TestRunCLIFailsClosed(t *testing.T) {
	for _, test := range []struct {
		name   string
		args   []string
		mutate func(map[string]string)
		seed   candidateSeeder
	}{
		{name: "arguments", args: []string{"unexpected"}, mutate: func(map[string]string) {}, seed: func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			return uploadrc.CandidateEvidence{}, nil
		}},
		{name: "configuration", mutate: func(values map[string]string) { delete(values, "ZAPNA_DATABASE_URL") }, seed: func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			return uploadrc.CandidateEvidence{}, nil
		}},
		{name: "workflow", mutate: func(map[string]string) {}, seed: func(context.Context, string, uploadrc.CandidateRuntimeConfig) (uploadrc.CandidateEvidence, error) {
			return uploadrc.CandidateEvidence{}, errors.New("provider detail")
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := validCandidateEnvironment()
			test.mutate(values)
			var stdout, stderr strings.Builder
			if code := runCLI(context.Background(), test.args, func(name string) string { return values[name] }, &stdout, &stderr, test.seed); code == 0 {
				t.Fatal("runCLI unexpectedly succeeded")
			}
			if stdout.Len() != 0 || stderr.String() != "cache candidate failed\n" || strings.Contains(stderr.String(), "provider detail") {
				t.Fatalf("failure output stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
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
