package uploadfixture

import (
	"bytes"
	"testing"
	"time"
)

func TestProductImageReadinessFixtureIsDeterministicAndCallerSafe(t *testing.T) {
	uploadID := "44444444-4444-4444-8444-444444444444"
	readyAt := time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC)

	first, err := NewReadyProductImage(uploadID, readyAt)
	if err != nil {
		t.Fatalf("NewReadyProductImage: %v", err)
	}
	second, err := NewReadyProductImage(uploadID, readyAt)
	if err != nil {
		t.Fatalf("second NewReadyProductImage: %v", err)
	}
	if first.UploadID != uploadID || first.ReadyAt != readyAt ||
		first.DetectedContentType != "image/jpeg" || first.FinalSizeBytes != 128 ||
		len(first.ContentSHA256) != 32 || len(first.Variants) != 3 {
		t.Fatalf("fixture = %#v", first)
	}
	for index, want := range []string{"thumbnail", "listing", "detail"} {
		if first.Variants[index].Name != want ||
			first.Variants[index].VariantID != second.Variants[index].VariantID ||
			!bytes.Equal(first.Variants[index].ContentSHA256, second.Variants[index].ContentSHA256) {
			t.Fatalf("variant[%d] = %#v / %#v", index, first.Variants[index], second.Variants[index])
		}
	}

	first.ContentSHA256[0] ^= 0xff
	first.Variants[0].ContentSHA256[0] ^= 0xff
	third, err := NewReadyProductImage(uploadID, readyAt)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first.ContentSHA256, third.ContentSHA256) ||
		bytes.Equal(first.Variants[0].ContentSHA256, third.Variants[0].ContentSHA256) {
		t.Fatal("fixture returned shared mutable digest storage")
	}
}

func TestProductImageReadinessFixtureRejectsInvalidIdentityOrTime(t *testing.T) {
	for _, test := range []struct {
		name     string
		uploadID string
		readyAt  time.Time
	}{
		{name: "blank upload", readyAt: time.Now().UTC()},
		{name: "malformed upload", uploadID: "not-a-uuid", readyAt: time.Now().UTC()},
		{name: "non-canonical upload", uploadID: "44444444-4444-4444-8444-444444444444 ", readyAt: time.Now().UTC()},
		{name: "zero ready time", uploadID: "44444444-4444-4444-8444-444444444444"},
		{name: "non-UTC ready time", uploadID: "44444444-4444-4444-8444-444444444444", readyAt: time.Now()},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewReadyProductImage(test.uploadID, test.readyAt); err == nil {
				t.Fatal("NewReadyProductImage accepted invalid input")
			}
		})
	}
}
