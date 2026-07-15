package uploadrc

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"reflect"
	"strings"
	"testing"

	"github.com/zapna/core/internal/uploads"
)

func TestSeedCacheCandidateUsesTheExistingCreateTransferFinalizeWorkflow(t *testing.T) {
	steps := []string{}
	var created uploads.CreateUploadCommand
	var finalized uploads.FinalizeUploadCommand
	body := DeterministicCandidatePNG()
	decoded, err := png.Decode(bytes.NewReader(body))
	if err != nil || decoded.Bounds().Dx() != 4 || decoded.Bounds().Dy() != 2 {
		t.Fatalf("candidate PNG = %#v/%v", decoded, err)
	}
	normalized, err := uploads.NormalizeProductImage(bytes.NewReader(body), uploads.MIMEImagePNG)
	if err != nil {
		t.Fatalf("normalize candidate PNG: %v", err)
	}
	requiredVariants := map[uploads.VariantName]bool{
		uploads.VariantThumbnail: false,
		uploads.VariantListing:   false,
		uploads.VariantDetail:    false,
	}
	for _, variant := range normalized.Variants {
		if _, required := requiredVariants[variant.Name]; !required || len(variant.Body) == 0 || len(variant.SHA256) != 64 {
			t.Fatalf("normalized candidate variant = %#v", variant)
		}
		requiredVariants[variant.Name] = true
	}
	for name, present := range requiredVariants {
		if !present {
			t.Fatalf("normalized candidate is missing %s", name)
		}
	}
	dependencies := CandidateDependencies{
		Bootstrap: func(_ context.Context, scope uploads.Scope, actorID string) error {
			steps = append(steps, "bootstrap")
			if scope != SyntheticCacheScope || actorID != SyntheticCacheActorID {
				t.Fatalf("bootstrap scope/actor = %#v/%q", scope, actorID)
			}
			return nil
		},
		Create: func(_ context.Context, command uploads.CreateUploadCommand) (uploads.CreateUploadResult, error) {
			steps = append(steps, "create")
			created = command
			return uploads.CreateUploadResult{UploadID: "018f5ce2-3154-7d01-8000-000000000029", Transfer: uploads.UploadTransferTarget{URL: "https://storage.example.test/upload", Fields: map[string]string{"policy": "opaque"}}}, nil
		},
		Transfer: func(_ context.Context, target uploads.UploadTransferTarget, received []byte) error {
			steps = append(steps, "transfer")
			if target.URL == "" || !reflect.DeepEqual(received, body) {
				t.Fatalf("transfer target/body = %#v/%x", target, received)
			}
			return nil
		},
		Finalize: func(_ context.Context, command uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
			steps = append(steps, "finalize")
			finalized = command
			return uploads.FinalizeUploadResult{Metadata: uploads.SafeMetadata{State: uploads.StateScanQueued}}, nil
		},
	}

	evidence, err := SeedCacheCandidate(context.Background(), "018f5ce2-3154-7d01-8000-000000000030", dependencies)
	if err != nil {
		t.Fatalf("SeedCacheCandidate: %v", err)
	}
	if !reflect.DeepEqual(steps, []string{"bootstrap", "create", "transfer", "finalize"}) {
		t.Fatalf("workflow steps = %#v", steps)
	}
	if created.Creation.Scope != SyntheticCacheScope || created.Creation.Kind != uploads.KindProductImage || created.Creation.ContentType != uploads.MIMEImagePNG || created.Creation.SizeBytes != int64(len(body)) || created.Creation.SHA256 != CandidatePNGChecksum() {
		t.Fatalf("create command = %#v", created)
	}
	if created.ActorType != "tenant_member" || created.ActorID != SyntheticCacheActorID || created.RequestID == "" || created.IdempotencyKey == "" || created.RequestHash == "" {
		t.Fatalf("create authority = %#v", created)
	}
	if finalized.UploadID != "018f5ce2-3154-7d01-8000-000000000029" || finalized.Request.Scope != SyntheticCacheScope || finalized.Request.ActorID != SyntheticCacheActorID {
		t.Fatalf("finalize command = %#v", finalized)
	}
	if evidence.SchemaVersion != "v2-029.cache-candidate.v1" || evidence.UploadIDHash == "" || evidence.UploadIDHash == finalized.UploadID || evidence.State != uploads.StateScanQueued {
		t.Fatalf("evidence = %#v", evidence)
	}
}

