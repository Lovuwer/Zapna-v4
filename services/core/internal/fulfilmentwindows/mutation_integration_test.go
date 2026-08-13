//go:build integration

package fulfilmentwindows

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

const (
	configureOperationID = "createOperatorFulfilmentWindowTemplate"
	configurePath        = "/v1/operator/fulfilment-window-templates"
	configureScope       = "operator.fulfilment_window_templates.create"
	closeScope           = "operator.fulfilment_windows.close"

	configureCapability = "fulfilment_windows.owner.configure"
	closeCapability     = "fulfilment_windows.operator.close"
)

func TestMutationConfigureUsesOneStoredResponseTransaction(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	fixture.service = NewService(
		fixture.clock,
		fixture.runtimePool,
		nil,
		idempotency.NewPostgresStore(fixture.runtimePool),
		audit.NewPostgresWriter(fixture.runtimePool),
		nil,
	)

	effectiveFrom := fixture.tomorrow()
	omittedLead := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-delivery-001",
		effectiveFrom,
	)

	first, err := fixture.service.ConfigureTemplate(fixture.ctx, omittedLead)
	if err != nil {
		t.Fatalf("first configure: %v", err)
	}
	if first.StatusCode != http.StatusCreated || first.Replayed || first.ProblemCode != "" {
		t.Fatalf("first configure result = %#v, want new 201 response", first)
	}
	if first.Template.Version != 1 || first.Template.PreparationLeadMinute != 60 {
		t.Fatalf("first template = %#v, want version 1 and omitted lead default 60", first.Template)
	}
	if bytes.Contains(first.Body, []byte(omittedLead.IdempotencyKey)) {
		t.Fatal("first response disclosed the raw idempotency key")
	}
	beforeReplay := fixture.readCounts()
	if beforeReplay.templates != 1 || beforeReplay.configurationEvents != 1 ||
		beforeReplay.configurationAudits != 1 || beforeReplay.idempotencyRows != 1 ||
		beforeReplay.slots != 1 {
		t.Fatalf("first configure durable counts = %#v, want one atomic mutation", beforeReplay)
	}

	replayCommand := omittedLead
	replayCommand.Request.RequestID = uuid.NewString()
	replayed, err := fixture.service.ConfigureTemplate(fixture.ctx, replayCommand)
	if err != nil {
		t.Fatalf("exact configure replay: %v", err)
	}
	if !replayed.Replayed || replayed.StatusCode != first.StatusCode || !bytes.Equal(replayed.Body, first.Body) {
		t.Fatalf("configure replay = %#v, want byte-identical stored response", replayed)
	}
	afterReplay := fixture.readCounts()
	if afterReplay.templates != beforeReplay.templates ||
		afterReplay.configurationEvents != beforeReplay.configurationEvents ||
		afterReplay.configurationAudits != beforeReplay.configurationAudits ||
		afterReplay.idempotencyRows != beforeReplay.idempotencyRows ||
		afterReplay.replayAudits != beforeReplay.replayAudits+1 {
		t.Fatalf("configure replay counts before=%#v after=%#v", beforeReplay, afterReplay)
	}

	conflict := omittedLead
	conflict.Request.RequestID = uuid.NewString()
	conflict.Capacity = 3
	conflict.RequestBody = configureRequestBody(
		conflict.Mode,
		conflict.LocalStartMinute,
		conflict.Capacity,
		conflict.PreparationLeadMinutes,
		conflict.EffectiveFrom,
		conflict.State,
		conflict.ExpectedVersion,
	)
	reused, err := fixture.service.ConfigureTemplate(fixture.ctx, conflict)
	if err != nil {
		t.Fatalf("configure key reuse transport error: %v", err)
	}
	if reused.StatusCode != http.StatusConflict || reused.ProblemCode != "idempotency.key_reuse" {
		t.Fatalf("configure key reuse = %#v, want 409 idempotency.key_reuse", reused)
	}
	afterReuse := fixture.readCounts()
	if afterReuse.templates != beforeReplay.templates ||
		afterReuse.configurationEvents != beforeReplay.configurationEvents ||
		afterReuse.configurationAudits != beforeReplay.configurationAudits ||
		afterReuse.keyReuseAudits != beforeReplay.keyReuseAudits+1 {
		t.Fatalf("configure key reuse counts before=%#v after=%#v", beforeReplay, afterReuse)
	}

	inProgress := fixture.configureCommand(
		ModePickup,
		720,
		1,
		intPointer(0),
		TemplateEnabled,
		0,
		"configure-pickup-progress-001",
		effectiveFrom,
	)
	fixture.seedInProgress(inProgress)
	progressResult, err := fixture.service.ConfigureTemplate(fixture.ctx, inProgress)
	if err != nil {
		t.Fatalf("committed in-progress configure transport error: %v", err)
	}
	if progressResult.StatusCode != http.StatusConflict ||
		progressResult.ProblemCode != "idempotency.in_progress" ||
		progressResult.RetryAfterSeconds != 1 {
		t.Fatalf("committed in-progress result = %#v, want retryable 409", progressResult)
	}
	afterProgress := fixture.readCounts()
	if afterProgress.templates != beforeReplay.templates ||
		afterProgress.configurationEvents != beforeReplay.configurationEvents ||
		afterProgress.inProgressAudits != beforeReplay.inProgressAudits+1 {
		t.Fatalf("in-progress configure counts before=%#v after=%#v", beforeReplay, afterProgress)
	}

	// A client timing out after the first commit takes the exact replay branch.
	timeoutRetry := omittedLead
	timeoutRetry.Request.RequestID = uuid.NewString()
	timeoutResult, err := fixture.service.ConfigureTemplate(fixture.ctx, timeoutRetry)
	if err != nil {
		t.Fatalf("timeout-style configure retry: %v", err)
	}
	if !timeoutResult.Replayed || !bytes.Equal(timeoutResult.Body, first.Body) {
		t.Fatalf("timeout-style result = %#v, want exact replay", timeoutResult)
	}
	afterTimeout := fixture.readCounts()
	if afterTimeout.templates != beforeReplay.templates ||
		afterTimeout.configurationEvents != beforeReplay.configurationEvents ||
		afterTimeout.configurationAudits != beforeReplay.configurationAudits ||
		afterTimeout.replayAudits != afterProgress.replayAudits+1 {
		t.Fatalf("timeout-style retry duplicated domain work: before=%#v after=%#v", beforeReplay, afterTimeout)
	}
}

