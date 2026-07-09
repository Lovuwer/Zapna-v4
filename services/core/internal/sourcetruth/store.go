package sourcetruth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
)

var (
	ErrGuardrailEventStoreUnavailable = errors.New("source truth guardrail event store unavailable")
	ErrGuardrailEventInvalid          = errors.New("source truth guardrail event invalid")
)

type GuardrailEventStore interface {
	RecordCheck(context.Context, GuardrailCheckEventInput) (GuardrailEvent, error)
}

type GuardrailCheckEventInput struct {
	RequestID    string
	ActorID      string
	Request      CheckRequest
	Response     CheckResponse
	AuditEventID string
	CreatedAt    time.Time
}

type GuardrailEvent struct {
	EventID       string
	TenantID      string
	StoreID       string
	OutletID      string
	SourceSpec    SourceSpec
	GuardrailCode GuardrailCode
	Result        CheckResultKind
	SafeRef       string
	AuditEventID  string
	CreatedAt     time.Time
}

type GuardrailEventListFilter struct {
	TenantID            string
	StoreID             string
	OutletID            string
	SafeRef             string
	SupportCaseID       string
	SupportCaseStoreID  string
	SupportCaseOutletID string
	RequestID           string
	ActorID             string
	Since               time.Time
	Before              time.Time
	Limit               int32
}

type PostgresGuardrailEventStore struct {
	DB      db.Beginner
	Now     func() time.Time
	NewUUID func() (string, error)
}

func NewPostgresGuardrailEventStore(database db.Beginner) *PostgresGuardrailEventStore {
	return &PostgresGuardrailEventStore{
		DB:      database,
		Now:     func() time.Time { return time.Now().UTC() },
		NewUUID: newUUID,
	}
}

func (s *PostgresGuardrailEventStore) RecordCheck(ctx context.Context, input GuardrailCheckEventInput) (GuardrailEvent, error) {
	if s == nil || s.DB == nil {
		return GuardrailEvent{}, ErrGuardrailEventStoreUnavailable
	}
	if err := validateGuardrailCheckEventInput(input); err != nil {
		return GuardrailEvent{}, err
	}
	eventID, err := s.newUUID()
	if err != nil {
		return GuardrailEvent{}, err
	}
	auditEventID := strings.TrimSpace(input.AuditEventID)
	auditRequired := blockedGuardrailRequiresAudit(input.Response.GuardrailCode, input.Response.Result)
	if auditEventID != "" && !auditRequired {
		return GuardrailEvent{}, fmt.Errorf("%w: audit_event_id is only accepted for blocked protected guardrail events", ErrGuardrailEventInvalid)
	}
	if auditRequired && auditEventID == "" {
		auditEventID, err = s.newUUID()
		if err != nil {
			return GuardrailEvent{}, err
		}
	}
	if auditEventID != "" && !uuidPattern.MatchString(auditEventID) {
		return GuardrailEvent{}, fmt.Errorf("%w: audit_event_id must be a UUID", ErrGuardrailEventInvalid)
	}

	createdAt := input.CreatedAt
	if createdAt.IsZero() {
		createdAt = s.now()
	}
	actorID := strings.TrimSpace(input.ActorID)
	if actorID == "" {
		actorID = "service:source-truth-guardrail"
	}

	var event GuardrailEvent
	err = db.WithTenant(ctx, s.DB, db.TenantContext{
		TenantID:  input.Request.StoreID,
		RequestID: strings.TrimSpace(input.RequestID),
		ActorID:   actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if auditRequired {
			if err := appendGuardrailBlockedAudit(ctx, tx, input, auditEventID, actorID, createdAt); err != nil {
				return err
			}
		}
		inserted, err := db.New(tx).InsertSourceTruthGuardrailEvent(ctx, db.InsertSourceTruthGuardrailEventParams{
			EventID:       eventID,
			TenantID:      input.Request.StoreID,
			StoreID:       input.Request.StoreID,
			OutletID:      input.Request.OutletID,
			SourceSpec:    string(input.Request.SourceSpec),
			GuardrailCode: string(input.Response.GuardrailCode),
			Result:        string(input.Response.Result),
			SafeRef:       input.Response.SafeRef,
			AuditEventID:  sql.NullString{String: auditEventID, Valid: auditEventID != ""},
			CreatedAt:     createdAt,
		})
		if err != nil {
			return err
		}
		event = guardrailEventFromDB(inserted)
		return nil
	})
	if err != nil {
		return GuardrailEvent{}, err
	}
	return event, nil
}

