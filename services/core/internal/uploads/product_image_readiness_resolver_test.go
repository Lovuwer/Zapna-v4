package uploads

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestProductImageReadinessResolverReturnsCanonicalDecisionWithoutAudit(t *testing.T) {
	readyAt := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)
	record := readyUploadRecord(KindProductImage, readyAt)
	source := &memoryProductImageReadinessSource{
		records: map[string]uploadRecord{record.UploadID: record},
		variants: map[string][]ImageReadinessVariant{
			record.UploadID: {
				{Name: VariantDetail, Width: 1600, Height: 1200, SafePublicRef: "/media/detail.jpg"},
				{Name: VariantThumbnail, Width: 160, Height: 120, SafePublicRef: "/media/thumbnail.jpg"},
				{Name: VariantListing, Width: 800, Height: 600, SafePublicRef: "/media/listing.jpg"},
			},
		},
		guards: readinessImageGuards(true),
	}
	resolver := ProductImageReadinessResolver{source: source}

	got, err := resolver.Resolve(
		context.Background(),
		record.Scope,
		record.UploadID,
		ProductImageReadinessPurposeCatalogRead,
	)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.UploadID != record.UploadID || got.Scope != record.Scope || got.ReadyAt != readyAt ||
		got.ContentSHA256 != record.ContentSHA256 || len(got.Variants) != 3 {
		t.Fatalf("readiness = %#v", got)
	}
	for index, want := range []VariantName{VariantThumbnail, VariantListing, VariantDetail} {
		if got.Variants[index].Name != want {
			t.Fatalf("variant[%d] = %q, want %q", index, got.Variants[index].Name, want)
		}
	}
	if source.auditCalls != 0 {
		t.Fatalf("pure resolver wrote %d audits", source.auditCalls)
	}
	if source.commitCalls != 0 || source.rollbackCalls != 0 {
		t.Fatalf("resolver controlled caller transaction: commit=%d rollback=%d", source.commitCalls, source.rollbackCalls)
	}
}

func TestProductImageReadinessResolverFailsClosedForScopeGuardAndUnsafeVariants(t *testing.T) {
	readyAt := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)
	record := readyUploadRecord(KindProductImage, readyAt)
	tests := []struct {
		name     string
		scope    Scope
		guards   GuardSnapshot
		variants []ImageReadinessVariant
		want     error
	}{
		{
			name:     "wrong scope",
			scope:    Scope{TenantID: record.Scope.TenantID, StoreID: record.Scope.StoreID, OutletID: "99999999-9999-4999-8999-999999999999"},
			guards:   readinessImageGuards(true),
			variants: completeImageReadinessVariants(),
			want:     ErrUploadNotFound,
		},
		{
			name:     "guard unavailable",
			scope:    record.Scope,
			variants: completeImageReadinessVariants(),
			want:     ErrUploadDependency,
		},
		{
			name:   "unsafe public reference",
			scope:  record.Scope,
			guards: readinessImageGuards(true),
			variants: []ImageReadinessVariant{
				{Name: VariantThumbnail, Width: 160, Height: 120, SafePublicRef: "/media/thumbnail.jpg?signature=secret"},
				{Name: VariantListing, Width: 800, Height: 600, SafePublicRef: "/media/listing.jpg"},
				{Name: VariantDetail, Width: 1600, Height: 1200, SafePublicRef: "/media/detail.jpg"},
			},
			want: ErrUploadDependency,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := &memoryProductImageReadinessSource{
				records:  map[string]uploadRecord{record.UploadID: record},
				variants: map[string][]ImageReadinessVariant{record.UploadID: test.variants},
				guards:   test.guards,
			}
			_, err := (ProductImageReadinessResolver{source: source}).Resolve(
				context.Background(),
				test.scope,
				record.UploadID,
				ProductImageReadinessPurposeCatalogPublish,
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("Resolve error = %v, want %v", err, test.want)
			}
			if source.auditCalls != 0 {
				t.Fatalf("failed resolver wrote %d audits", source.auditCalls)
			}
		})
	}
}

func TestProductImageReadinessResolverRejectsUnknownPurposeAndPropagatesCancellation(t *testing.T) {
	record := readyUploadRecord(KindProductImage, time.Now().UTC())
	source := &memoryProductImageReadinessSource{
		records:  map[string]uploadRecord{record.UploadID: record},
		variants: map[string][]ImageReadinessVariant{record.UploadID: completeImageReadinessVariants()},
		guards:   readinessImageGuards(true),
	}
	resolver := ProductImageReadinessResolver{source: source}

	if _, err := resolver.Resolve(context.Background(), record.Scope, record.UploadID, "unknown"); !errors.Is(err, ErrUploadConfiguration) {
		t.Fatalf("unknown purpose error = %v, want configuration error", err)
	}
	if source.readCalls != 0 {
		t.Fatalf("unknown purpose performed %d reads", source.readCalls)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := resolver.Resolve(ctx, record.Scope, record.UploadID, ProductImageReadinessPurposeCatalogRead); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Resolve error = %v, want context.Canceled", err)
	}
	if source.readCalls != 0 {
		t.Fatalf("cancelled resolver performed %d reads", source.readCalls)
	}

	source.readErr = errors.New("private database failure")
	if _, err := resolver.Resolve(
		context.Background(),
		record.Scope,
		record.UploadID,
		ProductImageReadinessPurposeCatalogRead,
	); !errors.Is(err, ErrUploadDependency) || strings.Contains(err.Error(), "private database failure") {
		t.Fatalf("dependency error = %v, want bounded upload dependency", err)
	}
}

