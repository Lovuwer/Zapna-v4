package orderroot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type PostgresCheckoutRepository struct{}

func NewPostgresCheckoutRepository() *PostgresCheckoutRepository {
	return &PostgresCheckoutRepository{}
}

func (repository *PostgresCheckoutRepository) ListWindows(
	ctx context.Context,
	tx db.Tx,
	authorization CheckoutAuthorization,
	query CheckoutWindowsQuery,
	now time.Time,
) ([]CheckoutWindow, error) {
	if repository == nil || tx == nil {
		return nil, ErrCheckoutUnavailable
	}
	if _, _, err := loadCheckoutAddressFacts(
		ctx,
		tx,
		authorization,
		query.AddressID,
		query.AddressVersion,
	); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `
		SELECT
		  slot.slot_id::text,
		  slot.version,
		  slot.local_service_date::text,
		  slot.starts_at,
		  slot.ends_at,
		  slot.cutoff_at
		FROM public.fulfilment_window_slot AS slot
		WHERE slot.tenant_id = $1::uuid
		  AND slot.store_id = $2::uuid
		  AND slot.outlet_id = $3::uuid
		  AND slot.mode = 'delivery'
		  AND slot.state = 'open'
		  AND slot.cutoff_at > $4::timestamptz
		  AND slot.starts_at > $4::timestamptz
		  AND slot.booked_count < slot.capacity
		  AND slot.local_service_date BETWEEN
		    ($4::timestamptz AT TIME ZONE 'Asia/Kolkata')::date
		    AND (($4::timestamptz AT TIME ZONE 'Asia/Kolkata')::date + 1)
		ORDER BY slot.local_service_date, slot.starts_at, slot.slot_id
	`, authorization.TenantID, authorization.StoreID, authorization.OutletID, now)
	if err != nil {
		return nil, classifyCheckoutPostgresError(err)
	}
	defer rows.Close()
	windows := make([]CheckoutWindow, 0)
	for rows.Next() {
		var window CheckoutWindow
		if err := rows.Scan(
			&window.SlotID,
			&window.Version,
			&window.LocalServiceDate,
			&window.StartsAt,
			&window.EndsAt,
			&window.CutoffAt,
		); err != nil {
			return nil, ErrCheckoutUnavailable
		}
		windows = append(windows, window)
	}
	if err := rows.Err(); err != nil {
		return nil, classifyCheckoutPostgresError(err)
	}
	return windows, nil
}

