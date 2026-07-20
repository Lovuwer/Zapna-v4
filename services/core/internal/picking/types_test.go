package picking

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type contractFixture struct {
	Now              time.Time      `json:"now"`
	State            TaskState      `json:"state"`
	Command          *TaskCommand   `json:"command,omitempty"`
	Actions          []Action       `json:"actions,omitempty"`
	ExpectedDecision *TaskDecision  `json:"expected_decision,omitempty"`
	ExpectedProblem  ProblemCode    `json:"expected_problem,omitempty"`
	ExpectedInputs   []PickingInput `json:"expected_inputs,omitempty"`
	ExpectedProblems []ProblemCode  `json:"expected_problems,omitempty"`
}

func TestContractFixtures(t *testing.T) {
	t.Parallel()

	wantNames := []string{
		"cancel-before-action.json",
		"claim-loser.json",
		"claim-winner.json",
		"packed-delivery-input.json",
		"packed-pickup-input.json",
		"picked-input.json",
		"pickup-payment-and-collection-input.json",
		"release-boundary.json",
		"unavailable-input.json",
		"wrong-picker.json",
	}
	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	var gotNames []string
	for _, entry := range entries {
		if !entry.IsDir() {
			gotNames = append(gotNames, entry.Name())
		}
	}
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("fixture names = %v, want %v", gotNames, wantNames)
	}

	for _, name := range wantNames {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fixture := loadContractFixture(t, name)
			assertValidFixtureEnums(t, fixture)

			actionState := fixture.State
			if fixture.Command != nil {
				got, err := DecideTask(fixture.Now, fixture.State, *fixture.Command)
				assertProblem(t, err, fixture.ExpectedProblem)
				if fixture.ExpectedProblem == "" && !reflect.DeepEqual(got, *fixture.ExpectedDecision) {
					t.Fatalf("decision mismatch\n got: %#v\nwant: %#v", got, *fixture.ExpectedDecision)
				}
				if fixture.ExpectedProblem == "" {
					actionState = got.NextState
				}
			}
			if len(fixture.Actions) != len(fixture.ExpectedInputs) ||
				len(fixture.Actions) != len(fixture.ExpectedProblems) {
				t.Fatalf("actions, expected_inputs, and expected_problems lengths differ")
			}
			for index, action := range fixture.Actions {
				got, err := PickerInput(actionState, action)
				assertProblem(t, err, fixture.ExpectedProblems[index])
				if fixture.ExpectedProblems[index] == "" && !reflect.DeepEqual(got, fixture.ExpectedInputs[index]) {
					t.Fatalf("input %d mismatch\n got: %#v\nwant: %#v", index, got, fixture.ExpectedInputs[index])
				}
			}
		})
	}
}

func TestPickerInputGuardsAndPrivacy(t *testing.T) {
	t.Parallel()

	state := fixturePickingState()
	tests := []struct {
		name    string
		mutate  func(*TaskState, *Action)
		problem ProblemCode
	}{
		{
			name: "wrong picker",
			mutate: func(_ *TaskState, action *Action) {
				action.PickerID = "66666666-6666-4666-8666-666666666666"
			},
			problem: ProblemObjectNotFound,
		},
		{
			name: "stale version",
			mutate: func(_ *TaskState, action *Action) {
				action.ExpectedVersion--
			},
			problem: ProblemObjectVersionConflict,
		},
		{
			name: "cancelled task",
			mutate: func(state *TaskState, _ *Action) {
				state.Status = TaskStatusCancelled
			},
			problem: ProblemStateInvalidTransition,
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			localState := state
			action := fixtureAction(ActionPicked)
			test.mutate(&localState, &action)
			_, err := PickerInput(localState, action)
			assertProblem(t, err, test.problem)
		})
	}

	input, err := PickerInput(state, fixtureAction(ActionPicked))
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONKeys(t, body, []string{
		"expected_version", "fulfilment_mode", "kind", "line_id", "occurred_at",
		"order_id", "outlet_id", "picker_id", "task_id", "tenant_id",
	})

	claimState := state
	claimState.AssignedPickerID = ""
	claimState.Status = TaskStatusAvailable
	claimState.Version = 1
	decision, err := DecideTask(claimState.PickingReleaseAt, claimState, TaskCommand{
		Kind:            TaskCommandClaim,
		PickerID:        state.AssignedPickerID,
		ExpectedVersion: claimState.Version,
		OccurredAt:      claimState.PickingReleaseAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	factBody, err := json.Marshal(decision.Facts[0])
	if err != nil {
		t.Fatal(err)
	}
	assertJSONKeys(t, factBody, []string{
		"expected_version", "fulfilment_mode", "occurred_at", "order_id", "outlet_id",
		"picker_id", "result_version", "task_id", "tenant_id", "type",
	})

	piiCases := []struct {
		field string
		value string
	}{
		{field: "phone", value: "+919876543210"},
		{field: "address", value: "12 MG Road, Bengaluru, Karnataka 560001"},
		{field: "otp", value: "123456"},
		{field: "device_token", value: "ExponentPushToken[fake-india-device-token]"},
	}
	for _, test := range piiCases {
		test := test
		t.Run("rejects_"+test.field, func(t *testing.T) {
			t.Parallel()
			payload := map[string]any{
				"kind":             "picked",
				"picker_id":        "55555555-5555-4555-8555-555555555555",
				"line_id":          "77777777-7777-4777-8777-777777777777",
				"expected_version": 2,
				"occurred_at":      "2026-07-20T09:02:00Z",
				test.field:         test.value,
			}
			payloadBody, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			var action Action
			decoder := json.NewDecoder(bytes.NewReader(payloadBody))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&action); err == nil || !strings.Contains(err.Error(), "unknown field") {
				t.Fatalf("PII field %q was not rejected: %v", test.field, err)
			}
		})
	}
	for _, test := range piiCases {
		for label, safeBody := range map[string][]byte{"fact": factBody, "input": body} {
			if bytes.Contains(safeBody, []byte(test.value)) {
				t.Fatalf("%s JSON contains fake PII value for %s: %s", label, test.field, safeBody)
			}
		}
	}
}

