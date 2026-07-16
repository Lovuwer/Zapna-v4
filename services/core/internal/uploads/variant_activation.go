package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

const (
	VariantActivationActorID    = "service:v2-029-upload-variant-activation"
	VariantActivationCapability = "upload.variant_origin.activate"
)

var (
	ErrVariantActivationConfiguration = errors.New("variant activation configuration invalid")
	ErrVariantActivationDenied        = errors.New("variant activation denied")
	ErrVariantActivationUnsafe        = errors.New("variant activation offline guard denied")
	ErrVariantActivationProvider      = errors.New("variant activation provider verification failed")
)

type VariantActivationReport struct {
	Activated          int64    `json:"activated"`
	Remaining          int64    `json:"remaining"`
	Complete           bool     `json:"complete"`
	ActivatedRowHashes []string `json:"activated_row_hashes"`
}

type variantActivationCandidate struct {
	Scope           Scope
	VariantID       string
	UploadID        string
	VariantName     VariantName
	SHA256          string
	PublicReference string
	OpaqueReference string
}

type variantActivationTransaction interface {
	AcquireLock(context.Context, Scope) error
	RequireOfflineState(context.Context, Scope) error
	ListCandidates(context.Context, Scope, int32) ([]variantActivationCandidate, error)
	Activate(context.Context, variantActivationCandidate, processedVariantWriteResult) (bool, error)
	CountPending(context.Context, Scope) (int64, error)
}

type variantActivationStore interface {
	WithVariantActivationTenant(context.Context, UploadRequestContext, func(context.Context, variantActivationTransaction) error) error
}

type processedVariantAuthorityActivator interface {
	ActivateProcessedVariant(context.Context, variantStorageReferenceContext) (processedVariantWriteResult, error)
}

type VariantActivationServiceConfig struct {
	Store               variantActivationStore
	Storage             UploadStorage
	Scope               Scope
	ActorID             string
	ImageWorkersStopped bool
	BatchSize           int32
}

type VariantActivationService struct {
	store     variantActivationStore
	storage   processedVariantAuthorityActivator
	scope     Scope
	actorID   string
	batchSize int32
}

func NewVariantActivationService(config VariantActivationServiceConfig) (*VariantActivationService, error) {
	activator, ok := config.Storage.(processedVariantAuthorityActivator)
	if config.Store == nil || config.Storage == nil || !ok || !config.Scope.CanonicalUUIDs() ||
		config.ActorID != VariantActivationActorID || !config.ImageWorkersStopped || config.BatchSize < 1 || config.BatchSize > 100 {
		return nil, ErrVariantActivationConfiguration
	}
	return &VariantActivationService{
		store: config.Store, storage: activator, scope: config.Scope, actorID: config.ActorID, batchSize: config.BatchSize,
	}, nil
}

func (service *VariantActivationService) Activate(ctx context.Context, requestID string) (VariantActivationReport, error) {
	report := VariantActivationReport{ActivatedRowHashes: []string{}}
	if service == nil || service.store == nil || service.storage == nil || strings.TrimSpace(requestID) == "" || requestID != strings.TrimSpace(requestID) {
		return report, ErrVariantActivationConfiguration
	}
	for {
		var batchHashes []string
		var activated int64
		var remaining int64
		err := service.store.WithVariantActivationTenant(ctx, UploadRequestContext{
			Scope: service.scope, ActorID: service.actorID, RequestID: requestID,
		}, func(ctx context.Context, tx variantActivationTransaction) error {
			if err := tx.AcquireLock(ctx, service.scope); err != nil {
				return ErrVariantActivationUnsafe
			}
			if err := tx.RequireOfflineState(ctx, service.scope); err != nil {
				return ErrVariantActivationUnsafe
			}
			pendingBefore, err := tx.CountPending(ctx, service.scope)
			if err != nil || pendingBefore < 0 {
				return ErrVariantActivationUnsafe
			}
			remaining = pendingBefore
			candidates, err := tx.ListCandidates(ctx, service.scope, service.batchSize)
			if err != nil {
				return ErrVariantActivationUnsafe
			}
			for _, candidate := range candidates {
				if !candidate.Scope.Matches(service.scope) || !validVariantActivationCandidate(candidate) {
					return ErrVariantActivationUnsafe
				}
				result, err := service.storage.ActivateProcessedVariant(ctx, variantStorageReferenceContext{
					Scope: candidate.Scope, UploadID: candidate.UploadID, VariantName: candidate.VariantName,
					SHA256: candidate.SHA256, PublicRef: candidate.PublicReference, OpaqueRef: candidate.OpaqueReference,
				})
				if err != nil || !validVariantActivationResult(candidate, result) {
					return ErrVariantActivationProvider
				}
				updated, err := tx.Activate(ctx, candidate, result)
				if err != nil {
					return ErrVariantActivationUnsafe
				}
				if updated {
					activated++
					batchHashes = append(batchHashes, variantActivationRowHash(candidate))
				}
			}
			remaining, err = tx.CountPending(ctx, service.scope)
			if err != nil || remaining < 0 {
				return ErrVariantActivationUnsafe
			}
			return nil
		})
		if err != nil {
			report.Remaining = remaining
			return report, err
		}
		report.Activated += activated
		report.ActivatedRowHashes = append(report.ActivatedRowHashes, batchHashes...)
		report.Remaining = remaining
		report.Complete = remaining == 0
		if report.Complete {
			return report, nil
		}
		if activated == 0 {
			return report, ErrVariantActivationUnsafe
		}
	}
}

