package commercialconfig

import (
	"context"
	"errors"
	"strings"

	"github.com/zapna/core/internal/tenantscope"
)

const maxReadContextLength = 256

var (
	ErrInvalidReadQuery = errors.New("commercial_configuration_read_invalid")
	ErrCurrentNotFound  = errors.New("commercial_configuration_not_found")
	ErrCurrentCorrupt   = errors.New("commercial_configuration_corrupt")
	ErrCurrentRead      = errors.New("commercial_configuration_read_failed")
)

type ReadCurrentQuery struct {
	Scope     tenantscope.Scope
	RequestID string
	ActorID   string
}

type Reader interface {
	ReadCurrent(context.Context, ReadCurrentQuery) (Facts, error)
}

// CurrentSnapshotReader exposes outlet existence separately from configured
// commercial facts.  It is intentionally additive so existing transaction
// reader callers keep the established Reader contract.
type CurrentSnapshotReader interface {
	ReadCurrentSnapshot(context.Context, ReadCurrentQuery) (CurrentSnapshot, error)
}

func validateReadCurrentQuery(query ReadCurrentQuery) error {
	if !query.Scope.CanonicalUUIDs() {
		return ErrInvalidScope
	}
	if !validReadContext(query.RequestID) || !validReadContext(query.ActorID) {
		return ErrInvalidReadQuery
	}
	return nil
}

func validReadContext(value string) bool {
	return value != "" &&
		len(value) <= maxReadContextLength &&
		strings.TrimSpace(value) == value
}
