package orderroot

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/orderlifecycle"
)

func TestInterfaceHasExactMethodSet(t *testing.T) {
	t.Parallel()

	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	errorType := reflect.TypeOf((*error)(nil)).Elem()
	want := map[string]struct {
		command reflect.Type
		result  reflect.Type
	}{
		"GetCart":               {reflect.TypeOf(GetCartQuery{}), reflect.TypeOf(Cart{})},
		"SetCartLine":           {reflect.TypeOf(SetCartLineCommand{}), reflect.TypeOf(CartMutationResult{})},
		"ReconcileCart":         {reflect.TypeOf(ReconcileCartCommand{}), reflect.TypeOf(CartMutationResult{})},
		"PreviewCheckout":       {reflect.TypeOf(PreviewCheckoutCommand{}), reflect.TypeOf(QuoteMutationResult{})},
		"PaymentMethods":        {reflect.TypeOf(PaymentMethodsQuery{}), reflect.TypeOf(PaymentMethods{})},
		"AdmitOrder":            {reflect.TypeOf(AdmitOrderCommand{}), reflect.TypeOf(AdmitOrderResult{})},
		"GetOrder":              {reflect.TypeOf(GetOrderQuery{}), reflect.TypeOf(Order{})},
		"ListOrders":            {reflect.TypeOf(ListOrdersQuery{}), reflect.TypeOf(OrderPage{})},
		"CancelOrder":           {reflect.TypeOf(CancelOrderCommand{}), reflect.TypeOf(OrderMutationResult{})},
		"Reorder":               {reflect.TypeOf(ReorderCommand{}), reflect.TypeOf(CartMutationResult{})},
		"ApplyPaymentFact":      {reflect.TypeOf(ApplyPaymentFactCommand{}), reflect.TypeOf(OrderMutationResult{})},
		"ApplyFulfilmentFact":   {reflect.TypeOf(ApplyFulfilmentFactCommand{}), reflect.TypeOf(OrderMutationResult{})},
		"ExpireAwaitingPayment": {reflect.TypeOf(ExpireAwaitingPaymentCommand{}), reflect.TypeOf(ExpiryBatchResult{})},
		"DispatchOutbox":        {reflect.TypeOf(DispatchOutboxCommand{}), reflect.TypeOf(OutboxBatchResult{})},
	}

	contract := reflect.TypeOf((*Interface)(nil)).Elem()
	if contract.NumMethod() != len(want) {
		t.Fatalf("Interface has %d methods, want %d", contract.NumMethod(), len(want))
	}
	for name, signature := range want {
		method, ok := contract.MethodByName(name)
		if !ok {
			t.Errorf("Interface is missing %s", name)
			continue
		}
		if method.Type.NumIn() != 2 || method.Type.In(0) != contextType || method.Type.In(1) != signature.command {
			t.Errorf("%s inputs = %s, want (context.Context, %s)", name, method.Type, signature.command)
		}
		if method.Type.NumOut() != 2 || method.Type.Out(0) != signature.result || method.Type.Out(1) != errorType {
			t.Errorf("%s outputs = %s, want (%s, error)", name, method.Type, signature.result)
		}
	}
}

func TestInterfaceExportsNoTransactionTypes(t *testing.T) {
	t.Parallel()

	forbidden := map[string]bool{
		reflect.TypeOf((*db.Tx)(nil)).Elem().PkgPath():  true,
		reflect.TypeOf((*pgx.Tx)(nil)).Elem().PkgPath(): true,
	}
	contract := reflect.TypeOf((*Interface)(nil)).Elem()
	for i := 0; i < contract.NumMethod(); i++ {
		method := contract.Method(i)
		seen := map[reflect.Type]bool{}
		for n := 0; n < method.Type.NumIn(); n++ {
			assertNoStorageType(t, method.Name, method.Type.In(n), forbidden, seen)
		}
		for n := 0; n < method.Type.NumOut(); n++ {
			assertNoStorageType(t, method.Name, method.Type.Out(n), forbidden, seen)
		}
	}
}

