package uploads

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUploadMaintenanceSnapshotFailsClosed(t *testing.T) {
	tests := []struct {
		name           string
		snapshot       UploadMaintenanceSnapshot
		wantHealthy    bool
		wantActive     bool
		runtimeAllowed bool
	}{
		{
			name:           "healthy idle",
			snapshot:       ResolveUploadMaintenanceSnapshot(false, false, nil),
			wantHealthy:    true,
			runtimeAllowed: true,
		},
		{
			name:        "source maintenance",
			snapshot:    ResolveUploadMaintenanceSnapshot(true, false, nil),
			wantHealthy: true,
			wantActive:  true,
		},
		{
			name:        "target restore",
			snapshot:    ResolveUploadMaintenanceSnapshot(false, true, nil),
			wantHealthy: true,
			wantActive:  true,
		},
		{
			name:       "dependency failure",
			snapshot:   ResolveUploadMaintenanceSnapshot(false, false, errors.New("database unavailable")),
			wantActive: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.snapshot.Healthy(); got != test.wantHealthy {
				t.Fatalf("Healthy() = %v, want %v", got, test.wantHealthy)
			}
			if got := test.snapshot.Active(); got != test.wantActive {
				t.Fatalf("Active() = %v, want %v", got, test.wantActive)
			}
			if got := test.snapshot.RuntimeAllowed(); got != test.runtimeAllowed {
				t.Fatalf("RuntimeAllowed() = %v, want %v", got, test.runtimeAllowed)
			}
		})
	}
}

func TestUploadMaintenanceCoordinatorRejectsMalformedAuthority(t *testing.T) {
	coordinator := NewPostgresUploadMaintenanceCoordinator(struct{}{})
	valid := UploadMaintenanceRequest{
		Scope: Scope{
			TenantID: uuid.NewString(),
			StoreID:  uuid.NewString(),
			OutletID: uuid.NewString(),
		},
		EpochID:   uuid.NewString(),
		LeaseID:   uuid.NewString(),
		ActorID:   "service:v2-029-upload-backup",
		RequestID: uuid.NewString(),
	}

	invalidEpoch := valid
	invalidEpoch.EpochID = "not-an-epoch"
	if _, err := coordinator.BeginSourceMaintenance(t.Context(), invalidEpoch); !errors.Is(err, ErrUploadMaintenanceConfiguration) {
		t.Fatalf("BeginSourceMaintenance invalid epoch error = %v", err)
	}

	restore := UploadRestoreLeaseRequest{
		UploadMaintenanceRequest: valid,
		ManifestSHA256:           "ABCDEF",
	}
	if _, err := coordinator.BeginTargetRestore(t.Context(), restore); !errors.Is(err, ErrUploadMaintenanceConfiguration) {
		t.Fatalf("BeginTargetRestore invalid manifest error = %v", err)
	}

	if err := coordinator.ValidateSourceMaintenance(t.Context(), valid, 0); !errors.Is(err, ErrUploadMaintenanceConfiguration) {
		t.Fatalf("ValidateSourceMaintenance zero fence error = %v", err)
	}
}

func TestPostgresUploadMaintenanceCoordinatorImplementsContract(t *testing.T) {
	var _ UploadMaintenanceCoordinator = (*PostgresUploadMaintenanceCoordinator)(nil)
}

func TestNextUploadMaintenanceLeaseFencesExpiredSameOwner(t *testing.T) {
	now := time.Date(2026, time.July, 18, 0, 0, 0, 0, time.UTC)
	existing := UploadMaintenanceLease{
		LeaseID:        uuid.NewString(),
		FencingToken:   4,
		LeaseExpiresAt: now.Add(-time.Second),
	}
	token, requireExpired, err := nextUploadMaintenanceLease(existing, existing.LeaseID, now)
	if err != nil {
		t.Fatal(err)
	}
	if token != 5 || !requireExpired {
		t.Fatalf("expired same-owner takeover = token %d requireExpired %t, want 5 true",
			token, requireExpired)
	}
}

func TestRequireUploadRuntimeAllowedFailsClosed(t *testing.T) {
	scope := Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	tests := []struct {
		name     string
		snapshot UploadMaintenanceSnapshot
		wantErr  error
	}{
		{name: "idle", snapshot: ResolveUploadMaintenanceSnapshot(false, false, nil)},
		{name: "source maintenance", snapshot: ResolveUploadMaintenanceSnapshot(true, false, nil), wantErr: ErrUploadMaintenanceActive},
		{name: "target restore", snapshot: ResolveUploadMaintenanceSnapshot(false, true, nil), wantErr: ErrUploadMaintenanceActive},
		{name: "dependency failure", snapshot: ResolveUploadMaintenanceSnapshot(false, false, errors.New("database unavailable")), wantErr: ErrUploadMaintenanceDependency},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := requireUploadRuntimeAllowed(t.Context(), fixedUploadMaintenanceGate{snapshot: test.snapshot}, scope)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("requireUploadRuntimeAllowed() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

type fixedUploadMaintenanceGate struct {
	snapshot UploadMaintenanceSnapshot
}

func (gate fixedUploadMaintenanceGate) MaintenanceSnapshot(context.Context, Scope) UploadMaintenanceSnapshot {
	return gate.snapshot
}
