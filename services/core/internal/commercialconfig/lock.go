package commercialconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

const commercialScopeLockNamespaceSeed int64 = 2039

const commercialScopeLockSQL = `
	SELECT pg_catalog.pg_advisory_xact_lock(
		pg_catalog.hashtextextended(
			$1::text || ':' || $2::text || ':' || $3::text,
			$4::bigint
		)
	)
`

var ErrScopeLock = errors.New("commercial_configuration_lock_failed")

func LockScope(ctx context.Context, tx db.Tx, scope tenantscope.Scope) error {
	if !scope.CanonicalUUIDs() {
		return ErrInvalidScope
	}
	if tx == nil {
		return ErrScopeLock
	}
	_, err := tx.Exec(
		ctx,
		commercialScopeLockSQL,
		scope.TenantID,
		scope.StoreID,
		scope.OutletID,
		commercialScopeLockNamespaceSeed,
	)
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("%w: %w", ErrScopeLock, context.Canceled)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrScopeLock, context.DeadlineExceeded)
	}
	return ErrScopeLock
}
