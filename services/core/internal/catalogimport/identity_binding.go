package catalogimport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/catalog"
)

const (
	catalogIdentityBindingHashDomain    = "zapna.catalog-import.identity-binding.v1"
	catalogIdentityBindingSetHashDomain = "zapna.catalog-import.identity-binding-set.v1"
)

var ErrCatalogIdentityBindingInvalid = errors.New("catalog_import.identity_binding_invalid")

type BindCatalogIdentityCommand struct {
	ImportRunID          string                            `json:"import_run_id"`
	DecisionID           string                            `json:"decision_id"`
	ExpectedRunVersion   uint64                            `json:"expected_run_version"`
	ExpectedRowVersion   uint64                            `json:"expected_row_version"`
	IdempotencyKey       string                            `json:"-"`
	CanonicalRequestHash string                            `json:"-"`
	Selections           catalog.CatalogRowIdentityRequest `json:"selections"`
}

type CatalogIdentityBindingResult struct {
	Binding                CatalogIdentityBinding `json:"binding"`
	IdentityBindingSetHash string                 `json:"identity_binding_set_hash"`
	RunVersion             uint64                 `json:"run_version"`
}

// CatalogIdentityBinding is the immutable, product-owned identity decision
// handed to the catalog publisher. It contains no source-row or matching
// inputs; every entity coordinate is explicit and was resolved under the
// V2-024 transaction binder.
type CatalogIdentityBinding struct {
	BindingID       string               `json:"binding_id"`
	ImportRunID     string               `json:"import_run_id"`
	DecisionID      string               `json:"decision_id"`
	StagedRowID     string               `json:"staged_row_id"`
	DecisionVersion uint64               `json:"decision_version"`
	ApprovedRowHash string               `json:"approved_row_hash"`
	Category        CatalogEntityBinding `json:"category"`
	Product         CatalogEntityBinding `json:"product"`
	Listing         CatalogEntityBinding `json:"listing"`
	Stock           CatalogEntityBinding `json:"stock"`
	ResolverVersion string               `json:"resolver_version"`
	BindingHash     string               `json:"binding_hash"`
	BindingVersion  uint64               `json:"binding_version"`
}

// CatalogEntityBinding is the closed identity vocabulary shared with V2-024.
// The relationship IDs are populated only on listing/product and stock rows;
// category and product have no implicit relationship fields.
type CatalogEntityBinding struct {
	Disposition       catalog.CatalogIdentityDisposition `json:"disposition"`
	EntityID          string                             `json:"entity_id"`
	ExpectedStateHash string                             `json:"expected_state_hash"`
	ExpectedVersion   uint64                             `json:"expected_version"`
	RenameIntent      catalog.CatalogRenameIntent        `json:"rename_intent"`
	ApprovedName      string                             `json:"approved_name,omitempty"`
	ProductID         string                             `json:"product_id,omitempty"`
	CategoryID        string                             `json:"category_id,omitempty"`
	ListingID         string                             `json:"listing_id,omitempty"`
}

// ApplyLedgerIdentityAgreement is the exact cross-authority agreement used by
// apply and recovery. A count or a lookup key alone is not sufficient.
type ApplyLedgerIdentityAgreement struct {
	ApplyLedgerID           string `json:"apply_ledger_id"`
	IdentityBindingSetHash  string `json:"identity_binding_set_hash"`
	CatalogPublishInputHash string `json:"catalog_publish_input_hash"`
	CatalogPublishLedgerID  string `json:"catalog_publish_ledger_id"`
	StoredResponseHash      string `json:"stored_response_hash"`
}

// Validate checks the complete immutable binding shape without accepting
// values that could cause catalog auto-matching or scope inference.
func ValidateCatalogIdentityBinding(scope Scope, binding CatalogIdentityBinding) error {
	normalized, hash, err := normalizeIdentityBinding(scope, binding, false)
	if err != nil {
		return err
	}
	if normalized.BindingHash == "" {
		return invalidIdentityBinding("binding_hash", "required")
	}
	if normalized.BindingHash != hash {
		return invalidIdentityBinding("binding_hash", "mismatch")
	}
	return nil
}