func TestHTTPMutationsReplayStoredResponsesAfterOperatorGuardDisabled(t *testing.T) {
	t.Run("configure template", func(t *testing.T) {
		fixture := newMutationIntegrationFixture(t, nil)
		command := fixture.configureCommand(
			ModeDelivery,
			600,
			2,
			nil,
			TemplateEnabled,
			0,
			"configure-guard-replay-001",
			fixture.tomorrow(),
		)
		guardEnabled := true
		authorize := func(_ *http.Request, _ string) (AuthorizedRequest, error) {
			request := command.Request
			request.RequestID = uuid.NewString()
			request.Guards.OperatorConfigEnabled = guardEnabled
			return request, nil
		}
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(fixture.service, authorize, problem.write)
		invoke := func() *httptest.ResponseRecorder {
			request := httptest.NewRequest(
				http.MethodPost,
				configureTemplatePath,
				bytes.NewReader(command.RequestBody),
			)
			request.Header.Set("Idempotency-Key", command.IdempotencyKey)
			recorder := httptest.NewRecorder()
			handlers.CreateOperatorFulfilmentWindowTemplate(recorder, request)
			return recorder
		}

		first := invoke()
		if first.Code != http.StatusCreated || problem.code != "" {
			t.Fatalf("first configure status=%d problem=%q body=%s", first.Code, problem.code, first.Body.String())
		}
		baseline := fixture.readCounts()

		guardEnabled = false
		replayed := invoke()
		if replayed.Code != first.Code || !bytes.Equal(replayed.Body.Bytes(), first.Body.Bytes()) {
			t.Fatalf("guard-off configure replay status=%d body=%s, want status=%d body=%s", replayed.Code, replayed.Body.String(), first.Code, first.Body.String())
		}
		if replayed.Header().Get("Idempotency-Replayed") != "true" {
			t.Fatalf("guard-off configure replay headers = %#v, want replay marker", replayed.Header())
		}
		after := fixture.readCounts()
		if after.templates != baseline.templates ||
			after.configurationEvents != baseline.configurationEvents ||
			after.configurationAudits != baseline.configurationAudits ||
			after.replayAudits != baseline.replayAudits+1 {
			t.Fatalf("guard-off configure replay duplicated durable work: before=%#v after=%#v", baseline, after)
		}
	})

	t.Run("close window", func(t *testing.T) {
		fixture := newMutationIntegrationFixture(t, nil)
		configure := fixture.configureCommand(
			ModeDelivery,
			600,
			2,
			nil,
			TemplateEnabled,
			0,
			"configure-for-close-guard-replay-001",
			fixture.tomorrow(),
		)
		if _, err := fixture.service.ConfigureTemplate(fixture.ctx, configure); err != nil {
			t.Fatalf("configure window for close replay: %v", err)
		}
		command := fixture.closeCommand(slotByMode(t, fixture.materialize(), ModeDelivery), "close-guard-replay-001")
		guardEnabled := true
		authorize := func(_ *http.Request, _ string) (AuthorizedRequest, error) {
			request := command.Request
			request.RequestID = uuid.NewString()
			request.Guards.OperatorConfigEnabled = guardEnabled
			return request, nil
		}
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(fixture.service, authorize, problem.write)
		invoke := func() *httptest.ResponseRecorder {
			request := withURLParam(
				httptest.NewRequest(
					http.MethodPost,
					"/v1/operator/fulfilment-windows/"+command.SlotID+"/close",
					bytes.NewReader(command.RequestBody),
				),
				"slot_id",
				command.SlotID,
			)
			request.Header.Set("Idempotency-Key", command.IdempotencyKey)
			recorder := httptest.NewRecorder()
			handlers.CloseOperatorFulfilmentWindow(recorder, request)
			return recorder
		}

		first := invoke()
		if first.Code != http.StatusOK || problem.code != "" {
			t.Fatalf("first close status=%d problem=%q body=%s", first.Code, problem.code, first.Body.String())
		}
		baseline := fixture.readCounts()

		guardEnabled = false
		replayed := invoke()
		if replayed.Code != first.Code || !bytes.Equal(replayed.Body.Bytes(), first.Body.Bytes()) {
			t.Fatalf("guard-off close replay status=%d body=%s, want status=%d body=%s", replayed.Code, replayed.Body.String(), first.Code, first.Body.String())
		}
		if replayed.Header().Get("Idempotency-Replayed") != "true" {
			t.Fatalf("guard-off close replay headers = %#v, want replay marker", replayed.Header())
		}
		after := fixture.readCounts()
		if after.closureEvents != baseline.closureEvents ||
			after.closureAudits != baseline.closureAudits ||
			after.replayAudits != baseline.replayAudits+1 {
			t.Fatalf("guard-off close replay duplicated durable work: before=%#v after=%#v", baseline, after)
		}
	})
}

