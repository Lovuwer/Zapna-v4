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

func TestCatalogPublishAcceptsOpaqueV2025IdentitySetHash(t *testing.T) {
	request := validCatalogPublishRequest()
	request.Rows[0].BindingID = "binding-row-1"
	request.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("c", 64)
	set := frozenPublishIdentityFixture(request)
	set.IdentityBindingSetHash = "sha256:" + strings.Repeat("a", 64)
	command := testCatalogPublishCommand(request)
	command.ApplyLedgerID = publishApplyLedgerID
	command.IdentityBindingSetHash = set.IdentityBindingSetHash
	command.FrozenIdentities = set
	if err := validateFrozenCatalogIdentities(command); err != nil {
		t.Fatalf("opaque V2-025 identity set hash rejected: %v", err)
	}
	if err := validateFrozenIdentityRowsAgainstPublishRows(set, command.Rows); err != nil {
		t.Fatalf("opaque hash frozen rows rejected: %v", err)
	}

	for _, testCase := range []struct {
		name   string
		mutate func(*CatalogPublishCommand)
	}{
		{name: "malformed", mutate: func(candidate *CatalogPublishCommand) {
			candidate.IdentityBindingSetHash = "not-a-sha256-digest"
		}},
		{name: "mismatch", mutate: func(candidate *CatalogPublishCommand) {
			candidate.IdentityBindingSetHash = "sha256:" + strings.Repeat("b", 64)
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			candidate := command
			testCase.mutate(&candidate)
			if err := validateFrozenCatalogIdentities(candidate); err == nil {
				t.Fatalf("%s identity set hash accepted", testCase.name)
			}
		})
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

func TestCatalogPublishFrozenIdentityRowMappingRejectsMismatchedMutation(t *testing.T) {
	request := validCatalogPublishRequest()
	request.Rows[0].BindingID = "binding-row-1"
	request.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("c", 64)
	set := frozenPublishIdentityFixture(request)
	if err := validateFrozenIdentityRowsAgainstPublishRows(set, request.Rows); err != nil {
		t.Fatalf("valid frozen/publish mapping rejected: %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*PublishApplyRow)
	}{
		{name: "category id", mutate: func(row *PublishApplyRow) { row.Category.CategoryID = "99999999-9999-4999-8999-999999999999" }},
		{name: "product id", mutate: func(row *PublishApplyRow) { row.Product.ProductID = "99999999-9999-4999-8999-999999999999" }},
		{name: "category display name", mutate: func(row *PublishApplyRow) { row.Category.DisplayName = "Household" }},
		{name: "product display name", mutate: func(row *PublishApplyRow) { row.Product.DisplayName = "Basmati" }},
		{name: "listing category relationship", mutate: func(row *PublishApplyRow) { row.Listing.CategoryID = "99999999-9999-4999-8999-999999999999" }},
		{name: "listing relationship", mutate: func(row *PublishApplyRow) { row.Listing.ProductID = "99999999-9999-4999-8999-999999999999" }},
		{name: "listing version", mutate: func(row *PublishApplyRow) { row.Listing.Version++ }},
		{name: "stock id", mutate: func(row *PublishApplyRow) { row.Stock.StockSnapshotID = "abababab-abab-4bab-8bab-abababababab" }},
		{name: "stock listing relationship", mutate: func(row *PublishApplyRow) { row.Stock.ListingID = "99999999-9999-4999-8999-999999999999" }},
		{name: "stock version", mutate: func(row *PublishApplyRow) { row.Stock.Version++ }},
		{name: "approved row hash", mutate: func(row *PublishApplyRow) { row.ApprovedRowHash = "sha256:" + strings.Repeat("d", 64) }},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			candidate := clonePublishApplyRows(request.Rows)
			testCase.mutate(&candidate[0])
			if err := validateFrozenIdentityRowsAgainstPublishRows(set, candidate); err == nil {
				t.Fatalf("hostile %s mutation accepted", testCase.name)
			}
		})
	}
	for _, testCase := range []struct {
		name   string
		mutate func(*FrozenCatalogIdentitySet)
	}{
		{name: "frozen listing product relationship", mutate: func(candidate *FrozenCatalogIdentitySet) {
			candidate.Rows[0].Listing.ProductID = "99999999-9999-4999-8999-999999999999"
		}},
		{name: "frozen listing category relationship", mutate: func(candidate *FrozenCatalogIdentitySet) {
			candidate.Rows[0].Listing.CategoryID = "99999999-9999-4999-8999-999999999999"
		}},
		{name: "frozen stock listing relationship", mutate: func(candidate *FrozenCatalogIdentitySet) {
			candidate.Rows[0].Stock.ListingID = "99999999-9999-4999-8999-999999999999"
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			candidate := frozenPublishIdentityFixture(request)
			testCase.mutate(&candidate)
			if err := validateFrozenIdentityRowsAgainstPublishRows(candidate, request.Rows); err == nil {
				t.Fatalf("hostile %s mutation accepted", testCase.name)
			}
		})
	}
}

func TestCatalogPublishFrozenIdentityRowsRejectCrossKindEntityIDReuse(t *testing.T) {
	request := validCatalogPublishRequest()
	request.Rows[0].BindingID = "binding-row-1"
	request.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("c", 64)
	request.Rows[0].Product.ProductID = request.Rows[0].Category.CategoryID
	request.Rows[0].Listing.ProductID = request.Rows[0].Category.CategoryID
	set := frozenPublishIdentityFixture(request)
	if err := validateFrozenIdentityRowsAgainstPublishRows(set, request.Rows); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("cross-kind frozen identity reuse = %v, want %v", err, ErrCatalogPublishInvalidStage)
	}
}

