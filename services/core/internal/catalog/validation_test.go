package catalog

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestProblemsStableCodes(t *testing.T) {
	want := []ProblemCode{
		ProblemListingNotFound,
		ProblemListingNotPublished,
		ProblemPriceAboveMRP,
		ProblemStockUnavailable,
		ProblemStockUnknown,
		ProblemStaleVersion,
		ProblemWrongStoreOrOutlet,
		ProblemPublishNotApproved,
		ProblemFeatureDisabled,
	}
	wantStrings := []string{
		"catalog.listing_not_found",
		"catalog.listing_not_published",
		"catalog.price_above_mrp",
		"catalog.stock_unavailable",
		"catalog.stock_unknown",
		"catalog.stale_version",
		"catalog.wrong_store_or_outlet",
		"catalog.publish_not_approved",
		"catalog.feature_disabled",
	}
	got := ProblemCodes()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProblemCodes() = %#v, want %#v", got, want)
	}
	for i, code := range got {
		if string(code) != wantStrings[i] {
			t.Fatalf("problem code %d = %q, want %q", i, code, wantStrings[i])
		}
	}
}

func TestValidationStatusSetsMatchSpec(t *testing.T) {
	assertStrings(t, "store statuses", storeStatuses(), []string{"setup", "active", "paused", "closed"})
	assertStrings(t, "outlet statuses", outletStatuses(), []string{"setup", "active", "paused", "closed"})
	assertStrings(t, "category statuses", categoryStatuses(), []string{"active", "hidden"})
	assertStrings(t, "product statuses", productStatuses(), []string{"draft", "published", "hidden", "archived"})
	assertStrings(t, "listing statuses", listingStatuses(), []string{"draft", "published", "hidden", "out_of_stock", "archived"})
	assertStrings(t, "stock states", stockStates(), []string{"unknown", "in_stock", "low_stock", "out_of_stock", "paused"})
}

func TestValidationListingStateMachineAndCheckoutPublication(t *testing.T) {
	validTransitions := []struct {
		from ListingStatus
		to   ListingStatus
	}{
		{ListingStatusDraft, ListingStatusPublished},
		{ListingStatusPublished, ListingStatusHidden},
		{ListingStatusHidden, ListingStatusPublished},
		{ListingStatusPublished, ListingStatusOutOfStock},
		{ListingStatusPublished, ListingStatusArchived},
	}
	for _, transition := range validTransitions {
		if !CanTransitionListing(transition.from, transition.to) {
			t.Fatalf("CanTransitionListing(%q, %q) = false, want true", transition.from, transition.to)
		}
	}
	for _, transition := range []struct {
		from ListingStatus
		to   ListingStatus
	}{
		{ListingStatusArchived, ListingStatusPublished},
		{ListingStatusOutOfStock, ListingStatusHidden},
		{ListingStatusDraft, ListingStatusHidden},
	} {
		if CanTransitionListing(transition.from, transition.to) {
			t.Fatalf("CanTransitionListing(%q, %q) = true, want false", transition.from, transition.to)
		}
	}

	ctx := publishedFixture()
	ctx.Listing.Status = ListingStatusHidden
	result := ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
		Context:           ctx,
		RequestedQuantity: "1.000",
	})
	assertProblem(t, result, ProblemListingNotPublished)
}

