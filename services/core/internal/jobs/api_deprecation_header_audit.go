package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/zapna/core/internal/apiversioning"
)

type DeprecationHeaderAuditJob struct {
	Store DeprecationHeaderAuditStore
}

type DeprecationHeaderAuditFilter struct {
	RouteStatus   string
	SampleBefore  time.Time
	ExpectHeaders []string
}

type DeprecationHeaderAuditMiss struct {
	RoutePattern string
	Method       string
}

type DeprecationHeaderAuditStore interface {
	AuditDeprecatedRouteHeaders(context.Context, DeprecationHeaderAuditFilter) ([]DeprecationHeaderAuditMiss, error)
	RecordDeprecationHeaderAudit(context.Context, string, DeprecationHeaderAuditResult) error
}

type DeprecationHeaderAuditResult struct {
	Filter             DeprecationHeaderAuditFilter
	WindowStart        time.Time
	IdempotencyKey     string
	MissingHeaderCount int
	Misses             []DeprecationHeaderAuditMiss
}

func (DeprecationHeaderAuditJob) SampleFilter(now time.Time) DeprecationHeaderAuditFilter {
	return DeprecationHeaderAuditFilter{
		RouteStatus:  "deprecated",
		SampleBefore: now.UTC().Add(-1 * time.Hour),
		ExpectHeaders: []string{
			"Sunset",
			"Deprecation",
			"Link",
			"X-Zapna-Route-Status",
		},
	}
}

func (j DeprecationHeaderAuditJob) Run(ctx context.Context, now time.Time) (DeprecationHeaderAuditResult, error) {
	if j.Store == nil {
		return DeprecationHeaderAuditResult{}, errors.New("deprecation header audit store is required")
	}
	filter := j.SampleFilter(now)
	misses, err := j.Store.AuditDeprecatedRouteHeaders(ctx, filter)
	if err != nil {
		return DeprecationHeaderAuditResult{}, err
	}
	windowStart := scheduledJobWindowStart(now)
	result := DeprecationHeaderAuditResult{
		Filter:             filter,
		WindowStart:        windowStart,
		IdempotencyKey:     scheduledJobIdempotencyKey("api_deprecation_header_audit", windowStart, "deprecated-routes"),
		MissingHeaderCount: len(misses),
		Misses:             misses,
	}
	apiversioning.RecordDeprecationHeaderAuditMissing(len(misses))
	if err := j.Store.RecordDeprecationHeaderAudit(ctx, "api.deprecation_header_audit", result); err != nil {
		return DeprecationHeaderAuditResult{}, err
	}
	return result, nil
}
