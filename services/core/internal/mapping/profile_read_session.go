package mapping

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
	v2035sqlc "github.com/zapna/core/internal/db/v2035sqlc"
	"github.com/zapna/core/internal/importparser"
)

// ActiveProfileCoordinate is the small, validated projection consumed by a
// caller-owned catalog-import transaction. It deliberately contains no
// persistence handle or raw profile representation.
type ActiveProfileCoordinate struct {
	ProfileID      string
	ParseRunID     string
	ProfileVersion int64
	ImportKind     importparser.ImportKind
	FieldMap       map[TargetField]string
}

// ActiveProfileReadSession reads one exact active profile using the caller's
// transaction. The session never begins, commits, or rolls back a transaction.
type ActiveProfileReadSession interface {
	ReadActiveProfile(
		context.Context,
		RequestContext,
		importparser.ImportKind,
		string,
		int64,
	) (ActiveProfileCoordinate, error)
}

// ActiveProfileReadSessionFactory keeps transaction ownership with the
// product that composes V2-025 validation.
type ActiveProfileReadSessionFactory func(coredb.DBTX) ActiveProfileReadSession

type postgresActiveProfileReadSession struct {
	db coredb.DBTX
}

// NewActiveProfileReadSession binds a read session to a caller-owned DBTX.
func NewActiveProfileReadSession(db coredb.DBTX) ActiveProfileReadSession {
	if db == nil {
		return nil
	}
	return &postgresActiveProfileReadSession{db: db}
}

// NewActiveProfileReadSessionFactory returns the narrow owner factory used by
// the caller's transaction composition.
func NewActiveProfileReadSessionFactory() ActiveProfileReadSessionFactory {
	return NewActiveProfileReadSession
}

func (session *postgresActiveProfileReadSession) ReadActiveProfile(
	ctx context.Context,
	request RequestContext,
	kind importparser.ImportKind,
	profileID string,
	profileVersion int64,
) (ActiveProfileCoordinate, error) {
	if session == nil || session.db == nil || ctx == nil ||
		!request.valid() || profileVersion < 1 ||
		!canonicalMappingUUID(profileID) {
		return ActiveProfileCoordinate{}, ErrMappingRequest
	}
	if _, err := RequirementsFor(kind); err != nil {
		return ActiveProfileCoordinate{}, err
	}

	// Keep the projection explicit. In particular, this read never carries
	// provider payloads, audit data, or any unrelated mapping row columns.
	const query = `
SELECT tenant_id::text, store_id::text, outlet_id::text,
       mapping_profile_id::text, parse_run_id::text, import_kind,
       profile_version, field_map_json, created_from_run_id::text,
       approved_by_actor_id, state, state_version, created_at, updated_at
FROM public.mapping_profile
WHERE tenant_id = $1::uuid
  AND store_id = $2::uuid
  AND outlet_id = $3::uuid
  AND mapping_profile_id = $4::uuid
  AND import_kind = $5::text
  AND profile_version = $6::bigint
  AND state = 'active'`

	var row v2035sqlc.MappingProfile
	err := session.db.QueryRow(ctx, query,
		request.Scope.TenantID,
		request.Scope.StoreID,
		request.Scope.OutletID,
		profileID,
		string(kind),
		profileVersion,
	).Scan(
		&row.TenantID,
		&row.StoreID,
		&row.OutletID,
		&row.MappingProfileID,
		&row.ParseRunID,
		&row.ImportKind,
		&row.ProfileVersion,
		&row.FieldMapJson,
		&row.CreatedFromRunID,
		&row.ApprovedByActorID,
		&row.State,
		&row.StateVersion,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ActiveProfileCoordinate{}, ErrMappingNotFound
	}
	if err != nil {
		return ActiveProfileCoordinate{}, err
	}

	profile, err := mappingProfileFromDB(row)
	if err != nil {
		return ActiveProfileCoordinate{}, err
	}
	if profile.Scope != request.Scope ||
		profile.MappingProfileID != profileID ||
		profile.ImportKind != kind ||
		profile.ProfileVersion != profileVersion ||
		profile.State != ProfileStateActive {
		return ActiveProfileCoordinate{}, ErrMappingNotFound
	}
	if err := validateActiveProfileFieldMap(kind, profile.FieldMap); err != nil {
		return ActiveProfileCoordinate{}, err
	}

	fieldMap := make(map[TargetField]string, len(profile.FieldMap))
	for target, sourceRef := range profile.FieldMap {
		fieldMap[target] = sourceRef
	}
	return ActiveProfileCoordinate{
		ProfileID:      profile.MappingProfileID,
		ParseRunID:     profile.ParseRunID,
		ProfileVersion: profile.ProfileVersion,
		ImportKind:     profile.ImportKind,
		FieldMap:       fieldMap,
	}, nil
}

func validateActiveProfileFieldMap(
	kind importparser.ImportKind,
	fieldMap map[TargetField]string,
) error {
	targets := make([]TargetField, 0, len(fieldMap))
	for target, sourceRef := range fieldMap {
		if !target.Valid() || strings.TrimSpace(sourceRef) != sourceRef {
			return ErrMappingConfiguration
		}
		sourceKind, columnIndex, stagedRowID, err := mappingSourceRef(sourceRef)
		if err != nil || sourceKind != "column" || columnIndex < 1 || stagedRowID != "" {
			return ErrMappingConfiguration
		}
		targets = append(targets, target)
	}
	if err := ValidateProfile(kind, targets); err != nil {
		return err
	}
	return nil
}
