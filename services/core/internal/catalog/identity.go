package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

const CatalogIdentityResolverVersion = "zapna.catalog.identity-resolver.v1"

var (
	ErrCatalogIdentityInvalidScope      = errors.New("catalog identity scope invalid")
	ErrCatalogIdentityScopeNotFound     = errors.New("catalog identity scope not found")
	ErrCatalogIdentityInvalidRequest    = errors.New("catalog identity request invalid")
	ErrCatalogIdentityConcurrentChange  = errors.New("catalog identity concurrent change")
	ErrCatalogIdentityAllocationInvalid = errors.New("catalog identity allocation invalid")
	ErrCatalogIdentityProofInvalid      = errors.New("catalog identity allocation proof invalid")
)

type CatalogIdentityDisposition string

const (
	CatalogIdentityExisting  CatalogIdentityDisposition = "existing"
	CatalogIdentityCreateNew CatalogIdentityDisposition = "create_new"
)

type CatalogRenameIntent string

const (
	CatalogRenamePreserve          CatalogRenameIntent = "preserve"
	CatalogRenameToApprovedDisplay CatalogRenameIntent = "rename_to_approved_display"
	CatalogRenameNotApplicable     CatalogRenameIntent = "not_applicable"
)

type CatalogEntityIdentityRequest struct {
	Disposition     CatalogIdentityDisposition
	SelectedID      string
	ExpectedVersion uint64
	RenameIntent    CatalogRenameIntent
	ApprovedName    string
}

type CatalogRowIdentityRequest struct {
	BindingRowID string
	Category     CatalogEntityIdentityRequest
	Product      CatalogEntityIdentityRequest
	Listing      CatalogEntityIdentityRequest
	Stock        CatalogEntityIdentityRequest
}

type CatalogResolvedEntity struct {
	Disposition       CatalogIdentityDisposition
	EntityID          string
	ExpectedStateHash string
	ExpectedVersion   uint64
	RenameIntent      CatalogRenameIntent
	ApprovedName      string
	ProductID         string
	CategoryID        string
	ListingID         string
}

type CatalogIdentityResolution struct {
	BindingRowID    string
	CategoryID      string
	ProductID       string
	ListingID       string
	StockID         string
	Category        CatalogResolvedEntity
	Product         CatalogResolvedEntity
	Listing         CatalogResolvedEntity
	Stock           CatalogResolvedEntity
	ResolverVersion string
}

// TrustedCatalogScope is intentionally not constructible outside this package.
// It is created only by the transaction binder after checking the caller's
// tenant setting and locking the requested outlet row.
type TrustedCatalogScope struct{ scope CatalogScope }

type CatalogEntityKind string

const (
	CatalogEntityCategory CatalogEntityKind = "category"
	CatalogEntityProduct  CatalogEntityKind = "product"
	CatalogEntityListing  CatalogEntityKind = "listing"
	CatalogEntityStock    CatalogEntityKind = "stock"
)

type LockedAllocationFact struct {
	BindingID      string
	BindingHash    string
	BindingVersion uint64
	EntityKind     CatalogEntityKind
	EntityID       string
}

type LockedAllocationProof struct {
	owner       *catalogPublishTransactionIdentity
	scopeDigest string
	factsDigest string
	facts       []LockedAllocationFact
}

type FrozenCatalogIdentitySet struct {
	IdentityBindingSetHash string
	Rows                   []FrozenCatalogIdentityRow
}

type FrozenCatalogIdentityRow struct {
	BindingID       string
	BindingHash     string
	BindingVersion  uint64
	ApprovedRowHash string
	Category        CatalogResolvedEntity
	Product         CatalogResolvedEntity
	Listing         CatalogResolvedEntity
	Stock           CatalogResolvedEntity
}

type ApplyIdentityVerification struct {
	owner       *catalogPublishTransactionIdentity
	inputHash   string
	scopeDigest string
	setHash     string
	rowsDigest  string
	consumed    bool
}