func TestValidationStockStateMachineAndCheckoutStockRejections(t *testing.T) {
	for _, transition := range []struct {
		from StockState
		to   StockState
	}{
		{StockStateUnknown, StockStateInStock},
		{StockStateInStock, StockStateLowStock},
		{StockStateLowStock, StockStateOutOfStock},
		{StockStateInStock, StockStatePaused},
	} {
		if !CanTransitionStock(transition.from, transition.to) {
			t.Fatalf("CanTransitionStock(%q, %q) = false, want true", transition.from, transition.to)
		}
	}
	for _, transition := range []struct {
		from StockState
		to   StockState
	}{
		{StockStatePaused, StockStateInStock},
		{StockStateOutOfStock, StockStateLowStock},
	} {
		if CanTransitionStock(transition.from, transition.to) {
			t.Fatalf("CanTransitionStock(%q, %q) = true, want false", transition.from, transition.to)
		}
	}

	for _, tt := range []struct {
		state StockState
		want  ProblemCode
	}{
		{StockStateUnknown, ProblemStockUnknown},
		{StockStateOutOfStock, ProblemStockUnavailable},
		{StockStatePaused, ProblemStockUnavailable},
	} {
		ctx := publishedFixture()
		ctx.Stock.StockState = tt.state
		result := ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
			Context:           ctx,
			RequestedQuantity: "1.000",
		})
		assertProblem(t, result, tt.want)
	}
}

func TestValidationPublishedListingRequirements(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
		want   ProblemCode
	}{
		{name: "missing category", mutate: func(f *CatalogFixture) { f.Listing.CategoryID = "" }, want: ProblemListingNotPublished},
		{name: "missing selling price", mutate: func(f *CatalogFixture) { f.Listing.SellingPricePaise = nil }, want: ProblemListingNotPublished},
		{name: "price above mrp", mutate: func(f *CatalogFixture) {
			f.Listing.MRPpaise = paisePtr(1000)
			f.Listing.SellingPricePaise = paisePtr(1001)
		}, want: ProblemPriceAboveMRP},
		{name: "wrong product scope", mutate: func(f *CatalogFixture) { f.Product.Scope.StoreID = testOtherStoreID }, want: ProblemWrongStoreOrOutlet},
		{name: "wrong category scope", mutate: func(f *CatalogFixture) { f.Category.Scope.OutletID = testOtherOutletID }, want: ProblemWrongStoreOrOutlet},
		{name: "wrong stock scope", mutate: func(f *CatalogFixture) { f.Stock.Scope.TenantID = testOtherTenantID }, want: ProblemWrongStoreOrOutlet},
		{name: "missing lineage", mutate: func(f *CatalogFixture) { f.Listing.SourceImportRunID = "" }, want: ProblemPublishNotApproved},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			tt.mutate(&fixture)
			result := ValidatePublishInput(fixture)
			assertProblem(t, result, tt.want)
		})
	}

	fixture := publishedFixture()
	result := ValidatePublishInput(fixture)
	if !result.OK() {
		t.Fatalf("ValidatePublishInput valid fixture = %#v, want OK", result)
	}
}

func TestValidationPublishCompatibility(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*CatalogPublicationEligibilityInput)
		wantValid bool
	}{
		{name: "ready image", wantValid: true},
		{name: "fresh produce ready image", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Product.CatalogKind = CatalogKindFreshProduce
			input.Fixture.Listing.MRPpaise = nil
		}, wantValid: true},
		{name: "pending non-orderable", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Listing.PrimaryImageState = PrimaryImageStatePending
			input.Fixture.Listing.IsOrderable = false
			input.ImageReadiness = ImageReadiness{
				Ready:  false,
				Reason: ImageReadinessProcessingIncomplete,
			}
		}, wantValid: true},
		{name: "blocked non-orderable", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Listing.PrimaryImageState = PrimaryImageStateBlocked
			input.Fixture.Listing.IsOrderable = false
			input.ImageReadiness = ImageReadiness{
				Ready:  false,
				Reason: ImageReadinessQuarantined,
			}
		}, wantValid: true},
		{name: "blank catalog kind", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Product.CatalogKind = ""
		}},
		{name: "invalid catalog kind", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Product.CatalogKind = CatalogKind("fresh_produce_sheet")
		}},
		{name: "blank image state", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Listing.PrimaryImageState = ""
		}},
		{name: "invalid image state", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Listing.PrimaryImageState = PrimaryImageState("clean")
		}},
		{name: "pending orderable", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Listing.PrimaryImageState = PrimaryImageStatePending
		}},
		{name: "blocked orderable", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Listing.PrimaryImageState = PrimaryImageStateBlocked
		}},
		{name: "ready missing upload", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.Fixture.Product.ImageUploadID = ""
		}},
		{name: "ready without server readiness", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.ImageReadiness = ImageReadiness{
				Ready:  false,
				Reason: ImageReadinessVariantMissing,
			}
		}},
		{name: "contradictory ready reason", mutate: func(input *CatalogPublicationEligibilityInput) {
			input.ImageReadiness = ImageReadiness{
				Ready:  true,
				Reason: ImageReadinessNotFound,
			}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := readyEligibilityInput(publishedFixture())
			if tt.mutate != nil {
				tt.mutate(&input)
			}
			result := ValidatePublishCompatibility(input)
			if result.OK() != tt.wantValid {
				t.Fatalf("ValidatePublishCompatibility() = %#v, want valid=%t", result, tt.wantValid)
			}
		})
	}
}

