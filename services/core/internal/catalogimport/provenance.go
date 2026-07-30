package catalogimport

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zapna/core/internal/importparser"
)

const observationHashDomain = "zapna.catalog-import.observation-provenance.v1"

var (
	ErrObservationInvalid      = errors.New("catalog_import.observation_provenance_invalid")
	ErrObservationHashMismatch = errors.New("catalog_import.observation_provenance_hash_mismatch")
)

type ObservationProvenanceKind string

const (
	ObservationKindSourceField          ObservationProvenanceKind = "source_field"
	ObservationKindSourceExportMetadata ObservationProvenanceKind = "source_export_metadata"
	ObservationKindOperatorAttested     ObservationProvenanceKind = "operator_attested"
)

func (kind ObservationProvenanceKind) Valid() bool {
	switch kind {
	case ObservationKindSourceField,
		ObservationKindSourceExportMetadata,
		ObservationKindOperatorAttested:
		return true
	default:
		return false
	}
}

type ObservationPrecision string

const (
	ObservationPrecisionDate    ObservationPrecision = "date"
	ObservationPrecisionMinute  ObservationPrecision = "minute"
	ObservationPrecisionSecond  ObservationPrecision = "second"
	ObservationPrecisionInstant ObservationPrecision = "instant"
)

func (precision ObservationPrecision) Valid() bool {
	switch precision {
	case ObservationPrecisionDate,
		ObservationPrecisionMinute,
		ObservationPrecisionSecond,
		ObservationPrecisionInstant:
		return true
	default:
		return false
	}
}

type ObservationFailureReason string

const (
	ObservationFailureKindInvalid           ObservationFailureReason = "kind_invalid"
	ObservationFailureSourceReference       ObservationFailureReason = "source_reference_required"
	ObservationFailureSourceReferenceKind   ObservationFailureReason = "source_reference_kind_mismatch"
	ObservationFailureWorkflowTimeReference ObservationFailureReason = "workflow_time_reference_forbidden"
	ObservationFailureOriginalValueRequired ObservationFailureReason = "original_value_required"
	ObservationFailureTimezoneRequired      ObservationFailureReason = "timezone_required"
	ObservationFailurePrecisionInvalid      ObservationFailureReason = "precision_invalid"
	ObservationFailureEvidenceHashRequired  ObservationFailureReason = "evidence_hash_required"
	ObservationFailureServerReceiptRequired ObservationFailureReason = "server_receipt_required"
	ObservationFailureAttesterRequired      ObservationFailureReason = "attester_required"
	ObservationFailureAttesterNotAllowed    ObservationFailureReason = "attester_not_allowed"
	ObservationFailureAttesterInvalid       ObservationFailureReason = "attester_invalid"
	ObservationFailureUnparseable           ObservationFailureReason = "unparseable_value"
	ObservationFailureMixedTimezone         ObservationFailureReason = "mixed_timezone"
	ObservationFailureAmbiguousLocalTime    ObservationFailureReason = "ambiguous_local_time"
	ObservationFailureFutureObservation     ObservationFailureReason = "future_observation"
	ObservationFailureNormalizedDrift       ObservationFailureReason = "normalized_value_drift"
)

type ObservationError struct {
	reason ObservationFailureReason
}

func (err ObservationError) Error() string {
	return fmt.Sprintf("%s reason=%s", ErrObservationInvalid, err.reason)
}

func (err ObservationError) Unwrap() error {
	return ErrObservationInvalid
}

func (err ObservationError) Reason() ObservationFailureReason {
	return err.reason
}

func ObservationFailureReasonOf(err error) (ObservationFailureReason, bool) {
	var observationError ObservationError
	if !errors.As(err, &observationError) {
		return "", false
	}
	return observationError.Reason(), true
}

type ObservationInput struct {
	Kind              ObservationProvenanceKind
	SourceReference   string
	OriginalValue     string
	Timezone          string
	Precision         ObservationPrecision
	EvidenceHash      string
	ServerReceivedAt  time.Time
	AttestedByActorID string
}

type ObservationProvenance struct {
	Kind              ObservationProvenanceKind `json:"kind"`
	SourceReference   string                    `json:"source_reference"`
	OriginalValue     string                    `json:"original_value"`
	Timezone          string                    `json:"timezone"`
	Precision         ObservationPrecision      `json:"precision"`
	EvidenceHash      string                    `json:"evidence_hash"`
	NormalizedAt      time.Time                 `json:"normalized_at"`
	ServerReceivedAt  time.Time                 `json:"server_received_at"`
	AttestedByActorID string                    `json:"attested_by_actor_id,omitempty"`
}