func TestSeedCacheCandidateFailsClosedAtEveryWorkflowBoundary(t *testing.T) {
	base := CandidateDependencies{
		Bootstrap: func(context.Context, uploads.Scope, string) error { return nil },
		Create: func(context.Context, uploads.CreateUploadCommand) (uploads.CreateUploadResult, error) {
			return uploads.CreateUploadResult{UploadID: "018f5ce2-3154-7d01-8000-000000000029", Transfer: uploads.UploadTransferTarget{URL: "https://storage.example.test/upload", Fields: map[string]string{"policy": "opaque"}}}, nil
		},
		Transfer: func(context.Context, uploads.UploadTransferTarget, []byte) error { return nil },
		Finalize: func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
			return uploads.FinalizeUploadResult{Metadata: uploads.SafeMetadata{State: uploads.StateScanQueued}}, nil
		},
	}
	for _, test := range []struct {
		name   string
		mutate func(*CandidateDependencies)
	}{
		{name: "missing request", mutate: func(*CandidateDependencies) {}},
		{name: "bootstrap", mutate: func(value *CandidateDependencies) {
			value.Bootstrap = func(context.Context, uploads.Scope, string) error { return errors.New("failed") }
		}},
		{name: "create", mutate: func(value *CandidateDependencies) {
			value.Create = func(context.Context, uploads.CreateUploadCommand) (uploads.CreateUploadResult, error) {
				return uploads.CreateUploadResult{}, errors.New("failed")
			}
		}},
		{name: "transfer", mutate: func(value *CandidateDependencies) {
			value.Transfer = func(context.Context, uploads.UploadTransferTarget, []byte) error { return errors.New("failed") }
		}},
		{name: "finalize", mutate: func(value *CandidateDependencies) {
			value.Finalize = func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
				return uploads.FinalizeUploadResult{}, errors.New("failed")
			}
		}},
		{name: "wrong terminal state", mutate: func(value *CandidateDependencies) {
			value.Finalize = func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
				return uploads.FinalizeUploadResult{Metadata: uploads.SafeMetadata{State: uploads.StateRequested}}, nil
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			dependencies := base
			test.mutate(&dependencies)
			requestID := "018f5ce2-3154-7d01-8000-000000000030"
			if test.name == "missing request" {
				requestID = ""
			}
			if evidence, err := SeedCacheCandidate(context.Background(), requestID, dependencies); err == nil || evidence != (CandidateEvidence{}) {
				t.Fatalf("evidence/error = %#v/%v", evidence, err)
			}
		})
	}
}

func TestCandidateFailureStagePreservesClassificationAndCauseWithoutLeakingIt(t *testing.T) {
	secretCause := errors.New("postgres://user:secret-bearing-password@database/provider-detail")
	_, err := SeedCacheCandidate(context.Background(), "018f5ce2-3154-7d01-8000-000000000030", CandidateDependencies{
		Bootstrap: func(context.Context, uploads.Scope, string) error { return secretCause },
		Create: func(context.Context, uploads.CreateUploadCommand) (uploads.CreateUploadResult, error) {
			return uploads.CreateUploadResult{}, nil
		},
		Transfer: func(context.Context, uploads.UploadTransferTarget, []byte) error { return nil },
		Finalize: func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error) {
			return uploads.FinalizeUploadResult{}, nil
		},
	})
	if CandidateFailureStageOf(err) != CandidateFailureBootstrap {
		t.Fatalf("failure stage = %q", CandidateFailureStageOf(err))
	}
	if !errors.Is(err, ErrCandidateWorkflow) || !errors.Is(err, secretCause) {
		t.Fatalf("failure chain does not preserve classification/cause: %v", err)
	}
	if strings.Contains(err.Error(), secretCause.Error()) || strings.Contains(err.Error(), "secret-bearing-password") {
		t.Fatalf("failure text leaked wrapped cause: %q", err.Error())
	}
}
