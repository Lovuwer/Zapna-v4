package uploadrc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"

	"github.com/zapna/core/internal/uploads"
)

const (
	SyntheticCacheActorID = "55555555-5555-4555-8555-555555555555"
	candidateUploadID     = "v2-029-rc-cache-candidate-v1"
)

var (
	ErrCandidateWorkflow = errors.New("cache candidate workflow failed")
	SyntheticCacheScope  = uploads.Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
)

type CandidateDependencies struct {
	Bootstrap func(context.Context, uploads.Scope, string) error
	Create    func(context.Context, uploads.CreateUploadCommand) (uploads.CreateUploadResult, error)
	Transfer  func(context.Context, uploads.UploadTransferTarget, []byte) error
	Finalize  func(context.Context, uploads.FinalizeUploadCommand) (uploads.FinalizeUploadResult, error)
}

type CandidateEvidence struct {
	SchemaVersion string                 `json:"schema_version"`
	UploadIDHash  string                 `json:"upload_id_hash"`
	State         uploads.LifecycleState `json:"state"`
}

// SeedCacheCandidate invokes the accepted product-image create, signed
// transfer, and finalize boundaries. It owns no upload/variant SQL and never
// writes a processed object; the long-running worker remains sole authority
// for scanning, normalization, variant storage, and atomic persistence.
func SeedCacheCandidate(ctx context.Context, requestID string, dependencies CandidateDependencies) (CandidateEvidence, error) {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || dependencies.Bootstrap == nil || dependencies.Create == nil || dependencies.Transfer == nil || dependencies.Finalize == nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureConfiguration, ErrCandidateWorkflow, nil)
	}
	if err := dependencies.Bootstrap(ctx, SyntheticCacheScope, SyntheticCacheActorID); err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureBootstrap, ErrCandidateWorkflow, err)
	}
	body := DeterministicCandidatePNG()
	if len(body) == 0 {
		return CandidateEvidence{}, candidateFailure(CandidateFailureEvidence, ErrCandidateWorkflow, nil)
	}
	digest := CandidatePNGChecksum()
	requestHashDigest := sha256.Sum256([]byte(candidateUploadID + "\x00" + digest))
	created, err := dependencies.Create(ctx, uploads.CreateUploadCommand{
		Creation: uploads.CreationInput{
			Scope: SyntheticCacheScope, Kind: uploads.KindProductImage,
			OriginalFilename: "cache-candidate.png", ContentType: uploads.MIMEImagePNG,
			SizeBytes: int64(len(body)), SHA256: digest,
		},
		ActorType: "tenant_member", ActorID: SyntheticCacheActorID, RequestID: requestID,
		IdempotencyKey: candidateUploadID, RequestHash: "sha256:" + hex.EncodeToString(requestHashDigest[:]),
	})
	if err != nil || strings.TrimSpace(created.UploadID) == "" || strings.TrimSpace(created.Transfer.URL) == "" {
		return CandidateEvidence{}, candidateFailure(CandidateFailureCreate, ErrCandidateWorkflow, err)
	}
	if err := dependencies.Transfer(ctx, created.Transfer, body); err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureTransfer, ErrCandidateWorkflow, err)
	}
	finalized, err := dependencies.Finalize(ctx, uploads.FinalizeUploadCommand{
		Request: uploads.UploadRequestContext{
			Scope: SyntheticCacheScope, ActorType: "tenant_member", ActorID: SyntheticCacheActorID, RequestID: requestID,
		},
		UploadID: created.UploadID,
	})
	if err != nil || finalized.Metadata.State != uploads.StateScanQueued {
		return CandidateEvidence{}, candidateFailure(CandidateFailureFinalize, ErrCandidateWorkflow, err)
	}
	idHash := sha256.Sum256([]byte(created.UploadID))
	return CandidateEvidence{
		SchemaVersion: "v2-029.cache-candidate.v1",
		UploadIDHash:  hex.EncodeToString(idHash[:]),
		State:         finalized.Metadata.State,
	}, nil
}

func DeterministicCandidatePNG() []byte {
	source := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	colors := [...]color.NRGBA{
		{R: 0x15, G: 0x5a, B: 0xa8, A: 0xff},
		{R: 0xf0, G: 0x9a, B: 0x24, A: 0xff},
		{R: 0x22, G: 0xa0, B: 0x6b, A: 0xff},
		{R: 0xd9, G: 0x43, B: 0x43, A: 0xff},
	}
	for y := 0; y < source.Bounds().Dy(); y++ {
		for x := 0; x < source.Bounds().Dx(); x++ {
			source.SetNRGBA(x, y, colors[(x+y)%len(colors)])
		}
	}
	var body bytes.Buffer
	if err := png.Encode(&body, source); err != nil {
		return nil
	}
	return body.Bytes()
}

func CandidatePNGChecksum() string {
	digest := sha256.Sum256(DeterministicCandidatePNG())
	return hex.EncodeToString(digest[:])
}