// NormalizeCatalogIdentityBinding canonicalizes UUID/string fields and fills
// BindingHash when it is omitted. A supplied hash must match the canonical
// value exactly.
func NormalizeCatalogIdentityBinding(scope Scope, binding CatalogIdentityBinding) (CatalogIdentityBinding, error) {
	normalized, hash, err := normalizeIdentityBinding(scope, binding, true)
	if err != nil {
		return CatalogIdentityBinding{}, err
	}
	if normalized.BindingHash != "" && normalized.BindingHash != hash {
		return CatalogIdentityBinding{}, invalidIdentityBinding("binding_hash", "mismatch")
	}
	normalized.BindingHash = hash
	return normalized, nil
}

// ComputeCatalogIdentityBindingHash returns the domain-separated hash of all
// publish-relevant identity facts. BindingHash itself and the mutable version
// are deliberately excluded from the value being hashed.
func ComputeCatalogIdentityBindingHash(scope Scope, binding CatalogIdentityBinding) (string, error) {
	normalized, _, err := normalizeIdentityBinding(scope, binding, false)
	if err != nil {
		return "", err
	}
	return hashLengthPrefixed(catalogIdentityBindingHashDomain, identityBindingHashFields(scope, normalized)...), nil
}

// CatalogIdentityBindingHash is a method-shaped alias useful to product and
// persistence callers that already hold one binding value.
func (binding CatalogIdentityBinding) CatalogIdentityBindingHash(scope Scope) (string, error) {
	return ComputeCatalogIdentityBindingHash(scope, binding)
}

// ComputeCatalogIdentityBindingSetHash canonicalizes and hashes the complete
// accepted set in stable (staged row, decision, binding) order.
func ComputeCatalogIdentityBindingSetHash(scope Scope, importRunID string, runVersion uint64, bindings []CatalogIdentityBinding) (string, error) {
	tenantID, storeID, outletID, err := normalizeIdentityScope(scope)
	if err != nil {
		return "", err
	}
	if runVersion == 0 {
		return "", invalidIdentityBinding("run_version", "zero")
	}
	runID, err := normalizeUUID("import_run_id", importRunID)
	if err != nil {
		return "", err
	}
	if bindings == nil {
		return "", invalidIdentityBinding("bindings", "nil")
	}
	normalized := make([]CatalogIdentityBinding, len(bindings))
	seenBinding := make(map[string]struct{}, len(bindings))
	seenDecision := make(map[string]struct{}, len(bindings))
	seenRow := make(map[string]struct{}, len(bindings))
	for index, binding := range bindings {
		value, err := NormalizeCatalogIdentityBinding(scope, binding)
		if err != nil {
			return "", err
		}
		if value.ImportRunID != runID {
			return "", invalidIdentityBinding("import_run_id", "set_mismatch")
		}
		for name, id := range map[string]string{
			"binding_id":    value.BindingID,
			"decision_id":   value.DecisionID,
			"staged_row_id": value.StagedRowID,
		} {
			var seen map[string]struct{}
			switch name {
			case "binding_id":
				seen = seenBinding
			case "decision_id":
				seen = seenDecision
			default:
				seen = seenRow
			}
			if _, exists := seen[id]; exists {
				return "", invalidIdentityBinding(name, "duplicate")
			}
			seen[id] = struct{}{}
		}
		normalized[index] = value
	}
	sort.SliceStable(normalized, func(left, right int) bool {
		if normalized[left].StagedRowID != normalized[right].StagedRowID {
			return normalized[left].StagedRowID < normalized[right].StagedRowID
		}
		if normalized[left].DecisionID != normalized[right].DecisionID {
			return normalized[left].DecisionID < normalized[right].DecisionID
		}
		return normalized[left].BindingID < normalized[right].BindingID
	})
	fields := []string{tenantID, storeID, outletID, runID, fmt.Sprintf("%d", runVersion)}
	for _, binding := range normalized {
		fields = append(fields,
			binding.StagedRowID,
			binding.DecisionID,
			binding.BindingID,
			binding.BindingHash,
			fmt.Sprintf("%d", binding.BindingVersion),
		)
	}
	return hashLengthPrefixed(catalogIdentityBindingSetHashDomain, fields...), nil
}

