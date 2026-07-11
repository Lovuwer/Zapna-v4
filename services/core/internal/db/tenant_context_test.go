package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	testTenantA  = "11111111-1111-1111-1111-111111111111"
	testTenantB  = "22222222-2222-2222-2222-222222222222"
	testRequest  = "33333333-3333-3333-3333-333333333333"
	testActor    = "operator:44444444-4444-4444-4444-444444444444"
	testPlatform = "00000000-0000-0000-0000-000000000000"
)

func TestTenantContextSetsLocalStatementsBeforeWork(t *testing.T) {
	recorder := &recordingBeginner{}

	err := WithTenant(context.Background(), recorder, TenantContext{
		TenantID:  testTenantA,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		recorder.events = append(recorder.events, "callback")
		return nil
	})
	if err != nil {
		t.Fatalf("WithTenant returned error: %v", err)
	}

	want := []string{
		"begin",
		"exec:SET LOCAL app.tenant_id = '11111111-1111-1111-1111-111111111111'",
		"exec:SET LOCAL app.request_id = '33333333-3333-3333-3333-333333333333'",
		"exec:SET LOCAL app.actor_id = 'operator:44444444-4444-4444-4444-444444444444'",
		"callback",
		"commit",
	}
	if !reflect.DeepEqual(recorder.events, want) {
		t.Fatalf("events = %#v, want %#v", recorder.events, want)
	}
}

func TestPlatformGlobalContextSetsAuditedActionLocally(t *testing.T) {
	recorder := &recordingBeginner{}

	err := WithPlatformGlobal(context.Background(), recorder, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "api.idempotency_cleanup.count",
		RequestID: testRequest,
		ActorID:   "service:storefront-api-base-jobs",
	}, func(ctx context.Context, tx Tx) error {
		recorder.events = append(recorder.events, "callback")
		return nil
	})
	if err != nil {
		t.Fatalf("WithPlatformGlobal returned error: %v", err)
	}

	want := []string{
		"begin",
		"exec:SET LOCAL app.tenant_id = '00000000-0000-0000-0000-000000000000'",
		"exec:SET LOCAL app.request_id = '33333333-3333-3333-3333-333333333333'",
		"exec:SET LOCAL app.actor_id = 'service:storefront-api-base-jobs'",
		"exec:SET LOCAL app.platform_action = 'api.idempotency_cleanup.count'",
		"callback",
		"commit",
	}
	if !reflect.DeepEqual(recorder.events, want) {
		t.Fatalf("events = %#v, want %#v", recorder.events, want)
	}
}

func TestTenantContextMissingTenantReturnsTenantRequired(t *testing.T) {
	recorder := &recordingBeginner{}

	err := WithTenant(context.Background(), recorder, TenantContext{
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		t.Fatal("callback must not run without tenant context")
		return nil
	})

	if got := ErrorCode(err); got != "tenant.required" {
		t.Fatalf("ErrorCode(err) = %q, want tenant.required (err=%v)", got, err)
	}
	if recorder.beginCount != 0 {
		t.Fatalf("begin count = %d, want 0", recorder.beginCount)
	}
}

func TestTenantContextAmbiguousTenantReturnsClassification(t *testing.T) {
	recorder := &recordingBeginner{}

	err := WithTenant(context.Background(), recorder, TenantContext{
		TenantID:           testTenantA,
		CandidateTenantIDs: []string{testTenantA, testTenantB},
		RequestID:          testRequest,
		ActorID:            testActor,
	}, func(ctx context.Context, tx Tx) error {
		t.Fatal("callback must not run with ambiguous tenant context")
		return nil
	})

	if got := ErrorCode(err); got != "tenant.context_ambiguous" {
		t.Fatalf("ErrorCode(err) = %q, want tenant.context_ambiguous (err=%v)", got, err)
	}
	if recorder.beginCount != 0 {
		t.Fatalf("begin count = %d, want 0", recorder.beginCount)
	}
}

func TestTenantContextRejectsPlatformSentinelWithoutAuditedAction(t *testing.T) {
	recorder := &recordingBeginner{}

	err := WithTenant(context.Background(), recorder, TenantContext{
		TenantID:  PlatformTenantID,
		RequestID: testRequest,
		ActorID:   "platform_admin:44444444-4444-4444-4444-444444444444",
	}, func(ctx context.Context, tx Tx) error {
		t.Fatal("callback must not run when WithTenant receives the platform sentinel")
		return nil
	})

	if got := ErrorCode(err); got != "tenant.context_ambiguous" {
		t.Fatalf("ErrorCode(err) = %q, want tenant.context_ambiguous (err=%v)", got, err)
	}
	if recorder.beginCount != 0 {
		t.Fatalf("begin count = %d, want 0", recorder.beginCount)
	}
}

