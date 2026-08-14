package api

import (
	"net/http"
	"testing"

	"github.com/zapna/core/internal/buildinfo"
)

func TestPhase1FulfilmentWindowRoutesExposeOnlyTemplateConfigurationAndCustomerRead(t *testing.T) {
	records := RuntimeRouteRecords(buildinfo.Info{})
	byOperation := make(map[string]RouteRecord, len(records))
	for _, record := range records {
		byOperation[record.OperationID] = record
	}

	list := byOperation["listOperatorFulfilmentWindowTemplates"]
	if list.Method != http.MethodGet ||
		list.Path != "/v1/operator/fulfilment-window-templates" ||
		list.Capability != "fulfilment_windows.operator.read" ||
		list.ObjectPredicate != PredicateOperatorTenantMembershipRoute ||
		list.IdempotencyScope != "" {
		t.Fatalf("operator list route = %#v", list)
	}

	create := byOperation["createOperatorFulfilmentWindowTemplate"]
	if create.Method != http.MethodPost ||
		create.Path != "/v1/operator/fulfilment-window-templates" ||
		create.Capability != "fulfilment_windows.owner.configure" ||
		create.ObjectPredicate != PredicateOperatorTenantMembershipRoute ||
		create.IdempotencyScope != "operator.fulfilment_window_templates.create" ||
		create.IdempotencyStrategy != IdempotencyStrategyStoredResponse {
		t.Fatalf("operator create route = %#v", create)
	}

	for _, forbidden := range []string{
		"listOperatorFulfilmentWindows",
		"closeOperatorFulfilmentWindow",
		"listCustomerPickupWindows",
	} {
		if _, exists := byOperation[forbidden]; exists {
			t.Fatalf("deferred operation %q is published", forbidden)
		}
	}
}
