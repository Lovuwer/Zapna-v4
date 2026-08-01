package commercialconfig

import (
	"context"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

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
	snapshot, err := readCurrentSnapshot(ctx, tx, scope)
	if err != nil {
		return authstepup.CommercialConfigurationTargetFacts{}, err
	}
	if !snapshot.OutletExists {
		return authstepup.CommercialConfigurationTargetFacts{}, nil
	}
	currentVersion := uint64(0)
	if snapshot.Configured {
		currentVersion = uint64(snapshot.Facts.Version)
	}
	return authstepup.CommercialConfigurationTargetFacts{
		Scope:          scope,
		OutletExists:   true,
		CurrentVersion: currentVersion,
	}, nil
}

var _ authstepup.CommercialConfigurationTargetFactsSource = postgresStepUpTargetFactsSource{}
