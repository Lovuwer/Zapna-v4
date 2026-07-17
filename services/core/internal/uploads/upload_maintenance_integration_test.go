//go:build integration

package uploads

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
)

func TestUploadMaintenanceSourceLeaseCrashRecoveryAndStaleOwnerFencingPostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	coordinator := NewPostgresUploadMaintenanceCoordinator(pool)

	first := maintenanceIntegrationRequest(fixture.scope, fixture.actorID)
	firstLease, err := coordinator.BeginSourceMaintenance(ctx, first)
	if err != nil {
		t.Fatalf("begin source maintenance: %v", err)
	}
	if firstLease.FencingToken != 1 || firstLease.EpochID != first.EpochID || firstLease.LeaseID != first.LeaseID {
		t.Fatalf("first source lease = %#v", firstLease)
	}
	assertMaintenanceRuntimeAllowed(t, ctx, pool, fixture.scope, fixture.actorID, false)

	contender := maintenanceIntegrationRequest(fixture.scope, fixture.actorID)
	contender.EpochID = first.EpochID
	if _, err := coordinator.BeginSourceMaintenance(ctx, contender); !errors.Is(err, ErrUploadMaintenanceLeaseHeld) {
		t.Fatalf("live source contender error = %v, want lease held", err)
	}

	expireMaintenanceIntegrationLease(t, ctx, pool, fixture.scope, fixture.actorID, "upload_maintenance_epoch")
	wrongEpoch := maintenanceIntegrationRequest(fixture.scope, fixture.actorID)
	if _, err := coordinator.BeginSourceMaintenance(ctx, wrongEpoch); !errors.Is(err, ErrUploadMaintenanceEpochConflict) {
		t.Fatalf("expired source wrong epoch error = %v, want epoch conflict", err)
	}

	sameOwnerRecovered, err := coordinator.BeginSourceMaintenance(ctx, first)
	if err != nil {
		t.Fatalf("recover expired source maintenance with same owner: %v", err)
	}
	if sameOwnerRecovered.FencingToken != 2 {
		t.Fatalf("same-owner recovered source fence = %d, want 2", sameOwnerRecovered.FencingToken)
	}
	if err := coordinator.ValidateSourceMaintenance(ctx, first, firstLease.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("pre-crash source token error = %v, want stale", err)
	}
	if err := coordinator.ValidateSourceMaintenance(ctx, first, sameOwnerRecovered.FencingToken); err != nil {
		t.Fatalf("validate same-owner recovered source lease: %v", err)
	}

	expireMaintenanceIntegrationLease(t, ctx, pool, fixture.scope, fixture.actorID, "upload_maintenance_epoch")
	recovered, err := coordinator.BeginSourceMaintenance(ctx, contender)
	if err != nil {
		t.Fatalf("recover source maintenance: %v", err)
	}
	if recovered.FencingToken != 3 {
		t.Fatalf("recovered source fence = %d, want 3", recovered.FencingToken)
	}
	if err := coordinator.ValidateSourceMaintenance(ctx, first, sameOwnerRecovered.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("stale source validation error = %v", err)
	}
	if _, err := coordinator.RenewSourceMaintenance(ctx, first, sameOwnerRecovered.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("stale source renewal error = %v", err)
	}
	if err := coordinator.FinishSourceMaintenance(ctx, first, sameOwnerRecovered.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("stale source finish error = %v", err)
	}
	if err := coordinator.ValidateSourceMaintenance(ctx, contender, recovered.FencingToken); err != nil {
		t.Fatalf("validate recovered source lease: %v", err)
	}
	if err := coordinator.FinishSourceMaintenance(ctx, contender, recovered.FencingToken); err != nil {
		t.Fatalf("finish recovered source maintenance: %v", err)
	}
	assertMaintenanceRuntimeAllowed(t, ctx, pool, fixture.scope, fixture.actorID, true)
}

