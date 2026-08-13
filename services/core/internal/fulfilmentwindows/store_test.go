package fulfilmentwindows

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/tenantscope"
)

func TestV2071MigrationShape(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "..", "migrations", "202607200071_v2_071_fulfilment_windows.sql")
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read V2-071 migration: %v", err)
	}
	sql := string(contents)
	required := []string{
		"-- +goose Up",
		"CREATE TABLE public.fulfilment_window_template",
		"CREATE TABLE public.fulfilment_window_slot",
		"CREATE TABLE public.fulfilment_window_booking",
		"CREATE TABLE public.fulfilment_window_event",
		"ALTER TABLE public.fulfilment_window_template FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.fulfilment_window_slot FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.fulfilment_window_booking FORCE ROW LEVEL SECURITY",
		"ALTER TABLE public.fulfilment_window_event FORCE ROW LEVEL SECURITY",
		"CREATE POLICY fulfilment_window_template_tenant_isolation",
		"CREATE POLICY fulfilment_window_slot_tenant_isolation",
		"CREATE POLICY fulfilment_window_booking_tenant_isolation",
		"CREATE POLICY fulfilment_window_event_tenant_isolation",
		"CONSTRAINT fulfilment_window_slot_template_fk",
		"CONSTRAINT fulfilment_window_template_outlet_fk",
		"CONSTRAINT fulfilment_window_booking_slot_fk",
		"CONSTRAINT fulfilment_window_slot_counter_within_capacity",
		"CONSTRAINT fulfilment_window_booking_release_consistent",
		"AND release_reason IS NOT NULL",
		"CREATE TRIGGER fulfilment_window_template_immutable",
		"CREATE TRIGGER fulfilment_window_booking_snapshot_immutable",
		"CREATE TRIGGER fulfilment_window_event_append_only",
		"-- +goose Down",
	}
	for _, fragment := range required {
		if !strings.Contains(sql, fragment) {
			t.Errorf("migration is missing %q", fragment)
		}
	}
	for _, relation := range []string{
		"outlet",
		"fulfilment_window_template",
		"fulfilment_window_slot",
		"fulfilment_window_booking",
		"fulfilment_window_event",
	} {
		unqualified := regexp.MustCompile(
			`\b(?:TABLE|ON|REFERENCES|FROM)\s+` + relation + `\b`,
		)
		if unqualified.MatchString(sql) {
			t.Errorf("migration contains unqualified relation reference %q", relation)
		}
	}
	for _, function := range []string{
		"prevent_fulfilment_window_template_mutation",
		"prevent_fulfilment_window_booking_snapshot_mutation",
		"prevent_fulfilment_window_event_mutation",
	} {
		unqualified := regexp.MustCompile(
			`\b(?:FUNCTION|PROCEDURE)\s+(?:IF\s+EXISTS\s+)?` + function + `\b`,
		)
		if unqualified.MatchString(sql) {
			t.Errorf("migration contains unqualified function reference %q", function)
		}
	}
}

func TestPhase1RuntimeGrantMigrationWiresFulfilmentWindows(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "..", "migrations", "202608130034_v2_071_phase1_runtime_grants.sql")
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read Phase 1 fulfilment-window runtime migration: %v", err)
	}
	sql := string(contents)
	for _, fragment := range []string{
		"GRANT SELECT, INSERT ON TABLE public.fulfilment_window_template TO zapna_core_runtime",
		"GRANT SELECT, INSERT, UPDATE ON TABLE public.fulfilment_window_slot TO zapna_core_runtime",
		"GRANT SELECT ON TABLE public.fulfilment_window_booking TO zapna_core_runtime",
		"GRANT SELECT, INSERT ON TABLE public.fulfilment_window_event TO zapna_core_runtime",
		"'fulfilment_windows.owner.configure'",
		"'fulfilment_windows.operator.read'",
		"CREATE OR REPLACE FUNCTION public.grant_initial_owner_operator_capabilities",
		"SELECT public.backfill_phase1_owner_fulfilment_window_capabilities()",
		"REVOKE ALL ON FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()",
	} {
		if !strings.Contains(sql, fragment) {
			t.Errorf("runtime grant migration is missing %q", fragment)
		}
	}
	for _, forbidden := range []string{
		"GRANT ALL",
		"TO PUBLIC",
		"GRANT DELETE ON TABLE public.fulfilment_window",
	} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("runtime grant migration contains forbidden authority %q", forbidden)
		}
	}
}

func TestStoreValidationRejectsUntrustedScopeAndInvalidConfiguration(t *testing.T) {
	t.Parallel()

	validRequest := storeContext{
		Scope: tenantscope.Scope{
			TenantID: uuid.NewString(),
			StoreID:  uuid.NewString(),
			OutletID: uuid.NewString(),
		},
		RequestID: uuid.NewString(),
		ActorID:   "operator",
	}
	validCommand := createTemplateVersionCommand{
		TemplateID:            uuid.NewString(),
		Mode:                  ModeDelivery,
		LocalStartMinute:      600,
		Capacity:              10,
		PreparationLeadMinute: 60,
		EffectiveFrom:         time.Now().AddDate(0, 0, 1),
		State:                 TemplateEnabled,
	}

	tests := []struct {
		name    string
		request storeContext
		command createTemplateVersionCommand
		field   string
	}{
		{
			name: "invalid scope",
			request: storeContext{
				Scope: tenantscope.Scope{
					TenantID: "not-a-uuid",
					StoreID:  validRequest.Scope.StoreID,
					OutletID: validRequest.Scope.OutletID,
				},
				RequestID: validRequest.RequestID,
				ActorID:   validRequest.ActorID,
			},
			command: validCommand,
			field:   "scope",
		},
		{
			name: "missing actor",
			request: storeContext{
				Scope:     validRequest.Scope,
				RequestID: validRequest.RequestID,
			},
			command: validCommand,
			field:   "actor_id",
		},
		{
			name:    "negative capacity",
			request: validRequest,
			command: func() createTemplateVersionCommand {
				command := validCommand
				command.Capacity = -1
				return command
			}(),
			field: "capacity",
		},
		{
			name:    "invalid state",
			request: validRequest,
			command: func() createTemplateVersionCommand {
				command := validCommand
				command.State = "retired"
				return command
			}(),
			field: "state",
		},
		{
			name:    "negative expected version",
			request: validRequest,
			command: func() createTemplateVersionCommand {
				command := validCommand
				command.ExpectedVersion = -1
				return command
			}(),
			field: "expected_version",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var err error
			if test.field == "scope" || test.field == "actor_id" {
				err = validateStoreContext(test.request)
			} else {
				err = validateCreateTemplateVersion(test.command)
			}
			validation, ok := err.(ValidationError)
			if !ok || validation.Field != test.field {
				t.Fatalf("validation error = %#v, want field %q", err, test.field)
			}
		})
	}
}

func TestStoreDoesNotOwnBookingOrCounterWrites(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile("store.go")
	if err != nil {
		t.Fatalf("read store source: %v", err)
	}
	source := string(contents)
	for _, forbidden := range []string{
		"INSERT INTO fulfilment_window_booking",
		"UPDATE fulfilment_window_booking",
		"booked_count = booked_count +",
		"booked_count = booked_count -",
	} {
		if strings.Contains(source, forbidden) {
			t.Errorf("Plan 03 store contains forbidden booking authority %q", forbidden)
		}
	}
	if calls := strings.Count(source, "lockOutletTx(ctx, tx, scope)"); calls != 2 {
		t.Errorf(
			"configuration and materialization outlet serialization calls = %d, want 2",
			calls,
		)
	}
}