func (s *PostgresGuardrailEventStore) ListTenantEvents(ctx context.Context, filter GuardrailEventListFilter) ([]GuardrailEvent, error) {
	if s == nil || s.DB == nil {
		return nil, ErrGuardrailEventStoreUnavailable
	}
	if err := validateGuardrailEventListFilter(filter, true); err != nil {
		return nil, err
	}
	filter = normalizeGuardrailEventListFilter(filter, s.now())
	var events []GuardrailEvent
	err := db.WithTenant(ctx, s.DB, db.TenantContext{
		TenantID:  filter.TenantID,
		RequestID: filter.RequestID,
		ActorID:   filter.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		rows, err := db.New(tx).ListSourceTruthGuardrailEvents(ctx, db.ListSourceTruthGuardrailEventsParams{
			StoreID:       filter.StoreID,
			OutletID:      filter.OutletID,
			SafeRef:       filter.SafeRef,
			CreatedSince:  filter.Since,
			CreatedBefore: filter.Before,
			LimitCount:    filter.Limit,
		})
		if err != nil {
			return err
		}
		events = guardrailEventsFromDB(rows)
		return nil
	})
	return events, err
}

func (s *PostgresGuardrailEventStore) ListSupportEvents(ctx context.Context, filter GuardrailEventListFilter) ([]GuardrailEvent, error) {
	if s == nil || s.DB == nil {
		return nil, ErrGuardrailEventStoreUnavailable
	}
	if err := validateGuardrailSupportEventListFilter(filter); err != nil {
		return nil, err
	}
	filter = normalizeGuardrailEventListFilter(filter, s.now())
	var events []GuardrailEvent
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_read",
		RequestID: filter.RequestID,
		ActorID:   filter.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL app.support_case_id = '"+escapeSQLLiteral(strings.TrimSpace(filter.SupportCaseID))+"'"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SET LOCAL app.support_case_store_id = '"+escapeSQLLiteral(strings.TrimSpace(filter.SupportCaseStoreID))+"'"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SET LOCAL app.support_case_outlet_id = '"+escapeSQLLiteral(strings.TrimSpace(filter.SupportCaseOutletID))+"'"); err != nil {
			return err
		}
		caseScoped, err := db.New(tx).HasActiveSourceTruthGuardrailSupportCaseScope(ctx, db.HasActiveSourceTruthGuardrailSupportCaseScopeParams{
			SupportCaseID: filter.SupportCaseID,
			StoreID:       filter.StoreID,
			OutletID:      filter.OutletID,
			NowAt:         s.now(),
		})
		if err != nil {
			return err
		}
		if !caseScoped {
			return fmt.Errorf("%w: support case scope is not active for requested store and outlet", ErrGuardrailEventInvalid)
		}
		rows, err := db.New(tx).ListSourceTruthGuardrailEvents(ctx, db.ListSourceTruthGuardrailEventsParams{
			StoreID:       filter.StoreID,
			OutletID:      filter.OutletID,
			SafeRef:       filter.SafeRef,
			CreatedSince:  filter.Since,
			CreatedBefore: filter.Before,
			LimitCount:    filter.Limit,
		})
		if err != nil {
			return err
		}
		events = guardrailEventsFromDB(rows)
		return nil
	})
	return events, err
}

func (s *PostgresGuardrailEventStore) LatestSupportAuthorityEvent(ctx context.Context, filter GuardrailEventListFilter) (GuardrailEvent, bool, error) {
	if s == nil || s.DB == nil {
		return GuardrailEvent{}, false, ErrGuardrailEventStoreUnavailable
	}
	if err := validateGuardrailSupportEventListFilter(filter); err != nil {
		return GuardrailEvent{}, false, err
	}
	filter = normalizeGuardrailEventListFilter(filter, s.now())
	var event GuardrailEvent
	found := false
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_read",
		RequestID: filter.RequestID,
		ActorID:   filter.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL app.support_case_id = '"+escapeSQLLiteral(strings.TrimSpace(filter.SupportCaseID))+"'"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SET LOCAL app.support_case_store_id = '"+escapeSQLLiteral(strings.TrimSpace(filter.SupportCaseStoreID))+"'"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SET LOCAL app.support_case_outlet_id = '"+escapeSQLLiteral(strings.TrimSpace(filter.SupportCaseOutletID))+"'"); err != nil {
			return err
		}
		caseScoped, err := db.New(tx).HasActiveSourceTruthGuardrailSupportCaseScope(ctx, db.HasActiveSourceTruthGuardrailSupportCaseScopeParams{
			SupportCaseID: filter.SupportCaseID,
			StoreID:       filter.StoreID,
			OutletID:      filter.OutletID,
			NowAt:         s.now(),
		})
		if err != nil {
			return err
		}
		if !caseScoped {
			return fmt.Errorf("%w: support case scope is not active for requested store and outlet", ErrGuardrailEventInvalid)
		}
		row, err := db.New(tx).LatestSourceTruthGuardrailAuthorityEvent(ctx, db.LatestSourceTruthGuardrailAuthorityEventParams{
			StoreID:       filter.StoreID,
			OutletID:      filter.OutletID,
			CreatedBefore: filter.Before,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		event = guardrailEventFromDB(row)
		found = true
		return nil
	})
	return event, found, err
}

