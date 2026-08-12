package catalog

type StoreStatus string
type OutletStatus string
type CategoryStatus string
type ProductStatus string
type ListingStatus string
type StockState string
type CatalogKind string
type PrimaryImageState string
type ImageReadinessReason string
type VisibilityAction string
type SourceAuthorityKind string
type SourceIntent string
type WarningCode string
type Paise int64

const (
	StoreStatusSetup  StoreStatus = "setup"
	StoreStatusActive StoreStatus = "active"
	StoreStatusPaused StoreStatus = "paused"
	StoreStatusClosed StoreStatus = "closed"
)

const (
	OutletStatusSetup  OutletStatus = "setup"
	OutletStatusActive OutletStatus = "active"
	OutletStatusPaused OutletStatus = "paused"
	OutletStatusClosed OutletStatus = "closed"
)

const (
	CategoryStatusActive CategoryStatus = "active"
	CategoryStatusHidden CategoryStatus = "hidden"
)

const (
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusPublished ProductStatus = "published"
	ProductStatusHidden    ProductStatus = "hidden"
	ProductStatusArchived  ProductStatus = "archived"
)

const (
	ListingStatusDraft      ListingStatus = "draft"
	ListingStatusPublished  ListingStatus = "published"
	ListingStatusHidden     ListingStatus = "hidden"
	ListingStatusOutOfStock ListingStatus = "out_of_stock"
	ListingStatusArchived   ListingStatus = "archived"
)

const (
	StockStateUnknown    StockState = "unknown"
	StockStateInStock    StockState = "in_stock"
	StockStateLowStock   StockState = "low_stock"
	StockStateOutOfStock StockState = "out_of_stock"
	StockStatePaused     StockState = "paused"
)

const (
	CatalogKindPackaged     CatalogKind = "packaged"
	CatalogKindFreshProduce CatalogKind = "fresh_produce"
)

const (
	PrimaryImageStatePending PrimaryImageState = "pending"
	PrimaryImageStateReady   PrimaryImageState = "ready"
	PrimaryImageStateBlocked PrimaryImageState = "blocked"
)

const (
	ImageReadinessReady                ImageReadinessReason = "ready"
	ImageReadinessCrossScope           ImageReadinessReason = "cross_scope"
	ImageReadinessNotFound             ImageReadinessReason = "not_found"
	ImageReadinessQuarantined          ImageReadinessReason = "quarantined"
	ImageReadinessScanNotClean         ImageReadinessReason = "scan_not_clean"
	ImageReadinessProcessingIncomplete ImageReadinessReason = "processing_incomplete"
	ImageReadinessVariantMissing       ImageReadinessReason = "variant_missing"
)

const (
	VisibilityActionHide   VisibilityAction = "hide"
	VisibilityActionUnhide VisibilityAction = "unhide"
	VisibilityActionPause  VisibilityAction = "pause"
)

const (
	WarningDuplicateBarcode  WarningCode = "catalog.duplicate_barcode_same_scope"
	WarningDuplicateLocalSKU WarningCode = "catalog.duplicate_local_sku_same_scope"
)

const (
	SourceAuthorityZapnaPublishedCatalog SourceAuthorityKind = "zapna_published_catalog"
	SourceAuthorityApprovedV2025Apply    SourceAuthorityKind = "approved_v2_025_apply"
	SourceAuthorityUploadFile            SourceAuthorityKind = "upload_file"
	SourceAuthorityStagedRow             SourceAuthorityKind = "staged_row"
	SourceAuthorityAISuggestion          SourceAuthorityKind = "ai_suggestion"
	SourceAuthoritySearchProjection      SourceAuthorityKind = "search_projection"
	SourceAuthorityPOSFile               SourceAuthorityKind = "pos_file"
	SourceAuthorityClientCache           SourceAuthorityKind = "client_cache"
)

const (
	SourceIntentCheckout     SourceIntent = "checkout"
	SourceIntentPublishApply SourceIntent = "publish_apply"
)

type CatalogScope struct {
	TenantID string
	StoreID  string
	OutletID string
}