func catalogIdentityBindingRequestHash(scope Scope, command BindCatalogIdentityCommand) (string, error) {
	selection, err := json.Marshal(command.Selections)
	if err != nil {
		return "", err
	}
	return domainHash(
		"zapna.catalog-import.identity-binding-request.v1",
		[]byte(scope.TenantID), []byte(scope.StoreID), []byte(scope.OutletID),
		[]byte(scope.ActorID), []byte(command.ImportRunID), []byte(command.DecisionID),
		uint64Bytes(command.ExpectedRunVersion), uint64Bytes(command.ExpectedRowVersion), selection,
	)
}

// IdentityBindingSetHash is a short alias for callers that use the vocabulary
// from the V2-024 catalog contract.
func IdentityBindingSetHash(scope Scope, importRunID string, runVersion uint64, bindings []CatalogIdentityBinding) (string, error) {
	return ComputeCatalogIdentityBindingSetHash(scope, importRunID, runVersion, bindings)
}

func CloneCatalogIdentityBinding(binding CatalogIdentityBinding) CatalogIdentityBinding {
	return binding
}

func CloneCatalogIdentityBindings(bindings []CatalogIdentityBinding) []CatalogIdentityBinding {
	if bindings == nil {
		return nil
	}
	return append([]CatalogIdentityBinding(nil), bindings...)
}

func normalizeIdentityBinding(scope Scope, binding CatalogIdentityBinding, fillHash bool) (CatalogIdentityBinding, string, error) {
	if _, _, _, err := normalizeIdentityScope(scope); err != nil {
		return CatalogIdentityBinding{}, "", err
	}
	var err error
	for name, value := range map[string]string{
		"binding_id":    binding.BindingID,
		"import_run_id": binding.ImportRunID,
		"decision_id":   binding.DecisionID,
		"staged_row_id": binding.StagedRowID,
	} {
		normalized, normalizeErr := normalizeUUID(name, value)
		if normalizeErr != nil {
			return CatalogIdentityBinding{}, "", normalizeErr
		}
		switch name {
		case "binding_id":
			binding.BindingID = normalized
		case "import_run_id":
			binding.ImportRunID = normalized
		case "decision_id":
			binding.DecisionID = normalized
		case "staged_row_id":
			binding.StagedRowID = normalized
		}
	}
	if binding.DecisionVersion == 0 {
		return CatalogIdentityBinding{}, "", invalidIdentityBinding("decision_version", "zero")
	}
	if binding.BindingVersion == 0 {
		return CatalogIdentityBinding{}, "", invalidIdentityBinding("binding_version", "zero")
	}
	binding.ApprovedRowHash = strings.TrimSpace(binding.ApprovedRowHash)
	if !validSHA256Digest(binding.ApprovedRowHash) {
		return CatalogIdentityBinding{}, "", invalidIdentityBinding("approved_row_hash", "invalid_sha256")
	}
	binding.ResolverVersion = strings.TrimSpace(binding.ResolverVersion)
	if binding.ResolverVersion == "" {
		return CatalogIdentityBinding{}, "", invalidIdentityBinding("resolver_version", "required")
	}
	for name, value := range map[string]string{"binding_hash": binding.BindingHash} {
		if strings.TrimSpace(value) != "" && !validSHA256Digest(strings.TrimSpace(value)) {
			return CatalogIdentityBinding{}, "", invalidIdentityBinding(name, "invalid_sha256")
		}
	}
	binding.BindingHash = strings.TrimSpace(binding.BindingHash)
	if binding.Category, err = normalizeCatalogEntityBinding("category", catalog.CatalogEntityCategory, binding.Category); err != nil {
		return CatalogIdentityBinding{}, "", err
	}
	if binding.Product, err = normalizeCatalogEntityBinding("product", catalog.CatalogEntityProduct, binding.Product); err != nil {
		return CatalogIdentityBinding{}, "", err
	}
	if binding.Listing, err = normalizeCatalogEntityBinding("listing", catalog.CatalogEntityListing, binding.Listing); err != nil {
		return CatalogIdentityBinding{}, "", err
	}
	if binding.Stock, err = normalizeCatalogEntityBinding("stock", catalog.CatalogEntityStock, binding.Stock); err != nil {
		return CatalogIdentityBinding{}, "", err
	}
	if binding.Listing.ProductID != binding.Product.EntityID || binding.Listing.CategoryID != binding.Category.EntityID || binding.Stock.ListingID != binding.Listing.EntityID {
		return CatalogIdentityBinding{}, "", invalidIdentityBinding("relationships", "mismatch")
	}
	seen := map[string]catalog.CatalogEntityKind{}
	for kind, entity := range map[catalog.CatalogEntityKind]CatalogEntityBinding{
		catalog.CatalogEntityCategory: binding.Category,
		catalog.CatalogEntityProduct:  binding.Product,
		catalog.CatalogEntityListing:  binding.Listing,
		catalog.CatalogEntityStock:    binding.Stock,
	} {
		if prior, exists := seen[entity.EntityID]; exists && prior != kind {
			return CatalogIdentityBinding{}, "", invalidIdentityBinding("entity_id", "cross_kind_duplicate")
		}
		seen[entity.EntityID] = kind
	}
	hash := hashLengthPrefixed(catalogIdentityBindingHashDomain, identityBindingHashFields(scope, binding)...)
	if !fillHash && binding.BindingHash != "" && binding.BindingHash != hash {
		return CatalogIdentityBinding{}, "", invalidIdentityBinding("binding_hash", "mismatch")
	}
	return binding, hash, nil
}

