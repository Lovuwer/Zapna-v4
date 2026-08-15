package catalogimport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/zapna/core/internal/api"
)

// catalogImportReplayKind identifies mutation response projections whose
// public envelope bytes are sealed by the product store for HTTP replay.
// Product callers without this request-scoped marker retain raw domain JSON.
type catalogImportReplayKind uint8

const (
	catalogImportReplayNone catalogImportReplayKind = iota
	catalogImportReplayCreate
	catalogImportReplayValidate
	catalogImportReplayDecision
	catalogImportReplayReviewBatch
	catalogImportReplayIdentityBinding
	catalogImportReplayApprove
	catalogImportReplayApply
	catalogImportReplayRepair
)

// catalogImportReplayState is request-scoped. It is deliberately carried in
// context rather than added to product result values: domain callers and
// existing persistence contracts must continue to receive the same typed
// values, while the HTTP adapter still needs to project replay metadata.
type catalogImportReplayState struct {
	replayed   bool
	storedBody []byte
	kind       catalogImportReplayKind
	meta       api.ResponseMeta
}

type catalogImportReplayContextKey struct{}

func withCatalogImportReplayState(
	ctx context.Context,
	kind catalogImportReplayKind,
	meta api.ResponseMeta,
) (context.Context, *catalogImportReplayState) {
	state := &catalogImportReplayState{kind: kind, meta: meta}
	return context.WithValue(ctx, catalogImportReplayContextKey{}, state), state
}

func catalogImportReplayStateFrom(ctx context.Context) *catalogImportReplayState {
	if ctx == nil {
		return nil
	}
	state, _ := ctx.Value(catalogImportReplayContextKey{}).(*catalogImportReplayState)
	return state
}

func markCatalogImportReplayed(ctx context.Context) {
	if state := catalogImportReplayStateFrom(ctx); state != nil {
		state.replayed = true
	}
}

func catalogImportReplayBody(ctx context.Context) []byte {
	if state := catalogImportReplayStateFrom(ctx); state != nil {
		return bytes.Clone(state.storedBody)
	}
	return nil
}

// decodeCatalogImportStoredResponse decodes the durable response body used by
// the idempotency store. Apply and repair HTTP calls persist an envelope, so
// their product replay validators decode only the data member. Non-HTTP
// product callers continue to persist and decode the original raw value.
func decodeCatalogImportStoredResponse(ctx context.Context, body []byte, target any) error {
	state := catalogImportReplayStateFrom(ctx)
	if state == nil || state.kind == catalogImportReplayNone {
		return decodeCatalogImportJSON(body, target)
	}
	var envelope struct {
		Data json.RawMessage  `json:"data"`
		Meta api.ResponseMeta `json:"meta"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&envelope); err != nil || len(envelope.Data) == 0 || envelope.Meta.APIVersion == "" || envelope.Meta.SchemaVersion == "" {
		return fmt.Errorf("catalog import replay envelope: %w", err)
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("catalog import replay envelope has trailing data")
	}
	return decodeCatalogImportReplayData(state.kind, envelope.Data, target)
}

func decodeCatalogImportReplayData(kind catalogImportReplayKind, data []byte, target any) error {
	switch kind {
	case catalogImportReplayCreate, catalogImportReplayValidate:
		var wire importRunWire
		if err := json.Unmarshal(data, &wire); err != nil {
			return err
		}
		value, ok := target.(*ImportRun)
		if !ok {
			return fmt.Errorf("catalog import run replay target %T", target)
		}
		*value = ImportRun{
			ImportRunID: wire.ImportRunID, State: wire.State, Version: wire.Version,
			PreviewHash: wire.PreviewHash, ApprovedDecisionSetHash: wire.ApprovedDecisionSetHash,
			IdentityBindingSetHash: wire.IdentityBindingSetHash,
		}
		return nil
	case catalogImportReplayDecision:
		var wire decisionWire
		if err := json.Unmarshal(data, &wire); err != nil {
			return err
		}
		value, ok := target.(*DecisionResult)
		if !ok {
			return fmt.Errorf("catalog import decision replay target %T", target)
		}
		*value = DecisionResult{Decision: wire.Decision, RowVersion: wire.RowVersion, RunVersion: wire.RunVersion, ApprovedDecisionSetHash: wire.ApprovedDecisionSetHash}
		return nil
	case catalogImportReplayApprove:
		var wire approvalWire
		if err := json.Unmarshal(data, &wire); err != nil {
			return err
		}
		value, ok := target.(*ApprovalResult)
		if !ok {
			return fmt.Errorf("catalog import approval replay target %T", target)
		}
		*value = ApprovalResult{ImportRunID: wire.ImportRunID, ApplyLedgerID: wire.ApplyLedgerID, State: wire.State, RunVersion: wire.RunVersion}
		return nil
	default:
		return json.Unmarshal(data, target)
	}
}

func decodeCatalogImportJSON(body []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("catalog import replay has trailing data")
	}
	return nil
}

// encodeCatalogImportStoredResponse seals the exact public HTTP envelope for
// every catalog-import mutation when invoked through the transport. Product
// callers without the marker retain the historical raw durable body.
func encodeCatalogImportStoredResponse(ctx context.Context, value any) ([]byte, error) {
	state := catalogImportReplayStateFrom(ctx)
	if state == nil || state.kind == catalogImportReplayNone {
		return json.Marshal(value)
	}
	var data json.RawMessage
	var err error
	switch typed := value.(type) {
	case ImportRun:
		data, err = json.Marshal(importRunWireFromCreate(typed))
	case DecisionResult:
		data, err = json.Marshal(decisionWire{Decision: typed.Decision, RowVersion: typed.RowVersion, RunVersion: typed.RunVersion, ApprovedDecisionSetHash: typed.ApprovedDecisionSetHash})
	case CatalogIdentityBindingResult:
		data, err = json.Marshal(typed)
	case ApprovalResult:
		data, err = json.Marshal(approvalWire{ImportRunID: typed.ImportRunID, ApplyLedgerID: typed.ApplyLedgerID, State: typed.State, RunVersion: typed.RunVersion})
	case json.RawMessage:
		data = bytes.Clone(typed)
	case ApplyImportResponse:
		data, err = json.Marshal(typed)
	case *ApplyImportResponse:
		data, err = json.Marshal(typed)
	default:
		data, err = json.Marshal(value)
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("catalog import response data is empty")
	}
	body, err := json.Marshal(struct {
		Data json.RawMessage  `json:"data"`
		Meta api.ResponseMeta `json:"meta"`
	}{Data: data, Meta: state.meta})
	if err == nil && len(state.storedBody) == 0 {
		state.storedBody = bytes.Clone(body)
	}
	return body, err
}
