package authstepup

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/tenantscope"
)

const (
	CommercialConfigurationTargetType      = "commercial_configuration"
	commercialConfigurationTargetIDVersion = "commercial-configuration-v1"
)

var ErrCommercialConfigurationTargetFactsUnavailable = errors.New("commercial configuration target facts unavailable")

type CommercialConfigurationTargetFactsLookup struct {
	Scope     tenantscope.Scope
	RequestID string
	ActorID   string
}

type CommercialConfigurationTargetFacts struct {
	Scope          tenantscope.Scope
	OutletExists   bool
	CurrentVersion uint64
}

type CommercialConfigurationTargetFactsSource interface {
	LoadCommercialConfigurationTargetFacts(
		context.Context,
		CommercialConfigurationTargetFactsLookup,
	) (CommercialConfigurationTargetFacts, error)
}

type commercialConfigurationResourceTargetSource struct {
	factsSource CommercialConfigurationTargetFactsSource
}

func NewCommercialConfigurationResourceTargetSource(
	factsSource CommercialConfigurationTargetFactsSource,
) (ResourceTargetSource, error) {
	if interfaceValueIsNil(factsSource) {
		return nil, ErrCommercialConfigurationTargetFactsUnavailable
	}
	return &commercialConfigurationResourceTargetSource{factsSource: factsSource}, nil
}

func CommercialConfigurationTargetID(storeID string, outletID string) (string, error) {
	if !canonicalNonNilUUID(storeID) || !canonicalNonNilUUID(outletID) {
		return "", fmt.Errorf("commercial configuration target scope is invalid")
	}
	return commercialConfigurationTargetIDVersion + ":" + storeID + ":" + outletID, nil
}

func (source *commercialConfigurationResourceTargetSource) LoadStepUpResourceTarget(
	ctx context.Context,
	targetType string,
	targetID string,
) (ResourceTarget, error) {
	if source == nil || interfaceValueIsNil(source.factsSource) {
		return ResourceTarget{}, ErrCommercialConfigurationTargetFactsUnavailable
	}
	lookupAuthority := TargetLookupFromContext(ctx)
	if !nonBlankExact(lookupAuthority.RequestID) ||
		!nonBlankExact(lookupAuthority.ActorID) ||
		!canonicalNonNilUUID(lookupAuthority.TenantID) {
		return ResourceTarget{}, ErrCommercialConfigurationTargetFactsUnavailable
	}
	if targetType != CommercialConfigurationTargetType {
		return ResourceTarget{}, nil
	}
	storeID, outletID, ok := parseCommercialConfigurationTargetID(targetID)
	if !ok {
		return ResourceTarget{}, nil
	}
	lookup := CommercialConfigurationTargetFactsLookup{
		Scope: tenantscope.Scope{
			TenantID: lookupAuthority.TenantID,
			StoreID:  storeID,
			OutletID: outletID,
		},
		RequestID: lookupAuthority.RequestID,
		ActorID:   lookupAuthority.ActorID,
	}
	if !lookup.Scope.CanonicalUUIDs() {
		return ResourceTarget{}, ErrCommercialConfigurationTargetFactsUnavailable
	}
	facts, err := source.factsSource.LoadCommercialConfigurationTargetFacts(ctx, lookup)
	if err != nil {
		return ResourceTarget{}, ErrCommercialConfigurationTargetFactsUnavailable
	}
	if !facts.OutletExists {
		if facts.Scope != (tenantscope.Scope{}) || facts.CurrentVersion != 0 {
			return ResourceTarget{}, ErrCommercialConfigurationTargetFactsUnavailable
		}
		return ResourceTarget{}, nil
	}
	if !facts.Scope.CanonicalUUIDs() ||
		!facts.Scope.Matches(lookup.Scope) ||
		facts.CurrentVersion > uint64(math.MaxInt64) {
		return ResourceTarget{}, ErrCommercialConfigurationTargetFactsUnavailable
	}
	version := facts.CurrentVersion
	return ResourceTarget{
		TargetType:           CommercialConfigurationTargetType,
		TargetID:             targetID,
		TenantID:             facts.Scope.TenantID,
		Scope:                facts.Scope,
		AuthoritativeVersion: &version,
		Exists:               true,
		SoftDeleted:          false,
	}, nil
}

func parseCommercialConfigurationTargetID(targetID string) (storeID string, outletID string, ok bool) {
	parts := strings.Split(targetID, ":")
	if len(parts) != 3 || parts[0] != commercialConfigurationTargetIDVersion {
		return "", "", false
	}
	if !canonicalNonNilUUID(parts[1]) || !canonicalNonNilUUID(parts[2]) {
		return "", "", false
	}
	canonical, err := CommercialConfigurationTargetID(parts[1], parts[2])
	if err != nil || canonical != targetID {
		return "", "", false
	}
	return parts[1], parts[2], true
}

func canonicalNonNilUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}

func nonBlankExact(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}