func (request CatalogEntityIdentityRequest) normalized(kind CatalogEntityKind) (CatalogEntityIdentityRequest, error) {
	request.SelectedID = strings.TrimSpace(request.SelectedID)
	request.ApprovedName = strings.TrimSpace(request.ApprovedName)
	switch request.Disposition {
	case CatalogIdentityExisting:
		if !isCanonicalCatalogUUID(request.SelectedID) {
			return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: %s existing id", ErrCatalogIdentityInvalidRequest, kind)
		}
		if (kind == CatalogEntityCategory || kind == CatalogEntityProduct) && request.ExpectedVersion != 0 {
			return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: %s version", ErrCatalogIdentityInvalidRequest, kind)
		}
		if (kind == CatalogEntityListing || kind == CatalogEntityStock) && request.ExpectedVersion == 0 {
			return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: %s version required", ErrCatalogIdentityInvalidRequest, kind)
		}
		if kind == CatalogEntityCategory || kind == CatalogEntityProduct {
			switch request.RenameIntent {
			case CatalogRenamePreserve:
				if request.ApprovedName != "" {
					return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: preserve name", ErrCatalogIdentityInvalidRequest)
				}
			case CatalogRenameToApprovedDisplay:
				if request.ApprovedName == "" {
					return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: rename name", ErrCatalogIdentityInvalidRequest)
				}
			default:
				return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: rename intent", ErrCatalogIdentityInvalidRequest)
			}
		} else if request.RenameIntent != CatalogRenameNotApplicable || request.ApprovedName != "" {
			return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: non-name entity rename", ErrCatalogIdentityInvalidRequest)
		}
	case CatalogIdentityCreateNew:
		if request.SelectedID != "" || request.ExpectedVersion != 0 || request.RenameIntent != CatalogRenameNotApplicable || request.ApprovedName != "" {
			return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: create-new fields", ErrCatalogIdentityInvalidRequest)
		}
	default:
		return CatalogEntityIdentityRequest{}, fmt.Errorf("%w: disposition", ErrCatalogIdentityInvalidRequest)
	}
	return request, nil
}

func normalizeIdentityRows(rows []CatalogRowIdentityRequest) ([]CatalogRowIdentityRequest, error) {
	if rows == nil {
		return nil, fmt.Errorf("%w: rows absent", ErrCatalogIdentityInvalidRequest)
	}
	out := make([]CatalogRowIdentityRequest, len(rows))
	seen := make(map[string]struct{}, len(rows))
	seenEntityIDs := make(map[string]CatalogEntityKind, len(rows)*4)
	for i, row := range rows {
		row.BindingRowID = strings.TrimSpace(row.BindingRowID)
		if row.BindingRowID == "" || !validUUIDv4(row.BindingRowID) {
			return nil, fmt.Errorf("%w: binding row id", ErrCatalogIdentityInvalidRequest)
		}
		if _, ok := seen[row.BindingRowID]; ok {
			return nil, fmt.Errorf("%w: duplicate binding row", ErrCatalogIdentityInvalidRequest)
		}
		seen[row.BindingRowID] = struct{}{}
		var err error
		if row.Category, err = row.Category.normalized(CatalogEntityCategory); err != nil {
			return nil, err
		}
		if row.Product, err = row.Product.normalized(CatalogEntityProduct); err != nil {
			return nil, err
		}
		if row.Listing, err = row.Listing.normalized(CatalogEntityListing); err != nil {
			return nil, err
		}
		if row.Stock, err = row.Stock.normalized(CatalogEntityStock); err != nil {
			return nil, err
		}
		for kind, request := range map[CatalogEntityKind]CatalogEntityIdentityRequest{
			CatalogEntityCategory: row.Category,
			CatalogEntityProduct:  row.Product,
			CatalogEntityListing:  row.Listing,
			CatalogEntityStock:    row.Stock,
		} {
			if request.Disposition != CatalogIdentityExisting {
				continue
			}
			if priorKind, exists := seenEntityIDs[request.SelectedID]; exists && priorKind != kind {
				return nil, fmt.Errorf("%w: duplicate entity id %s/%s", ErrCatalogIdentityInvalidRequest, priorKind, kind)
			}
			seenEntityIDs[request.SelectedID] = kind
		}
		out[i] = row
	}
	return out, nil
}

