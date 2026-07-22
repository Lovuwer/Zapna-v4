package storepayments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

const DefaultRazorpayWebhookMaxBytes int64 = 256 * 1024

var ErrRazorpaySignatureInvalid = errors.New("razorpay signature invalid")

func VerifyRazorpayCheckoutSignature(
	serverOrderID string,
	paymentID string,
	signature string,
	secret []byte,
) error {
	if !safeRefPattern.MatchString(serverOrderID) || !safeRefPattern.MatchString(paymentID) {
		return ErrRazorpaySignatureInvalid
	}
	message := []byte(serverOrderID + "|" + paymentID)
	return verifyRazorpayHMAC(message, signature, secret)
}

func VerifyRazorpayWebhookSignature(
	rawBody []byte,
	signature string,
	secret []byte,
	maxBytes int64,
) error {
	if maxBytes <= 0 {
		maxBytes = DefaultRazorpayWebhookMaxBytes
	}
	if int64(len(rawBody)) > maxBytes {
		return ErrRazorpaySignatureInvalid
	}
	return verifyRazorpayHMAC(rawBody, signature, secret)
}

func verifyRazorpayHMAC(message []byte, signature string, secret []byte) error {
	signature = strings.TrimSpace(signature)
	if len(secret) == 0 || len(signature) != sha256.Size*2 {
		return ErrRazorpaySignatureInvalid
	}
	provided, err := hex.DecodeString(signature)
	if err != nil || len(provided) != sha256.Size {
		return ErrRazorpaySignatureInvalid
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(message)
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return ErrRazorpaySignatureInvalid
	}
	return nil
}