func TestTenantContextRollsBackWhenCallbackFails(t *testing.T) {
	recorder := &recordingBeginner{}
	callbackErr := errors.New("callback failed")

	err := WithTenant(context.Background(), recorder, TenantContext{
		TenantID:  testTenantA,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		return callbackErr
	})

	if !errors.Is(err, callbackErr) {
		t.Fatalf("WithTenant error = %v, want callback error", err)
	}
	if !containsEvent(recorder.events, "rollback") {
		t.Fatalf("events = %#v, want rollback", recorder.events)
	}
	if containsEvent(recorder.events, "commit") {
		t.Fatalf("events = %#v, did not want commit", recorder.events)
	}
}

func TestPlatformGlobalContextRequiresAuditedAction(t *testing.T) {
	recorder := &recordingBeginner{}

	err := WithPlatformGlobal(context.Background(), recorder, PlatformContext{
		TenantID:  testPlatform,
		Action:    "",
		RequestID: testRequest,
		ActorID:   "platform_admin:44444444-4444-4444-4444-444444444444",
	}, func(ctx context.Context, tx Tx) error {
		t.Fatal("callback must not run without audited platform action")
		return nil
	})

	if got := ErrorCode(err); got != "tenant.context_ambiguous" {
		t.Fatalf("ErrorCode(err) = %q, want tenant.context_ambiguous (err=%v)", got, err)
	}
	if recorder.beginCount != 0 {
		t.Fatalf("begin count = %d, want 0", recorder.beginCount)
	}
}

func TestTenantScopeTxRestoresPriorPlatformContext(t *testing.T) {
	tx := &tenantScopeRecordingTx{previousTenantID: PlatformTenantID, platformAction: "v2_029_upload_support_case_bind"}
	err := WithTenantScopeTx(context.Background(), tx, testTenantA, func(context.Context, Tx) error {
		tx.events = append(tx.events, "callback")
		return nil
	})
	if err != nil {
		t.Fatalf("WithTenantScopeTx returned error: %v", err)
	}
	want := []string{
		"query:SELECT current_setting('app.tenant_id', true), current_setting('app.platform_action', true)",
		"exec:SELECT set_config('app.tenant_id', $1, true):" + testTenantA,
		"callback",
		"exec:SELECT set_config('app.tenant_id', $1, true):" + PlatformTenantID,
	}
	if !reflect.DeepEqual(tx.events, want) {
		t.Fatalf("events = %#v, want %#v", tx.events, want)
	}
}

func TestTenantScopeTxRestoresPriorContextAfterCallbackFailure(t *testing.T) {
	callbackErr := errors.New("tenant work failed")
	tx := &tenantScopeRecordingTx{previousTenantID: PlatformTenantID, platformAction: "v2_029_upload_support_case_bind"}
	err := WithTenantScopeTx(context.Background(), tx, testTenantA, func(context.Context, Tx) error {
		return callbackErr
	})
	if !errors.Is(err, callbackErr) {
		t.Fatalf("WithTenantScopeTx error = %v, want callback error", err)
	}
	if got := tx.events[len(tx.events)-1]; got != "exec:SELECT set_config('app.tenant_id', $1, true):"+PlatformTenantID {
		t.Fatalf("last event = %q, want tenant restoration", got)
	}
}

func TestTenantScopeTxRestoresPriorContextAfterCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	tx := &tenantScopeRecordingTx{
		previousTenantID:   PlatformTenantID,
		platformAction:     "v2_029_upload_support_case_bind",
		rejectCanceledExec: true,
	}
	callbackErr := errors.New("tenant work cancelled")
	err := WithTenantScopeTx(ctx, tx, testTenantA, func(context.Context, Tx) error {
		cancel()
		return callbackErr
	})
	if !errors.Is(err, callbackErr) {
		t.Fatalf("WithTenantScopeTx error = %v, want callback error", err)
	}
	if strings.Contains(err.Error(), "restore tenant transaction context") {
		t.Fatalf("WithTenantScopeTx error = %v, restore must use cancellation-safe cleanup context", err)
	}
	if got := tx.events[len(tx.events)-1]; got != "exec:SELECT set_config('app.tenant_id', $1, true):"+PlatformTenantID {
		t.Fatalf("last event = %q, want tenant restoration", got)
	}
}

func TestTenantScopeTxRejectsCrossTenantSwitch(t *testing.T) {
	tx := &tenantScopeRecordingTx{previousTenantID: testTenantB}
	err := WithTenantScopeTx(context.Background(), tx, testTenantA, func(context.Context, Tx) error {
		t.Fatal("callback must not run for a cross-tenant switch")
		return nil
	})
	if got := ErrorCode(err); got != "tenant.context_ambiguous" {
		t.Fatalf("ErrorCode(err) = %q, want tenant.context_ambiguous (err=%v)", got, err)
	}
	want := []string{"query:SELECT current_setting('app.tenant_id', true), current_setting('app.platform_action', true)"}
	if !reflect.DeepEqual(tx.events, want) {
		t.Fatalf("events = %#v, want no context mutation %#v", tx.events, want)
	}
}