func stateHash(domain string, fields ...string) string {
	h := sha256.New()
	writeLengthPrefixed := func(value string) { fmt.Fprintf(h, "%d:", len(value)); h.Write([]byte(value)) }
	writeLengthPrefixed(domain)
	for _, field := range fields {
		writeLengthPrefixed(field)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

func identityScopeDigest(scope CatalogScope) string {
	return stateHash("zapna.catalog.identity.scope.v1", strings.TrimSpace(scope.TenantID), strings.TrimSpace(scope.StoreID), strings.TrimSpace(scope.OutletID))
}

func absentIdentityStateHash(kind CatalogEntityKind, scope CatalogScope, id string) string {
	return stateHash("zapna.catalog.identity.absent-state.v1", string(kind), scope.TenantID, scope.StoreID, scope.OutletID, id)
}

func validUUIDv4(value string) bool {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	return err == nil && parsed.Version() == 4 && parsed != uuid.Nil
}

func sortResolutionRows(rows []CatalogIdentityResolution) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].BindingRowID < rows[j].BindingRowID })
}

func canonicalEntityFields(entity CatalogResolvedEntity) []string {
	return []string{string(entity.Disposition), entity.EntityID, entity.ExpectedStateHash, fmt.Sprintf("%d", entity.ExpectedVersion), string(entity.RenameIntent), entity.ApprovedName, entity.ProductID, entity.CategoryID, entity.ListingID}
}

func ValidateCatalogIdentityRowRequest(row CatalogRowIdentityRequest) error {
	rows, err := normalizeIdentityRows([]CatalogRowIdentityRequest{row})
	if err != nil {
		return err
	}
	if len(rows) != 1 {
		return ErrCatalogIdentityInvalidRequest
	}
	return nil
}

func ValidateCatalogIdentityRows(rows []CatalogRowIdentityRequest) error {
	_, err := normalizeIdentityRows(rows)
	return err
}

// ValidateCatalogIdentityRelationships checks only resolved, explicit IDs. It
// never attempts barcode, SKU, name, or staged-row matching.
func ValidateCatalogIdentityRelationships(rows []CatalogIdentityResolution) error {
	for _, row := range rows {
		if row.ProductID == "" || row.CategoryID == "" || row.ListingID == "" || row.StockID == "" {
			return fmt.Errorf("%w: incomplete resolution", ErrCatalogIdentityInvalidRequest)
		}
		if row.Listing.ProductID != "" && row.Listing.ProductID != row.ProductID {
			return fmt.Errorf("%w: listing product relationship", ErrCatalogIdentityInvalidRequest)
		}
		if row.Listing.CategoryID != "" && row.Listing.CategoryID != row.CategoryID {
			return fmt.Errorf("%w: listing category relationship", ErrCatalogIdentityInvalidRequest)
		}
		if row.Stock.ListingID != "" && row.Stock.ListingID != row.ListingID {
			return fmt.Errorf("%w: stock listing relationship", ErrCatalogIdentityInvalidRequest)
		}
	}
	return nil
}

func CatalogCategoryStateHash(category CatalogCategory) string {
	return stateHash("zapna.catalog.identity.category-state.v1", category.Scope.TenantID, category.Scope.StoreID, category.Scope.OutletID, category.CategoryID, string(category.Status))
}

func CatalogProductStateHash(product CatalogProduct) string {
	return stateHash("zapna.catalog.identity.product-state.v1", product.Scope.TenantID, product.Scope.StoreID, product.Scope.OutletID, product.ProductID, string(product.CatalogKind), product.ImageUploadID, string(product.Status))
}

func CatalogListingStateHash(listing CatalogListing) string {
	mrp, selling := "", ""
	if listing.MRPpaise != nil {
		mrp = fmt.Sprintf("%d", *listing.MRPpaise)
	}
	if listing.SellingPricePaise != nil {
		selling = fmt.Sprintf("%d", *listing.SellingPricePaise)
	}
	return stateHash("zapna.catalog.identity.listing-state.v1", listing.Scope.TenantID, listing.Scope.StoreID, listing.Scope.OutletID, listing.ListingID, listing.ProductID, listing.CategoryID, mrp, selling, fmt.Sprintf("%t", listing.IsOrderable), string(listing.PrimaryImageState), string(listing.Status), listing.SourceImportRunID, fmt.Sprintf("%d", listing.Version))
}

func CatalogStockStateHash(stock CatalogStockSnapshot) string {
	return stateHash("zapna.catalog.identity.stock-state.v1", stock.Scope.TenantID, stock.Scope.StoreID, stock.Scope.OutletID, stock.StockSnapshotID, stock.ListingID, stock.QuantityAvailable, string(stock.StockState), stock.SourceImportRunID, fmt.Sprintf("%d", stock.Version))
}
