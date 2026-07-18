package uploads

import (
	"context"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

const UploadMaintenanceLeaseTTL = 2 * time.Minute

var (
	ErrUploadMaintenanceConfiguration = errors.New("upload maintenance configuration is invalid")
	ErrUploadMaintenanceActive        = errors.New("upload maintenance is active")
	ErrUploadMaintenanceLeaseHeld     = errors.New("upload maintenance lease is held")
	ErrUploadMaintenanceLeaseExpired  = errors.New("upload maintenance lease expired")
	ErrUploadMaintenanceLeaseStale    = errors.New("upload maintenance lease owner is stale")
	ErrUploadMaintenanceEpochConflict = errors.New("upload maintenance epoch conflicts with the active epoch")
	ErrUploadRestoreManifestConflict  = errors.New("upload restore manifest conflicts with the active restore")
	ErrUploadMaintenanceDependency    = errors.New("upload maintenance dependency is unavailable")
)

// UploadMaintenanceGate is implemented by the transaction already protecting
// the runtime mutation. Keeping the snapshot on that transaction avoids a
// check-then-mutate race with maintenance acquisition.
type UploadMaintenanceGate interface {
	MaintenanceSnapshot(context.Context, Scope) UploadMaintenanceSnapshot
}

func requireUploadRuntimeAllowed(ctx context.Context, gate UploadMaintenanceGate, scope Scope) error {
	if gate == nil {
		return ErrUploadMaintenanceDependency
	}
	snapshot := gate.MaintenanceSnapshot(ctx, scope)
	if !snapshot.Healthy() {
		return ErrUploadMaintenanceDependency
	}
	if snapshot.Active() {
		return ErrUploadMaintenanceActive
	}
	return nil
}

type UploadMaintenanceSnapshot struct {
	checked       bool
	sourceActive  bool
	restoreActive bool
}

func (snapshot UploadMaintenanceSnapshot) Healthy() bool {
	return snapshot.checked
}

func (snapshot UploadMaintenanceSnapshot) Active() bool {
	return snapshot.sourceActive || snapshot.restoreActive
}

func (snapshot UploadMaintenanceSnapshot) RuntimeAllowed() bool {
	return snapshot.Healthy() && !snapshot.Active()
}

func ResolveUploadMaintenanceSnapshot(sourceActive bool, restoreActive bool, err error) UploadMaintenanceSnapshot {
	return UploadMaintenanceSnapshot{
		checked:       err == nil,
		sourceActive:  sourceActive,
		restoreActive: restoreActive,
	}
}

type UploadMaintenanceRequest struct {
	Scope     Scope
	EpochID   string
	LeaseID   string
	ActorID   string
	RequestID string
}

type UploadRestoreLeaseRequest struct {
	UploadMaintenanceRequest
	ManifestSHA256 string
}

type UploadMaintenanceLease struct {
	EpochID        string
	LeaseID        string
	FencingToken   int64
	LeaseExpiresAt time.Time
}

type UploadMaintenanceCoordinator interface {
	BeginSourceMaintenance(context.Context, UploadMaintenanceRequest) (UploadMaintenanceLease, error)
	ValidateSourceMaintenance(context.Context, UploadMaintenanceRequest, int64) error
	RenewSourceMaintenance(context.Context, UploadMaintenanceRequest, int64) (UploadMaintenanceLease, error)
	FinishSourceMaintenance(context.Context, UploadMaintenanceRequest, int64) error
	BeginTargetRestore(context.Context, UploadRestoreLeaseRequest) (UploadMaintenanceLease, error)
	ValidateTargetRestore(context.Context, UploadRestoreLeaseRequest, int64) error
	RenewTargetRestore(context.Context, UploadRestoreLeaseRequest, int64) (UploadMaintenanceLease, error)
	FinishTargetRestore(context.Context, UploadRestoreLeaseRequest, int64) error
}

type PostgresUploadMaintenanceCoordinator struct {
	beginner coredb.Beginner
}

func NewPostgresUploadMaintenanceCoordinator(beginner coredb.Beginner) *PostgresUploadMaintenanceCoordinator {
	return &PostgresUploadMaintenanceCoordinator{beginner: beginner}
}

// LoadUploadMaintenanceSnapshot must run inside the caller's tenant-scoped
// mutation transaction. Its advisory lock is the same lock used by Begin*, so
// either maintenance wins first or the runtime mutation commits first.
func LoadUploadMaintenanceSnapshot(ctx context.Context, tx coredb.Tx, scope Scope) UploadMaintenanceSnapshot {
	if tx == nil || !scope.CanonicalUUIDs() {
		return ResolveUploadMaintenanceSnapshot(false, false, ErrUploadMaintenanceConfiguration)
	}
	if err := lockUploadMaintenanceScope(ctx, tx, scope); err != nil {
		return ResolveUploadMaintenanceSnapshot(false, false, err)
	}
	var sourceActive bool
	var restoreActive bool
	err := tx.QueryRow(ctx, `
		SELECT
		  EXISTS (
		    SELECT 1
		    FROM upload_maintenance_epoch
		    WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		      AND released_at IS NULL
		  ),
		  EXISTS (
		    SELECT 1
		    FROM upload_restore_lease
		    WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		      AND released_at IS NULL
		  )
	`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&sourceActive, &restoreActive)
	return ResolveUploadMaintenanceSnapshot(sourceActive, restoreActive, err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) BeginSourceMaintenance(
	ctx context.Context,
	request UploadMaintenanceRequest,
) (UploadMaintenanceLease, error) {
	if err := validateUploadMaintenanceRequest(coordinator, request); err != nil {
		return UploadMaintenanceLease{}, err
	}
	var lease UploadMaintenanceLease
	err := coordinator.withTenant(ctx, request, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		existing, now, err := loadActiveSourceMaintenance(ctx, tx, request.Scope)
		if errors.Is(err, pgx.ErrNoRows) {
			lease, err = insertSourceMaintenance(ctx, tx, request)
			return err
		}
		if err != nil {
			return err
		}
		if existing.EpochID != request.EpochID {
			return ErrUploadMaintenanceEpochConflict
		}
		fencingToken, requireExpired, updateErr := nextUploadMaintenanceLease(
			existing,
			request.LeaseID,
			now,
		)
		if updateErr != nil {
			return updateErr
		}
		lease, err = updateSourceMaintenanceLease(ctx, tx, request, fencingToken, requireExpired)
		return err
	})
	return lease, maintenanceDependency(err)
}

func nextUploadMaintenanceLease(
	existing UploadMaintenanceLease,
	requestedLeaseID string,
	now time.Time,
) (int64, bool, error) {
	if existing.LeaseID == requestedLeaseID && existing.LeaseExpiresAt.After(now) {
		return existing.FencingToken, false, nil
	}
	if existing.LeaseID != requestedLeaseID && existing.LeaseExpiresAt.After(now) {
		return 0, false, ErrUploadMaintenanceLeaseHeld
	}
	return existing.FencingToken + 1, true, nil
}

func (coordinator *PostgresUploadMaintenanceCoordinator) ValidateSourceMaintenance(
	ctx context.Context,
	request UploadMaintenanceRequest,
	fencingToken int64,
) error {
	if err := validateOwnedMaintenanceRequest(coordinator, request, fencingToken); err != nil {
		return err
	}
	err := coordinator.withTenant(ctx, request, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		var valid bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1
			  FROM upload_maintenance_epoch
			  WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			    AND maintenance_epoch = $4 AND lease_id = $5
			    AND fencing_token = $6 AND released_at IS NULL
			    AND lease_expires_at > statement_timestamp()
			)
		`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
			request.EpochID, request.LeaseID, fencingToken).Scan(&valid); err != nil {
			return err
		}
		if !valid {
			return ErrUploadMaintenanceLeaseStale
		}
		return nil
	})
	return maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) RenewSourceMaintenance(
	ctx context.Context,
	request UploadMaintenanceRequest,
	fencingToken int64,
) (UploadMaintenanceLease, error) {
	if err := validateOwnedMaintenanceRequest(coordinator, request, fencingToken); err != nil {
		return UploadMaintenanceLease{}, err
	}
	var lease UploadMaintenanceLease
	err := coordinator.withTenant(ctx, request, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		var err error
		lease, err = renewSourceMaintenance(ctx, tx, request, fencingToken)
		return err
	})
	return lease, maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) FinishSourceMaintenance(
	ctx context.Context,
	request UploadMaintenanceRequest,
	fencingToken int64,
) error {
	if err := validateOwnedMaintenanceRequest(coordinator, request, fencingToken); err != nil {
		return err
	}
	err := coordinator.withTenant(ctx, request, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		var released int
		err := tx.QueryRow(ctx, `
			UPDATE upload_maintenance_epoch AS epoch
			SET released_at = statement_timestamp(),
			    updated_at = statement_timestamp()
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			  AND maintenance_epoch = $4 AND lease_id = $5
			  AND fencing_token = $6 AND released_at IS NULL
			  AND lease_expires_at > statement_timestamp()
			  AND NOT EXISTS (
			    SELECT 1
			    FROM upload_restore_lease AS restore
			    WHERE restore.tenant_id = epoch.tenant_id
			      AND restore.store_id = epoch.store_id
			      AND restore.outlet_id = epoch.outlet_id
			      AND restore.released_at IS NULL
			  )
			RETURNING 1
		`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
			request.EpochID, request.LeaseID, fencingToken).Scan(&released)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUploadMaintenanceLeaseStale
		}
		return err
	})
	return maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) BeginTargetRestore(
	ctx context.Context,
	request UploadRestoreLeaseRequest,
) (UploadMaintenanceLease, error) {
	manifest, err := validateUploadRestoreLeaseRequest(coordinator, request)
	if err != nil {
		return UploadMaintenanceLease{}, err
	}
	var lease UploadMaintenanceLease
	err = coordinator.withTenant(ctx, request.UploadMaintenanceRequest, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		var sourceEpochPresent bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1
			  FROM upload_maintenance_epoch
			  WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			    AND maintenance_epoch = $4 AND released_at IS NULL
			)
		`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
			request.EpochID).Scan(&sourceEpochPresent); err != nil {
			return err
		}
		if !sourceEpochPresent {
			return ErrUploadMaintenanceEpochConflict
		}
		existing, existingManifest, now, err := loadActiveTargetRestore(ctx, tx, request.Scope)
		if errors.Is(err, pgx.ErrNoRows) {
			lease, err = insertTargetRestore(ctx, tx, request, manifest)
			return err
		}
		if err != nil {
			return err
		}
		if existing.EpochID != request.EpochID || subtle.ConstantTimeCompare(existingManifest, manifest) != 1 {
			return ErrUploadRestoreManifestConflict
		}
		fencingToken, requireExpired, updateErr := nextUploadMaintenanceLease(
			existing,
			request.LeaseID,
			now,
		)
		if updateErr != nil {
			return updateErr
		}
		lease, err = updateTargetRestoreLease(ctx, tx, request, manifest, fencingToken, requireExpired)
		return err
	})
	return lease, maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) ValidateTargetRestore(
	ctx context.Context,
	request UploadRestoreLeaseRequest,
	fencingToken int64,
) error {
	manifest, err := validateOwnedRestoreRequest(coordinator, request, fencingToken)
	if err != nil {
		return err
	}
	err = coordinator.withTenant(ctx, request.UploadMaintenanceRequest, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		var valid bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1
			  FROM upload_restore_lease
			  WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			    AND source_maintenance_epoch = $4 AND manifest_sha256 = $5
			    AND lease_id = $6 AND fencing_token = $7
			    AND released_at IS NULL
			    AND lease_expires_at > statement_timestamp()
			)
		`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
			request.EpochID, manifest, request.LeaseID, fencingToken).Scan(&valid); err != nil {
			return err
		}
		if !valid {
			return ErrUploadMaintenanceLeaseStale
		}
		return nil
	})
	return maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) RenewTargetRestore(
	ctx context.Context,
	request UploadRestoreLeaseRequest,
	fencingToken int64,
) (UploadMaintenanceLease, error) {
	manifest, err := validateOwnedRestoreRequest(coordinator, request, fencingToken)
	if err != nil {
		return UploadMaintenanceLease{}, err
	}
	var lease UploadMaintenanceLease
	err = coordinator.withTenant(ctx, request.UploadMaintenanceRequest, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		lease, err = renewTargetRestore(ctx, tx, request, manifest, fencingToken)
		return err
	})
	return lease, maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) FinishTargetRestore(
	ctx context.Context,
	request UploadRestoreLeaseRequest,
	fencingToken int64,
) error {
	manifest, err := validateOwnedRestoreRequest(coordinator, request, fencingToken)
	if err != nil {
		return err
	}
	err = coordinator.withTenant(ctx, request.UploadMaintenanceRequest, func(ctx context.Context, tx coredb.Tx) error {
		if err := lockUploadMaintenanceScope(ctx, tx, request.Scope); err != nil {
			return err
		}
		var released int
		err := tx.QueryRow(ctx, `
			UPDATE upload_restore_lease
			SET released_at = statement_timestamp(),
			    updated_at = statement_timestamp()
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			  AND source_maintenance_epoch = $4 AND manifest_sha256 = $5
			  AND lease_id = $6 AND fencing_token = $7
			  AND released_at IS NULL
			  AND lease_expires_at > statement_timestamp()
			RETURNING 1
		`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
			request.EpochID, manifest, request.LeaseID, fencingToken).Scan(&released)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUploadMaintenanceLeaseStale
		}
		return err
	})
	return maintenanceDependency(err)
}

func (coordinator *PostgresUploadMaintenanceCoordinator) withTenant(
	ctx context.Context,
	request UploadMaintenanceRequest,
	fn func(context.Context, coredb.Tx) error,
) error {
	return coredb.WithTenant(ctx, coordinator.beginner, coredb.TenantContext{
		TenantID:  request.Scope.TenantID,
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}, fn)
}

func validateUploadMaintenanceRequest(
	coordinator *PostgresUploadMaintenanceCoordinator,
	request UploadMaintenanceRequest,
) error {
	if coordinator == nil || coordinator.beginner == nil || !request.Scope.CanonicalUUIDs() ||
		!canonicalUUID(request.EpochID) || !canonicalUUID(request.LeaseID) ||
		strings.TrimSpace(request.ActorID) == "" || request.ActorID != strings.TrimSpace(request.ActorID) ||
		!canonicalUUID(request.RequestID) {
		return ErrUploadMaintenanceConfiguration
	}
	return nil
}

func validateOwnedMaintenanceRequest(
	coordinator *PostgresUploadMaintenanceCoordinator,
	request UploadMaintenanceRequest,
	fencingToken int64,
) error {
	if err := validateUploadMaintenanceRequest(coordinator, request); err != nil || fencingToken < 1 {
		return ErrUploadMaintenanceConfiguration
	}
	return nil
}

func validateUploadRestoreLeaseRequest(
	coordinator *PostgresUploadMaintenanceCoordinator,
	request UploadRestoreLeaseRequest,
) ([]byte, error) {
	if err := validateUploadMaintenanceRequest(coordinator, request.UploadMaintenanceRequest); err != nil ||
		len(request.ManifestSHA256) != 64 || request.ManifestSHA256 != strings.ToLower(request.ManifestSHA256) {
		return nil, ErrUploadMaintenanceConfiguration
	}
	manifest, err := hex.DecodeString(request.ManifestSHA256)
	if err != nil || len(manifest) != 32 {
		return nil, ErrUploadMaintenanceConfiguration
	}
	return manifest, nil
}

func validateOwnedRestoreRequest(
	coordinator *PostgresUploadMaintenanceCoordinator,
	request UploadRestoreLeaseRequest,
	fencingToken int64,
) ([]byte, error) {
	manifest, err := validateUploadRestoreLeaseRequest(coordinator, request)
	if err != nil || fencingToken < 1 {
		return nil, ErrUploadMaintenanceConfiguration
	}
	return manifest, nil
}

func canonicalUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}

func lockUploadMaintenanceScope(ctx context.Context, tx coredb.Tx, scope Scope) error {
	_, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(
		  hashtextextended(
		    'v2-029:upload-maintenance:' || $1::text || ':' || $2::text || ':' || $3::text,
		    0
		  )
		)
	`, scope.TenantID, scope.StoreID, scope.OutletID)
	return err
}

