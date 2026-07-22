//go:build integration

package orderroot

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/orderlifecycle"
)

const (
	orderRootPreviousMigration = int64(202607190050)
	orderRootMigrationVersion  = int64(202607200068)
	preseedTenant              = "68000000-0000-4000-8000-000000000001"
	preseedStore               = "68000000-0000-4000-8000-000000000002"
	preseedOutlet              = "68000000-0000-4000-8000-000000000003"
	preseedCategory            = "68000000-0000-4000-8000-000000000004"
)

var (
	orderRootSetupOnce sync.Once
	orderRootSetupErr  error
	preseedListings    = []string{
		"68000000-0000-4000-8000-000000000011",
		"68000000-0000-4000-8000-000000000012",
		"68000000-0000-4000-8000-000000000013",
	}
)

func TestSchemaIntegrationMigrationApplies(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	pool.Close()
}

func TestSchemaIntegrationDownRefusesDestructiveRollback(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	pool.Close()
	migratorDSN := os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL")
	if migratorDSN == "" {
		migratorDSN = os.Getenv("ZAPNA_TEST_DATABASE_URL")
	}
	db, err := sql.Open("pgx", migratorDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = goose.DownTo(db, filepath.Join("..", "..", "migrations"), orderRootPreviousMigration)
	const refusal = "V2-068 order-root schema is expand-only; use a reviewed forward repair"
	if err == nil || !strings.Contains(err.Error(), refusal) {
		t.Fatalf("Goose Down error=%v, want %q", err, refusal)
	}
	version, err := goose.GetDBVersion(db)
	if err != nil {
		t.Fatalf("read migration version after refused Down: %v", err)
	}
	if version != orderRootMigrationVersion {
		t.Fatalf("migration version after refused Down=%d, want %d", version, orderRootMigrationVersion)
	}
	var schemaIntact bool
	if err := db.QueryRow("SELECT to_regclass('public.order_root') IS NOT NULL").Scan(&schemaIntact); err != nil {
		t.Fatalf("inspect schema after refused Down: %v", err)
	}
	if !schemaIntact {
		t.Fatal("order_root disappeared after refused Down")
	}
}

func TestSchemaIntegrationBackfillProjectionAndScope(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()
	rollbackCheck := errors.New("rollback stock projection check")

	err := withOrderRootTenant(ctx, pool, preseedTenant, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT a.listing_id::text, a.imported_on_hand, a.available_to_sell,
			       a.source_observed_at, a.source_provenance, p.quantity_available
			FROM listing_stock_account AS a
			JOIN orderroot_catalog_stock_projection AS p USING (tenant_id,store_id,outlet_id,listing_id)
			WHERE a.store_id=$1 AND a.outlet_id=$2
			ORDER BY a.listing_id
		`, preseedStore, preseedOutlet)
		if err != nil {
			return err
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			var listingID, quantity string
			var imported, available int64
			var observed *time.Time
			var provenance *string
			if err := rows.Scan(&listingID, &imported, &available, &observed, &provenance, &quantity); err != nil {
				return err
			}
			if listingID != preseedListings[count] || imported != 0 || available != 0 ||
				observed != nil || provenance != nil || quantity != "0.000" {
				return fmt.Errorf("unsafe backfill row listing=%s imported=%d available=%d observed=%v provenance=%v quantity=%s", listingID, imported, available, observed, provenance, quantity)
			}
			count++
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if count != len(preseedListings) {
			return fmt.Errorf("backfilled accounts=%d, want %d", count, len(preseedListings))
		}
		if _, err := tx.Exec(ctx, `
			UPDATE listing_stock_account
			SET available_to_sell=7, source_observed_at=now(), source_provenance='v2-025:attested',
			    source_version=2, version=2
			WHERE store_id=$1 AND outlet_id=$2 AND listing_id=$3
		`, preseedStore, preseedOutlet, preseedListings[0]); err != nil {
			return err
		}
		var quantity string
		if err := tx.QueryRow(ctx, `
			SELECT quantity_available FROM orderroot_catalog_stock_projection
			WHERE store_id=$1 AND outlet_id=$2 AND listing_id=$3
		`, preseedStore, preseedOutlet, preseedListings[0]).Scan(&quantity); err != nil {
			return err
		}
		if quantity != "7.000" {
			return fmt.Errorf("attested ATS projection=%s, want 7.000", quantity)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE listing_stock_account
			SET online_suppressed_at=now(), online_suppression_reason='picker_unavailable',
			    online_suppression_source_producer='v2-016', online_suppression_source_fact_id='fact:suppress'
			WHERE store_id=$1 AND outlet_id=$2 AND listing_id=$3
		`, preseedStore, preseedOutlet, preseedListings[0]); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT quantity_available FROM orderroot_catalog_stock_projection
			WHERE store_id=$1 AND outlet_id=$2 AND listing_id=$3
		`, preseedStore, preseedOutlet, preseedListings[0]).Scan(&quantity); err != nil {
			return err
		}
		if quantity != "0.000" {
			return fmt.Errorf("suppressed ATS projection=%s, want 0.000", quantity)
		}
		return rollbackCheck
	})
	if !errors.Is(err, rollbackCheck) {
		t.Fatalf("verify stock backfill/projection: %v", err)
	}

	var noContext int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM orderroot_catalog_stock_projection WHERE tenant_id=$1", preseedTenant).Scan(&noContext); err != nil {
		t.Fatalf("projection without tenant context: %v", err)
	}
	if noContext != 0 {
		t.Fatalf("projection without tenant context returned %d rows", noContext)
	}
}

func TestSchemaIntegrationConstraintsAndRoundTrip(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()
	fixture := seedOrderRootFixture(t, ctx)

	t.Run("money quantity and uniqueness", func(t *testing.T) {
		moneyCartID, moneyCustomerID := uuid.NewString(), uuid.NewString()
		emptyHash := sha256.Sum256(nil)
		if err := execOrderRootTenant(ctx, pool, fixture.tenantID, `
			INSERT INTO customer_cart (tenant_id,store_id,outlet_id,cart_id,customer_id,reconciled_facts_sha256)
			VALUES ($1,$2,$3,$4,$5,$6)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, moneyCartID, moneyCustomerID, emptyHash[:]); err != nil {
			t.Fatalf("seed money constraint cart: %v", err)
		}
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "commerce_configuration_revision_threshold_valid", `
			INSERT INTO commerce_configuration_revision
			(tenant_id,store_id,outlet_id,version,minimum_order_subtotal_paise,delivery_fee_paise,free_delivery_subtotal_threshold_paise,effective_at,created_by_actor_id)
			VALUES ($1,$2,$3,2,50000,1000,49999,now(),'actor:test')
		`, fixture.tenantID, fixture.storeID, fixture.outletID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "customer_cart_reconciled_digest_exact", `
			INSERT INTO customer_cart (tenant_id,store_id,outlet_id,cart_id,customer_id,reconciled_facts_sha256)
			VALUES ($1,$2,$3,$4,$5,$6)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, uuid.NewString(), uuid.NewString(), []byte{1})
		duplicateCartDigest := sha256.Sum256(nil)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "customer_cart_one_active_idx", `
			INSERT INTO customer_cart (tenant_id,store_id,outlet_id,cart_id,customer_id,reconciled_facts_sha256)
			VALUES ($1,$2,$3,$4,$5,$6)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, uuid.NewString(), fixture.customerID, duplicateCartDigest[:])
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "customer_cart_line_quantity_positive", `
			INSERT INTO customer_cart_line (tenant_id,store_id,outlet_id,cart_id,listing_id,quantity_whole_packs)
			VALUES ($1,$2,$3,$4,$5,0)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.cartID, fixture.otherListingID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_refund_amounts_ordered", `
			UPDATE order_root SET version=version+1, allocated_refund_paise=1 WHERE tenant_id=$1 AND order_id=$2
		`, fixture.tenantID, fixture.orderID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "checkout_quote_money_nonnegative", `
			INSERT INTO checkout_quote
			(tenant_id,store_id,outlet_id,quote_id,cart_id,customer_id,cart_version,customer_context_version,commercial_revision,fulfilment_mode,slot_id,slot_version,subtotal_paise,minimum_subtotal_paise,minimum_met,delivery_fee_paise,free_delivery_threshold_paise,total_paise,expires_at)
			VALUES ($1,$2,$3,$4,$5,$6,1,1,1,'delivery',$7,1,1,1,true,0,1,-1,now()+interval '1 hour')
		`, fixture.tenantID, fixture.storeID, fixture.outletID, uuid.NewString(), moneyCartID, moneyCustomerID, uuid.NewString())
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "checkout_quote_line_money_valid", `
			INSERT INTO checkout_quote_line
			(tenant_id,store_id,outlet_id,quote_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,mrp_paise,line_subtotal_paise,catalog_version,stock_version)
			VALUES ($1,$2,$3,$4,$5,'Dal','1 kg',1,100,99,100,1,1)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.quoteID, fixture.otherListingID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_line_quantity_positive", `
			INSERT INTO order_line
			(tenant_id,store_id,outlet_id,order_id,line_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,line_subtotal_paise,line_state)
			VALUES ($1,$2,$3,$4,$5,$6,'Dal','1 kg',0,7000,0,'pending')
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.orderID, uuid.NewString(), fixture.otherListingID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "listing_stock_account_counts_nonnegative", `
			UPDATE listing_stock_account SET available_to_sell=-1 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND listing_id=$4
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.listingID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "stock_consumption_ledger_quantity_positive", `
			INSERT INTO stock_consumption_ledger
			(tenant_id,store_id,outlet_id,ledger_id,order_id,listing_id,source_producer,source_fact_id,effect_kind,quantity_whole_packs,occurred_at)
			VALUES ($1,$2,$3,$4,$5,$6,'v2-003','quantity:zero','consume',0,now())
		`, fixture.tenantID, fixture.storeID, fixture.outletID, uuid.NewString(), fixture.orderID, fixture.listingID)
	})

	t.Run("immutable and guarded rows", func(t *testing.T) {
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "checkout_quote_immutable", `
			UPDATE checkout_quote SET total_paise=total_paise+1 WHERE tenant_id=$1 AND quote_id=$2
		`, fixture.tenantID, fixture.quoteID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "orderroot_immutable_row", `
			UPDATE checkout_quote_line SET display_name='changed' WHERE tenant_id=$1 AND quote_id=$2
		`, fixture.tenantID, fixture.quoteID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_frozen_immutable", `
			UPDATE order_root SET version=version+1,total_paise=total_paise+1 WHERE tenant_id=$1 AND order_id=$2
		`, fixture.tenantID, fixture.orderID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_line_frozen_immutable", `
			UPDATE order_line SET revision=revision+1,display_name='changed' WHERE tenant_id=$1 AND order_id=$2
		`, fixture.tenantID, fixture.orderID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "stock_commitment_guarded_update", `
			UPDATE stock_commitment SET state='active' WHERE tenant_id=$1 AND commitment_group_id=$2
		`, fixture.tenantID, fixture.commitmentGroupID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "customer_cart_guarded_update", `
			UPDATE customer_cart SET version=version+1,customer_id=$3 WHERE tenant_id=$1 AND cart_id=$2
		`, fixture.tenantID, fixture.cartID, uuid.NewString())
		for _, table := range []string{
			"commerce_configuration_revision", "checkout_quote_line", "order_root", "order_line",
			"order_applied_fact", "order_timeline_event", "stock_consumption_ledger",
			"stock_overcommitment_exception", "stock_commitment_group", "stock_commitment",
		} {
			expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "orderroot_immutable_row",
				"DELETE FROM "+table+" WHERE tenant_id=$1", fixture.tenantID)
		}
	})

	t.Run("state and terminal pairs", func(t *testing.T) {
		for _, test := range []struct {
			constraint string
			query      string
			args       []any
		}{
			{"order_root_legal_state_check", "UPDATE order_root SET version=version+1,legal_state='unknown' WHERE tenant_id=$1 AND order_id=$2", []any{fixture.tenantID, fixture.orderID}},
			{"order_root_payment_state_check", "UPDATE order_root SET version=version+1,payment_state='unknown' WHERE tenant_id=$1 AND order_id=$2", []any{fixture.tenantID, fixture.orderID}},
			{"order_root_refund_state_check", "UPDATE order_root SET version=version+1,refund_state='unknown' WHERE tenant_id=$1 AND order_id=$2", []any{fixture.tenantID, fixture.orderID}},
			{"order_line_state_check", "UPDATE order_line SET revision=revision+1,line_state='unknown' WHERE tenant_id=$1 AND order_id=$2", []any{fixture.tenantID, fixture.orderID}},
			{"listing_stock_account_source_complete", "UPDATE listing_stock_account SET source_observed_at=now(),source_provenance=NULL,source_version=NULL WHERE tenant_id=$1 AND listing_id=$2", []any{fixture.tenantID, fixture.listingID}},
			{"listing_stock_account_suppression_complete", "UPDATE listing_stock_account SET online_suppressed_at=now(),online_suppression_reason='other' WHERE tenant_id=$1 AND listing_id=$2", []any{fixture.tenantID, fixture.listingID}},
			{"stock_commitment_group_release_pair", "UPDATE stock_commitment_group SET state='released' WHERE tenant_id=$1 AND commitment_group_id=$2", []any{fixture.tenantID, fixture.commitmentGroupID}},
			{"stock_commitment_terminal_fact_check", "UPDATE stock_commitment SET state='released' WHERE tenant_id=$1 AND commitment_group_id=$2", []any{fixture.tenantID, fixture.commitmentGroupID}},
			{"order_root_outbox_state_fields", "UPDATE order_root_outbox_event SET state='claimed',claim_owner=NULL,claim_expires_at=NULL WHERE tenant_id=$1 AND event_id=$2", []any{fixture.tenantID, fixture.outboxID}},
		} {
			expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, test.constraint, test.query, test.args...)
		}
	})

	t.Run("cross scope foreign keys", func(t *testing.T) {
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "customer_cart_line_listing_fkey", `
			INSERT INTO customer_cart_line (tenant_id,store_id,outlet_id,cart_id,listing_id,quantity_whole_packs)
			VALUES ($1,$2,$3,$4,$5,1)
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.cartID, fixture.otherOutletListingID)
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "stock_commitment_order_line_fkey", `
			INSERT INTO stock_commitment
			(tenant_id,store_id,outlet_id,commitment_group_id,order_id,listing_id,quantity_whole_packs,state)
			VALUES ($1,$2,$3,$4,$5,$6,1,'active')
		`, fixture.tenantID, fixture.storeID, fixture.outletID, fixture.commitmentGroupID, fixture.orderID, fixture.otherListingID)
		for _, test := range []struct {
			constraint string
			query      string
			parentID   string
			listingID  string
		}{
			{"checkout_quote_line_listing_fkey", `INSERT INTO checkout_quote_line (tenant_id,store_id,outlet_id,quote_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,line_subtotal_paise,catalog_version,stock_version) VALUES ($1,$2,$3,$4,$5,$6,'1',1,1,1,1,1)`, fixture.quoteID, uuid.NewString()},
			{"checkout_quote_line_listing_fkey", `INSERT INTO checkout_quote_line (tenant_id,store_id,outlet_id,quote_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,line_subtotal_paise,catalog_version,stock_version) VALUES ($1,$2,$3,$4,$5,$6,'1',1,1,1,1,1)`, fixture.quoteID, fixture.otherOutletListingID},
			{"order_line_listing_fkey", `INSERT INTO order_line (tenant_id,store_id,outlet_id,order_id,line_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,line_subtotal_paise,line_state) VALUES ($1,$2,$3,$4,$6,$5,'x','1',1,1,1,'pending')`, fixture.orderID, uuid.NewString()},
			{"order_line_listing_fkey", `INSERT INTO order_line (tenant_id,store_id,outlet_id,order_id,line_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,line_subtotal_paise,line_state) VALUES ($1,$2,$3,$4,$6,$5,'x','1',1,1,1,'pending')`, fixture.orderID, fixture.otherOutletListingID},
		} {
			expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, test.constraint, test.query,
				fixture.tenantID, fixture.storeID, fixture.outletID, test.parentID, test.listingID, uuid.NewString())
		}
	})

	t.Run("outbox integrity", func(t *testing.T) {
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_outbox_fact_type_check", `
			INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload)
			VALUES ($1,$2,$3,2,'orderroot.refund.request.v1',$4)
		`, fixture.tenantID, uuid.NewString(), fixture.orderID, []byte(`{"safe":true}`))
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_outbox_payload_object_check", `
			INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload)
			VALUES ($1,$2,$3,2,'orderroot.completion.emit.v1',$4)
		`, fixture.tenantID, uuid.NewString(), fixture.orderID, []byte(`[]`))
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_outbox_payload_nonempty", `
			INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload)
			VALUES ($1,$2,$3,3,'orderroot.completion.emit.v1',$4)
		`, fixture.tenantID, uuid.NewString(), fixture.orderID, []byte{})
		for _, payload := range [][]byte{{0xff}, []byte(`{`)} {
			err := execOrderRootTenant(ctx, pool, fixture.tenantID, `
				INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload)
				VALUES ($1,$2,$3,4,'orderroot.completion.emit.v1',$4)
			`, fixture.tenantID, uuid.NewString(), fixture.orderID, payload)
			if err == nil {
				t.Fatalf("invalid outbox payload %x was accepted", payload)
			}
		}
		err := execOrderRootTenant(ctx, pool, fixture.tenantID, `
			INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload,payload_sha256)
			VALUES ($1,$2,$3,7,'orderroot.completion.emit.v1',$4,'forced')
		`, fixture.tenantID, uuid.NewString(), fixture.orderID, []byte(`{"safe":true}`))
		if err == nil {
			t.Fatal("explicit generated outbox hash was accepted")
		}
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_outbox_guarded_update", `
			UPDATE order_root_outbox_event SET payload=$3 WHERE tenant_id=$1 AND event_id=$2
		`, fixture.tenantID, fixture.outboxID, []byte(`{"tampered":true}`))
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_outbox_guarded_update", `
			UPDATE order_root_outbox_event SET aggregate_id=$3 WHERE tenant_id=$1 AND event_id=$2
		`, fixture.tenantID, fixture.outboxID, uuid.NewString())
		publishedID := uuid.NewString()
		if err := withOrderRootTenant(ctx, pool, fixture.tenantID, func(ctx context.Context, tx coredb.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload) VALUES ($1,$2,$3,8,'orderroot.completion.emit.v1',$4)`, fixture.tenantID, publishedID, fixture.orderID, []byte(`{"safe":true}`)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE order_root_outbox_event SET state='claimed',claim_owner='worker',claim_expires_at=now()+interval '1 minute' WHERE tenant_id=$1 AND event_id=$2`, fixture.tenantID, publishedID); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE order_root_outbox_event SET state='published',claim_owner=NULL,claim_expires_at=NULL,published_at=now() WHERE tenant_id=$1 AND event_id=$2`, fixture.tenantID, publishedID)
			return err
		}); err != nil {
			t.Fatalf("publish outbox event: %v", err)
		}
		expectOrderRootConstraint(t, ctx, pool, fixture.tenantID, "order_root_outbox_guarded_update", `
			UPDATE order_root_outbox_event SET state='queued',published_at=NULL WHERE tenant_id=$1 AND event_id=$2
		`, fixture.tenantID, publishedID)
		var payload []byte
		var digest string
		if err := withOrderRootTenant(ctx, pool, fixture.tenantID, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT payload,payload_sha256 FROM order_root_outbox_event
				WHERE tenant_id=$1 AND event_id=$2
			`, fixture.tenantID, fixture.outboxID).Scan(&payload, &digest)
		}); err != nil {
			t.Fatalf("read outbox bytes/hash: %v", err)
		}
		want := sha256.Sum256(payload)
		if digest != fmt.Sprintf("%x", want) {
			t.Fatalf("payload digest=%s, want %x", digest, want)
		}
	})

	t.Run("order facts round trip", func(t *testing.T) {
		got := loadOrderFacts(t, ctx, pool, fixture)
		if !reflect.DeepEqual(got, fixture.wantFacts) {
			t.Fatalf("OrderFacts round trip mismatch\n got: %#v\nwant: %#v", got, fixture.wantFacts)
		}
		if err := got.Validate(); err != nil {
			t.Fatalf("round-tripped OrderFacts invalid: %v", err)
		}
	})

	t.Run("bounded query indexes", func(t *testing.T) {
		queries := map[string]string{
			"order_root_customer_created_idx":   `SELECT order_id FROM order_root WHERE tenant_id='` + fixture.tenantID + `' AND customer_id='` + fixture.customerID + `' ORDER BY created_at DESC,order_id DESC LIMIT 10`,
			"order_root_due_payment_expiry_idx": `SELECT order_id FROM order_root WHERE tenant_id='` + fixture.tenantID + `' AND legal_state='awaiting_payment' AND payment_expires_at IS NOT NULL ORDER BY payment_expires_at,order_id LIMIT 10`,
			"order_root_outbox_due_queued_idx":  `SELECT event_id FROM order_root_outbox_event WHERE tenant_id='` + fixture.tenantID + `' AND state='queued' ORDER BY next_attempt_at,created_at,event_id LIMIT 10`,
			"order_root_outbox_due_claimed_idx": `SELECT event_id FROM order_root_outbox_event WHERE tenant_id='` + fixture.tenantID + `' AND state='claimed' ORDER BY claim_expires_at,created_at,event_id LIMIT 10`,
		}
		for index, query := range queries {
			plan := explainOrderRootQuery(t, ctx, pool, fixture.tenantID, query)
			if !strings.Contains(plan, index) {
				t.Errorf("plan missing %s: %s", index, plan)
			}
		}
	})
}

func TestSchemaIntegrationCartQuoteAndSourceIdentityGuards(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()

	cartFixture := seedOrderRootFixture(t, ctx)
	expectOrderRootConstraint(t, ctx, pool, cartFixture.tenantID, "checkout_quote_one_current_per_cart_idx", `
		INSERT INTO checkout_quote
		SELECT tenant_id,store_id,outlet_id,$3,cart_id,customer_id,version,cart_version,customer_context_version,commercial_revision,
		       fulfilment_mode,slot_id,slot_version,subtotal_paise,minimum_subtotal_paise,minimum_met,delivery_fee_paise,
		       free_delivery_threshold_paise,total_paise,blockers,payment_methods,expires_at,NULL,NULL,NULL,NULL,now()
		FROM checkout_quote WHERE tenant_id=$1 AND quote_id=$2
	`, cartFixture.tenantID, cartFixture.quoteID, uuid.NewString())
	if err := execOrderRootTenant(ctx, pool, cartFixture.tenantID, `
		UPDATE customer_cart SET version=version+1,closed_at=now(),updated_at=now() WHERE tenant_id=$1 AND cart_id=$2
	`, cartFixture.tenantID, cartFixture.cartID); err != nil {
		t.Fatalf("close cart: %v", err)
	}
	for _, query := range []string{
		"UPDATE customer_cart SET version=version+1,closed_at=NULL,updated_at=now() WHERE tenant_id=$1 AND cart_id=$2",
		"UPDATE customer_cart SET version=version+1,closed_at=now(),updated_at=now() WHERE tenant_id=$1 AND cart_id=$2",
	} {
		expectOrderRootConstraint(t, ctx, pool, cartFixture.tenantID, "customer_cart_guarded_update", query, cartFixture.tenantID, cartFixture.cartID)
	}
	expectOrderRootConstraint(t, ctx, pool, cartFixture.tenantID, "customer_cart_line_parent_open", `
		UPDATE customer_cart_line SET quantity_whole_packs=3,updated_at=now() WHERE tenant_id=$1 AND cart_id=$2
	`, cartFixture.tenantID, cartFixture.cartID)

	consumed := seedOrderRootFixture(t, ctx)
	if err := execOrderRootTenant(ctx, pool, consumed.tenantID, `
		UPDATE checkout_quote SET consumed_at=now(),consumed_order_id=$3 WHERE tenant_id=$1 AND quote_id=$2
	`, consumed.tenantID, consumed.quoteID, consumed.orderID); err != nil {
		t.Fatalf("consume quote: %v", err)
	}
	for _, query := range []string{
		"UPDATE checkout_quote SET consumed_order_id=$3 WHERE tenant_id=$1 AND quote_id=$2",
		"UPDATE checkout_quote SET consumed_at=NULL,consumed_order_id=NULL WHERE tenant_id=$1 AND quote_id=$2 AND $3::uuid IS NOT NULL",
		"UPDATE checkout_quote SET consumed_at=now(),consumed_order_id=$3 WHERE tenant_id=$1 AND quote_id=$2",
		"UPDATE checkout_quote SET superseded_at=now(),superseded_by_quote_id=$3 WHERE tenant_id=$1 AND quote_id=$2",
	} {
		expectOrderRootConstraint(t, ctx, pool, consumed.tenantID, "checkout_quote_terminal_immutable", query,
			consumed.tenantID, consumed.quoteID, uuid.NewString())
	}

	superseded := seedOrderRootFixture(t, ctx)
	replacementID := supersedeOrderRootQuote(t, ctx, pool, superseded)
	expectOrderRootConstraint(t, ctx, pool, superseded.tenantID, "checkout_quote_terminal_immutable", `
		UPDATE checkout_quote SET consumed_at=now(),consumed_order_id=$3 WHERE tenant_id=$1 AND quote_id=$2
	`, superseded.tenantID, superseded.quoteID, superseded.orderID)
	var currentQuote string
	if err := withOrderRootTenant(ctx, pool, superseded.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT quote_id::text FROM checkout_quote WHERE tenant_id=$1 AND cart_id=$2 AND consumed_at IS NULL AND superseded_at IS NULL`, superseded.tenantID, superseded.cartID).Scan(&currentQuote)
	}); err != nil {
		t.Fatalf("read replacement quote: %v", err)
	}
	if currentQuote != replacementID {
		t.Fatalf("current quote=%s, want replacement %s", currentQuote, replacementID)
	}

	identity := seedOrderRootFixture(t, ctx)
	if err := withOrderRootTenant(ctx, pool, identity.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_applied_fact
			(tenant_id,order_id,source_fact_id,producer,fact_type,source_aggregate_id,source_version,fact_fingerprint_sha256,expected_order_version,resulting_order_version,applied_at)
			VALUES ($1,$2,$3,'v2-016','stock.adjusted',$2::uuid::text,1,$4,1,1,now())
		`, identity.tenantID, identity.orderID, identity.appliedFactID, strings.Repeat("b", 64)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_timeline_event
			(tenant_id,order_id,event_id,order_version,transition_ordinal,fact_kind,previous_state,next_state,reason,source_producer,source_fact_id,occurred_at)
			VALUES ($1,$2,$3,1,1,'stock','confirmed','confirmed','producer_independent','v2-016',$4,now())
		`, identity.tenantID, identity.orderID, uuid.NewString(), identity.appliedFactID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO stock_consumption_ledger
			(tenant_id,store_id,outlet_id,ledger_id,order_id,listing_id,source_producer,source_fact_id,effect_kind,quantity_whole_packs,occurred_at)
			VALUES ($1,$2,$3,$4,$5,$6,'v2-016',$7,'consume',1,now())
		`, identity.tenantID, identity.storeID, identity.outletID, uuid.NewString(), identity.orderID, identity.listingID, identity.appliedFactID)
		return err
	}); err != nil {
		t.Fatalf("persist producer-independent identities: %v", err)
	}
	expectOrderRootConstraint(t, ctx, pool, identity.tenantID, "order_applied_fact_pkey", `
		INSERT INTO order_applied_fact
		(tenant_id,order_id,source_fact_id,producer,fact_type,source_aggregate_id,source_version,fact_fingerprint_sha256,expected_order_version,resulting_order_version,applied_at)
		VALUES ($1,$2,$3,'v2-003','replay',$2::uuid::text,1,$4,1,1,now())
	`, identity.tenantID, identity.orderID, identity.appliedFactID, strings.Repeat("c", 64))
	var applied, timeline, effects int
	if err := withOrderRootTenant(ctx, pool, identity.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
			 (SELECT count(*) FROM order_applied_fact WHERE tenant_id=$1 AND order_id=$2 AND source_fact_id=$3),
			 (SELECT count(*) FROM order_timeline_event WHERE tenant_id=$1 AND order_id=$2 AND source_fact_id=$3),
			 (SELECT count(*) FROM stock_consumption_ledger WHERE tenant_id=$1 AND order_id=$2 AND source_fact_id=$3)
		`, identity.tenantID, identity.orderID, identity.appliedFactID).Scan(&applied, &timeline, &effects)
	}); err != nil {
		t.Fatalf("read source identities: %v", err)
	}
	if applied != 2 || timeline != 3 || effects != 2 {
		t.Fatalf("source identity counts applied=%d timeline=%d effects=%d, want 2/3/2", applied, timeline, effects)
	}

	raced := seedOrderRootFixture(t, ctx)
	secondOrderID := seedSecondOrderRoot(t, ctx, pool, raced)
	var beforeApplied, beforeTimeline, beforeLines int
	readRaceCounts := func() (int, int, int) {
		var appliedCount, timelineCount, lineCount int
		if err := withOrderRootTenant(ctx, pool, raced.tenantID, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT
				 (SELECT count(*) FROM order_applied_fact WHERE tenant_id=$1 AND order_id IN ($2,$3)),
				 (SELECT count(*) FROM order_timeline_event WHERE tenant_id=$1 AND order_id IN ($2,$3)),
				 (SELECT count(*) FROM order_line WHERE tenant_id=$1 AND order_id IN ($2,$3))
			`, raced.tenantID, raced.orderID, secondOrderID).Scan(&appliedCount, &timelineCount, &lineCount)
		}); err != nil {
			t.Fatalf("read source-fact race counts: %v", err)
		}
		return appliedCount, timelineCount, lineCount
	}
	beforeApplied, beforeTimeline, beforeLines = readRaceCounts()

	tx1, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx1.Rollback(ctx) }()
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx2.Rollback(ctx) }()
	setOrderRootTenantOnTx(t, ctx, tx1, raced.tenantID)
	setOrderRootTenantOnTx(t, ctx, tx2, raced.tenantID)

	type raceResult struct {
		orderID string
		err     error
	}
	ready := make(chan struct{}, 2)
	start := make(chan struct{})
	results := make(chan raceResult, 2)
	sourceFactID := "fact:race:" + uuid.NewString()
	run := func(tx pgx.Tx, orderID string) {
		ready <- struct{}{}
		<-start
		_, err := tx.Exec(ctx, `
			INSERT INTO order_applied_fact
			(tenant_id,order_id,source_fact_id,producer,fact_type,source_aggregate_id,source_version,fact_fingerprint_sha256,expected_order_version,resulting_order_version,applied_at)
			VALUES ($1,$2,$3,'v2-race','race',$2::uuid::text,1,$4,1,1,now())
		`, raced.tenantID, orderID, sourceFactID, strings.Repeat("d", 64))
		if err == nil {
			err = tx.Commit(ctx)
		} else {
			_ = tx.Rollback(ctx)
		}
		results <- raceResult{orderID: orderID, err: err}
	}
	go run(tx1, raced.orderID)
	go run(tx2, secondOrderID)
	<-ready
	<-ready
	close(start)
	var outcomes []raceResult
	for len(outcomes) < 2 {
		select {
		case result := <-results:
			outcomes = append(outcomes, result)
		case <-time.After(5 * time.Second):
			t.Fatal("source-fact race did not complete")
		}
	}
	winners := 0
	for _, outcome := range outcomes {
		if outcome.err == nil {
			winners++
			continue
		}
		var pgErr *pgconn.PgError
		if !errors.As(outcome.err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "order_applied_fact_pkey" {
			t.Errorf("race loser order=%s error=%v, want order_applied_fact_pkey", outcome.orderID, outcome.err)
		}
	}
	if winners != 1 {
		t.Fatalf("source-fact race winners=%d, want 1", winners)
	}
	afterApplied, afterTimeline, afterLines := readRaceCounts()
	if afterApplied != beforeApplied+1 || afterTimeline != beforeTimeline || afterLines != beforeLines {
		t.Fatalf("race counts before=%d/%d/%d after=%d/%d/%d, want applied +1 only",
			beforeApplied, beforeTimeline, beforeLines, afterApplied, afterTimeline, afterLines)
	}
}

type orderRootFixture struct {
	tenantID, storeID, outletID, otherOutletID, customerID string
	categoryID, productID, listingID, otherListingID       string
	otherOutletListingID, cartID, quoteID, orderID, lineID string
	commitmentGroupID, appliedFactID, outboxID             string
	wantFacts                                              orderlifecycle.OrderFacts
}

func seedSecondOrderRoot(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture orderRootFixture) string {
	t.Helper()
	customerID, cartID, quoteID, orderID, lineID := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	digest := sha256.Sum256(nil)
	err := withOrderRootTenant(ctx, pool, fixture.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		for _, statement := range []struct {
			query string
			args  []any
		}{
			{`INSERT INTO customer_cart (tenant_id,store_id,outlet_id,cart_id,customer_id,reconciled_facts_sha256) VALUES ($1,$2,$3,$4,$5,$6)`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, cartID, customerID, digest[:]}},
			{`INSERT INTO customer_cart_line (tenant_id,store_id,outlet_id,cart_id,listing_id,quantity_whole_packs) VALUES ($1,$2,$3,$4,$5,1)`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, cartID, fixture.listingID}},
			{`INSERT INTO checkout_quote (tenant_id,store_id,outlet_id,quote_id,cart_id,customer_id,cart_version,customer_context_version,commercial_revision,fulfilment_mode,slot_id,slot_version,subtotal_paise,minimum_subtotal_paise,minimum_met,delivery_fee_paise,free_delivery_threshold_paise,total_paise,expires_at) VALUES ($1,$2,$3,$4,$5,$6,1,1,1,'delivery',$7,1,10000,5000,true,0,20000,10000,now()+interval '1 hour')`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, quoteID, cartID, customerID, uuid.NewString()}},
			{`INSERT INTO checkout_quote_line (tenant_id,store_id,outlet_id,quote_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,mrp_paise,line_subtotal_paise,catalog_version,stock_version) VALUES ($1,$2,$3,$4,$5,'Rice','1 kg',1,10000,12000,10000,1,1)`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, quoteID, fixture.listingID}},
			{`INSERT INTO order_root (tenant_id,store_id,outlet_id,order_id,customer_id,quote_id,version,legal_state,payment_state,refund_state,payment_mode,fulfilment_mode,slot_id,subtotal_paise,delivery_fee_paise,total_paise,amount_due_paise,picking_release_at,picker_task_exists,window_booked) VALUES ($1,$2,$3,$4,$5,$6,1,'confirmed','not_required','none','cod','delivery',$7,10000,0,10000,10000,now(),true,true)`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, orderID, customerID, quoteID, uuid.NewString()}},
			{`INSERT INTO order_line (tenant_id,store_id,outlet_id,order_id,line_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,mrp_paise,line_subtotal_paise,line_state) VALUES ($1,$2,$3,$4,$5,$6,'Rice','1 kg',1,10000,12000,10000,'pending')`, []any{fixture.tenantID, fixture.storeID, fixture.outletID, orderID, lineID, fixture.listingID}},
		} {
			if _, err := tx.Exec(ctx, statement.query, statement.args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed second valid order: %v", err)
	}
	return orderID
}

func seedOrderRootFixture(t *testing.T, ctx context.Context) orderRootFixture {
	t.Helper()
	pool := openOrderRootMigratorPool(t)
	defer pool.Close()
	f := orderRootFixture{
		tenantID: uuid.NewString(), storeID: uuid.NewString(), outletID: uuid.NewString(),
		otherOutletID: uuid.NewString(), customerID: uuid.NewString(), categoryID: uuid.NewString(),
		productID: uuid.NewString(), listingID: uuid.NewString(), otherListingID: uuid.NewString(),
		otherOutletListingID: uuid.NewString(), cartID: uuid.NewString(), quoteID: uuid.NewString(),
		orderID: uuid.NewString(), lineID: uuid.NewString(), commitmentGroupID: uuid.NewString(),
		appliedFactID: "fact:" + uuid.NewString(), outboxID: uuid.NewString(),
	}
	now := time.Date(2026, 7, 21, 12, 0, 0, 0, time.UTC)
	digest := sha256.Sum256(nil)
	err := withOrderRootTenant(ctx, pool, f.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		statements := []struct {
			query string
			args  []any
		}{
			{`INSERT INTO store (tenant_id,store_id,name,status) VALUES ($1,$2,'Orderroot store','active')`, []any{f.tenantID, f.storeID}},
			{`INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status) VALUES ($1,$2,$3,'Primary','active'),($1,$2,$4,'Other','active')`, []any{f.tenantID, f.storeID, f.outletID, f.otherOutletID}},
			{`INSERT INTO category (tenant_id,store_id,outlet_id,category_id,display_name,status) VALUES ($1,$2,$3,$4,'Staples','active'),($1,$2,$5,$6,'Other','active')`, []any{f.tenantID, f.storeID, f.outletID, f.categoryID, f.otherOutletID, uuid.NewString()}},
		}
		for _, statement := range statements {
			if _, err := tx.Exec(ctx, statement.query, statement.args...); err != nil {
				return err
			}
		}
		otherCategory := uuid.NewString()
		if _, err := tx.Exec(ctx, `INSERT INTO category (tenant_id,store_id,outlet_id,category_id,display_name,status) VALUES ($1,$2,$3,$4,'Other outlet','active')`, f.tenantID, f.storeID, f.otherOutletID, otherCategory); err != nil {
			return err
		}
		otherProduct := uuid.NewString()
		otherOutletProduct := uuid.NewString()
		if _, err := tx.Exec(ctx, `
			INSERT INTO product (tenant_id,store_id,outlet_id,product_id,display_name,pack_size,unit_of_measure,status)
			VALUES ($1,$2,$3,$4,'Rice','1 kg','pack','published'),
			       ($1,$2,$3,$5,'Dal','1 kg','pack','published'),
			       ($1,$2,$6,$7,'Oil','1 l','pack','published')
		`, f.tenantID, f.storeID, f.outletID, f.productID, otherProduct, f.otherOutletID, otherOutletProduct); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing (tenant_id,store_id,outlet_id,listing_id,product_id,category_id,mrp_paise,selling_price_paise,is_orderable,status,source_import_run_id)
			VALUES ($1,$2,$3,$4,$5,$6,12000,10000,true,'published',$7),
			       ($1,$2,$3,$8,$9,$6,8000,7000,true,'published',$7),
			       ($1,$2,$10,$11,$12,$13,15000,14000,true,'published',$7)
		`, f.tenantID, f.storeID, f.outletID, f.listingID, f.productID, f.categoryID, uuid.NewString(),
			f.otherListingID, otherProduct, f.otherOutletID, f.otherOutletListingID, otherOutletProduct, otherCategory); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO commerce_configuration_revision
			(tenant_id,store_id,outlet_id,version,minimum_order_subtotal_paise,delivery_fee_paise,free_delivery_subtotal_threshold_paise,effective_at,created_by_actor_id)
			VALUES ($1,$2,$3,1,5000,1000,20000,$4,'actor:test')
		`, f.tenantID, f.storeID, f.outletID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO customer_cart (tenant_id,store_id,outlet_id,cart_id,customer_id,reconciled_facts_sha256,created_at,updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$7)
		`, f.tenantID, f.storeID, f.outletID, f.cartID, f.customerID, digest[:], now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO customer_cart_line (tenant_id,store_id,outlet_id,cart_id,listing_id,quantity_whole_packs,created_at,updated_at)
			VALUES ($1,$2,$3,$4,$5,2,$6,$6)
		`, f.tenantID, f.storeID, f.outletID, f.cartID, f.listingID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO checkout_quote
			(tenant_id,store_id,outlet_id,quote_id,cart_id,customer_id,cart_version,customer_context_version,commercial_revision,fulfilment_mode,slot_id,slot_version,subtotal_paise,minimum_subtotal_paise,minimum_met,delivery_fee_paise,free_delivery_threshold_paise,total_paise,expires_at,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,1,1,1,'delivery',$7,1,20000,5000,true,0,20000,20000,$8,$9)
		`, f.tenantID, f.storeID, f.outletID, f.quoteID, f.cartID, f.customerID, uuid.NewString(), now.Add(time.Hour), now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO checkout_quote_line
			(tenant_id,store_id,outlet_id,quote_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,mrp_paise,line_subtotal_paise,catalog_version,stock_version)
			VALUES ($1,$2,$3,$4,$5,'Rice','1 kg',2,10000,12000,20000,1,1)
		`, f.tenantID, f.storeID, f.outletID, f.quoteID, f.listingID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_root
			(tenant_id,store_id,outlet_id,order_id,customer_id,quote_id,version,legal_state,payment_state,refund_state,payment_mode,fulfilment_mode,slot_id,subtotal_paise,delivery_fee_paise,total_paise,amount_due_paise,picking_release_at,picker_task_exists,window_booked,created_at,updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,1,'confirmed','not_required','none','cod','delivery',$7,20000,0,20000,20000,$8,true,true,$9,$9)
		`, f.tenantID, f.storeID, f.outletID, f.orderID, f.customerID, f.quoteID, uuid.NewString(), now.Add(30*time.Minute), now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_line
			(tenant_id,store_id,outlet_id,order_id,line_id,listing_id,display_name,pack_display,quantity_whole_packs,selling_price_paise,mrp_paise,line_subtotal_paise,line_state)
			VALUES ($1,$2,$3,$4,$5,$6,'Rice','1 kg',2,10000,12000,20000,'pending')
		`, f.tenantID, f.storeID, f.outletID, f.orderID, f.lineID, f.listingID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_applied_fact
			(tenant_id,order_id,source_fact_id,producer,fact_type,source_aggregate_id,source_version,fact_fingerprint_sha256,expected_order_version,resulting_order_version,applied_at)
			VALUES ($1,$2,$3,'v2-003','order.admitted',$2::uuid::text,1,$4,1,1,$5)
		`, f.tenantID, f.orderID, f.appliedFactID, strings.Repeat("a", 64), now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_timeline_event
			(tenant_id,order_id,event_id,order_version,transition_ordinal,fact_kind,previous_state,next_state,reason,source_producer,source_fact_id,occurred_at)
			VALUES ($1,$2,$3,1,1,'admission',NULL,'confirmed','admitted','v2-003',$4,$5),
			       ($1,$2,$6,1,2,'admission','confirmed','confirmed','stock_committed','v2-003',$4,$5)
		`, f.tenantID, f.orderID, uuid.NewString(), f.appliedFactID, now, uuid.NewString()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing_stock_account (tenant_id,store_id,outlet_id,listing_id,imported_on_hand,active_unfulfilled_commitments,available_to_sell,source_observed_at,source_provenance,source_version)
			VALUES ($1,$2,$3,$4,10,2,8,$5,'v2-025:attested',1),($1,$2,$3,$6,5,0,5,$5,'v2-025:attested',1)
		`, f.tenantID, f.storeID, f.outletID, f.listingID, now, f.otherListingID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_commitment_group (tenant_id,store_id,outlet_id,commitment_group_id,order_id,state)
			VALUES ($1,$2,$3,$4,$5,'active')
		`, f.tenantID, f.storeID, f.outletID, f.commitmentGroupID, f.orderID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_commitment (tenant_id,store_id,outlet_id,commitment_group_id,order_id,listing_id,quantity_whole_packs,state)
			VALUES ($1,$2,$3,$4,$5,$6,2,'active')
		`, f.tenantID, f.storeID, f.outletID, f.commitmentGroupID, f.orderID, f.listingID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_consumption_ledger (tenant_id,store_id,outlet_id,ledger_id,order_id,listing_id,source_producer,source_fact_id,effect_kind,quantity_whole_packs,occurred_at)
			VALUES ($1,$2,$3,$4,$5,$6,'v2-003',$7,'consume',1,$8)
		`, f.tenantID, f.storeID, f.outletID, uuid.NewString(), f.orderID, f.listingID, f.appliedFactID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_overcommitment_exception (tenant_id,store_id,outlet_id,exception_id,listing_id,source_fact_id,imported_on_hand,active_commitments,consumption_after_observation)
			VALUES ($1,$2,$3,$4,$5,'import:1',1,2,0)
		`, f.tenantID, f.storeID, f.outletID, uuid.NewString(), f.listingID); err != nil {
			return err
		}
		payload := []byte(`{"amount_paise":20000,"payment_mode":"cod"}`)
		_, err := tx.Exec(ctx, `
			INSERT INTO order_root_outbox_event (tenant_id,event_id,aggregate_id,aggregate_version,fact_type,payload,created_at)
			VALUES ($1,$2,$3,1,'orderroot.payment_initiation.authorize.v1',$4,$5)
		`, f.tenantID, f.outboxID, f.orderID, payload, now)
		return err
	})
	if err != nil {
		t.Fatalf("seed orderroot fixture: %v", err)
	}
	f.wantFacts = orderlifecycle.OrderFacts{
		OrderID: f.orderID, Version: 1, State: orderlifecycle.StateConfirmed,
		PaymentMode: orderlifecycle.PaymentModeCOD, PaymentState: orderlifecycle.PaymentStateNotRequired,
		RefundState: orderlifecycle.RefundStateNone, FulfilmentMode: orderlifecycle.FulfilmentModeDelivery,
		PickingReleaseAt: now.Add(30 * time.Minute), PickerTaskExists: true, WindowBooked: true,
		FrozenTotalPaise: 20000, FrozenDeliveryFeePaise: 0, AmountDuePaise: 20000,
		Lines: []orderlifecycle.LineFacts{{
			LineID: f.lineID, ProductName: "Rice", Revision: 1, State: orderlifecycle.LineStatePending,
			Quantity: 2, FrozenUnitPricePaise: 10000, FrozenLineTotalPaise: 20000,
		}},
		Timeline: []orderlifecycle.StatusEventFacts{
			{OccurredAt: now, Previous: "", Next: orderlifecycle.StateConfirmed, Reason: "admitted"},
			{OccurredAt: now, Previous: orderlifecycle.StateConfirmed, Next: orderlifecycle.StateConfirmed, Reason: "stock_committed"},
		},
	}
	return f
}

