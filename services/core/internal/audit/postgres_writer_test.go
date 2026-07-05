package audit

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

func TestPostgresWriterUsesPlatformContextForPlatformAuditEntry(t *testing.T) {
	tx := &recordingAuditTx{}
	writer := &PostgresWriter{DB: &recordingAuditBeginner{tx: tx}}
	err := writer.WriteAudit(context.Background(), Entry{
		TenantID:       coredb.PlatformTenantID,
		RequestID:      "33333333-3333-4333-8333-333333333333",
		ActorType:      "service",
		ActorID:        "service:route-authorization",
		Capability:     "customer.profile.write",
		Action:         "authorization.route.denied",
		TargetType:     "api_route",
		TargetID:       "updateCustomerProfile",
		Decision:       "deny",
		Reason:         "tenant.required",
		RetentionClass: RetentionClassSecurity,
	})
	if err != nil {
		t.Fatalf("WriteAudit returned error: %v", err)
	}
	for _, expected := range []string{
		"SET LOCAL app.tenant_id = '00000000-0000-0000-0000-000000000000'",
		"SET LOCAL app.request_id = '33333333-3333-4333-8333-333333333333'",
		"SET LOCAL app.actor_id = 'service:route-authorization'",
		"SET LOCAL app.platform_action = 'authorization.route.denied'",
	} {
		if !tx.containsExec(expected) {
			t.Fatalf("platform audit context missing %q from execs %#v", expected, tx.execs)
		}
	}
	if !tx.committed {
		t.Fatalf("platform audit transaction was not committed")
	}
}

type recordingAuditBeginner struct {
	tx *recordingAuditTx
}

func (r *recordingAuditBeginner) Begin(context.Context) (coredb.Tx, error) {
	return r.tx, nil
}

type recordingAuditTx struct {
	execs     []string
	committed bool
	rolled    bool
}

func (r *recordingAuditTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	r.execs = append(r.execs, strings.TrimSpace(sql))
	return pgconn.CommandTag{}, nil
}

func (r *recordingAuditTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("recording query not implemented")
}

func (r *recordingAuditTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (r *recordingAuditTx) Commit(context.Context) error {
	r.committed = true
	return nil
}

func (r *recordingAuditTx) Rollback(context.Context) error {
	r.rolled = true
	return nil
}

func (r *recordingAuditTx) containsExec(expected string) bool {
	for _, exec := range r.execs {
		if exec == expected {
			return true
		}
	}
	return false
}
