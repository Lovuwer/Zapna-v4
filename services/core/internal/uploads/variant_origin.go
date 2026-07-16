package uploads

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/actorref"
	"github.com/zapna/core/internal/audit"
)

const (
	VariantOriginActorID      = "service:v2-029-upload-variant-origin"
	VariantOriginCacheControl = "public, max-age=0, s-maxage=3600, must-revalidate"
)

var (
	ErrVariantOriginDenied       = errors.New("variant origin request denied")
	ErrVariantOriginVerification = errors.New("variant origin verification failed")
)

type VariantOriginRequest struct {
	OpaqueRef string
	RequestID string
}

type VariantOriginResult struct {
	ContentType   string
	ContentLength int64
	SHA256        string
	ETag          string
	CacheControl  string
	Body          io.ReadCloser
}

type variantOriginAuthorization struct {
	referenceContext variantStorageReferenceContext
	sealedReference  []byte
}

type VariantOriginStore interface {
	WithVariantOriginTenant(context.Context, UploadRequestContext, func(context.Context, variantOriginTransaction) error) error
}

type variantOriginTransaction interface {
	ListVariantOriginCandidates(context.Context, Scope, string) ([]variantOriginCandidate, error)
	GuardSnapshot(context.Context, Scope) GuardSnapshot
	WriteAudit(context.Context, audit.Entry) error
}

// variantOriginCandidate is a private projection of the complete immutable
// variant identity plus its parent readiness state. It intentionally excludes
// filenames, provider coordinates, credentials, and raw storage authority.
type variantOriginCandidate struct {
	Scope                  Scope
	UploadID               string
	Kind                   UploadKind
	State                  LifecycleState
	ScanState              ScanState
	ProcessingState        ProcessingState
	VariantID              string
	VariantName            VariantName
	SHA256                 string
	PublicReference        string
	OpaqueReference        string
	SealedStorageReference []byte
}

type VariantOriginServiceConfig struct {
	Store           VariantOriginStore
	Storage         UploadStorage
	Scope           Scope
	ActorID         string
	SpoolDirectory  string
	Now             func() time.Time
	GuardTelemetry  UploadGuardTelemetry
	spoolOperations variantSpoolOperations
}

type VariantOriginService struct {
	store           VariantOriginStore
	storage         UploadStorage
	scope           Scope
	actorID         string
	spoolDirectory  string
	now             func() time.Time
	guardTelemetry  UploadGuardTelemetry
	spoolOperations variantSpoolOperations
}

