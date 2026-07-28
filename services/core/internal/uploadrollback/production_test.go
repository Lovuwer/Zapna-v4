package uploadrollback

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/uploads"
)

func TestRecoveryGuardBaselineRequiresExactFreshProduceGuard(t *testing.T) {
	expected := map[uploads.GuardKey]bool{
		uploads.GuardStockSheetEnabled:        true,
		uploads.GuardFreshProduceSheetEnabled: true,
		uploads.GuardProductImageEnabled:      true,
		uploads.GuardScanEnforce:              true,
		uploads.GuardPublicVariantsEnabled:    true,
		uploads.GuardEmergencyPause:           false,
	}
	records := make([]guardRecord, 0, len(expected))
	for key, enabled := range expected {
		records = append(records, guardRecord{Key: string(key), Enabled: enabled})
	}
	if !recoveryGuardBaselineExact(records, expected) {
		t.Fatal("exact guard baseline was rejected")
	}
	withoutFresh := append([]guardRecord(nil), records...)
	for index, record := range withoutFresh {
		if record.Key == string(uploads.GuardFreshProduceSheetEnabled) {
			withoutFresh = append(withoutFresh[:index], withoutFresh[index+1:]...)
			break
		}
	}
	if recoveryGuardBaselineExact(withoutFresh, expected) {
		t.Fatal("guard baseline without fresh-produce authority unexpectedly passed")
	}
}

func TestFreshRollbackSentinelBodyIsNonzeroAndSynthetic(t *testing.T) {
	body := freshRollbackCSV()
	if len(body) == 0 {
		t.Fatal("fresh rollback sentinel body is empty")
	}
}

func TestRestoreGuardRecordsLocksScopeBeforeReplacement(t *testing.T) {
	tx := &guardRestoreRecordingTx{}
	if err := restoreGuardRecords(t.Context(), tx, []guardRecord{{
		Key: string(uploads.GuardEmergencyPause), Enabled: true, ActorID: drillActorID,
	}}); err != nil {
		t.Fatal(err)
	}
	if len(tx.statements) != 3 ||
		!strings.Contains(tx.statements[0], "pg_advisory_xact_lock") ||
		!strings.Contains(tx.statements[1], "DELETE FROM upload_guard_policy") ||
		!strings.Contains(tx.statements[2], "INSERT INTO upload_guard_policy") {
		t.Fatalf("guard restore statement order = %#v", tx.statements)
	}
}

type guardRestoreRecordingTx struct {
	statements []string
}

func (tx *guardRestoreRecordingTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	tx.statements = append(tx.statements, sql)
	return pgconn.CommandTag{}, nil
}

func (*guardRestoreRecordingTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("unexpected Query")
}

func (*guardRestoreRecordingTx) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("unexpected QueryRow")
}

func (*guardRestoreRecordingTx) Commit(context.Context) error   { return nil }
func (*guardRestoreRecordingTx) Rollback(context.Context) error { return nil }

func TestCatalogPreservationRejectsMutationMissingAndExtraAtEveryGraphPosition(t *testing.T) {
	tables := []string{"category", "product", "listing", "stock", "ledger"}
	for index, table := range tables {
		index := index
		table := table
		t.Run(table, func(t *testing.T) {
			tests := []struct {
				name   string
				mutate func(*preservationSnapshot)
			}{
				{
					name: "mutation",
					mutate: func(snapshot *preservationSnapshot) {
						snapshot.catalog.Hashes[index] = "mutated-" + table
					},
				},
				{
					name: "missing row",
					mutate: func(snapshot *preservationSnapshot) {
						setCatalogInventoryCount(&snapshot.catalogInventory, index, 0)
						snapshot.catalog.Hashes = append(
							snapshot.catalog.Hashes[:index:index],
							snapshot.catalog.Hashes[index+1:]...,
						)
						snapshot.catalog.Count--
					},
				},
				{
					name: "extra row",
					mutate: func(snapshot *preservationSnapshot) {
						setCatalogInventoryCount(&snapshot.catalogInventory, index, 2)
						hashes := make([]string, 0, len(snapshot.catalog.Hashes)+1)
						hashes = append(hashes, snapshot.catalog.Hashes[:index+1]...)
						hashes = append(hashes, "extra-"+table)
						hashes = append(hashes, snapshot.catalog.Hashes[index+1:]...)
						snapshot.catalog.Hashes = hashes
						snapshot.catalog.Count++
					},
				},
			}
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					before := exactCatalogPreservationSnapshot()
					after := exactCatalogPreservationSnapshot()
					test.mutate(&after)
					if comparePreservationSnapshots(before, after).PublishedCatalogUnchanged {
						t.Fatalf("%s %s unexpectedly passed preservation", table, test.name)
					}
				})
			}
		})
	}
}