func TestContractGetOrderAudienceOneOfAndExactScope(t *testing.T) {
	t.Parallel()

	trusted := Scope{
		TenantID: "00000000-0000-4000-8000-000000000068",
		StoreID:  "00000000-0000-4000-8000-000000000069",
		OutletID: "00000000-0000-4000-8000-000000000070",
	}
	order := Order{
		ID:         "00000000-0000-4000-8000-000000000077",
		CustomerID: "00000000-0000-4000-8000-000000000071",
		StoreID:    trusted.StoreID,
		OutletID:   trusted.OutletID,
	}
	tests := []struct {
		name    string
		query   GetOrderQuery
		order   Order
		allowed bool
	}{
		{"customer", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted, CustomerID: order.CustomerID}, OrderID: order.ID}, order, true},
		{"operator", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted}, OrderID: order.ID, Operator: true}, order, true},
		{"service", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted}, OrderID: order.ID, Service: true}, order, true},
		{"zero mode", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted}, OrderID: order.ID}, order, false},
		{"customer plus operator", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted, CustomerID: order.CustomerID}, OrderID: order.ID, Operator: true}, order, false},
		{"operator plus service", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted}, OrderID: order.ID, Operator: true, Service: true}, order, false},
		{"missing tenant", GetOrderQuery{CustomerScope: CustomerScope{Scope: Scope{StoreID: trusted.StoreID, OutletID: trusted.OutletID}}, OrderID: order.ID, Service: true}, order, false},
		{"missing store", GetOrderQuery{CustomerScope: CustomerScope{Scope: Scope{TenantID: trusted.TenantID, OutletID: trusted.OutletID}}, OrderID: order.ID, Service: true}, order, false},
		{"missing outlet", GetOrderQuery{CustomerScope: CustomerScope{Scope: Scope{TenantID: trusted.TenantID, StoreID: trusted.StoreID}}, OrderID: order.ID, Service: true}, order, false},
		{"cross customer", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted, CustomerID: "00000000-0000-4000-8000-000000000099"}, OrderID: order.ID}, order, false},
		{"cross outlet", GetOrderQuery{CustomerScope: CustomerScope{Scope: Scope{TenantID: trusted.TenantID, StoreID: trusted.StoreID, OutletID: "00000000-0000-4000-8000-000000000099"}}, OrderID: order.ID, Service: true}, order, false},
		{"cross store", GetOrderQuery{CustomerScope: CustomerScope{Scope: Scope{TenantID: trusted.TenantID, StoreID: "00000000-0000-4000-8000-000000000099", OutletID: trusted.OutletID}}, OrderID: order.ID, Operator: true}, order, false},
		{"wrong order", GetOrderQuery{CustomerScope: CustomerScope{Scope: trusted}, OrderID: "00000000-0000-4000-8000-000000000099", Service: true}, order, false},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := expectedGetOrderAccess(tt.query, tt.order); got != tt.allowed {
				t.Fatalf("expectedGetOrderAccess() = %t, want %t", got, tt.allowed)
			}
		})
	}
}

