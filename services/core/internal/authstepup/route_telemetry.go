package authstepup

import "context"

type RouteTelemetryIdentity struct {
	TenantID  string
	ActorID   string
	ActorType string
}

type RouteTelemetryRecorder func(RouteTelemetryIdentity)

type routeTelemetryRecorderContextKey struct{}

func ContextWithRouteTelemetryRecorder(ctx context.Context, recorder RouteTelemetryRecorder) context.Context {
	if recorder == nil {
		return ctx
	}
	return context.WithValue(ctx, routeTelemetryRecorderContextKey{}, recorder)
}

func RecordRouteTelemetryIdentity(ctx context.Context, identity RouteTelemetryIdentity) {
	recorder, ok := ctx.Value(routeTelemetryRecorderContextKey{}).(RouteTelemetryRecorder)
	if !ok || recorder == nil {
		return
	}
	recorder(identity)
}
