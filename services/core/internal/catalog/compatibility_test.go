package catalog

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCatalogKindClosedSetAndInventoryIsolation(t *testing.T) {
	for _, kind := range []CatalogKind{CatalogKindPackaged, CatalogKindFreshProduce} {
		if !kind.Valid() {
			t.Fatalf("CatalogKind(%q).Valid() = false, want true", kind)
		}
	}
	for _, kind := range []CatalogKind{
		"",
		"Packaged",
		"packaged ",
		" fresh_produce",
		"stock_sheet",
		"fresh_produce_sheet",
		"image",
	} {
		if kind.Valid() {
			t.Fatalf("CatalogKind(%q).Valid() = true, want false", kind)
		}
	}

	want := []CatalogKind{CatalogKindPackaged, CatalogKindFreshProduce}
	got := CatalogKinds()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CatalogKinds() = %#v, want %#v", got, want)
	}
	got[0] = CatalogKind("mutated")
	if fresh := CatalogKinds(); !reflect.DeepEqual(fresh, want) {
		t.Fatalf("CatalogKinds() returned mutable shared state: %#v", fresh)
	}
}

func TestPrimaryImageStateClosedSetAndInventoryIsolation(t *testing.T) {
	for _, state := range []PrimaryImageState{
		PrimaryImageStatePending,
		PrimaryImageStateReady,
		PrimaryImageStateBlocked,
	} {
		if !state.Valid() {
			t.Fatalf("PrimaryImageState(%q).Valid() = false, want true", state)
		}
	}
	for _, state := range []PrimaryImageState{
		"",
		"Ready",
		"ready ",
		" blocked",
		"clean",
		"image",
		"uploaded",
	} {
		if state.Valid() {
			t.Fatalf("PrimaryImageState(%q).Valid() = true, want false", state)
		}
	}

	want := []PrimaryImageState{
		PrimaryImageStatePending,
		PrimaryImageStateReady,
		PrimaryImageStateBlocked,
	}
	got := PrimaryImageStates()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PrimaryImageStates() = %#v, want %#v", got, want)
	}
	got[0] = PrimaryImageState("mutated")
	if fresh := PrimaryImageStates(); !reflect.DeepEqual(fresh, want) {
		t.Fatalf("PrimaryImageStates() returned mutable shared state: %#v", fresh)
	}
}

func TestPrimaryImageFactsAreExplicitInFixture(t *testing.T) {
	fixture := publishedFixture()
	if fixture.Product.CatalogKind != CatalogKindPackaged {
		t.Fatalf("fixture catalog kind = %q, want explicit packaged", fixture.Product.CatalogKind)
	}
	if fixture.Product.ImageUploadID != testImageUploadID {
		t.Fatalf("fixture image upload = %q, want explicit safe fixture ID", fixture.Product.ImageUploadID)
	}
	if fixture.Listing.PrimaryImageState != PrimaryImageStateReady {
		t.Fatalf("fixture image state = %q, want explicit ready", fixture.Listing.PrimaryImageState)
	}

	zero := CatalogFixture{}
	if fixture.Product.CatalogKind == zero.Product.CatalogKind ||
		fixture.Listing.PrimaryImageState == zero.Listing.PrimaryImageState {
		t.Fatal("fixture compatibility facts must not rely on zero-value defaults")
	}
}

func TestCatalogPublicationEligibilityImageMatrix(t *testing.T) {
	kinds := []CatalogKind{CatalogKindPackaged, CatalogKindFreshProduce}
	states := []PrimaryImageState{
		PrimaryImageStatePending,
		PrimaryImageStateReady,
		PrimaryImageStateBlocked,
	}
	uploadIDs := []string{"", testImageUploadID}
	readiness := []ImageReadiness{
		{Ready: false, Reason: ImageReadinessNotFound},
		{Ready: true, Reason: ImageReadinessReady},
	}
	orderability := []bool{false, true}

	for _, kind := range kinds {
		for _, state := range states {
			for _, uploadID := range uploadIDs {
				for _, imageReadiness := range readiness {
					for _, orderable := range orderability {
						fixture := publishedFixture()
						fixture.Product.CatalogKind = kind
						fixture.Product.ImageUploadID = uploadID
						fixture.Listing.PrimaryImageState = state
						fixture.Listing.IsOrderable = orderable

						result := CatalogPublicationEligibility(CatalogPublicationEligibilityInput{
							Fixture:        fixture,
							ImageReadiness: imageReadiness,
						})
						wantEligible := state == PrimaryImageStateReady &&
							uploadID != "" &&
							imageReadiness.Ready &&
							imageReadiness.Reason == ImageReadinessReady
						if result.OK() != wantEligible {
							t.Fatalf(
								"kind=%q state=%q upload=%t ready=%t orderable=%t eligibility=%#v, want eligible=%t",
								kind,
								state,
								uploadID != "",
								imageReadiness.Ready,
								orderable,
								result,
								wantEligible,
							)
						}
					}
				}
			}
		}
	}
}