func loadActiveSourceMaintenance(
	ctx context.Context,
	tx coredb.Tx,
	scope Scope,
) (UploadMaintenanceLease, time.Time, error) {
	var lease UploadMaintenanceLease
	var now time.Time
	err := tx.QueryRow(ctx, `
		SELECT maintenance_epoch::text, lease_id::text, fencing_token,
		       lease_expires_at, statement_timestamp()
		FROM upload_maintenance_epoch
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		  AND released_at IS NULL
		FOR UPDATE
	`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken,
		&lease.LeaseExpiresAt, &now,
	)
	return lease, now, err
}

func insertSourceMaintenance(
	ctx context.Context,
	tx coredb.Tx,
	request UploadMaintenanceRequest,
) (UploadMaintenanceLease, error) {
	var lease UploadMaintenanceLease
	err := tx.QueryRow(ctx, `
		INSERT INTO upload_maintenance_epoch (
		  tenant_id, store_id, outlet_id, maintenance_epoch,
		  lease_id, fencing_token, lease_expires_at
		)
		VALUES ($1, $2, $3, $4, $5, 1, statement_timestamp() + INTERVAL '2 minutes')
		RETURNING maintenance_epoch::text, lease_id::text, fencing_token, lease_expires_at
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		request.EpochID, request.LeaseID).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken, &lease.LeaseExpiresAt,
	)
	return lease, err
}

func updateSourceMaintenanceLease(
	ctx context.Context,
	tx coredb.Tx,
	request UploadMaintenanceRequest,
	fencingToken int64,
	requireExpired bool,
) (UploadMaintenanceLease, error) {
	var lease UploadMaintenanceLease
	err := tx.QueryRow(ctx, `
		UPDATE upload_maintenance_epoch
		SET lease_id = $5,
		    fencing_token = $6,
		    lease_expires_at = statement_timestamp() + INTERVAL '2 minutes',
		    updated_at = statement_timestamp()
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		  AND maintenance_epoch = $4 AND released_at IS NULL
		  AND (NOT $7::boolean OR lease_expires_at <= statement_timestamp())
		RETURNING maintenance_epoch::text, lease_id::text, fencing_token, lease_expires_at
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		request.EpochID, request.LeaseID, fencingToken, requireExpired).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken, &lease.LeaseExpiresAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return UploadMaintenanceLease{}, ErrUploadMaintenanceLeaseStale
	}
	return lease, err
}

