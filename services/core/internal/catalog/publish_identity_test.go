package catalog

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func frozenIdentityFixture() FrozenCatalogIdentitySet {
	set := FrozenCatalogIdentitySet{Rows: []FrozenCatalogIdentityRow{{
		BindingID:       "binding-row-1",
		BindingHash:     "sha256:" + strings.Repeat("b", 64),
		BindingVersion:  1,
		ApprovedRowHash: "sha256:" + strings.Repeat("c", 64),
		Category:        CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: identityTestCat, ExpectedStateHash: "sha256:" + strings.Repeat("d", 64), RenameIntent: CatalogRenamePreserve},
		Product:         CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: identityTestProd, ExpectedStateHash: "sha256:" + strings.Repeat("e", 64), RenameIntent: CatalogRenamePreserve},
		Listing:         CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: identityTestList, ExpectedStateHash: "sha256:" + strings.Repeat("f", 64), ExpectedVersion: 4, RenameIntent: CatalogRenameNotApplicable, ProductID: identityTestProd, CategoryID: identityTestCat},
		Stock:           CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: identityTestStock, ExpectedStateHash: "sha256:" + strings.Repeat("0", 64), ExpectedVersion: 2, RenameIntent: CatalogRenameNotApplicable, ListingID: identityTestList},
	}}}
	set.IdentityBindingSetHash = canonicalFrozenCatalogIdentitySetHash(set)
	return set
}

func frozenCreateNewIdentityFixture() FrozenCatalogIdentitySet {
	set := frozenIdentityFixture()
	row := &set.Rows[0]
	row.Category.Disposition = CatalogIdentityCreateNew
	row.Category.EntityID = identityTestCat
	row.Category.ExpectedStateHash = "sha256:" + strings.Repeat("1", 64)
	row.Category.RenameIntent = CatalogRenameNotApplicable
	row.Product.Disposition = CatalogIdentityCreateNew
	row.Product.EntityID = identityTestProd
	row.Product.ExpectedStateHash = "sha256:" + strings.Repeat("2", 64)
	row.Product.RenameIntent = CatalogRenameNotApplicable
	row.Listing.Disposition = CatalogIdentityCreateNew
	row.Listing.EntityID = identityTestList
	row.Listing.ExpectedStateHash = "sha256:" + strings.Repeat("3", 64)
	row.Listing.ExpectedVersion = 0
	row.Listing.RenameIntent = CatalogRenameNotApplicable
	row.Listing.ProductID = identityTestProd
	row.Listing.CategoryID = identityTestCat
	row.Stock.Disposition = CatalogIdentityCreateNew
	row.Stock.EntityID = identityTestStock
	row.Stock.ExpectedStateHash = "sha256:" + strings.Repeat("4", 64)
	row.Stock.ExpectedVersion = 0
	row.Stock.RenameIntent = CatalogRenameNotApplicable
	row.Stock.ListingID = identityTestList
	set.IdentityBindingSetHash = canonicalFrozenCatalogIdentitySetHash(set)
	return set
}

func TestCatalogPublishCommandCarriesFrozenIdentitySetAndHash(t *testing.T) {
	command := CatalogPublishCommand{IdentityBindingSetHash: frozenIdentityFixture().IdentityBindingSetHash, FrozenIdentities: frozenIdentityFixture()}
	if command.IdentityBindingSetHash == "" || len(command.FrozenIdentities.Rows) != 1 {
		t.Fatalf("frozen identity command = %#v", command)
	}
	if _, ok := reflect.TypeOf(command).FieldByName("Scope"); ok {
		t.Fatal("scope must be trusted by the binder, not carried by the command")
	}
}

func TestCatalogPublishRecheckTokenIsRequiredAndSingleUse(t *testing.T) {
	var publisher *CatalogPublishTransaction
	var prepared *PreparedCatalogPublish
	if _, err := publisher.RecheckFrozenIdentities(context.Background(), prepared); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("nil recheck = %v", err)
	}
	var token *ApplyIdentityVerification
	if err := publisher.ApplyCatalog(context.Background(), prepared, token); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("nil verification = %v", err)
	}
}

