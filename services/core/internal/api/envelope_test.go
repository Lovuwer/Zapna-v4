package api

import (
	"testing"
	"time"
)

func TestSuccessEnvelopeWrapsSingleResourceWithRequestMetadata(t *testing.T) {
	servedAt := time.Date(2026, 6, 13, 0, 0, 0, 0, time.UTC)
	envelope := NewSuccessEnvelope(
		map[string]any{"build_sha": "abc1234"},
		"11111111-1111-4111-8111-111111111111",
		"v1",
		servedAt,
	)

	if envelope.Data["build_sha"] != "abc1234" {
		t.Fatalf("data = %#v, want wrapped build_sha", envelope.Data)
	}
	if envelope.Meta.RequestID != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("meta.request_id = %q", envelope.Meta.RequestID)
	}
	if envelope.Meta.ServedAt != "2026-06-13T00:00:00.000Z" {
		t.Fatalf("meta.served_at = %q", envelope.Meta.ServedAt)
	}
	if envelope.Meta.APIVersion != "v1" {
		t.Fatalf("meta.api_version = %q", envelope.Meta.APIVersion)
	}
}

func TestListEnvelopeWrapsPaginationAndFilterHash(t *testing.T) {
	servedAt := time.Date(2026, 6, 13, 0, 0, 0, 0, time.UTC)
	envelope := NewListEnvelope(
		[]map[string]any{{"id": "11111111-1111-4111-8111-111111111111"}},
		PageMetadata{Limit: 25, NextCursor: "", HasMore: false, Sort: "-created_at,id"},
		"11111111-1111-4111-8111-111111111111",
		"v1",
		servedAt,
		"sha256:filters",
	)

	if len(envelope.Data) != 1 {
		t.Fatalf("data length = %d, want 1", len(envelope.Data))
	}
	if envelope.Page.Limit != 25 || envelope.Page.Sort != "-created_at,id" {
		t.Fatalf("page metadata = %#v", envelope.Page)
	}
	if envelope.Meta.FilterHash != "sha256:filters" {
		t.Fatalf("meta.filter_hash = %q", envelope.Meta.FilterHash)
	}
}
