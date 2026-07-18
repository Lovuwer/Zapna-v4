package uploads

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploadcontract"
)

type storedResponseCompleter interface {
	CompleteStoredResponse(context.Context, idempotency.StoredResponseCompletion) error
}

func completeSafeMetadataResponse(ctx context.Context, completer storedResponseCompleter, requestID string, metadata SafeMetadata) error {
	body, err := encodeJSONLine(uploadEnvelope[uploadcontract.SafeMetadata]{
		Data: safeMetadataWire(metadata),
		Meta: uploadResponseMeta(requestID),
	})
	if err != nil {
		return err
	}
	return completeStoredResponseIfPresent(ctx, completer, http.StatusOK, body)
}

func completeUploadProblemResponse(ctx context.Context, completer storedResponseCompleter, requestID string, code string) error {
	problem := api.NewProblem(code, requestID, nil, nil)
	body, err := encodeJSONLine(problem)
	if err != nil {
		return err
	}
	return completeStoredResponseIfPresent(ctx, completer, problem.Status, body)
}

func completeStoredResponseIfPresent(ctx context.Context, completer storedResponseCompleter, status int, body []byte) error {
	completion, ok := idempotency.StoredResponseCompletionFromContext(ctx, status, body)
	if !ok {
		return nil
	}
	if completer == nil {
		return ErrUploadConfiguration
	}
	if err := completer.CompleteStoredResponse(ctx, completion); err != nil {
		return err
	}
	return idempotency.PrepareStoredResponseCompletion(ctx, completion)
}

func encodeJSONLine(value any) ([]byte, error) {
	var body bytes.Buffer
	err := json.NewEncoder(&body).Encode(value)
	return body.Bytes(), err
}
