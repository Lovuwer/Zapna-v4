package serviceability

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type PostgresStoreSettingsRepository struct{}

func NewPostgresStoreSettingsRepository() *PostgresStoreSettingsRepository {
	return &PostgresStoreSettingsRepository{}
}

func (*PostgresStoreSettingsRepository) ReadStoreSettings(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
) (StoreSettingsSnapshot, error) {
	var result StoreSettingsSnapshot
	var scopeCount int
	err := tx.QueryRow(ctx, `
		SELECT
		  selected_store.store_id::text,
		  selected_outlet.outlet_id::text,
		  settings.version IS NOT NULL,
		  COALESCE(settings.version, 0),
		  COALESCE(settings.legal_name, ''),
		  COALESCE(settings.support_phone_e164, ''),
		  COALESCE(settings.address_line_1, ''),
		  COALESCE(settings.address_line_2, ''),
		  COALESCE(settings.city, ''),
		  COALESCE(settings.state_name, ''),
		  COALESCE(settings.postal_code, ''),
		  COALESCE(settings.time_zone, ''),
		  COALESCE(to_char(settings.opens_at_local, 'HH24:MI'), ''),
		  COALESCE(to_char(settings.closes_at_local, 'HH24:MI'), ''),
		  count(*) OVER ()
		FROM public.store AS selected_store
		JOIN public.outlet AS selected_outlet
		  ON selected_outlet.tenant_id = selected_store.tenant_id
		 AND selected_outlet.store_id = selected_store.store_id
		LEFT JOIN public.phase1_store_settings AS settings
		  ON settings.tenant_id = selected_store.tenant_id
		 AND settings.store_id = selected_store.store_id
		 AND settings.outlet_id = selected_outlet.outlet_id
		WHERE selected_store.tenant_id = $1::uuid
		  AND selected_store.status IN ('setup', 'active')
		  AND selected_outlet.status IN ('setup', 'active')
		ORDER BY selected_store.store_id, selected_outlet.outlet_id
		LIMIT 2
	`, authorization.TenantID).Scan(
		&result.StoreID,
		&result.OutletID,
		&result.Configured,
		&result.Version,
		&result.LegalName,
		&result.SupportPhoneE164,
		&result.AddressLine1,
		&result.AddressLine2,
		&result.City,
		&result.State,
		&result.PostalCode,
		&result.TimeZone,
		&result.OpensAtLocal,
		&result.ClosesAtLocal,
		&scopeCount,
	)
	if errors.Is(err, pgx.ErrNoRows) || scopeCount != 1 {
		return StoreSettingsSnapshot{}, ErrStoreSettingsUnready
	}
	if err != nil {
		return StoreSettingsSnapshot{}, ErrUnavailable
	}
	return result, nil
}

func (*PostgresStoreSettingsRepository) UpdateStoreSettings(
	ctx context.Context,
	tx db.Tx,
	authorization Authorization,
	command UpdateStoreSettingsCommand,
) (StoreSettingsSnapshot, error) {
	var result StoreSettingsSnapshot
	result.Configured = true
	err := tx.QueryRow(ctx, `
		SELECT
		  store_id::text,
		  outlet_id::text,
		  version,
		  legal_name,
		  support_phone_e164,
		  address_line_1,
		  COALESCE(address_line_2, ''),
		  city,
		  state_name,
		  postal_code,
		  time_zone,
		  opens_at_local,
		  closes_at_local
		FROM public.v2_013_upsert_phase1_store_settings(
		  $1::uuid, $2::uuid, $3,
		  $4, $5, $6, $7, $8, $9, $10, $11,
		  $12::time, $13::time
		)
	`,
		authorization.TenantID,
		authorization.ActorID,
		command.ExpectedVersion,
		command.LegalName,
		command.SupportPhoneE164,
		command.AddressLine1,
		command.AddressLine2,
		command.City,
		command.State,
		command.PostalCode,
		command.TimeZone,
		command.OpensAtLocal,
		command.ClosesAtLocal,
	).Scan(
		&result.StoreID,
		&result.OutletID,
		&result.Version,
		&result.LegalName,
		&result.SupportPhoneE164,
		&result.AddressLine1,
		&result.AddressLine2,
		&result.City,
		&result.State,
		&result.PostalCode,
		&result.TimeZone,
		&result.OpensAtLocal,
		&result.ClosesAtLocal,
	)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) {
			switch postgresError.Code {
			case "40001":
				return StoreSettingsSnapshot{}, ErrVersionConflict
			case "P0002":
				return StoreSettingsSnapshot{}, ErrStoreSettingsUnready
			}
		}
		return StoreSettingsSnapshot{}, ErrUnavailable
	}
	return result, nil
}
