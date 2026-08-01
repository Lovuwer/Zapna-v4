package catalogimport

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/zapna/core/internal/catalog"
)

func TestCatalogIdentityBindingCanonicalHashIsStableAndBindsEveryIdentityFact(t *testing.T) {
	scope := identityBindingTestScope()
	binding := identityBindingTestFixture()
	first, err := ComputeCatalogIdentityBindingHash(scope, binding)
	if err != nil {
		t.Fatal(err)
	}
	if !validSHA256Digest(first) {
		t.Fatalf("binding hash = %q, want canonical sha256", first)
	}

	binding.BindingHash = first
	second, err := ComputeCatalogIdentityBindingHash(scope, binding)
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Fatalf("hash includes its own value: %q != %q", second, first)
	}

	mutate := func(name string, mutate func(*CatalogIdentityBinding)) {
		t.Helper()
		candidate := identityBindingTestFixture()
		mutate(&candidate)
		got, hashErr := ComputeCatalogIdentityBindingHash(scope, candidate)
		if hashErr != nil {
			t.Fatalf("%s: %v", name, hashErr)
		}
		if got == first {
			t.Errorf("%s did not change binding hash", name)
		}
	}
	mutate("import run", func(v *CatalogIdentityBinding) { v.ImportRunID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" })
	mutate("decision", func(v *CatalogIdentityBinding) { v.DecisionID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" })
	mutate("approved row", func(v *CatalogIdentityBinding) { v.ApprovedRowHash = testDigest("e") })
	mutate("resolver", func(v *CatalogIdentityBinding) { v.ResolverVersion = "resolver.v2" })
	mutate("category", func(v *CatalogIdentityBinding) { v.Category.ExpectedStateHash = testDigest("c") })
	mutate("product", func(v *CatalogIdentityBinding) { v.Product.ExpectedStateHash = testDigest("f") })
	mutate("listing", func(v *CatalogIdentityBinding) { v.Listing.ExpectedVersion++ })
	mutate("stock", func(v *CatalogIdentityBinding) { v.Stock.ExpectedStateHash = testDigest("d") })
}

func TestCatalogIdentityBindingSetHashSortsRowsAndDefensivelyCopies(t *testing.T) {
	scope := identityBindingTestScope()
	first := identityBindingTestFixture()
	second := identityBindingTestFixture()
	second.BindingID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	second.DecisionID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	second.StagedRowID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	second.BindingVersion = 2
	secondHash, err := ComputeCatalogIdentityBindingHash(scope, second)
	if err != nil {
		t.Fatal(err)
	}
	second.BindingHash = secondHash
	firstHash, err := ComputeCatalogIdentityBindingHash(scope, first)
	if err != nil {
		t.Fatal(err)
	}
	first.BindingHash = firstHash

	left := []CatalogIdentityBinding{first, second}
	right := []CatalogIdentityBinding{second, first}
	leftHash, err := ComputeCatalogIdentityBindingSetHash(scope, first.ImportRunID, 9, left)
	if err != nil {
		t.Fatal(err)
	}
	rightHash, err := ComputeCatalogIdentityBindingSetHash(scope, first.ImportRunID, 9, right)
	if err != nil {
		t.Fatal(err)
	}
	if leftHash != rightHash {
		t.Fatalf("set order changed hash: %q != %q", leftHash, rightHash)
	}

	cloned := CloneCatalogIdentityBindings(left)
	cloned[0].Category.EntityID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	if left[0].Category.EntityID == cloned[0].Category.EntityID {
		t.Fatal("binding clone aliases nested entity values")
	}
	left[0].BindingHash = "sha256:" + strings.Repeat("f", 64)
	if cloned[0].BindingHash == left[0].BindingHash {
		t.Fatal("binding clone aliases scalar values")
	}
}

func TestCatalogIdentityBindingSetHashBindsPersistedRunVersion(t *testing.T) {
	scope := identityBindingTestScope()
	binding := identityBindingTestFixture()
	hash, err := ComputeCatalogIdentityBindingHash(scope, binding)
	if err != nil {
		t.Fatal(err)
	}
	binding.BindingHash = hash
	before, err := ComputeCatalogIdentityBindingSetHash(scope, binding.ImportRunID, 4, []CatalogIdentityBinding{binding})
	if err != nil {
		t.Fatal(err)
	}
	after, err := ComputeCatalogIdentityBindingSetHash(scope, binding.ImportRunID, 5, []CatalogIdentityBinding{binding})
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatal("set hash must bind the persisted run version")
	}
}

func TestCatalogIdentityBindingRejectsMalformedIdentityAndMatchingInputs(t *testing.T) {
	scope := identityBindingTestScope()
	base := identityBindingTestFixture()
	for name, mutate := range map[string]func(*CatalogIdentityBinding){
		"missing binding id":        func(v *CatalogIdentityBinding) { v.BindingID = "" },
		"missing approved row hash": func(v *CatalogIdentityBinding) { v.ApprovedRowHash = "" },
		"invalid disposition": func(v *CatalogIdentityBinding) {
			v.Category.Disposition = catalog.CatalogIdentityDisposition("auto_match")
		},
		"missing relationship": func(v *CatalogIdentityBinding) { v.Listing.ProductID = "" },
		"missing resolver":     func(v *CatalogIdentityBinding) { v.ResolverVersion = "" },
		"zero binding version": func(v *CatalogIdentityBinding) { v.BindingVersion = 0 },
		"missing binding hash": func(v *CatalogIdentityBinding) { v.BindingHash = "" },
		"create new requires uuid v4": func(v *CatalogIdentityBinding) {
			v.Category.Disposition = catalog.CatalogIdentityCreateNew
			v.Category.EntityID = "00000000-0000-1000-8000-000000000000"
			v.Category.ExpectedVersion = 0
			v.Category.RenameIntent = catalog.CatalogRenameNotApplicable
			v.Category.ApprovedName = ""
		},
	} {
		t.Run(name, func(t *testing.T) {
			candidate := base
			mutate(&candidate)
			if err := ValidateCatalogIdentityBinding(scope, candidate); !errors.Is(err, ErrCatalogIdentityBindingInvalid) && !errors.Is(err, ErrInvalidDomainValue) {
				t.Fatalf("validation error = %v, want identity-domain validation error", err)
			}
		})
	}

	if strings.Contains(strings.Join([]string{base.BindingID, base.ApprovedRowHash, base.ResolverVersion}, "\x00"), "barcode") {
		t.Fatal("identity binding fixture unexpectedly includes a matching field")
	}
}

func TestCatalogIdentityBindingHashNormalizesScopeUUIDCase(t *testing.T) {
	binding := identityBindingTestFixture()
	lower := identityBindingTestScope()
	upper := lower
	upper.TenantID = strings.ToUpper(upper.TenantID)
	upper.StoreID = strings.ToUpper(upper.StoreID)
	upper.OutletID = strings.ToUpper(upper.OutletID)
	lowerHash, err := ComputeCatalogIdentityBindingHash(lower, binding)
	if err != nil {
		t.Fatal(err)
	}
	upperHash, err := ComputeCatalogIdentityBindingHash(upper, binding)
	if err != nil {
		t.Fatal(err)
	}
	if lowerHash != upperHash {
		t.Fatalf("scope UUID casing changed identity hash: %q != %q", lowerHash, upperHash)
	}
}

func TestBindCatalogIdentity(t *testing.T) {
	denied := NewService(rejectingWorkflowStore{}, StaticGuards{ValidateEnabled: true})
	if _, err := denied.BindCatalogIdentity(context.Background(), identityBindingTestScope(), validBindCatalogIdentityCommand()); !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("denied binding error = %v, want capability denial", err)
	}

	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	result, err := service.BindCatalogIdentity(context.Background(), identityBindingTestScope(), validBindCatalogIdentityCommand())
	if err != nil {
		t.Fatal(err)
	}
	if result.RunVersion != 8 || store.identityBinding.CanonicalRequestHash == "" || !validSHA256Digest(store.identityBinding.CanonicalRequestHash) {
		t.Fatalf("binding command/result = %#v, stored=%#v", result, store.identityBinding)
	}
	if store.identityBinding.IdempotencyKey != "binding-key" || store.identityBinding.Selections.BindingRowID != identityBindingTestFixture().StagedRowID {
		t.Fatalf("normalized binding command = %#v", store.identityBinding)
	}
}

func TestCatalogIdentityBindingService(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{ValidateEnabled: true})
	_, err := service.BindCatalogIdentity(context.Background(), identityBindingTestScope(), validBindCatalogIdentityCommand())
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("binding capability error = %v", err)
	}
}