func renewSourceMaintenance(
	ctx context.Context,
	tx coredb.Tx,
	request UploadMaintenanceRequest,
	fencingToken int64,
) (UploadMaintenanceLease, error) {
	var lease UploadMaintenanceLease
	err := tx.QueryRow(ctx, `
		UPDATE upload_maintenance_epoch
		SET lease_expires_at = statement_timestamp() + INTERVAL '2 minutes',
		    updated_at = statement_timestamp()
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		  AND maintenance_epoch = $4 AND lease_id = $5
		  AND fencing_token = $6 AND released_at IS NULL
		  AND lease_expires_at > statement_timestamp()
		RETURNING maintenance_epoch::text, lease_id::text, fencing_token, lease_expires_at
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		request.EpochID, request.LeaseID, fencingToken).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken, &lease.LeaseExpiresAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return UploadMaintenanceLease{}, ErrUploadMaintenanceLeaseStale
	}
	return lease, err
}

func loadActiveTargetRestore(
	ctx context.Context,
	tx coredb.Tx,
	scope Scope,
) (UploadMaintenanceLease, []byte, time.Time, error) {
	var lease UploadMaintenanceLease
	var manifest []byte
	var now time.Time
	err := tx.QueryRow(ctx, `
		SELECT source_maintenance_epoch::text, lease_id::text, fencing_token,
		       lease_expires_at, manifest_sha256, statement_timestamp()
		FROM upload_restore_lease
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		  AND released_at IS NULL
		FOR UPDATE
	`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken,
		&lease.LeaseExpiresAt, &manifest, &now,
	)
	return lease, manifest, now, err
}

func insertTargetRestore(
	ctx context.Context,
	tx coredb.Tx,
	request UploadRestoreLeaseRequest,
	manifest []byte,
) (UploadMaintenanceLease, error) {
	var lease UploadMaintenanceLease
	err := tx.QueryRow(ctx, `
		INSERT INTO upload_restore_lease (
		  tenant_id, store_id, outlet_id, source_maintenance_epoch,
		  manifest_sha256, lease_id, fencing_token, lease_expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, 1, statement_timestamp() + INTERVAL '2 minutes')
		RETURNING source_maintenance_epoch::text, lease_id::text, fencing_token, lease_expires_at
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		request.EpochID, manifest, request.LeaseID).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken, &lease.LeaseExpiresAt,
	)
	return lease, err
}