func TestContractInternalFactCommandsHaveOneNestedMetadataAuthority(t *testing.T) {
	t.Parallel()

	meta := orderlifecycle.FactMetadata{FactID: "fact-v2-068-001"}
	payment := ApplyPaymentFactCommand{Fact: orderlifecycle.PaymentCommand{Meta: meta}}
	picking := ApplyFulfilmentFactCommand{Picking: &orderlifecycle.PickingCommand{Meta: meta}}
	fulfilment := ApplyFulfilmentFactCommand{Fulfilment: &orderlifecycle.FulfilmentCommand{Meta: meta}}
	both := ApplyFulfilmentFactCommand{Picking: picking.Picking, Fulfilment: fulfilment.Fulfilment}

	for _, tt := range []struct {
		name  string
		value any
		want  int
	}{
		{"payment", payment, 1},
		{"picking", picking, 1},
		{"fulfilment", fulfilment, 1},
		{"missing fulfilment payload", ApplyFulfilmentFactCommand{}, 0},
		{"multiple fulfilment payloads", both, 2},
	} {
		if got := populatedMetadataCount(reflect.ValueOf(tt.value)); got != tt.want {
			t.Errorf("%s metadata count = %d, want %d", tt.name, got, tt.want)
		}
	}

	for _, command := range []reflect.Type{reflect.TypeOf(payment), reflect.TypeOf(picking)} {
		for _, forbidden := range []string{"FactID", "Producer", "SourceAggregateID", "SourceVersion", "ExpectedOrderVersion", "OccurredAt", "VerifiedAt", "ReasonCode"} {
			if _, ok := command.FieldByName(forbidden); ok {
				t.Errorf("%s duplicates authoritative metadata field %s", command.Name(), forbidden)
			}
		}
	}
}

func assertNoStorageType(t *testing.T, method string, typ reflect.Type, forbidden map[string]bool, seen map[reflect.Type]bool) {
	t.Helper()
	if typ == nil || seen[typ] {
		return
	}
	seen[typ] = true
	if forbidden[typ.PkgPath()] {
		t.Errorf("%s exposes forbidden type %s", method, typ)
	}
	name := strings.ToLower(typ.Name())
	if typ.Kind() == reflect.Interface && typ.PkgPath() == "github.com/zapna/core/internal/orderroot" &&
		(strings.Contains(name, "repository") || strings.Contains(name, "locktoken") || strings.Contains(name, "transaction")) {
		t.Errorf("%s exposes storage interface %s", method, typ)
	}
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		assertNoStorageType(t, method, typ.Elem(), forbidden, seen)
	case reflect.Map:
		assertNoStorageType(t, method, typ.Key(), forbidden, seen)
		assertNoStorageType(t, method, typ.Elem(), forbidden, seen)
	case reflect.Struct:
		for i := 0; i < typ.NumField(); i++ {
			assertNoStorageType(t, method, typ.Field(i).Type, forbidden, seen)
		}
	case reflect.Interface:
		for i := 0; i < typ.NumMethod(); i++ {
			assertNoStorageType(t, method, typ.Method(i).Type, forbidden, seen)
		}
	case reflect.Func:
		for i := 0; i < typ.NumIn(); i++ {
			assertNoStorageType(t, method, typ.In(i), forbidden, seen)
		}
		for i := 0; i < typ.NumOut(); i++ {
			assertNoStorageType(t, method, typ.Out(i), forbidden, seen)
		}
	}
}

func expectedGetOrderAccess(query GetOrderQuery, order Order) bool {
	if query.TenantID == "" || query.StoreID == "" || query.OutletID == "" || query.OrderID == "" {
		return false
	}
	audiences := 0
	if query.CustomerID != "" {
		audiences++
	}
	if query.Operator {
		audiences++
	}
	if query.Service {
		audiences++
	}
	if audiences != 1 || query.OrderID != order.ID || query.StoreID != order.StoreID || query.OutletID != order.OutletID {
		return false
	}
	return query.CustomerID == "" || query.CustomerID == order.CustomerID
}

func populatedMetadataCount(value reflect.Value) int {
	if !value.IsValid() {
		return 0
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return 0
		}
		return populatedMetadataCount(value.Elem())
	}
	if value.Type() == reflect.TypeOf(orderlifecycle.FactMetadata{}) {
		if value.IsZero() {
			return 0
		}
		return 1
	}
	if value.Kind() != reflect.Struct {
		return 0
	}
	count := 0
	for i := 0; i < value.NumField(); i++ {
		count += populatedMetadataCount(value.Field(i))
	}
	return count
}
