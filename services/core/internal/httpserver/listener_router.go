package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
)

const listenerCombinedCompatibility = "combined"

// listenerRouter keeps one registration implementation while materializing
// separate public and private route inventories. Routes absent from the
// committed registry fail closed and are not registered on either listener.
type listenerRouter struct {
	*chi.Mux
	listener string
	records  map[string]api.RouteRecord
}

func newListenerRouter(listener string, records map[string]api.RouteRecord) *listenerRouter {
	return &listenerRouter{Mux: chi.NewRouter(), listener: listener, records: records}
}

func (r *listenerRouter) Get(pattern string, handler http.HandlerFunc) {
	r.register(http.MethodGet, pattern, handler)
}

func (r *listenerRouter) Post(pattern string, handler http.HandlerFunc) {
	r.register(http.MethodPost, pattern, handler)
}

func (r *listenerRouter) Put(pattern string, handler http.HandlerFunc) {
	r.register(http.MethodPut, pattern, handler)
}

func (r *listenerRouter) Patch(pattern string, handler http.HandlerFunc) {
	r.register(http.MethodPatch, pattern, handler)
}

func (r *listenerRouter) Delete(pattern string, handler http.HandlerFunc) {
	r.register(http.MethodDelete, pattern, handler)
}

func (r *listenerRouter) register(method string, pattern string, handler http.HandlerFunc) {
	record, ok := r.records[routeKey(method, pattern)]
	if !ok || !listenerIncludesRoute(r.listener, record) {
		return
	}
	r.Mux.MethodFunc(method, pattern, handler)
}

func listenerIncludesRoute(listener string, record api.RouteRecord) bool {
	switch listener {
	case api.ListenerPublic:
		return !record.Internal
	case api.ListenerInternal:
		return record.Internal || (record.Method == http.MethodGet && (record.Path == "/health" || record.Path == "/v1/version"))
	case listenerCombinedCompatibility:
		return true
	default:
		return false
	}
}
