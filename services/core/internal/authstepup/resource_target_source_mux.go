package authstepup

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

type resourceTargetSourceMux struct {
	fallback ResourceTargetSource
	typed    map[string]ResourceTargetSource
}

func NewResourceTargetSourceMux(
	fallback ResourceTargetSource,
	typed map[string]ResourceTargetSource,
) (ResourceTargetSource, error) {
	cloned := make(map[string]ResourceTargetSource, len(typed))
	for targetType, source := range typed {
		if strings.TrimSpace(targetType) == "" {
			return nil, fmt.Errorf("resource target source type is required")
		}
		if interfaceValueIsNil(source) {
			return nil, fmt.Errorf("resource target source for %q is required", targetType)
		}
		cloned[targetType] = source
	}
	return &resourceTargetSourceMux{
		fallback: fallback,
		typed:    cloned,
	}, nil
}

func (mux *resourceTargetSourceMux) LoadStepUpResourceTarget(
	ctx context.Context,
	targetType string,
	targetID string,
) (ResourceTarget, error) {
	if mux == nil {
		return ResourceTarget{}, nil
	}
	if source := mux.typed[targetType]; !interfaceValueIsNil(source) {
		return source.LoadStepUpResourceTarget(ctx, targetType, targetID)
	}
	if interfaceValueIsNil(mux.fallback) {
		return ResourceTarget{}, nil
	}
	return mux.fallback.LoadStepUpResourceTarget(ctx, targetType, targetID)
}

func interfaceValueIsNil(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