func normalizeIdentityScope(scope Scope) (string, string, string, error) {
	tenantID, err := normalizeUUID("tenant_id", scope.TenantID)
	if err != nil {
		return "", "", "", err
	}
	storeID, err := normalizeUUID("store_id", scope.StoreID)
	if err != nil {
		return "", "", "", err
	}
	outletID, err := normalizeUUID("outlet_id", scope.OutletID)
	if err != nil {
		return "", "", "", err
	}
	return tenantID, storeID, outletID, nil
}

func normalizeCatalogEntityBinding(name string, kind catalog.CatalogEntityKind, entity CatalogEntityBinding) (CatalogEntityBinding, error) {
	entity.ApprovedName = strings.TrimSpace(entity.ApprovedName)
	entity.ExpectedStateHash = strings.TrimSpace(entity.ExpectedStateHash)
	if !validSHA256Digest(entity.ExpectedStateHash) {
		return CatalogEntityBinding{}, invalidIdentityBinding(name+".expected_state_hash", "invalid_sha256")
	}
	if entity.Disposition != catalog.CatalogIdentityExisting && entity.Disposition != catalog.CatalogIdentityCreateNew {
		return CatalogEntityBinding{}, invalidIdentityBinding(name+".disposition", "unsupported")
	}
	var err error
	if entity.EntityID, err = normalizeUUID(name+".entity_id", entity.EntityID); err != nil {
		return CatalogEntityBinding{}, err
	}
	if entity.Disposition == catalog.CatalogIdentityCreateNew {
		parsed, parseErr := uuid.Parse(entity.EntityID)
		if parseErr != nil || parsed.Version() != 4 || parsed == uuid.Nil {
			return CatalogEntityBinding{}, invalidIdentityBinding(name+".entity_id", "create_new_requires_uuid_v4")
		}
	}
	for field, value := range map[string]string{"product_id": entity.ProductID, "category_id": entity.CategoryID, "listing_id": entity.ListingID} {
		if strings.TrimSpace(value) == "" {
			continue
		}
		normalized, normalizeErr := normalizeUUID(name+"."+field, value)
		if normalizeErr != nil {
			return CatalogEntityBinding{}, normalizeErr
		}
		switch field {
		case "product_id":
			entity.ProductID = normalized
		case "category_id":
			entity.CategoryID = normalized
		case "listing_id":
			entity.ListingID = normalized
		}
	}
	if entity.Disposition == catalog.CatalogIdentityCreateNew {
		if entity.ExpectedVersion != 0 || entity.RenameIntent != catalog.CatalogRenameNotApplicable || entity.ApprovedName != "" {
			return CatalogEntityBinding{}, invalidIdentityBinding(name, "create_new_fields")
		}
	} else {
		switch kind {
		case catalog.CatalogEntityCategory, catalog.CatalogEntityProduct:
			if entity.ExpectedVersion != 0 || entity.ApprovedName == "" || (entity.RenameIntent != catalog.CatalogRenamePreserve && entity.RenameIntent != catalog.CatalogRenameToApprovedDisplay) {
				return CatalogEntityBinding{}, invalidIdentityBinding(name, "rename_or_version")
			}
		case catalog.CatalogEntityListing, catalog.CatalogEntityStock:
			if entity.ExpectedVersion == 0 || entity.RenameIntent != catalog.CatalogRenameNotApplicable || entity.ApprovedName != "" {
				return CatalogEntityBinding{}, invalidIdentityBinding(name, "rename_or_version")
			}
		}
	}
	switch kind {
	case catalog.CatalogEntityCategory, catalog.CatalogEntityProduct:
		if entity.ProductID != "" || entity.CategoryID != "" || entity.ListingID != "" {
			return CatalogEntityBinding{}, invalidIdentityBinding(name, "unexpected_relationship")
		}
	case catalog.CatalogEntityListing:
		if entity.ProductID == "" || entity.CategoryID == "" || entity.ListingID != "" {
			return CatalogEntityBinding{}, invalidIdentityBinding(name, "listing_relationship")
		}
	case catalog.CatalogEntityStock:
		if entity.ListingID == "" || entity.ProductID != "" || entity.CategoryID != "" {
			return CatalogEntityBinding{}, invalidIdentityBinding(name, "stock_relationship")
		}
	}
	return entity, nil
}