func TestCatalogIdentityBindingReplay(t *testing.T) {
	command := validBindCatalogIdentityCommand()
	first, err := catalogIdentityBindingRequestHash(identityBindingTestScope(), command)
	if err != nil {
		t.Fatal(err)
	}
	second, err := catalogIdentityBindingRequestHash(identityBindingTestScope(), command)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || !validSHA256Digest(first) {
		t.Fatalf("request hash is not stable: %q != %q", first, second)
	}
}

func TestBindCatalogIdentityConcurrent(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{ValidateEnabled: true})
	const workers = 8
	errs := make(chan error, workers)
	var group sync.WaitGroup
	group.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer group.Done()
			_, err := service.BindCatalogIdentity(context.Background(), identityBindingTestScope(), validBindCatalogIdentityCommand())
			errs <- err
		}()
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if !errors.Is(err, ErrCapabilityRequired) {
			t.Fatalf("concurrent binding error = %v", err)
		}
	}
}

func validBindCatalogIdentityCommand() BindCatalogIdentityCommand {
	return BindCatalogIdentityCommand{
		ImportRunID:        identityBindingTestFixture().ImportRunID,
		DecisionID:         identityBindingTestFixture().DecisionID,
		ExpectedRunVersion: 7,
		ExpectedRowVersion: 4,
		IdempotencyKey:     "binding-key",
		Selections:         identityBindingSelectionsFixture(),
	}
}

