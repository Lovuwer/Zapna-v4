package db

import v2029sqlc "github.com/zapna/core/internal/db/v2029sqlc"

// V2029QueryModule is the complete generated V2-029 persistence contract.
// Keeping it separate from Queries lets later generated domains compose without
// adding nullable anonymous interfaces to the shared handwritten query type.
type V2029QueryModule interface {
	v2029sqlc.Querier
}

// NewV2029Queries constructs the namespaced V2-029 query module. A missing
// database is a programming error and fails at the composition boundary rather
// than at an unrelated first query call.
func NewV2029Queries(database v2029sqlc.DBTX) V2029QueryModule {
	if database == nil {
		panic("db: NewV2029Queries requires a database")
	}
	return v2029sqlc.New(database)
}
