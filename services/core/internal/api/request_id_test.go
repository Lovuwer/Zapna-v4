package api

import "testing"

func TestResolveRequestIDAcceptsOnlyUUIDs(t *testing.T) {
	valid := "11111111-1111-4111-8111-111111111111"
	resolved, accepted := ResolveRequestID(valid)
	if !accepted || resolved != valid {
		t.Fatalf("valid request id resolved = %q accepted = %t", resolved, accepted)
	}
	if generated := "01a005b4-4c2d-7f2f-8fbc-9810a89be008"; !IsUUID(generated) {
		t.Fatalf("server-issued UUIDv7 %q must be accepted", generated)
	}

	for _, supplied := range []string{"", "not-a-uuid", "+919876543210", "11111111-1111-1111-1111-111111111111"} {
		resolved, accepted = ResolveRequestID(supplied)
		if accepted {
			t.Fatalf("request id %q must not be accepted", supplied)
		}
		if !IsUUID(resolved) {
			t.Fatalf("generated replacement %q is not a UUID", resolved)
		}
		if resolved == supplied {
			t.Fatalf("invalid request id %q was not replaced", supplied)
		}
	}
}

func TestResolveTraceparentPropagatesOrGeneratesTrace(t *testing.T) {
	existing := "00-11111111111111111111111111111111-1111111111111111-01"
	resolved, generated := ResolveTraceparent(existing)
	if generated || resolved != existing {
		t.Fatalf("traceparent resolved = %q generated = %t, want propagated", resolved, generated)
	}

	resolved, generated = ResolveTraceparent("")
	if !generated {
		t.Fatalf("absent traceparent must generate a trace")
	}
	if !IsTraceparent(resolved) {
		t.Fatalf("generated traceparent %q is invalid", resolved)
	}
}