func TestValidationCheckoutCompatibilityFailsClosedBeforeStockAndVersion(t *testing.T) {
	fixture := publishedFixture()
	fixture.Listing.PrimaryImageState = PrimaryImageStateBlocked
	fixture.Listing.IsOrderable = false
	fixture.Stock.StockState = StockStateUnknown

	result := ValidateCheckoutCompatibility(CatalogPublicationEligibilityInput{
		Fixture: fixture,
		ImageReadiness: ImageReadiness{
			Ready:  false,
			Reason: ImageReadinessQuarantined,
		},
	})
	assertProblem(t, result, ProblemListingNotPublished)
	if len(result.Issues) != 1 ||
		result.Issues[0].Field != "primary_image_state" ||
		result.Issues[0].ReasonCode != "primary_image_not_ready" {
		t.Fatalf("checkout compatibility issue = %#v, want bounded image rejection", result.Issues)
	}
}

func TestValidationPublishStaticCompatibility(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
		ok     bool
	}{
		{name: "ready image is statically valid", ok: true},
		{name: "pending non-orderable is statically valid", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageStatePending
			f.Listing.IsOrderable = false
		}, ok: true},
		{name: "blocked non-orderable is statically valid", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageStateBlocked
			f.Listing.IsOrderable = false
		}, ok: true},
		{name: "blank catalog kind", mutate: func(f *CatalogFixture) {
			f.Product.CatalogKind = ""
		}},
		{name: "unknown catalog kind", mutate: func(f *CatalogFixture) {
			f.Product.CatalogKind = CatalogKind("stock_sheet")
		}},
		{name: "blank image state", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = ""
		}},
		{name: "unknown image state", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageState("clean")
		}},
		{name: "pending orderable", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageStatePending
		}},
		{name: "blocked orderable", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageStateBlocked
		}},
		{name: "ready without image ID", mutate: func(f *CatalogFixture) {
			f.Product.ImageUploadID = ""
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			if tt.mutate != nil {
				tt.mutate(&fixture)
			}
			result := validateStaticCompatibility(fixture)
			if result.OK() != tt.ok {
				t.Fatalf("validateStaticCompatibility() = %#v, want OK=%t", result, tt.ok)
			}
		})
	}
}

func TestValidationCheckoutCompatibilityMatrix(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
		ok     bool
	}{
		{name: "ready orderable", ok: true},
		{name: "ready non-orderable", mutate: func(f *CatalogFixture) {
			f.Listing.IsOrderable = false
		}},
		{name: "blank catalog kind", mutate: func(f *CatalogFixture) {
			f.Product.CatalogKind = ""
		}},
		{name: "blank image state", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = ""
		}},
		{name: "pending non-orderable", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageStatePending
			f.Listing.IsOrderable = false
		}},
		{name: "blocked non-orderable", mutate: func(f *CatalogFixture) {
			f.Listing.PrimaryImageState = PrimaryImageStateBlocked
			f.Listing.IsOrderable = false
		}},
		{name: "ready without image ID", mutate: func(f *CatalogFixture) {
			f.Product.ImageUploadID = ""
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			if tt.mutate != nil {
				tt.mutate(&fixture)
			}
			result := ValidateCheckoutCompatibility(readyEligibilityInput(fixture))
			if result.OK() != tt.ok {
				t.Fatalf("ValidateCheckoutCompatibility() = %#v, want OK=%t", result, tt.ok)
			}
		})
	}
}