func TestMutationAuthorizationAndConfigurationGuardFailBeforeIdempotency(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	configure := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-authz-001",
		fixture.tomorrow(),
	)

	missingConfigureCapability := configure
	missingConfigureCapability.Request.Capabilities = map[string]bool{}
	if _, err := fixture.service.ConfigureTemplate(
		fixture.ctx,
		missingConfigureCapability,
	); !errors.Is(err, ErrCapabilityDenied) {
		t.Fatalf("configure capability denial = %v, want ErrCapabilityDenied", err)
	}
	if counts := fixture.readCounts(); counts != (mutationDurableCounts{}) {
		t.Fatalf("configure capability denial wrote durable state: %#v", counts)
	}

	disabledConfiguration := configure
	disabledConfiguration.Request.RequestID = uuid.NewString()
	disabledConfiguration.Request.Guards.OperatorConfigEnabled = false
	if _, err := fixture.service.ConfigureTemplate(
		fixture.ctx,
		disabledConfiguration,
	); !errors.Is(err, ErrGuardDisabled) {
		t.Fatalf("configure guard denial = %v, want ErrGuardDisabled", err)
	}
	if counts := fixture.readCounts(); counts != (mutationDurableCounts{}) {
		t.Fatalf("configure guard denial wrote durable state: %#v", counts)
	}

	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, configure); err != nil {
		t.Fatalf("create window for close authorization tests: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	baseline := fixture.readCounts()
	closeCommand := fixture.closeCommand(slot, "close-authz-001")

	missingCloseCapability := closeCommand
	missingCloseCapability.Request.Capabilities = map[string]bool{}
	if _, err := fixture.service.CloseWindow(
		fixture.ctx,
		missingCloseCapability,
	); !errors.Is(err, ErrCapabilityDenied) {
		t.Fatalf("close capability denial = %v, want ErrCapabilityDenied", err)
	}
	if counts := fixture.readCounts(); counts != baseline {
		t.Fatalf("close capability denial wrote durable state: before=%#v after=%#v", baseline, counts)
	}

	disabledClose := closeCommand
	disabledClose.Request.RequestID = uuid.NewString()
	disabledClose.Request.Guards.OperatorConfigEnabled = false
	if _, err := fixture.service.CloseWindow(
		fixture.ctx,
		disabledClose,
	); !errors.Is(err, ErrGuardDisabled) {
		t.Fatalf("close guard denial = %v, want ErrGuardDisabled", err)
	}
	if counts := fixture.readCounts(); counts != baseline {
		t.Fatalf("close guard denial wrote durable state: before=%#v after=%#v", baseline, counts)
	}
}

func TestMutationConfigureUpdatesFutureSlotsWithoutCrossingBookingFloor(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	effectiveFrom := fixture.tomorrow()

	delivery := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-floor-delivery-001",
		effectiveFrom,
	)
	deliveryResult, err := fixture.service.ConfigureTemplate(fixture.ctx, delivery)
	if err != nil {
		t.Fatalf("create delivery template: %v", err)
	}
	pickup := fixture.configureCommand(
		ModePickup,
		720,
		3,
		intPointer(0),
		TemplateEnabled,
		0,
		"configure-floor-pickup-001",
		effectiveFrom,
	)
	pickupResult, err := fixture.service.ConfigureTemplate(fixture.ctx, pickup)
	if err != nil {
		t.Fatalf("create pickup template: %v", err)
	}
	if deliveryResult.Template.PreparationLeadMinute != 60 ||
		pickupResult.Template.PreparationLeadMinute != 0 {
		t.Fatalf(
			"resolved lead minutes delivery=%d pickup=%d, want 60/0",
			deliveryResult.Template.PreparationLeadMinute,
			pickupResult.Template.PreparationLeadMinute,
		)
	}

	slots := fixture.materialize()
	deliverySlot := slotByMode(t, slots, ModeDelivery)
	pickupSlot := slotByMode(t, slots, ModePickup)
	if !deliverySlot.Snapshot.CutoffAt.Equal(deliverySlot.Snapshot.StartsAt.Add(-time.Hour)) {
		t.Fatalf("omitted lead cutoff = %s, want starts_at - 60m", deliverySlot.Snapshot.CutoffAt)
	}
	if !pickupSlot.Snapshot.CutoffAt.Equal(pickupSlot.Snapshot.StartsAt) {
		t.Fatalf("explicit zero lead cutoff = %s, want starts_at", pickupSlot.Snapshot.CutoffAt)
	}

	bookingID := uuid.NewString()
	orderID := uuid.NewString()
	seedBooking(t, fixture.ctx, fixture.migratorDB, fixture.scope, bookingID, orderID, deliverySlot)

	belowFloor := fixture.configureCommand(
		ModeDelivery,
		600,
		0,
		nil,
		TemplateEnabled,
		1,
		"configure-floor-denied-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, belowFloor); !errors.Is(err, ErrConfirmedOrdersPresent) {
		t.Fatalf("below-floor configure error = %v, want ErrConfirmedOrdersPresent", err)
	}
	afterDenied, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		deliverySlot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read delivery slot after below-floor denial: %v", err)
	}
	if afterDenied.Snapshot.Capacity != 2 || afterDenied.BookedCount != 1 ||
		afterDenied.Snapshot.SlotVersion != 1 {
		t.Fatalf("slot after below-floor denial = %#v, want unchanged booked slot", afterDenied)
	}

	atFloor := fixture.configureCommand(
		ModeDelivery,
		600,
		1,
		nil,
		TemplateEnabled,
		1,
		"configure-floor-accepted-001",
		effectiveFrom,
	)
	floorResult, err := fixture.service.ConfigureTemplate(fixture.ctx, atFloor)
	if err != nil {
		t.Fatalf("configure capacity at booking floor: %v", err)
	}
	if floorResult.Template.Version != 2 {
		t.Fatalf("floor template version = %d, want 2", floorResult.Template.Version)
	}
	afterFloor, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		deliverySlot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read delivery slot after floor update: %v", err)
	}
	if afterFloor.Snapshot.Capacity != 1 || afterFloor.BookedCount != 1 ||
		afterFloor.Snapshot.SlotVersion != 2 {
		t.Fatalf("slot after floor update = %#v, want capacity/booked 1 and version 2", afterFloor)
	}
	if !afterFloor.Snapshot.StartsAt.Equal(deliverySlot.Snapshot.StartsAt) ||
		!afterFloor.Snapshot.EndsAt.Equal(deliverySlot.Snapshot.EndsAt) {
		t.Fatal("capacity-only update retimed a booked slot")
	}

	pickupDisabled := fixture.configureCommand(
		ModePickup,
		720,
		3,
		intPointer(0),
		TemplateDisabled,
		1,
		"configure-pickup-disabled-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, pickupDisabled); err != nil {
		t.Fatalf("disable pickup independently: %v", err)
	}
	deliveryAfterPickupChange, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		deliverySlot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read delivery after pickup toggle: %v", err)
	}
	if deliveryAfterPickupChange.Snapshot.Capacity != 1 ||
		deliveryAfterPickupChange.Snapshot.State != SlotOpen ||
		deliveryAfterPickupChange.Snapshot.SlotVersion != 2 {
		t.Fatalf("pickup toggle changed delivery slot: %#v", deliveryAfterPickupChange)
	}

	booking, err := newPostgresStore(fixture.runtimePool).GetBookingSnapshot(
		fixture.ctx,
		fixture.storeRequest(),
		orderID,
	)
	if err != nil {
		t.Fatalf("read booking after capacity/toggle changes: %v", err)
	}
	if booking.BookingID != bookingID ||
		booking.Snapshot.Capacity != deliverySlot.Snapshot.Capacity ||
		!booking.Snapshot.StartsAt.Equal(deliverySlot.Snapshot.StartsAt) {
		t.Fatalf("booking snapshot changed with later configuration: %#v", booking)
	}
}

