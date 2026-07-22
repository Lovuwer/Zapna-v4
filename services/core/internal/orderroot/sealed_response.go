package orderroot

import (
	"bytes"
	"encoding/json"
	"errors"
)

func SealMutationResponse(status int, envelope any) (SealedResponse, error) {
	if status < 100 || status > 599 {
		return SealedResponse{}, errors.New("invalid HTTP status")
	}
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(true)
	if err := encoder.Encode(envelope); err != nil {
		return SealedResponse{}, err
	}
	body := bytes.Clone(buf.Bytes())
	if len(bytes.TrimSpace(body)) == 0 || !json.Valid(bytes.TrimSpace(body)) {
		return SealedResponse{}, errors.New("invalid response JSON")
	}
	return SealedResponse{StatusCode: status, body: body}, nil
}
