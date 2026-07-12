package uploads

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
)

const uploadSupportResolveAction = "v2_029_upload_support_case_resolve"

type supportResolutionRequestIDKey struct{}

// WithSupportResolutionRequestID carries the server-issued request UUID into
// the fixed authz resolver interface. Client values are never stored here.
func WithSupportResolutionRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, supportResolutionRequestIDKey{}, strings.TrimSpace(requestID))
}

type ExactUploadSupportResolver struct {
	beginner coredb.Beginner
	audit    audit.TxWriter
	now      func() time.Time
}

func NewExactUploadSupportResolver(beginner coredb.Beginner) *ExactUploadSupportResolver {
	return &ExactUploadSupportResolver{
		beginner: beginner,
		audit:    audit.NewPostgresWriter(beginner),
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (resolver *ExactUploadSupportResolver) ResolveExactUploadSupportAuthority(
	ctx context.Context,
	actorID string,
	caseID string,
	uploadID string,
) (Scope, error) {
	requestID, _ := ctx.Value(supportResolutionRequestIDKey{}).(string)
	if resolver == nil || resolver.beginner == nil || resolver.audit == nil || resolver.now == nil ||
		!validSupportResolutionUUID(actorID) || !validSupportResolutionUUID(caseID) ||
		!validSupportResolutionUUID(uploadID) || !validSupportResolutionUUID(requestID) {
		return Scope{}, authz.ErrExactUploadSupportAuthorityDenied
	}

	var scope Scope
	denied := false
	err := coredb.WithPlatformGlobal(ctx, resolver.beginner, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    uploadSupportResolveAction,
		RequestID: requestID,
		ActorID:   actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.NewV2029Queries(tx)
		if err := queries.SetV2029UploadSupportResolveContext(ctx, coredb.SetV2029UploadSupportResolveContextParams{
			CaseID: caseID, UploadID: uploadID,
		}); err != nil {
			return err
		}
		resolved, err := queries.ResolveV2029UploadSupportCase(ctx, coredb.ResolveV2029UploadSupportCaseParams{
			CaseID: caseID, UploadID: uploadID, ActorID: actorID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			denied = true
			return resolver.writeResolutionAudit(ctx, tx, actorID, requestID, caseID, uploadID, false)
		}
		if err != nil {
			return err
		}
		scope = Scope{TenantID: resolved.TenantID, StoreID: resolved.StoreID, OutletID: resolved.OutletID}
		if !scope.Complete() || resolved.UploadID != uploadID {
			return authz.ErrExactUploadSupportAuthorityDenied
		}
		return resolver.writeResolutionAudit(ctx, tx, actorID, requestID, caseID, uploadID, true)
	})
	if err != nil || denied || !scope.Complete() {
		return Scope{}, authz.ErrExactUploadSupportAuthorityDenied
	}
	return scope, nil
}

func (resolver *ExactUploadSupportResolver) writeResolutionAudit(
	ctx context.Context,
	tx coredb.Tx,
	actorID string,
	requestID string,
	caseID string,
	uploadID string,
	allowed bool,
) error {
	decision := "deny"
	reason := "hidden"
	if allowed {
		decision = "allow"
		reason = "exact_binding_verified"
	}
	return audit.RequiredWriteTx(ctx, resolver.audit, tx, audit.Entry{
		TenantID:          coredb.PlatformTenantID,
		RequestID:         requestID,
		ActorType:         "platform_member",
		ActorID:           actorID,
		Capability:        "upload.metadata_read",
		Action:            "authorization.exact_upload_support_case.resolved",
		TargetType:        "upload_support_authority",
		TargetID:          audit.HashValue("upload_support_authority", caseID+"\x00"+uploadID),
		Decision:          decision,
		Reason:            reason,
		SafeDiff:          map[string]any{"authz_outcome": decision, "response_shape_code": "object.not_found"},
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         resolver.now().UTC(),
		OperationID:       "getUploadMetadata",
		HighRiskAbortable: true,
	})
}

func validSupportResolutionUUID(value string) bool {
	if value == "" || value != strings.TrimSpace(value) {
		return false
	}
	_, err := uuid.Parse(value)
	return err == nil
}

var _ authz.ExactUploadSupportAuthorityResolver = (*ExactUploadSupportResolver)(nil)
