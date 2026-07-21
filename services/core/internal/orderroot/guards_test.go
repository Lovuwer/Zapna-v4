package orderroot

import (
	"reflect"
	"testing"
)

func TestGuardsDefaultFalse(t *testing.T) {
	t.Parallel()

	guards := Guards{}
	typ := reflect.TypeOf(guards)
	value := reflect.ValueOf(guards)
	want := []string{"Cart", "CheckoutPreview", "OrderAdmission", "COD", "PayAtPickup", "Razorpay"}
	if typ.NumField() != len(want) {
		t.Fatalf("Guards has %d fields, want %d", typ.NumField(), len(want))
	}
	for i, name := range want {
		field := typ.Field(i)
		if field.Name != name || field.Type.Kind() != reflect.Bool {
			t.Errorf("Guards field %d = %s %s, want %s bool", i, field.Name, field.Type, name)
		}
		if value.Field(i).Bool() {
			t.Errorf("Guards.%s defaults true", name)
		}
	}
}