func TestValidationRejectsMissingPublishedLineageForReadsAndCheckout(t *testing.T) {
	tests := []struct {
		name            string
		mutate          func(*CatalogFixture)
		checkoutProblem ProblemCode
	}{
		{name: "missing listing lineage", mutate: func(f *CatalogFixture) {
			f.Listing.SourceImportRunID = ""
		}, checkoutProblem: ProblemListingNotPublished},
		{name: "missing stock lineage", mutate: func(f *CatalogFixture) {
			f.Stock.SourceImportRunID = ""
		}, checkoutProblem: ProblemStockUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			tt.mutate(&fixture)

			assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemPublishNotApproved)
			assertProblem(t, ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
				Context:           fixture,
				RequestedQuantity: "1.000",
			}), tt.checkoutProblem)
		})
	}
}

func TestValidationRejectsBlankOperationalScope(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
	}{
		{name: "blank store", mutate: func(f *CatalogFixture) {
			setScope(f, CatalogScope{TenantID: testTenantID, StoreID: "", OutletID: testOutletID})
		}},
		{name: "blank outlet", mutate: func(f *CatalogFixture) {
			setScope(f, CatalogScope{TenantID: testTenantID, StoreID: testStoreID, OutletID: ""})
		}},
		{name: "whitespace store", mutate: func(f *CatalogFixture) {
			setScope(f, CatalogScope{TenantID: testTenantID, StoreID: "   ", OutletID: testOutletID})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			tt.mutate(&fixture)

			assertProblem(t, ValidatePublishInput(fixture), ProblemWrongStoreOrOutlet)
			assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemWrongStoreOrOutlet)
			assertProblem(t, ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
				Context:           fixture,
				RequestedQuantity: "1.000",
			}), ProblemWrongStoreOrOutlet)
		})
	}
}

func TestValidationRejectsInvalidPublishedMoneyForReadsAndCheckout(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
	}{
		{name: "negative selling price", mutate: func(f *CatalogFixture) {
			f.Listing.SellingPricePaise = paisePtr(-1)
			f.Listing.MRPpaise = paisePtr(1000)
		}},
		{name: "negative mrp", mutate: func(f *CatalogFixture) {
			f.Listing.SellingPricePaise = paisePtr(0)
			f.Listing.MRPpaise = paisePtr(-1)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			tt.mutate(&fixture)

			assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemPriceAboveMRP)
			assertProblem(t, ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
				Context:           fixture,
				RequestedQuantity: "1.000",
			}), ProblemPriceAboveMRP)
		})
	}
}

func TestValidationRejectsWrongRecordLinkage(t *testing.T) {
	t.Run("wrong product link", func(t *testing.T) {
		fixture := publishedFixture()
		fixture.Listing.ProductID = "product-other"

		assertProblem(t, ValidatePublishInput(fixture), ProblemListingNotPublished)
		assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemListingNotPublished)
		assertProblem(t, ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
			Context:           fixture,
			RequestedQuantity: "1.000",
		}), ProblemListingNotPublished)
	})

	t.Run("wrong category link", func(t *testing.T) {
		fixture := publishedFixture()
		fixture.Listing.CategoryID = "category-other"

		assertProblem(t, ValidatePublishInput(fixture), ProblemListingNotPublished)
		assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemListingNotPublished)
		assertProblem(t, ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
			Context:           fixture,
			RequestedQuantity: "1.000",
		}), ProblemListingNotPublished)
	})

	t.Run("wrong stock link", func(t *testing.T) {
		fixture := publishedFixture()
		fixture.Stock.ListingID = "listing-other"

		assertProblem(t, ValidatePublishInput(fixture), ProblemStockUnavailable)
		assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemStockUnavailable)
		assertProblem(t, ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
			Context:           fixture,
			RequestedQuantity: "1.000",
		}), ProblemStockUnavailable)
	})
}