func validVariantActivationCandidate(candidate variantActivationCandidate) bool {
	if !boundedExact(candidate.VariantID, 128) || !boundedExact(candidate.UploadID, 128) ||
		!validLowercaseSHA256(candidate.SHA256) || !validLowercaseSHA256(candidate.OpaqueReference) ||
		!boundedExact(candidate.PublicReference, 4096) || !strings.HasSuffix(candidate.PublicReference, "/"+candidate.OpaqueReference) {
		return false
	}
	_, ok := imageVariantSpec(candidate.VariantName)
	return ok
}

func validVariantActivationResult(candidate variantActivationCandidate, result processedVariantWriteResult) bool {
	return result.PublicReference == candidate.PublicReference && result.OpaqueReference == candidate.OpaqueReference &&
		len(result.StorageReferenceEnvelope) >= 64 && len(result.StorageReferenceEnvelope) <= 4096
}

func variantActivationRowHash(candidate variantActivationCandidate) string {
	digest := sha256.Sum256([]byte("zapna.upload.variant-activation-row.v1\x00" +
		candidate.Scope.TenantID + "\x00" + candidate.Scope.StoreID + "\x00" + candidate.Scope.OutletID + "\x00" + candidate.VariantID))
	return "sha256:" + hex.EncodeToString(digest[:])
}

func (store *PostgresUploadStore) WithVariantActivationTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, variantActivationTransaction) error,
) error {
	if store == nil || store.beginner == nil || fn == nil || request.ActorID != VariantActivationActorID {
		return ErrVariantActivationConfiguration
	}
	return coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID, ActorID: request.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresVariantActivationTransaction{tx: tx, queries: coredb.NewV2029Queries(tx)})
	})
}

type postgresVariantActivationTransaction struct {
	tx      coredb.Tx
	queries coredb.V2029QueryModule
}

func (transaction postgresVariantActivationTransaction) AcquireLock(ctx context.Context, scope Scope) error {
	if transaction.tx == nil || !scope.CanonicalUUIDs() {
		return ErrVariantActivationUnsafe
	}
	const advisoryLockSQL = `SELECT pg_advisory_xact_lock(hashtextextended('v2-029:variant-activation:' || $1::text || ':' || $2::text || ':' || $3::text, 0))`
	_, err := transaction.tx.Exec(ctx, advisoryLockSQL, scope.TenantID, scope.StoreID, scope.OutletID)
	return err
}

func (transaction postgresVariantActivationTransaction) RequireOfflineState(ctx context.Context, scope Scope) error {
	rows, err := transaction.queries.ListV2029UploadGuardSnapshot(ctx, coredb.ListV2029UploadGuardSnapshotParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
	})
	if err != nil {
		return ErrVariantActivationUnsafe
	}
	policies := make([]GuardPolicyRow, len(rows))
	for index, row := range rows {
		policies[index] = GuardPolicyRow{Key: GuardKey(row.GuardKey), Enabled: row.Enabled}
	}
	snapshot := ResolveGuardSnapshot(policies, nil)
	if !snapshot.Healthy() || snapshot.PublicVariantsEnabled() {
		return ErrVariantActivationUnsafe
	}
	return nil
}

func (transaction postgresVariantActivationTransaction) ListCandidates(ctx context.Context, scope Scope, limit int32) ([]variantActivationCandidate, error) {
	rows, err := transaction.queries.ListV2029VariantActivationCandidates(ctx, coredb.ListV2029VariantActivationCandidatesParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, LimitCount: limit,
	})
	if err != nil {
		return nil, err
	}
	candidates := make([]variantActivationCandidate, 0, len(rows))
	for _, row := range rows {
		if len(row.StorageReferenceEnvelope) != 0 || row.OpaqueReference.Valid {
			return nil, ErrVariantActivationUnsafe
		}
		candidates = append(candidates, variantActivationCandidate{
			Scope: Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID}, VariantID: row.VariantID,
			UploadID: row.ParentUploadID, VariantName: VariantName(row.VariantName), SHA256: hex.EncodeToString(row.ContentSHA256),
			PublicReference: row.PublicReference, OpaqueReference: processedVariantOpaqueReference(row.PublicReference),
		})
	}
	return candidates, nil
}

func (transaction postgresVariantActivationTransaction) Activate(ctx context.Context, candidate variantActivationCandidate, result processedVariantWriteResult) (bool, error) {
	contentSHA256, err := hex.DecodeString(candidate.SHA256)
	if err != nil {
		return false, ErrVariantActivationUnsafe
	}
	_, err = transaction.queries.ActivateV2029ProductImageVariantAuthority(ctx, coredb.ActivateV2029ProductImageVariantAuthorityParams{
		StorageReferenceEnvelope: append([]byte(nil), result.StorageReferenceEnvelope...), OpaqueReference: result.OpaqueReference,
		TenantID: candidate.Scope.TenantID, StoreID: candidate.Scope.StoreID, OutletID: candidate.Scope.OutletID,
		VariantID: candidate.VariantID, UploadID: candidate.UploadID, VariantName: string(candidate.VariantName),
		ContentSHA256: contentSHA256, PublicReference: candidate.PublicReference,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (transaction postgresVariantActivationTransaction) CountPending(ctx context.Context, scope Scope) (int64, error) {
	return transaction.queries.CountV2029VariantActivationPending(ctx, coredb.CountV2029VariantActivationPendingParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
	})
}