func identityBindingSelectionsFixture() catalog.CatalogRowIdentityRequest {
	fixture := identityBindingTestFixture()
	return catalog.CatalogRowIdentityRequest{
		BindingRowID: fixture.StagedRowID,
		Category: catalog.CatalogEntityIdentityRequest{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: fixture.Category.EntityID,
			RenameIntent: catalog.CatalogRenamePreserve,
		},
		Product: catalog.CatalogEntityIdentityRequest{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: fixture.Product.EntityID,
			RenameIntent: catalog.CatalogRenamePreserve,
		},
		Listing: catalog.CatalogEntityIdentityRequest{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: fixture.Listing.EntityID,
			ExpectedVersion: fixture.Listing.ExpectedVersion, RenameIntent: catalog.CatalogRenameNotApplicable,
		},
		Stock: catalog.CatalogEntityIdentityRequest{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: fixture.Stock.EntityID,
			ExpectedVersion: fixture.Stock.ExpectedVersion, RenameIntent: catalog.CatalogRenameNotApplicable,
		},
	}
}

func identityBindingTestScope() Scope {
	return Scope{
		TenantID:  "11111111-1111-4111-8111-111111111111",
		StoreID:   "22222222-2222-4222-8222-222222222222",
		OutletID:  "33333333-3333-4333-8333-333333333333",
		RequestID: "44444444-4444-4444-8444-444444444444",
		ActorID:   "member:test",
	}
}

func identityBindingTestFixture() CatalogIdentityBinding {
	state := testDigest("a")
	return CatalogIdentityBinding{
		BindingID:       "55555555-5555-4555-8555-555555555555",
		ImportRunID:     "66666666-6666-4666-8666-666666666666",
		DecisionID:      "77777777-7777-4777-8777-777777777777",
		StagedRowID:     "88888888-8888-4888-8888-888888888888",
		DecisionVersion: 4,
		ApprovedRowHash: testDigest("b"),
		Category: CatalogEntityBinding{
			Disposition:       catalog.CatalogIdentityExisting,
			EntityID:          "99999999-9999-4999-8999-999999999999",
			ExpectedStateHash: state,
			RenameIntent:      catalog.CatalogRenamePreserve,
			ApprovedName:      "Produce",
		},
		Product: CatalogEntityBinding{
			Disposition:       catalog.CatalogIdentityExisting,
			EntityID:          "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			ExpectedStateHash: state,
			RenameIntent:      catalog.CatalogRenamePreserve,
			ApprovedName:      "Apples",
		},
		Listing: CatalogEntityBinding{
			Disposition:       catalog.CatalogIdentityExisting,
			EntityID:          "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			ExpectedStateHash: state,
			ExpectedVersion:   7,
			ProductID:         "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			CategoryID:        "99999999-9999-4999-8999-999999999999",
			RenameIntent:      catalog.CatalogRenameNotApplicable,
		},
		Stock: CatalogEntityBinding{
			Disposition:       catalog.CatalogIdentityExisting,
			EntityID:          "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
			ExpectedStateHash: state,
			ExpectedVersion:   5,
			ListingID:         "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			RenameIntent:      catalog.CatalogRenameNotApplicable,
		},
		ResolverVersion: "zapna.catalog.identity-resolver.v1",
		BindingVersion:  1,
	}
}
