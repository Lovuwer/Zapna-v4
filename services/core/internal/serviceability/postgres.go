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

func (*PostgresRepository) ReadSelectedAddress(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
) (SelectedAddressSnapshot, error) {
	var result SelectedAddressSnapshot
	err := tx.QueryRow(ctx, `
		SELECT address.address_id::text, address.version, address.label,
		       address.address_line_1, COALESCE(address.address_line_2, ''),
		       address.city, address.state_name, address.postal_code,
		       address.latitude_e7, address.longitude_e7,
		       decision.decision_id::text, decision.serviceability_version,
		       decision.store_id::text, decision.outlet_id::text,
		       decision.serviceable, decision.reason, decision.distance_meters
		FROM public.customer_address AS address
		JOIN LATERAL (
		  SELECT candidate.decision_id, candidate.serviceability_version,
		         candidate.store_id, candidate.outlet_id, candidate.serviceable,
		         candidate.reason, candidate.distance_meters
		  FROM public.customer_serviceability_decision AS candidate
		  WHERE candidate.tenant_id = address.tenant_id
		    AND candidate.customer_actor_id = address.customer_actor_id
		    AND candidate.address_id = address.address_id
		    AND candidate.address_version = address.version
		  ORDER BY candidate.decided_at DESC, candidate.decision_id DESC
		  LIMIT 1
		) AS decision ON TRUE
		WHERE address.tenant_id = $1::uuid
		  AND address.customer_actor_id = $2::uuid
		  AND address.selected
		  AND address.deleted_at IS NULL
		LIMIT 1
	`, authorization.TenantID, authorization.ActorID).Scan(
		&result.AddressID, &result.AddressVersion, &result.Label,
		&result.AddressLine1, &result.AddressLine2, &result.City,
		&result.State, &result.PostalCode, &result.LatitudeE7,
		&result.LongitudeE7, &result.DecisionID, &result.ServiceabilityVersion,
		&result.StoreID, &result.OutletID, &result.Serviceable,
		&result.Reason, &result.DistanceMeters,
	)
	if err != nil {
		return SelectedAddressSnapshot{}, ErrUnavailable
	}
	return result, nil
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
