package catalogimport

import (
	"testing"
	"time"

	"github.com/zapna/core/internal/catalog"
)

func TestPrimaryImagePendingActiveImportPublishesNonOrderableIntent(t *testing.T) {
	candidate := NormalizedCandidate{Fields: map[CandidateField]string{
		CandidateFieldProductName:       "Pilot Rice",
		CandidateFieldItemCode:          "RICE-001",
		CandidateFieldCategoryHint:      "Staples",
		CandidateFieldPackSize:          "1 kg",
		CandidateFieldUnitOfMeasure:     "kg",
		CandidateFieldSellingPricePaise: "9900",
		CandidateFieldStockQuantity:     "8.000",
		CandidateFieldCatalogKind:       string(catalog.CatalogKindPackaged),
		CandidateFieldPrimaryImageState: string(catalog.PrimaryImageStatePending),
		CandidateFieldActive:            "true",
	}}
	binding := CatalogIdentityBinding{
		BindingID:       "11111111-1111-4111-8111-111111111111",
		ApprovedRowHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Category:        CatalogEntityBinding{EntityID: "22222222-2222-4222-8222-222222222222"},
		Product:         CatalogEntityBinding{EntityID: "33333333-3333-4333-8333-333333333333"},
		Listing:         CatalogEntityBinding{EntityID: "44444444-4444-4444-8444-444444444444"},
		Stock:           CatalogEntityBinding{EntityID: "55555555-5555-4555-8555-555555555555"},
	}

	row, err := buildPublishRow(
		"66666666-6666-4666-8666-666666666666",
		binding,
		candidate,
		ObservationProvenance{NormalizedAt: time.Date(2026, 8, 12, 4, 0, 0, 0, time.UTC)},
	)
	if err != nil {
		t.Fatalf("buildPublishRow: %v", err)
	}
	if row.Listing.Status != string(catalog.ListingStatusPublished) {
		t.Fatalf("status = %q, want published intent", row.Listing.Status)
	}
	if row.Listing.IsOrderable {
		t.Fatal("image-pending listing must not be orderable")
	}
	if row.Compatibility.PrimaryImageState != catalog.PrimaryImageStatePending {
		t.Fatalf("image state = %q", row.Compatibility.PrimaryImageState)
	}
}