func updateTargetRestoreLease(
	ctx context.Context,
	tx coredb.Tx,
	request UploadRestoreLeaseRequest,
	manifest []byte,
	fencingToken int64,
	requireExpired bool,
) (UploadMaintenanceLease, error) {
	var lease UploadMaintenanceLease
	err := tx.QueryRow(ctx, `
		UPDATE upload_restore_lease
		SET lease_id = $6,
		    fencing_token = $7,
		    lease_expires_at = statement_timestamp() + INTERVAL '2 minutes',
		    updated_at = statement_timestamp()
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		  AND source_maintenance_epoch = $4 AND manifest_sha256 = $5
		  AND released_at IS NULL
		  AND (NOT $8::boolean OR lease_expires_at <= statement_timestamp())
		RETURNING source_maintenance_epoch::text, lease_id::text, fencing_token, lease_expires_at
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		request.EpochID, manifest, request.LeaseID, fencingToken, requireExpired).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken, &lease.LeaseExpiresAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return UploadMaintenanceLease{}, ErrUploadMaintenanceLeaseStale
	}
	return lease, err
}

func renewTargetRestore(
	ctx context.Context,
	tx coredb.Tx,
	request UploadRestoreLeaseRequest,
	manifest []byte,
	fencingToken int64,
) (UploadMaintenanceLease, error) {
	var lease UploadMaintenanceLease
	err := tx.QueryRow(ctx, `
		UPDATE upload_restore_lease
		SET lease_expires_at = statement_timestamp() + INTERVAL '2 minutes',
		    updated_at = statement_timestamp()
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
		  AND source_maintenance_epoch = $4 AND manifest_sha256 = $5
		  AND lease_id = $6 AND fencing_token = $7
		  AND released_at IS NULL
		  AND lease_expires_at > statement_timestamp()
		RETURNING source_maintenance_epoch::text, lease_id::text, fencing_token, lease_expires_at
	`, request.Scope.TenantID, request.Scope.StoreID, request.Scope.OutletID,
		request.EpochID, manifest, request.LeaseID, fencingToken).Scan(
		&lease.EpochID, &lease.LeaseID, &lease.FencingToken, &lease.LeaseExpiresAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return UploadMaintenanceLease{}, ErrUploadMaintenanceLeaseStale
	}
	return lease, err
}

func maintenanceDependency(err error) error {
	if err == nil ||
		errors.Is(err, ErrUploadMaintenanceConfiguration) ||
		errors.Is(err, ErrUploadMaintenanceLeaseHeld) ||
		errors.Is(err, ErrUploadMaintenanceLeaseExpired) ||
		errors.Is(err, ErrUploadMaintenanceLeaseStale) ||
		errors.Is(err, ErrUploadMaintenanceEpochConflict) ||
		errors.Is(err, ErrUploadRestoreManifestConflict) {
		return err
	}
	return errors.Join(ErrUploadMaintenanceDependency, err)
}