func TestTenantScopeTxRejectsInvalidOrSentinelTenantBeforeSwitch(t *testing.T) {
	for _, tenantID := range []string{"not-a-uuid", PlatformTenantID} {
		t.Run(tenantID, func(t *testing.T) {
			tx := &tenantScopeRecordingTx{previousTenantID: testTenantB}
			err := WithTenantScopeTx(context.Background(), tx, tenantID, func(context.Context, Tx) error {
				t.Fatal("callback must not run")
				return nil
			})
			if err == nil || len(tx.events) != 0 {
				t.Fatalf("invalid tenant result err=%v events=%#v, want validation denial before DB access", err, tx.events)
			}
		})
	}
}

func TestTenantScopeTxSurfacesRestoreFailure(t *testing.T) {
	tx := &tenantScopeRecordingTx{previousTenantID: PlatformTenantID, platformAction: "v2_029_upload_support_case_bind", failExecCall: 2}
	err := WithTenantScopeTx(context.Background(), tx, testTenantA, func(context.Context, Tx) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "restore tenant transaction context") {
		t.Fatalf("WithTenantScopeTx error = %v, want restore failure", err)
	}
}

func TestTenantScopeTxRejectsUnauditedPlatformCaller(t *testing.T) {
	tx := &tenantScopeRecordingTx{previousTenantID: PlatformTenantID}
	err := WithTenantScopeTx(context.Background(), tx, testTenantA, func(context.Context, Tx) error {
		t.Fatal("callback must not run for an unaudited platform caller")
		return nil
	})
	if got := ErrorCode(err); got != "tenant.context_ambiguous" {
		t.Fatalf("ErrorCode(err) = %q, want tenant.context_ambiguous (err=%v)", got, err)
	}
	if len(tx.events) != 1 || !strings.HasPrefix(tx.events[0], "query:") {
		t.Fatalf("events = %#v, want a read-only context check", tx.events)
	}
}

type recordingBeginner struct {
	beginCount int
	events     []string
}

func (r *recordingBeginner) Begin(ctx context.Context) (Tx, error) {
	r.beginCount++
	r.events = append(r.events, "begin")
	return &recordingTx{events: &r.events}, nil
}

type recordingTx struct {
	events *[]string
}

type tenantScopeRecordingTx struct {
	previousTenantID   string
	platformAction     string
	events             []string
	execCalls          int
	failExecCall       int
	rejectCanceledExec bool
}

func (r *tenantScopeRecordingTx) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	r.execCalls++
	value := ""
	if len(args) > 0 {
		value = fmt.Sprint(args[0])
	}
	r.events = append(r.events, "exec:"+query+":"+value)
	if r.failExecCall == r.execCalls {
		return pgconn.CommandTag{}, errors.New("forced set_config failure")
	}
	if r.rejectCanceledExec && ctx.Err() != nil {
		return pgconn.CommandTag{}, ctx.Err()
	}
	return pgconn.CommandTag{}, nil
}

func (r *tenantScopeRecordingTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("Query is not used by tenant scope transaction tests")
}

func (r *tenantScopeRecordingTx) QueryRow(_ context.Context, query string, _ ...any) pgx.Row {
	r.events = append(r.events, "query:"+strings.Join(strings.Fields(query), " "))
	return tenantScopeRow{
		values: []sql.NullString{
			{String: r.previousTenantID, Valid: true},
			{String: r.platformAction, Valid: r.platformAction != ""},
		},
	}
}

func (r *tenantScopeRecordingTx) Commit(context.Context) error   { return nil }
func (r *tenantScopeRecordingTx) Rollback(context.Context) error { return nil }

type tenantScopeRow struct {
	values []sql.NullString
}

func (r tenantScopeRow) Scan(dest ...any) error {
	if len(dest) != len(r.values) {
		return fmt.Errorf("tenant scope row destination count = %d, want %d", len(dest), len(r.values))
	}
	for index, value := range r.values {
		target, ok := dest[index].(*sql.NullString)
		if !ok {
			return fmt.Errorf("tenant scope row destination %d has type %T", index, dest[index])
		}
		*target = value
	}
	return nil
}

func (r *recordingTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	*r.events = append(*r.events, "exec:"+sql)
	return pgconn.CommandTag{}, nil
}

func (r *recordingTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	panic("Query is not used by tenant context unit tests")
}

func (r *recordingTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	panic("QueryRow is not used by tenant context unit tests")
}

func (r *recordingTx) Commit(ctx context.Context) error {
	*r.events = append(*r.events, "commit")
	return nil
}

func (r *recordingTx) Rollback(ctx context.Context) error {
	*r.events = append(*r.events, "rollback")
	return nil
}

func containsEvent(events []string, event string) bool {
	for _, candidate := range events {
		if candidate == event || strings.HasPrefix(candidate, event+":") {
			return true
		}
	}
	return false
}