func TestMutationConfigureAllowsLaterTodayWhenTwoHourWindowRemains(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	localNow := time.Now().In(mustKolkata(t))
	startMinute := localNow.Hour()*60 + localNow.Minute() + 20
	if startMinute > 22*60 {
		t.Skip("no complete later-today two-hour window remains in Asia/Kolkata")
	}

	effectiveFrom := time.Date(
		localNow.Year(),
		localNow.Month(),
		localNow.Day(),
		0,
		0,
		0,
		0,
		mustKolkata(t),
	)
	first := fixture.configureCommand(
		ModeDelivery,
		startMinute,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-later-today-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, first); err != nil {
		t.Fatalf("create later-today template: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)

	increase := fixture.configureCommand(
		ModeDelivery,
		startMinute,
		4,
		nil,
		TemplateEnabled,
		1,
		"configure-later-today-002",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, increase); err != nil {
		t.Fatalf("increase later-today capacity: %v", err)
	}
	updated, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read later-today slot: %v", err)
	}
	if updated.Snapshot.LocalServiceDate != effectiveFrom.Format(time.DateOnly) ||
		updated.Snapshot.Capacity != 4 ||
		updated.Snapshot.SlotVersion != 2 {
		t.Fatalf("later-today updated slot = %#v, want same-day capacity 4 version 2", updated)
	}
}

func TestMutationAuditFailureRollsBackConfigurationAndClose(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	fixture.service = NewService(
		fixture.clock,
		fixture.runtimePool,
		nil,
		idempotency.NewPostgresStore(fixture.runtimePool),
		rejectingMutationAuditWriter{},
		nil,
	)

	configure := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-audit-rollback-001",
		fixture.tomorrow(),
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, configure); !errors.Is(err, audit.ErrAuditWriteFailed) {
		t.Fatalf("configure audit failure = %v, want audit.ErrAuditWriteFailed", err)
	}
	if counts := fixture.readCounts(); counts != (mutationDurableCounts{}) {
		t.Fatalf("configure audit failure left durable rows: %#v", counts)
	}

	fixture.service = NewService(
		fixture.clock,
		fixture.runtimePool,
		nil,
		idempotency.NewPostgresStore(fixture.runtimePool),
		audit.NewPostgresWriter(fixture.runtimePool),
		nil,
	)
	create := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-before-close-rollback-001",
		fixture.tomorrow(),
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
		t.Fatalf("create slot for close rollback: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	beforeClose := fixture.readCounts()

	fixture.service = NewService(
		fixture.clock,
		fixture.runtimePool,
		nil,
		idempotency.NewPostgresStore(fixture.runtimePool),
		rejectingMutationAuditWriter{},
		nil,
	)
	closeCommand := fixture.closeCommand(slot, "close-audit-rollback-001")
	if _, err := fixture.service.CloseWindow(fixture.ctx, closeCommand); !errors.Is(err, audit.ErrAuditWriteFailed) {
		t.Fatalf("close audit failure = %v, want audit.ErrAuditWriteFailed", err)
	}
	afterClose := fixture.readCounts()
	if afterClose != beforeClose {
		t.Fatalf("close audit rollback counts before=%#v after=%#v", beforeClose, afterClose)
	}
	reloaded, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read slot after close audit rollback: %v", err)
	}
	if reloaded.Snapshot.State != SlotOpen || reloaded.Snapshot.SlotVersion != 1 {
		t.Fatalf("slot after close audit rollback = %#v, want open version 1", reloaded)
	}
}

func TestMutationClosePreservesConfirmedBookingAndConcurrentReplay(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	create := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-before-close-001",
		fixture.tomorrow(),
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
		t.Fatalf("create template before close: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	bookingID := uuid.NewString()
	orderID := uuid.NewString()
	seedBooking(t, fixture.ctx, fixture.migratorDB, fixture.scope, bookingID, orderID, slot)

	command := fixture.closeCommand(slot, "close-concurrent-001")
	type closeResult struct {
		result MutationResponse
		err    error
	}
	results := make(chan closeResult, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			request := command
			request.Request.RequestID = uuid.NewString()
			result, err := fixture.service.CloseWindow(fixture.ctx, request)
			results <- closeResult{result: result, err: err}
		}()
	}
	wait.Wait()
	close(results)

	var firstBody []byte
	var replayed int
	for outcome := range results {
		if outcome.err != nil {
			t.Fatalf("concurrent close: %v", outcome.err)
		}
		if outcome.result.StatusCode != http.StatusOK || outcome.result.ProblemCode != "" {
			t.Fatalf("concurrent close result = %#v, want 200", outcome.result)
		}
		if firstBody == nil {
			firstBody = append([]byte(nil), outcome.result.Body...)
		} else if !bytes.Equal(firstBody, outcome.result.Body) {
			t.Fatalf("concurrent close response bodies differ: %q / %q", firstBody, outcome.result.Body)
		}
		if outcome.result.Replayed {
			replayed++
		}
	}
	if replayed != 1 {
		t.Fatalf("concurrent close replay count = %d, want 1", replayed)
	}

	closed, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read closed slot: %v", err)
	}
	if closed.Snapshot.State != SlotClosed || closed.Snapshot.SlotVersion != 2 ||
		closed.BookedCount != 1 {
		t.Fatalf("closed slot = %#v, want closed version 2 and booked_count 1", closed)
	}
	if !closed.Snapshot.StartsAt.Equal(slot.Snapshot.StartsAt) ||
		!closed.Snapshot.EndsAt.Equal(slot.Snapshot.EndsAt) {
		t.Fatal("close changed the accepted booking window")
	}
	booking, err := newPostgresStore(fixture.runtimePool).GetBookingSnapshot(
		fixture.ctx,
		fixture.storeRequest(),
		orderID,
	)
	if err != nil {
		t.Fatalf("read booking after close: %v", err)
	}
	if booking.BookingID != bookingID || booking.State != BookingActive ||
		booking.Snapshot.SlotID != slot.Snapshot.SlotID ||
		!booking.Snapshot.StartsAt.Equal(slot.Snapshot.StartsAt) {
		t.Fatalf("booking after close = %#v, want unchanged active booking", booking)
	}

	counts := fixture.readCounts()
	if counts.closureEvents != 1 || counts.closureAudits != 1 ||
		counts.replayAudits != 1 {
		t.Fatalf("concurrent close durable counts = %#v, want one close and one replay audit", counts)
	}

	replay := command
	replay.Request.RequestID = uuid.NewString()
	replayResult, err := fixture.service.CloseWindow(fixture.ctx, replay)
	if err != nil {
		t.Fatalf("later close replay: %v", err)
	}
	if !replayResult.Replayed || !bytes.Equal(replayResult.Body, firstBody) {
		t.Fatalf("later close replay = %#v, want exact stored response", replayResult)
	}
	afterReplay := fixture.readCounts()
	if afterReplay.closureEvents != counts.closureEvents ||
		afterReplay.closureAudits != counts.closureAudits ||
		afterReplay.replayAudits != counts.replayAudits+1 {
		t.Fatalf("later close replay duplicated domain work: before=%#v after=%#v", counts, afterReplay)
	}
}