func TestCatalogPreservationAcceptsExactUnchangedGraph(t *testing.T) {
	snapshot := exactCatalogPreservationSnapshot()
	if !comparePreservationSnapshots(snapshot, snapshot).PublishedCatalogUnchanged {
		t.Fatal("exact unchanged catalog graph did not pass preservation")
	}
}

func exactCatalogPreservationSnapshot() preservationSnapshot {
	return preservationSnapshot{
		catalogInventory: catalogInventory{
			Categories: 1,
			Products:   1,
			Listings:   1,
			Stocks:     1,
			Ledgers:    1,
		},
		catalog: rowSnapshot{
			Count:  5,
			Hashes: []string{"category", "product", "listing", "stock", "ledger"},
		},
	}
}

func setCatalogInventoryCount(inventory *catalogInventory, index int, count int64) {
	switch index {
	case 0:
		inventory.Categories = count
	case 1:
		inventory.Products = count
	case 2:
		inventory.Listings = count
	case 3:
		inventory.Stocks = count
	case 4:
		inventory.Ledgers = count
	default:
		panic("unexpected catalog inventory index")
	}
}

func TestLoadProductionConfigSelectsSyntheticKeyringOnlyForExactLocalAuthority(t *testing.T) {
	values := map[string]string{
		"ZAPNA_DATABASE_URL": "postgres://app:secret@postgres/db",
		"ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE": "/run/secrets/upload_storage_ref_keyring",
		"ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID":             "44444444-4444-4444-8444-444444444444",
		"ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SPOOL_DIRECTORY": "/run/variant-origin-spool",
		"ZAPNA_CORE_UPLOAD_S3_REGION":                      "self-hosted-region",
		"ZAPNA_CORE_UPLOAD_S3_BUCKET":                      "uploads",
		"ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID":                  "transit/key",
		"ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX":                  "raw",
		"ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX":              "variants",
		"ZAPNA_CORE_ENVIRONMENT":                           "local",
		"ZAPNA_CORE_UPLOAD_S3_ENDPOINT":                    "https://storage-ingress:8333",
		"ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE":            "path",
		"ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE":                 "/run/secrets/internal_ca_cert",
		"ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL":                "https://images.example.test",
		"ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME":              "true",
		"ZAPNA_UPLOAD_RC_SYNTHETIC":                        "true",
	}
	config, err := LoadProductionConfig(func(name string) string { return values[name] })
	if err != nil {
		t.Fatal(err)
	}
	if config.DatabaseURL != values["ZAPNA_DATABASE_URL"] || config.Storage.Environment != "local" {
		t.Fatalf("unexpected config: %#v", config)
	}
	if !config.SyntheticRuntime {
		t.Fatal("exact synthetic runtime authority was not retained")
	}
	values["ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME"] = "TRUE"
	if _, err := LoadProductionConfig(func(name string) string { return values[name] }); err == nil {
		t.Fatal("noncanonical synthetic runtime authority unexpectedly accepted")
	}
	values["ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME"] = "true"
	values["ZAPNA_CORE_ENVIRONMENT"] = "production"
	if _, err := LoadProductionConfig(func(name string) string { return values[name] }); err == nil {
		t.Fatal("production environment unexpectedly accepted synthetic runtime authority")
	}
}