func TestUploadMaintenanceTargetRestoreBindsManifestAndBlocksSourceResumePostgres(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	coordinator := NewPostgresUploadMaintenanceCoordinator(pool)

	source := maintenanceIntegrationRequest(fixture.scope, fixture.actorID)
	sourceLease, err := coordinator.BeginSourceMaintenance(ctx, source)
	if err != nil {
		t.Fatalf("begin source maintenance: %v", err)
	}
	target := UploadRestoreLeaseRequest{
		UploadMaintenanceRequest: maintenanceIntegrationRequest(fixture.scope, fixture.actorID),
		ManifestSHA256:           strings.Repeat("a", 64),
	}
	target.EpochID = source.EpochID
	targetLease, err := coordinator.BeginTargetRestore(ctx, target)
	if err != nil {
		t.Fatalf("begin target restore: %v", err)
	}
	if targetLease.FencingToken != 1 {
		t.Fatalf("target restore fence = %d, want 1", targetLease.FencingToken)
	}
	if err := coordinator.FinishSourceMaintenance(ctx, source, sourceLease.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("source finish with active target error = %v", err)
	}

	wrongManifest := target
	wrongManifest.LeaseID = uuid.NewString()
	wrongManifest.RequestID = uuid.NewString()
	wrongManifest.ManifestSHA256 = strings.Repeat("b", 64)
	if _, err := coordinator.BeginTargetRestore(ctx, wrongManifest); !errors.Is(err, ErrUploadRestoreManifestConflict) {
		t.Fatalf("wrong manifest restore error = %v", err)
	}

	expireMaintenanceIntegrationLease(t, ctx, pool, fixture.scope, fixture.actorID, "upload_restore_lease")
	sameOwnerRecovered, err := coordinator.BeginTargetRestore(ctx, target)
	if err != nil {
		t.Fatalf("recover expired target restore with same owner: %v", err)
	}
	if sameOwnerRecovered.FencingToken != 2 {
		t.Fatalf("same-owner recovered target fence = %d, want 2", sameOwnerRecovered.FencingToken)
	}
	if err := coordinator.ValidateTargetRestore(ctx, target, targetLease.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("pre-crash target token error = %v, want stale", err)
	}
	if err := coordinator.ValidateTargetRestore(ctx, target, sameOwnerRecovered.FencingToken); err != nil {
		t.Fatalf("validate same-owner recovered target lease: %v", err)
	}

	expireMaintenanceIntegrationLease(t, ctx, pool, fixture.scope, fixture.actorID, "upload_restore_lease")
	recovered := target
	recovered.LeaseID = uuid.NewString()
	recovered.RequestID = uuid.NewString()
	recoveredLease, err := coordinator.BeginTargetRestore(ctx, recovered)
	if err != nil {
		t.Fatalf("recover target restore: %v", err)
	}
	if recoveredLease.FencingToken != 3 {
		t.Fatalf("recovered target fence = %d, want 3", recoveredLease.FencingToken)
	}
	if err := coordinator.ValidateTargetRestore(ctx, target, sameOwnerRecovered.FencingToken); !errors.Is(err, ErrUploadMaintenanceLeaseStale) {
		t.Fatalf("stale target validation error = %v", err)
	}
	if _, err := coordinator.RenewTargetRestore(ctx, recovered, recoveredLease.FencingToken); err != nil {
		t.Fatalf("renew recovered target restore: %v", err)
	}
	if err := coordinator.FinishTargetRestore(ctx, recovered, recoveredLease.FencingToken); err != nil {
		t.Fatalf("finish recovered target restore: %v", err)
	}
	if err := coordinator.FinishSourceMaintenance(ctx, source, sourceLease.FencingToken); err != nil {
		t.Fatalf("finish source maintenance after target: %v", err)
	}
	assertMaintenanceRuntimeAllowed(t, ctx, pool, fixture.scope, fixture.actorID, true)
}

func maintenanceIntegrationRequest(scope Scope, actorID string) UploadMaintenanceRequest {
	return UploadMaintenanceRequest{
		Scope:     scope,
		EpochID:   uuid.NewString(),
		LeaseID:   uuid.NewString(),
		ActorID:   actorID,
		RequestID: uuid.NewString(),
	}
}

func assertMaintenanceRuntimeAllowed(
	t *testing.T,
	ctx context.Context,
	beginner coredb.Beginner,
	scope Scope,
	actorID string,
	want bool,
) {
	t.Helper()
	var snapshot UploadMaintenanceSnapshot
	err := coredb.WithTenant(ctx, beginner, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		snapshot = LoadUploadMaintenanceSnapshot(ctx, tx, scope)
		return nil
	})
	if err != nil {
		t.Fatalf("read maintenance snapshot: %v", err)
	}
	if got := snapshot.RuntimeAllowed(); got != want {
		t.Fatalf("RuntimeAllowed() = %v, want %v (healthy=%v active=%v)", got, want, snapshot.Healthy(), snapshot.Active())
	}
}

func expireMaintenanceIntegrationLease(
	t *testing.T,
	ctx context.Context,
	beginner coredb.Beginner,
	scope Scope,
	actorID string,
	table string,
) {
	t.Helper()
	var query string
	switch table {
	case "upload_maintenance_epoch":
		query = "UPDATE upload_maintenance_epoch SET acquired_at = acquired_at - INTERVAL '5 minutes', lease_expires_at = statement_timestamp() - INTERVAL '1 second' WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND released_at IS NULL"
	case "upload_restore_lease":
		query = "UPDATE upload_restore_lease SET acquired_at = acquired_at - INTERVAL '5 minutes', lease_expires_at = statement_timestamp() - INTERVAL '1 second' WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND released_at IS NULL"
	default:
		t.Fatalf("unsupported lease table %q", table)
	}
	err := coredb.WithTenant(ctx, beginner, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, query,
			scope.TenantID, scope.StoreID, scope.OutletID)
		return err
	})
	if err != nil {
		t.Fatalf("expire %s lease: %v", table, err)
	}
}
