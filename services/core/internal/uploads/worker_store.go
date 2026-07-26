package uploads

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

const (
	UploadWorkerSourceType       = "v2_029_upload"
	UploadWorkerIdempotencyScope = "upload.process.v1"
	UploadWorkerActorID          = "service:v2-029-upload-worker"
)

// WorkCandidate is the bounded platform-discovery projection. It carries no
// storage reference or source content; tenant work must re-resolve and claim
// the row under the tenant transaction before processing.
type WorkCandidate struct {
	Scope           Scope
	UploadID        string
	Kind            UploadKind
	State           LifecycleState
	ScanState       ScanState
	ProcessingState ProcessingState
	WorkVersion     int64
	LeaseExpiresAt  time.Time
}

type WorkerScope struct {
	Scope           Scope
	UploadID        string
	Kind            UploadKind
	State           LifecycleState
	ScanState       ScanState
	ProcessingState ProcessingState
	WorkVersion     int64
}

type WorkerPlatformContext struct {
	RequestID string
	ActorID   string
}

func (store *PostgresUploadStore) DiscoverUploadWork(
	ctx context.Context,
	platform WorkerPlatformContext,
	now time.Time,
	limit int32,
) ([]WorkCandidate, error) {
	if store == nil || store.beginner == nil || platform.RequestID == "" || platform.ActorID == "" ||
		now.IsZero() || limit < 1 || limit > 100 {
		return nil, ErrUploadConfiguration
	}
	var rows []coredb.V2029UploadWorkerCandidate
	err := coredb.WithPlatformGlobal(ctx, store.beginner, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "v2_029_upload_worker_discover",
		RequestID: platform.RequestID,
		ActorID:   platform.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var err error
		rows, err = coredb.NewV2029Queries(tx).DiscoverV2029UploadWorkCandidates(ctx, coredb.DiscoverV2029UploadWorkCandidatesParams{
			NowAt: now.UTC(), LimitCount: limit,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	candidates := make([]WorkCandidate, len(rows))
	for index, row := range rows {
		candidates[index] = WorkCandidate{
			Scope:    Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
			UploadID: row.UploadID, Kind: UploadKind(row.Kind), State: LifecycleState(row.State),
			ScanState: ScanState(row.ScanState), ProcessingState: ProcessingState(row.ProcessingState),
			WorkVersion: row.WorkVersion,
		}
		if row.LeaseExpiresAt.Valid {
			candidates[index].LeaseExpiresAt = row.LeaseExpiresAt.Time
		}
	}
	return candidates, nil
}

func (store *PostgresUploadStore) OldestScanQueueAges(
	ctx context.Context,
	platform WorkerPlatformContext,
	now time.Time,
) (map[UploadKind]time.Duration, error) {
	if store == nil || store.beginner == nil || platform.RequestID == "" || platform.ActorID == "" || now.IsZero() {
		return nil, ErrUploadConfiguration
	}
	var rows []coredb.V2029OldestScanQueueTime
	err := coredb.WithPlatformGlobal(ctx, store.beginner, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "v2_029_upload_worker_observe",
		RequestID: platform.RequestID,
		ActorID:   platform.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var err error
		rows, err = coredb.NewV2029Queries(tx).ListV2029OldestScanQueueTimes(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return uploadQueueAges(rows, now)
}

func uploadQueueAges(rows []coredb.V2029OldestScanQueueTime, now time.Time) (map[UploadKind]time.Duration, error) {
	ages := map[UploadKind]time.Duration{KindStockSheet: 0, KindFreshProduceSheet: 0, KindProductImage: 0}
	for _, row := range rows {
		kind := UploadKind(row.Kind)
		if !isSheetKind(kind) && kind != KindProductImage {
			return nil, ErrUploadConfiguration
		}
		age := now.UTC().Sub(row.OldestFinalizedAt.UTC())
		if age < 0 {
			age = 0
		}
		ages[kind] = age
	}
	return ages, nil
}

func workCandidateFromDB(row coredb.V2029UploadObject) WorkCandidate {
	candidate := WorkCandidate{
		Scope:    Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		UploadID: row.UploadID, Kind: UploadKind(row.Kind), State: LifecycleState(row.State),
		ScanState: ScanState(row.ScanState), ProcessingState: ProcessingState(row.ProcessingState),
		WorkVersion: row.WorkVersion,
	}
	if row.LeaseExpiresAt.Valid {
		candidate.LeaseExpiresAt = row.LeaseExpiresAt.Time
	}
	return candidate
}

func (store *PostgresUploadStore) ResolveUploadWorkerScope(
	ctx context.Context,
	platform WorkerPlatformContext,
	uploadID string,
) (WorkerScope, error) {
	if store == nil || store.beginner == nil || platform.RequestID == "" || platform.ActorID == "" ||
		!exactNonEmpty(uploadID) {
		return WorkerScope{}, ErrUploadConfiguration
	}
	var row coredb.V2029UploadWorkerScope
	err := coredb.WithPlatformGlobal(ctx, store.beginner, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "v2_029_upload_worker_resolve",
		RequestID: platform.RequestID,
		ActorID:   platform.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.NewV2029Queries(tx)
		if err := queries.SetV2029UploadWorkerContext(ctx, uploadID); err != nil {
			return err
		}
		var err error
		row, err = queries.ResolveV2029UploadWorkerScope(ctx, uploadID)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkerScope{}, ErrUploadNotFound
	}
	if err != nil {
		return WorkerScope{}, err
	}
	return WorkerScope{
		Scope:    Scope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID},
		UploadID: row.UploadID, Kind: UploadKind(row.Kind), State: LifecycleState(row.State),
		ScanState: ScanState(row.ScanState), ProcessingState: ProcessingState(row.ProcessingState),
		WorkVersion: row.WorkVersion,
	}, nil
}