func identityBindingHashFields(scope Scope, binding CatalogIdentityBinding) []string {
	tenantID, storeID, outletID, err := normalizeIdentityScope(scope)
	if err != nil {
		tenantID, storeID, outletID = scope.TenantID, scope.StoreID, scope.OutletID
	}
	fields := []string{
		tenantID, storeID, outletID,
		binding.ImportRunID, binding.DecisionID, binding.StagedRowID,
		fmt.Sprintf("%d", binding.DecisionVersion), binding.ApprovedRowHash,
	}
	fields = append(fields, identityEntityHashFields(binding.Category)...)
	fields = append(fields, identityEntityHashFields(binding.Product)...)
	fields = append(fields, identityEntityHashFields(binding.Listing)...)
	fields = append(fields, identityEntityHashFields(binding.Stock)...)
	fields = append(fields, binding.ResolverVersion)
	return fields
}

func identityEntityHashFields(entity CatalogEntityBinding) []string {
	return []string{
		string(entity.Disposition), entity.EntityID, entity.ExpectedStateHash,
		fmt.Sprintf("%d", entity.ExpectedVersion), string(entity.RenameIntent),
		entity.ApprovedName, entity.ProductID, entity.CategoryID, entity.ListingID,
	}
}

func hashLengthPrefixed(domain string, fields ...string) string {
	hash := sha256.New()
	write := func(value string) { fmt.Fprintf(hash, "%d:", len(value)); _, _ = hash.Write([]byte(value)) }
	write(domain)
	for _, field := range fields {
		write(field)
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil))
}

func invalidIdentityBinding(field, reason string) error {
	return fmt.Errorf("%w: field=%s reason=%s", ErrCatalogIdentityBindingInvalid, field, reason)
}
