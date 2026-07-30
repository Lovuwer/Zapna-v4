package catalog

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/zapna/core/internal/tenantscope"
)

const (
	maxQuantityMilliUnits      = int64(9223372036854775807)
	maxWholeQuantityUnits      = int64(9223372036854775)
	maxQuantityRemainderMillis = int64(807)
)

var (
	wholePaisePattern     = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
	quantityPattern       = regexp.MustCompile(`^(0|[1-9][0-9]*)\.[0-9]{3}$`)
	safeRefPattern        = regexp.MustCompile(`^[a-z_]+:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)
	longDigitTokenPattern = regexp.MustCompile(`[0-9]{10,}`)
	indiaDigitsPattern    = regexp.MustCompile(`(?:91|0)?[6-9][0-9]{9}`)
	nonDigitPattern       = regexp.MustCompile(`[^0-9]+`)
)

var (
	checkoutSafeRefPrefixes = map[string]struct{}{
		"listing": {},
	}
	publishApplySafeRefPrefixes = map[string]struct{}{
		"import_run": {},
	}
	approvalSafeRefPrefixes = map[string]struct{}{
		"approval": {},
	}
)

type Quantity struct {
	milliUnits int64
}

func ParsePaise(value any) (Paise, error) {
	switch typed := value.(type) {
	case int:
		return paiseFromInt64(int64(typed))
	case int32:
		return paiseFromInt64(int64(typed))
	case int64:
		return paiseFromInt64(typed)
	case string:
		trimmed := strings.TrimSpace(typed)
		if !wholePaisePattern.MatchString(trimmed) {
			return 0, validationError("paise", "invalid_paise")
		}
		parsed, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil {
			return 0, validationError("paise", "invalid_paise")
		}
		return Paise(parsed), nil
	default:
		return 0, validationError("paise", "invalid_paise")
	}
}

func paiseFromInt64(value int64) (Paise, error) {
	if value < 0 {
		return 0, validationError("paise", "negative_paise")
	}
	return Paise(value), nil
}

func ParseQuantity(value any) (Quantity, error) {
	switch typed := value.(type) {
	case int:
		return quantityFromWholeUnits(int64(typed))
	case int32:
		return quantityFromWholeUnits(int64(typed))
	case int64:
		return quantityFromWholeUnits(typed)
	case string:
		text := typed
		if wholePaisePattern.MatchString(text) {
			wholeUnits, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				return Quantity{}, validationError("quantity_available", "invalid_quantity")
			}
			return quantityFromWholeUnits(wholeUnits)
		}
		if !quantityPattern.MatchString(text) {
			return Quantity{}, validationError("quantity_available", "invalid_quantity")
		}
		whole, fraction, _ := strings.Cut(text, ".")
		wholeUnits, err := strconv.ParseInt(whole, 10, 64)
		if err != nil {
			return Quantity{}, validationError("quantity_available", "invalid_quantity")
		}
		fractionUnits, err := strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return Quantity{}, validationError("quantity_available", "invalid_quantity")
		}
		if wholeUnits > maxWholeQuantityUnits ||
			(wholeUnits == maxWholeQuantityUnits && fractionUnits > maxQuantityRemainderMillis) {
			return Quantity{}, validationError("quantity_available", "invalid_quantity")
		}
		return Quantity{milliUnits: wholeUnits*1000 + fractionUnits}, nil
	default:
		return Quantity{}, validationError("quantity_available", "invalid_quantity")
	}
}

func quantityFromWholeUnits(value int64) (Quantity, error) {
	if value < 0 || value > maxWholeQuantityUnits {
		return Quantity{}, validationError("quantity_available", "invalid_quantity")
	}
	milliUnits := value * 1000
	if milliUnits > maxQuantityMilliUnits {
		return Quantity{}, validationError("quantity_available", "invalid_quantity")
	}
	return Quantity{milliUnits: milliUnits}, nil
}

func (quantity Quantity) AtLeast(requested Quantity) bool {
	return quantity.milliUnits >= requested.milliUnits
}

func CanTransitionListing(from ListingStatus, to ListingStatus) bool {
	switch from {
	case ListingStatusDraft:
		return to == ListingStatusPublished
	case ListingStatusPublished:
		return to == ListingStatusHidden || to == ListingStatusOutOfStock || to == ListingStatusArchived
	case ListingStatusHidden:
		return to == ListingStatusPublished
	default:
		return false
	}
}

func CanTransitionStock(from StockState, to StockState) bool {
	switch from {
	case StockStateUnknown:
		return to == StockStateInStock
	case StockStateInStock:
		return to == StockStateLowStock || to == StockStateOutOfStock || to == StockStatePaused
	case StockStateLowStock:
		return to == StockStateOutOfStock
	default:
		return false
	}
}

func ValidatePublishInput(input CatalogFixture) ValidationResult {
	if !sameScope(input.Listing.Scope, input.Product.Scope) ||
		!sameScope(input.Listing.Scope, input.Category.Scope) ||
		!sameScope(input.Listing.Scope, input.Stock.Scope) {
		return problem(ProblemWrongStoreOrOutlet, "scope", "tenant_store_outlet_mismatch")
	}
	if result := validateCatalogStateValues(input); !result.OK() {
		return result
	}
	if result := validateStaticCompatibility(input); !result.OK() {
		return result
	}
	if result := validateListingLinks(input, input.Listing.Status == ListingStatusPublished); !result.OK() {
		return result
	}
	if result := validateStockLink(input); !result.OK() {
		return result
	}
	if input.Listing.Status == ListingStatusPublished {
		if strings.TrimSpace(input.Listing.CategoryID) == "" || input.Listing.SellingPricePaise == nil {
			return problem(ProblemListingNotPublished, "listing", "published_listing_incomplete")
		}
		if input.Product.Status != ProductStatusPublished || input.Category.Status != CategoryStatusActive {
			return problem(ProblemListingNotPublished, "listing", "published_dependencies_inactive")
		}
	}
	if result := validatePublishLineage(input); !result.OK() {
		return result
	}
	if result := validateListingMoney(input.Listing); !result.OK() {
		return result
	}
	if _, err := ParseQuantity(input.Stock.QuantityAvailable); err != nil {
		return problem(ProblemStockUnavailable, "quantity_available", "invalid_quantity")
	}
	return okResult()
}

func ValidatePublishedReadEligibility(input CatalogFixture) ValidationResult {
	if !sameScope(input.Listing.Scope, input.Product.Scope) ||
		!sameScope(input.Listing.Scope, input.Category.Scope) ||
		!sameScope(input.Listing.Scope, input.Stock.Scope) {
		return problem(ProblemWrongStoreOrOutlet, "scope", "tenant_store_outlet_mismatch")
	}
	if result := validateCatalogStateValues(input); !result.OK() {
		return result
	}
	if result := validateStaticCompatibility(input); !result.OK() {
		return result
	}
	if result := validateListingLinks(input, true); !result.OK() {
		return result
	}
	if result := validateStockLink(input); !result.OK() {
		return result
	}
	if result := validatePublishLineage(input); !result.OK() {
		return result
	}
	if input.Listing.Status != ListingStatusPublished || input.Product.Status != ProductStatusPublished || input.Category.Status != CategoryStatusActive {
		return problem(ProblemListingNotPublished, "listing", "not_published")
	}
	if input.Listing.SellingPricePaise == nil {
		return problem(ProblemListingNotPublished, "selling_price_paise", "published_price_required")
	}
	if result := validateListingMoney(input.Listing); !result.OK() {
		return result
	}
	if _, err := ParseQuantity(input.Stock.QuantityAvailable); err != nil {
		return problem(ProblemStockUnavailable, "quantity_available", "invalid_quantity")
	}
	return okResult()
}

func ValidatePublishCompatibility(input CatalogPublicationEligibilityInput) ValidationResult {
	fixture := input.Fixture
	if result := validateStaticCompatibility(fixture); !result.OK() {
		return result
	}
	if fixture.Listing.PrimaryImageState != PrimaryImageStateReady {
		return okResult()
	}
	if !input.ImageReadiness.Ready || input.ImageReadiness.Reason != ImageReadinessReady {
		return compatibilityNotPublished()
	}
	return okResult()
}

func ValidateCheckoutCompatibility(input CatalogPublicationEligibilityInput) ValidationResult {
	if result := CatalogPublicationEligibility(input); !result.OK() {
		return result
	}
	if !input.Fixture.Listing.IsOrderable {
		return problem(ProblemListingNotPublished, "is_orderable", "listing_not_orderable")
	}
	return okResult()
}

func ValidateCheckoutSnapshotEligibility(request CheckoutSnapshotRequest) ValidationResult {
	if !sameScope(request.Context.Listing.Scope, request.Context.Product.Scope) ||
		!sameScope(request.Context.Listing.Scope, request.Context.Category.Scope) ||
		!sameScope(request.Context.Listing.Scope, request.Context.Stock.Scope) {
		return problem(ProblemWrongStoreOrOutlet, "scope", "tenant_store_outlet_mismatch")
	}
	if result := validateCatalogStateValues(request.Context); !result.OK() {
		return result
	}
	if result := validateStaticCompatibility(request.Context); !result.OK() {
		return result
	}
	if result := validateListingLinks(request.Context, true); !result.OK() {
		return result
	}
	if result := validateStockLink(request.Context); !result.OK() {
		return result
	}
	if request.Context.Listing.Status != ListingStatusPublished ||
		request.Context.Product.Status != ProductStatusPublished ||
		request.Context.Category.Status != CategoryStatusActive {
		return problem(ProblemListingNotPublished, "listing", "not_published")
	}
	if request.Context.Listing.SellingPricePaise == nil {
		return problem(ProblemListingNotPublished, "selling_price_paise", "published_price_required")
	}
	if strings.TrimSpace(request.Context.Listing.SourceImportRunID) == "" {
		return problem(ProblemListingNotPublished, "source_import_run_id", "listing_authority_missing")
	}
	if strings.TrimSpace(request.Context.Stock.SourceImportRunID) == "" {
		return problem(ProblemStockUnavailable, "source_import_run_id", "stock_authority_missing")
	}
	if result := validateListingMoney(request.Context.Listing); !result.OK() {
		return result
	}
	if _, err := ParseQuantity(request.Context.Stock.QuantityAvailable); err != nil {
		return problem(ProblemStockUnavailable, "quantity_available", "invalid_quantity")
	}
	if !request.Context.Listing.IsOrderable {
		return problem(ProblemListingNotPublished, "is_orderable", "listing_not_orderable")
	}
	if request.ExpectedListingVersion != 0 && request.ExpectedListingVersion != request.Context.Listing.Version {
		return problem(ProblemStaleVersion, "listing_version", "stale_listing_version")
	}
	if request.ExpectedStockVersion != 0 && request.ExpectedStockVersion != request.Context.Stock.Version {
		return problem(ProblemStaleVersion, "stock_version", "stale_stock_version")
	}
	switch request.Context.Stock.StockState {
	case StockStateUnknown:
		return problem(ProblemStockUnknown, "stock_state", "stock_unknown")
	case StockStateOutOfStock, StockStatePaused:
		return problem(ProblemStockUnavailable, "stock_state", "stock_unavailable")
	case StockStateInStock, StockStateLowStock:
	default:
		return problem(ProblemStockUnavailable, "stock_state", "invalid_stock_state")
	}
	available, err := ParseQuantity(request.Context.Stock.QuantityAvailable)
	if err != nil {
		return problem(ProblemStockUnavailable, "quantity_available", "invalid_available_quantity")
	}
	requested, err := ParseQuantity(request.RequestedQuantity)
	if err != nil {
		return problem(ProblemStockUnavailable, "requested_quantity", "invalid_requested_quantity")
	}
	if !available.AtLeast(requested) {
		return problem(ProblemStockUnavailable, "requested_quantity", "quantity_exceeds_available")
	}
	return okResult()
}

func ValidateOperatorVisibilityAction(request VisibilityActionRequest) ValidationResult {
	if result := validateVisibilityListing(request.Listing); !result.OK() {
		return result
	}
	switch request.Action {
	case VisibilityActionHide:
		if request.Listing.Status == ListingStatusPublished && !request.TargetOrderable && request.TargetStatus == ListingStatusHidden {
			return okResult()
		}
	case VisibilityActionUnhide:
		if request.Listing.Status == ListingStatusHidden && request.TargetOrderable && request.TargetStatus == ListingStatusPublished {
			return okResult()
		}
	case VisibilityActionPause:
		if request.Listing.Status == ListingStatusPublished && request.Listing.IsOrderable && !request.TargetOrderable && request.TargetStatus == ListingStatusPublished {
			return okResult()
		}
	}
	return problem(ProblemListingNotPublished, "visibility_action", "unsupported_visibility_transition")
}

func DuplicateIdentityWarnings(candidate ProductIdentity, existing []ProductIdentity) []Warning {
	var barcodeCount int
	var skuCount int
	for _, product := range existing {
		if !sameScope(candidate.Scope, product.Scope) || product.ProductID == candidate.ProductID {
			continue
		}
		if strings.TrimSpace(candidate.Barcode) != "" && candidate.Barcode == product.Barcode {
			barcodeCount++
		}
		if strings.TrimSpace(candidate.LocalSKU) != "" && candidate.LocalSKU == product.LocalSKU {
			skuCount++
		}
	}
	warnings := []Warning{}
	if barcodeCount > 0 {
		warnings = append(warnings, Warning{
			Code:   WarningDuplicateBarcode,
			Count:  barcodeCount,
			Scope:  candidate.Scope,
			Detail: "same_scope_duplicate_barcode",
		})
	}
	if skuCount > 0 {
		warnings = append(warnings, Warning{
			Code:   WarningDuplicateLocalSKU,
			Count:  skuCount,
			Scope:  candidate.Scope,
			Detail: "same_scope_duplicate_local_sku",
		})
	}
	return warnings
}

func ValidateSourceAuthority(input SourceAuthorityInput) ValidationResult {
	switch input.Intent {
	case SourceIntentCheckout:
		if !safeCatalogRef(input.SafeRef, checkoutSafeRefPrefixes) {
			return problem(ProblemListingNotPublished, "safe_ref", "unsafe_source_ref")
		}
		if input.Kind == SourceAuthorityZapnaPublishedCatalog {
			return okResult()
		}
		return problem(ProblemListingNotPublished, "source_authority", "checkout_requires_published_catalog")
	case SourceIntentPublishApply:
		if !safeCatalogRef(input.SafeRef, publishApplySafeRefPrefixes) {
			return problem(ProblemPublishNotApproved, "safe_ref", "unsafe_source_ref")
		}
		if !safeCatalogRef(input.ApproverRef, approvalSafeRefPrefixes) {
			return problem(ProblemPublishNotApproved, "approver_ref", "unsafe_approver_ref")
		}
		if input.Kind == SourceAuthorityApprovedV2025Apply && input.Approved && strings.TrimSpace(input.ApproverRef) != "" {
			return okResult()
		}
		return problem(ProblemPublishNotApproved, "source_authority", "publish_requires_v2_025_approval")
	default:
		return problem(ProblemPublishNotApproved, "source_authority", "unsupported_source_intent")
	}
}

func safeCatalogRef(value string, prefixes map[string]struct{}) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if !safeRefPattern.MatchString(value) {
		return false
	}
	prefix, token, ok := strings.Cut(value, ":")
	if !ok || strings.Contains(token, ".") {
		return false
	}
	if _, allowed := prefixes[prefix]; !allowed {
		return false
	}
	if refTokenLooksSensitive(token) {
		return false
	}
	return true
}

func sameScope(left CatalogScope, right CatalogScope) bool {
	return tenantScope(left).Matches(tenantScope(right))
}

func validateListingLinks(input CatalogFixture, requireCategory bool) ValidationResult {
	if strings.TrimSpace(input.Listing.ProductID) == "" ||
		strings.TrimSpace(input.Product.ProductID) == "" ||
		input.Listing.ProductID != input.Product.ProductID {
		return problem(ProblemListingNotPublished, "product_id", "listing_product_mismatch")
	}
	if requireCategory &&
		(strings.TrimSpace(input.Listing.CategoryID) == "" ||
			strings.TrimSpace(input.Category.CategoryID) == "" ||
			input.Listing.CategoryID != input.Category.CategoryID) {
		return problem(ProblemListingNotPublished, "category_id", "listing_category_mismatch")
	}
	return okResult()
}

func validateStockLink(input CatalogFixture) ValidationResult {
	if strings.TrimSpace(input.Stock.ListingID) == "" ||
		strings.TrimSpace(input.Listing.ListingID) == "" ||
		input.Stock.ListingID != input.Listing.ListingID {
		return problem(ProblemStockUnavailable, "listing_id", "stock_listing_mismatch")
	}
	return okResult()
}

func validateCatalogStateValues(input CatalogFixture) ValidationResult {
	if !knownCategoryStatus(input.Category.Status) {
		return problem(ProblemListingNotPublished, "category_status", "invalid_category_status")
	}
	if !knownProductStatus(input.Product.Status) {
		return problem(ProblemListingNotPublished, "product_status", "invalid_product_status")
	}
	if !knownListingStatus(input.Listing.Status) {
		return problem(ProblemListingNotPublished, "listing_status", "invalid_listing_status")
	}
	if !knownStockState(input.Stock.StockState) {
		return problem(ProblemStockUnavailable, "stock_state", "invalid_stock_state")
	}
	return okResult()
}

func validateStaticCompatibility(input CatalogFixture) ValidationResult {
	if !input.Product.CatalogKind.Valid() {
		return problem(ProblemListingNotPublished, "catalog_kind", "invalid_catalog_kind")
	}
	if !input.Listing.PrimaryImageState.Valid() {
		return problem(ProblemListingNotPublished, "primary_image_state", "invalid_primary_image_state")
	}
	if input.Listing.PrimaryImageState != PrimaryImageStateReady {
		if input.Listing.IsOrderable {
			return problem(ProblemListingNotPublished, "is_orderable", "primary_image_not_ready")
		}
		return okResult()
	}
	if strings.TrimSpace(input.Product.ImageUploadID) == "" {
		return problem(ProblemListingNotPublished, "image_upload_id", "primary_image_required")
	}
	return okResult()
}

func validatePublishLineage(input CatalogFixture) ValidationResult {
	if strings.TrimSpace(input.Listing.SourceImportRunID) == "" || strings.TrimSpace(input.Stock.SourceImportRunID) == "" {
		return problem(ProblemPublishNotApproved, "source_import_run_id", "approved_publish_lineage_required")
	}
	return okResult()
}

func validateVisibilityListing(listing CatalogListing) ValidationResult {
	if !completeScope(listing.Scope) {
		return problem(ProblemWrongStoreOrOutlet, "scope", "tenant_store_outlet_required")
	}
	if strings.TrimSpace(listing.ListingID) == "" {
		return problem(ProblemListingNotFound, "listing_id", "listing_id_required")
	}
	if strings.TrimSpace(listing.SourceImportRunID) == "" {
		return problem(ProblemPublishNotApproved, "source_import_run_id", "approved_publish_lineage_required")
	}
	return okResult()
}

func validateListingMoney(listing CatalogListing) ValidationResult {
	if listing.MRPpaise != nil && *listing.MRPpaise < 0 {
		return problem(ProblemPriceAboveMRP, "mrp_paise", "negative_mrp")
	}
	if listing.SellingPricePaise != nil && *listing.SellingPricePaise < 0 {
		return problem(ProblemPriceAboveMRP, "selling_price_paise", "negative_selling_price")
	}
	if listing.MRPpaise != nil && listing.SellingPricePaise != nil && *listing.SellingPricePaise > *listing.MRPpaise {
		return problem(ProblemPriceAboveMRP, "selling_price_paise", "selling_price_above_mrp")
	}
	return okResult()
}

func completeScope(scope CatalogScope) bool {
	return tenantScope(scope).Complete()
}

func tenantScope(scope CatalogScope) tenantscope.Scope {
	return tenantscope.Scope{
		TenantID: scope.TenantID,
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	}
}

func knownCategoryStatus(status CategoryStatus) bool {
	switch status {
	case CategoryStatusActive, CategoryStatusHidden:
		return true
	default:
		return false
	}
}

func knownProductStatus(status ProductStatus) bool {
	switch status {
	case ProductStatusDraft, ProductStatusPublished, ProductStatusHidden, ProductStatusArchived:
		return true
	default:
		return false
	}
}

func knownListingStatus(status ListingStatus) bool {
	switch status {
	case ListingStatusDraft, ListingStatusPublished, ListingStatusHidden, ListingStatusOutOfStock, ListingStatusArchived:
		return true
	default:
		return false
	}
}

func knownStockState(state StockState) bool {
	switch state {
	case StockStateUnknown, StockStateInStock, StockStateLowStock, StockStateOutOfStock, StockStatePaused:
		return true
	default:
		return false
	}
}

func refTokenLooksSensitive(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	if longDigitTokenPattern.MatchString(value) {
		return true
	}
	if indiaDigitsPattern.MatchString(nonDigitPattern.ReplaceAllString(value, "")) {
		return true
	}
	normalized := strings.NewReplacer("-", "_").Replace(value)
	segments := strings.FieldsFunc(normalized, func(r rune) bool {
		return r == '_'
	})
	for _, segment := range segments {
		switch segment {
		case "raw", "provider", "customer", "prompt", "signed", "object", "pay", "payment", "pos", "pi", "upi", "card", "txn", "razorpay", "msg91", "twilio":
			return true
		}
	}
	for _, marker := range []string{"providerpayload", "pospayload", "rawrow", "rawstock", "signedurl", "objectkey"} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func validationError(field string, reason string) error {
	return ValidationIssue{
		ProblemCode: ProblemStockUnavailable,
		Field:       field,
		ReasonCode:  reason,
	}
}

func problemForIntent(intent SourceIntent) ProblemCode {
	if intent == SourceIntentCheckout {
		return ProblemListingNotPublished
	}
	return ProblemPublishNotApproved
}

func IsValidationIssue(err error) bool {
	var issue ValidationIssue
	return errors.As(err, &issue)
}
