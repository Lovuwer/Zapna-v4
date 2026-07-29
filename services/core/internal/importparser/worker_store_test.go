package importparser

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestImportParseWorkerImportKindPersistsDeterministicSafeRowAndTerminalMetadata(t *testing.T) {
	value := "Tea"
	row := ParsedRow{
		SourceSheet: "Stock", SourceRow: 2,
		SourceColumns: []string{"Item", "Item", ""}, RawValues: []string{"Tea", "Duplicate", ""},
		AdvisoryCandidates: []AdvisoryCandidate{{Candidate: CandidateDisplayName, NormalizedValue: &value}},
		FieldErrors:        []ParsedFieldError{newParsedFieldError(1, ErrorReasonInvalidMetadata)},
		RowState:           RowStateParserError, RowHash: EvidenceDigest("sha256:" + workerSHA256A),
	}
	columns, raw, normalized, fieldErrors, err := persistedParsedRow(row)
	if err != nil {
		t.Fatalf("persistedParsedRow: %v", err)
	}
	if string(columns) != `["Item","Item",""]` || string(raw) != `{"Item":"Tea","column_2":"Duplicate","column_3":""}` ||
		string(normalized) != `{"display_name":"Tea"}` || string(fieldErrors) != `[{"code":"import_parser.invalid_error_metadata","field_path":"raw_values[1]"}]` {
		t.Fatalf("persisted row = %s / %s / %s / %s", columns, raw, normalized, fieldErrors)
	}
	for _, payload := range [][]byte{raw, normalized, fieldErrors} {
		if !json.Valid(payload) {
			t.Fatalf("invalid persisted JSON: %s", payload)
		}
	}

	authority := workerTestAuthority(SourceFormatCSV)
	now := time.Unix(1_800_000_000, 0).UTC()
	record := parseRunWorkerIdempotencyRecord(authority, "00000000-0000-4000-8000-000000000099", now)
	entry := parseRunWorkerTerminalAudit(authority, RunStateFailedParserError, record.RequestID, record.Key, now)
	if record.Key != parseRunWorkerIdempotencyKey(authority) || record.ExpiresAt != now.Add(24*time.Hour) {
		t.Fatalf("terminal idempotency record = %#v", record)
	}
	if err := audit.ValidateEntry(entry); err != nil {
		t.Fatalf("terminal audit is unsafe: %v", err)
	}
	success := parseRunWorkerAudit(authority, authority, record.RequestID, record.Key, 1, now)
	for name, candidate := range map[string]audit.Entry{"success": success, "terminal": entry} {
		if candidate.SafeDiff["import_kind"] != string(authority.ImportKind) {
			t.Fatalf("%s audit import_kind = %#v", name, candidate.SafeDiff["import_kind"])
		}
	}
}

const workerSHA256A = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
