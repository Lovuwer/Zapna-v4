package db

import (
	"context"
	"errors"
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
		Action:    " api.idempotency_cleanup.count ",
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

func TestPlatformGlobalContextRequiresActionNameShape(t *testing.T) {
	for _, action := range []string{
		" ",
		"api route denied",
		"api.audit;drop",
		".api.audit",
		"api..audit",
		"api.audit_",
	} {
		t.Run(action, func(t *testing.T) {
			recorder := &recordingBeginner{}
			err := WithPlatformGlobal(context.Background(), recorder, PlatformContext{
				TenantID:  testPlatform,
				Action:    action,
				RequestID: testRequest,
				ActorID:   "platform_admin:44444444-4444-4444-4444-444444444444",
			}, func(ctx context.Context, tx Tx) error {
				t.Fatal("callback must not run with malformed platform action")
				return nil
			})

			if got := ErrorCode(err); got != "tenant.context_ambiguous" {
				t.Fatalf("ErrorCode(err) = %q, want tenant.context_ambiguous (err=%v)", got, err)
			}
			if recorder.beginCount != 0 {
				t.Fatalf("begin count = %d, want 0", recorder.beginCount)
			}
		})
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