func TestMutationCloseAndAdmissionSlotLockInterleavings(t *testing.T) {
	t.Run("admission lock commits before close", func(t *testing.T) {
		fixture := newMutationIntegrationFixture(t, nil)
		create := fixture.configureCommand(
			ModeDelivery,
			600,
			2,
			nil,
			TemplateEnabled,
			0,
			"configure-before-admission-lock-001",
			fixture.tomorrow(),
		)
		if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
			t.Fatalf("create template before admission lock: %v", err)
		}
		slot := slotByMode(t, fixture.materialize(), ModeDelivery)

		admissionTx := fixture.beginRuntimeTx()
		decision := fixture.decideAdmissionAfterLock(admissionTx, slot.Snapshot)
		if !decision.Accepted || decision.ProblemCode != "" {
			t.Fatalf("admission before close = %#v, want accepted", decision)
		}

		closeDone := make(chan error, 1)
		go func() {
			_, err := fixture.service.CloseWindow(
				fixture.ctx,
				fixture.closeCommand(slot, "close-after-admission-lock-001"),
			)
			closeDone <- err
		}()
		fixture.waitForLockWaiter(closeDone)

		if err := admissionTx.Commit(fixture.ctx); err != nil {
			t.Fatalf("commit admission-side slot lock: %v", err)
		}
		if err := waitMutationResult(t, closeDone); err != nil {
			t.Fatalf("close after admission-side commit: %v", err)
		}
	})

	t.Run("committed close rejects later admission", func(t *testing.T) {
		fixture := newMutationIntegrationFixture(t, nil)
		create := fixture.configureCommand(
			ModeDelivery,
			600,
			2,
			nil,
			TemplateEnabled,
			0,
			"configure-before-close-lock-001",
			fixture.tomorrow(),
		)
		if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
			t.Fatalf("create template before close: %v", err)
		}
		slot := slotByMode(t, fixture.materialize(), ModeDelivery)
		if _, err := fixture.service.CloseWindow(
			fixture.ctx,
			fixture.closeCommand(slot, "close-before-admission-lock-001"),
		); err != nil {
			t.Fatalf("commit close before admission: %v", err)
		}

		admissionTx := fixture.beginRuntimeTx()
		decision := fixture.decideAdmissionAfterLock(admissionTx, slot.Snapshot)
		if decision.Accepted || decision.ProblemCode != ProblemClosed {
			t.Fatalf("admission after close = %#v, want %s", decision, ProblemClosed)
		}
		if err := admissionTx.Commit(fixture.ctx); err != nil {
			t.Fatalf("commit rejected admission-side slot lock: %v", err)
		}
	})
}

func TestMutationConfigureWaitsForSlotAndRechecksBookingFloor(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	effectiveFrom := fixture.tomorrow()
	create := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-before-booking-floor-race-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
		t.Fatalf("create template before booking-floor race: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	baseline := fixture.readCounts()

	admissionTx := fixture.beginRuntimeTx()
	if _, err := getSlotTx(
		fixture.ctx,
		admissionTx,
		fixture.scope,
		slot.Snapshot.SlotID,
		true,
	); err != nil {
		t.Fatalf("lock slot before booking-floor race: %v", err)
	}

	configureDone := make(chan error, 1)
	go func() {
		_, err := fixture.service.ConfigureTemplate(
			fixture.ctx,
			fixture.configureCommand(
				ModeDelivery,
				600,
				0,
				nil,
				TemplateEnabled,
				1,
				"configure-during-booking-floor-race-001",
				effectiveFrom,
			),
		)
		configureDone <- err
	}()
	fixture.waitForLockWaiter(configureDone)

	if _, err := admissionTx.Exec(fixture.ctx, `
		UPDATE fulfilment_window_slot
		   SET booked_count=booked_count+1
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND slot_id=$4
	`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID,
		slot.Snapshot.SlotID); err != nil {
		t.Fatalf("raise booked_count while slot is locked: %v", err)
	}
	if err := admissionTx.Commit(fixture.ctx); err != nil {
		t.Fatalf("commit admission-side booking increment: %v", err)
	}

	if err := waitMutationResult(t, configureDone); !errors.Is(err, ErrConfirmedOrdersPresent) {
		t.Fatalf("configure after booked_count rise = %v, want ErrConfirmedOrdersPresent", err)
	}
	after := fixture.readCounts()
	if after != baseline {
		t.Fatalf("booking-floor denial durable counts before=%#v after=%#v", baseline, after)
	}
	reloaded, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read slot after booking-floor race: %v", err)
	}
	if reloaded.BookedCount != 1 || reloaded.Snapshot.Capacity != 2 {
		t.Fatalf("slot after booking-floor race = %#v, want booked_count 1 and capacity 2", reloaded)
	}
}

