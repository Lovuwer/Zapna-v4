package fulfilmentwindows

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

var (
	ErrNotFound               = errors.New("fulfilment window record not found")
	ErrVersionConflict        = errors.New("fulfilment window version conflict")
	ErrConfigurationNotFuture = errors.New("fulfilment window configuration must start in the future")
)

type TemplateState string

const (
	TemplateEnabled  TemplateState = "enabled"
	TemplateDisabled TemplateState = "disabled"
)

type storeContext struct {
	Scope     tenantscope.Scope
	RequestID string
	ActorID   string
}

type Template struct {
	TemplateID            string
	TenantID              string
	StoreID               string
	OutletID              string
	Version               int64
	Mode                  Mode
	LocalStartMinute      int
	DurationMinutes       int
	Capacity              int
	PreparationLeadMinute int
	EffectiveFrom         time.Time
	EffectiveTo           *time.Time
	State                 TemplateState
	AuditReference        string
	CreatedAt             time.Time
}

type Slot struct {
	TemplateID      string
	TemplateVersion int64
	BookedCount     int
	Snapshot        WindowSnapshot
}

type BookingSnapshot struct {
	BookingID     string
	OrderID       string
	State         BookingState
	Version       int64
	Snapshot      WindowSnapshot
	BookedAt      time.Time
	ReleasedAt    *time.Time
	ReleaseReason *ReleaseReason
}

type createTemplateVersionCommand struct {
	TemplateID            string
	Mode                  Mode
	LocalStartMinute      int
	Capacity              int
	PreparationLeadMinute int
	EffectiveFrom         time.Time
	EffectiveTo           *time.Time
	State                 TemplateState
	ExpectedVersion       int64
}

type postgresStore struct {
	database db.Beginner
}

func newPostgresStore(database db.Beginner) *postgresStore {
	return &postgresStore{database: database}
}

func (s *postgresStore) ListTemplates(
	ctx context.Context,
	request storeContext,
) ([]Template, error) {
	if err := validateStoreContext(request); err != nil {
		return nil, err
	}
	var templates []Template
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		templates, err = listTemplatesTx(ctx, tx, request.Scope)
		return err
	})
	return templates, err
}

func (s *postgresStore) CreateTemplateVersion(
	ctx context.Context,
	request storeContext,
	command createTemplateVersionCommand,
) (Template, error) {
	if err := validateStoreContext(request); err != nil {
		return Template{}, err
	}
	if err := validateCreateTemplateVersion(command); err != nil {
		return Template{}, err
	}
	var template Template
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		template, err = createTemplateVersionTx(ctx, tx, request, command)
		return err
	})
	return template, err
}

func (s *postgresStore) MaterializeHorizon(
	ctx context.Context,
	request storeContext,
) ([]Slot, error) {
	if err := validateStoreContext(request); err != nil {
		return nil, err
	}
	var slots []Slot
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		slots, err = materializeHorizonTx(ctx, tx, request.Scope)
		return err
	})
	return slots, err
}

func (s *postgresStore) ListSlots(
	ctx context.Context,
	request storeContext,
) ([]Slot, error) {
	if err := validateStoreContext(request); err != nil {
		return nil, err
	}
	var slots []Slot
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		slots, err = listSlotsTx(ctx, tx, request.Scope)
		return err
	})
	return slots, err
}

func (s *postgresStore) GetSlot(
	ctx context.Context,
	request storeContext,
	slotID string,
) (Slot, error) {
	if err := validateStoreContext(request); err != nil {
		return Slot{}, err
	}
	if !canonicalUUID(slotID) {
		return Slot{}, invalid("slot_id", "must be a canonical non-nil UUID")
	}
	var slot Slot
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		slot, err = getSlotTx(ctx, tx, request.Scope, slotID, false)
		return err
	})
	return slot, err
}

func (s *postgresStore) CloseSlot(
	ctx context.Context,
	request storeContext,
	slotID string,
	expectedVersion int64,
) (Slot, error) {
	if err := validateStoreContext(request); err != nil {
		return Slot{}, err
	}
	if !canonicalUUID(slotID) {
		return Slot{}, invalid("slot_id", "must be a canonical non-nil UUID")
	}
	if expectedVersion <= 0 {
		return Slot{}, invalid("expected_version", "must be positive")
	}
	var slot Slot
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		slot, err = closeSlotTx(ctx, tx, request, slotID, expectedVersion, false)
		return err
	})
	return slot, err
}

