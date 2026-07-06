package db

import (
	"context"
	"database/sql"
	"time"
)

type v2004QuerySurface interface {
	InsertIdempotencyRecord(context.Context, InsertIdempotencyRecordParams) (IdempotencyRecord, error)
	LookupIdempotencyReplay(context.Context, LookupIdempotencyReplayParams) (IdempotencyRecord, error)
	CompleteIdempotencyRecord(context.Context, CompleteIdempotencyRecordParams) (IdempotencyRecord, error)
	LookupIdempotencyMismatch(context.Context, LookupIdempotencyMismatchParams) (IdempotencyRecord, error)
	InsertWebhookReceipt(context.Context, InsertWebhookReceiptParams) (APIWebhookReceipt, error)
	UpdateWebhookReceiptState(context.Context, UpdateWebhookReceiptStateParams) (APIWebhookReceipt, error)
	SelectUnresolvedWebhookReceipts(context.Context, SelectUnresolvedWebhookReceiptsParams) ([]SelectUnresolvedWebhookReceiptsRow, error)
	SelectWebhookDeadLetterAlertReceipts(context.Context, SelectWebhookDeadLetterAlertReceiptsParams) ([]SelectWebhookDeadLetterAlertReceiptsRow, error)
	ListRateLimitPolicies(context.Context) ([]RateLimitPolicy, error)
	GetRateLimitPolicyVersion(context.Context, string) (int32, error)
	AppendAPIAuditLog(context.Context, AppendAPIAuditLogParams) error
}

var _ v2004QuerySurface = (*Queries)(nil)

var _ = InsertIdempotencyRecordParams{
	TenantID:     "22222222-2222-4222-8222-222222222222",
	Scope:        "test.idempotency.v1",
	Key:          "idem-key-001",
	RequestHash:  "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	State:        "in_progress",
	ResourceType: sql.NullString{String: "test_resource", Valid: true},
	ResourceID:   sql.NullString{String: "resource-1", Valid: true},
	ActorType:    "operator",
	ActorID:      "operator:44444444-4444-4444-8444-444444444444",
	RequestID:    "33333333-3333-4333-8333-333333333333",
	ExpiresAt:    time.Date(2026, 7, 3, 12, 0, 0, 0, time.UTC),
	CreatedAt:    time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
	UpdatedAt:    time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
}

var _ = LookupIdempotencyReplayParams{
	TenantID:    "22222222-2222-4222-8222-222222222222",
	Scope:       "test.idempotency.v1",
	Key:         "idem-key-001",
	RequestHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
}

var _ = CompleteIdempotencyRecordParams{
	TenantID:       "22222222-2222-4222-8222-222222222222",
	Scope:          "test.idempotency.v1",
	Key:            "idem-key-001",
	RequestHash:    "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	ResponseStatus: 201,
	ResponseBody:   []byte(`{"ok":true}`),
	UpdatedAt:      time.Date(2026, 7, 2, 12, 1, 0, 0, time.UTC),
}

var _ = LookupIdempotencyMismatchParams{
	TenantID:    "22222222-2222-4222-8222-222222222222",
	Scope:       "test.idempotency.v1",
	Key:         "idem-key-001",
	RequestHash: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
}

var _ = InsertWebhookReceiptParams{
	ID:                 "55555555-5555-4555-8555-555555555555",
	Provider:           "storefront-test",
	ProviderEventID:    sql.NullString{String: "evt_123", Valid: true},
	RawBodyHash:        "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
	SignatureStatus:    "verified",
	ProviderAccountRef: "acct_test",
	ResolvedTenantID:   sql.NullString{String: "22222222-2222-4222-8222-222222222222", Valid: true},
	ObjectRefType:      sql.NullString{String: "payment", Valid: true},
	ObjectRefID:        sql.NullString{String: "pay_123", Valid: true},
	State:              "tenant_resolved",
	ErrorCode:          sql.NullString{},
	RequestID:          "33333333-3333-4333-8333-333333333333",
	ReceivedAt:         time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
	ProcessedAt:        sql.NullTime{},
	CreatedAt:          time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
	UpdatedAt:          time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
}

var _ = UpdateWebhookReceiptStateParams{
	ID:               "55555555-5555-4555-8555-555555555555",
	State:            "processed",
	ErrorCode:        sql.NullString{},
	ResolvedTenantID: sql.NullString{String: "22222222-2222-4222-8222-222222222222", Valid: true},
	ProcessedAt:      sql.NullTime{Time: time.Date(2026, 7, 2, 12, 2, 0, 0, time.UTC), Valid: true},
	UpdatedAt:        time.Date(2026, 7, 2, 12, 2, 0, 0, time.UTC),
}

var _ = AppendAPIAuditLogParams{
	ID:               "11111111-1111-4111-8111-111111111111",
	TenantID:         "22222222-2222-4222-8222-222222222222",
	RequestID:        "33333333-3333-4333-8333-333333333333",
	TraceID:          sql.NullString{String: "trace-1", Valid: true},
	ActorType:        "operator",
	ActorID:          "operator:44444444-4444-4444-8444-444444444444",
	Capability:       sql.NullString{String: "tenant.audit.write", Valid: true},
	Action:           "test.audit.append",
	TargetType:       sql.NullString{String: "test_target", Valid: true},
	TargetID:         sql.NullString{String: "target-1", Valid: true},
	Decision:         "allow",
	Reason:           sql.NullString{String: "typed-query-coverage", Valid: true},
	IdempotencyScope: sql.NullString{String: "test.audit", Valid: true},
	IdempotencyKey:   sql.NullString{String: "key-hash", Valid: true},
	SafeOld:          []byte(`{"state":"old"}`),
	SafeNew:          []byte(`{"state":"new"}`),
	SafeDiff:         []byte(`{"state":["old","new"]}`),
	IPHash:           sql.NullString{String: "ip-hash", Valid: true},
	UserAgentHash:    sql.NullString{String: "ua-hash", Valid: true},
	DeviceHash:       sql.NullString{String: "device-hash", Valid: true},
	RetentionClass:   "security",
	CreatedAt:        time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
}

var _ = SelectWebhookDeadLetterAlertReceiptsParams{
	OlderThan: time.Date(2026, 7, 2, 12, 0, 0, 0, time.UTC),
}