func TestMutationConfigureRejectsWhenEffectiveInstantPassesWhileWaitingForSlot(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	var databaseNow time.Time
	if err := fixture.migratorDB.QueryRowContext(
		fixture.ctx,
		`SELECT clock_timestamp()`,
	).Scan(&databaseNow); err != nil {
		t.Fatalf("read database time before effective-instant race: %v", err)
	}
	location := mustKolkata(t)
	localNow := databaseNow.In(location)
	startsAt := localNow.Truncate(time.Minute).Add(time.Minute)
	if startsAt.Sub(localNow) < 15*time.Second &&
		startsAt.Add(time.Minute).Hour()*60+startsAt.Add(time.Minute).Minute() <= 22*60 {
		startsAt = startsAt.Add(time.Minute)
	}
	startMinute := startsAt.Hour()*60 + startsAt.Minute()
	if startMinute > 22*60 {
		t.Skip("no complete later-today two-hour window remains in Asia/Kolkata")
	}
	effectiveFrom := time.Date(
		startsAt.Year(),
		startsAt.Month(),
		startsAt.Day(),
		0,
		0,
		0,
		0,
		location,
	)
	create := fixture.configureCommand(
		ModeDelivery,
		startMinute,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-before-effective-instant-race-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
		t.Fatalf("create today template before effective instant: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	baseline := fixture.readCounts()

	admissionTx := fixture.beginRuntimeTx()
	if _, err := getSlotTx(
		fixture.ctx,
		admissionTx,
		fixture.scope,
		slot.Snapshot.SlotID,
		true,
	); err != nil {
		t.Fatalf("lock today slot before reconfiguration: %v", err)
	}
	configureDone := make(chan error, 1)
	go func() {
		_, err := fixture.service.ConfigureTemplate(
			fixture.ctx,
			fixture.configureCommand(
				ModeDelivery,
				startMinute,
				3,
				nil,
				TemplateEnabled,
				1,
				"configure-during-effective-instant-race-001",
				effectiveFrom,
			),
		)
		configureDone <- err
	}()
	fixture.waitForLockWaiter(configureDone)

	deadline := time.Now().Add(slot.Snapshot.StartsAt.Sub(databaseNow) + 5*time.Second)
	for databaseNow.Before(slot.Snapshot.StartsAt) && time.Now().Before(deadline) {
		if err := fixture.migratorDB.QueryRowContext(
			fixture.ctx,
			`SELECT clock_timestamp()`,
		).Scan(&databaseNow); err != nil {
			t.Fatalf("read database time while waiting for effective instant: %v", err)
		}
		if databaseNow.Before(slot.Snapshot.StartsAt) {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if databaseNow.Before(slot.Snapshot.StartsAt) {
		t.Fatalf(
			"database time %s did not reach effective instant %s",
			databaseNow,
			slot.Snapshot.StartsAt,
		)
	}
	if err := admissionTx.Commit(fixture.ctx); err != nil {
		t.Fatalf("release slot lock after effective instant: %v", err)
	}

	if err := waitMutationResult(t, configureDone); !errors.Is(err, ErrConfigurationNotFuture) {
		t.Fatalf("reconfigure after effective instant = %v, want ErrConfigurationNotFuture", err)
	}
	after := fixture.readCounts()
	if after != baseline {
		t.Fatalf("effective-instant denial durable counts before=%#v after=%#v", baseline, after)
	}
}

func TestMutationReconfigurePreservesClosedCutoff(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	effectiveFrom := fixture.tomorrow()
	create := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-before-closed-cutoff-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
		t.Fatalf("create template before close: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	if _, err := fixture.service.CloseWindow(
		fixture.ctx,
		fixture.closeCommand(slot, "close-before-reconfigure-001"),
	); err != nil {
		t.Fatalf("close before reconfigure: %v", err)
	}
	closed, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read closed slot: %v", err)
	}

	reconfigure := fixture.configureCommand(
		ModeDelivery,
		600,
		3,
		intPointer(0),
		TemplateEnabled,
		1,
		"configure-after-close-001",
		effectiveFrom,
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, reconfigure); err != nil {
		t.Fatalf("reconfigure closed slot: %v", err)
	}
	after, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read reconfigured closed slot: %v", err)
	}
	if after.Snapshot.State != SlotClosed {
		t.Fatalf("reconfigure changed closed state to %s", after.Snapshot.State)
	}
	if !after.Snapshot.CutoffAt.Equal(closed.Snapshot.CutoffAt) {
		t.Fatalf(
			"reconfigure moved closed cutoff from %s to %s",
			closed.Snapshot.CutoffAt,
			after.Snapshot.CutoffAt,
		)
	}
}

func TestMutationFreshKeyRejectsAlreadyClosedWindow(t *testing.T) {
	fixture := newMutationIntegrationFixture(t, nil)
	create := fixture.configureCommand(
		ModeDelivery,
		600,
		2,
		nil,
		TemplateEnabled,
		0,
		"configure-before-fresh-close-key-001",
		fixture.tomorrow(),
	)
	if _, err := fixture.service.ConfigureTemplate(fixture.ctx, create); err != nil {
		t.Fatalf("create template before close: %v", err)
	}
	slot := slotByMode(t, fixture.materialize(), ModeDelivery)
	firstCommand := fixture.closeCommand(slot, "close-original-key-001")
	first, err := fixture.service.CloseWindow(fixture.ctx, firstCommand)
	if err != nil {
		t.Fatalf("first close: %v", err)
	}

	replayCommand := firstCommand
	replayCommand.Request.RequestID = uuid.NewString()
	replay, err := fixture.service.CloseWindow(fixture.ctx, replayCommand)
	if err != nil {
		t.Fatalf("same-key close replay: %v", err)
	}
	if !replay.Replayed || !bytes.Equal(replay.Body, first.Body) {
		t.Fatalf("same-key close replay = %#v, want exact stored response", replay)
	}
	baseline := fixture.readCounts()

	closed, err := newPostgresStore(fixture.runtimePool).GetSlot(
		fixture.ctx,
		fixture.storeRequest(),
		slot.Snapshot.SlotID,
	)
	if err != nil {
		t.Fatalf("read closed slot: %v", err)
	}
	freshCommand := fixture.closeCommand(closed, "close-fresh-key-001")
	if _, err := fixture.service.CloseWindow(fixture.ctx, freshCommand); err == nil ||
		err.Error() != ProblemClosed {
		t.Fatalf("fresh-key close error = %v, want %s", err, ProblemClosed)
	}
	after := fixture.readCounts()
	if after != baseline {
		t.Fatalf("fresh-key close duplicated durable work: before=%#v after=%#v", baseline, after)
	}
}

type mutationIntegrationFixture struct {
	t           *testing.T
	ctx         context.Context
	migratorDB  *sql.DB
	runtimePool *pgxpool.Pool
	scope       tenantscope.Scope
	actorID     string
	clock       fixedMutationClock
	service     *Service
}

func newMutationIntegrationFixture(t *testing.T, writer audit.TxWriter) *mutationIntegrationFixture {
	t.Helper()
	ctx := context.Background()
	migratorDB, runtimePool, _, cleanup := openV2071IntegrationDatabase(t, ctx)
	t.Cleanup(cleanup)
	runtimeRole := pgx.Identifier{runtimePool.Config().ConnConfig.User}.Sanitize()
	for _, statement := range []string{
		"GRANT SELECT, INSERT, UPDATE, DELETE ON idempotency_record TO " + runtimeRole,
		"GRANT SELECT, INSERT ON api_audit_log TO " + runtimeRole,
	} {
		if _, err := migratorDB.ExecContext(ctx, statement); err != nil {
			t.Fatalf("grant mutation integration privileges: %v", err)
		}
	}
	scope := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	seedOutlet(t, ctx, migratorDB, scope)
	if writer == nil {
		writer = audit.NewPostgresWriter(runtimePool)
	}
	clock := fixedMutationClock{now: time.Now().UTC()}
	idempotencyStore := idempotency.NewPostgresStore(runtimePool)
	fixture := &mutationIntegrationFixture{
		t:           t,
		ctx:         ctx,
		migratorDB:  migratorDB,
		runtimePool: runtimePool,
		scope:       scope,
		actorID:     uuid.NewString(),
		clock:       clock,
	}
	fixture.service = NewService(clock, runtimePool, nil, idempotencyStore, writer, nil)
	return fixture
}

func (f *mutationIntegrationFixture) tomorrow() time.Time {
	f.t.Helper()
	localNow := f.clock.Now().In(mustKolkata(f.t))
	return time.Date(
		localNow.Year(),
		localNow.Month(),
		localNow.Day(),
		0,
		0,
		0,
		0,
		localNow.Location(),
	).AddDate(0, 0, 1)
}

func (f *mutationIntegrationFixture) configureCommand(
	mode Mode,
	startMinute int,
	capacity int,
	lead *int,
	state TemplateState,
	expectedVersion int64,
	key string,
	effectiveFrom time.Time,
) ConfigureTemplateCommand {
	return ConfigureTemplateCommand{
		Request: AuthorizedRequest{
			Scope:     f.scope,
			ActorType: "tenant_member",
			ActorID:   f.actorID,
			RequestID: uuid.NewString(),
			TraceID:   uuid.NewString(),
			Capabilities: map[string]bool{
				configureCapability: true,
			},
			Guards: FulfilmentWindowGuards{
				DeliveryEnabled:       true,
				PickupEnabled:         true,
				OperatorConfigEnabled: true,
			},
		},
		IdempotencyKey:         key,
		RequestBody:            configureRequestBody(mode, startMinute, capacity, lead, effectiveFrom, state, expectedVersion),
		Mode:                   mode,
		LocalStartMinute:       startMinute,
		Capacity:               capacity,
		PreparationLeadMinutes: lead,
		EffectiveFrom:          effectiveFrom,
		State:                  state,
		ExpectedVersion:        expectedVersion,
	}
}

func (f *mutationIntegrationFixture) closeCommand(slot Slot, key string) CloseWindowCommand {
	body, err := json.Marshal(struct {
		ExpectedVersion int64 `json:"expected_version"`
	}{ExpectedVersion: slot.Snapshot.SlotVersion})
	if err != nil {
		panic(err)
	}
	return CloseWindowCommand{
		Request: AuthorizedRequest{
			Scope:     f.scope,
			ActorType: "tenant_member",
			ActorID:   f.actorID,
			RequestID: uuid.NewString(),
			TraceID:   uuid.NewString(),
			Capabilities: map[string]bool{
				closeCapability: true,
			},
			Guards: FulfilmentWindowGuards{
				DeliveryEnabled:       true,
				PickupEnabled:         true,
				OperatorConfigEnabled: true,
			},
		},
		IdempotencyKey:  key,
		RequestBody:     body,
		SlotID:          slot.Snapshot.SlotID,
		ExpectedVersion: slot.Snapshot.SlotVersion,
	}
}

func (f *mutationIntegrationFixture) storeRequest() storeContext {
	return storeContext{Scope: f.scope, RequestID: uuid.NewString(), ActorID: f.actorID}
}

func (f *mutationIntegrationFixture) materialize() []Slot {
	f.t.Helper()
	slots, err := newPostgresStore(f.runtimePool).MaterializeHorizon(f.ctx, f.storeRequest())
	if err != nil {
		f.t.Fatalf("materialize horizon: %v", err)
	}
	return slots
}

func (f *mutationIntegrationFixture) beginRuntimeTx() pgx.Tx {
	f.t.Helper()
	tx, err := f.runtimePool.Begin(f.ctx)
	if err != nil {
		f.t.Fatalf("begin runtime transaction: %v", err)
	}
	f.t.Cleanup(func() {
		_ = tx.Rollback(context.Background())
	})
	if _, err := tx.Exec(f.ctx, `
		SELECT set_config('app.tenant_id',$1,true),
		       set_config('app.request_id',$2,true),
		       set_config('app.actor_id',$3,true)
	`, f.scope.TenantID, uuid.NewString(), f.actorID); err != nil {
		f.t.Fatalf("scope runtime transaction: %v", err)
	}
	return tx
}

func (f *mutationIntegrationFixture) decideAdmissionAfterLock(
	tx pgx.Tx,
	quoted WindowSnapshot,
) AdmissionDecision {
	f.t.Helper()
	slot, err := getSlotTx(f.ctx, tx, f.scope, quoted.SlotID, true)
	if err != nil {
		f.t.Fatalf("lock admission slot: %v", err)
	}
	var databaseNow time.Time
	if err := tx.QueryRow(f.ctx, `SELECT clock_timestamp()`).Scan(&databaseNow); err != nil {
		f.t.Fatalf("read database time after slot lock: %v", err)
	}
	decision, err := DecideAdmission(AdmissionFacts{
		NowAfterLock:                 databaseNow,
		OutletTimezone:               outletTimezone,
		Quoted:                       WindowSelection{SlotID: quoted.SlotID, SlotVersion: quoted.SlotVersion, Mode: quoted.Mode},
		QuotedQuoteVersion:           1,
		QuotedServiceabilityVersion:  1,
		CurrentQuoteVersion:          1,
		CurrentServiceabilityVersion: 1,
		DeliveryServiceable:          true,
		DeliveryEnabled:              true,
		PickupEnabled:                true,
		BookedCount:                  slot.BookedCount,
		Slot:                         slot.Snapshot,
	})
	if err != nil {
		f.t.Fatalf("decide admission after slot lock: %v", err)
	}
	return decision
}

func (f *mutationIntegrationFixture) waitForLockWaiter(done <-chan error) {
	f.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			f.t.Fatalf("mutation returned before the held slot lock was released: %v", err)
		default:
		}
		var waiting bool
		if err := f.migratorDB.QueryRowContext(f.ctx, `
			SELECT EXISTS (
				SELECT 1
				  FROM pg_locks AS locks
				  JOIN pg_stat_activity AS activity ON activity.pid=locks.pid
				 WHERE activity.datname=current_database()
				   AND NOT locks.granted
			)
		`).Scan(&waiting); err != nil {
			f.t.Fatalf("inspect blocked slot mutation: %v", err)
		}
		if waiting {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	f.t.Fatal("mutation did not wait for the held slot lock")
}

func waitMutationResult(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for slot mutation")
		return nil
	}
}

func (f *mutationIntegrationFixture) seedInProgress(command ConfigureTemplateCommand) {
	f.t.Helper()
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:      http.MethodPost,
		Path:        configurePath,
		Body:        command.RequestBody,
		ActorID:     command.Request.ActorID,
		ActorType:   command.Request.ActorType,
		TenantID:    command.Request.Scope.TenantID,
		OperationID: configureOperationID,
		Scope:       configureScope,
	})
	if err != nil {
		f.t.Fatalf("hash in-progress fixture request: %v", err)
	}
	tx, err := f.migratorDB.BeginTx(f.ctx, nil)
	if err != nil {
		f.t.Fatalf("begin in-progress fixture transaction: %v", err)
	}
	defer tx.Rollback() //nolint:errcheck -- fixture commit below is authoritative
	if _, err := tx.ExecContext(f.ctx, `SELECT set_config('app.tenant_id',$1,true)`, f.scope.TenantID); err != nil {
		f.t.Fatalf("scope in-progress fixture transaction: %v", err)
	}
	if _, err := tx.ExecContext(f.ctx, `
		INSERT INTO idempotency_record (
			tenant_id,scope,key,request_hash,state,actor_type,actor_id,
			request_id,expires_at,created_at,updated_at
		) VALUES ($1,$2,$3,$4,'in_progress',$5,$6,$7,now()+interval '1 hour',now(),now())
	`, f.scope.TenantID, configureScope, command.IdempotencyKey, requestHash,
		command.Request.ActorType, command.Request.ActorID, command.Request.RequestID); err != nil {
		f.t.Fatalf("insert in-progress fixture: %v", err)
	}
	if err := tx.Commit(); err != nil {
		f.t.Fatalf("commit in-progress fixture: %v", err)
	}
}

