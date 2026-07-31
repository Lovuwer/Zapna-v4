package authstepup

import (
	"context"
	"errors"
	"testing"
)

func TestResourceTargetSourceMuxRoutesExactTypeAndClonesRegistration(t *testing.T) {
	t.Parallel()

	typed := &recordingResourceTargetSource{
		resource: ResourceTarget{TargetType: "typed", TargetID: "target-1", Exists: true},
	}
	fallback := &recordingResourceTargetSource{
		resource: ResourceTarget{TargetType: "fallback", TargetID: "target-2", Exists: true},
	}
	registrations := map[string]ResourceTargetSource{"typed": typed}
	source, err := NewResourceTargetSourceMux(fallback, registrations)
	if err != nil {
		t.Fatalf("NewResourceTargetSourceMux returned error: %v", err)
	}

	registrations["typed"] = fallback
	delete(registrations, "typed")

	resource, err := source.LoadStepUpResourceTarget(context.Background(), "typed", "target-1")
	if err != nil {
		t.Fatalf("typed lookup returned error: %v", err)
	}
	if resource.TargetType != "typed" || typed.calls != 1 || fallback.calls != 0 {
		t.Fatalf("typed result/calls = %#v/%d/%d", resource, typed.calls, fallback.calls)
	}

	resource, err = source.LoadStepUpResourceTarget(context.Background(), "unknown", "target-2")
	if err != nil {
		t.Fatalf("fallback lookup returned error: %v", err)
	}
	if resource.TargetType != "fallback" || typed.calls != 1 || fallback.calls != 1 {
		t.Fatalf("fallback result/calls = %#v/%d/%d", resource, typed.calls, fallback.calls)
	}
}

func TestResourceTargetSourceMuxWithoutFallbackReturnsUnownedUnknownType(t *testing.T) {
	t.Parallel()

	typed := &recordingResourceTargetSource{
		resource: ResourceTarget{TargetType: "typed", TargetID: "target-1", Exists: true},
	}
	source, err := NewResourceTargetSourceMux(nil, map[string]ResourceTargetSource{"typed": typed})
	if err != nil {
		t.Fatalf("NewResourceTargetSourceMux returned error: %v", err)
	}

	resource, err := source.LoadStepUpResourceTarget(context.Background(), "unknown", "target-2")
	if err != nil {
		t.Fatalf("unknown lookup returned error: %v", err)
	}
	if resource != (ResourceTarget{}) {
		t.Fatalf("resource = %#v, want zero unowned result", resource)
	}
	if typed.calls != 0 {
		t.Fatalf("typed source calls = %d, want 0", typed.calls)
	}
}

func TestResourceTargetSourceMuxRejectsInvalidTypedRegistrations(t *testing.T) {
	t.Parallel()

	valid := &recordingResourceTargetSource{}
	for _, test := range []struct {
		name  string
		typed map[string]ResourceTargetSource
	}{
		{name: "blank key", typed: map[string]ResourceTargetSource{"": valid}},
		{name: "whitespace key", typed: map[string]ResourceTargetSource{" ": valid}},
		{name: "nil source", typed: map[string]ResourceTargetSource{"typed": nil}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewResourceTargetSourceMux(nil, test.typed); err == nil {
				t.Fatal("NewResourceTargetSourceMux returned nil error")
			}
		})
	}
}

func TestResourceTargetSourceMuxPreservesSourceErrors(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("typed unavailable")
	typed := &recordingResourceTargetSource{err: wantErr}
	source, err := NewResourceTargetSourceMux(nil, map[string]ResourceTargetSource{"typed": typed})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := source.LoadStepUpResourceTarget(context.Background(), "typed", "target-1"); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if typed.calls != 1 {
		t.Fatalf("typed source calls = %d, want 1", typed.calls)
	}
}

type recordingResourceTargetSource struct {
	calls    int
	lastType string
	lastID   string
	resource ResourceTarget
	err      error
}

func (source *recordingResourceTargetSource) LoadStepUpResourceTarget(
	_ context.Context,
	targetType string,
	targetID string,
) (ResourceTarget, error) {
	source.calls++
	source.lastType = targetType
	source.lastID = targetID
	return source.resource, source.err
}
