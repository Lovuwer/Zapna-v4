package authstepup

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"
	"time"

	"github.com/zapna/core/internal/db"
)

func TestPhoneRiskIntegrationProofSendDecisionRLS(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	phoneDigest := sha256.Sum256([]byte(fmt.Sprintf("phone-hmac-%d", runID)))
	phoneHMAC := phoneDigest[:]
	purpose := "login"

	if err := insertProofSendDecisionErr(t, ctx, pool, storeTestTenantA, integrationUUID(runID, 30), []byte("short-phone-hmac"), purpose); err == nil {
		t.Fatalf("short proof-send phone HMAC insert succeeded, want digest constraint failure")
	}

	insertProofSendDecision(t, ctx, pool, storeTestTenantA, integrationUUID(runID, 31), phoneHMAC, purpose)
	insertProofSendDecision(t, ctx, pool, storeTestTenantB, integrationUUID(runID, 32), phoneHMAC, purpose)

	var noContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM auth_proof_send_decision WHERE phone_hmac = $1", phoneHMAC).Scan(&noContextCount); err != nil {
		t.Fatalf("select proof send without tenant context: %v", err)
	}
	if noContextCount != 0 {
		t.Fatalf("proof send decisions visible without tenant context = %d, want 0", noContextCount)
	}

	var tenantACount int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + integrationUUID(runID, 33),
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM auth_proof_send_decision WHERE phone_hmac = $1", phoneHMAC).Scan(&tenantACount)
	}); err != nil {
		t.Fatalf("tenant A proof send select: %v", err)
	}
	if tenantACount != 1 {
		t.Fatalf("tenant A proof send rows = %d, want 1", tenantACount)
	}
}

func TestPhoneRiskIntegrationLockedStateCannotBeLowered(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	phoneDigest := sha256.Sum256([]byte(fmt.Sprintf("locked-phone-hmac-%d", runID)))
	phoneHMAC := phoneDigest[:]
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_phone_risk (
		  phone_hmac, risk_state, risk_reasons, source, last_checked_at
		)
		VALUES ($1, 'blocklisted', ARRAY['phone_blocklisted']::TEXT[], 'fraud_signal', $2)
	`, phoneHMAC, now); err != nil {
		t.Fatalf("insert locked phone risk: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		UPDATE auth_phone_risk
		SET risk_state = 'clear',
		    risk_reasons = ARRAY['none']::TEXT[],
		    source = 'support_recovery',
		    last_checked_at = $2
		WHERE phone_hmac = $1
	`, phoneHMAC, now.Add(time.Minute)); err == nil {
		t.Fatalf("direct SQL lowered locked phone risk state")
	}

	err := db.New(pool).UpsertPhoneRisk(ctx, db.UpsertPhoneRiskParams{
		PhoneHMAC:     phoneHMAC,
		RiskState:     "clear",
		RiskReasons:   []string{"none"},
		Source:        "support_recovery",
		LastCheckedAt: now.Add(2 * time.Minute),
	})
	if err == nil {
		t.Fatalf("UpsertPhoneRisk lowered locked phone risk state")
	}
}

func insertProofSendDecision(t *testing.T, ctx context.Context, pool db.Beginner, tenantID string, id string, phoneHMAC []byte, purpose string) {
	t.Helper()

	err := insertProofSendDecisionErr(t, ctx, pool, tenantID, id, phoneHMAC, purpose)
	if err != nil {
		t.Fatalf("insert proof send decision for tenant %s: %v", tenantID, err)
	}
}

func insertProofSendDecisionErr(t *testing.T, ctx context.Context, pool db.Beginner, tenantID string, id string, phoneHMAC []byte, purpose string) error {
	t.Helper()

	return db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + id,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_proof_send_decision (
			  id, tenant_id, phone_hmac, purpose, channel, status,
			  risk_decision_id, created_at, expires_at
			)
			VALUES ($1, $2, $3, $4, 'none_suppressed', 'suppressed', $5, now(), now() + interval '5 minutes')
		`, id, tenantID, phoneHMAC, purpose, integrationUUID(time.Now().UTC().UnixNano(), 34))
		return err
	})
}
