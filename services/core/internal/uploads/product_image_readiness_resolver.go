package uploads

import (
	"context"
	"errors"

	coredb "github.com/zapna/core/internal/db"
)

const ProductImageReadinessBatchLimit = 100

type ProductImageReadinessPurpose string

const (
	ProductImageReadinessPurposeInternalRead     ProductImageReadinessPurpose = "internal_read"
	ProductImageReadinessPurposeCatalogPublish   ProductImageReadinessPurpose = "catalog_publish"
	ProductImageReadinessPurposeCatalogRead      ProductImageReadinessPurpose = "catalog_read"
	ProductImageReadinessPurposeCustomerList     ProductImageReadinessPurpose = "customer_list"
	ProductImageReadinessPurposeCustomerDetail   ProductImageReadinessPurpose = "customer_detail"
	ProductImageReadinessPurposeCheckoutSnapshot ProductImageReadinessPurpose = "checkout_snapshot"
	ProductImageReadinessPurposeVisibility       ProductImageReadinessPurpose = "visibility"
)

type ProductImageReadinessBatchResult struct {
	UploadID string
	Ready    bool
	Variants []ImageReadinessVariant
}

type productImageReadinessSource interface {
	UploadMaintenanceGate
	GetSafeMetadata(context.Context, Scope, string) (uploadRecord, error)
	GetProductImageReadiness(context.Context, Scope, string) (uploadRecord, error)
	ListProductImageVariants(context.Context, Scope, string) ([]ImageReadinessVariant, error)
	GuardSnapshot(context.Context, Scope) GuardSnapshot
}

// ProductImageReadinessResolver evaluates V2-029 image readiness on the
// transaction supplied by its caller. It never opens, commits, or rolls back a
// transaction and writes no audit event.
type ProductImageReadinessResolver struct {
	source       productImageReadinessSource
	observeGuard func(GuardSnapshot)
}

func NewProductImageReadinessResolver(tx coredb.Tx) ProductImageReadinessResolver {
	if tx == nil {
		return ProductImageReadinessResolver{}
	}
	return ProductImageReadinessResolver{
		source: postgresUploadTransaction{tx: tx, queries: coredb.NewV2029Queries(tx)},
	}
}

func (resolver ProductImageReadinessResolver) Resolve(
	ctx context.Context,
	scope Scope,
	uploadID string,
	purpose ProductImageReadinessPurpose,
) (ProductImageReadiness, error) {
	if err := validateProductImageReadinessRequest(ctx, resolver.source, scope, []string{uploadID}, purpose); err != nil {
		return ProductImageReadiness{}, err
	}
	readiness, err := resolver.resolve(ctx, scope, uploadID)
	if err == nil {
		return readiness, nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ProductImageReadiness{}, ctxErr
	}
	return ProductImageReadiness{}, mapReadinessError(err)
}

func (resolver ProductImageReadinessResolver) ResolveBatch(
	ctx context.Context,
	scope Scope,
	uploadIDs []string,
	purpose ProductImageReadinessPurpose,
) ([]ProductImageReadinessBatchResult, error) {
	if len(uploadIDs) == 0 || len(uploadIDs) > ProductImageReadinessBatchLimit {
		return nil, ErrUploadConfiguration
	}
	if err := validateProductImageReadinessRequest(ctx, resolver.source, scope, uploadIDs, purpose); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(uploadIDs))
	for _, uploadID := range uploadIDs {
		if _, duplicate := seen[uploadID]; duplicate {
			return nil, ErrUploadConfiguration
		}
		seen[uploadID] = struct{}{}
	}

	results := make([]ProductImageReadinessBatchResult, 0, len(uploadIDs))
	for _, uploadID := range uploadIDs {
		readiness, err := resolver.resolve(ctx, scope, uploadID)
		if err == nil {
			results = append(results, ProductImageReadinessBatchResult{
				UploadID: uploadID,
				Ready:    true,
				Variants: append([]ImageReadinessVariant(nil), readiness.Variants...),
			})
			continue
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if !isProductImageReadinessUnavailable(err) {
			return nil, mapReadinessError(err)
		}
		results = append(results, ProductImageReadinessBatchResult{UploadID: uploadID})
	}
	return results, nil
}

func (resolver ProductImageReadinessResolver) resolve(
	ctx context.Context,
	scope Scope,
	uploadID string,
) (ProductImageReadiness, error) {
	if err := requireUploadRuntimeAllowed(ctx, resolver.source, scope); err != nil {
		return ProductImageReadiness{}, err
	}
	record, err := resolver.source.GetProductImageReadiness(ctx, scope, uploadID)
	if err != nil {
		return ProductImageReadiness{}, classifyReadinessMiss(ctx, resolver.source, scope, uploadID, KindProductImage, err)
	}
	readiness, err := safeReadinessFromRecord(record, KindProductImage)
	if err != nil {
		return ProductImageReadiness{}, err
	}
	guard := resolver.source.GuardSnapshot(ctx, scope)
	if resolver.observeGuard != nil {
		resolver.observeGuard(guard)
	}
	if !guard.Healthy() {
		return ProductImageReadiness{}, ErrUploadDependency
	}
	if !guard.PublicVariantsEnabled() {
		return ProductImageReadiness{}, ProblemFeatureDisabled
	}
	variants, err := resolver.source.ListProductImageVariants(ctx, scope, uploadID)
	if err != nil {
		return ProductImageReadiness{}, err
	}
	variants, err = canonicalImageReadinessVariants(variants)
	if err != nil {
		return ProductImageReadiness{}, err
	}
	return ProductImageReadiness{
		Scope: readiness.Scope, UploadID: readiness.UploadID, ContentSHA256: readiness.ContentSHA256,
		ReadyAt: readiness.ReadyAt, Variants: variants,
	}, nil
}

func validateProductImageReadinessRequest(
	ctx context.Context,
	source productImageReadinessSource,
	scope Scope,
	uploadIDs []string,
	purpose ProductImageReadinessPurpose,
) error {
	if ctx == nil || source == nil || !scope.CanonicalUUIDs() || !knownProductImageReadinessPurpose(purpose) {
		return ErrUploadConfiguration
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, uploadID := range uploadIDs {
		if !canonicalUUID(uploadID) {
			return ErrUploadConfiguration
		}
	}
	return nil
}

func knownProductImageReadinessPurpose(purpose ProductImageReadinessPurpose) bool {
	switch purpose {
	case ProductImageReadinessPurposeInternalRead,
		ProductImageReadinessPurposeCatalogPublish,
		ProductImageReadinessPurposeCatalogRead,
		ProductImageReadinessPurposeCustomerList,
		ProductImageReadinessPurposeCustomerDetail,
		ProductImageReadinessPurposeCheckoutSnapshot,
		ProductImageReadinessPurposeVisibility:
		return true
	default:
		return false
	}
}

func isProductImageReadinessUnavailable(err error) bool {
	if errors.Is(err, ErrUploadNotFound) ||
		errors.Is(err, ErrUploadDependency) ||
		errors.Is(err, ErrUploadMaintenanceActive) ||
		errors.Is(err, ErrUploadMaintenanceDependency) {
		return true
	}
	for _, problem := range ProblemCodes() {
		if errors.Is(err, problem) {
			return true
		}
	}
	return false
}
