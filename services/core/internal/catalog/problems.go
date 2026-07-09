package catalog

import "strings"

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

type ValidationIssue struct {
	ProblemCode ProblemCode
	Field       string
	ReasonCode  string
}

func (issue ValidationIssue) Error() string {
	parts := []string{string(issue.ProblemCode)}
	if strings.TrimSpace(issue.Field) != "" {
		parts = append(parts, "field="+issue.Field)
	}
	if strings.TrimSpace(issue.ReasonCode) != "" {
		parts = append(parts, "reason="+issue.ReasonCode)
	}
	return strings.Join(parts, " ")
}

func (issue ValidationIssue) Is(target error) bool {
	code, ok := target.(ProblemCode)
	return ok && issue.ProblemCode == code
}

type ValidationResult struct {
	Issues []ValidationIssue
}

func (result ValidationResult) OK() bool {
	return len(result.Issues) == 0
}

func okResult() ValidationResult {
	return ValidationResult{}
}

func problem(code ProblemCode, field string, reason string) ValidationResult {
	return ValidationResult{Issues: []ValidationIssue{{
		ProblemCode: code,
		Field:       field,
		ReasonCode:  reason,
	}}}
}
