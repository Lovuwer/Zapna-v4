package serviceability

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type PostgresRepository struct{}

func NewPostgresRepository() *PostgresRepository {
	return &PostgresRepository{}
}

func (*PostgresRepository) LoadActivePolicy(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
) (Policy, error) {
	var policy Policy
	err := tx.QueryRow(ctx, `
		SELECT policy.tenant_id::text, policy.store_id::text,
		       policy.outlet_id::text, policy.version,
		       policy.center_latitude_e7, policy.center_longitude_e7,
		       policy.delivery_radius_meters
		FROM public.outlet_delivery_policy AS policy
		JOIN public.store AS selected_store
		  ON selected_store.tenant_id = policy.tenant_id
		 AND selected_store.store_id = policy.store_id
		 AND selected_store.status IN ('setup', 'active')
		JOIN public.outlet AS selected_outlet
		  ON selected_outlet.tenant_id = policy.tenant_id
		 AND selected_outlet.store_id = policy.store_id
		 AND selected_outlet.outlet_id = policy.outlet_id
		 AND selected_outlet.status IN ('setup', 'active')
		WHERE policy.tenant_id = $1::uuid
		  AND policy.state = 'active'
		ORDER BY policy.store_id, policy.outlet_id
		LIMIT 2
	`, authorization.TenantID).Scan(
		&policy.TenantID, &policy.StoreID, &policy.OutletID, &policy.Version,
		&policy.CenterLatitudeE7, &policy.CenterLongitudeE7,
		&policy.DeliveryRadiusMeters,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Policy{}, ErrPolicyUnready
	}
	if err != nil || policy.Version < 1 || policy.DeliveryRadiusMeters < 100 {
		return Policy{}, ErrUnavailable
	}
	var count int
	if err := tx.QueryRow(ctx, `
		SELECT count(*)
		FROM public.outlet_delivery_policy
		WHERE tenant_id = $1::uuid AND state = 'active'
	`, authorization.TenantID).Scan(&count); err != nil {
		return Policy{}, ErrUnavailable
	}
	if count != 1 {
		return Policy{}, ErrPolicyUnready
	}
	return policy, nil
}

func (*PostgresRepository) ConfirmAddress(
	ctx context.Context,
	tx db.Tx,
	command ConfirmPersistenceCommand,
) (AddressDecision, error) {
	var result AddressDecision
	err := tx.QueryRow(ctx, `
		SELECT address_id::text, address_version, decision_id::text,
		       serviceability_version, store_id::text, outlet_id::text,
		       serviceable, reason, distance_meters
		FROM public.v2_014_confirm_customer_address(
		  $1::uuid, $2::uuid, $3::uuid, $4::uuid,
		  $5, $6, $7, $8, $9, $10,
		  $11, $12, $13::uuid, $14::uuid, $15, $16, $17, $18
		)
	`, command.Authorization.TenantID, command.Authorization.ActorID,
		command.AddressID, command.DecisionID,
		command.Command.Label, command.Command.AddressLine1,
		command.Command.AddressLine2, command.Command.City,
		command.Command.State, command.Command.PostalCode,
		command.Command.LatitudeE7, command.Command.LongitudeE7,
		command.Policy.StoreID, command.Policy.OutletID, command.Policy.Version,
		command.DistanceMeters, command.Serviceable, command.ConfirmedAt,
	).Scan(
		&result.AddressID, &result.AddressVersion, &result.DecisionID,
		&result.ServiceabilityVersion, &result.StoreID, &result.OutletID,
		&result.Serviceable, &result.Reason, &result.DistanceMeters,
	)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "P0002" {
			return AddressDecision{}, ErrPolicyUnready
		}
		return AddressDecision{}, ErrUnavailable
	}
	return result, nil
}

func (*PostgresRepository) ConfigurePolicy(
	ctx context.Context,
	tx db.Tx,
	command ConfigurePolicyPersistenceCommand,
) (PolicySnapshot, error) {
	var result PolicySnapshot
	err := tx.QueryRow(ctx, `
		SELECT store_id::text, outlet_id::text, version,
		       center_latitude_e7, center_longitude_e7,
		       delivery_radius_meters
		FROM public.v2_014_configure_outlet_delivery_policy(
		  $1::uuid, $2::uuid, $3, $4, $5, $6
		)
	`, command.Authorization.TenantID, command.Authorization.ActorID,
		command.Command.ExpectedVersion, command.Command.CenterLatitudeE7,
		command.Command.CenterLongitudeE7, command.Command.DeliveryRadiusMeters,
	).Scan(
		&result.StoreID, &result.OutletID, &result.Version,
		&result.CenterLatitudeE7, &result.CenterLongitudeE7,
		&result.DeliveryRadiusMeters,
	)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) {
			switch postgresError.Code {
			case "40001":
				return PolicySnapshot{}, ErrVersionConflict
			case "P0002":
				return PolicySnapshot{}, ErrPolicyUnready
			}
		}
		return PolicySnapshot{}, ErrUnavailable
	}
	return result, nil
}
