//go:build integration

package orderroot

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	admissionIntegrationTenant = "90111111-1111-4111-8111-111111111111"
	admissionIntegrationStore  = "90222222-2222-4222-8222-222222222222"
	admissionIntegrationOutlet = "90333333-3333-4333-8333-333333333333"
	admissionIntegrationActor  = "90444444-4444-4444-8444-444444444444"
	admissionIntegrationCart   = "90555555-5555-4555-8555-555555555555"
	admissionIntegrationQuote  = "90666666-6666-4666-8666-666666666666"
	admissionIntegrationSlot   = "90777777-7777-4777-8777-777777777777"
	admissionIntegrationList   = "90888888-8888-4888-8888-888888888888"
	admissionIntegrationProd   = "90999999-9999-4999-8999-999999999999"
	admissionIntegrationCat    = "90aaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
)

func TestPostgresCODAdmissionCommitsOrderStockWindowAndReplayAtomically(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2068-order-admission",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cleanupErr := cleanup(context.Background()); cleanupErr != nil {
			t.Errorf("cleanup: %v", cleanupErr)
		}
	}()

	admittedAt := time.Now().UTC().Truncate(time.Microsecond)
	seedAdmissionIntegrationFixture(t, ctx, pool, admittedAt)

	service := NewAdmissionService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		NewPostgresAdmissionRepository(),
	)
	service.now = func() time.Time { return admittedAt }
	authorization := AdmissionAuthorization{
		TenantID:   admissionIntegrationTenant,
		ActorID:    admissionIntegrationActor,
		ActorType:  "customer",
		Capability: orderAdmissionCapability,
	}
	command := AdmissionCommand{
		QuoteID:        admissionIntegrationQuote,
		IdempotencyKey: "customer-order-admission-int-0001",
		RequestID:      "90bbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	}
	first, err := service.Admit(ctx, authorization, command)
	if err != nil {
		t.Fatalf(
			"first admission: %v; repository diagnostic: %v",
			err,
			diagnoseAdmissionRepository(ctx, pool, authorization, command, admittedAt),
		)
	}
	if first.Replayed || first.Status != "confirmed" ||
		first.SubtotalPaise != 20000 ||
		first.DeliveryFeePaise != 500 ||
		first.TotalPaise != 20500 ||
		first.CODDuePaise != 20500 {
		t.Fatalf("first result = %#v", first)
	}

	command.RequestID = "90cccccc-cccc-4ccc-8ccc-cccccccccccc"
	replay, err := service.Admit(ctx, authorization, command)
	if err != nil {
		t.Fatalf("exact replay: %v", err)
	}
	if !replay.Replayed || replay.OrderID != first.OrderID ||
		replay.OrderNumber != first.OrderNumber || replay.TotalPaise != first.TotalPaise {
		t.Fatalf("replay = %#v, first = %#v", replay, first)
	}

	mismatch := command
	mismatch.RequestID = "90dddddd-dddd-4ddd-8ddd-dddddddddddd"
	mismatch.QuoteID = "90eeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	if _, err := service.Admit(ctx, authorization, mismatch); !errors.Is(err, ErrAdmissionKeyReuse) {
		t.Fatalf("key reuse error = %v", err)
	}

	assertAdmissionIntegrationFacts(t, ctx, pool, first.OrderID)
}

