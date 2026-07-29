package importparser

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/zapna/core/internal/observability"
)

type parserTelemetry struct {
	EventName        string
	RequestID        string
	Traceparent      string
	ParseRunRef      string
	UploadRef        string
	ParserVersion    string
	ImportKind       ImportKind
	State            RunState
	Code             string
	Result           string
	RowCountPhysical uint64
	RowCountStaged   uint64
	RowCountError    uint64
	Duration         time.Duration
	DigestPrefix     string
}

type parserRowCounts struct {
	Physical int
	Staged   int
	Error    int
}

func emitParserRunOutcome(format SourceFormat, state RunState, code, result string, signal parserTelemetry, counts *parserRowCounts) {
	if !validImportKind(signal.ImportKind) {
		return
	}
	_ = recordParserRun(signal.ImportKind, format, state, code, result)
	_ = recordParserDuration(signal.ImportKind, format, result, signal.Duration)
	if counts != nil {
		_ = recordParserRows(signal.ImportKind, *counts)
		signal.RowCountPhysical = uint64(counts.Physical) // #nosec G115 -- parser limits cap counts at 50,000
		signal.RowCountStaged = uint64(counts.Staged)     // #nosec G115 -- parser limits cap counts at 50,000
		signal.RowCountError = uint64(counts.Error)       // #nosec G115 -- parser limits cap counts at 50,000
	}
	signal.State = state
	signal.Code = code
	signal.Result = result
	_ = recordParserTelemetry(signal)
}

func validatedParserTelemetryFields(signal parserTelemetry) (map[string]string, error) {
	fields := map[string]string{
		"event_name":         signal.EventName,
		"request_id":         signal.RequestID,
		"row_count_physical": strconv.FormatUint(signal.RowCountPhysical, 10),
		"row_count_staged":   strconv.FormatUint(signal.RowCountStaged, 10),
		"row_count_error":    strconv.FormatUint(signal.RowCountError, 10),
		"duration_ms":        strconv.FormatInt(signal.Duration.Milliseconds(), 10),
	}
	optional := map[string]string{
		"traceparent":    signal.Traceparent,
		"parse_run_ref":  signal.ParseRunRef,
		"upload_ref":     signal.UploadRef,
		"parser_version": signal.ParserVersion,
		"state":          string(signal.State),
		"code":           signal.Code,
		"result":         signal.Result,
		"digest_prefix":  signal.DigestPrefix,
	}
	if signal.ImportKind != "" {
		if !validImportKind(signal.ImportKind) {
			return nil, errors.New("import parser telemetry import kind is invalid")
		}
		optional["import_kind"] = string(signal.ImportKind)
	}
	for key, value := range optional {
		if value != "" {
			fields[key] = value
		}
	}
	if err := observability.ValidateImportParserTelemetryFields(fields); err != nil {
		return nil, err
	}
	return fields, nil
}

func recordParserTelemetry(signal parserTelemetry) error {
	fields, err := validatedParserTelemetryFields(signal)
	if err != nil {
		return err
	}
	return observability.RecordImportParserLogFields(fields)
}

func recordParserRun(kind ImportKind, format SourceFormat, state RunState, code, result string) error {
	return observability.RecordStorefrontMetric("import_parser_runs_total", map[string]string{
		"import_kind": string(kind),
		"format":      string(format),
		"state":       string(state),
		"code":        code,
		"result":      result,
	})
}

func recordParserDuration(kind ImportKind, format SourceFormat, result string, duration time.Duration) error {
	return observability.RecordStorefrontHistogram("import_parser_duration_seconds_bucket", map[string]string{
		"import_kind": string(kind),
		"format":      string(format),
		"result":      result,
	}, duration.Seconds())
}

