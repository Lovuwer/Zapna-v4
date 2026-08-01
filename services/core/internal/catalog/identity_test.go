package catalog

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCatalogIdentityRequestContractRejectsMissingExplicitChoices(t *testing.T) {
	valid := validCatalogIdentityRow()
	cases := []CatalogRowIdentityRequest{
		valid,
		func() CatalogRowIdentityRequest { r := valid; r.BindingRowID = "not-a-uuid"; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Category.Disposition = ""; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Product.SelectedID = "not-a-uuid"; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Listing.RenameIntent = CatalogRenamePreserve; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Stock.ExpectedVersion = 0; return r }(),
	}
	for index, row := range cases {
		err := ValidateCatalogIdentityRowRequest(row)
		if index == 0 && err != nil {
			t.Fatalf("valid row rejected: %v", err)
		}
		if index != 0 && err == nil {
			t.Fatalf("case %d accepted invalid identity request", index)
		}
	}
}

func TestCatalogIdentityRequestRenameIntentIsExplicit(t *testing.T) {
	row := validCatalogIdentityRow()
	row.Category.RenameIntent = CatalogRenamePreserve
	row.Category.ApprovedName = "new name"
	if err := ValidateCatalogIdentityRowRequest(row); err == nil || !strings.Contains(err.Error(), "preserve") {
		t.Fatalf("preserve with approved name error = %v", err)
	}
	row = validCatalogIdentityRow()
	row.Category.RenameIntent = CatalogRenameToApprovedDisplay
	row.Category.ApprovedName = ""
	if err := ValidateCatalogIdentityRowRequest(row); err == nil {
		t.Fatal("rename without approved name accepted")
	}
}

func TestCatalogIdentityRelationshipValidationRejectsInferenceAndDuplicateIDs(t *testing.T) {
	row := validCatalogIdentityRow()
	row = validCatalogIdentityRow()
	rows := []CatalogRowIdentityRequest{row, row}
	if err := ValidateCatalogIdentityRows(rows); err == nil {
		t.Fatal("duplicate binding rows accepted")
	}
	resolved := CatalogIdentityResolution{BindingRowID: row.BindingRowID, CategoryID: row.Category.SelectedID, ProductID: row.Product.SelectedID, ListingID: row.Listing.SelectedID, StockID: row.Stock.SelectedID}
	resolved.Listing.ProductID = "different"
	if err := ValidateCatalogIdentityRelationships([]CatalogIdentityResolution{resolved}); err == nil {
		t.Fatal("relationship drift accepted")
	}
}

func TestCatalogIdentityStateHashIsDomainSeparatedAndCanonical(t *testing.T) {
	scope := CatalogScope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"}
	a := CatalogCategory{Scope: scope, CategoryID: "44444444-4444-4444-8444-444444444444", Status: CategoryStatusActive}
	b := a
	b.CategoryID = "55555555-5555-4555-8555-555555555555"
	ha := CatalogCategoryStateHash(a)
	hb := CatalogCategoryStateHash(b)
	if ha == "" || !strings.HasPrefix(ha, "sha256:") || ha == hb {
		t.Fatalf("category hashes = %q and %q", ha, hb)
	}
}

func TestCatalogIdentityDispositionAndRenameMatrixIsClosed(t *testing.T) {
	row := validCatalogIdentityRow()
	for _, rename := range []CatalogRenameIntent{CatalogRenamePreserve, CatalogRenameToApprovedDisplay} {
		candidate := row
		candidate.Category.RenameIntent = rename
		candidate.Product.RenameIntent = rename
		if rename == CatalogRenameToApprovedDisplay {
			candidate.Category.ApprovedName = "New category"
			candidate.Product.ApprovedName = "New product"
		}
		if err := ValidateCatalogIdentityRowRequest(candidate); err != nil {
			t.Fatalf("existing/%s rejected: %v", rename, err)
		}
	}
	create := row
	create.Category = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	create.Product = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	create.Listing = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	create.Stock = CatalogEntityIdentityRequest{Disposition: CatalogIdentityCreateNew, RenameIntent: CatalogRenameNotApplicable}
	if err := ValidateCatalogIdentityRowRequest(create); err != nil {
		t.Fatalf("create-new row rejected: %v", err)
	}
	invalid := []CatalogRowIdentityRequest{
		func() CatalogRowIdentityRequest { value := row; value.Category.SelectedID = "not-a-uuid"; return value }(),
		func() CatalogRowIdentityRequest { value := row; value.Listing.ExpectedVersion = 0; return value }(),
		func() CatalogRowIdentityRequest {
			value := row
			value.Category.RenameIntent = CatalogRenameToApprovedDisplay
			value.Category.ApprovedName = ""
			return value
		}(),
		func() CatalogRowIdentityRequest {
			value := row
			value.Product.RenameIntent = CatalogRenamePreserve
			value.Product.ApprovedName = "renamed"
			return value
		}(),
		func() CatalogRowIdentityRequest {
			value := row
			value.Stock.RenameIntent = CatalogRenamePreserve
			return value
		}(),
	}
	for index, candidate := range invalid {
		if err := ValidateCatalogIdentityRowRequest(candidate); err == nil {
			t.Fatalf("invalid matrix case %d accepted", index)
		}
	}
}

