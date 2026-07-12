package uploads

import (
	"strings"

	"github.com/google/uuid"
)

// validateUploadRequestContext is the single identity-and-scope validation
// boundary shared by upload read services. Route authentication must resolve
// these values server-side before a store transaction begins.
func validateUploadRequestContext(request UploadRequestContext, uploadID string) error {
	if !request.Scope.Complete() {
		return ErrUploadConfiguration
	}
	for _, value := range []string{request.ActorType, request.ActorID, request.RequestID, uploadID} {
		if value == "" || value != strings.TrimSpace(value) {
			return ErrUploadConfiguration
		}
	}
	for _, value := range []string{request.ActorID, request.RequestID, uploadID} {
		if _, err := uuid.Parse(value); err != nil {
			return ErrUploadConfiguration
		}
	}
	return nil
}