func TestPostgresCheckoutPreviewListsCurrentWindowsAndCreatesImmutableQuote(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2068-checkout-preview",
		202608110025,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cleanupErr := cleanup(context.Background()); cleanupErr != nil {
			t.Errorf("cleanup: %v", cleanupErr)
		}
	}()
	pool := fixture.Runtime

	now := time.Now().UTC().Truncate(time.Microsecond)
	seedAdmissionIntegrationFixture(t, ctx, pool, now)
	service := NewCheckoutService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		NewPostgresCheckoutRepository(),
	)
	service.now = func() time.Time { return now }
	service.newUUID = func() (string, error) {
		return "90ababab-abab-4bab-8bab-abababababab", nil
	}
	authorization := CheckoutAuthorization{
		TenantID: admissionIntegrationTenant, ActorID: admissionIntegrationActor,
		ActorType: "customer", Capability: checkoutPreviewCapability,
		StoreID: admissionIntegrationStore, OutletID: admissionIntegrationOutlet,
	}

	windows, err := service.ListWindows(ctx, authorization, CheckoutWindowsQuery{
		AddressID: "90000000-0000-4000-8000-000000000006", AddressVersion: 1,
		RequestID: "90acacac-acac-4cac-8cac-acacacacacac",
	})
	if err != nil {
		t.Fatalf("list checkout windows: %v", err)
	}
	if len(windows.Windows) != 1 ||
		windows.Windows[0].SlotID != admissionIntegrationSlot ||
		windows.Windows[0].Version != 1 {
		t.Fatalf("windows = %#v", windows)
	}

	command := CheckoutPreviewCommand{
		AddressID: "90000000-0000-4000-8000-000000000006", AddressVersion: 1,
		WindowSlotID: admissionIntegrationSlot, WindowSlotVersion: 1,
		PaymentMethod: "cod", IdempotencyKey: "customer-checkout-preview-int-0001",
		RequestID: "90adadad-adad-4dad-8dad-adadadadadad",
	}
	first, err := service.Preview(ctx, authorization, command)
	if err != nil {
		t.Fatalf("preview checkout: %v", err)
	}
	if first.Replayed ||
		first.QuoteID != "90ababab-abab-4bab-8bab-abababababab" ||
		first.CartID != admissionIntegrationCart ||
		first.CartVersion != 1 ||
		first.SubtotalPaise != 20000 ||
		first.DeliveryFeePaise != 500 ||
		first.TotalPaise != 20500 ||
		first.PaymentMethod != "cod" ||
		!first.ExpiresAt.Equal(now.Add(checkoutQuoteTTL)) {
		t.Fatalf("first quote = %#v", first)
	}
	command.RequestID = "90aeaeae-aeae-4eae-8eae-aeaeaeaeaeae"
	replay, err := service.Preview(ctx, authorization, command)
	if err != nil {
		t.Fatalf("replay checkout: %v", err)
	}
	if !replay.Replayed || replay.QuoteID != first.QuoteID ||
		replay.TotalPaise != first.TotalPaise {
		t.Fatalf("replay = %#v first=%#v", replay, first)
	}

	var quoteCount int
	var addressLabel string
	var lineCount int
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  admissionIntegrationTenant,
		RequestID: "90afafaf-afaf-4faf-8faf-afafafafafaf",
		ActorID:   admissionIntegrationActor,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*), max(address_snapshot->>'label'),
			       max(jsonb_array_length(lines_snapshot))
			FROM public.checkout_quote
			WHERE tenant_id=$1::uuid AND quote_id=$2::uuid
		`, admissionIntegrationTenant, first.QuoteID).Scan(
			&quoteCount, &addressLabel, &lineCount,
		)
	})
	if err != nil {
		t.Fatalf("read persisted quote: %v", err)
	}
	if quoteCount != 1 || addressLabel != "Pilot address" || lineCount != 1 {
		t.Fatalf("persisted quote count/label/lines = %d/%q/%d", quoteCount, addressLabel, lineCount)
	}

	if _, err := service.ListWindows(ctx, authorization, CheckoutWindowsQuery{
		AddressID: "90000000-0000-4000-8000-000000000006", AddressVersion: 2,
		RequestID: "90b0b0b0-b0b0-40b0-80b0-b0b0b0b0b0b0",
	}); !errors.Is(err, ErrCheckoutAddressStale) {
		t.Fatalf("stale address error = %v", err)
	}
}

func TestPostgresCartReplacePersistsAuthoritativeCatalogSnapshotAndReplay(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2068-cart-replace",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cleanupErr := cleanup(context.Background()); cleanupErr != nil {
			t.Errorf("cleanup: %v", cleanupErr)
		}
	}()

	now := time.Now().UTC().Truncate(time.Microsecond)
	seedAdmissionIntegrationFixture(t, ctx, pool, now)
	service := NewCartService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		NewPostgresCartRepository(),
	)
	service.now = func() time.Time { return now }
	authorization := CartAuthorization{
		TenantID: admissionIntegrationTenant, ActorID: admissionIntegrationActor,
		ActorType: "customer", Capability: cartReplaceCapability,
		StoreID: admissionIntegrationStore, OutletID: admissionIntegrationOutlet,
	}
	command := CartReplaceCommand{
		ExpectedVersion: 1,
		Lines:           []CartLineRequest{{ListingID: admissionIntegrationList, Quantity: 3}},
		IdempotencyKey:  "customer-cart-replace-int-0001",
		RequestID:       "91bbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	}
	first, err := service.Replace(ctx, authorization, command)
	if err != nil {
		t.Fatalf("replace cart: %v", err)
	}
	if first.Replayed || first.CartID != admissionIntegrationCart ||
		first.Version != 2 || first.SubtotalPaise != 30000 ||
		len(first.Lines) != 1 || first.Lines[0].Quantity != 3 ||
		first.Lines[0].ImageUploadID == "" {
		t.Fatalf("first cart = %#v", first)
	}
	command.RequestID = "91cccccc-cccc-4ccc-8ccc-cccccccccccc"
	replay, err := service.Replace(ctx, authorization, command)
	if err != nil {
		t.Fatalf("replay cart: %v", err)
	}
	if !replay.Replayed || replay.CartID != first.CartID || replay.Version != first.Version {
		t.Fatalf("replay = %#v first=%#v", replay, first)
	}

	var quantity int32
	var version int64
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  admissionIntegrationTenant,
		RequestID: "91dddddd-dddd-4ddd-8ddd-dddddddddddd",
		ActorID:   admissionIntegrationActor,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT line.quantity, cart.version
			FROM public.customer_cart AS cart
			JOIN public.customer_cart_line AS line
			  ON line.tenant_id=cart.tenant_id AND line.store_id=cart.store_id
			  AND line.outlet_id=cart.outlet_id AND line.cart_id=cart.cart_id
			WHERE cart.tenant_id=$1::uuid AND cart.cart_id=$2::uuid
		`, admissionIntegrationTenant, admissionIntegrationCart).Scan(&quantity, &version)
	})
	if err != nil {
		t.Fatalf("read persisted cart: %v", err)
	}
	if quantity != 3 || version != 2 {
		t.Fatalf("persisted quantity/version = %d/%d", quantity, version)
	}
}

