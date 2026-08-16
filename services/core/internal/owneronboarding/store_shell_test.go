package owneronboarding

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

type recordingStoreShellReader struct {
	query  StoreShellQuery
	result StoreShell
	err    error
}

func (r *recordingStoreShellReader) ReadStoreShell(
	_ context.Context,
	query StoreShellQuery,
) (StoreShell, error) {
	r.query = query
	return r.result, r.err
}

func TestStoreShellHTTPReadUsesAuthenticatedScope(t *testing.T) {
	reader := &recordingStoreShellReader{result: StoreShell{
		OwnerActorID: "10000000-0000-4000-8000-000000000011",
		TenantID:     "10000000-0000-4000-8000-000000000012",
		StoreID:      "10000000-0000-4000-8000-000000000013",
		OutletID:     "10000000-0000-4000-8000-000000000014",
		Name:         "Pilot supermarket",
		Status:       "setup",
	}}
	now := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	auditWriter := &audit.MemoryWriter{}
	handler := NewStoreShellHTTPHandler(
		reader,
		func(*http.Request) (StoreShellQuery, error) {
			return StoreShellQuery{
				OwnerActorID: reader.result.OwnerActorID,
				TenantID:     reader.result.TenantID,
			}, nil
		},
		auditWriter,
		func() time.Time { return now },
	)
	request := httptest.NewRequest(http.MethodGet, "/v1/owner/store-shell", nil)
	request.Header.Set("X-Request-ID", "10000000-0000-4000-8000-000000000014")
	response := httptest.NewRecorder()

	handler.Read(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if reader.query.OwnerActorID != reader.result.OwnerActorID ||
		reader.query.TenantID != reader.result.TenantID ||
		reader.query.RequestID != "10000000-0000-4000-8000-000000000014" {
		t.Fatalf("query = %#v", reader.query)
	}
	var body storeShellEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.OwnerActorID != reader.result.OwnerActorID ||
		body.Data.TenantID != reader.result.TenantID ||
		body.Data.StoreID != reader.result.StoreID ||
		body.Data.OutletID != reader.result.OutletID ||
		body.Data.Name != reader.result.Name ||
		body.Data.Status != reader.result.Status {
		t.Fatalf("body = %#v", body)
	}
	if len(auditWriter.Entries) != 1 {
		t.Fatalf("audit entries = %#v", auditWriter.Entries)
	}
	entry := auditWriter.Entries[0]
	if entry.Action != "owner.store_shell.read" ||
		entry.TenantID != reader.result.TenantID ||
		entry.ActorID != reader.result.OwnerActorID ||
		entry.TargetID != reader.result.StoreID ||
		entry.RequestID != "10000000-0000-4000-8000-000000000014" ||
		entry.Decision != "allow" {
		t.Fatalf("audit entry = %#v", entry)
	}
}

func TestOperatorWorkspaceHTTPReadUsesAuthenticatedTenantMemberScope(t *testing.T) {
	reader := &recordingStoreShellReader{result: StoreShell{
		OwnerActorID: "10000000-0000-4000-8000-000000000021",
		TenantID:     "10000000-0000-4000-8000-000000000022",
		StoreID:      "10000000-0000-4000-8000-000000000023",
		OutletID:     "10000000-0000-4000-8000-000000000024",
		Name:         "Pilot supermarket",
		Status:       "active",
	}}
	now := time.Date(2026, 8, 10, 1, 0, 0, 0, time.UTC)
	auditWriter := &audit.MemoryWriter{}
	handler := NewStoreShellHTTPHandler(
		reader,
		func(*http.Request) (StoreShellQuery, error) {
			return StoreShellQuery{
				OwnerActorID: reader.result.OwnerActorID,
				TenantID:     reader.result.TenantID,
			}, nil
		},
		auditWriter,
		func() time.Time { return now },
	)
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/workspace", nil)
	request.Header.Set("X-Request-ID", "10000000-0000-4000-8000-000000000025")
	response := httptest.NewRecorder()

	handler.ReadOperatorWorkspace(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	var body operatorWorkspaceEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.ActorID != reader.result.OwnerActorID ||
		body.Data.TenantID != reader.result.TenantID ||
		body.Data.StoreID != reader.result.StoreID ||
		body.Data.OutletID != reader.result.OutletID {
		t.Fatalf("body = %#v", body)
	}
	if len(auditWriter.Entries) != 1 ||
		auditWriter.Entries[0].Capability != "commercial.configuration.read" ||
		auditWriter.Entries[0].Action != "operator.workspace.read" ||
		auditWriter.Entries[0].ActorID != reader.result.OwnerActorID {
		t.Fatalf("audit entries = %#v", auditWriter.Entries)
	}
}

func TestStoreShellHTTPReadFailsClosed(t *testing.T) {
	for name, test := range map[string]struct {
		reader     *recordingStoreShellReader
		wantStatus int
		wantCode   string
	}{
		"not found": {
			reader:     &recordingStoreShellReader{err: ErrStoreShellNotFound},
			wantStatus: http.StatusNotFound,
			wantCode:   "object.not_found",
		},
		"dependency unavailable": {
			reader:     &recordingStoreShellReader{err: ErrStoreShellUnavailable},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "system.dependency_unready",
		},
	} {
		t.Run(name, func(t *testing.T) {
			handler := NewStoreShellHTTPHandler(
				test.reader,
				func(*http.Request) (StoreShellQuery, error) {
					return StoreShellQuery{
						OwnerActorID: "10000000-0000-4000-8000-000000000011",
						TenantID:     "10000000-0000-4000-8000-000000000012",
					}, nil
				},
				&audit.MemoryWriter{},
				time.Now,
			)
			response := httptest.NewRecorder()
			handler.Read(response, httptest.NewRequest(http.MethodGet, "/v1/owner/store-shell", nil))
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
			}
			var problem struct {
				Code string `json:"code"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
				t.Fatal(err)
			}
			if problem.Code != test.wantCode {
				t.Fatalf("problem code = %q", problem.Code)
			}
		})
	}
}

func TestStoreShellHTTPReadFailsClosedWhenAuditUnavailable(t *testing.T) {
	reader := &recordingStoreShellReader{result: StoreShell{
		OwnerActorID: "10000000-0000-4000-8000-000000000011",
		TenantID:     "10000000-0000-4000-8000-000000000012",
		StoreID:      "10000000-0000-4000-8000-000000000013",
		OutletID:     "10000000-0000-4000-8000-000000000014",
		Name:         "Pilot supermarket",
		Status:       "setup",
	}}
	handler := NewStoreShellHTTPHandler(
		reader,
		func(*http.Request) (StoreShellQuery, error) {
			return StoreShellQuery{
				OwnerActorID: reader.result.OwnerActorID,
				TenantID:     reader.result.TenantID,
			}, nil
		},
		&audit.MemoryWriter{Err: errors.New("audit store unavailable")},
		time.Now,
	)
	request := httptest.NewRequest(http.MethodGet, "/v1/owner/store-shell", nil)
	request.Header.Set("X-Request-ID", "10000000-0000-4000-8000-000000000014")
	response := httptest.NewRecorder()

	handler.Read(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatal(err)
	}
	if problem.Code != "audit.write_unavailable" {
		t.Fatalf("problem code = %q", problem.Code)
	}
}
