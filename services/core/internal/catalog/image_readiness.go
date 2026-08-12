package catalog

import (
	"context"
	"errors"

	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

type ImageReadinessPurpose string

const (
	ImageReadinessPurposeCatalogPublish   ImageReadinessPurpose = "catalog_publish"
	ImageReadinessPurposeCustomerList     ImageReadinessPurpose = "customer_list"
	ImageReadinessPurposeCustomerDetail   ImageReadinessPurpose = "customer_detail"
	ImageReadinessPurposeCheckoutSnapshot ImageReadinessPurpose = "checkout_snapshot"
	ImageReadinessPurposeVisibility       ImageReadinessPurpose = "visibility"
)

var ErrImageReadinessUnavailable = errors.New("catalog image readiness unavailable")

// TransactionalImageReadinessResolver evaluates V2-029 readiness using the
// caller-owned catalog transaction. Implementations must not begin, commit, or
// roll back a transaction.
type TransactionalImageReadinessResolver interface {
	Resolve(context.Context, coredb.Tx, CatalogScope, string, ImageReadinessPurpose) (ImageReadiness, error)
	ResolveBatch(context.Context, coredb.Tx, CatalogScope, []string, ImageReadinessPurpose) (map[string]ImageReadiness, error)
}

type V2029TransactionalImageReadinessResolver struct{}

func (V2029TransactionalImageReadinessResolver) Resolve(
	ctx context.Context,
	tx coredb.Tx,
	scope CatalogScope,
	uploadID string,
	purpose ImageReadinessPurpose,
) (ImageReadiness, error) {
	if tx == nil {
		return ImageReadiness{}, ErrImageReadinessUnavailable
	}
	readiness, err := uploads.NewProductImageReadinessResolver(tx).Resolve(
		ctx,
		uploads.Scope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
		uploadID,
		uploads.ProductImageReadinessPurpose(purpose),
	)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ImageReadiness{}, ctxErr
		}
		return ImageReadiness{Reason: ImageReadinessNotFound}, nil
	}
	return ImageReadiness{
		Ready:           true,
		Reason:          ImageReadinessReady,
		PrimaryImageRef: primaryImageRefForPurpose(readiness.Variants, purpose),
	}, nil
}

func (resolver V2029TransactionalImageReadinessResolver) ResolveBatch(
	ctx context.Context,
	tx coredb.Tx,
	scope CatalogScope,
	uploadIDs []string,
	purpose ImageReadinessPurpose,
) (map[string]ImageReadiness, error) {
	if tx == nil {
		return nil, ErrImageReadinessUnavailable
	}
	results, err := uploads.NewProductImageReadinessResolver(tx).ResolveBatch(
		ctx,
		uploads.Scope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
		uploadIDs,
		uploads.ProductImageReadinessPurpose(purpose),
	)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		denied := make(map[string]ImageReadiness, len(uploadIDs))
		for _, uploadID := range uploadIDs {
			denied[uploadID] = ImageReadiness{Reason: ImageReadinessNotFound}
		}
		return denied, nil
	}
	readiness := make(map[string]ImageReadiness, len(results))
	for _, result := range results {
		decision := ImageReadiness{Reason: ImageReadinessNotFound}
		if result.Ready {
			decision = ImageReadiness{
				Ready:           true,
				Reason:          ImageReadinessReady,
				PrimaryImageRef: primaryImageRefForPurpose(result.Variants, purpose),
			}
		}
		readiness[result.UploadID] = decision
	}
	return readiness, nil
}

func primaryImageRefForPurpose(variants []uploads.ImageReadinessVariant, purpose ImageReadinessPurpose) string {
	target := uploads.VariantListing
	if purpose == ImageReadinessPurposeCustomerDetail {
		target = uploads.VariantDetail
	}
	for _, variant := range variants {
		if variant.Name == target {
			return variant.SafePublicRef
		}
	}
	return ""
}