func TestCatalogPublishFrozenIdentityRowsAllowCanonicalNonV4ExistingID(t *testing.T) {
	const canonicalV7CategoryID = "018f2f3d-7c3b-7b8e-8a9f-3c9c0c3b7f01"
	request := validCatalogPublishRequest()
	request.Rows[0].BindingID = "binding-row-1"
	request.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("c", 64)
	request.Rows[0].Category.CategoryID = canonicalV7CategoryID
	request.Rows[0].Listing.CategoryID = canonicalV7CategoryID
	set := frozenPublishIdentityFixture(request)
	if err := validateFrozenIdentityRowsAgainstPublishRows(set, request.Rows); err != nil {
		t.Fatalf("canonical non-v4 frozen existing identity = %v", err)
	}
}

func TestCatalogPublishFrozenCreateNewRowsRejectSameKindEntityIDReuse(t *testing.T) {
	firstRequest := validCatalogPublishRequest()
	firstRequest.Rows[0].BindingID = "binding-row-1"
	firstRequest.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("c", 64)
	secondRequest := validCatalogPublishRequest()
	secondRequest.Rows[0].BindingID = "binding-row-2"
	secondRequest.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("d", 64)
	secondRequest.Rows[0].Category.CategoryID = firstRequest.Rows[0].Category.CategoryID
	secondRequest.Rows[0].Listing.CategoryID = firstRequest.Rows[0].Category.CategoryID
	firstSet := frozenCreateNewPublishIdentityFixture(firstRequest)
	secondSet := frozenCreateNewPublishIdentityFixture(secondRequest)
	set := FrozenCatalogIdentitySet{Rows: append(firstSet.Rows, secondSet.Rows...)}
	set.IdentityBindingSetHash = canonicalFrozenCatalogIdentitySetHash(set)
	request := PublishApplyRequest{Rows: append(firstRequest.Rows, secondRequest.Rows...)}
	if err := validateFrozenIdentityRowsAgainstPublishRows(set, request.Rows); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("duplicate same-kind frozen create-new IDs = %v, want %v", err, ErrCatalogPublishInvalidStage)
	}
}

func frozenPublishIdentityFixture(request PublishApplyRequest) FrozenCatalogIdentitySet {
	row := request.Rows[0]
	set := FrozenCatalogIdentitySet{Rows: []FrozenCatalogIdentityRow{{
		BindingID: row.BindingID, BindingHash: "sha256:" + strings.Repeat("b", 64), BindingVersion: 1, ApprovedRowHash: row.ApprovedRowHash,
		Category: CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: row.Category.CategoryID, ExpectedStateHash: "sha256:" + strings.Repeat("d", 64), RenameIntent: CatalogRenamePreserve, ApprovedName: row.Category.DisplayName},
		Product:  CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: row.Product.ProductID, ExpectedStateHash: "sha256:" + strings.Repeat("e", 64), RenameIntent: CatalogRenamePreserve, ApprovedName: row.Product.DisplayName},
		Listing:  CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: row.Listing.ListingID, ExpectedStateHash: "sha256:" + strings.Repeat("f", 64), ExpectedVersion: uint64(row.Listing.Version), RenameIntent: CatalogRenameNotApplicable, ProductID: row.Listing.ProductID, CategoryID: row.Listing.CategoryID},
		Stock:    CatalogResolvedEntity{Disposition: CatalogIdentityExisting, EntityID: row.Stock.StockSnapshotID, ExpectedStateHash: "sha256:" + strings.Repeat("0", 64), ExpectedVersion: uint64(row.Stock.Version), RenameIntent: CatalogRenameNotApplicable, ListingID: row.Stock.ListingID},
	}}}
	set.IdentityBindingSetHash = canonicalFrozenCatalogIdentitySetHash(set)
	return set
}

func frozenCreateNewPublishIdentityFixture(request PublishApplyRequest) FrozenCatalogIdentitySet {
	set := frozenPublishIdentityFixture(request)
	row := &set.Rows[0]
	row.Category.Disposition = CatalogIdentityCreateNew
	row.Category.ExpectedStateHash = "sha256:" + strings.Repeat("1", 64)
	row.Category.RenameIntent = CatalogRenameNotApplicable
	row.Category.ApprovedName = ""
	row.Product.Disposition = CatalogIdentityCreateNew
	row.Product.ExpectedStateHash = "sha256:" + strings.Repeat("2", 64)
	row.Product.RenameIntent = CatalogRenameNotApplicable
	row.Product.ApprovedName = ""
	row.Listing.Disposition = CatalogIdentityCreateNew
	row.Listing.ExpectedStateHash = "sha256:" + strings.Repeat("3", 64)
	row.Listing.ExpectedVersion = 0
	row.Stock.Disposition = CatalogIdentityCreateNew
	row.Stock.ExpectedStateHash = "sha256:" + strings.Repeat("4", 64)
	row.Stock.ExpectedVersion = 0
	set.IdentityBindingSetHash = canonicalFrozenCatalogIdentitySetHash(set)
	return set
}

func TestCatalogPublishFrozenIdentityRecheckPrecedesApplyAndReceipt(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	request.Rows[0].BindingID = "binding-row-1"
	request.Rows[0].ApprovedRowHash = "sha256:" + strings.Repeat("c", 64)
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID }, testCatalogPublishScope())
	set := frozenCreateNewPublishIdentityFixture(request)
	set.IdentityBindingSetHash = "sha256:" + strings.Repeat("a", 64)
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
