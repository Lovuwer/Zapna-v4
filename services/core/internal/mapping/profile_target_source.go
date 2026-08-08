package mapping

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/authstepup"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/db/v2035sqlc"
	"github.com/zapna/core/internal/tenantscope"
)

type mappingProfileTargetScopeKey struct{}

type MappingProfileTargetFacts struct {
	Scope        Scope
	ProfileID    string
	StateVersion int64
	Exists       bool
}

type MappingProfileTargetFactsReader interface {
	LoadMappingProfileTargetFacts(context.Context, Scope, string) (MappingProfileTargetFacts, error)
}

type MappingProfileTenantTargetFactsReader interface {
	LoadMappingProfileTargetFactsForTenant(context.Context, string, string) (MappingProfileTargetFacts, error)
}

type MappingProfileTargetSource struct {
	reader MappingProfileTargetFactsReader
}

func NewMappingProfileTargetSource(reader MappingProfileTargetFactsReader) *MappingProfileTargetSource {
	return &MappingProfileTargetSource{reader: reader}
}

func contextWithMappingProfileTargetScope(ctx context.Context, scope Scope) context.Context {
	return context.WithValue(ctx, mappingProfileTargetScopeKey{}, scope)
}

func (source *MappingProfileTargetSource) LoadStepUpResourceTarget(
	ctx context.Context,
	targetType string,
	targetID string,
) (authstepup.ResourceTarget, error) {
	scope, ok := ctx.Value(mappingProfileTargetScopeKey{}).(Scope)
	if source == nil || source.reader == nil ||
		targetType != mappingProfileTargetType || !canonicalMappingUUID(targetID) {
		return authstepup.ResourceTarget{}, ErrMappingAuthorization
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	if !canonicalMappingUUID(lookup.TenantID) ||
		!canonicalMappingUUID(lookup.ActorID) ||
		!canonicalMappingUUID(lookup.RequestID) {
		return authstepup.ResourceTarget{}, ErrMappingAuthorization
	}
	var facts MappingProfileTargetFacts
	var err error
	if ok && scope.valid() {
		if lookup.TenantID != scope.TenantID {
			return authstepup.ResourceTarget{}, ErrMappingAuthorization
		}
		facts, err = source.reader.LoadMappingProfileTargetFacts(ctx, scope, targetID)
	} else {
		tenantReader, supported := source.reader.(MappingProfileTenantTargetFactsReader)
		if !supported {
			return authstepup.ResourceTarget{}, ErrMappingAuthorization
		}
		facts, err = tenantReader.LoadMappingProfileTargetFactsForTenant(
			ctx,
			lookup.TenantID,
			targetID,
		)
	}
	if err != nil {
		return authstepup.ResourceTarget{}, err
	}
	if !facts.Exists {
		return authstepup.ResourceTarget{}, nil
	}
	if !facts.Scope.valid() ||
		facts.Scope.TenantID != lookup.TenantID ||
		(ok && scope.valid() && facts.Scope != scope) ||
		facts.ProfileID != targetID ||
		facts.StateVersion < 1 {
		return authstepup.ResourceTarget{}, ErrMappingAuthorization
	}
	version := uint64(facts.StateVersion)
	return authstepup.ResourceTarget{
		TargetType:           mappingProfileTargetType,
		TargetID:             facts.ProfileID,
		TenantID:             facts.Scope.TenantID,
		Scope:                tenantscope.Scope(facts.Scope),
		AuthoritativeVersion: &version,
		Exists:               true,
	}, nil
}

func (store *PostgresMappingStore) LoadMappingProfileTargetFacts(
	ctx context.Context,
	scope Scope,
	profileID string,
) (facts MappingProfileTargetFacts, err error) {
	if !store.valid() || !scope.valid() || !canonicalMappingUUID(profileID) {
		return MappingProfileTargetFacts{}, ErrMappingConfiguration
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	if lookup.ActorID == "" || lookup.RequestID == "" ||
		lookup.TenantID != scope.TenantID {
		return MappingProfileTargetFacts{}, ErrMappingAuthorization
	}
	err = coredb.WithTenant(
		ctx,
		store.beginner,
		coredb.TenantContext{
			TenantID:  scope.TenantID,
			RequestID: lookup.RequestID,
			ActorID:   lookup.ActorID,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			row, queryErr := store.queries.GetV2035MappingProfileForUpdate(
				ctx,
				tx,
				profileIdentityParams(scope, profileID),
			)
			if errors.Is(queryErr, pgx.ErrNoRows) {
				return nil
			}
			if queryErr != nil {
				return queryErr
			}
			facts = MappingProfileTargetFacts{
				Scope: Scope{
					TenantID: row.TenantID,
					StoreID:  row.StoreID,
					OutletID: row.OutletID,
				},
				ProfileID:    row.MappingProfileID,
				StateVersion: row.StateVersion,
				Exists:       true,
			}
			return nil
		},
	)
	return facts, err
}

func (store *PostgresMappingStore) LoadMappingProfileTargetFactsForTenant(
	ctx context.Context,
	tenantID string,
	profileID string,
) (facts MappingProfileTargetFacts, err error) {
	if !store.valid() ||
		!canonicalMappingUUID(tenantID) ||
		!canonicalMappingUUID(profileID) {
		return MappingProfileTargetFacts{}, ErrMappingConfiguration
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	if lookup.ActorID == "" ||
		lookup.RequestID == "" ||
		lookup.TenantID != tenantID {
		return MappingProfileTargetFacts{}, ErrMappingAuthorization
	}
	err = coredb.WithTenant(
		ctx,
		store.beginner,
		coredb.TenantContext{
			TenantID:  tenantID,
			RequestID: lookup.RequestID,
			ActorID:   lookup.ActorID,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			rows, queryErr := store.queries.ListV2035MappingProfileTargetsForTenant(
				ctx,
				tx,
				v2035sqlc.ListV2035MappingProfileTargetsForTenantParams{
					TenantID:         tenantID,
					MappingProfileID: profileID,
				},
			)
			if queryErr != nil {
				return queryErr
			}
			if len(rows) == 0 {
				return nil
			}
			if len(rows) != 1 {
				return ErrMappingAuthorization
			}
			row := rows[0]
			facts = MappingProfileTargetFacts{
				Scope: Scope{
					TenantID: row.TenantID,
					StoreID:  row.StoreID,
					OutletID: row.OutletID,
				},
				ProfileID:    row.MappingProfileID,
				StateVersion: row.StateVersion,
				Exists:       true,
			}
			return nil
		},
	)
	return facts, err
}
