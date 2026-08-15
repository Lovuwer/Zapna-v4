package catalogimport

import (
	"errors"

	"github.com/zapna/core/internal/api"
)

func safeValidationDiagnostic(err error) (string, string, bool) {
	var validation ValidationError
	if !errors.As(err, &validation) {
		return "", "", false
	}
	meta, ok := api.AllowlistedValidationMeta(api.ValidationDiagnostic{
		Field:      validation.Field,
		ReasonCode: validation.ReasonCode,
	})
	if !ok {
		return "", "", false
	}
	return meta["field"].(string), meta["reason_code"].(string), true
}
