package authstepup

import (
	"encoding/json"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
)

func authSuccessEnvelope(body any, requestID string) api.SuccessEnvelope {
	data := map[string]any{}
	if body != nil {
		encoded, err := json.Marshal(body)
		if err == nil {
			_ = json.Unmarshal(encoded, &data)
		}
	}
	return api.NewSuccessEnvelope(data, requestID, apiversioning.DefaultAPIVersion, time.Now().UTC())
}