func NewVariantOriginService(config VariantOriginServiceConfig) (*VariantOriginService, error) {
	if config.Store == nil || config.Storage == nil || !config.Scope.Complete() ||
		config.ActorID != VariantOriginActorID || !actorref.Valid(config.ActorID) ||
		config.SpoolDirectory == "" || !filepath.IsAbs(config.SpoolDirectory) ||
		filepath.Clean(config.SpoolDirectory) != config.SpoolDirectory {
		return nil, ErrUploadConfiguration
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.spoolOperations.createTemp == nil && config.spoolOperations.remove == nil {
		config.spoolOperations = defaultVariantSpoolOperations()
	}
	if config.spoolOperations.createTemp == nil || config.spoolOperations.remove == nil {
		return nil, ErrUploadConfiguration
	}
	return &VariantOriginService{
		store: config.Store, storage: config.Storage, scope: config.Scope, actorID: config.ActorID,
		spoolDirectory: config.SpoolDirectory, now: config.Now, guardTelemetry: config.GuardTelemetry,
		spoolOperations: config.spoolOperations,
	}, nil
}

func (service *VariantOriginService) Open(ctx context.Context, request VariantOriginRequest) (VariantOriginResult, error) {
	authorization, err := service.authorize(ctx, request, "openVariantOrigin")
	if err != nil {
		return VariantOriginResult{}, err
	}

	object, err := service.storage.OpenProcessedVariant(ctx, authorization.referenceContext, authorization.sealedReference, MaxProductImageBytes)
	if err != nil || object.Body == nil {
		closeProcessedVariantObjectBody(object)
		return VariantOriginResult{}, ErrVariantOriginVerification
	}
	spool, err := newVerifiedVariantSpool(object, authorization.referenceContext.SHA256, service.spoolDirectory, service.spoolOperations)
	if err != nil {
		return VariantOriginResult{}, ErrVariantOriginVerification
	}
	return VariantOriginResult{
		ContentType: object.ContentType, ContentLength: object.ContentLength, SHA256: authorization.referenceContext.SHA256,
		ETag: object.ETag, CacheControl: VariantOriginCacheControl, Body: spool,
	}, nil
}

// Authorize performs the same fixed-scope state, guard, and transactional
// audit decision as Open without opening provider storage or creating a spool.
func (service *VariantOriginService) Authorize(ctx context.Context, request VariantOriginRequest) error {
	_, err := service.authorize(ctx, request, "authorizeVariantOrigin")
	return err
}

func (service *VariantOriginService) authorize(ctx context.Context, request VariantOriginRequest, operationID string) (variantOriginAuthorization, error) {
	if !service.valid() || !validVariantOriginRequest(request) {
		return variantOriginAuthorization{}, ErrVariantOriginDenied
	}
	requestContext := UploadRequestContext{
		Scope: service.scope, ActorType: "service", ActorID: service.actorID, RequestID: request.RequestID,
	}
	var referenceContext variantStorageReferenceContext
	var sealedReference []byte
	err := service.store.WithVariantOriginTenant(ctx, requestContext, func(ctx context.Context, transaction variantOriginTransaction) error {
		candidates, err := transaction.ListVariantOriginCandidates(ctx, service.scope, request.OpaqueRef)
		if err != nil || len(candidates) != 1 {
			return ErrVariantOriginDenied
		}
		guards := transaction.GuardSnapshot(ctx, service.scope)
		if service.guardTelemetry != nil {
			service.guardTelemetry.RecordUploadGuardSnapshot(guards)
		}
		referenceContext, err = evaluateVariantOriginEligibility(candidates[0], service.scope, request.OpaqueRef, guards)
		if err != nil {
			return err
		}
		sealedReference = append([]byte(nil), candidates[0].SealedStorageReference...)
		return transaction.WriteAudit(ctx, variantOriginAudit(requestContext, candidates[0], operationID, service.now().UTC()))
	})
	if err != nil {
		return variantOriginAuthorization{}, ErrVariantOriginDenied
	}
	return variantOriginAuthorization{referenceContext: referenceContext, sealedReference: sealedReference}, nil
}

func (service *VariantOriginService) valid() bool {
	return service != nil && service.store != nil && service.storage != nil && service.scope.Complete() &&
		service.actorID == VariantOriginActorID && actorref.Valid(service.actorID) && service.now != nil &&
		service.spoolDirectory != "" && service.spoolOperations.createTemp != nil && service.spoolOperations.remove != nil
}

func validVariantOriginRequest(request VariantOriginRequest) bool {
	if !validLowercaseSHA256(request.OpaqueRef) || request.RequestID == "" ||
		request.RequestID != strings.TrimSpace(request.RequestID) {
		return false
	}
	parsed, err := uuid.Parse(request.RequestID)
	return err == nil && parsed.String() == request.RequestID
}

// evaluateVariantOriginEligibility is the single parent/variant/guard decision
// used by the body origin and the later authorization-only adapter.
func evaluateVariantOriginEligibility(
	candidate variantOriginCandidate,
	expectedScope Scope,
	expectedOpaqueReference string,
	guards GuardSnapshot,
) (variantStorageReferenceContext, error) {
	guard := EvaluateGuard(PolicyPublicVariant, KindProductImage, guards)
	if !candidate.Scope.Complete() || !candidate.Scope.Matches(expectedScope) ||
		candidate.Kind != KindProductImage || candidate.State != StateReady || candidate.ScanState != ScanClean ||
		candidate.ProcessingState != ProcessingComplete || !guard.Allowed ||
		candidate.OpaqueReference != expectedOpaqueReference || !validLowercaseSHA256(candidate.OpaqueReference) ||
		len(candidate.SealedStorageReference) < 64 || len(candidate.SealedStorageReference) > 4096 ||
		!validLowercaseSHA256(candidate.SHA256) || !boundedExact(candidate.PublicReference, 4096) ||
		!safeProcessedVariantReference(candidate.PublicReference) ||
		!strings.HasSuffix(candidate.PublicReference, "/"+candidate.OpaqueReference) {
		return variantStorageReferenceContext{}, ErrVariantOriginDenied
	}
	if _, err := uuid.Parse(candidate.UploadID); err != nil {
		return variantStorageReferenceContext{}, ErrVariantOriginDenied
	}
	if _, err := uuid.Parse(candidate.VariantID); err != nil {
		return variantStorageReferenceContext{}, ErrVariantOriginDenied
	}
	if _, ok := imageVariantSpec(candidate.VariantName); !ok {
		return variantStorageReferenceContext{}, ErrVariantOriginDenied
	}
	return variantStorageReferenceContext{
		Scope: candidate.Scope, UploadID: candidate.UploadID, VariantName: candidate.VariantName,
		SHA256: candidate.SHA256, PublicRef: candidate.PublicReference, OpaqueRef: candidate.OpaqueReference,
	}, nil
}

func variantOriginAudit(request UploadRequestContext, candidate variantOriginCandidate, operationID string, now time.Time) audit.Entry {
	targetHash := audit.HashValue("variant_origin_target", candidate.UploadID+"\x00"+candidate.VariantID)
	return audit.Entry{
		TenantID: candidate.Scope.TenantID, RequestID: request.RequestID,
		ActorType: request.ActorType, ActorID: request.ActorID, Capability: "upload.variant_origin.read",
		Action: "upload.variant_origin.read", TargetType: "product_image_variant", TargetID: targetHash,
		Decision: "allow", Reason: "eligible",
		SafeNew: map[string]any{
			"variant_ref_hash":      audit.HashValue("variant_origin_ref", candidate.OpaqueReference),
			"variant_identity_hash": targetHash,
		},
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: now,
		OperationID: operationID, HighRiskAbortable: true,
	}
}