func TestCatalogIdentityRowsRejectDuplicateEntityIDsAndAuthorityFields(t *testing.T) {
	row := validCatalogIdentityRow()
	duplicate := row
	duplicate.BindingRowID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	duplicate.Product.SelectedID = row.Category.SelectedID
	if err := ValidateCatalogIdentityRows([]CatalogRowIdentityRequest{row, duplicate}); err == nil {
		t.Fatal("cross-kind duplicate selected entity ID accepted")
	}
	requestType := reflect.TypeOf(CatalogEntityIdentityRequest{})
	for _, forbidden := range []string{"TenantID", "StoreID", "OutletID", "Proof", "AllocationUUID", "BindingHash", "BindingVersion"} {
		if _, ok := requestType.FieldByName(forbidden); ok {
			t.Fatalf("identity request exposes %s", forbidden)
		}
	}
	encoded, err := json.Marshal(row.Category)
	if err != nil || strings.Contains(string(encoded), "tenant") || strings.Contains(string(encoded), "proof") {
		t.Fatalf("request JSON exposes authority fields: %s (%v)", encoded, err)
	}
}

func TestCatalogIdentityRowsAllowSameKindReuseAndRejectCrossKindReuse(t *testing.T) {
	first := validCatalogIdentityRow()
	second := first
	second.BindingRowID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	second.Product.SelectedID = "99999999-9999-4999-8999-999999999999"
	second.Listing.SelectedID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	second.Stock.SelectedID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	// Reusing a category is valid: the same category may classify multiple
	// imported products. The request validator must scope duplicate protection
	// by entity kind, not by a global ID string.
	second.Category.SelectedID = first.Category.SelectedID
	if err := ValidateCatalogIdentityRows([]CatalogRowIdentityRequest{first, second}); err != nil {
		t.Fatalf("same-kind category reuse rejected: %v", err)
	}
	// A product/category ID collision is still invalid because IDs are not
	// interchangeable across the canonical entity tables.
	second = first
	second.BindingRowID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	second.Category.SelectedID = "99999999-9999-4999-8999-999999999999"
	second.Product.SelectedID = first.Category.SelectedID
	second.Listing.SelectedID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	second.Stock.SelectedID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	if err := ValidateCatalogIdentityRows([]CatalogRowIdentityRequest{first, second}); err == nil {
		t.Fatal("cross-kind entity ID reuse accepted")
	}
}

func TestCatalogIdentityStateHashesChangeOnPublishRelevantFacts(t *testing.T) {
	scope := CatalogScope{TenantID: identityTestTenant, StoreID: identityTestStore, OutletID: identityTestOutlet}
	category := CatalogCategory{Scope: scope, CategoryID: identityTestCat, Status: CategoryStatusActive}
	if CatalogCategoryStateHash(category) == CatalogCategoryStateHash(func() CatalogCategory { value := category; value.Status = CategoryStatusHidden; return value }()) {
		t.Fatal("category status drift was not hashed")
	}
	product := CatalogProduct{Scope: scope, ProductID: identityTestProd, CatalogKind: CatalogKindFreshProduce, ImageUploadID: "upload-1", Status: ProductStatusPublished}
	if CatalogProductStateHash(product) == CatalogProductStateHash(func() CatalogProduct { value := product; value.ImageUploadID = "upload-2"; return value }()) {
		t.Fatal("product image drift was not hashed")
	}
	listing := CatalogListing{Scope: scope, ListingID: identityTestList, ProductID: identityTestProd, CategoryID: identityTestCat, PrimaryImageState: PrimaryImageStateReady, Version: 1}
	if CatalogListingStateHash(listing) == CatalogListingStateHash(func() CatalogListing { value := listing; value.Version = 2; return value }()) {
		t.Fatal("listing version drift was not hashed")
	}
	stock := CatalogStockSnapshot{Scope: scope, StockSnapshotID: identityTestStock, ListingID: identityTestList, QuantityAvailable: "1.000", StockState: StockStateInStock, Version: 1}
	if CatalogStockStateHash(stock) == CatalogStockStateHash(func() CatalogStockSnapshot { value := stock; value.QuantityAvailable = "2.000"; return value }()) {
		t.Fatal("stock quantity drift was not hashed")
	}
}

func validCatalogIdentityRow() CatalogRowIdentityRequest {
	return CatalogRowIdentityRequest{
		BindingRowID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Category:     CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "44444444-4444-4444-8444-444444444444", RenameIntent: CatalogRenamePreserve},
		Product:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "55555555-5555-4555-8555-555555555555", RenameIntent: CatalogRenamePreserve},
		Listing:      CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "66666666-6666-4666-8666-666666666666", ExpectedVersion: 1, RenameIntent: CatalogRenameNotApplicable},
		Stock:        CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "88888888-8888-4888-8888-888888888888", ExpectedVersion: 1, RenameIntent: CatalogRenameNotApplicable},
	}
}