func (s *postgresStore) GetBookingSnapshot(
	ctx context.Context,
	request storeContext,
	orderID string,
) (BookingSnapshot, error) {
	if err := validateStoreContext(request); err != nil {
		return BookingSnapshot{}, err
	}
	if !canonicalUUID(orderID) {
		return BookingSnapshot{}, invalid("order_id", "must be a canonical non-nil UUID")
	}
	var booking BookingSnapshot
	err := db.WithTenant(ctx, s.database, request.tenantContext(), func(ctx context.Context, tx db.Tx) error {
		var err error
		booking, err = getBookingSnapshotTx(ctx, tx, request.Scope, orderID)
		return err
	})
	return booking, err
}

func listTemplatesTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
) ([]Template, error) {
	rows, err := tx.Query(ctx, `
		SELECT template_id, tenant_id, store_id, outlet_id, version, mode,
		       local_start_minute, duration_minutes, capacity, preparation_lead_minutes,
		       effective_from, effective_to, state, audit_reference, created_at
		  FROM fulfilment_window_template
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		 ORDER BY effective_from, local_start_minute, mode, version
	`, scope.TenantID, scope.StoreID, scope.OutletID)
	if err != nil {
		return nil, fmt.Errorf("list fulfilment window templates: %w", err)
	}
	defer rows.Close()

	templates := make([]Template, 0)
	for rows.Next() {
		template, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fulfilment window templates: %w", err)
	}
	return templates, nil
}

func createTemplateVersionTx(
	ctx context.Context,
	tx db.Tx,
	request storeContext,
	command createTemplateVersionCommand,
) (Template, error) {
	scope := request.Scope
	if err := lockOutletTx(ctx, tx, scope); err != nil {
		return Template{}, err
	}
	template, err := insertTemplateVersionTx(ctx, tx, request, command)
	if err != nil {
		return Template{}, err
	}
	if err := appendConfigurationEventTx(ctx, tx, request, template.TemplateID); err != nil {
		return Template{}, err
	}
	return template, nil
}