func TestValidationPublishedReadsRejectWrongStockScope(t *testing.T) {
	fixture := publishedFixture()
	fixture.Stock.Scope.OutletID = testOtherOutletID

	assertProblem(t, ValidatePublishedReadEligibility(fixture), ProblemWrongStoreOrOutlet)
}

func TestValidationRejectsMalformedStateAndReadStockValues(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
		want   ProblemCode
	}{
		{name: "unknown listing status", mutate: func(f *CatalogFixture) {
			f.Listing.Status = ListingStatus("published ")
		}, want: ProblemListingNotPublished},
		{name: "unknown stock state", mutate: func(f *CatalogFixture) {
			f.Stock.StockState = StockState("in_stock ")
		}, want: ProblemStockUnavailable},
		{name: "malformed read stock quantity", mutate: func(f *CatalogFixture) {
			f.Stock.QuantityAvailable = "4.00"
		}, want: ProblemStockUnavailable},
		{name: "space padded read stock quantity", mutate: func(f *CatalogFixture) {
			f.Stock.QuantityAvailable = " 4.000"
		}, want: ProblemStockUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			tt.mutate(&fixture)

			assertProblem(t, ValidatePublishInput(fixture), tt.want)
			assertProblem(t, ValidatePublishedReadEligibility(fixture), tt.want)
		})
	}
}

func TestValidationOperatorVisibilityActionsMatchSpec(t *testing.T) {
	published := publishedFixture().Listing
	hidden := published
	hidden.Status = ListingStatusHidden
	hidden.IsOrderable = false
	for _, request := range []VisibilityActionRequest{
		{
			Listing:         published,
			Action:          VisibilityActionHide,
			TargetStatus:    ListingStatusHidden,
			TargetOrderable: false,
		},
		{
			Listing:         hidden,
			Action:          VisibilityActionUnhide,
			TargetStatus:    ListingStatusPublished,
			TargetOrderable: true,
		},
		{
			Listing:         published,
			Action:          VisibilityActionPause,
			TargetStatus:    ListingStatusPublished,
			TargetOrderable: false,
		},
	} {
		if result := ValidateOperatorVisibilityAction(request); !result.OK() {
			t.Fatalf("ValidateOperatorVisibilityAction(%#v) = %#v, want OK", request, result)
		}
	}

	paused := published
	paused.IsOrderable = false
	result := ValidateOperatorVisibilityAction(VisibilityActionRequest{
		Listing:         paused,
		Action:          VisibilityAction("resume"),
		TargetStatus:    ListingStatusPublished,
		TargetOrderable: true,
	})
	assertProblem(t, result, ProblemListingNotPublished)
}

func TestValidationOperatorVisibilityRejectsUnscopedListing(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogListing)
		want   ProblemCode
	}{
		{name: "blank scope", mutate: func(listing *CatalogListing) {
			listing.Scope = CatalogScope{}
		}, want: ProblemWrongStoreOrOutlet},
		{name: "missing listing id", mutate: func(listing *CatalogListing) {
			listing.ListingID = ""
		}, want: ProblemListingNotFound},
		{name: "missing publish lineage", mutate: func(listing *CatalogListing) {
			listing.SourceImportRunID = ""
		}, want: ProblemPublishNotApproved},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listing := publishedFixture().Listing
			tt.mutate(&listing)

			result := ValidateOperatorVisibilityAction(VisibilityActionRequest{
				Listing:         listing,
				Action:          VisibilityActionHide,
				TargetStatus:    ListingStatusHidden,
				TargetOrderable: false,
			})
			assertProblem(t, result, tt.want)
		})
	}
}

