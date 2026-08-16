package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type PostgresCartRepository struct{}

func NewPostgresCartRepository() *PostgresCartRepository {
	return &PostgresCartRepository{}
}

func (repository *PostgresCartRepository) ReplaceStarted(
	ctx context.Context,
	tx db.Tx,
	command CartReplacePersistenceCommand,
) (CartSnapshot, error) {
	if repository == nil || tx == nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	lines, err := json.Marshal(command.Lines)
	if err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	var cartID string
	var version int64
	err = tx.QueryRow(ctx, `
		SELECT replaced_cart_id::text, replaced_version
		FROM public.v2_068_replace_customer_cart(
		  $1::uuid, $2::text, $3::uuid, $4::uuid, $5::uuid,
		  $6::bigint, $7::jsonb, $8::timestamptz
		)
	`,
		command.Authorization.TenantID,
		command.Authorization.ActorID,
		command.Authorization.StoreID,
		command.Authorization.OutletID,
		command.CartID,
		command.ExpectedVersion,
		lines,
		command.UpdatedAt,
	).Scan(&cartID, &version)
	if err != nil {
		return CartSnapshot{}, classifyCartPostgresError(err)
	}
	snapshot, err := repository.readByCartID(ctx, tx, command.Authorization, cartID)
	if err != nil {
		return CartSnapshot{}, err
	}
	if snapshot.Version != version {
		return CartSnapshot{}, ErrCartUnavailable
	}
	return snapshot, nil
}

func (repository *PostgresCartRepository) Read(
	ctx context.Context,
	tx db.Tx,
	authorization CartAuthorization,
) (CartSnapshot, error) {
	if repository == nil || tx == nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	var cartID string
	err := tx.QueryRow(ctx, `
		SELECT cart_id::text
		FROM public.customer_cart
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND customer_actor_id = $4::text
		  AND state = 'active'
	`, authorization.TenantID, authorization.StoreID, authorization.OutletID, authorization.ActorID).Scan(&cartID)
	if errors.Is(err, pgx.ErrNoRows) {
		return CartSnapshot{State: "empty", Lines: []CartLineSnapshot{}}, nil
	}
	if err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	return repository.readByCartID(ctx, tx, authorization, cartID)
}

func (repository *PostgresCartRepository) readByCartID(
	ctx context.Context,
	tx db.Tx,
	authorization CartAuthorization,
	cartID string,
) (CartSnapshot, error) {
	var snapshot CartSnapshot
	var linesJSON []byte
	err := tx.QueryRow(ctx, `
		SELECT
		  cart.cart_id::text,
		  cart.version,
		  cart.state,
		  COALESCE(
		    jsonb_agg(
		      jsonb_build_object(
		        'listing_id', line.listing_id,
		        'product_id', product.product_id,
		        'display_name', product.display_name,
		        'pack_size', product.pack_size,
		        'unit_of_measure', product.unit_of_measure,
		        'image_upload_id', product.image_upload_id,
		        'quantity', line.quantity,
		        'unit_price_paise', listing.selling_price_paise,
		        'line_total_paise', listing.selling_price_paise::bigint * line.quantity,
		        'available_to_sell', account.available_to_sell,
		        'listing_version', listing.version,
		        'stock_version', stock.version
		      )
		      ORDER BY line.listing_id
		    ) FILTER (WHERE line.listing_id IS NOT NULL),
		    '[]'::jsonb
		  ) AS lines,
		  COALESCE(sum(listing.selling_price_paise::bigint * line.quantity), 0)::bigint
		FROM public.customer_cart AS cart
		LEFT JOIN public.customer_cart_line AS line
		  ON line.tenant_id = cart.tenant_id
		  AND line.store_id = cart.store_id
		  AND line.outlet_id = cart.outlet_id
		  AND line.cart_id = cart.cart_id
		LEFT JOIN public.listing AS listing
		  ON listing.tenant_id = line.tenant_id
		  AND listing.store_id = line.store_id
		  AND listing.outlet_id = line.outlet_id
		  AND listing.listing_id = line.listing_id
		LEFT JOIN public.product AS product
		  ON product.tenant_id = listing.tenant_id
		  AND product.store_id = listing.store_id
		  AND product.outlet_id = listing.outlet_id
		  AND product.product_id = listing.product_id
		LEFT JOIN public.listing_stock_account AS account
		  ON account.tenant_id = listing.tenant_id
		  AND account.store_id = listing.store_id
		  AND account.outlet_id = listing.outlet_id
		  AND account.listing_id = listing.listing_id
		LEFT JOIN public.stock_snapshot AS stock
		  ON stock.tenant_id = listing.tenant_id
		  AND stock.store_id = listing.store_id
		  AND stock.outlet_id = listing.outlet_id
		  AND stock.listing_id = listing.listing_id
		WHERE cart.tenant_id = $1::uuid
		  AND cart.store_id = $2::uuid
		  AND cart.outlet_id = $3::uuid
		  AND cart.customer_actor_id = $4::text
		  AND cart.cart_id = $5::uuid
		GROUP BY cart.cart_id, cart.version, cart.state
	`,
		authorization.TenantID,
		authorization.StoreID,
		authorization.OutletID,
		authorization.ActorID,
		cartID,
	).Scan(&snapshot.CartID, &snapshot.Version, &snapshot.State, &linesJSON, &snapshot.SubtotalPaise)
	if err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	if err := json.Unmarshal(linesJSON, &snapshot.Lines); err != nil {
		return CartSnapshot{}, ErrCartUnavailable
	}
	return snapshot, nil
}

func classifyCartPostgresError(err error) error {
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return ErrCartUnavailable
	}
	switch postgresError.Message {
	case "cart.unauthorized":
		return ErrCartUnauthorized
	case "cart.version_conflict":
		return ErrCartVersionConflict
	case "cart.catalog_changed":
		return ErrCartCatalogChanged
	case "cart.stock_changed":
		return ErrCartStockChanged
	default:
		return fmt.Errorf(
			"%w: sqlstate=%s table=%s constraint=%s",
			ErrCartUnavailable,
			postgresError.Code,
			postgresError.TableName,
			postgresError.ConstraintName,
		)
	}
}