func TestBindCatalogPublishRejectsCanceledContextBeforeTransaction(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	publisher, err := BindCatalogPublish(ctx, &catalogRuntimeTestTx{}, testCatalogPublishScope())
	if publisher != nil {
		t.Fatal("canceled bind returned a capability")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled bind error = %v, want context canceled", err)
	}
}

func TestCatalogPublishLegacyRequiresExplicitVerificationToken(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID }, testCatalogPublishScope())
	prepared, err := publisher.Prepare(context.Background(), testCatalogPublishCommand(request))
	if err != nil {
		t.Fatalf("prepare legacy command: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared, nil); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("nil legacy proof error = %v, want invalid stage", err)
	}
	verification, err := publisher.RecheckLegacyPublishIdentities(context.Background(), prepared)
	if err != nil {
		t.Fatalf("recheck legacy identities: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared, verification); err != nil {
		t.Fatalf("apply legacy with proof: %v", err)
	}
}

func TestCatalogPublishResponseCarriesFrozenIdentityHash(t *testing.T) {
	response := PublishApplyResponse{IdentityBindingSetHash: "sha256:" + strings.Repeat("a", 64)}
	if response.IdentityBindingSetHash == "" {
		t.Fatal("publish response dropped identity binding hash")
	}
}

func TestCatalogPublishIdentityHashChangesCanonicalInput(t *testing.T) {
	request := validCatalogPublishRequest()
	base := CatalogPublishCommand{SourceImportRunID: request.SourceImportRunID, ApprovedEvidenceRef: request.ApprovedEvidenceRef, ApprovedEvidenceHash: request.ApprovedEvidenceHash, ApprovedByActorID: request.ApprovedByActorID, ApprovedAt: request.ApprovedAt, ReceiptKeyHash: request.IdempotencyKeyHash, Rows: request.Rows}
	withIdentity := base
	withIdentity.IdentityBindingSetHash = frozenIdentityFixture().IdentityBindingSetHash
	withIdentity.FrozenIdentities = frozenIdentityFixture()
	if catalogPublishCommandInputHash(base) == catalogPublishCommandInputHash(withIdentity) {
		t.Fatal("identity facts did not alter canonical input hash")
	}
}

func TestCatalogPublishFrozenIdentityRecheckPrecedesApplyAndReceipt(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	request.Rows[0].BindingID = "binding-row-1"
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID }, testCatalogPublishScope())
	set := frozenCreateNewIdentityFixture()
	command := testCatalogPublishCommand(request)
	command.ApplyLedgerID = publishApplyLedgerID
	command.IdentityBindingSetHash = set.IdentityBindingSetHash
	command.FrozenIdentities = set
	prepared, err := publisher.Prepare(context.Background(), command)
	if err != nil {
		t.Fatalf("prepare linked identity command: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared, nil); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("nil identity proof error = %v, want invalid stage", err)
	}
	verification, err := publisher.RecheckFrozenIdentities(context.Background(), prepared)
	if err != nil {
		t.Fatalf("recheck frozen identities: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared, verification); err != nil {
		t.Fatalf("apply with identity proof: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared, verification); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("reused identity proof error = %v, want invalid stage", err)
	}
	projection, err := publisher.applyLegacyStockProjection(context.Background(), prepared)
	if err != nil {
		t.Fatalf("project linked stock: %v", err)
	}
	response, err := publisher.Finalize(context.Background(), prepared, projection)
	if err != nil {
		t.Fatalf("finalize linked receipt: %v", err)
	}
	if response.IdentityBindingSetHash != set.IdentityBindingSetHash {
		t.Fatalf("response identity hash = %q, want %q", response.IdentityBindingSetHash, set.IdentityBindingSetHash)
	}
	ledgers := queries.ledgers
	if len(ledgers) != 1 || !ledgers[0].IdentityBindingSetHash.Valid || ledgers[0].IdentityBindingSetHash.String != set.IdentityBindingSetHash {
		t.Fatalf("receipt identity hash = %#v, want %q", ledgers, set.IdentityBindingSetHash)
	}
}