func TestValidationCheckoutRequiresOrderableListingVersionAndEnoughStock(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture, *CheckoutSnapshotRequest)
		want   ProblemCode
	}{
		{name: "not orderable", mutate: func(f *CatalogFixture, _ *CheckoutSnapshotRequest) { f.Listing.IsOrderable = false }, want: ProblemListingNotPublished},
		{name: "stale listing version", mutate: func(_ *CatalogFixture, request *CheckoutSnapshotRequest) { request.ExpectedListingVersion = 41 }, want: ProblemStaleVersion},
		{name: "stale stock version", mutate: func(_ *CatalogFixture, request *CheckoutSnapshotRequest) { request.ExpectedStockVersion = 6 }, want: ProblemStaleVersion},
		{name: "too much quantity", mutate: func(_ *CatalogFixture, request *CheckoutSnapshotRequest) { request.RequestedQuantity = "5.001" }, want: ProblemStockUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			request := CheckoutSnapshotRequest{
				Context:                fixture,
				RequestedQuantity:      "1.000",
				ExpectedListingVersion: fixture.Listing.Version,
			}
			tt.mutate(&fixture, &request)
			request.Context = fixture
			result := ValidateCheckoutSnapshotEligibility(request)
			assertProblem(t, result, tt.want)
		})
	}
}

func TestValidationPaiseDiscipline(t *testing.T) {
	for _, value := range []any{int64(0), int64(9900), "12000"} {
		if _, err := ParsePaise(value); err != nil {
			t.Fatalf("ParsePaise(%#v) returned error: %v", value, err)
		}
	}
	for _, value := range []any{int64(-1), "-1", "99.00", float64(9900), float32(9900)} {
		if _, err := ParsePaise(value); err == nil {
			t.Fatalf("ParsePaise(%#v) succeeded, want rejection", value)
		}
	}
}

func TestValidationQuantityDisciplineAndDeterministicCompare(t *testing.T) {
	available, err := ParseQuantity("4.000")
	if err != nil {
		t.Fatalf("ParseQuantity(4.000) returned error: %v", err)
	}
	requested, err := ParseQuantity("3.125")
	if err != nil {
		t.Fatalf("ParseQuantity(3.125) returned error: %v", err)
	}
	if !available.AtLeast(requested) {
		t.Fatalf("available quantity should satisfy requested quantity")
	}
	for _, value := range []any{"4", int64(4), int(4), "0"} {
		if _, err := ParseQuantity(value); err != nil {
			t.Fatalf("ParseQuantity(%#v) returned error: %v", value, err)
		}
	}
	for _, value := range []any{"4.0", "4.00", "04.000", " 4.000", "4.000 ", " 4", "-1", "-1.000", "1.0000", int64(-1), float64(1), float32(1)} {
		if _, err := ParseQuantity(value); err == nil {
			t.Fatalf("ParseQuantity(%#v) succeeded, want rejection", value)
		}
	}
}

func TestValidationQuantityRejectsMilliUnitOverflow(t *testing.T) {
	if _, err := ParseQuantity("9223372036854775.807"); err != nil {
		t.Fatalf("ParseQuantity(max safe decimal) returned error: %v", err)
	}
	for _, value := range []any{
		"9223372036854775.808",
		"9223372036854775.999",
		"9223372036854776",
		int64(9223372036854776),
	} {
		if _, err := ParseQuantity(value); err == nil {
			t.Fatalf("ParseQuantity(%#v) succeeded, want overflow rejection", value)
		}
	}
}

