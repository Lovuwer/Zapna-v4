package staffprovisioning

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

const (
	pilotStaffProvisioningActor  = "service:pilot-staff-provisioning"
	pilotStaffProvisioningAction = "staff.provision.phase1"
)

type PostgresStore struct {
	DB          any
	AuditWriter audit.TxWriter
	Now         func() time.Time
}

func NewPostgresStore(database any, auditWriter audit.TxWriter) *PostgresStore {
	return &PostgresStore{DB: database, AuditWriter: auditWriter}
}

func (s *PostgresStore) Provision(ctx context.Context, mutation Mutation) (StoreResult, error) {
	if s == nil || s.DB == nil || s.AuditWriter == nil {
		return StoreResult{}, ErrStoreUnavailable
	}
	var result StoreResult
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    pilotStaffProvisioningAction,
		RequestID: mutation.RequestID,
		ActorID:   pilotStaffProvisioningActor,
	}, func(ctx context.Context, tx db.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT staff_actor_id::text, replayed
			FROM public.v2_013_provision_phase1_staff(
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid,
			  $5::bytea, $6::bytea, $7::text, $8::bytea, $9::bytea
			)
		`,
			mutation.TenantID,
			mutation.StoreID,
			mutation.OutletID,
			mutation.ActorID,
			mutation.KratosIdentityDigest,
			mutation.PhoneHMAC,
			string(mutation.Role),
			mutation.IdempotencyKeyHash,
			mutation.RequestHash,
		).Scan(&result.ActorID, &result.Replayed); err != nil {
			return mapPostgresError(err)
		}
		return db.WithTenantScopeTx(ctx, tx, mutation.TenantID, func(ctx context.Context, tx db.Tx) error {
			return audit.RequiredWriteTx(ctx, s.AuditWriter, tx, audit.Entry{
				TenantID:          mutation.TenantID,
				RequestID:         mutation.RequestID,
				ActorType:         "service",
				ActorID:           pilotStaffProvisioningActor,
				Capability:        pilotStaffProvisioningAction,
				Action:            pilotStaffProvisioningAction,
				TargetType:        "tenant_staff_assignment",
				TargetID:          mutation.ActorID,
				Decision:          "allow",
				Reason:            "private_pilot_command",
				IdempotencyKey:    audit.SafeIdempotencyReference(string(mutation.IdempotencyKeyHash)),
				RetentionClass:    audit.RetentionClassOperationalAudit,
				CreatedAt:         s.now(),
				OperationID:       "provisionPhase1Staff",
				HighRiskAbortable: true,
				SafeNew: map[string]any{
					"role":      mutation.Role,
					"store_id":  mutation.StoreID,
					"outlet_id": mutation.OutletID,
					"replayed":  result.Replayed,
				},
			})
		})
	})
	if err != nil {
		return StoreResult{}, err
	}
	if strings.TrimSpace(result.ActorID) != mutation.ActorID {
		return StoreResult{}, ErrStoreUnavailable
	}
	return result, nil
}

func (s *PostgresStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func mapPostgresError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return ErrConflict
		case "42501":
			return ErrStoreUnavailable
		case "P0002":
			return ErrInvalidRequest
		}
	}
	return ErrStoreUnavailable
}