func recordParserRows(kind ImportKind, counts parserRowCounts) error {
	for _, count := range []struct {
		result string
		value  int
	}{
		{result: "physical", value: counts.Physical},
		{result: "staged", value: counts.Staged},
		{result: "error", value: counts.Error},
	} {
		if count.value == 0 {
			continue
		}
		if count.value < 0 {
			return errors.New("import parser row telemetry count is invalid")
		}
		if err := observability.RecordStorefrontMetricCount(
			"import_parser_rows_total",
			map[string]string{"import_kind": string(kind), "result": count.result},
			uint64(count.value),
		); err != nil {
			return err
		}
	}
	return nil
}

func recordParserSecurityEvent(code, result string) error {
	return observability.RecordStorefrontMetric("import_parser_security_events_total", map[string]string{
		"code":   code,
		"result": result,
	})
}

func recordParserIdempotency(code, result string) error {
	return observability.RecordStorefrontMetric("import_parser_idempotency_total", map[string]string{
		"code":   code,
		"result": result,
	})
}

func recordParserEmergencyCancellation(code, result string) error {
	return observability.RecordStorefrontMetric("import_parser_emergency_cancellations_total", map[string]string{
		"code":   code,
		"result": result,
	})
}

func recordParserSampleScrub(code, result string) error {
	return observability.RecordStorefrontMetric("import_parser_sample_scrubs_total", map[string]string{
		"code":   code,
		"result": result,
	})
}

func recordParserHandoffDenial(code, result string) error {
	return observability.RecordStorefrontMetric("import_parser_handoff_denials_total", map[string]string{
		"code":   code,
		"result": result,
	})
}

func recordParserSecurityOutcome(code, result string) {
	switch code {
	case "unsafe_file", "rls_denied", "checksum_mismatch", "timeout", "resource_limit", "raw_value_invariant", "scrubber_invariant":
		switch code {
		case "rls_denied":
			result = "denied"
		default:
			result = "blocked"
		}
		_ = recordParserSecurityEvent(code, result)
	}
}

func recordParserSecurityError(err error) {
	if code, result, ok := parserSecurityOutcome(err); ok {
		recordParserSecurityOutcome(code, result)
	}
}

func parserSecurityOutcome(err error) (code, result string, ok bool) {
	var sqlState interface{ SQLState() string }
	if errors.As(err, &sqlState) && sqlState.SQLState() == "42501" {
		return "rls_denied", "denied", true
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout", "failure", true
	case errors.Is(err, errParseRunWorkerChecksumMismatch):
		return "checksum_mismatch", "blocked", true
	case errors.Is(err, ProblemUnsafeXLSXFeatures):
		return "unsafe_file", "blocked", true
	case errors.Is(err, ProblemFileTooLarge), errors.Is(err, ProblemTooManyRows):
		return "resource_limit", "blocked", true
	}
	if csvCode, exists := CSVErrorCodeOf(err); exists {
		switch csvCode {
		case CSVErrorTimeout:
			return "timeout", "failure", true
		case CSVErrorCellLimitExceeded:
			return "resource_limit", "blocked", true
		}
	}
	return "", "", false
}

func parserTelemetryOutcome(err error, attempt, maxAttempts int) (code, result string) {
	if code, result, ok := parserSecurityOutcome(err); ok {
		return code, result
	}
	switch {
	case err == nil:
		return "none", "success"
	case errors.Is(err, errParseRunWorkerEmergencyStop):
		return "emergency_stop", "cancelled"
	case errors.Is(err, context.Canceled):
		return "parser_failure", "cancelled"
	case errors.Is(err, errParseRunWorkerKeyReuse):
		return "idempotency_conflict", "conflict"
	case errors.Is(err, errParseRunWorkerInProgress):
		return "worker_retry", "retry"
	}
	if attempt > 0 && attempt < maxAttempts && parserExecutionError(err) {
		return "worker_retry", "retry"
	}
	return "parser_failure", "failure"
}

func parserDigestPrefix(digest string) string {
	digest = strings.TrimPrefix(strings.TrimSpace(digest), "sha256:")
	if len(digest) < 16 {
		return ""
	}
	return "sha256:" + digest[:16]
}
