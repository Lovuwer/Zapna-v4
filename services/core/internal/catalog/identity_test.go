package catalog

import (
	"strings"
	"testing"
)

func TestCatalogIdentityRequestContractRejectsMissingExplicitChoices(t *testing.T) {
	valid := validCatalogIdentityRow()
	cases := []CatalogRowIdentityRequest{
		valid,
		func() CatalogRowIdentityRequest { r := valid; r.Category.Disposition = ""; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Product.SelectedID = "not-a-uuid"; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Listing.RenameIntent = CatalogRenamePreserve; return r }(),
		func() CatalogRowIdentityRequest { r := valid; r.Stock.ExpectedVersion = 0; return r }(),
	}
	for index, row := range cases {
		err := ValidateCatalogIdentityRowRequest(row)
		if index == 0 && err != nil { t.Fatalf("valid row rejected: %v", err) }
		if index != 0 && err == nil { t.Fatalf("case %d accepted invalid identity request", index) }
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
	if err := ValidateCatalogIdentityRowRequest(row); err == nil { t.Fatal("rename without approved name accepted") }
}

func TestCatalogIdentityRelationshipValidationRejectsInferenceAndDuplicateIDs(t *testing.T) {
	row := validCatalogIdentityRow()
	row = validCatalogIdentityRow()
	rows := []CatalogRowIdentityRequest{row, row}
	if err := ValidateCatalogIdentityRows(rows); err == nil { t.Fatal("duplicate binding rows accepted") }
	resolved := CatalogIdentityResolution{BindingRowID: row.BindingRowID, CategoryID: row.Category.SelectedID, ProductID: row.Product.SelectedID, ListingID: row.Listing.SelectedID, StockID: row.Stock.SelectedID}
	resolved.Listing.ProductID = "different"
	if err := ValidateCatalogIdentityRelationships([]CatalogIdentityResolution{resolved}); err == nil { t.Fatal("relationship drift accepted") }
}

func TestCatalogIdentityStateHashIsDomainSeparatedAndCanonical(t *testing.T) {
	scope := CatalogScope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"}
	a := CatalogCategory{Scope: scope, CategoryID: "44444444-4444-4444-8444-444444444444", Status: CategoryStatusActive}
	b := a; b.CategoryID = "55555555-5555-4555-8555-555555555555"
	ha := CatalogCategoryStateHash(a)
	hb := CatalogCategoryStateHash(b)
	if ha == "" || !strings.HasPrefix(ha, "sha256:") || ha == hb { t.Fatalf("category hashes = %q and %q", ha, hb) }
}

func validCatalogIdentityRow() CatalogRowIdentityRequest {
	return CatalogRowIdentityRequest{
		BindingRowID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Category: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "44444444-4444-4444-8444-444444444444", RenameIntent: CatalogRenamePreserve},
		Product: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "55555555-5555-4555-8555-555555555555", RenameIntent: CatalogRenamePreserve},
		Listing: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "66666666-6666-4666-8666-666666666666", ExpectedVersion: 1, RenameIntent: CatalogRenameNotApplicable},
		Stock: CatalogEntityIdentityRequest{Disposition: CatalogIdentityExisting, SelectedID: "88888888-8888-4888-8888-888888888888", ExpectedVersion: 1, RenameIntent: CatalogRenameNotApplicable},
	}
}