func insertTemplateVersionTx(
	ctx context.Context,
	tx db.Tx,
	request storeContext,
	command createTemplateVersionCommand,
) (Template, error) {
	scope := request.Scope
	var future bool
	if err := tx.QueryRow(ctx, `
		SELECT (
			($1::date + $2::integer * interval '1 minute')
			AT TIME ZONE 'Asia/Kolkata'
		) > statement_timestamp()
	`, command.EffectiveFrom.Format(time.DateOnly), command.LocalStartMinute).Scan(&future); err != nil {
		return Template{}, fmt.Errorf("check fulfilment window effective time: %w", err)
	}
	if !future {
		return Template{}, ErrConfigurationNotFuture
	}

	var currentVersion int64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(version),0)
		  FROM fulfilment_window_template
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		   AND mode=$4 AND effective_from=$5
	`, scope.TenantID, scope.StoreID, scope.OutletID,
		command.Mode, command.EffectiveFrom.Format(time.DateOnly)).Scan(&currentVersion); err != nil {
		return Template{}, fmt.Errorf("read fulfilment window template version: %w", err)
	}
	if currentVersion != command.ExpectedVersion {
		return Template{}, ErrVersionConflict
	}

	template, err := scanTemplate(tx.QueryRow(ctx, `
		INSERT INTO fulfilment_window_template (
			template_id, tenant_id, store_id, outlet_id, version, mode,
			local_start_minute, duration_minutes, capacity, preparation_lead_minutes,
			effective_from, effective_to, state, audit_reference
		) VALUES ($1,$2,$3,$4,$5,$6,$7,120,$8,$9,$10,$11,$12,$13)
		RETURNING template_id, tenant_id, store_id, outlet_id, version, mode,
		          local_start_minute, duration_minutes, capacity, preparation_lead_minutes,
		          effective_from, effective_to, state, audit_reference, created_at
	`, command.TemplateID, scope.TenantID, scope.StoreID, scope.OutletID,
		currentVersion+1, command.Mode, command.LocalStartMinute, command.Capacity,
		command.PreparationLeadMinute, command.EffectiveFrom.Format(time.DateOnly),
		command.EffectiveTo, command.State, request.RequestID))
	if err != nil {
		return Template{}, err
	}
	return template, nil
}

func appendConfigurationEventTx(
	ctx context.Context,
	tx db.Tx,
	request storeContext,
	templateID string,
) error {
	scope := request.Scope
	if _, err := tx.Exec(ctx, `
		INSERT INTO fulfilment_window_event (
			event_id, tenant_id, store_id, outlet_id, subject_type, subject_id,
			event_type, reason_code, actor_type, actor_id, correlation_id, metadata
		) VALUES ($1,$2,$3,$4,'template',$5,'configuration','template_version_created',
		          'operator',$6,$7,'{}'::jsonb)
	`, uuid.NewString(), scope.TenantID, scope.StoreID, scope.OutletID,
		templateID, request.ActorID, request.RequestID); err != nil {
		return fmt.Errorf("append fulfilment window configuration event: %w", err)
	}
	return nil
}

func materializeHorizonTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
) ([]Slot, error) {
	if err := lockOutletTx(ctx, tx, scope); err != nil {
		return nil, err
	}
	var databaseNow time.Time
	if err := tx.QueryRow(ctx, `SELECT statement_timestamp()`).Scan(&databaseNow); err != nil {
		return nil, fmt.Errorf("read database time for fulfilment windows: %w", err)
	}
	location, err := time.LoadLocation(outletTimezone)
	if err != nil {
		return nil, fmt.Errorf("load fulfilment window timezone: %w", err)
	}
	today := databaseNow.In(location)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)
	for offset := 0; offset <= 1; offset++ {
		serviceDate := today.AddDate(0, 0, offset)
		templates, err := applicableTemplatesTx(ctx, tx, scope, serviceDate)
		if err != nil {
			return nil, err
		}
		for _, template := range templates {
			snapshot, err := FreezeWindow(
				serviceDate,
				template.LocalStartMinute,
				template.Capacity,
				time.Duration(template.PreparationLeadMinute)*time.Minute,
				template.Mode,
			)
			if err != nil {
				return nil, err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO fulfilment_window_slot (
					slot_id, tenant_id, store_id, outlet_id, template_id, template_version,
					local_service_date, starts_at, ends_at, mode, capacity, booked_count,
					cutoff_at, picking_release_at, state, version
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,0,$12,$13,'open',1)
				ON CONFLICT (
					tenant_id, store_id, outlet_id, local_service_date, starts_at, mode
				) DO NOTHING
			`, uuid.NewString(), scope.TenantID, scope.StoreID, scope.OutletID,
				template.TemplateID, template.Version, snapshot.LocalServiceDate,
				snapshot.StartsAt, snapshot.EndsAt, snapshot.Mode, snapshot.Capacity,
				snapshot.CutoffAt, snapshot.PickingReleaseAt); err != nil {
				return nil, fmt.Errorf("materialize fulfilment window: %w", err)
			}
		}
	}
	return listHorizonSlotsTx(ctx, tx, scope, today)
}

func applicableTemplatesTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
	serviceDate time.Time,
) ([]Template, error) {
	rows, err := tx.Query(ctx, `
		SELECT template_id, tenant_id, store_id, outlet_id, version, mode,
		       local_start_minute, duration_minutes, capacity, preparation_lead_minutes,
		       effective_from, effective_to, state, audit_reference, created_at
		  FROM (
			SELECT DISTINCT ON (mode, local_start_minute)
			       template_id, tenant_id, store_id, outlet_id, version, mode,
			       local_start_minute, duration_minutes, capacity, preparation_lead_minutes,
			       effective_from, effective_to, state, audit_reference, created_at
			  FROM fulfilment_window_template
			 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
			   AND effective_from <= $4
			   AND (effective_to IS NULL OR effective_to >= $4)
			 ORDER BY mode, local_start_minute, effective_from DESC, version DESC
		  ) latest
		 WHERE state='enabled'
		 ORDER BY local_start_minute, mode
	`, scope.TenantID, scope.StoreID, scope.OutletID, serviceDate.Format(time.DateOnly))
	if err != nil {
		return nil, fmt.Errorf("list applicable fulfilment window templates: %w", err)
	}
	defer rows.Close()
	templates := make([]Template, 0)
	for rows.Next() {
		template, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applicable fulfilment window templates: %w", err)
	}
	return templates, nil
}

func listSlotsTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
) ([]Slot, error) {
	rows, err := tx.Query(ctx, slotSelectSQL+`
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		 ORDER BY local_service_date, starts_at, mode
	`, scope.TenantID, scope.StoreID, scope.OutletID)
	if err != nil {
		return nil, fmt.Errorf("list fulfilment window slots: %w", err)
	}
	defer rows.Close()
	slots := make([]Slot, 0)
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fulfilment window slots: %w", err)
	}
	return slots, nil
}

func listHorizonSlotsTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
	today time.Time,
) ([]Slot, error) {
	rows, err := tx.Query(ctx, slotSelectSQL+`
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		   AND local_service_date BETWEEN $4 AND $5
		 ORDER BY local_service_date, starts_at, mode
	`, scope.TenantID, scope.StoreID, scope.OutletID,
		today.Format(time.DateOnly), today.AddDate(0, 0, 1).Format(time.DateOnly))
	if err != nil {
		return nil, fmt.Errorf("list fulfilment window horizon slots: %w", err)
	}
	defer rows.Close()
	slots := make([]Slot, 0)
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fulfilment window horizon slots: %w", err)
	}
	return slots, nil
}

func getSlotTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
	slotID string,
	forUpdate bool,
) (Slot, error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE"
	}
	slot, err := scanSlot(tx.QueryRow(ctx, slotSelectSQL+`
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND slot_id=$4
	`+lock, scope.TenantID, scope.StoreID, scope.OutletID, slotID))
	if err != nil {
		return Slot{}, mapNotFound("get fulfilment window slot", err)
	}
	return slot, nil
}

func closeSlotTx(
	ctx context.Context,
	tx db.Tx,
	request storeContext,
	slotID string,
	expectedVersion int64,
	rejectAlreadyClosed bool,
) (Slot, error) {
	slot, err := getSlotTx(ctx, tx, request.Scope, slotID, true)
	if err != nil {
		return Slot{}, err
	}
	if slot.Snapshot.State == SlotClosed {
		if rejectAlreadyClosed {
			return Slot{}, errors.New(ProblemClosed)
		}
		return slot, nil
	}
	if slot.Snapshot.SlotVersion != expectedVersion {
		return Slot{}, ErrVersionConflict
	}
	if slot.Snapshot.State != SlotOpen {
		return Slot{}, ErrVersionConflict
	}
	scope := request.Scope
	updated, err := scanSlot(tx.QueryRow(ctx, `
		UPDATE fulfilment_window_slot
		   SET state='closed',
		       cutoff_at=LEAST(cutoff_at,statement_timestamp()),
		       version=version+1
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		   AND slot_id=$4 AND version=$5 AND state='open'
		RETURNING slot_id, template_id, template_version, local_service_date,
		          starts_at, ends_at, mode, capacity, booked_count, cutoff_at,
		          picking_release_at, state, version
	`, scope.TenantID, scope.StoreID, scope.OutletID, slotID, expectedVersion))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Slot{}, ErrVersionConflict
		}
		return Slot{}, fmt.Errorf("close fulfilment window slot: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO fulfilment_window_event (
			event_id, tenant_id, store_id, outlet_id, subject_type, subject_id,
			event_type, reason_code, actor_type, actor_id, correlation_id, metadata
		) VALUES ($1,$2,$3,$4,'slot',$5,'closure','operator_closed',
		          'operator',$6,$7,'{}'::jsonb)
	`, uuid.NewString(), scope.TenantID, scope.StoreID, scope.OutletID,
		slotID, request.ActorID, request.RequestID); err != nil {
		return Slot{}, fmt.Errorf("append fulfilment window closure event: %w", err)
	}
	return updated, nil
}

func lockOutletTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
) error {
	var outletExists int
	if err := tx.QueryRow(ctx, `
		SELECT 1
		  FROM outlet
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
		 FOR UPDATE
	`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&outletExists); err != nil {
		return mapNotFound("lock fulfilment window outlet", err)
	}
	return nil
}

func getBookingSnapshotTx(
	ctx context.Context,
	tx db.Tx,
	scope tenantscope.Scope,
	orderID string,
) (BookingSnapshot, error) {
	var (
		booking       BookingSnapshot
		snapshotBytes []byte
		reason        *string
	)
	err := tx.QueryRow(ctx, `
		SELECT booking_id, order_id, state, version, snapshot, booked_at,
		       released_at, release_reason
		  FROM fulfilment_window_booking
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND order_id=$4
	`, scope.TenantID, scope.StoreID, scope.OutletID, orderID).Scan(
		&booking.BookingID,
		&booking.OrderID,
		&booking.State,
		&booking.Version,
		&snapshotBytes,
		&booking.BookedAt,
		&booking.ReleasedAt,
		&reason,
	)
	if err != nil {
		return BookingSnapshot{}, mapNotFound("get fulfilment window booking snapshot", err)
	}
	if err := json.Unmarshal(snapshotBytes, &booking.Snapshot); err != nil {
		return BookingSnapshot{}, fmt.Errorf("decode fulfilment window booking snapshot: %w", err)
	}
	if reason != nil {
		releaseReason := ReleaseReason(*reason)
		booking.ReleaseReason = &releaseReason
	}
	return booking, nil
}

const slotSelectSQL = `
	SELECT slot_id, template_id, template_version, local_service_date,
	       starts_at, ends_at, mode, capacity, booked_count, cutoff_at,
	       picking_release_at, state, version
	  FROM fulfilment_window_slot`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTemplate(row rowScanner) (Template, error) {
	var template Template
	err := row.Scan(
		&template.TemplateID,
		&template.TenantID,
		&template.StoreID,
		&template.OutletID,
		&template.Version,
		&template.Mode,
		&template.LocalStartMinute,
		&template.DurationMinutes,
		&template.Capacity,
		&template.PreparationLeadMinute,
		&template.EffectiveFrom,
		&template.EffectiveTo,
		&template.State,
		&template.AuditReference,
		&template.CreatedAt,
	)
	if err != nil {
		return Template{}, fmt.Errorf("scan fulfilment window template: %w", err)
	}
	return template, nil
}

func scanSlot(row rowScanner) (Slot, error) {
	var slot Slot
	var serviceDate time.Time
	err := row.Scan(
		&slot.Snapshot.SlotID,
		&slot.TemplateID,
		&slot.TemplateVersion,
		&serviceDate,
		&slot.Snapshot.StartsAt,
		&slot.Snapshot.EndsAt,
		&slot.Snapshot.Mode,
		&slot.Snapshot.Capacity,
		&slot.BookedCount,
		&slot.Snapshot.CutoffAt,
		&slot.Snapshot.PickingReleaseAt,
		&slot.Snapshot.State,
		&slot.Snapshot.SlotVersion,
	)
	if err != nil {
		return Slot{}, fmt.Errorf("scan fulfilment window slot: %w", err)
	}
	slot.Snapshot.LocalServiceDate = serviceDate.Format(time.DateOnly)
	slot.Snapshot.DisplayLabel = displayLabel(slot.Snapshot.StartsAt, slot.Snapshot.EndsAt)
	return slot, nil
}

func displayLabel(startsAt, endsAt time.Time) string {
	location, err := time.LoadLocation(outletTimezone)
	if err != nil {
		return ""
	}
	return startsAt.In(location).Format("3:04 PM") + "-" + endsAt.In(location).Format("3:04 PM")
}

func validateStoreContext(request storeContext) error {
	if !request.Scope.CanonicalUUIDs() {
		return invalid("scope", "tenant, store, and outlet must be canonical non-nil UUIDs")
	}
	if !canonicalUUID(request.RequestID) {
		return invalid("request_id", "must be a canonical non-nil UUID")
	}
	if strings.TrimSpace(request.ActorID) == "" {
		return invalid("actor_id", "must be set")
	}
	return nil
}

func validateCreateTemplateVersion(command createTemplateVersionCommand) error {
	if !canonicalUUID(command.TemplateID) {
		return invalid("template_id", "must be a canonical non-nil UUID")
	}
	if !validMode(command.Mode) {
		return invalid("mode", "must be delivery or pickup")
	}
	if command.LocalStartMinute < 0 || command.LocalStartMinute > 1320 {
		return invalid("local_start_minute", "must be between 0 and 1320")
	}
	if command.Capacity < 0 {
		return invalid("capacity", "must be nonnegative")
	}
	if command.PreparationLeadMinute < 0 {
		return invalid("preparation_lead_minutes", "must be nonnegative")
	}
	if command.EffectiveFrom.IsZero() {
		return invalid("effective_from", "must be set")
	}
	if command.EffectiveTo != nil && command.EffectiveTo.Before(command.EffectiveFrom) {
		return invalid("effective_to", "must be on or after effective_from")
	}
	if command.State != TemplateEnabled && command.State != TemplateDisabled {
		return invalid("state", "must be enabled or disabled")
	}
	if command.ExpectedVersion < 0 {
		return invalid("expected_version", "must be nonnegative")
	}
	return nil
}

func (request storeContext) tenantContext() db.TenantContext {
	return db.TenantContext{
		TenantID:  request.Scope.TenantID,
		RequestID: request.RequestID,
		ActorID:   request.ActorID,
	}
}

func canonicalUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}

func mapNotFound(operation string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", operation, err)
}
