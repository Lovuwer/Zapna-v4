package storepayments

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"

	"github.com/google/uuid"
)

var ErrRazorpayOpaqueIdentityInvalid = errors.New("razorpay opaque identity invalid")

func GenerateRazorpayReceipt(tenantID, storeID, orderID string) (string, error) {
	parts, err := normalizedUUIDs(tenantID, storeID, orderID)
	if err != nil {
		return "", ErrRazorpayOpaqueIdentityInvalid
	}
	digest := sha256.New()
	for index, part := range parts {
		if index > 0 {
			_, _ = digest.Write([]byte{0})
		}
		_, _ = digest.Write([]byte(part))
	}
	return "zpn_" + hex.EncodeToString(digest.Sum(nil))[:32], nil
}

func RazorpayOrderNotes(receipt string) (map[string]string, error) {
	if !receiptPattern.MatchString(receipt) {
		return nil, ErrRazorpayOpaqueIdentityInvalid
	}
	return map[string]string{"zapna_ref": receipt}, nil
}

func GenerateRazorpayRefundIdempotency(obligationID string, attempt int) (string, error) {
	parts, err := normalizedUUIDs(obligationID)
	if err != nil || attempt < 1 {
		return "", ErrRazorpayOpaqueIdentityInvalid
	}
	digest := sha256.New()
	_, _ = digest.Write([]byte(parts[0]))
	_, _ = digest.Write([]byte{0})
	_, _ = digest.Write([]byte(strconv.Itoa(attempt)))
	return "zpn_rf_" + hex.EncodeToString(digest.Sum(nil))[:40], nil
}

func normalizedUUIDs(values ...string) ([]string, error) {
	normalized := make([]string, len(values))
	for index, value := range values {
		parsed, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}
		normalized[index] = parsed.String()
	}
	return normalized, nil
}
