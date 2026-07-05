package authstepup

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"regexp"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

const phoneHMACDomain = "zapna:v2-026:phone-hmac:v1"

var phoneInputShape = regexp.MustCompile(`^\+?[\d][\d\s().-]*$`)

type NormalizedPhone struct {
	E164   string
	Region string
}

type IndiaPhoneNormalizer struct{}

func NewIndiaPhoneNormalizer() IndiaPhoneNormalizer {
	return IndiaPhoneNormalizer{}
}

func (IndiaPhoneNormalizer) Normalize(input string) (NormalizedPhone, error) {
	value := strings.TrimSpace(input)
	if value == "" {
		return NormalizedPhone{}, errors.New("phone input is required")
	}
	if len(value) > 32 || !phoneInputShape.MatchString(value) {
		return NormalizedPhone{}, errors.New("phone input shape is invalid")
	}

	parsed, err := phonenumbers.Parse(value, "IN")
	if err != nil {
		return NormalizedPhone{}, err
	}
	if !phonenumbers.IsValidNumberForRegion(parsed, "IN") {
		return NormalizedPhone{}, errors.New("phone number is not a valid Indian number")
	}
	e164 := phonenumbers.Format(parsed, phonenumbers.E164)
	if !strings.HasPrefix(e164, "+91") {
		return NormalizedPhone{}, errors.New("phone number is outside India policy")
	}
	nationalNumber := strings.TrimPrefix(e164, "+91")
	if len(nationalNumber) != 10 || !strings.ContainsAny(nationalNumber[:1], "6789") {
		return NormalizedPhone{}, errors.New("phone number is outside Indian mobile auth policy")
	}
	return NormalizedPhone{E164: e164, Region: "IN"}, nil
}

type PhoneHasher struct {
	key []byte
}

func NewPhoneHasher(key []byte) PhoneHasher {
	copied := append([]byte(nil), key...)
	return PhoneHasher{key: copied}
}

func (h PhoneHasher) HMAC(phone NormalizedPhone) ([]byte, error) {
	if len(h.key) < 32 {
		return nil, errors.New("phone HMAC key must be at least 32 bytes")
	}
	if phone.E164 == "" {
		return nil, errors.New("normalized phone is required")
	}

	mac := hmac.New(sha256.New, h.key)
	mac.Write([]byte(phoneHMACDomain))
	mac.Write([]byte{0})
	mac.Write([]byte(phone.E164))
	return mac.Sum(nil), nil
}
