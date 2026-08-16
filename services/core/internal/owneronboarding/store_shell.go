package owneronboarding

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
)

var (
	ErrStoreShellNotFound    = errors.New("owner store shell not found")
	ErrStoreShellUnavailable = errors.New("owner store shell unavailable")
)

type StoreShellQuery struct {
	TenantID     string
	OwnerActorID string
	RequestID    string
}

type StoreShell struct {
	OwnerActorID string
	TenantID     string
	StoreID      string
	OutletID     string
	Name         string
	Status       string
}

type StoreShellReader interface {
	ReadStoreShell(context.Context, StoreShellQuery) (StoreShell, error)
}

type StoreShellScopeResolver func(*http.Request) (StoreShellQuery, error)

type StoreShellHTTPHandler struct {
	reader       StoreShellReader
	resolveScope StoreShellScopeResolver
	auditWriter  audit.Writer
	now          func() time.Time
}

type storeShellData struct {
	OwnerActorID string `json:"owner_actor_id"`
	TenantID     string `json:"tenant_id"`
	StoreID      string `json:"store_id"`
	OutletID     string `json:"outlet_id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
}

type storeShellEnvelope struct {
	Data storeShellData   `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type operatorWorkspaceData struct {
	ActorID  string `json:"actor_id"`
	TenantID string `json:"tenant_id"`
	StoreID  string `json:"store_id"`
	OutletID string `json:"outlet_id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
}

type operatorWorkspaceEnvelope struct {
	Data operatorWorkspaceData `json:"data"`
	Meta api.ResponseMeta      `json:"meta"`
}

func NewStoreShellHTTPHandler(
	reader StoreShellReader,
	resolveScope StoreShellScopeResolver,
	auditWriter audit.Writer,
	now func() time.Time,
) StoreShellHTTPHandler {
	if now == nil {
		now = time.Now
	}
	return StoreShellHTTPHandler{
		reader:       reader,
		resolveScope: resolveScope,
		auditWriter:  auditWriter,
		now:          now,
	}
}

func (h StoreShellHTTPHandler) Read(w http.ResponseWriter, r *http.Request) {
	requestID := ownerSignupRequestID(r)
	if h.reader == nil || h.resolveScope == nil {
		writeStoreShellProblem(w, requestID, "system.dependency_unready")
		return
	}
	query, err := h.resolveScope(r)
	if err != nil {
		writeStoreShellProblem(w, requestID, storeShellProblemCode(err))
		return
	}
	query.RequestID = requestID
	shell, err := h.reader.ReadStoreShell(r.Context(), query)
	if err != nil {
		writeStoreShellProblem(w, requestID, storeShellProblemCode(err))
		return
	}
	if err := audit.RequiredWrite(r.Context(), h.auditWriter, audit.Entry{
		TenantID:          shell.TenantID,
		RequestID:         requestID,
		ActorType:         "tenant_member",
		ActorID:           shell.OwnerActorID,
		Capability:        "operator.owner",
		Action:            "owner.store_shell.read",
		TargetType:        "supermarket_store",
		TargetID:          shell.StoreID,
		Decision:          "allow",
		Reason:            "authenticated_owner_read",
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         h.now().UTC(),
		OperationID:       "getInitialOwnerStoreShell",
		HighRiskAbortable: true,
		SafeDiff: map[string]any{
			"store_status": shell.Status,
		},
	}); err != nil {
		writeStoreShellProblem(w, requestID, "audit.write_unavailable")
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(storeShellEnvelope{
		Data: storeShellData{
			OwnerActorID: shell.OwnerActorID,
			TenantID:     shell.TenantID,
			StoreID:      shell.StoreID,
			OutletID:     shell.OutletID,
			Name:         shell.Name,
			Status:       shell.Status,
		},
		Meta: api.ResponseMeta{
			RequestID:     requestID,
			ServedAt:      h.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func (h StoreShellHTTPHandler) ReadOperatorWorkspace(w http.ResponseWriter, r *http.Request) {
	requestID := ownerSignupRequestID(r)
	if h.reader == nil || h.resolveScope == nil {
		writeStoreShellProblem(w, requestID, "system.dependency_unready")
		return
	}
	query, err := h.resolveScope(r)
	if err != nil {
		writeStoreShellProblem(w, requestID, storeShellProblemCode(err))
		return
	}
	query.RequestID = requestID
	shell, err := h.reader.ReadStoreShell(r.Context(), query)
	if err != nil {
		writeStoreShellProblem(w, requestID, storeShellProblemCode(err))
		return
	}
	if err := audit.RequiredWrite(r.Context(), h.auditWriter, audit.Entry{
		TenantID:          shell.TenantID,
		RequestID:         requestID,
		ActorType:         "tenant_member",
		ActorID:           shell.OwnerActorID,
		Capability:        "commercial.configuration.read",
		Action:            "operator.workspace.read",
		TargetType:        "operator_workspace",
		TargetID:          shell.StoreID,
		Decision:          "allow",
		Reason:            "authenticated_tenant_member_read",
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         h.now().UTC(),
		OperationID:       "getOperatorWorkspace",
		HighRiskAbortable: true,
		SafeDiff: map[string]any{
			"store_status": shell.Status,
		},
	}); err != nil {
		writeStoreShellProblem(w, requestID, "audit.write_unavailable")
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID: requestID, APIVersion: apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(operatorWorkspaceEnvelope{
		Data: operatorWorkspaceData{
			ActorID:  shell.OwnerActorID,
			TenantID: shell.TenantID,
			StoreID:  shell.StoreID,
			OutletID: shell.OutletID,
			Name:     shell.Name,
			Status:   shell.Status,
		},
		Meta: api.ResponseMeta{
			RequestID:     requestID,
			ServedAt:      h.now().UTC().Format(time.RFC3339Nano),
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		},
	})
}

func (s *PostgresStore) ReadStoreShell(ctx context.Context, query StoreShellQuery) (StoreShell, error) {
	if s == nil || s.db == nil ||
		uuid.Validate(strings.TrimSpace(query.TenantID)) != nil ||
		uuid.Validate(strings.TrimSpace(query.OwnerActorID)) != nil ||
		!safeOperatorReference(query.RequestID) {
		return StoreShell{}, ErrStoreShellUnavailable
	}
	shell := StoreShell{
		OwnerActorID: strings.TrimSpace(query.OwnerActorID),
		TenantID:     strings.TrimSpace(query.TenantID),
	}
	var storeCount int
	err := coredb.WithTenant(ctx, s.db, coredb.TenantContext{
		TenantID:  shell.TenantID,
		RequestID: query.RequestID,
		ActorID:   shell.OwnerActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				store.store_id::text,
				outlet.outlet_id::text,
				store.name,
				store.status,
				count(*) OVER ()
			FROM public.store AS store
			JOIN public.outlet AS outlet
			  ON outlet.tenant_id = store.tenant_id
			 AND outlet.store_id = store.store_id
			 AND outlet.status = store.status
			WHERE store.tenant_id = $1::uuid
			ORDER BY store.store_id, outlet.outlet_id
			LIMIT 1
		`, shell.TenantID).Scan(
			&shell.StoreID,
			&shell.OutletID,
			&shell.Name,
			&shell.Status,
			&storeCount,
		)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return StoreShell{}, ErrStoreShellNotFound
	}
	if err != nil || storeCount != 1 ||
		uuid.Validate(shell.StoreID) != nil ||
		uuid.Validate(shell.OutletID) != nil ||
		strings.TrimSpace(shell.Name) == "" ||
		!validStoreShellStatus(shell.Status) {
		return StoreShell{}, ErrStoreShellUnavailable
	}
	return shell, nil
}

func validStoreShellStatus(status string) bool {
	switch strings.TrimSpace(status) {
	case "setup", "active", "paused", "closed":
		return true
	default:
		return false
	}
}

func storeShellProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrStoreShellNotFound):
		return "object.not_found"
	case errors.Is(err, ErrStoreShellUnavailable):
		return "system.dependency_unready"
	default:
		return "system.internal"
	}
}

func writeStoreShellProblem(w http.ResponseWriter, requestID string, code string) {
	problem := api.NewProblem(code, requestID, nil, nil)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
