package commercialconfig

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

const readStepUpTargetFactsSQL = `
	SELECT outlet.tenant_id::text, outlet.store_id::text, outlet.outlet_id::text,
		COALESCE(revision.version, 0)::bigint
	FROM public.outlet AS outlet
	LEFT JOIN LATERAL (
		SELECT version
		FROM public.commerce_configuration_revision
		WHERE tenant_id = outlet.tenant_id
			AND store_id = outlet.store_id
			AND outlet_id = outlet.outlet_id
		ORDER BY version DESC
		LIMIT 1
	) AS revision ON TRUE
	WHERE outlet.tenant_id = $1::uuid
		AND outlet.store_id = $2::uuid
		AND outlet.outlet_id = $3::uuid
`

type postgresStepUpTargetFactsSource struct {
	database db.Beginner
}

func NewPostgresStepUpTargetFactsSource(
	database db.Beginner,
) authstepup.CommercialConfigurationTargetFactsSource {
	return postgresStepUpTargetFactsSource{database: database}
}

func (source postgresStepUpTargetFactsSource) LoadCommercialConfigurationTargetFacts(
	ctx context.Context,
	lookup authstepup.CommercialConfigurationTargetFactsLookup,
) (authstepup.CommercialConfigurationTargetFacts, error) {
	query := ReadCurrentQuery{
		Scope:     lookup.Scope,
		RequestID: lookup.RequestID,
		ActorID:   lookup.ActorID,
	}
	if err := validateReadCurrentQuery(query); err != nil {
		return authstepup.CommercialConfigurationTargetFacts{},
			wrapCurrentReadError(query.RequestID, err)
	}
	if source.database == nil {
		return authstepup.CommercialConfigurationTargetFacts{},
			wrapCurrentReadError(query.RequestID, ErrCurrentRead)
	}

	var facts authstepup.CommercialConfigurationTargetFacts
	err := db.WithTenant(ctx, source.database, db.TenantContext{
		TenantID:  query.Scope.TenantID,
		RequestID: query.RequestID,
		ActorID:   query.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		facts, err = readStepUpTargetFacts(ctx, tx, query.Scope)
		return err
	})
	if err != nil {
		return authstepup.CommercialConfigurationTargetFacts{},
			wrapCurrentReadError(query.RequestID, safeCurrentReadError(err))
	}
	return facts, nil
}

func readStepUpTargetFacts(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
) (authstepup.CommercialConfigurationTargetFacts, error) {
	var returnedScope tenantscope.Scope
	var signedVersion int64
	err := tx.QueryRow(
		ctx,
		readStepUpTargetFactsSQL,
		scope.TenantID,
		scope.StoreID,
		scope.OutletID,
	).Scan(
		&returnedScope.TenantID,
		&returnedScope.StoreID,
		&returnedScope.OutletID,
		&signedVersion,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return authstepup.CommercialConfigurationTargetFacts{}, nil
	}
	if err != nil {
		return authstepup.CommercialConfigurationTargetFacts{}, err
	}
	if !returnedScope.CanonicalUUIDs() ||
		!returnedScope.Matches(scope) ||
		signedVersion < 0 {
		return authstepup.CommercialConfigurationTargetFacts{}, ErrCurrentCorrupt
	}
	return authstepup.CommercialConfigurationTargetFacts{
		Scope:          returnedScope,
		OutletExists:   true,
		CurrentVersion: uint64(signedVersion),
	}, nil
}

var _ authstepup.CommercialConfigurationTargetFactsSource = postgresStepUpTargetFactsSource{}
