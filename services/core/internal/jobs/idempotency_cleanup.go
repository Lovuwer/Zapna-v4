package jobs

import (
	"context"
	"errors"
	"time"
)

var (
	ErrDryRunRequired = errors.New("idempotency cleanup requires a fresh dry-run count before deletion")
	ErrDryRunMismatch = errors.New("idempotency cleanup dry-run confirmation does not match current cutoff")
)

type IdempotencyCleanupStore interface {
	CountExpired(context.Context, IdempotencyCleanupFilter) (int64, error)
	DeleteExpired(context.Context, IdempotencyCleanupFilter) (int64, error)
}

type IdempotencyCleanupFilter struct {
	Now                        time.Time
	ExpiresBefore              time.Time
	ExcludeRetentionHolds      bool
	ExcludeReconciliationHolds bool
}

type IdempotencyCleanupOptions struct {
	DryRun                    bool
	ConfirmedDryRunCount      int64
	ConfirmedDryRunBeforeTime time.Time
}

type IdempotencyCleanupResult struct {
	Matched       int64
	Deleted       int64
	DryRun        bool
	ExpiresBefore time.Time
}

type IdempotencyCleanupJob struct {
	Store IdempotencyCleanupStore
	Now   func() time.Time
}

func (j IdempotencyCleanupJob) Run(ctx context.Context, options IdempotencyCleanupOptions) (IdempotencyCleanupResult, error) {
	if j.Store == nil {
		return IdempotencyCleanupResult{}, errors.New("idempotency cleanup store is required")
	}
	now := time.Now
	if j.Now != nil {
		now = j.Now
	}
	current := now()
	if !options.DryRun && !options.ConfirmedDryRunBeforeTime.IsZero() {
		current = options.ConfirmedDryRunBeforeTime
	}
	filter := IdempotencyCleanupFilter{
		Now:                        current,
		ExpiresBefore:              current,
		ExcludeRetentionHolds:      true,
		ExcludeReconciliationHolds: true,
	}
	if options.DryRun {
		count, err := j.Store.CountExpired(ctx, filter)
		if err != nil {
			return IdempotencyCleanupResult{}, err
		}
		return IdempotencyCleanupResult{Matched: count, DryRun: true, ExpiresBefore: filter.ExpiresBefore}, nil
	}
	if options.ConfirmedDryRunCount <= 0 || options.ConfirmedDryRunBeforeTime.IsZero() {
		return IdempotencyCleanupResult{}, ErrDryRunRequired
	}
	if !options.ConfirmedDryRunBeforeTime.Equal(filter.ExpiresBefore) {
		return IdempotencyCleanupResult{}, ErrDryRunMismatch
	}
	count, err := j.Store.CountExpired(ctx, filter)
	if err != nil {
		return IdempotencyCleanupResult{}, err
	}
	if count != options.ConfirmedDryRunCount {
		return IdempotencyCleanupResult{}, ErrDryRunMismatch
	}
	deleted, err := j.Store.DeleteExpired(ctx, filter)
	if err != nil {
		return IdempotencyCleanupResult{}, err
	}
	return IdempotencyCleanupResult{Matched: count, Deleted: deleted, ExpiresBefore: filter.ExpiresBefore}, nil
}
