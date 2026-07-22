package storepayments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

type PostgresStore struct{}

func NewPostgresStore() *PostgresStore {
	return &PostgresStore{}
}

func (s *PostgresStore) CreateProviderConfigTx(ctx context.Context, tx coredb.Tx, config ProviderConfig) (ProviderConfig, error) {
	if tx == nil || config.State != ProviderConfigDraft || config.WebhookBinding != "" {
		return ProviderConfig{}, ErrInvariantViolation
	}
	config.WebhookBinding = "wh_" + uuid.NewString()
	if config.Validate() != nil {
		return ProviderConfig{}, ErrInvariantViolation
	}
	created, err := scanProviderConfig(tx.QueryRow(ctx, `
		INSERT INTO store_payment_provider_config (
			tenant_id, store_id, config_id, provider, environment, provider_account_ref,
			key_id, key_secret_ref, webhook_secret_ref, webhook_binding, state, version
		)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9, $10, 'draft', 1)
		RETURNING `+providerConfigColumns(),
		config.TenantID, config.StoreID, config.ConfigID, config.Provider, config.Environment,
		config.ProviderAccountRef, config.KeyID, config.KeySecretRef, config.WebhookSecretRef,
		config.WebhookBinding,
	))
	return created, mapStoreError(err)
}

func (s *PostgresStore) ActivateProviderConfigTx(ctx context.Context, tx coredb.Tx, tenantID, storeID, configID string, expectedVersion int64, at time.Time) (ProviderConfig, error) {
	if tx == nil || tenantID == "" || storeID == "" || configID == "" || expectedVersion < 1 || at.IsZero() {
		return ProviderConfig{}, ErrInvariantViolation
	}
	var provider, environment string
	if err := tx.QueryRow(ctx, `
		SELECT provider, environment
		FROM store_payment_provider_config
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND config_id = $3::uuid
		FOR UPDATE
	`, tenantID, storeID, configID).Scan(&provider, &environment); err != nil {
		return ProviderConfig{}, mapStoreError(err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE store_payment_provider_config
		SET state = 'retired', retired_at = $5, updated_at = $5, version = version + 1
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND provider = $3
		  AND environment = $4 AND state = 'active' AND config_id <> $6::uuid
	`, tenantID, storeID, provider, environment, at, configID); err != nil {
		return ProviderConfig{}, err
	}
	config, err := scanProviderConfig(tx.QueryRow(ctx, `
		UPDATE store_payment_provider_config
		SET state = 'active', activated_at = $5, retired_at = NULL, updated_at = $5, version = version + 1
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND config_id = $3::uuid AND version = $4
		  AND state IN ('draft', 'active')
		RETURNING `+providerConfigColumns(),
		tenantID, storeID, configID, expectedVersion, at,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderConfig{}, ErrStaleVersion
	}
	return config, err
}

func (s *PostgresStore) RetireProviderConfigTx(ctx context.Context, tx coredb.Tx, tenantID, storeID, configID string, expectedVersion int64, at time.Time) (ProviderConfig, error) {
	if tx == nil || tenantID == "" || storeID == "" || configID == "" || expectedVersion < 1 || at.IsZero() {
		return ProviderConfig{}, ErrInvariantViolation
	}
	config, err := scanProviderConfig(tx.QueryRow(ctx, `
		UPDATE store_payment_provider_config
		SET state = 'retired', retired_at = $5, updated_at = $5, version = version + 1
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND config_id = $3::uuid AND version = $4
		  AND state <> 'retired'
		RETURNING `+providerConfigColumns(),
		tenantID, storeID, configID, expectedVersion, at,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderConfig{}, ErrStaleVersion
	}
	return config, err
}

func (s *PostgresStore) ActiveProviderConfigTx(ctx context.Context, tx coredb.Tx, tenantID, storeID, environment string) (ProviderConfig, error) {
	if tx == nil || tenantID == "" || storeID == "" || (environment != "test" && environment != "live") {
		return ProviderConfig{}, ErrInvariantViolation
	}
	config, err := scanProviderConfig(tx.QueryRow(ctx, `
		SELECT `+providerConfigColumns()+`
		FROM store_payment_provider_config
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND provider = 'razorpay'
		  AND environment = $3 AND state = 'active'
	`, tenantID, storeID, environment))
	return config, mapStoreError(err)
}

func (s *PostgresStore) InsertSubmittedAttemptTx(ctx context.Context, tx coredb.Tx, attempt PaymentAttempt) (PaymentAttempt, error) {
	if tx == nil || attempt.Validate() != nil || attempt.State != PaymentProviderOrderSubmitted {
		return PaymentAttempt{}, ErrInvariantViolation
	}
	inserted, err := scanPaymentAttempt(tx.QueryRow(ctx, `
		INSERT INTO razorpay_payment_attempt (
			attempt_id, tenant_id, store_id, order_id, config_id, provider,
			provider_account_ref, amount_paise, captured_paise, currency, receipt,
			provider_order_ref, provider_payment_ref, state, verification_source,
			expires_at, version, reconcile_available_at, reconcile_attempts,
			reconcile_lease_owner, reconcile_lease_expires_at, reconcile_last_error_code,
			reconcile_version
		)
		VALUES (
			$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7, $8, $9, $10,
			$11, NULLIF($12, ''), NULLIF($13, ''), $14, NULLIF($15, ''), $16, $17,
			NULLIF($18, '0001-01-01 00:00:00+00'::timestamptz), $19,
			NULLIF($20, ''), NULLIF($21, '0001-01-01 00:00:00+00'::timestamptz),
			NULLIF($22, ''), $23
		)
		ON CONFLICT (tenant_id, order_id, provider) DO NOTHING
		RETURNING `+paymentAttemptColumns(),
		attempt.AttemptID, attempt.TenantID, attempt.StoreID, attempt.OrderID, attempt.ConfigID,
		attempt.Provider, attempt.ProviderAccountRef, attempt.AmountPaise, attempt.CapturedPaise,
		attempt.Currency, attempt.Receipt, attempt.ProviderOrderRef, attempt.ProviderPaymentRef,
		string(attempt.State), attempt.VerificationSource, attempt.ExpiresAt, attempt.Version,
		nullableTimestamp(attempt.ReconcileAvailableAt), attempt.ReconcileAttempts,
		attempt.ReconcileLeaseOwner, nullableTimestamp(attempt.ReconcileLeaseExpiry),
		attempt.ReconcileLastError, attempt.ReconcileVersion,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentAttempt{}, ErrDuplicateAttempt
	}
	if err != nil {
		return PaymentAttempt{}, mapStoreError(err)
	}
	return inserted, nil
}

func (s *PostgresStore) AttemptByOrderTx(ctx context.Context, tx coredb.Tx, tenantID, storeID, orderID string) (PaymentAttempt, error) {
	if tx == nil || tenantID == "" || storeID == "" || orderID == "" {
		return PaymentAttempt{}, ErrInvariantViolation
	}
	attempt, err := scanPaymentAttempt(tx.QueryRow(ctx, `
		SELECT `+paymentAttemptColumns()+`
		FROM razorpay_payment_attempt
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid
		  AND order_id = $3::uuid AND provider = 'razorpay'
	`, tenantID, storeID, orderID))
	return attempt, mapStoreError(err)
}

func (s *PostgresStore) TransitionAttemptTx(
	ctx context.Context,
	tx coredb.Tx,
	tenantID, storeID,
	attemptID string,
	expectedVersion int64,
	next PaymentState,
	capturedPaise int64,
	providerOrderRef, providerPaymentRef string,
	verificationSource VerificationSource,
) (PaymentAttempt, error) {
	if tx == nil || tenantID == "" || storeID == "" || attemptID == "" ||
		expectedVersion < 1 || !next.Valid() || capturedPaise < 0 ||
		(providerOrderRef != "" && !safeRefPattern.MatchString(providerOrderRef)) ||
		(providerPaymentRef != "" && !safeRefPattern.MatchString(providerPaymentRef)) ||
		!verificationSource.Valid() {
		return PaymentAttempt{}, ErrInvariantViolation
	}
	current, err := scanPaymentAttempt(tx.QueryRow(ctx, `
		SELECT `+paymentAttemptColumns()+`
		FROM razorpay_payment_attempt
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND attempt_id = $3::uuid
		FOR UPDATE
	`, tenantID, storeID, attemptID))
	if err != nil {
		return PaymentAttempt{}, mapStoreError(err)
	}
	if current.Version != expectedVersion || !CanTransitionPayment(current.State, next) {
		return PaymentAttempt{}, ErrStaleVersion
	}
	if providerOrderRef != "" && current.ProviderOrderRef != "" && current.ProviderOrderRef != providerOrderRef {
		return PaymentAttempt{}, ErrInvariantViolation
	}
	if providerPaymentRef != "" && current.ProviderPaymentRef != "" && current.ProviderPaymentRef != providerPaymentRef {
		return PaymentAttempt{}, ErrInvariantViolation
	}
	updated, err := scanPaymentAttempt(tx.QueryRow(ctx, `
		UPDATE razorpay_payment_attempt
		SET state = $5, captured_paise = $6,
		    provider_order_ref = COALESCE(NULLIF($7, ''), provider_order_ref),
		    provider_payment_ref = COALESCE(NULLIF($8, ''), provider_payment_ref),
		    verification_source = COALESCE(NULLIF($9, ''), verification_source),
		    version = version + 1, updated_at = now()
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid
		  AND attempt_id = $3::uuid AND version = $4
		RETURNING `+paymentAttemptColumns(),
		tenantID, storeID, attemptID, expectedVersion, string(next), capturedPaise,
		providerOrderRef, providerPaymentRef, verificationSource,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentAttempt{}, ErrStaleVersion
	}
	return updated, mapStoreError(err)
}

func (s *PostgresStore) ScheduleReconciliationTx(
	ctx context.Context,
	tx coredb.Tx,
	tenantID, storeID, attemptID string,
	expectedVersion int64,
	availableAt time.Time,
	errorCode SafeErrorCode,
) (PaymentAttempt, error) {
	if tx == nil || tenantID == "" || storeID == "" || attemptID == "" ||
		expectedVersion < 1 || availableAt.IsZero() || !errorCode.Valid() {
		return PaymentAttempt{}, ErrInvariantViolation
	}
	attempt, err := scanPaymentAttempt(tx.QueryRow(ctx, `
		UPDATE razorpay_payment_attempt
		SET reconcile_available_at = $5, reconcile_last_error_code = NULLIF($6, ''),
		    version = version + 1, updated_at = now()
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND attempt_id = $3::uuid
		  AND version = $4 AND state IN ('provider_order_unknown', 'checkout_pending')
		RETURNING `+paymentAttemptColumns(),
		tenantID, storeID, attemptID, expectedVersion, availableAt, string(errorCode),
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentAttempt{}, ErrStaleVersion
	}
	return attempt, mapStoreError(err)
}

func (s *PostgresStore) ClaimReconciliationTx(ctx context.Context, tx coredb.Tx, tenantID, storeID, owner string, now, leaseExpiry time.Time) (ReconciliationClaim, error) {
	if tx == nil || tenantID == "" || storeID == "" || owner == "" || now.IsZero() || !leaseExpiry.After(now) {
		return ReconciliationClaim{}, ErrInvariantViolation
	}
	var claim ReconciliationClaim
	err := tx.QueryRow(ctx, `
		WITH candidate AS (
			SELECT attempt_id
			FROM razorpay_payment_attempt
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid
			  AND reconcile_available_at IS NOT NULL
			  AND reconcile_available_at <= $4
			  AND (reconcile_lease_expires_at IS NULL OR reconcile_lease_expires_at <= $4)
			  AND reconcile_attempts < 100
			  AND state IN ('provider_order_unknown', 'checkout_pending')
			ORDER BY reconcile_available_at, attempt_id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE razorpay_payment_attempt AS attempt
		SET reconcile_lease_owner = $3, reconcile_lease_expires_at = $5,
		    reconcile_attempts = reconcile_attempts + 1,
		    reconcile_version = reconcile_version + 1, updated_at = $4
		FROM candidate
		WHERE attempt.tenant_id = $1::uuid AND attempt.store_id = $2::uuid
		  AND attempt.attempt_id = candidate.attempt_id
		RETURNING attempt.attempt_id::text, attempt.tenant_id::text, attempt.store_id::text,
		          attempt.reconcile_lease_owner, attempt.reconcile_lease_expires_at,
		          attempt.reconcile_version
	`, tenantID, storeID, owner, now, leaseExpiry).Scan(
		&claim.AttemptID, &claim.TenantID, &claim.StoreID,
		&claim.LeaseOwner, &claim.LeaseExpiry, &claim.Version,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ReconciliationClaim{}, ErrNotFound
	}
	return claim, err
}

func (s *PostgresStore) FinalizeReconciliationTx(ctx context.Context, tx coredb.Tx, claim ReconciliationClaim, at time.Time) error {
	if tx == nil || at.IsZero() {
		return ErrInvariantViolation
	}
	tag, err := tx.Exec(ctx, `
		UPDATE razorpay_payment_attempt
		SET reconcile_available_at = NULL, reconcile_lease_owner = NULL,
		    reconcile_lease_expires_at = NULL, reconcile_last_error_code = NULL,
		    updated_at = $6
		WHERE attempt_id = $1::uuid AND tenant_id = $2::uuid AND store_id = $3::uuid
		  AND reconcile_lease_owner = $4 AND reconcile_version = $5
		  AND reconcile_lease_expires_at > $6
	`, claim.AttemptID, claim.TenantID, claim.StoreID, claim.LeaseOwner, claim.Version, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	return nil
}

func (s *PostgresStore) ReleaseReconciliationTx(ctx context.Context, tx coredb.Tx, claim ReconciliationClaim, next time.Time, errorCode SafeErrorCode) error {
	if tx == nil || next.IsZero() || !errorCode.Valid() {
		return ErrInvariantViolation
	}
	tag, err := tx.Exec(ctx, `
		UPDATE razorpay_payment_attempt
		SET reconcile_available_at = $6, reconcile_lease_owner = NULL,
		    reconcile_lease_expires_at = NULL, reconcile_last_error_code = NULLIF($7, ''),
		    updated_at = now()
		WHERE attempt_id = $1::uuid AND tenant_id = $2::uuid AND store_id = $3::uuid
		  AND reconcile_lease_owner = $4 AND reconcile_version = $5
	`, claim.AttemptID, claim.TenantID, claim.StoreID, claim.LeaseOwner, claim.Version, next, string(errorCode))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	return nil
}

func (s *PostgresStore) InsertFactTx(ctx context.Context, tx coredb.Tx, fact PaymentFact) (PaymentFact, error) {
	if tx == nil || fact.Validate() != nil {
		return PaymentFact{}, ErrInvariantViolation
	}
	inserted, err := scanPaymentFact(tx.QueryRow(ctx, `
		INSERT INTO store_payment_fact_outbox (
			fact_id, tenant_id, store_id, order_id, payment_attempt_id, refund_attempt_id,
			provider_account_ref, provider_object_ref, fact_type, outcome_identity,
			amount_paise, currency, aggregate_version, idempotency_key, available_at
		)
		VALUES (
			$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, NULLIF($6, '')::uuid,
			$7, NULLIF($8, ''), $9, $10, $11, NULLIF($12, ''), $13, $14, $15
		)
		ON CONFLICT (tenant_id, outcome_identity) DO NOTHING
		RETURNING `+paymentFactColumns(),
		fact.FactID, fact.TenantID, fact.StoreID, fact.OrderID, fact.PaymentAttemptID,
		fact.RefundAttemptID, fact.ProviderAccountRef, fact.ProviderObjectRef, fact.FactType,
		fact.OutcomeIdentity, fact.AmountPaise, fact.Currency, fact.AggregateVersion,
		fact.IdempotencyKey, fact.AvailableAt,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentFact{}, ErrDuplicateFact
	}
	return inserted, err
}

func (s *PostgresStore) ClaimFactsTx(ctx context.Context, tx coredb.Tx, tenantID, storeID, owner string, now, leaseExpiry time.Time, limit int) ([]FactClaim, error) {
	if tx == nil || tenantID == "" || storeID == "" || owner == "" || limit < 1 || limit > 50 || !leaseExpiry.After(now) {
		return nil, ErrInvariantViolation
	}
	rows, err := tx.Query(ctx, `
		WITH candidates AS (
			SELECT fact_id
			FROM store_payment_fact_outbox
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid
			  AND delivered_at IS NULL AND available_at <= $4
			  AND (lease_expires_at IS NULL OR lease_expires_at <= $4)
			  AND attempts < 100
			ORDER BY available_at, fact_id
			FOR UPDATE SKIP LOCKED
			LIMIT $6
		)
		UPDATE store_payment_fact_outbox AS fact
		SET lease_owner = $3, lease_expires_at = $5, attempts = attempts + 1
		FROM candidates
		WHERE fact.tenant_id = $1::uuid AND fact.store_id = $2::uuid
		  AND fact.fact_id = candidates.fact_id
		RETURNING `+paymentFactColumns("fact"),
		tenantID, storeID, owner, now, leaseExpiry, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var claims []FactClaim
	for rows.Next() {
		fact, err := scanPaymentFact(rows)
		if err != nil {
			return nil, err
		}
		claims = append(claims, FactClaim{Fact: fact})
	}
	return claims, rows.Err()
}

func (s *PostgresStore) AcknowledgeFactTx(ctx context.Context, tx coredb.Tx, claim FactClaim, at time.Time) error {
	if tx == nil || at.IsZero() {
		return ErrInvariantViolation
	}
	tag, err := tx.Exec(ctx, `
		UPDATE store_payment_fact_outbox
		SET delivered_at = $6, lease_owner = NULL, lease_expires_at = NULL, last_error_code = NULL
		WHERE fact_id = $1::uuid AND tenant_id = $2::uuid AND store_id = $3::uuid
		  AND lease_owner = $4 AND lease_expires_at = $5
		  AND delivered_at IS NULL AND lease_expires_at > $6
	`, claim.Fact.FactID, claim.Fact.TenantID, claim.Fact.StoreID,
		claim.Fact.LeaseOwner, claim.Fact.LeaseExpiresAt, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	return nil
}

func (s *PostgresStore) ReleaseFactTx(ctx context.Context, tx coredb.Tx, claim FactClaim, next time.Time, errorCode SafeErrorCode) error {
	if tx == nil || next.IsZero() || !errorCode.Valid() {
		return ErrInvariantViolation
	}
	tag, err := tx.Exec(ctx, `
		UPDATE store_payment_fact_outbox
		SET available_at = $6, lease_owner = NULL, lease_expires_at = NULL,
		    last_error_code = NULLIF($7, '')
		WHERE fact_id = $1::uuid AND tenant_id = $2::uuid AND store_id = $3::uuid
		  AND lease_owner = $4 AND lease_expires_at = $5 AND delivered_at IS NULL
	`, claim.Fact.FactID, claim.Fact.TenantID, claim.Fact.StoreID,
		claim.Fact.LeaseOwner, claim.Fact.LeaseExpiresAt, next, string(errorCode))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLeaseLost
	}
	return nil
}

func providerConfigColumns() string {
	return `tenant_id::text, store_id::text, config_id::text, provider, environment,
		provider_account_ref, key_id, key_secret_ref, webhook_secret_ref, webhook_binding,
		state, version, created_at, updated_at,
		COALESCE(activated_at, '0001-01-01 00:00:00+00'::timestamptz),
		COALESCE(retired_at, '0001-01-01 00:00:00+00'::timestamptz)`
}

func scanProviderConfig(row coredb.Row) (ProviderConfig, error) {
	var config ProviderConfig
	err := row.Scan(
		&config.TenantID, &config.StoreID, &config.ConfigID, &config.Provider,
		&config.Environment, &config.ProviderAccountRef, &config.KeyID,
		&config.KeySecretRef, &config.WebhookSecretRef, &config.WebhookBinding,
		&config.State, &config.Version, &config.CreatedAt, &config.UpdatedAt,
		&config.ActivatedAt, &config.RetiredAt,
	)
	return config, err
}

func paymentAttemptColumns() string {
	return `attempt_id::text, tenant_id::text, store_id::text, order_id::text, config_id::text,
		provider, provider_account_ref, amount_paise, captured_paise, currency, receipt,
		COALESCE(provider_order_ref, ''), COALESCE(provider_payment_ref, ''), state,
		COALESCE(verification_source, ''), expires_at, version,
		COALESCE(reconcile_available_at, '0001-01-01 00:00:00+00'::timestamptz),
		reconcile_attempts, COALESCE(reconcile_lease_owner, ''),
		COALESCE(reconcile_lease_expires_at, '0001-01-01 00:00:00+00'::timestamptz),
		COALESCE(reconcile_last_error_code, ''), reconcile_version, created_at, updated_at`
}

func scanPaymentAttempt(row coredb.Row) (PaymentAttempt, error) {
	var attempt PaymentAttempt
	err := row.Scan(
		&attempt.AttemptID, &attempt.TenantID, &attempt.StoreID, &attempt.OrderID,
		&attempt.ConfigID, &attempt.Provider, &attempt.ProviderAccountRef,
		&attempt.AmountPaise, &attempt.CapturedPaise, &attempt.Currency, &attempt.Receipt,
		&attempt.ProviderOrderRef, &attempt.ProviderPaymentRef, &attempt.State,
		&attempt.VerificationSource, &attempt.ExpiresAt, &attempt.Version,
		&attempt.ReconcileAvailableAt, &attempt.ReconcileAttempts,
		&attempt.ReconcileLeaseOwner, &attempt.ReconcileLeaseExpiry,
		&attempt.ReconcileLastError, &attempt.ReconcileVersion,
		&attempt.CreatedAt, &attempt.UpdatedAt,
	)
	return attempt, err
}

func paymentFactColumns(alias ...string) string {
	prefix := ""
	if len(alias) > 0 && alias[0] != "" {
		prefix = alias[0] + "."
	}
	return fmt.Sprintf(`%[1]sfact_id::text, %[1]stenant_id::text, %[1]sstore_id::text,
		%[1]sorder_id::text, %[1]spayment_attempt_id::text,
		COALESCE(%[1]srefund_attempt_id::text, ''), %[1]sprovider_account_ref,
		COALESCE(%[1]sprovider_object_ref, ''), %[1]sfact_type, %[1]soutcome_identity,
		%[1]samount_paise, COALESCE(%[1]scurrency, ''), %[1]saggregate_version,
		%[1]sidempotency_key, %[1]savailable_at, %[1]sattempts,
		COALESCE(%[1]slease_owner, ''),
		COALESCE(%[1]slease_expires_at, '0001-01-01 00:00:00+00'::timestamptz),
		COALESCE(%[1]slast_error_code, ''),
		COALESCE(%[1]sdelivered_at, '0001-01-01 00:00:00+00'::timestamptz),
		%[1]screated_at`, prefix)
}

func scanPaymentFact(row coredb.Row) (PaymentFact, error) {
	var fact PaymentFact
	err := row.Scan(
		&fact.FactID, &fact.TenantID, &fact.StoreID, &fact.OrderID,
		&fact.PaymentAttemptID, &fact.RefundAttemptID, &fact.ProviderAccountRef,
		&fact.ProviderObjectRef, &fact.FactType, &fact.OutcomeIdentity,
		&fact.AmountPaise, &fact.Currency, &fact.AggregateVersion, &fact.IdempotencyKey,
		&fact.AvailableAt, &fact.Attempts, &fact.LeaseOwner, &fact.LeaseExpiresAt,
		&fact.LastErrorCode, &fact.DeliveredAt, &fact.CreatedAt,
	)
	return fact, err
}

func nullableTimestamp(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value
}

func mapStoreError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		var target error
		switch pgErr.ConstraintName {
		case "razorpay_payment_attempt_logical_order_idx":
			target = ErrDuplicateAttempt
		case "razorpay_payment_attempt_receipt_idx":
			target = ErrDuplicateReceipt
		case "razorpay_payment_attempt_provider_order_idx", "razorpay_payment_attempt_provider_payment_idx":
			target = ErrDuplicateProviderRef
		case "store_payment_provider_config_pkey", "store_payment_provider_config_one_active_idx",
			"store_payment_provider_config_webhook_binding_idx":
			target = ErrDuplicateConfig
		case "store_payment_fact_outbox_outcome_idx":
			target = ErrDuplicateFact
		default:
			target = ErrInvariantViolation
		}
		return fmt.Errorf("%w: %s", target, pgErr.ConstraintName)
	}
	return err
}

var _ Store = (*PostgresStore)(nil)