func TestValidationIntegerQuantitiesFlowThroughPublishAndCheckout(t *testing.T) {
	fixture := publishedFixture()
	fixture.Stock.QuantityAvailable = "4"
	if result := ValidatePublishInput(fixture); !result.OK() {
		t.Fatalf("ValidatePublishInput(integer quantity) = %#v, want OK", result)
	}

	result := ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
		Context:           fixture,
		RequestedQuantity: "3",
	})
	if !result.OK() {
		t.Fatalf("ValidateCheckoutSnapshotEligibility(integer quantity) = %#v, want OK", result)
	}
}

func TestValidationDuplicateIdentityWarningsStayScoped(t *testing.T) {
	candidate := ProductIdentity{
		Scope:     primaryScope(),
		ProductID: testProductID,
		Barcode:   "8900000000000",
		LocalSKU:  "SKU-001",
	}
	existing := []ProductIdentity{
		{Scope: primaryScope(), ProductID: "product-002", Barcode: "8900000000000"},
		{Scope: primaryScope(), ProductID: "product-003", LocalSKU: "SKU-001"},
		{Scope: CatalogScope{TenantID: testTenantID, StoreID: testStoreID, OutletID: testOtherOutletID}, ProductID: "product-004", Barcode: "8900000000000", LocalSKU: "SKU-001"},
		{Scope: CatalogScope{TenantID: testOtherTenantID, StoreID: testStoreID, OutletID: testOutletID}, ProductID: "product-005", Barcode: "8900000000000", LocalSKU: "SKU-001"},
	}
	warnings := DuplicateIdentityWarnings(candidate, existing)
	assertWarnings(t, warnings, []WarningCode{WarningDuplicateBarcode, WarningDuplicateLocalSKU})
	for _, warning := range warnings {
		if strings.Contains(warning.Detail, candidate.Barcode) || strings.Contains(warning.Detail, candidate.LocalSKU) {
			t.Fatalf("warning detail leaked raw identity value: %#v", warning)
		}
	}
}

func TestValidationSourceAuthorityDeniesNonAuthoritativeInputs(t *testing.T) {
	for _, source := range []SourceAuthorityKind{
		SourceAuthorityUploadFile,
		SourceAuthorityStagedRow,
		SourceAuthorityAISuggestion,
		SourceAuthoritySearchProjection,
		SourceAuthorityPOSFile,
		SourceAuthorityClientCache,
	} {
		result := ValidateSourceAuthority(SourceAuthorityInput{
			Kind:        source,
			Intent:      SourceIntentCheckout,
			Approved:    false,
			SafeRef:     "listing:listing-001",
			ApproverRef: "",
		})
		assertProblem(t, result, ProblemListingNotPublished)
	}

	result := ValidateSourceAuthority(SourceAuthorityInput{
		Kind:        SourceAuthorityApprovedV2025Apply,
		Intent:      SourceIntentPublishApply,
		Approved:    true,
		SafeRef:     "import_run:import-001",
		ApproverRef: "approval:approval-001",
	})
	if !result.OK() {
		t.Fatalf("approved V2-025 apply source = %#v, want OK", result)
	}

	result = ValidateSourceAuthority(SourceAuthorityInput{
		Kind:    SourceAuthorityApprovedV2025Apply,
		Intent:  SourceIntentPublishApply,
		SafeRef: "import_run:import-001",
	})
	assertProblem(t, result, ProblemPublishNotApproved)
}