func (repository *PostgresCheckoutRepository) PreviewStarted(
	ctx context.Context,
	tx db.Tx,
	command CheckoutPreviewPersistenceCommand,
) (CheckoutQuoteResult, error) {
	if repository == nil || tx == nil {
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}
	addressSnapshot, serviceabilityVersion, err := loadCheckoutAddressFacts(
		ctx,
		tx,
		command.Authorization,
		command.AddressID,
		command.AddressVersion,
	)
	if err != nil {
		return CheckoutQuoteResult{}, err
	}

	var cartID string
	var cartVersion int64
	err = tx.QueryRow(ctx, `
		SELECT cart.cart_id::text, cart.version
		FROM public.customer_cart AS cart
		WHERE cart.tenant_id = $1::uuid
		  AND cart.store_id = $2::uuid
		  AND cart.outlet_id = $3::uuid
		  AND cart.customer_actor_id = $4::text
		  AND cart.state = 'active'
		FOR SHARE
	`,
		command.Authorization.TenantID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
		command.Authorization.ActorID,
	).Scan(&cartID, &cartVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckoutQuoteResult{}, ErrCheckoutCartEmpty
	}
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}

	lockRows, err := tx.Query(ctx, `
		SELECT line.listing_id
		FROM public.customer_cart_line AS line
		JOIN public.listing AS listing
		  ON listing.tenant_id = line.tenant_id
		  AND listing.store_id = line.store_id
		  AND listing.outlet_id = line.outlet_id
		  AND listing.listing_id = line.listing_id
		JOIN public.product AS product
		  ON product.tenant_id = listing.tenant_id
		  AND product.store_id = listing.store_id
		  AND product.outlet_id = listing.outlet_id
		  AND product.product_id = listing.product_id
		JOIN public.listing_stock_account AS account
		  ON account.tenant_id = listing.tenant_id
		  AND account.store_id = listing.store_id
		  AND account.outlet_id = listing.outlet_id
		  AND account.listing_id = listing.listing_id
		JOIN public.stock_snapshot AS snapshot
		  ON snapshot.tenant_id = listing.tenant_id
		  AND snapshot.store_id = listing.store_id
		  AND snapshot.outlet_id = listing.outlet_id
		  AND snapshot.listing_id = listing.listing_id
		WHERE line.tenant_id = $1::uuid
		  AND line.store_id = $2::uuid
		  AND line.outlet_id = $3::uuid
		  AND line.cart_id = $4::uuid
		ORDER BY line.listing_id
		FOR SHARE OF line, listing, product, account, snapshot
	`,
		command.Authorization.TenantID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
		cartID,
	)
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}
	for lockRows.Next() {
		var ignored string
		if err := lockRows.Scan(&ignored); err != nil {
			lockRows.Close()
			return CheckoutQuoteResult{}, ErrCheckoutUnavailable
		}
	}
	if err := lockRows.Err(); err != nil {
		lockRows.Close()
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}
	lockRows.Close()

	var lineCount int
	var subtotalPaise int64
	var catalogInvalid bool
	var insufficientStock bool
	var linesSnapshot []byte
	err = tx.QueryRow(ctx, `
		SELECT
		  count(*)::integer,
		  COALESCE(sum(listing.selling_price_paise::bigint * line.quantity), 0)::bigint,
		  COALESCE(bool_or(
		    listing.status <> 'published'
		    OR NOT listing.is_orderable
		    OR listing.primary_image_state <> 'ready'
		    OR listing.selling_price_paise IS NULL
		    OR product.status <> 'published'
		    OR product.image_upload_id IS NULL
		    OR account.online_suppressed_at IS NOT NULL
		  ), false),
		  COALESCE(bool_or(account.available_to_sell < line.quantity), false),
		  COALESCE(
		    jsonb_agg(
		      jsonb_build_object(
		        'listing_id', listing.listing_id,
		        'product_id', product.product_id,
		        'approved_name', product.display_name,
		        'pack_size', product.pack_size,
		        'unit_of_measure', product.unit_of_measure,
		        'listing_version', listing.version,
		        'stock_version', snapshot.version,
		        'unit_price_paise', listing.selling_price_paise,
		        'quantity', line.quantity,
		        'line_total_paise', listing.selling_price_paise::bigint * line.quantity
		      )
		      ORDER BY listing.listing_id
		    ),
		    '[]'::jsonb
		  )
		FROM public.customer_cart_line AS line
		JOIN public.listing AS listing
		  ON listing.tenant_id = line.tenant_id
		  AND listing.store_id = line.store_id
		  AND listing.outlet_id = line.outlet_id
		  AND listing.listing_id = line.listing_id
		JOIN public.product AS product
		  ON product.tenant_id = listing.tenant_id
		  AND product.store_id = listing.store_id
		  AND product.outlet_id = listing.outlet_id
		  AND product.product_id = listing.product_id
		JOIN public.listing_stock_account AS account
		  ON account.tenant_id = listing.tenant_id
		  AND account.store_id = listing.store_id
		  AND account.outlet_id = listing.outlet_id
		  AND account.listing_id = listing.listing_id
		JOIN public.stock_snapshot AS snapshot
		  ON snapshot.tenant_id = listing.tenant_id
		  AND snapshot.store_id = listing.store_id
		  AND snapshot.outlet_id = listing.outlet_id
		  AND snapshot.listing_id = listing.listing_id
		WHERE line.tenant_id = $1::uuid
		  AND line.store_id = $2::uuid
		  AND line.outlet_id = $3::uuid
		  AND line.cart_id = $4::uuid
	`,
		command.Authorization.TenantID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
		cartID,
	).Scan(
		&lineCount,
		&subtotalPaise,
		&catalogInvalid,
		&insufficientStock,
		&linesSnapshot,
	)
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}
	switch {
	case lineCount == 0:
		return CheckoutQuoteResult{}, ErrCheckoutCartEmpty
	case catalogInvalid:
		return CheckoutQuoteResult{}, ErrCheckoutCatalogChanged
	case insufficientStock:
		return CheckoutQuoteResult{}, ErrCheckoutInsufficientStock
	}

	var configurationVersion int64
	var minimumSubtotalPaise int64
	var deliveryFeePaise int64
	var freeDeliveryThresholdPaise int64
	err = tx.QueryRow(ctx, `
		SELECT
		  configuration.version,
		  configuration.minimum_order_subtotal_paise,
		  configuration.delivery_fee_paise,
		  configuration.free_delivery_subtotal_threshold_paise
		FROM public.commerce_configuration_revision AS configuration
		WHERE configuration.tenant_id = $1::uuid
		  AND configuration.store_id = $2::uuid
		  AND configuration.outlet_id = $3::uuid
		ORDER BY configuration.version DESC
		LIMIT 1
	`,
		command.Authorization.TenantID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
	).Scan(
		&configurationVersion,
		&minimumSubtotalPaise,
		&deliveryFeePaise,
		&freeDeliveryThresholdPaise,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}
	if subtotalPaise < minimumSubtotalPaise {
		return CheckoutQuoteResult{}, ErrCheckoutMinimumNotMet
	}
	if subtotalPaise >= freeDeliveryThresholdPaise {
		deliveryFeePaise = 0
	}

	var window CheckoutWindow
	err = tx.QueryRow(ctx, `
		SELECT
		  slot.slot_id::text,
		  slot.version,
		  slot.local_service_date::text,
		  slot.starts_at,
		  slot.ends_at,
		  slot.cutoff_at
		FROM public.fulfilment_window_slot AS slot
		WHERE slot.tenant_id = $1::uuid
		  AND slot.store_id = $2::uuid
		  AND slot.outlet_id = $3::uuid
		  AND slot.slot_id = $4::uuid
		  AND slot.version = $5::bigint
		  AND slot.mode = 'delivery'
		  AND slot.state = 'open'
		  AND slot.cutoff_at > $6::timestamptz
		  AND slot.starts_at > $6::timestamptz
		  AND slot.booked_count < slot.capacity
		  AND slot.local_service_date BETWEEN
		    ($6::timestamptz AT TIME ZONE 'Asia/Kolkata')::date
		    AND (($6::timestamptz AT TIME ZONE 'Asia/Kolkata')::date + 1)
		FOR SHARE
	`,
		command.Authorization.TenantID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
		command.WindowSlotID,
		command.WindowSlotVersion,
		command.CreatedAt,
	).Scan(
		&window.SlotID,
		&window.Version,
		&window.LocalServiceDate,
		&window.StartsAt,
		&window.EndsAt,
		&window.CutoffAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckoutQuoteResult{}, ErrCheckoutWindowUnavailable
	}
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}
	var windowSnapshot []byte
	err = tx.QueryRow(ctx, `
		SELECT pg_catalog.jsonb_build_object(
		  'slot_id', $1::uuid,
		  'starts_at', $2::timestamptz,
		  'ends_at', $3::timestamptz,
		  'mode', 'delivery',
		  'version', $4::bigint
		)
	`,
		window.SlotID,
		window.StartsAt,
		window.EndsAt,
		window.Version,
	).Scan(&windowSnapshot)
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}

	result := CheckoutQuoteResult{
		QuoteID: command.QuoteID, CartID: cartID, CartVersion: cartVersion,
		AddressID: command.AddressID, AddressVersion: command.AddressVersion,
		ServiceabilityVersion: serviceabilityVersion, Window: window,
		CommercialConfigurationVersion: configurationVersion,
		SubtotalPaise:                  subtotalPaise, DeliveryFeePaise: deliveryFeePaise,
		TotalPaise: subtotalPaise + deliveryFeePaise, PaymentMethod: "cod",
		ExpiresAt: command.ExpiresAt,
	}
	commandTag, err := tx.Exec(ctx, `
		INSERT INTO public.checkout_quote (
		  tenant_id, store_id, outlet_id, quote_id, customer_actor_id,
		  cart_id, cart_version, address_id, address_version, address_snapshot,
		  serviceability_version, window_slot_id, window_snapshot,
		  commercial_configuration_version, lines_snapshot,
		  subtotal_paise, delivery_fee_paise, total_paise, payment_method,
		  canonical_payload_hash, expires_at, created_at
		)
		VALUES (
		  $1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::text,
		  $6::uuid, $7::bigint, $8::uuid, $9::bigint, $10::jsonb,
		  $11::bigint, $12::uuid, $13::jsonb,
		  $14::bigint, $15::jsonb,
		  $16::bigint, $17::bigint, $18::bigint, 'cod',
		  $19::text, $20::timestamptz, $21::timestamptz
		)
	`,
		command.Authorization.TenantID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
		command.QuoteID,
		command.Authorization.ActorID,
		cartID,
		cartVersion,
		command.AddressID,
		command.AddressVersion,
		addressSnapshot,
		serviceabilityVersion,
		command.WindowSlotID,
		windowSnapshot,
		configurationVersion,
		linesSnapshot,
		result.SubtotalPaise,
		result.DeliveryFeePaise,
		result.TotalPaise,
		command.CanonicalPayloadHash,
		command.ExpiresAt,
		command.CreatedAt,
	)
	if err != nil {
		return CheckoutQuoteResult{}, classifyCheckoutPostgresError(err)
	}
	if commandTag.RowsAffected() != 1 {
		return CheckoutQuoteResult{}, ErrCheckoutUnavailable
	}
	return result, nil
}