func loadOrderFacts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, f orderRootFixture) orderlifecycle.OrderFacts {
	t.Helper()
	var got orderlifecycle.OrderFacts
	err := withOrderRootTenant(ctx, pool, f.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		var state, paymentMode, paymentState, refundState, fulfilmentMode string
		var version int64
		if err := tx.QueryRow(ctx, `
			SELECT order_id::text,version,legal_state,payment_mode,payment_state,refund_state,fulfilment_mode,
			payment_expires_at,first_picked_at,cod_collected_at,pickup_payment_received_at,picking_release_at,
			picker_task_exists,window_booked,total_paise,delivery_fee_paise,amount_due_paise,captured_paise,
			allocated_refund_paise,refunded_paise
			FROM order_root WHERE tenant_id=$1 AND order_id=$2
		`, f.tenantID, f.orderID).Scan(
			&got.OrderID, &version, &state, &paymentMode, &paymentState, &refundState, &fulfilmentMode,
			&got.ExpiresAt, &got.FirstPickedAt, &got.CODCollectedAt, &got.PickupPaymentReceivedAt,
			&got.PickingReleaseAt, &got.PickerTaskExists, &got.WindowBooked, &got.FrozenTotalPaise,
			&got.FrozenDeliveryFeePaise, &got.AmountDuePaise, &got.CapturedPaise,
			&got.AllocatedRefundPaise, &got.RefundedPaise,
		); err != nil {
			return err
		}
		got.Version = uint64(version)
		got.State, got.PaymentMode, got.PaymentState = orderlifecycle.OrderState(state), orderlifecycle.PaymentMode(paymentMode), orderlifecycle.PaymentState(paymentState)
		got.RefundState, got.FulfilmentMode = orderlifecycle.RefundState(refundState), orderlifecycle.FulfilmentMode(fulfilmentMode)
		got.PickingReleaseAt = got.PickingReleaseAt.UTC()
		var revision int64
		var lineState string
		var line orderlifecycle.LineFacts
		if err := tx.QueryRow(ctx, `
			SELECT line_id::text,display_name,revision,line_state,quantity_whole_packs,selling_price_paise,line_subtotal_paise
			FROM order_line WHERE tenant_id=$1 AND order_id=$2
		`, f.tenantID, f.orderID).Scan(&line.LineID, &line.ProductName, &revision, &lineState, &line.Quantity, &line.FrozenUnitPricePaise, &line.FrozenLineTotalPaise); err != nil {
			return err
		}
		line.Revision, line.State = uint64(revision), orderlifecycle.LineState(lineState)
		got.Lines = []orderlifecycle.LineFacts{line}
		rows, err := tx.Query(ctx, `
			SELECT occurred_at,coalesce(previous_state,''),next_state,reason
			FROM order_timeline_event WHERE tenant_id=$1 AND order_id=$2 ORDER BY transition_ordinal
		`, f.tenantID, f.orderID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var event orderlifecycle.StatusEventFacts
			var previous, next string
			if err := rows.Scan(&event.OccurredAt, &previous, &next, &event.Reason); err != nil {
				return err
			}
			event.OccurredAt = event.OccurredAt.UTC()
			event.Previous, event.Next = orderlifecycle.OrderState(previous), orderlifecycle.OrderState(next)
			got.Timeline = append(got.Timeline, event)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("load OrderFacts: %v", err)
	}
	return got
}

func openOrderRootIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
			t.Fatal("ZAPNA_TEST_DATABASE_URL is required")
		}
		t.Skip("integration database is not configured")
	}
	orderRootSetupOnce.Do(func() { orderRootSetupErr = prepareOrderRootIntegrationDatabase(dsn) })
	if orderRootSetupErr != nil {
		t.Fatalf("prepare orderroot integration database: %v", orderRootSetupErr)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect orderroot integration database: %v", err)
	}
	return pool
}

func openOrderRootMigratorPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("ZAPNA_TEST_DATABASE_URL")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect orderroot migrator database: %v", err)
	}
	return pool
}

func prepareOrderRootIntegrationDatabase(runtimeDSN string) error {
	migratorDSN := os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL")
	if migratorDSN == "" {
		migratorDSN = runtimeDSN
	}
	db, err := sql.Open("pgx", migratorDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, "SELECT pg_advisory_lock(2068,3)"); err != nil {
		return err
	}
	defer func() { _, _ = db.ExecContext(ctx, "SELECT pg_advisory_unlock(2068,3)") }()
	migrations := filepath.Join("..", "..", "migrations")
	version, err := goose.GetDBVersion(db)
	if err != nil {
		return err
	}
	if version < orderRootPreviousMigration {
		if err := goose.UpTo(db, migrations, orderRootPreviousMigration); err != nil {
			return err
		}
		version = orderRootPreviousMigration
	}
	if version == orderRootPreviousMigration {
		if err := seedPreexistingStockSnapshots(ctx, db); err != nil {
			return err
		}
	}
	if version < orderRootMigrationVersion {
		if err := goose.UpTo(db, migrations, orderRootMigrationVersion); err != nil {
			return err
		}
	}
	return nil
}

func seedPreexistingStockSnapshots(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, insert := range []struct {
		statement string
		args      []any
	}{
		{"INSERT INTO store (tenant_id,store_id,name,status) VALUES ($1,$2,'Preseed store','active')", []any{preseedTenant, preseedStore}},
		{"INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status) VALUES ($1,$2,$3,'Preseed outlet','active')", []any{preseedTenant, preseedStore, preseedOutlet}},
		{"INSERT INTO category (tenant_id,store_id,outlet_id,category_id,display_name,status) VALUES ($1,$2,$3,$4,'Preseed','active')", []any{preseedTenant, preseedStore, preseedOutlet, preseedCategory}},
	} {
		if _, err := tx.ExecContext(ctx, insert.statement, insert.args...); err != nil {
			return err
		}
	}
	quantities := []string{"1.000", "1.500", strings.Repeat("9", 120) + ".000"}
	for i, listingID := range preseedListings {
		productID := fmt.Sprintf("68000000-0000-4000-8000-%012d", 21+i)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO product (tenant_id,store_id,outlet_id,product_id,display_name,pack_size,unit_of_measure,status)
			VALUES ($1,$2,$3,$4,$5,'1 pack','pack','published')
		`, preseedTenant, preseedStore, preseedOutlet, productID, "Preseed "+listingID); err != nil {
			return err
		}
		importRunID := uuid.NewString()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO listing (tenant_id,store_id,outlet_id,listing_id,product_id,category_id,mrp_paise,selling_price_paise,is_orderable,status,source_import_run_id)
			VALUES ($1,$2,$3,$4,$5,$6,1000,900,true,'published',$7)
		`, preseedTenant, preseedStore, preseedOutlet, listingID, productID, preseedCategory, importRunID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_snapshot (tenant_id,store_id,outlet_id,stock_snapshot_id,listing_id,quantity_available,stock_state,source_import_run_id,freshness_at)
			VALUES ($1,$2,$3,$4,$5,$6,'in_stock',$7,now())
		`, preseedTenant, preseedStore, preseedOutlet, uuid.NewString(), listingID, quantities[i], importRunID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func supersedeOrderRootQuote(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture orderRootFixture) string {
	t.Helper()
	replacementID := uuid.NewString()
	err := withOrderRootTenant(ctx, pool, fixture.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE checkout_quote SET superseded_at=now(),superseded_by_quote_id=$3
			WHERE tenant_id=$1 AND quote_id=$2
		`, fixture.tenantID, fixture.quoteID, replacementID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO checkout_quote
			SELECT tenant_id,store_id,outlet_id,$3,cart_id,customer_id,version,cart_version,customer_context_version,commercial_revision,
			       fulfilment_mode,slot_id,slot_version,subtotal_paise,minimum_subtotal_paise,minimum_met,delivery_fee_paise,
			       free_delivery_threshold_paise,total_paise,blockers,payment_methods,expires_at,NULL,NULL,NULL,NULL,now()
			FROM checkout_quote WHERE tenant_id=$1 AND quote_id=$2
		`, fixture.tenantID, fixture.quoteID, replacementID)
		return err
	})
	if err != nil {
		t.Fatalf("supersede quote: %v", err)
	}
	return replacementID
}

func withOrderRootTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(context.Context, coredb.Tx) error) error {
	return coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: tenantID, RequestID: uuid.NewString(), ActorID: "test:orderroot",
	}, fn)
}

func expectOrderRootConstraint(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, constraint, query string, args ...any) {
	t.Helper()
	migrator := openOrderRootMigratorPool(t)
	defer migrator.Close()
	err := withOrderRootTenant(ctx, migrator, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, query, args...)
		return err
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("%s: got %v, want PostgreSQL constraint error", constraint, err)
	}
	if pgErr.ConstraintName != constraint {
		t.Fatalf("constraint=%s SQLSTATE=%s, want %s", pgErr.ConstraintName, pgErr.Code, constraint)
	}
}

func execOrderRootTenant(ctx context.Context, pool *pgxpool.Pool, tenantID, query string, args ...any) error {
	return withOrderRootTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, query, args...)
		return err
	})
}

func explainOrderRootQuery(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, query string) string {
	t.Helper()
	var lines []string
	err := withOrderRootTenant(ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan=off"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, "EXPLAIN (COSTS OFF) "+query)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				return err
			}
			lines = append(lines, line)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("EXPLAIN: %v", err)
	}
	return strings.Join(lines, "\n")
}