func TestValidationSourceAuthorityRejectsUnsafeRefs(t *testing.T) {
	tests := []SourceAuthorityInput{
		{Kind: SourceAuthorityZapnaPublishedCatalog, Intent: SourceIntentCheckout},
		{Kind: SourceAuthorityZapnaPublishedCatalog, Intent: SourceIntentCheckout, SafeRef: "listing:raw.csv"},
		{Kind: SourceAuthorityZapnaPublishedCatalog, Intent: SourceIntentCheckout, SafeRef: "upload:upload-001"},
		{Kind: SourceAuthorityApprovedV2025Apply, Intent: SourceIntentPublishApply, Approved: true, SafeRef: "listing:listing-001", ApproverRef: "approval:approval-001"},
		{Kind: SourceAuthorityApprovedV2025Apply, Intent: SourceIntentPublishApply, Approved: true, SafeRef: "import_run:provider-token", ApproverRef: "approval:approval-001"},
		{Kind: SourceAuthorityApprovedV2025Apply, Intent: SourceIntentPublishApply, Approved: true, SafeRef: "import_run:import-001", ApproverRef: "listing:approval-001"},
		{Kind: SourceAuthorityApprovedV2025Apply, Intent: SourceIntentPublishApply, Approved: true, SafeRef: "import_run:import-001", ApproverRef: "approval:customer-token"},
		{Kind: SourceAuthorityApprovedV2025Apply, Intent: SourceIntentPublishApply, Approved: true, SafeRef: "import_run:import-001", ApproverRef: "approval:scan_clean_report.json"},
		{Kind: SourceAuthorityApprovedV2025Apply, Intent: SourceIntentPublishApply, Approved: true, SafeRef: "import_run:import.001", ApproverRef: "approval:approval-001"},
	}
	for _, input := range tests {
		result := ValidateSourceAuthority(input)
		if result.OK() {
			t.Fatalf("ValidateSourceAuthority(%#v) = OK, want unsafe ref rejection", input)
		}
	}
}

func TestValidationOutputIsPrivacySafe(t *testing.T) {
	result := ValidateSourceAuthority(SourceAuthorityInput{
		Kind:    SourceAuthorityUploadFile,
		Intent:  SourceIntentCheckout,
		SafeRef: "listing:listing-001",
	})
	assertProblem(t, result, ProblemListingNotPublished)
	for _, issue := range result.Issues {
		text := issue.Error()
		for _, forbidden := range []string{"8900000000000", "SKU-001", "pii_marker", "contact_marker", "https://", "s3://", "raw_prompt", "provider_payload"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("validation issue %q leaked forbidden fragment %q", text, forbidden)
			}
		}
	}
}

func TestValidationDoesNotExposeForbiddenPhaseOneBehavior(t *testing.T) {
	forbidden := []string{
		"global_dedup",
		"global_merge",
		"marketplace_moderation",
		"pos_authority",
		"erp_authority",
		"ai_direct_publish",
		"search_authority",
		"order_lifecycle",
		"payment",
		"picker",
		"rider",
	}
	for _, term := range catalogDomainTerms() {
		for _, blocked := range forbidden {
			if strings.EqualFold(term, blocked) {
				t.Fatalf("PublicCatalogDomainTerms exposed forbidden behavior %q", term)
			}
		}
	}
}

func assertProblem(t *testing.T, result ValidationResult, want ProblemCode) {
	t.Helper()
	if result.OK() {
		t.Fatalf("ValidationResult OK, want problem %s", want)
	}
	for _, issue := range result.Issues {
		if errors.Is(issue, want) {
			return
		}
	}
	t.Fatalf("ValidationResult issues = %#v, want problem %s", result.Issues, want)
}

func assertWarnings(t *testing.T, warnings []Warning, want []WarningCode) {
	t.Helper()
	got := make([]WarningCode, 0, len(warnings))
	for _, warning := range warnings {
		got = append(got, warning.Code)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("warnings = %#v, want codes %#v", warnings, want)
	}
}

func assertStrings[T ~string](t *testing.T, label string, values []T, want []string) {
	t.Helper()
	got := make([]string, 0, len(values))
	for _, value := range values {
		got = append(got, string(value))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %#v, want %#v", label, got, want)
	}
}

func paisePtr(value Paise) *Paise {
	return &value
}

func setScope(fixture *CatalogFixture, scope CatalogScope) {
	fixture.Category.Scope = scope
	fixture.Product.Scope = scope
	fixture.Listing.Scope = scope
	fixture.Stock.Scope = scope
}
