package catalog

import (
	"testing"
	"time"

	"github.com/zapna/core/internal/testsupport/uploadfixture"
)

func TestV2024CatalogConsumesSharedProductImageFixture(t *testing.T) {
	const uploadID = "44444444-4444-4444-8444-444444444444"
	readyAt := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)

	fixture, err := uploadfixture.NewReadyProductImage(uploadID, readyAt)
	if err != nil {
		t.Fatalf("NewReadyProductImage: %v", err)
	}
	if fixture.UploadID != uploadID || fixture.ReadyAt != readyAt ||
		fixture.DetectedContentType != "image/jpeg" || len(fixture.ContentSHA256) != 32 ||
		len(fixture.Variants) != 3 {
		t.Fatalf("fixture = %#v", fixture)
	}
}
