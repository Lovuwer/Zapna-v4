package authstepup

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"sync"
	"time"
)

const maximumPendingDemoOTPChallenges = 64

type WidgetOTPTransport interface {
	SendOTP(context.Context, string) (MSG91SendResult, error)
	VerifyOTP(context.Context, string, string, string) error
	VerifyOTPIdentity(context.Context, string, string) (NormalizedPhone, error)
}

type DemoOTPConfig struct {
	Code          string
	AllowedPhones []string
	Now           func() time.Time
	NewID         func() (string, error)
}

type DemoOTPTransport struct {
	code          string
	allowedPhones map[string]NormalizedPhone
	now           func() time.Time
	newID         func() (string, error)

	mu         sync.Mutex
	challenges map[string]demoOTPChallenge
}

type demoOTPChallenge struct {
	phone     NormalizedPhone
	expiresAt time.Time
}

func NewDemoOTPTransport(config DemoOTPConfig) (*DemoOTPTransport, error) {
	if !msg91OTPCodePattern.MatchString(config.Code) ||
		len(config.AllowedPhones) == 0 ||
		len(config.AllowedPhones) > maximumPendingDemoOTPChallenges {
		return nil, ErrMSG91Configuration
	}
	normalizer := NewIndiaPhoneNormalizer()
	allowedPhones := make(map[string]NormalizedPhone, len(config.AllowedPhones))
	for _, candidate := range config.AllowedPhones {
		phone, err := normalizer.Normalize(candidate)
		if err != nil {
			return nil, ErrMSG91Configuration
		}
		if _, duplicate := allowedPhones[phone.E164]; duplicate {
			return nil, ErrMSG91Configuration
		}
		allowedPhones[phone.E164] = phone
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	newID := config.NewID
	if newID == nil {
		newID = newDemoOTPRequestID
	}
	return &DemoOTPTransport{
		code:          config.Code,
		allowedPhones: allowedPhones,
		now:           now,
		newID:         newID,
		challenges:    make(map[string]demoOTPChallenge),
	}, nil
}

func (t *DemoOTPTransport) SendOTP(
	ctx context.Context,
	phoneE164 string,
) (MSG91SendResult, error) {
	if t == nil {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	if err := ctx.Err(); err != nil {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	phone, err := NewIndiaPhoneNormalizer().Normalize(phoneE164)
	if err != nil {
		return MSG91SendResult{}, ErrMSG91Request
	}
	allowed, ok := t.allowedPhones[phone.E164]
	if !ok {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	requestID, err := t.newID()
	if err != nil || !msg91TokenPattern.MatchString(requestID) {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	for id, challenge := range t.challenges {
		if !challenge.expiresAt.After(now) {
			delete(t.challenges, id)
		}
	}
	if len(t.challenges) >= maximumPendingDemoOTPChallenges {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	if _, exists := t.challenges[requestID]; exists {
		return MSG91SendResult{}, ErrMSG91Unavailable
	}
	t.challenges[requestID] = demoOTPChallenge{
		phone:     allowed,
		expiresAt: now.Add(time.Duration(DefaultOTPExpiresInSeconds) * time.Second),
	}
	return MSG91SendResult{ProviderRequestID: requestID}, nil
}

func (t *DemoOTPTransport) VerifyOTP(
	ctx context.Context,
	providerRequestID string,
	phoneE164 string,
	otpCode string,
) error {
	phone, err := t.VerifyOTPIdentity(ctx, providerRequestID, otpCode)
	if err != nil {
		return err
	}
	expected, err := NewIndiaPhoneNormalizer().Normalize(phoneE164)
	if err != nil {
		return ErrMSG91Request
	}
	if phone.E164 != expected.E164 {
		return ErrMSG91OTPInvalid
	}
	return nil
}

func (t *DemoOTPTransport) VerifyOTPIdentity(
	ctx context.Context,
	providerRequestID string,
	otpCode string,
) (NormalizedPhone, error) {
	if t == nil {
		return NormalizedPhone{}, ErrMSG91Unavailable
	}
	if err := ctx.Err(); err != nil {
		return NormalizedPhone{}, ErrMSG91Unavailable
	}
	if !msg91TokenPattern.MatchString(providerRequestID) ||
		!msg91OTPCodePattern.MatchString(otpCode) {
		return NormalizedPhone{}, ErrMSG91Request
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	challenge, ok := t.challenges[providerRequestID]
	if !ok {
		return NormalizedPhone{}, ErrMSG91OTPExpired
	}
	if !challenge.expiresAt.After(t.now()) {
		delete(t.challenges, providerRequestID)
		return NormalizedPhone{}, ErrMSG91OTPExpired
	}
	if subtle.ConstantTimeCompare([]byte(otpCode), []byte(t.code)) != 1 {
		return NormalizedPhone{}, ErrMSG91OTPInvalid
	}
	delete(t.challenges, providerRequestID)
	return challenge.phone, nil
}

func newDemoOTPRequestID() (string, error) {
	var source [16]byte
	if _, err := rand.Read(source[:]); err != nil {
		return "", err
	}
	return "demo-" + hex.EncodeToString(source[:]), nil
}
