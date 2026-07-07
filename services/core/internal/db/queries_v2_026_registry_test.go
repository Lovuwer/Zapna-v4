package db

import (
	"context"
	"testing"
)

func TestRegistryQueryRejectsBlankLookupInputs(t *testing.T) {
	queries := New(nil)

	if _, err := queries.GetAuthStepUpAction(context.Background(), ""); err == nil {
		t.Fatalf("GetAuthStepUpAction accepted blank action key")
	}
	if _, err := queries.ListAuthStepUpActionsByRoutePattern(context.Background(), ""); err == nil {
		t.Fatalf("ListAuthStepUpActionsByRoutePattern accepted blank route pattern")
	}
}