type mutationDurableCounts struct {
	templates           int
	slots               int
	configurationEvents int
	closureEvents       int
	configurationAudits int
	closureAudits       int
	replayAudits        int
	keyReuseAudits      int
	inProgressAudits    int
	idempotencyRows     int
}

func (f *mutationIntegrationFixture) readCounts() mutationDurableCounts {
	f.t.Helper()
	var counts mutationDurableCounts
	err := coredb.WithTenant(
		f.ctx,
		f.runtimePool,
		coredb.TenantContext{
			TenantID:  f.scope.TenantID,
			RequestID: uuid.NewString(),
			ActorID:   f.actorID,
		},
		func(ctx context.Context, tx coredb.Tx) error {
			if err := tx.QueryRow(ctx, `
				SELECT
					count(*) FILTER (WHERE event_type='configuration'),
					count(*) FILTER (WHERE event_type='closure')
				  FROM fulfilment_window_event
				 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
			`, f.scope.TenantID, f.scope.StoreID, f.scope.OutletID).Scan(
				&counts.configurationEvents,
				&counts.closureEvents,
			); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `
				SELECT count(*)
				  FROM fulfilment_window_template
				 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
			`, f.scope.TenantID, f.scope.StoreID, f.scope.OutletID).Scan(&counts.templates); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `
				SELECT count(*)
				  FROM fulfilment_window_slot
				 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3
			`, f.scope.TenantID, f.scope.StoreID, f.scope.OutletID).Scan(&counts.slots); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `
				SELECT
					count(*) FILTER (WHERE action='fulfilment_window.template_version_created'),
					count(*) FILTER (WHERE action='fulfilment_window.slot_closed'),
					count(*) FILTER (WHERE action='idempotency.replay'),
					count(*) FILTER (WHERE action='idempotency.key_reuse'),
					count(*) FILTER (WHERE action='idempotency.in_progress')
				  FROM api_audit_log
				 WHERE tenant_id=$1
			`, f.scope.TenantID).Scan(
				&counts.configurationAudits,
				&counts.closureAudits,
				&counts.replayAudits,
				&counts.keyReuseAudits,
				&counts.inProgressAudits,
			); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `
				SELECT count(*)
				  FROM idempotency_record
				 WHERE tenant_id=$1
				   AND scope IN ($2,$3)
			`, f.scope.TenantID, configureScope, closeScope).Scan(&counts.idempotencyRows)
		},
	)
	if err != nil {
		f.t.Fatalf("read durable mutation counts: %v", err)
	}
	return counts
}

func configureRequestBody(
	mode Mode,
	startMinute int,
	capacity int,
	lead *int,
	effectiveFrom time.Time,
	state TemplateState,
	expectedVersion int64,
) []byte {
	body := map[string]any{
		"mode":               mode,
		"local_start_minute": startMinute,
		"capacity":           capacity,
		"effective_from":     effectiveFrom.Format(time.DateOnly),
		"state":              state,
		"expected_version":   expectedVersion,
	}
	if lead != nil {
		body["preparation_lead_minutes"] = *lead
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return encoded
}

func slotByMode(t *testing.T, slots []Slot, mode Mode) Slot {
	t.Helper()
	for _, slot := range slots {
		if slot.Snapshot.Mode == mode {
			return slot
		}
	}
	t.Fatalf("slots %#v contain no %s window", slots, mode)
	return Slot{}
}

func intPointer(value int) *int {
	return &value
}

type fixedMutationClock struct {
	now time.Time
}

func (c fixedMutationClock) Now() time.Time {
	return c.now
}

type rejectingMutationAuditWriter struct{}

func (rejectingMutationAuditWriter) WriteAuditTx(context.Context, coredb.Tx, audit.Entry) error {
	return errors.New("forced mutation audit failure")
}
