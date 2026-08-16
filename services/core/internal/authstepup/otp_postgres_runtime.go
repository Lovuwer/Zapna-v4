package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
)

type PostgresOTPLoginRuntimeStore struct {
	DB               db.Beginner
	CustomerTenantID string
}

func (s PostgresOTPLoginRuntimeStore) LookupPhoneRisk(
	ctx context.Context,
	phoneHMAC []byte,
) (PhoneRisk, error) {
	if s.DB == nil {
		return PhoneRisk{}, ErrOTPDecisionStoreUnavailable
	}
	var risk PhoneRisk
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.risk.lookup",
		RequestID: "otp-risk-lookup",
		ActorID:   "service:auth-otp-risk-store",
	}, func(ctx context.Context, tx db.Tx) error {
		row, err := db.New(tx).GetPhoneRiskByHMAC(ctx, phoneHMAC)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			risk = PhoneRisk{
				PhoneHMAC:     append([]byte(nil), phoneHMAC...),
				State:         PhoneRiskStateClear,
				Reasons:       []string{"none"},
				Source:        PhoneRiskSourceManual,
				LastCheckedAt: time.Now().UTC(),
			}
			return nil
		}
		if err != nil {
			return err
		}
		risk = PhoneRisk{
			PhoneHMAC:      append([]byte(nil), row.PhoneHMAC...),
			State:          PhoneRiskState(row.RiskState),
			Reasons:        append([]string(nil), row.RiskReasons...),
			Source:         PhoneRiskSource(row.Source),
			EffectiveUntil: row.EffectiveUntil.Time,
			LastCheckedAt:  row.LastCheckedAt,
		}
		return nil
	})
	return risk, err
}

func (s PostgresOTPLoginRuntimeStore) LookupActorByPhone(
	ctx context.Context,
	request OTPAccountLookupRequest,
) (OTPAccountLookupResult, error) {
	if s.DB == nil || len(request.PhoneHMAC) != 32 {
		return OTPAccountLookupResult{}, ErrOTPDecisionStoreUnavailable
	}
	surface := strings.TrimSpace(request.ClientSurface)
	if surface == "customer_app" || surface == "customer_web" {
		tenantID := strings.TrimSpace(s.CustomerTenantID)
		if request.Purpose != ProofPurposeLogin ||
			!request.RegisterIfMissing ||
			uuidInvalidOrPlatform(tenantID) {
			return OTPAccountLookupResult{}, nil
		}
		return OTPAccountLookupResult{
			Known:     false,
			ActorType: ActorTypeCustomer,
			TenantID:  tenantID,
		}, nil
	}
	var results []OTPAccountLookupResult
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.account.lookup",
		RequestID: firstNonEmpty(request.RequestID, "otp-account-lookup"),
		ActorID:   "service:auth-otp-account-resolver",
	}, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(
			ctx,
			`SELECT actor_id::text, actor_type, tenant_id::text
			   FROM public.v2_026_resolve_widget_login_actor($1, $2)`,
			request.PhoneHMAC,
			surface,
		)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var result OTPAccountLookupResult
			if err := rows.Scan(&result.ActorID, &result.ActorType, &result.TenantID); err != nil {
				return err
			}
			result.Known = true
			results = append(results, result)
		}
		return rows.Err()
	})
	if err != nil {
		return OTPAccountLookupResult{}, err
	}
	if len(results) != 1 {
		return OTPAccountLookupResult{}, nil
	}
	return results[0], nil
}

func uuidInvalidOrPlatform(value string) bool {
	return uuid.Validate(value) != nil || value == db.PlatformTenantID
}
