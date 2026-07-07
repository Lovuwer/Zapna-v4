package api

type ErrorEnvelope struct {
	Code          string         `json:"code"`
	MessageKey    string         `json:"message_key"`
	CorrelationID string         `json:"correlation_id"`
	Details       map[string]any `json:"details"`
}