func validateGuardrailCheckEventInput(input GuardrailCheckEventInput) error {
	if strings.TrimSpace(input.RequestID) == "" {
		return fmt.Errorf("%w: request_id is required", ErrGuardrailEventInvalid)
	}
	if !uuidPattern.MatchString(strings.TrimSpace(input.RequestID)) {
		return fmt.Errorf("%w: request_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if !uuidPattern.MatchString(strings.TrimSpace(input.Request.StoreID)) {
		return fmt.Errorf("%w: store_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if !uuidPattern.MatchString(strings.TrimSpace(input.Request.OutletID)) {
		return fmt.Errorf("%w: outlet_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if _, ok := sourceSpecs[input.Request.SourceSpec]; !ok {
		return fmt.Errorf("%w: source_spec is not registered", ErrGuardrailEventInvalid)
	}
	if _, ok := guardrailCodeSet[input.Response.GuardrailCode]; !ok {
		return fmt.Errorf("%w: guardrail_code is not registered", ErrGuardrailEventInvalid)
	}
	if _, ok := checkResultSet[input.Response.Result]; !ok {
		return fmt.Errorf("%w: result is not registered", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(input.Response.SafeRef) != strings.TrimSpace(input.Request.SafeRef) {
		return fmt.Errorf("%w: response safe_ref must match request safe_ref", ErrGuardrailEventInvalid)
	}
	if err := validateSafeRef(input.Response.SafeRef, safeRefPrefixes, "safe_ref"); err != nil {
		return err
	}
	return nil
}

func validateGuardrailSupportEventListFilter(filter GuardrailEventListFilter) error {
	if err := validateGuardrailEventListFilter(filter, false); err != nil {
		return err
	}
	if strings.TrimSpace(filter.SupportCaseID) == "" {
		return fmt.Errorf("%w: support_case_id is required", ErrGuardrailEventInvalid)
	}
	if !uuidPattern.MatchString(strings.TrimSpace(filter.SupportCaseID)) {
		return fmt.Errorf("%w: support_case_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.SupportCaseStoreID) == "" || !uuidPattern.MatchString(strings.TrimSpace(filter.SupportCaseStoreID)) {
		return fmt.Errorf("%w: support_case_store_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.SupportCaseOutletID) == "" || !uuidPattern.MatchString(strings.TrimSpace(filter.SupportCaseOutletID)) {
		return fmt.Errorf("%w: support_case_outlet_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if !uuidPattern.MatchString(strings.TrimSpace(filter.ActorID)) {
		return fmt.Errorf("%w: support actor_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.StoreID) != strings.TrimSpace(filter.SupportCaseStoreID) {
		return fmt.Errorf("%w: support case store scope must match requested store", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.OutletID) != strings.TrimSpace(filter.SupportCaseOutletID) {
		return fmt.Errorf("%w: support case outlet scope must match requested outlet", ErrGuardrailEventInvalid)
	}
	return nil
}

func validateGuardrailEventListFilter(filter GuardrailEventListFilter, requireTenant bool) error {
	if requireTenant {
		if !uuidPattern.MatchString(strings.TrimSpace(filter.TenantID)) {
			return fmt.Errorf("%w: tenant_id must be a UUID", ErrGuardrailEventInvalid)
		}
	}
	if !uuidPattern.MatchString(strings.TrimSpace(filter.StoreID)) {
		return fmt.Errorf("%w: store_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if !uuidPattern.MatchString(strings.TrimSpace(filter.OutletID)) {
		return fmt.Errorf("%w: outlet_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.RequestID) == "" || !uuidPattern.MatchString(strings.TrimSpace(filter.RequestID)) {
		return fmt.Errorf("%w: request_id must be a UUID", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.ActorID) == "" {
		return fmt.Errorf("%w: actor_id is required", ErrGuardrailEventInvalid)
	}
	if strings.TrimSpace(filter.SafeRef) != "" {
		if err := validateSafeRef(filter.SafeRef, safeRefPrefixes, "safe_ref"); err != nil {
			return err
		}
	}
	return nil
}

func normalizeGuardrailEventListFilter(filter GuardrailEventListFilter, now time.Time) GuardrailEventListFilter {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Before.IsZero() {
		filter.Before = now.UTC().Add(time.Second)
	}
	if filter.Since.IsZero() {
		filter.Since = filter.Before.Add(-24 * time.Hour)
	}
	filter.TenantID = strings.TrimSpace(filter.TenantID)
	filter.StoreID = strings.TrimSpace(filter.StoreID)
	filter.OutletID = strings.TrimSpace(filter.OutletID)
	filter.SafeRef = strings.TrimSpace(filter.SafeRef)
	filter.RequestID = strings.TrimSpace(filter.RequestID)
	filter.ActorID = strings.TrimSpace(filter.ActorID)
	filter.SupportCaseID = strings.TrimSpace(filter.SupportCaseID)
	filter.SupportCaseStoreID = strings.TrimSpace(filter.SupportCaseStoreID)
	filter.SupportCaseOutletID = strings.TrimSpace(filter.SupportCaseOutletID)
	return filter
}

func appendGuardrailBlockedAudit(ctx context.Context, tx db.Tx, input GuardrailCheckEventInput, auditEventID string, actorID string, createdAt time.Time) error {
	safeNew, err := json.Marshal(map[string]string{
		"source_spec":    string(input.Request.SourceSpec),
		"guardrail_code": string(input.Response.GuardrailCode),
		"result":         string(input.Response.Result),
		"safe_ref":       input.Response.SafeRef,
	})
	if err != nil {
		return err
	}
	return db.New(tx).AppendAPIAuditLog(ctx, db.AppendAPIAuditLogParams{
		ID:             auditEventID,
		TenantID:       input.Request.StoreID,
		RequestID:      strings.TrimSpace(input.RequestID),
		ActorType:      "service",
		ActorID:        actorID,
		Capability:     sql.NullString{String: "source_truth.guardrail.check", Valid: true},
		Action:         "source_truth.guardrail.blocked",
		TargetType:     sql.NullString{String: "source_truth_guardrail", Valid: true},
		TargetID:       sql.NullString{String: input.Response.SafeRef, Valid: true},
		Decision:       "deny",
		Reason:         sql.NullString{String: string(input.Response.GuardrailCode), Valid: true},
		SafeNew:        safeNew,
		RetentionClass: "security",
		CreatedAt:      createdAt,
	})
}

func blockedGuardrailRequiresAudit(code GuardrailCode, result CheckResultKind) bool {
	if result != CheckResultBlocked {
		return false
	}
	switch code {
	case GuardrailSourceFileNotCheckoutAuthority,
		GuardrailStagedRowNotCheckoutAuthority,
		GuardrailAINotPublishAuthority,
		GuardrailApprovalRequiredBeforeApply,
		GuardrailPublishedCatalogRequiredCheckout,
		GuardrailPendingImportInvisibleToCustomer,
		GuardrailDomainGuardCannotWeakenSecurity:
		return true
	default:
		return false
	}
}

func guardrailEventFromDB(row db.SourceTruthGuardrailEvent) GuardrailEvent {
	event := GuardrailEvent{
		EventID:       row.EventID,
		TenantID:      row.TenantID,
		StoreID:       row.StoreID,
		OutletID:      row.OutletID,
		SourceSpec:    SourceSpec(row.SourceSpec),
		GuardrailCode: GuardrailCode(row.GuardrailCode),
		Result:        CheckResultKind(row.Result),
		SafeRef:       row.SafeRef,
		CreatedAt:     row.CreatedAt,
	}
	if row.AuditEventID.Valid {
		event.AuditEventID = row.AuditEventID.String
	}
	return event
}

func guardrailEventsFromDB(rows []db.SourceTruthGuardrailEvent) []GuardrailEvent {
	events := make([]GuardrailEvent, 0, len(rows))
	for _, row := range rows {
		events = append(events, guardrailEventFromDB(row))
	}
	return events
}

func (s *PostgresGuardrailEventStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *PostgresGuardrailEventStore) newUUID() (string, error) {
	if s != nil && s.NewUUID != nil {
		return s.NewUUID()
	}
	return newUUID()
}

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

var guardrailCodeSet = map[GuardrailCode]struct{}{
	GuardrailSourceFileNotCheckoutAuthority:   {},
	GuardrailStagedRowNotCheckoutAuthority:    {},
	GuardrailAINotPublishAuthority:            {},
	GuardrailApprovalRequiredBeforeApply:      {},
	GuardrailPublishedCatalogRequiredCheckout: {},
	GuardrailPendingImportInvisibleToCustomer: {},
	GuardrailPhase2POSNotPhase1Blocker:        {},
	GuardrailDomainGuardCannotWeakenSecurity:  {},
}

var checkResultSet = map[CheckResultKind]struct{}{
	CheckResultPassed:  {},
	CheckResultBlocked: {},
	CheckResultWarned:  {},
}

func newUUID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := make([]byte, 32)
	hex.Encode(encoded, bytes[:])
	return string(encoded[0:8]) + "-" +
		string(encoded[8:12]) + "-" +
		string(encoded[12:16]) + "-" +
		string(encoded[16:20]) + "-" +
		string(encoded[20:32]), nil
}

func escapeSQLLiteral(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}
