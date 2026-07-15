package tenantscope

import "testing"

func TestScopeRequiresCompleteTenantStoreOutletIdentity(t *testing.T) {
	complete := Scope{TenantID: "tenant-a", StoreID: "store-a", OutletID: "outlet-a"}
	if !complete.Complete() {
		t.Fatal("complete tenant/store/outlet scope was rejected")
	}

	for _, test := range []struct {
		name  string
		scope Scope
	}{
		{name: "missing tenant", scope: Scope{StoreID: "store-a", OutletID: "outlet-a"}},
		{name: "missing store", scope: Scope{TenantID: "tenant-a", OutletID: "outlet-a"}},
		{name: "missing outlet", scope: Scope{TenantID: "tenant-a", StoreID: "store-a"}},
		{name: "whitespace tenant", scope: Scope{TenantID: " ", StoreID: "store-a", OutletID: "outlet-a"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.scope.Complete() {
				t.Fatalf("Scope.Complete() = true for %#v", test.scope)
			}
		})
	}
}

func TestScopeMatchesEveryOperationalDimensionExactly(t *testing.T) {
	base := Scope{TenantID: "tenant-a", StoreID: "store-a", OutletID: "outlet-a"}
	if !base.Matches(base) {
		t.Fatal("identical complete scopes did not match")
	}

	for _, other := range []Scope{
		{TenantID: "tenant-b", StoreID: "store-a", OutletID: "outlet-a"},
		{TenantID: "tenant-a", StoreID: "store-b", OutletID: "outlet-a"},
		{TenantID: "tenant-a", StoreID: "store-a", OutletID: "outlet-b"},
		{},
	} {
		if base.Matches(other) {
			t.Fatalf("Scope.Matches(%#v) = true, want false", other)
		}
	}
}

func TestScopeCanonicalUUIDs(t *testing.T) {
	valid := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	if !valid.CanonicalUUIDs() {
		t.Fatal("canonical UUID scope rejected")
	}
	valid.TenantID = "tenant-not-a-uuid"
	if valid.CanonicalUUIDs() {
		t.Fatal("malformed tenant scope accepted")
	}
	valid.TenantID = "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA"
	if valid.CanonicalUUIDs() {
		t.Fatal("non-canonical uppercase tenant scope accepted")
	}
	valid.TenantID = "00000000-0000-0000-0000-000000000000"
	if valid.CanonicalUUIDs() {
		t.Fatal("reserved platform tenant scope accepted")
	}
}
