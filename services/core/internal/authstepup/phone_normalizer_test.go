package authstepup

import (
	"bytes"
	"testing"
)

func TestPhoneNormalizerAcceptsIndianVectors(t *testing.T) {
	normalizer := NewIndiaPhoneNormalizer()

	tests := map[string]string{
		"+919876543210":    "+919876543210",
		"9876543210":       "+919876543210",
		"09876543210":      "+919876543210",
		"+91 98765 43210":  "+919876543210",
		"0091 98765 43210": "+919876543210",
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			got, err := normalizer.Normalize(input)
			if err != nil {
				t.Fatalf("Normalize(%q) error = %v", input, err)
			}
			if got.E164 != want || got.Region != "IN" {
				t.Fatalf("Normalize(%q) = %#v, want E164 %q region IN", input, got, want)
			}
		})
	}
}

func TestPhoneNormalizerRejectsUnsupportedOrMalformedInput(t *testing.T) {
	normalizer := NewIndiaPhoneNormalizer()

	for _, input := range []string{
		"+14155552671",
		"+919876543210123",
		"+911234567890",
		"phone:+919876543210",
		"98765",
		"",
	} {
		t.Run(input, func(t *testing.T) {
			if got, err := normalizer.Normalize(input); err == nil {
				t.Fatalf("Normalize(%q) = %#v, want error", input, got)
			}
		})
	}
}

func TestPhoneNormalizerPrecheckDoesNotBecomeE164Authority(t *testing.T) {
	normalizer := NewIndiaPhoneNormalizer()

	got, err := normalizer.Normalize("09876 543210")
	if err != nil {
		t.Fatalf("precheck rejected parseable national number: %v", err)
	}
	if got.E164 != "+919876543210" {
		t.Fatalf("Normalize national input = %#v, want parser canonical E164", got)
	}
}

func TestPhoneHasherNeverReturnsRawPhone(t *testing.T) {
	normalizer := NewIndiaPhoneNormalizer()
	phone, err := normalizer.Normalize("+919876543210")
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	hasher := NewPhoneHasher([]byte("0123456789abcdef0123456789abcdef"))

	digest, err := hasher.HMAC(phone)
	if err != nil {
		t.Fatalf("HMAC: %v", err)
	}
	if bytes.Contains(digest, []byte("9876543210")) || bytes.Contains(digest, []byte("+91")) {
		t.Fatalf("phone digest leaked raw phone bytes: %x", digest)
	}
}