func TestPolicyHasNoReplayAuthority(t *testing.T) {
	t.Parallel()
	if _, ok := reflect.TypeFor[TaskCommand]().FieldByName("IsReplay"); ok {
		t.Fatal("TaskCommand exposes caller-controlled replay authority")
	}
	if _, ok := reflect.TypeFor[TaskDecision]().FieldByName("Replay"); ok {
		t.Fatal("TaskDecision exposes policy-level replay authority")
	}
}

func loadContractFixture(t *testing.T, name string) contractFixture {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var fixture contractFixture
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func assertValidFixtureEnums(t *testing.T, fixture contractFixture) {
	t.Helper()
	if !fixture.State.Status.Valid() || !fixture.State.FulfilmentMode.Valid() {
		t.Fatalf("invalid state enum: %#v", fixture.State)
	}
	if fixture.Command != nil && !fixture.Command.Kind.Valid() {
		t.Fatalf("invalid command enum: %q", fixture.Command.Kind)
	}
	for _, action := range fixture.Actions {
		if !action.Kind.Valid() {
			t.Fatalf("invalid action enum: %q", action.Kind)
		}
	}
	if fixture.ExpectedDecision != nil {
		for _, event := range fixture.ExpectedDecision.Events {
			if !event.Type.Valid() {
				t.Fatalf("invalid event enum: %q", event.Type)
			}
		}
		for _, fact := range fixture.ExpectedDecision.Facts {
			if !fact.Type.Valid() {
				t.Fatalf("invalid fact enum: %q", fact.Type)
			}
		}
	}
}

func assertProblem(t *testing.T, err error, want ProblemCode) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected problem: %v", err)
		}
		return
	}
	var problem Problem
	if !errors.As(err, &problem) || problem.Code != want {
		t.Fatalf("problem = %v, want %q", err, want)
	}
}

func jsonObjectKeys(t *testing.T, body []byte) []string {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	return keys
}

func assertJSONKeys(t *testing.T, body []byte, want []string) {
	t.Helper()
	got := jsonObjectKeys(t, body)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("JSON keys = %v, want %v: %s", got, want, body)
	}
}

func fixturePickingState() TaskState {
	return TaskState{
		TenantID:         "11111111-1111-4111-8111-111111111111",
		OutletID:         "22222222-2222-4222-8222-222222222222",
		OrderID:          "33333333-3333-4333-8333-333333333333",
		TaskID:           "44444444-4444-4444-8444-444444444444",
		AssignedPickerID: "55555555-5555-4555-8555-555555555555",
		Status:           TaskStatusPicking,
		FulfilmentMode:   FulfilmentDelivery,
		PickingReleaseAt: time.Date(2026, 7, 20, 9, 0, 0, 0, time.UTC),
		Version:          2,
	}
}

func fixtureAction(kind ActionKind) Action {
	return Action{
		Kind:            kind,
		PickerID:        "55555555-5555-4555-8555-555555555555",
		LineID:          "77777777-7777-4777-8777-777777777777",
		ExpectedVersion: 2,
		OccurredAt:      time.Date(2026, 7, 20, 9, 2, 0, 0, time.UTC),
	}
}