func NormalizeObservation(input ObservationInput) (ObservationProvenance, error) {
	if !input.Kind.Valid() {
		return ObservationProvenance{}, observationFailure(ObservationFailureKindInvalid)
	}
	if value, present := importparser.NormalizeText(input.SourceReference); !present || value != input.SourceReference {
		return ObservationProvenance{}, observationFailure(ObservationFailureSourceReference)
	}
	namespace, reference, present := strings.Cut(input.SourceReference, ":")
	if !present || reference == "" {
		return ObservationProvenance{}, observationFailure(ObservationFailureSourceReference)
	}
	if workflowTimeNamespace(namespace) {
		return ObservationProvenance{}, observationFailure(ObservationFailureWorkflowTimeReference)
	}
	expectedNamespace := map[ObservationProvenanceKind]string{
		ObservationKindSourceField:          "column",
		ObservationKindSourceExportMetadata: "export",
		ObservationKindOperatorAttested:     "attestation",
	}[input.Kind]
	if namespace != expectedNamespace {
		return ObservationProvenance{}, observationFailure(ObservationFailureSourceReferenceKind)
	}
	if strings.TrimSpace(input.OriginalValue) == "" {
		return ObservationProvenance{}, observationFailure(ObservationFailureOriginalValueRequired)
	}
	if strings.TrimSpace(input.Timezone) == "" ||
		input.Timezone != strings.TrimSpace(input.Timezone) ||
		input.Timezone == "Local" {
		return ObservationProvenance{}, observationFailure(ObservationFailureTimezoneRequired)
	}
	if !input.Precision.Valid() {
		return ObservationProvenance{}, observationFailure(ObservationFailurePrecisionInvalid)
	}
	if !validSHA256Digest(input.EvidenceHash) {
		return ObservationProvenance{}, observationFailure(ObservationFailureEvidenceHashRequired)
	}
	if input.ServerReceivedAt.IsZero() {
		return ObservationProvenance{}, observationFailure(ObservationFailureServerReceiptRequired)
	}

	attester := strings.TrimSpace(input.AttestedByActorID)
	if input.Kind == ObservationKindOperatorAttested {
		if attester == "" {
			return ObservationProvenance{}, observationFailure(ObservationFailureAttesterRequired)
		}
		normalizedAttester, err := normalizeUUID("attested_by_actor_id", attester)
		if err != nil {
			return ObservationProvenance{}, observationFailure(ObservationFailureAttesterInvalid)
		}
		attester = normalizedAttester
	} else if attester != "" {
		return ObservationProvenance{}, observationFailure(ObservationFailureAttesterNotAllowed)
	}

	normalizedAt, err := parseObservationInstant(input.OriginalValue, input.Timezone, input.Precision)
	if err != nil {
		return ObservationProvenance{}, err
	}
	serverReceivedAt := input.ServerReceivedAt.UTC()
	if normalizedAt.After(serverReceivedAt) {
		return ObservationProvenance{}, observationFailure(ObservationFailureFutureObservation)
	}
	return ObservationProvenance{
		Kind:              input.Kind,
		SourceReference:   input.SourceReference,
		OriginalValue:     input.OriginalValue,
		Timezone:          input.Timezone,
		Precision:         input.Precision,
		EvidenceHash:      input.EvidenceHash,
		NormalizedAt:      normalizedAt.UTC(),
		ServerReceivedAt:  serverReceivedAt,
		AttestedByActorID: attester,
	}, nil
}

func workflowTimeNamespace(namespace string) bool {
	switch strings.ToLower(namespace) {
	case "upload", "parse", "validation", "approval", "apply", "server_receipt", "server-receipt":
		return true
	default:
		return false
	}
}

func (provenance ObservationProvenance) Validate() error {
	normalized, err := NormalizeObservation(ObservationInput{
		Kind:              provenance.Kind,
		SourceReference:   provenance.SourceReference,
		OriginalValue:     provenance.OriginalValue,
		Timezone:          provenance.Timezone,
		Precision:         provenance.Precision,
		EvidenceHash:      provenance.EvidenceHash,
		ServerReceivedAt:  provenance.ServerReceivedAt,
		AttestedByActorID: provenance.AttestedByActorID,
	})
	if err != nil {
		return err
	}
	if !provenance.NormalizedAt.Equal(normalized.NormalizedAt) ||
		!provenance.ServerReceivedAt.Equal(normalized.ServerReceivedAt) ||
		provenance.AttestedByActorID != normalized.AttestedByActorID {
		return observationFailure(ObservationFailureNormalizedDrift)
	}
	return nil
}

