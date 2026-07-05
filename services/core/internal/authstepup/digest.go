package authstepup

import (
	"crypto/sha256"
	"fmt"
)

const safeDigestSize = sha256.Size

func validateRequiredDigest(field string, value []byte) error {
	if len(value) != safeDigestSize {
		return fmt.Errorf("%s must be a %d-byte digest", field, safeDigestSize)
	}
	if allZeroDigest(value) {
		return fmt.Errorf("%s must be a non-zero digest", field)
	}
	return nil
}

func validateOptionalDigest(field string, value []byte) error {
	if len(value) == 0 {
		return nil
	}
	return validateRequiredDigest(field, value)
}

func allZeroDigest(value []byte) bool {
	for _, b := range value {
		if b != 0 {
			return false
		}
	}
	return len(value) > 0
}
