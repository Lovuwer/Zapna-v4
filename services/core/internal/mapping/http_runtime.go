package mapping

import "net/http"

// RuntimeHTTPHandlers is the V2-050 transport projection of the existing
// mapping HTTP handlers. Keeping the product handler as the single embedded
// implementation prevents a second mapping service or alternate DTO layer.
type RuntimeHTTPHandlers struct {
	*HTTPHandlers
}

func NewRuntimeHTTPHandlers(config HTTPHandlerConfig) *RuntimeHTTPHandlers {
	return &RuntimeHTTPHandlers{HTTPHandlers: NewHTTPHandlers(config)}
}

// Handler returns the one registered handler for a V2-035 operation. Unknown
// operation IDs return nil so startup composition can fail closed.
func (handlers *RuntimeHTTPHandlers) Handler(operationID string) http.HandlerFunc {
	if handlers == nil || handlers.HTTPHandlers == nil {
		return nil
	}
	switch operationID {
	case "createMappingRun":
		return handlers.CreateRun
	case "getMappingRun":
		return handlers.ReadRun
	case "listMappingSuggestions":
		return handlers.ListSuggestions
	case "reviewMappingSuggestion":
		return handlers.DecideSuggestion
	case "createMappingProfile":
		return handlers.CreateProfile
	case "activateMappingProfile":
		return handlers.ActivateProfile
	case "revokeMappingProfile":
		return handlers.RevokeProfile
	case "getMappingProfile":
		return handlers.ReadProfile
	case "internalGetMappingRun":
		return handlers.InternalWorkerRun
	case "internalGetMappingProfile":
		return handlers.InternalProfile
	default:
		return nil
	}
}