func TestCatalogPublicationEligibilityRequiresPublishedDependencies(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CatalogFixture)
	}{
		{name: "draft product", mutate: func(f *CatalogFixture) {
			f.Product.Status = ProductStatusDraft
		}},
		{name: "hidden product", mutate: func(f *CatalogFixture) {
			f.Product.Status = ProductStatusHidden
		}},
		{name: "archived product", mutate: func(f *CatalogFixture) {
			f.Product.Status = ProductStatusArchived
		}},
		{name: "draft listing", mutate: func(f *CatalogFixture) {
			f.Listing.Status = ListingStatusDraft
		}},
		{name: "hidden listing", mutate: func(f *CatalogFixture) {
			f.Listing.Status = ListingStatusHidden
		}},
		{name: "out-of-stock listing", mutate: func(f *CatalogFixture) {
			f.Listing.Status = ListingStatusOutOfStock
		}},
		{name: "archived listing", mutate: func(f *CatalogFixture) {
			f.Listing.Status = ListingStatusArchived
		}},
		{name: "hidden category", mutate: func(f *CatalogFixture) {
			f.Category.Status = CategoryStatusHidden
		}},
		{name: "wrong stock link", mutate: func(f *CatalogFixture) {
			f.Stock.ListingID = "listing-other"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixture := publishedFixture()
			tt.mutate(&fixture)
			assertProblem(t, CatalogPublicationEligibility(readyEligibilityInput(fixture)), ProblemListingNotPublished)
		})
	}
}

func TestPrimaryImageReadinessFailuresCollapseToNotPublished(t *testing.T) {
	reasons := []ImageReadinessReason{
		ImageReadinessCrossScope,
		ImageReadinessNotFound,
		ImageReadinessQuarantined,
		ImageReadinessScanNotClean,
		ImageReadinessProcessingIncomplete,
		ImageReadinessVariantMissing,
		ImageReadinessReason("unknown"),
		"",
	}
	var first ValidationIssue
	for i, reason := range reasons {
		result := CatalogPublicationEligibility(CatalogPublicationEligibilityInput{
			Fixture: publishedFixture(),
			ImageReadiness: ImageReadiness{
				Ready:  false,
				Reason: reason,
			},
		})
		assertProblem(t, result, ProblemListingNotPublished)
		if len(result.Issues) != 1 {
			t.Fatalf("reason %q produced %d issues, want one bounded issue", reason, len(result.Issues))
		}
		if i == 0 {
			first = result.Issues[0]
			continue
		}
		if result.Issues[0] != first {
			t.Fatalf("reason %q leaked a distinct decision: %#v, want %#v", reason, result.Issues[0], first)
		}
	}
}

func TestCatalogPublicationEligibilityAllowsNilMRPForBothKinds(t *testing.T) {
	for _, kind := range []CatalogKind{CatalogKindPackaged, CatalogKindFreshProduce} {
		fixture := publishedFixture()
		fixture.Product.CatalogKind = kind
		fixture.Listing.MRPpaise = nil
		if result := CatalogPublicationEligibility(readyEligibilityInput(fixture)); !result.OK() {
			t.Fatalf("kind %q nil MRP eligibility = %#v, want delegated applicability", kind, result)
		}
	}
}

