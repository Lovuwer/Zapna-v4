package apiversioning

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

func TestPostgresCompatibilityTelemetrySinkHashesInstallIDsBeforePersisting(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 30, 0, 0, time.UTC)
	db := &recordingTelemetryDB{}
	sink := NewPostgresCompatibilityTelemetrySink(db, func() time.Time { return now })
	rawInstallID := "inst_sensitive_device_identifier_123"

	if err := sink.RecordRawCompatibilityObservation(context.Background(), RawCompatibilityObservation{
		ObservedAt:        now.Add(-time.Minute),
		InstallID:         rawInstallID,
		App:               MobileAppCustomer,
		Platform:          MobilePlatformAndroid,
		NativeVersion:     mustParseSemVerValue("2.7.1"),
		RuntimeVersion:    mustParseSemVerValue("2.7.0"),
		APIClientVersion:  mustParseSemVerValue("1.14.2"),
		UpdateChannel:     MobileChannelProduction,
		RoutePattern:      "/v1/_meta/version-policy",
		Method:            "get",
		Decision:          string(DecisionAllow),
		CohortType:        CompatibilityCohortActiveInstall,
		RequestCount:      1,
		UnsupportedClient: false,
	}); err != nil {
		t.Fatalf("RecordRawCompatibilityObservation: %v", err)
	}

	insertArgs := db.insertArgs()
	if len(insertArgs) == 0 {
		t.Fatalf("persistent telemetry insert was not executed; events=%#v", db.events)
	}
	var sawHash bool
	hashPattern := regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	for _, arg := range insertArgs {
		value, ok := arg.(string)
		if !ok {
			continue
		}
		if strings.Contains(value, rawInstallID) || strings.Contains(value, "inst_sensitive") {
			t.Fatalf("persistent telemetry persisted raw install identifier in args %#v", insertArgs)
		}
		if hashPattern.MatchString(value) {
			sawHash = true
		}
	}
	if !sawHash {
		t.Fatalf("persistent telemetry insert args missing install hash: %#v", insertArgs)
	}
}

type recordingTelemetryDB struct {
	events []string
	tx     recordingTelemetryTx
}

func (d *recordingTelemetryDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	d.recordExec(sql, args...)
	return pgconn.CommandTag{}, nil
}

func (d *recordingTelemetryDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("Query is not used by telemetry sink unit tests")
}

func (d *recordingTelemetryDB) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("QueryRow is not used by telemetry sink unit tests")
}

func (d *recordingTelemetryDB) Begin(context.Context) (coredb.Tx, error) {
	d.events = append(d.events, "begin")
	d.tx.parent = d
	return &d.tx, nil
}

func (d *recordingTelemetryDB) insertArgs() []any {
	return d.tx.insertArgs
}

func (d *recordingTelemetryDB) recordExec(sql string, args ...any) {
	normalized := strings.Join(strings.Fields(sql), " ")
	d.events = append(d.events, "exec:"+normalized)
	if strings.Contains(normalized, "INSERT INTO api_raw_compatibility_observation") {
		d.tx.insertArgs = append([]any(nil), args...)
	}
}

type recordingTelemetryTx struct {
	parent     *recordingTelemetryDB
	insertArgs []any
}

func (tx *recordingTelemetryTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tx.parent.recordExec(sql, args...)
	return pgconn.CommandTag{}, nil
}

func (tx *recordingTelemetryTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("Query is not used by telemetry sink unit tests")
}

func (tx *recordingTelemetryTx) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("QueryRow is not used by telemetry sink unit tests")
}

func (tx *recordingTelemetryTx) Commit(context.Context) error {
	tx.parent.events = append(tx.parent.events, "commit")
	return nil
}

func (tx *recordingTelemetryTx) Rollback(context.Context) error {
	tx.parent.events = append(tx.parent.events, "rollback")
	return nil
}
