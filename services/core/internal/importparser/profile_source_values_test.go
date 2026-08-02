package importparser

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/uploads"
)

func TestPersistedSourceColumnKeysMatchWorkerPersistence(t *testing.T) {
	keys := persistedSourceColumnKeys([]string{"column_2", "column_2", "", "column_4", "column_4"})
	want := []string{"column_2", "column_2_2", "column_3", "column_4", "column_5"}
	if len(keys) != len(want) {
		t.Fatalf("keys = %#v, want %#v", keys, want)
	}
	for index := range want {
		if keys[index] != want[index] {
			t.Fatalf("keys[%d] = %q, want %q (all=%#v)", index, keys[index], want[index], keys)
		}
	}
}

func TestPersistedSourceColumnKeysTrimGoUnicodeWhitespace(t *testing.T) {
	keys := persistedSourceColumnKeys([]string{"\tRice\u00a0", "\u1680Price\u3000"})
	want := []string{"Rice", "Price"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys = %#v, want %#v", keys, want)
	}
}

func TestProfileSourceColumnLayoutRejectsInconsistentRows(t *testing.T) {
	first, ok := persistedSourceColumnLayout([]byte(`["Item","Price"]`))
	if !ok {
		t.Fatal("first source-column layout rejected")
	}
	second, ok := persistedSourceColumnLayout([]byte(`["Item","Cost"]`))
	if !ok {
		t.Fatal("second source-column layout rejected")
	}
	if slices.Equal(first, second) {
		t.Fatalf("inconsistent source-column layouts considered equal: %#v/%#v", first, second)
	}
}

func TestProfileSourceValuesResolveOnlyRequestedCanonicalColumns(t *testing.T) {
	scope := uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID}
	valuesJSON := []byte(`{"column:2":"Coffee","column:4":"12.50"}`)
	values, stagedRowID, ok := resolveProfileSourceValuesRow(
		profileSourceUUID(parseTestTenantID), profileSourceUUID(parseTestStoreID), profileSourceUUID(parseTestOutletID),
		profileSourceUUID(parseTestRunID), profileSourceUUID("66666666-6666-4666-8666-666666666661"),
		valuesJSON, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", string(RowStateStaged), scope, parseTestRunID, []string{"column:2", "column:4"},
	)
	if !ok || stagedRowID != "66666666-6666-4666-8666-666666666661" {
		t.Fatalf("resolved = %#v/%q/%v", values, stagedRowID, ok)
	}
	if len(values) != 2 || values["column:2"] != "Coffee" || values["column:4"] != "12.50" {
		t.Fatalf("source subset = %#v", values)
	}
	encoded, err := json.Marshal(ProfileSourceValues{StagedRowID: stagedRowID, SourceValues: values})
	if err != nil || string(encoded) == "" {
		t.Fatalf("marshal source subset: %v/%s", err, encoded)
	}
	if string(encoded) == string(valuesJSON) {
		t.Fatalf("source projection was serialized without its row identity: %s", encoded)
	}
}

func TestProfileSourceValuesRejectDuplicateStagedRows(t *testing.T) {
	seen := make(map[string]struct{})
	result, ok := appendProfileSourceValues(nil, seen, "66666666-6666-4666-8666-666666666661", map[string]string{"column:1": "Tea"})
	if !ok || len(result) != 1 {
		t.Fatalf("first staged row append = %#v/%v", result, ok)
	}
	result, ok = appendProfileSourceValues(result, seen, "66666666-6666-4666-8666-666666666661", map[string]string{"column:1": "Coffee"})
	if ok || result != nil {
		t.Fatalf("duplicate staged row accepted: %#v/%v", result, ok)
	}
}

