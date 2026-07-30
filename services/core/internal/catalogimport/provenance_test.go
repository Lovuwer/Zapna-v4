package catalogimport

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

type provenanceFixture struct {
	Version string                  `json:"version"`
	Cases   []provenanceFixtureCase `json:"cases"`
}

type provenanceFixtureCase struct {
	Name                  string                    `json:"name"`
	Kind                  ObservationProvenanceKind `json:"kind"`
	SourceReference       string                    `json:"source_reference"`
	OriginalValue         string                    `json:"original_value"`
	Timezone              string                    `json:"timezone"`
	Precision             ObservationPrecision      `json:"precision"`
	EvidenceHash          string                    `json:"evidence_hash"`
	ServerReceivedAt      string                    `json:"server_received_at"`
	AttestedByActorID     string                    `json:"attested_by_actor_id,omitempty"`
	ExpectedNormalizedAt  string                    `json:"expected_normalized_at,omitempty"`
	ExpectedFailureReason ObservationFailureReason  `json:"expected_failure_reason,omitempty"`
}

func TestObservationProvenanceFixtures(t *testing.T) {
	fixture := loadProvenanceFixture(t)
	if fixture.Version != "v1" {
		t.Fatalf("fixture version = %q, want v1", fixture.Version)
	}
	names := make(map[string]bool, len(fixture.Cases))
	for _, testCase := range fixture.Cases {
		testCase := testCase
		t.Run(testCase.Name, func(t *testing.T) {
			if testCase.Name == "" || names[testCase.Name] {
				t.Fatalf("fixture case name is empty or duplicated: %q", testCase.Name)
			}
			names[testCase.Name] = true
			serverReceivedAt, err := time.Parse(time.RFC3339Nano, testCase.ServerReceivedAt)
			if err != nil {
				t.Fatalf("server_received_at: %v", err)
			}
			got, err := NormalizeObservation(ObservationInput{
				Kind:              testCase.Kind,
				SourceReference:   testCase.SourceReference,
				OriginalValue:     testCase.OriginalValue,
				Timezone:          testCase.Timezone,
				Precision:         testCase.Precision,
				EvidenceHash:      testCase.EvidenceHash,
				ServerReceivedAt:  serverReceivedAt,
				AttestedByActorID: testCase.AttestedByActorID,
			})
			if testCase.ExpectedFailureReason != "" {
				if err == nil {
					t.Fatal("NormalizeObservation succeeded, want rejection")
				}
				reason, ok := ObservationFailureReasonOf(err)
				if !ok || reason != testCase.ExpectedFailureReason {
					t.Fatalf("failure reason = %q, %t; want %q; error=%v", reason, ok, testCase.ExpectedFailureReason, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want, err := time.Parse(time.RFC3339Nano, testCase.ExpectedNormalizedAt)
			if err != nil {
				t.Fatalf("expected_normalized_at: %v", err)
			}
			if !got.NormalizedAt.Equal(want) || got.NormalizedAt.Location() != time.UTC {
				t.Fatalf("normalized_at = %s (%s), want %s UTC", got.NormalizedAt, got.NormalizedAt.Location(), want)
			}
			if err := got.Validate(); err != nil {
				t.Fatalf("normalized provenance failed validation: %v", err)
			}
			digest, err := got.Hash()
			if err != nil {
				t.Fatal(err)
			}
			if !validSHA256Digest(digest) {
				t.Fatalf("provenance hash is not canonical: %q", digest)
			}
		})
	}
}

func TestObservationProvenanceHashBindsEvidenceAndCanonicalInstants(t *testing.T) {
	base, err := NormalizeObservation(ObservationInput{
		Kind:             ObservationKindSourceField,
		SourceReference:  "column:stock_observed_at",
		OriginalValue:    "2026-07-30T09:15:00+05:30",
		Timezone:         "Asia/Kolkata",
		Precision:        ObservationPrecisionSecond,
		EvidenceHash:     testDigest("a"),
		ServerReceivedAt: time.Date(2026, 7, 30, 4, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	baseHash, err := base.Hash()
	if err != nil {
		t.Fatal(err)
	}

	sameInstants := base
	sameInstants.NormalizedAt = sameInstants.NormalizedAt.In(time.FixedZone("display", 0))
	sameInstants.ServerReceivedAt = sameInstants.ServerReceivedAt.In(time.FixedZone("receipt", 0))
	sameHash, err := sameInstants.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if sameHash != baseHash {
		t.Fatalf("location-only time formatting changed hash: %q != %q", sameHash, baseHash)
	}

	drifted := base
	drifted.EvidenceHash = testDigest("b")
	driftedHash, err := drifted.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if driftedHash == baseHash {
		t.Fatal("evidence hash drift did not change provenance hash")
	}
	if err := VerifyObservationProvenanceHash(drifted, baseHash); !errors.Is(err, ErrObservationHashMismatch) {
		t.Fatalf("VerifyObservationProvenanceHash error = %v, want ErrObservationHashMismatch", err)
	}
	if err := VerifyObservationProvenanceHash(base, baseHash); err != nil {
		t.Fatalf("matching observation hash rejected: %v", err)
	}
}

func TestObservationProvenanceNeverInfersWorkflowTime(t *testing.T) {
	for _, sourceReference := range []string{
		"upload:received_at",
		"UPLOAD:received_at",
		"parse:completed_at",
		"Parse:completed_at",
		"validation:completed_at",
		"VALIDATION:completed_at",
		"approval:approved_at",
		"Approval:approved_at",
		"apply:applied_at",
		"aPpLy:applied_at",
		"server_receipt:received_at",
		"SERVER_RECEIPT:received_at",
		"server-receipt:received_at",
		"Server-Receipt:received_at",
	} {
		t.Run(sourceReference, func(t *testing.T) {
			_, err := NormalizeObservation(ObservationInput{
				Kind:              ObservationKindOperatorAttested,
				SourceReference:   sourceReference,
				OriginalValue:     "2026-07-30T03:45:00Z",
				Timezone:          "UTC",
				Precision:         ObservationPrecisionSecond,
				EvidenceHash:      testDigest("c"),
				ServerReceivedAt:  time.Date(2026, 7, 30, 4, 0, 0, 0, time.UTC),
				AttestedByActorID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			})
			if reason, ok := ObservationFailureReasonOf(err); !ok || reason != ObservationFailureWorkflowTimeReference {
				t.Fatalf("workflow source reference error = %v reason=%q ok=%t", err, reason, ok)
			}
		})
	}
}

func TestObservationProvenanceBindsKindToCanonicalSourceNamespace(t *testing.T) {
	const kindMismatch = ObservationFailureReason("source_reference_kind_mismatch")
	for _, testCase := range []struct {
		name            string
		kind            ObservationProvenanceKind
		sourceReference string
		attester        string
		wantReason      ObservationFailureReason
	}{
		{name: "source field", kind: ObservationKindSourceField, sourceReference: "column:stock_observed_at"},
		{name: "export metadata", kind: ObservationKindSourceExportMetadata, sourceReference: "export:inventory_date"},
		{name: "operator attestation", kind: ObservationKindOperatorAttested, sourceReference: "attestation:count-1", attester: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"},
		{name: "kind is case sensitive", kind: ObservationProvenanceKind("SOURCE_FIELD"), sourceReference: "column:stock_observed_at", wantReason: ObservationFailureKindInvalid},
		{name: "field cannot claim export", kind: ObservationKindSourceField, sourceReference: "export:inventory_date", wantReason: kindMismatch},
		{name: "export cannot claim field", kind: ObservationKindSourceExportMetadata, sourceReference: "column:stock_observed_at", wantReason: kindMismatch},
		{name: "attestation cannot claim field", kind: ObservationKindOperatorAttested, sourceReference: "column:stock_observed_at", attester: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", wantReason: kindMismatch},
		{name: "field namespace is case sensitive", kind: ObservationKindSourceField, sourceReference: "Column:stock_observed_at", wantReason: kindMismatch},
		{name: "export namespace is case sensitive", kind: ObservationKindSourceExportMetadata, sourceReference: "EXPORT:inventory_date", wantReason: kindMismatch},
		{name: "attestation namespace is case sensitive", kind: ObservationKindOperatorAttested, sourceReference: "Attestation:count-1", attester: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", wantReason: kindMismatch},
		{name: "namespace value is required", kind: ObservationKindSourceField, sourceReference: "column:", wantReason: ObservationFailureSourceReference},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := NormalizeObservation(ObservationInput{
				Kind:              testCase.kind,
				SourceReference:   testCase.sourceReference,
				OriginalValue:     "2026-07-30T03:45:00Z",
				Timezone:          "UTC",
				Precision:         ObservationPrecisionSecond,
				EvidenceHash:      testDigest("d"),
				ServerReceivedAt:  time.Date(2026, 7, 30, 4, 0, 0, 0, time.UTC),
				AttestedByActorID: testCase.attester,
			})
			if testCase.wantReason == "" {
				if err != nil {
					t.Fatalf("canonical source reference rejected: %v", err)
				}
				return
			}
			reason, ok := ObservationFailureReasonOf(err)
			if !ok || reason != testCase.wantReason {
				t.Fatalf("source reference error = %v reason=%q ok=%t, want %q", err, reason, ok, testCase.wantReason)
			}
		})
	}
}

func TestObservationProvenanceRejectsHostLocalTimezone(t *testing.T) {
	_, err := NormalizeObservation(ObservationInput{
		Kind:             ObservationKindSourceField,
		SourceReference:  "column:stock_observed_at",
		OriginalValue:    "2026-07-30T03:45:00Z",
		Timezone:         "Local",
		Precision:        ObservationPrecisionSecond,
		EvidenceHash:     testDigest("e"),
		ServerReceivedAt: time.Date(2026, 7, 30, 4, 0, 0, 0, time.UTC),
	})
	if reason, ok := ObservationFailureReasonOf(err); !ok || reason != ObservationFailureTimezoneRequired {
		t.Fatalf("Local timezone error = %v reason=%q ok=%t", err, reason, ok)
	}
}

func TestObservationProvenanceRejectsPacificApiaRepeatedDay(t *testing.T) {
	_, err := NormalizeObservation(ObservationInput{
		Kind:             ObservationKindSourceField,
		SourceReference:  "column:stock_observed_at",
		OriginalValue:    "1892-07-04T12:00:00",
		Timezone:         "Pacific/Apia",
		Precision:        ObservationPrecisionSecond,
		EvidenceHash:     testDigest("f"),
		ServerReceivedAt: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if reason, ok := ObservationFailureReasonOf(err); !ok || reason != ObservationFailureAmbiguousLocalTime {
		t.Fatalf("Pacific/Apia repeated-day error = %v reason=%q ok=%t", err, reason, ok)
	}
}

func TestProvenanceFixtureLoaderRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	content, err := os.ReadFile("testdata/v2_025_provenance_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	unknown := strings.Replace(string(content), `"version": "v1"`, `"version": "v1", "raw_source_row": "secret"`, 1)
	if _, err := decodeProvenanceFixture(strings.NewReader(unknown)); err == nil {
		t.Fatal("fixture with unknown field was accepted")
	}
	if _, err := decodeProvenanceFixture(strings.NewReader(string(content) + `{}`)); err == nil {
		t.Fatal("fixture with trailing JSON was accepted")
	}
}

func loadProvenanceFixture(t *testing.T) provenanceFixture {
	t.Helper()
	file, err := os.Open("testdata/v2_025_provenance_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fixture, err := decodeProvenanceFixture(file)
	if err != nil {
		t.Fatal(err)
	}
	return fixture
}

func decodeProvenanceFixture(reader io.Reader) (provenanceFixture, error) {
	var fixture provenanceFixture
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		return provenanceFixture{}, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return provenanceFixture{}, errors.New("provenance fixture contains trailing JSON")
	}
	return fixture, nil
}