type CatalogCategory struct {
	Scope      CatalogScope
	CategoryID string
	Status     CategoryStatus
}

type CatalogProduct struct {
	Scope         CatalogScope
	ProductID     string
	CatalogKind   CatalogKind
	ImageUploadID string
	Status        ProductStatus
}

type CatalogListing struct {
	Scope             CatalogScope
	ListingID         string
	ProductID         string
	CategoryID        string
	MRPpaise          *Paise
	SellingPricePaise *Paise
	IsOrderable       bool
	PrimaryImageState PrimaryImageState
	Status            ListingStatus
	SourceImportRunID string
	Version           int64
}

type CatalogStockSnapshot struct {
	Scope             CatalogScope
	StockSnapshotID   string
	ListingID         string
	QuantityAvailable string
	StockState        StockState
	SourceImportRunID string
	Version           int64
}

type CatalogFixture struct {
	Category CatalogCategory
	Product  CatalogProduct
	Listing  CatalogListing
	Stock    CatalogStockSnapshot
}

type ImageReadiness struct {
	Ready           bool
	Reason          ImageReadinessReason
	PrimaryImageRef string
}

type CheckoutSnapshotRequest struct {
	Context                CatalogFixture
	RequestedQuantity      string
	ExpectedListingVersion int64
	ExpectedStockVersion   int64
}

type VisibilityActionRequest struct {
	Listing         CatalogListing
	Action          VisibilityAction
	TargetStatus    ListingStatus
	TargetOrderable bool
}

type SourceAuthorityInput struct {
	Kind        SourceAuthorityKind
	Intent      SourceIntent
	Approved    bool
	SafeRef     string
	ApproverRef string
}

type ProductIdentity struct {
	Scope     CatalogScope
	ProductID string
	Barcode   string
	LocalSKU  string
}

type Warning struct {
	Code   WarningCode
	Count  int
	Scope  CatalogScope
	Detail string
}

func storeStatuses() []StoreStatus {
	return []StoreStatus{StoreStatusSetup, StoreStatusActive, StoreStatusPaused, StoreStatusClosed}
}

func outletStatuses() []OutletStatus {
	return []OutletStatus{OutletStatusSetup, OutletStatusActive, OutletStatusPaused, OutletStatusClosed}
}

func categoryStatuses() []CategoryStatus {
	return []CategoryStatus{CategoryStatusActive, CategoryStatusHidden}
}

func productStatuses() []ProductStatus {
	return []ProductStatus{ProductStatusDraft, ProductStatusPublished, ProductStatusHidden, ProductStatusArchived}
}

func listingStatuses() []ListingStatus {
	return []ListingStatus{ListingStatusDraft, ListingStatusPublished, ListingStatusHidden, ListingStatusOutOfStock, ListingStatusArchived}
}

func stockStates() []StockState {
	return []StockState{StockStateUnknown, StockStateInStock, StockStateLowStock, StockStateOutOfStock, StockStatePaused}
}

func CatalogKinds() []CatalogKind {
	return []CatalogKind{CatalogKindPackaged, CatalogKindFreshProduce}
}

func PrimaryImageStates() []PrimaryImageState {
	return []PrimaryImageState{PrimaryImageStatePending, PrimaryImageStateReady, PrimaryImageStateBlocked}
}

func (kind CatalogKind) Valid() bool {
	switch kind {
	case CatalogKindPackaged, CatalogKindFreshProduce:
		return true
	default:
		return false
	}
}

func (state PrimaryImageState) Valid() bool {
	switch state {
	case PrimaryImageStatePending, PrimaryImageStateReady, PrimaryImageStateBlocked:
		return true
	default:
		return false
	}
}

func catalogDomainTerms() []string {
	return []string{
		"tenant_scope",
		"store_scope",
		"outlet_scope",
		"published_catalog",
		"approved_v2_025_apply",
		"duplicate_identity_warning",
		"guard_evaluation",
		"checkout_snapshot_validation",
		"operator_visibility_validation",
	}
}
