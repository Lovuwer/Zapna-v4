package mapping

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/authstepup"
	coredb "github.com/zapna/core/internal/db"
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
	if source == nil || source.reader == nil || !ok || !scope.valid() ||
		targetType != mappingProfileTargetType || !canonicalMappingUUID(targetID) {
		return authstepup.ResourceTarget{}, ErrMappingAuthorization
	}
	facts, err := source.reader.LoadMappingProfileTargetFacts(ctx, scope, targetID)
	if err != nil {
		return authstepup.ResourceTarget{}, err
	}
	if !facts.Exists {
		return authstepup.ResourceTarget{}, nil
	}
	if facts.Scope != scope || facts.ProfileID != targetID || facts.StateVersion < 1 {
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
