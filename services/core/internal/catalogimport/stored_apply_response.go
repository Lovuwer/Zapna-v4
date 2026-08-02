package catalogimport

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

func decodeStrictStoredApplyResponse(body []byte) (ApplyImportResponse, error) {
	if len(body) == 0 {
		return ApplyImportResponse{}, ErrImportRunStateCorrupt
	}
	var response ApplyImportResponse
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&response); err != nil {
		return ApplyImportResponse{}, ErrImportRunStateCorrupt
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return ApplyImportResponse{}, ErrImportRunStateCorrupt
	}
	return response, nil
}
