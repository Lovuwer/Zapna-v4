package authstepup

import (
	"bytes"
	"crypto/sha256"
	"testing"
	"time"
)

func TestPhoneBlocklistActiveUsesServerTimeAndExpiry(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)

	digest := bytes.Repeat([]byte{0x24}, sha256.Size)
	permanent := PhoneBlocklistEntry{PhoneHMAC: digest, Reason: BlocklistReasonFraud, BlockedAt: now.Add(-time.Hour)}
	if !permanent.ActiveAt(now) {
		t.Fatalf("permanent blocklist entry should be active")
	}

	expired := PhoneBlocklistEntry{PhoneHMAC: digest, Reason: BlocklistReasonFraud, BlockedAt: now.Add(-2 * time.Hour), ExpiresAt: now.Add(-time.Minute)}
	if expired.ActiveAt(now) {
		t.Fatalf("expired blocklist entry should not be active")
	}
}

func TestManualSecurityBlockRequiresActorAndCase(t *testing.T) {
	err := ValidatePhoneBlocklistEntry(PhoneBlocklistEntry{
		PhoneHMAC: bytes.Repeat([]byte{0x24}, sha256.Size),
		Reason:    BlocklistReasonManualSecurity,
		BlockedAt: time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatalf("manual security block without actor and case must fail")
	}
}

func TestPhoneBlocklistRequiresDigestSizedPhoneHMAC(t *testing.T) {
	err := ValidatePhoneBlocklistEntry(PhoneBlocklistEntry{
		PhoneHMAC: []byte("raw-phone-or-short-digest"),
		Reason:    BlocklistReasonFraud,
		BlockedAt: time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatalf("unsafe phone HMAC length must fail")
	}
}