func TestProfileSourceValuesFailClosedForMalformedOrMismatchedRows(t *testing.T) {
	scope := uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID}
	base := func() (map[string]string, string, bool) {
		return resolveProfileSourceValuesRow(
			profileSourceUUID(parseTestTenantID), profileSourceUUID(parseTestStoreID), profileSourceUUID(parseTestOutletID),
			profileSourceUUID(parseTestRunID), profileSourceUUID("66666666-6666-4666-8666-666666666661"),
			[]byte(`{"column:1":"Tea"}`), "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			string(RowStateStaged), scope, parseTestRunID, []string{"column:1"},
		)
	}
	tests := []struct {
		name   string
		mutate func(*profileSourceRowFixture)
	}{
		{name: "wrong tenant", mutate: func(f *profileSourceRowFixture) { f.tenant = profileSourceUUID("88888888-8888-4888-8888-888888888888") }},
		{name: "wrong parent", mutate: func(f *profileSourceRowFixture) {
			f.parseRun = profileSourceUUID("88888888-8888-4888-8888-888888888888")
		}},
		{name: "wrong state", mutate: func(f *profileSourceRowFixture) { f.state = string(RowStateIgnoredBlank) }},
		{name: "malformed source-values JSON", mutate: func(f *profileSourceRowFixture) { f.values = []byte(`{"not":"an object"}`) }},
		{name: "malformed source value", mutate: func(f *profileSourceRowFixture) { f.values = []byte(`{"column:1":3}`) }},
		{name: "malformed layout digest", mutate: func(f *profileSourceRowFixture) { f.digest = "not-a-digest" }},
		{name: "missing requested value", mutate: func(f *profileSourceRowFixture) {
			f.values = []byte(`{"column:2":"Coffee"}`)
			f.refs = []string{"column:1"}
		}},
		{name: "out of range column", mutate: func(f *profileSourceRowFixture) { f.refs = []string{"column:3"} }},
		{name: "non canonical column", mutate: func(f *profileSourceRowFixture) { f.refs = []string{"column:01"} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := profileSourceRowFixture{
				tenant: profileSourceUUID(parseTestTenantID), store: profileSourceUUID(parseTestStoreID), outlet: profileSourceUUID(parseTestOutletID),
				parseRun: profileSourceUUID(parseTestRunID), staged: profileSourceUUID("66666666-6666-4666-8666-666666666661"),
				values: []byte(`{"column:1":"Tea"}`), digest: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", state: string(RowStateStaged), refs: []string{"column:1"},
			}
			test.mutate(&fixture)
			values, stagedRowID, ok := resolveProfileSourceValuesRow(
				fixture.tenant, fixture.store, fixture.outlet, fixture.parseRun, fixture.staged,
				fixture.values, fixture.digest, fixture.state, scope, parseTestRunID, fixture.refs,
			)
			if ok || stagedRowID != "" || values != nil {
				t.Fatalf("malformed row resolved: %#v/%q/%v", values, stagedRowID, ok)
			}
		})
	}
	if values, stagedRowID, ok := base(); !ok || values["column:1"] != "Tea" || stagedRowID == "" {
		t.Fatalf("valid baseline rejected: %#v/%q/%v", values, stagedRowID, ok)
	}
}

func TestBindProfileSourceValuesRequiresCallerTransactionAndCanonicalScope(t *testing.T) {
	scope := uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID}
	if _, err := BindProfileSourceValues(context.Background(), nil, scope); !errors.Is(err, ErrProfileSourceValuesConfiguration) {
		t.Fatalf("nil transaction error = %v", err)
	}
}

func TestProfileSourceValuesReadHonorsCancellation(t *testing.T) {
	scope := uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID}
	session := &ProfileSourceValuesSession{tx: profileSourceTxStub{}, scope: scope}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := session.Read(ctx, ProfileSourceValuesQuery{ParseRunID: parseTestRunID, SourceRefs: []string{"column:1"}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read error = %v", err)
	}
}

type profileSourceRowFixture struct {
	tenant, store, outlet, parseRun, staged pgtype.UUID
	values                                  []byte
	digest                                  string
	state                                   string
	refs                                    []string
}

func profileSourceUUID(value string) pgtype.UUID { return parseRunUUID(value) }

type profileSourceTxStub struct{}

func (profileSourceTxStub) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (profileSourceTxStub) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (profileSourceTxStub) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }
func (profileSourceTxStub) Commit(context.Context) error                            { return nil }
func (profileSourceTxStub) Rollback(context.Context) error                          { return nil }