func diagnoseAdmissionRepository(
	ctx context.Context,
	pool *pgxpool.Pool,
	authorization AdmissionAuthorization,
	command AdmissionCommand,
	admittedAt time.Time,
) error {
	var repositoryErr error
	rollbackMarker := errors.New("diagnostic rollback")
	transactionErr := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  authorization.TenantID,
		RequestID: command.RequestID,
		ActorID:   authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, repositoryErr = NewPostgresAdmissionRepository().AdmitStarted(
			ctx,
			tx,
			AdmissionPersistenceCommand{
				Authorization: authorization,
				QuoteID:       command.QuoteID,
				RequestHash:   "sha256:" + strings.Repeat("c", 64),
				RequestID:     command.RequestID,
				AdmittedAt:    admittedAt,
			},
		)
		if repositoryErr != nil {
			return repositoryErr
		}
		return rollbackMarker
	})
	if repositoryErr != nil {
		return repositoryErr
	}
	if errors.Is(transactionErr, rollbackMarker) {
		return errors.New("repository succeeded; failure is audit or idempotency completion")
	}
	return transactionErr
}

func seedAdmissionIntegrationFixture(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	now time.Time,
) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  admissionIntegrationTenant,
		RequestID: "90ffffff-ffff-4fff-8fff-ffffffffffff",
		ActorID:   admissionIntegrationActor,
	}, func(ctx context.Context, tx db.Tx) error {
		statements := []struct {
			sql  string
			args []any
		}{
			{
				sql: `INSERT INTO public.store (tenant_id,store_id,name,status)
					VALUES ($1::uuid,$2::uuid,'Admission Pilot','active')`,
				args: []any{admissionIntegrationTenant, admissionIntegrationStore},
			},
			{
				sql: `INSERT INTO public.outlet (tenant_id,store_id,outlet_id,name,status)
					VALUES ($1::uuid,$2::uuid,$3::uuid,'Admission Outlet','active')`,
				args: []any{admissionIntegrationTenant, admissionIntegrationStore, admissionIntegrationOutlet},
			},
			{
				sql: `INSERT INTO public.category (
						tenant_id,store_id,outlet_id,category_id,display_name,status
					) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,'Staples','active')`,
				args: []any{admissionIntegrationTenant, admissionIntegrationStore, admissionIntegrationOutlet, admissionIntegrationCat},
			},
			{
				sql: `INSERT INTO public.product (
						tenant_id,store_id,outlet_id,product_id,display_name,
						pack_size,unit_of_measure,image_upload_id,status,catalog_kind
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,'Pilot Rice',
						'1 kg','pack',$5::uuid,'published','packaged'
					)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationProd,
					"90000000-0000-4000-8000-000000000001",
				},
			},
			{
				sql: `INSERT INTO public.listing (
						tenant_id,store_id,outlet_id,listing_id,product_id,category_id,
						mrp_paise,selling_price_paise,is_orderable,status,
						source_import_run_id,version,primary_image_state
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,
						12000,10000,true,'published',$7::uuid,1,'ready'
					)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationList,
					admissionIntegrationProd, admissionIntegrationCat,
					"90000000-0000-4000-8000-000000000002",
				},
			},
			{
				sql: `INSERT INTO public.stock_snapshot (
						tenant_id,store_id,outlet_id,stock_snapshot_id,listing_id,
						quantity_available,stock_state,source_import_run_id,freshness_at,version
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
						'5.000','in_stock',$6::uuid,$7,1
					)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet,
					"90000000-0000-4000-8000-000000000003",
					admissionIntegrationList,
					"90000000-0000-4000-8000-000000000002",
					now,
				},
			},
			{
				sql: `UPDATE public.listing_stock_account
					SET imported_on_hand=5, available_to_sell=5,
					    source_observed_at=$5,
					    source_provenance_kind='operator_attested',
					    source_provenance_hash='sha256:' || repeat('a',64),
					    source_fact_id='admission-integration-stock',
					    source_version=1
					WHERE tenant_id=$1::uuid AND store_id=$2::uuid
					  AND outlet_id=$3::uuid AND listing_id=$4::uuid`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationList, now,
				},
			},
			{
				sql: `INSERT INTO public.commerce_configuration_revision (
						tenant_id,store_id,outlet_id,version,
						minimum_order_subtotal_paise,delivery_fee_paise,
						free_delivery_subtotal_threshold_paise,created_by_actor_id
					) VALUES ($1::uuid,$2::uuid,$3::uuid,1,10000,500,30000,$4)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationActor,
				},
			},
			{
				sql: `INSERT INTO public.outlet_delivery_policy (
						tenant_id,store_id,outlet_id,version,
						center_latitude_e7,center_longitude_e7,
						delivery_radius_meters,state,configured_by_actor_id,configured_at
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,1,
						129716000,775946000,5000,'active',$4,$5
					)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationActor, now,
				},
			},
			{
				sql: `INSERT INTO public.customer_address (
						tenant_id,address_id,customer_actor_id,version,label,
						address_line_1,city,state_name,postal_code,
						latitude_e7,longitude_e7,selected,confirmed_at
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,1,'Pilot address',
						'1 Pilot Road','Bengaluru','Karnataka','560001',
						129716000,775946000,true,$4
					)`,
				args: []any{
					admissionIntegrationTenant,
					"90000000-0000-4000-8000-000000000006",
					admissionIntegrationActor, now,
				},
			},
			{
				sql: `INSERT INTO public.customer_serviceability_decision (
						tenant_id,decision_id,customer_actor_id,address_id,
						address_version,store_id,outlet_id,serviceability_version,
						serviceable,reason,distance_meters,decided_at
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,1,$5::uuid,$6::uuid,
						1,true,'within_radius',1200,$7
					)`,
				args: []any{
					admissionIntegrationTenant,
					"90000000-0000-4000-8000-000000000007",
					admissionIntegrationActor,
					"90000000-0000-4000-8000-000000000006",
					admissionIntegrationStore, admissionIntegrationOutlet, now,
				},
			},
			{
				sql: `INSERT INTO public.fulfilment_window_template (
						template_id,tenant_id,store_id,outlet_id,version,mode,
						local_start_minute,capacity,preparation_lead_minutes,
						effective_from,state,audit_reference
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,1,'delivery',
						600,5,60,($5 AT TIME ZONE 'Asia/Kolkata')::date,'enabled',$6::uuid
					)`,
				args: []any{
					"90000000-0000-4000-8000-000000000004",
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, now,
					"90000000-0000-4000-8000-000000000005",
				},
			},
			{
				sql: `INSERT INTO public.fulfilment_window_slot (
						slot_id,tenant_id,store_id,outlet_id,template_id,
						template_version,local_service_date,starts_at,ends_at,
						mode,capacity,booked_count,cutoff_at,picking_release_at,
						state,version
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,1,
						($6 AT TIME ZONE 'Asia/Kolkata')::date,
						$6 + interval '2 hours',$6 + interval '4 hours',
						'delivery',5,0,$6 + interval '1 hour',
						$6 + interval '1 hour','open',1
					)`,
				args: []any{
					admissionIntegrationSlot, admissionIntegrationTenant,
					admissionIntegrationStore, admissionIntegrationOutlet,
					"90000000-0000-4000-8000-000000000004", now,
				},
			},
			{
				sql: `INSERT INTO public.customer_cart (
						tenant_id,store_id,outlet_id,cart_id,customer_actor_id,state,version
					) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,'active',1)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationCart,
					admissionIntegrationActor,
				},
			},
			{
				sql: `INSERT INTO public.customer_cart_line (
						tenant_id,store_id,outlet_id,cart_id,listing_id,quantity
					) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,2)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationCart,
					admissionIntegrationList,
				},
			},
			{
				sql: `INSERT INTO public.checkout_quote (
						tenant_id,store_id,outlet_id,quote_id,customer_actor_id,
						cart_id,cart_version,address_id,address_version,address_snapshot,
						serviceability_version,window_slot_id,window_snapshot,
						commercial_configuration_version,lines_snapshot,
						subtotal_paise,delivery_fee_paise,total_paise,payment_method,
						canonical_payload_hash,expires_at,created_at
					) VALUES (
						$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6::uuid,1,
						$7::uuid,1,
						jsonb_build_object('label','Pilot address','latitude',12.9716,'longitude',77.5946),
						1,$8::uuid,
						jsonb_build_object(
							'slot_id',$8::uuid,'starts_at',$9::timestamptz + interval '2 hours',
							'ends_at',$9::timestamptz + interval '4 hours','mode','delivery','version',1
						),
						1,
						jsonb_build_array(jsonb_build_object(
							'listing_id',$10::uuid,'product_id',$11::uuid,
							'approved_name','Pilot Rice','pack_size','1 kg',
							'unit_of_measure','pack','listing_version',1,
							'stock_version',1,'unit_price_paise',10000,
							'quantity',2,'line_total_paise',20000
						)),
						20000,500,20500,'cod',
						'sha256:' || repeat('b',64),
						$9::timestamptz + interval '15 minutes',$9::timestamptz
					)`,
				args: []any{
					admissionIntegrationTenant, admissionIntegrationStore,
					admissionIntegrationOutlet, admissionIntegrationQuote,
					admissionIntegrationActor, admissionIntegrationCart,
					"90000000-0000-4000-8000-000000000006",
					admissionIntegrationSlot, now, admissionIntegrationList,
					admissionIntegrationProd,
				},
			},
		}
		for _, statement := range statements {
			if _, err := tx.Exec(ctx, statement.sql, statement.args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertAdmissionIntegrationFacts(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	orderID string,
) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  admissionIntegrationTenant,
		RequestID: "90000000-0000-4000-8000-000000000007",
		ActorID:   admissionIntegrationActor,
	}, func(ctx context.Context, tx db.Tx) error {
		var orderCount, lineCount, commitmentCount, eventCount, bookingCount int
		var accountAvailable, accountCommitments, slotBooked int64
		var snapshotAvailable string
		var cartState string
		if err := tx.QueryRow(ctx, `
			SELECT
			  (SELECT count(*) FROM public.commerce_order WHERE tenant_id=$1::uuid AND order_id=$2::uuid),
			  (SELECT count(*) FROM public.commerce_order_line WHERE tenant_id=$1::uuid AND order_id=$2::uuid),
			  (SELECT count(*) FROM public.stock_commitment WHERE tenant_id=$1::uuid AND order_id=$2::uuid),
			  (SELECT count(*) FROM public.order_status_event WHERE tenant_id=$1::uuid AND order_id=$2::uuid),
			  (SELECT count(*) FROM public.fulfilment_window_booking WHERE tenant_id=$1::uuid AND order_id=$2::uuid),
			  (SELECT available_to_sell FROM public.listing_stock_account WHERE tenant_id=$1::uuid AND listing_id=$3::uuid),
			  (SELECT active_unfulfilled_commitments FROM public.listing_stock_account WHERE tenant_id=$1::uuid AND listing_id=$3::uuid),
			  (SELECT quantity_available FROM public.stock_snapshot WHERE tenant_id=$1::uuid AND listing_id=$3::uuid),
			  (SELECT booked_count FROM public.fulfilment_window_slot WHERE tenant_id=$1::uuid AND slot_id=$4::uuid),
			  (SELECT state FROM public.customer_cart WHERE tenant_id=$1::uuid AND cart_id=$5::uuid)
		`, admissionIntegrationTenant, orderID, admissionIntegrationList, admissionIntegrationSlot, admissionIntegrationCart).Scan(
			&orderCount, &lineCount, &commitmentCount, &eventCount, &bookingCount,
			&accountAvailable, &accountCommitments, &snapshotAvailable, &slotBooked, &cartState,
		); err != nil {
			return err
		}
		if orderCount != 1 || lineCount != 1 || commitmentCount != 1 ||
			eventCount != 1 || bookingCount != 1 ||
			accountAvailable != 3 || accountCommitments != 2 ||
			snapshotAvailable != "3.000" || slotBooked != 1 || cartState != "ordered" {
			t.Fatalf(
				"facts order/line/commitment/event/booking=%d/%d/%d/%d/%d stock=%d/%d/%s slot=%d cart=%s",
				orderCount, lineCount, commitmentCount, eventCount, bookingCount,
				accountAvailable, accountCommitments, snapshotAvailable, slotBooked, cartState,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