func (provenance ObservationProvenance) Hash() (string, error) {
	if err := provenance.Validate(); err != nil {
		return "", err
	}
	return domainHash(observationHashDomain,
		[]byte(provenance.Kind),
		[]byte(provenance.SourceReference),
		[]byte(provenance.OriginalValue),
		[]byte(provenance.Timezone),
		[]byte(provenance.Precision),
		[]byte(provenance.EvidenceHash),
		[]byte(provenance.NormalizedAt.UTC().Format(time.RFC3339Nano)),
		[]byte(provenance.ServerReceivedAt.UTC().Format(time.RFC3339Nano)),
		[]byte(provenance.AttestedByActorID),
	)
}

func VerifyObservationProvenanceHash(provenance ObservationProvenance, expected string) error {
	if !validSHA256Digest(expected) {
		return invalidDomainValue("observation_provenance_hash", "invalid_sha256")
	}
	actual, err := provenance.Hash()
	if err != nil {
		return err
	}
	if actual != expected {
		return ErrObservationHashMismatch
	}
	return nil
}

func parseObservationInstant(original, timezone string, precision ObservationPrecision) (time.Time, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, observationFailure(ObservationFailureTimezoneRequired)
	}
	value := strings.TrimSpace(original)
	switch precision {
	case ObservationPrecisionInstant:
		instant, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			return time.Time{}, observationFailure(ObservationFailureUnparseable)
		}
		if !offsetMatchesLocation(instant, location) {
			return time.Time{}, observationFailure(ObservationFailureMixedTimezone)
		}
		return instant.UTC(), nil
	case ObservationPrecisionSecond:
		if instant, err := time.Parse(time.RFC3339, value); err == nil {
			if !offsetMatchesLocation(instant, location) {
				return time.Time{}, observationFailure(ObservationFailureMixedTimezone)
			}
			return instant.UTC(), nil
		}
		return parseLocalObservation(value, "2006-01-02T15:04:05", location)
	case ObservationPrecisionMinute:
		return parseLocalObservation(value, "2006-01-02T15:04", location)
	case ObservationPrecisionDate:
		return parseLocalObservation(value, "2006-01-02", location)
	default:
		return time.Time{}, observationFailure(ObservationFailurePrecisionInvalid)
	}
}

func parseLocalObservation(value, layout string, location *time.Location) (time.Time, error) {
	instant, err := time.ParseInLocation(layout, value, location)
	if err != nil || instant.In(location).Format(layout) != value {
		return time.Time{}, observationFailure(ObservationFailureUnparseable)
	}
	if localTimeAmbiguous(instant, layout, value, location) {
		return time.Time{}, observationFailure(ObservationFailureAmbiguousLocalTime)
	}
	return instant.UTC(), nil
}

func offsetMatchesLocation(instant time.Time, location *time.Location) bool {
	_, suppliedOffset := instant.Zone()
	_, declaredOffset := instant.In(location).Zone()
	return suppliedOffset == declaredOffset
}

func localTimeAmbiguous(instant time.Time, layout, value string, location *time.Location) bool {
	localInstant := instant.In(location)
	_, currentOffset := localInstant.Zone()
	start, end := localInstant.ZoneBounds()
	if !start.IsZero() && repeatedLocalValue(
		instant, start.Add(-time.Nanosecond), currentOffset, layout, value, location,
	) {
		return true
	}
	if !end.IsZero() && repeatedLocalValue(
		instant, end, currentOffset, layout, value, location,
	) {
		return true
	}
	return false
}

func repeatedLocalValue(
	instant time.Time,
	adjacentPeriod time.Time,
	currentOffset int,
	layout string,
	value string,
	location *time.Location,
) bool {
	_, adjacentOffset := adjacentPeriod.In(location).Zone()
	if adjacentOffset == currentOffset {
		return false
	}
	candidate := instant.Add(time.Duration(currentOffset-adjacentOffset) * time.Second)
	return localPrecisionBoundary(candidate, layout, location) &&
		candidate.In(location).Format(layout) == value
}

func localPrecisionBoundary(instant time.Time, layout string, location *time.Location) bool {
	local := instant.In(location)
	switch layout {
	case "2006-01-02":
		return local.Hour() == 0 && local.Minute() == 0 && local.Second() == 0 && local.Nanosecond() == 0
	case "2006-01-02T15:04":
		return local.Second() == 0 && local.Nanosecond() == 0
	case "2006-01-02T15:04:05":
		return local.Nanosecond() == 0
	default:
		return false
	}
}

func observationFailure(reason ObservationFailureReason) error {
	return ObservationError{reason: reason}
}
