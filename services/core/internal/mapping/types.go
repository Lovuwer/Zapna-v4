package mapping

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	"github.com/zapna/core/internal/importparser"
)

type RunState string
type ReviewState string
type ProfileState string
type ProviderOutcome string
type ProviderKey string

const (
	RunStateCreated                RunState = "created"
	RunStateDeterministicSuggested RunState = "deterministic_suggested"
	RunStateProviderPending        RunState = "provider_pending"
	RunStateProviderSuggested      RunState = "provider_suggested"
	RunStateReviewReady            RunState = "review_ready"
	RunStateFailedSchema           RunState = "failed_schema"
	RunStateFailedProvider         RunState = "failed_provider"
	RunStateRejectedSuspicious     RunState = "rejected_suspicious"
	RunStateCancelled              RunState = "cancelled"
	RunStateExpired                RunState = "expired"
)

const (
	ReviewStateSuggested ReviewState = "suggested"
	ReviewStateAccepted  ReviewState = "accepted"
	ReviewStateEdited    ReviewState = "edited"
	ReviewStateRejected  ReviewState = "rejected"
	ReviewStateExpired   ReviewState = "expired"
)

const (
	ProfileStateCandidate  ProfileState = "candidate"
	ProfileStateApproved   ProfileState = "approved"
	ProfileStateActive     ProfileState = "active"
	ProfileStateSuperseded ProfileState = "superseded"
	ProfileStateRevoked    ProfileState = "revoked"
	ProfileStateExpired    ProfileState = "expired"
)

const (
	ProviderNone   ProviderKey = "none"
	ProviderFake   ProviderKey = "fake"
	ProviderGemini ProviderKey = "gemini"
)

const (
	ProviderOutcomeNotRequested ProviderOutcome = "not_requested"
	ProviderOutcomeSuggested    ProviderOutcome = "suggested"
	ProviderOutcomeUnavailable  ProviderOutcome = "unavailable"
	ProviderOutcomeRejected     ProviderOutcome = "rejected"
	ProviderOutcomeTimedOut     ProviderOutcome = "timed_out"
)

type SuggestionType string

const (
	SuggestionTypeColumnMapping SuggestionType = "column_mapping"
	SuggestionTypeRowWarning    SuggestionType = "row_warning"
	SuggestionTypeDisplayName   SuggestionType = "display_name"
	SuggestionTypeCategory      SuggestionType = "category"
	SuggestionTypePackUOM       SuggestionType = "pack_uom"
)

type Suggestion struct {
	Type           SuggestionType
	SourceRef      string
	Target         TargetField
	SuggestedValue string
	Confidence     int
	ReasonCode     ReasonCode
	ImportKind     importparser.ImportKind
}

type ColumnSample struct {
	SourceRef string
	Header    importparser.HeaderCandidate
}

type DeterministicInput struct {
	importKind        importparser.ImportKind
	parseRunID        string
	sampleHash        string
	inputSnapshotHash string
	columns           []ColumnSample
	rows              []sampleRow
}

type sampleRow struct {
	SourceRef        string
	Values           map[TargetField]string
	ParserErrorCodes []string
}

func newDeterministicInput(sample importparser.ParseRunSample) (DeterministicInput, error) {
	columns, rows, err := deriveSampleMaterial(sample)
	if err != nil {
		return DeterministicInput{}, err
	}
	return DeterministicInput{
		importKind: sample.ImportKind, parseRunID: sample.ParseRunID,
		sampleHash: sample.SampleHash, inputSnapshotHash: sample.InputSnapshotHash,
		columns: columns, rows: rows,
	}, nil
}

func deriveSampleMaterial(sample importparser.ParseRunSample) ([]ColumnSample, []sampleRow, error) {
	if sample.ParseRunID == "" || sample.SampleHash == "" ||
		sample.InputSnapshotHash == "" || len(sample.Rows) == 0 {
		return nil, nil, ErrInvalidSuggestion
	}
	if _, err := RequirementsFor(sample.ImportKind); err != nil {
		return nil, nil, err
	}
	dictionary := importparser.DefaultHeaderDictionary()
	firstHeaders := sample.Rows[0].Headers
	columns := make([]ColumnSample, 0, len(firstHeaders))
	for index, header := range firstHeaders {
		if header.Name != "source_header" {
			return nil, nil, ErrInvalidSuggestion
		}
		if header.Value != "" {
			columns = append(columns, ColumnSample{
				SourceRef: "column:" + strconv.Itoa(index+1),
				Header:    dictionary.Resolve(header.Value),
			})
		}
	}
	rows := make([]sampleRow, 0, len(sample.Rows))
	seenRows := make(map[string]struct{}, len(sample.Rows))
	for _, row := range sample.Rows {
		if row.StagedRowRef == "" || row.RowHash == "" ||
			!equivalentSampleHeaders(firstHeaders, row.Headers, row.RowHash) {
			return nil, nil, ErrInvalidSuggestion
		}
		sourceRef := "row:" + row.StagedRowRef
		if _, exists := seenRows[sourceRef]; exists {
			return nil, nil, ErrInvalidSuggestion
		}
		seenRows[sourceRef] = struct{}{}
		values := make(map[TargetField]string)
		seenTargets := make(map[TargetField]struct{}, len(row.Candidates))
		for _, candidate := range row.Candidates {
			target, ok := targetForCandidate(importparser.CandidateKey(candidate.Name))
			if !ok {
				return nil, nil, ErrInvalidSuggestion
			}
			if _, exists := seenTargets[target]; exists {
				return nil, nil, ErrInvalidSuggestion
			}
			seenTargets[target] = struct{}{}
			if candidate.Value != "" {
				values[target] = candidate.Value
			}
		}
		rows = append(rows, sampleRow{
			SourceRef: sourceRef, Values: values,
			ParserErrorCodes: append([]string(nil), row.ParserErrorCodes...),
		})
	}
	return columns, rows, nil
}

func equivalentSampleHeaders(
	expected []importparser.SafeDownstreamValue,
	actual []importparser.SafeDownstreamValue,
	rowHash string,
) bool {
	if len(expected) != len(actual) {
		return false
	}
	for index, header := range actual {
		baseline := expected[index]
		if header.Name != baseline.Name ||
			header.Value != baseline.Value ||
			header.RemovedCode != baseline.RemovedCode {
			return false
		}
		if header.RemovedCode == "" {
			if header.RemovedHash != "" {
				return false
			}
			continue
		}
		if header.Value != "" ||
			header.RemovedHash != sampleRemovedHeaderHash(
				rowHash,
				index,
				header.RemovedCode,
			) {
			return false
		}
	}
	return true
}

func sampleRemovedHeaderHash(rowHash string, index int, code string) string {
	sum := sha256.Sum256([]byte(
		"removed-v1\x00" + rowHash + "\x00header:" +
			strconv.Itoa(index) + "\x00" + code,
	))
	return "sha256:" + hex.EncodeToString(sum[:])
}