func loadCheckoutAddressFacts(
	ctx context.Context,
	tx db.Tx,
	authorization CheckoutAuthorization,
	addressID string,
	addressVersion int64,
) ([]byte, int64, error) {
	var snapshot []byte
	var serviceabilityVersion *int64
	var serviceable *bool
	err := tx.QueryRow(ctx, `
		SELECT
		  jsonb_build_object(
		    'label', address.label,
		    'address_line_1', address.address_line_1,
		    'address_line_2', address.address_line_2,
		    'city', address.city,
		    'state_name', address.state_name,
		    'postal_code', address.postal_code,
		    'latitude_e7', address.latitude_e7,
		    'longitude_e7', address.longitude_e7
		  ),
		  decision.serviceability_version,
		  decision.serviceable
		FROM public.customer_address AS address
		LEFT JOIN LATERAL (
		  SELECT candidate.serviceability_version, candidate.serviceable
		  FROM public.customer_serviceability_decision AS candidate
		  WHERE candidate.tenant_id = address.tenant_id
		    AND candidate.customer_actor_id = address.customer_actor_id
		    AND candidate.address_id = address.address_id
		    AND candidate.address_version = address.version
		    AND candidate.store_id = $5::uuid
		    AND candidate.outlet_id = $6::uuid
		  ORDER BY candidate.decided_at DESC, candidate.decision_id DESC
		  LIMIT 1
		) AS decision ON true
		WHERE address.tenant_id = $1::uuid
		  AND address.customer_actor_id = $2::uuid
		  AND address.address_id = $3::uuid
		  AND address.version = $4::bigint
		  AND address.selected
		  AND address.deleted_at IS NULL
	`,
		authorization.TenantID,
		authorization.ActorID,
		addressID,
		addressVersion,
		authorization.StoreID,
		authorization.OutletID,
	).Scan(&snapshot, &serviceabilityVersion, &serviceable)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, ErrCheckoutAddressStale
	}
	if err != nil {
		return nil, 0, classifyCheckoutPostgresError(err)
	}
	if serviceabilityVersion == nil || serviceable == nil || !*serviceable ||
		*serviceabilityVersion <= 0 {
		return nil, 0, ErrCheckoutUnserviceable
	}
	return snapshot, *serviceabilityVersion, nil
}

func classifyCheckoutPostgresError(err error) error {
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return ErrCheckoutUnavailable
	}
	return fmt.Errorf(
		"%w: sqlstate=%s table=%s constraint=%s",
		ErrCheckoutUnavailable,
		postgresError.Code,
		postgresError.TableName,
		postgresError.ConstraintName,
	)
}
