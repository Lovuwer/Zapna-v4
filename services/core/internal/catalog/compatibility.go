package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

var errInvalidCompatibilityFacts = errors.New("invalid catalog compatibility facts")

type CatalogPublicationEligibilityInput struct {
	Fixture        CatalogFixture
	ImageReadiness ImageReadiness
}

type CatalogCompatibilityFacts struct {
	CatalogKind         CatalogKind       `json:"catalog_kind"`
	PrimaryImageState   PrimaryImageState `json:"primary_image_state"`
	ImageUploadID       string            `json:"image_upload_id"`
	DerivedOrderability bool              `json:"is_orderable"`
}

func CatalogPublicationEligibility(input CatalogPublicationEligibilityInput) ValidationResult {
	if result := validateCompatibilityScopeAndLinks(input.Fixture); !result.OK() {
		return result
	}
	if result := ValidatePublishCompatibility(input); !result.OK() {
		return result
	}

	fixture := input.Fixture
	if fixture.Product.Status != ProductStatusPublished ||
		fixture.Listing.Status != ListingStatusPublished ||
		fixture.Category.Status != CategoryStatusActive {
		return compatibilityNotPublished()
	}
	if fixture.Listing.PrimaryImageState != PrimaryImageStateReady {
		return compatibilityNotPublished()
	}
	return okResult()
}

func CatalogCompatibilityFactsFrom(product CatalogProduct, listing CatalogListing) CatalogCompatibilityFacts {
	return CatalogCompatibilityFacts{
		CatalogKind:         product.CatalogKind,
		PrimaryImageState:   listing.PrimaryImageState,
		ImageUploadID:       product.ImageUploadID,
		DerivedOrderability: listing.IsOrderable,
	}
}

func CatalogCompatibilityFactsChanged(before CatalogCompatibilityFacts, after CatalogCompatibilityFacts) bool {
	return before != after
}

func CatalogCompatibilityHash(facts []CatalogCompatibilityFacts) (string, error) {
	canonical := make([]CatalogCompatibilityFacts, len(facts))
	copy(canonical, facts)
	for _, fact := range canonical {
		if !validCompatibilityFacts(fact) {
			return "", errInvalidCompatibilityFacts
		}
	}
	sort.Slice(canonical, func(i int, j int) bool {
		return compatibilityFactsKey(canonical[i]) < compatibilityFactsKey(canonical[j])
	})
	data, err := json.Marshal(struct {
		Facts []CatalogCompatibilityFacts `json:"facts"`
	}{Facts: canonical})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func validCompatibilityFacts(facts CatalogCompatibilityFacts) bool {
	if !facts.CatalogKind.Valid() || !facts.PrimaryImageState.Valid() {
		return false
	}
	if facts.PrimaryImageState == PrimaryImageStateReady && strings.TrimSpace(facts.ImageUploadID) == "" {
		return false
	}
	if facts.PrimaryImageState != PrimaryImageStateReady && facts.DerivedOrderability {
		return false
	}
	return true
}

func compatibilityFactsKey(facts CatalogCompatibilityFacts) string {
	data, _ := json.Marshal(facts)
	return string(data)
}

func validateCompatibilityScopeAndLinks(fixture CatalogFixture) ValidationResult {
	if !sameScope(fixture.Listing.Scope, fixture.Product.Scope) ||
		!sameScope(fixture.Listing.Scope, fixture.Category.Scope) ||
		!sameScope(fixture.Listing.Scope, fixture.Stock.Scope) {
		return compatibilityNotPublished()
	}
	if !completeScope(fixture.Listing.Scope) {
		return compatibilityNotPublished()
	}
	if strings.TrimSpace(fixture.Listing.ProductID) == "" ||
		strings.TrimSpace(fixture.Product.ProductID) == "" ||
		fixture.Listing.ProductID != fixture.Product.ProductID {
		return compatibilityNotPublished()
	}
	if strings.TrimSpace(fixture.Listing.CategoryID) == "" ||
		strings.TrimSpace(fixture.Category.CategoryID) == "" ||
		fixture.Listing.CategoryID != fixture.Category.CategoryID {
		return compatibilityNotPublished()
	}
	if strings.TrimSpace(fixture.Stock.ListingID) == "" ||
		strings.TrimSpace(fixture.Listing.ListingID) == "" ||
		fixture.Stock.ListingID != fixture.Listing.ListingID {
		return compatibilityNotPublished()
	}
	return okResult()
}

func compatibilityNotPublished() ValidationResult {
	return problem(ProblemListingNotPublished, "primary_image_state", "primary_image_not_ready")
}