func TestProductImageReadinessResolverBatchIsBoundedOrderedAndNonRevealing(t *testing.T) {
	readyAt := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)
	first := readyUploadRecord(KindProductImage, readyAt)
	secondID := "88888888-8888-4888-8888-888888888888"
	second := first
	second.UploadID = secondID
	missingID := "99999999-9999-4999-8999-999999999999"
	source := &memoryProductImageReadinessSource{
		records: map[string]uploadRecord{first.UploadID: first, secondID: second},
		variants: map[string][]ImageReadinessVariant{
			first.UploadID: completeImageReadinessVariants(),
			secondID:       completeImageReadinessVariants()[:2],
		},
		guards: readinessImageGuards(true),
	}
	resolver := ProductImageReadinessResolver{source: source}

	results, err := resolver.ResolveBatch(
		context.Background(),
		first.Scope,
		[]string{first.UploadID, missingID, secondID},
		ProductImageReadinessPurposeCustomerList,
	)
	if err != nil {
		t.Fatalf("ResolveBatch: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("result count = %d, want 3", len(results))
	}
	if results[0].UploadID != first.UploadID || !results[0].Ready ||
		results[1].UploadID != missingID || results[1].Ready ||
		results[2].UploadID != secondID || results[2].Ready {
		t.Fatalf("ordered batch results = %#v", results)
	}
	if len(results[0].Variants) != 3 ||
		results[0].Variants[0].Name != VariantThumbnail ||
		results[0].Variants[1].Name != VariantListing ||
		results[0].Variants[2].Name != VariantDetail {
		t.Fatalf("ready batch result variants = %#v, want canonical image variants", results[0].Variants)
	}
	if len(results[1].Variants) != 0 || len(results[2].Variants) != 0 {
		t.Fatalf("unavailable batch results leaked variants: %#v / %#v", results[1], results[2])
	}
	if results[1].Ready != results[2].Ready {
		t.Fatalf("unavailable results revealed distinct state: %#v / %#v", results[1], results[2])
	}

	if _, err := resolver.ResolveBatch(
		context.Background(),
		first.Scope,
		[]string{first.UploadID, first.UploadID},
		ProductImageReadinessPurposeCustomerList,
	); !errors.Is(err, ErrUploadConfiguration) {
		t.Fatalf("duplicate batch error = %v, want configuration error", err)
	}
	tooMany := make([]string, ProductImageReadinessBatchLimit+1)
	for index := range tooMany {
		tooMany[index] = strings.Repeat("0", 27) + string(rune('a'+index%26))
	}
	if _, err := resolver.ResolveBatch(
		context.Background(),
		first.Scope,
		tooMany,
		ProductImageReadinessPurposeCustomerList,
	); !errors.Is(err, ErrUploadConfiguration) {
		t.Fatalf("oversized batch error = %v, want configuration error", err)
	}
}

type memoryProductImageReadinessSource struct {
	records       map[string]uploadRecord
	variants      map[string][]ImageReadinessVariant
	guards        GuardSnapshot
	readErr       error
	readCalls     int
	auditCalls    int
	commitCalls   int
	rollbackCalls int
}

func (source *memoryProductImageReadinessSource) Commit(context.Context) error {
	source.commitCalls++
	return nil
}

func (source *memoryProductImageReadinessSource) Rollback(context.Context) error {
	source.rollbackCalls++
	return nil
}

func (source *memoryProductImageReadinessSource) MaintenanceSnapshot(context.Context, Scope) UploadMaintenanceSnapshot {
	return ResolveUploadMaintenanceSnapshot(false, false, nil)
}

func (source *memoryProductImageReadinessSource) GetSafeMetadata(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	source.readCalls++
	if source.readErr != nil {
		return uploadRecord{}, source.readErr
	}
	record, ok := source.records[uploadID]
	if !ok || !scope.Matches(record.Scope) {
		return uploadRecord{}, ErrUploadNotFound
	}
	return record, nil
}

func (source *memoryProductImageReadinessSource) GetProductImageReadiness(ctx context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	record, err := source.GetSafeMetadata(ctx, scope, uploadID)
	if err != nil {
		return uploadRecord{}, err
	}
	if record.Kind != KindProductImage || record.State != StateReady || record.ScanState != ScanClean ||
		record.ProcessingState != ProcessingComplete || len(source.variants[uploadID]) != 3 {
		return uploadRecord{}, ErrUploadNotFound
	}
	return record, nil
}

func (source *memoryProductImageReadinessSource) ListProductImageVariants(_ context.Context, scope Scope, uploadID string) ([]ImageReadinessVariant, error) {
	record, ok := source.records[uploadID]
	if !ok || !scope.Matches(record.Scope) {
		return nil, ErrUploadNotFound
	}
	return append([]ImageReadinessVariant(nil), source.variants[uploadID]...), nil
}

func (source *memoryProductImageReadinessSource) GuardSnapshot(context.Context, Scope) GuardSnapshot {
	return source.guards
}