func TestCompatibilityFactsVisibleChangeAndReplayStability(t *testing.T) {
	base := CatalogCompatibilityFacts{
		CatalogKind:         CatalogKindPackaged,
		PrimaryImageState:   PrimaryImageStateReady,
		ImageUploadID:       testImageUploadID,
		DerivedOrderability: false,
	}
	mutations := []CatalogCompatibilityFacts{
		{
			CatalogKind:         CatalogKindFreshProduce,
			PrimaryImageState:   base.PrimaryImageState,
			ImageUploadID:       base.ImageUploadID,
			DerivedOrderability: base.DerivedOrderability,
		},
		{
			CatalogKind:         base.CatalogKind,
			PrimaryImageState:   PrimaryImageStateBlocked,
			ImageUploadID:       base.ImageUploadID,
			DerivedOrderability: base.DerivedOrderability,
		},
		{
			CatalogKind:         base.CatalogKind,
			PrimaryImageState:   base.PrimaryImageState,
			ImageUploadID:       "upload-image-002",
			DerivedOrderability: base.DerivedOrderability,
		},
		{
			CatalogKind:         base.CatalogKind,
			PrimaryImageState:   base.PrimaryImageState,
			ImageUploadID:       base.ImageUploadID,
			DerivedOrderability: true,
		},
	}

	baseHash, err := CatalogCompatibilityHash([]CatalogCompatibilityFacts{base})
	if err != nil {
		t.Fatalf("CatalogCompatibilityHash(base) error = %v", err)
	}
	if !strings.HasPrefix(baseHash, "sha256:") || len(baseHash) != len("sha256:")+64 {
		t.Fatalf("CatalogCompatibilityHash(base) = %q, want sha256 digest", baseHash)
	}
	replayHash, err := CatalogCompatibilityHash([]CatalogCompatibilityFacts{base})
	if err != nil || replayHash != baseHash {
		t.Fatalf("replay hash = %q, %v; want %q", replayHash, err, baseHash)
	}
	if CatalogCompatibilityFactsChanged(base, base) {
		t.Fatal("identical compatibility facts reported a visible change")
	}

	for _, changed := range mutations {
		if !CatalogCompatibilityFactsChanged(base, changed) {
			t.Fatalf("changed facts %#v reported replay-stable", changed)
		}
		got, hashErr := CatalogCompatibilityHash([]CatalogCompatibilityFacts{changed})
		if hashErr != nil {
			t.Fatalf("CatalogCompatibilityHash(%#v) error = %v", changed, hashErr)
		}
		if got == baseHash {
			t.Fatalf("changed facts %#v retained hash %q", changed, got)
		}
	}
}

func TestCompatibilityHashCanonicalizesObjectAndCallerSliceOrder(t *testing.T) {
	var left CatalogCompatibilityFacts
	if err := json.Unmarshal([]byte(`{
		"catalog_kind":"packaged",
		"primary_image_state":"ready",
		"image_upload_id":"upload-image-001",
		"is_orderable":true
	}`), &left); err != nil {
		t.Fatal(err)
	}
	var sameDifferentObjectOrder CatalogCompatibilityFacts
	if err := json.Unmarshal([]byte(`{
		"is_orderable":true,
		"image_upload_id":"upload-image-001",
		"primary_image_state":"ready",
		"catalog_kind":"packaged"
	}`), &sameDifferentObjectOrder); err != nil {
		t.Fatal(err)
	}
	right := CatalogCompatibilityFacts{
		CatalogKind:         CatalogKindFreshProduce,
		PrimaryImageState:   PrimaryImageStatePending,
		ImageUploadID:       "",
		DerivedOrderability: false,
	}

	first, err := CatalogCompatibilityHash([]CatalogCompatibilityFacts{left, right})
	if err != nil {
		t.Fatal(err)
	}
	second, err := CatalogCompatibilityHash([]CatalogCompatibilityFacts{right, sameDifferentObjectOrder})
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("canonical hashes differ by object/slice order: %q != %q", first, second)
	}
}

func readyEligibilityInput(fixture CatalogFixture) CatalogPublicationEligibilityInput {
	return CatalogPublicationEligibilityInput{
		Fixture: fixture,
		ImageReadiness: ImageReadiness{
			Ready:  true,
			Reason: ImageReadinessReady,
		},
	}
}
