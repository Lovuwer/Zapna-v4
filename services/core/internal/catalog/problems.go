package catalog

import "github.com/zapna/core/internal/domainvalidation"

type ProblemCode string

const (
	ProblemListingNotFound     ProblemCode = "catalog.listing_not_found"
	ProblemListingNotPublished ProblemCode = "catalog.listing_not_published"
	ProblemPriceAboveMRP       ProblemCode = "catalog.price_above_mrp"
	ProblemStockUnavailable    ProblemCode = "catalog.stock_unavailable"
	ProblemStockUnknown        ProblemCode = "catalog.stock_unknown"
	ProblemStaleVersion        ProblemCode = "catalog.stale_version"
	ProblemWrongStoreOrOutlet  ProblemCode = "catalog.wrong_store_or_outlet"
	ProblemPublishNotApproved  ProblemCode = "catalog.publish_not_approved"
	ProblemFeatureDisabled     ProblemCode = "catalog.feature_disabled"
)

func (code ProblemCode) Error() string {
	return string(code)
}

func ProblemCodes() []ProblemCode {
	return []ProblemCode{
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
}

type ValidationIssue = domainvalidation.Issue[ProblemCode]
type ValidationResult = domainvalidation.Result[ProblemCode]

func okResult() ValidationResult {
	return domainvalidation.OK[ProblemCode]()
}

func problem(code ProblemCode, field string, reason string) ValidationResult {
	return domainvalidation.Problem(code, field, reason)
}
