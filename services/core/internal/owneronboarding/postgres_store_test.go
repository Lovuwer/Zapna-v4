package owneronboarding

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/db"
)

type ownerOnboardingExec struct {
	sql  string
	args []any
}

type ownerOnboardingFakeBeginner struct {
	tx *ownerOnboardingFakeTx
}

func (b *ownerOnboardingFakeBeginner) Begin(context.Context) (db.Tx, error) {
	return b.tx, nil
}

type ownerOnboardingFakeTx struct {
	execs      []ownerOnboardingExec
	insertErr  error
	committed  bool
	rolledBack bool
}

func (t *ownerOnboardingFakeTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.execs = append(t.execs, ownerOnboardingExec{sql: sql, args: args})
	if strings.Contains(sql, "INSERT INTO public.initial_owner_invitation") && t.insertErr != nil {
		return pgconn.CommandTag{}, t.insertErr
	}
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (t *ownerOnboardingFakeTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected query")
}

func (t *ownerOnboardingFakeTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (t *ownerOnboardingFakeTx) Commit(context.Context) error {
	t.committed = true
	return nil
}

func (t *ownerOnboardingFakeTx) Rollback(context.Context) error {
	t.rolledBack = true
	return nil
}

func TestPostgresStoreUsesAuditedPlatformContextAndPersistsDigests(t *testing.T) {
	tx := &ownerOnboardingFakeTx{}
	store := NewPostgresStore(&ownerOnboardingFakeBeginner{tx: tx})
	invitation := testInvitation()

	if err := store.CreatePending(context.Background(), invitation); err != nil {
		t.Fatal(err)
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("unexpected transaction state committed=%t rolled_back=%t", tx.committed, tx.rolledBack)
	}
	joined := make([]string, 0, len(tx.execs))
	for _, call := range tx.execs {
		joined = append(joined, call.sql)
	}
	allSQL := strings.Join(joined, "\n")
	for _, required := range []string{
		"SET LOCAL app.tenant_id",
		"SET LOCAL app.actor_id",
		"SET LOCAL app.platform_action",
		"INSERT INTO public.initial_owner_invitation",
	} {
		if !strings.Contains(allSQL, required) {
			t.Fatalf("missing platform-scoped statement %q", required)
		}
	}
	var insert ownerOnboardingExec
	for _, call := range tx.execs {
		if strings.Contains(call.sql, "INSERT INTO public.initial_owner_invitation") {
			insert = call
			break
		}
	}
	if len(insert.args) != 11 {
		t.Fatalf("unexpected insert argument count %d", len(insert.args))
	}
	for _, arg := range insert.args {
		if value, ok := arg.(string); ok && strings.Contains(value, "+91") {
			t.Fatal("raw phone reached the Postgres adapter")
		}
	}
}

func TestPostgresStoreMapsUniqueViolationWithoutReturningStoredData(t *testing.T) {
	tx := &ownerOnboardingFakeTx{
		insertErr: &pgconn.PgError{Code: "23505", ConstraintName: "initial_owner_invitation_supermarket_ref_key"},
	}
	store := NewPostgresStore(&ownerOnboardingFakeBeginner{tx: tx})
	if err := store.CreatePending(context.Background(), testInvitation()); !errors.Is(err, ErrInviteAlreadyExists) {
		t.Fatalf("expected duplicate invite error, got %v", err)
	}
}

func testInvitation() Invitation {
	phone := sha256.Sum256([]byte("phone"))
	secret := sha256.Sum256([]byte("secret"))
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	return Invitation{
		ID:               uuid.MustParse("10000000-0000-4000-8000-000000000001"),
		SupermarketRef:   "pilot-supermarket",
		StoreName:        "Pilot Supermarket",
		PhoneHMAC:        phone,
		InvitationDigest: secret,
		State:            InviteStatePending,
		Version:          1,
		CreatedByActorID: ProvisionerActorID,
		RequestID:        "20000000-0000-4000-8000-000000000002",
		CreatedAt:        now,
		ExpiresAt:        now.Add(24 * time.Hour),
	}
}
