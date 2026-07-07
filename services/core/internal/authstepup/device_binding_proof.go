package authstepup

import (
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

var ErrDeviceBindingProofInvalid = errors.New("authstepup device binding proof invalid")

type DeviceBindingProof struct {
	DeviceBindingID    string
	SecretHash         []byte
	AllowMissingSecret bool
}

type parsedDeviceBindingProof struct {
	DeviceBindingID string `json:"device_binding_id"`
	Secret          string `json:"secret"`
}

func ParseDeviceBindingProof(raw string) (parsedDeviceBindingProof, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return parsedDeviceBindingProof{}, ErrDeviceBindingProofInvalid
	}
	if parsed, err := parseDeviceBindingProofJSON([]byte(value)); err == nil {
		return parsed, nil
	}
	if decoded, err := base64.RawURLEncoding.DecodeString(value); err == nil {
		if parsed, err := parseDeviceBindingProofJSON(decoded); err == nil {
			return parsed, nil
		}
	}
	parts := strings.Split(value, ":")
	if len(parts) == 3 && parts[0] == "v1" {
		return validateParsedDeviceBindingProof(parsedDeviceBindingProof{
			DeviceBindingID: parts[1],
			Secret:          parts[2],
		})
	}
	return parsedDeviceBindingProof{}, ErrDeviceBindingProofInvalid
}

func parseDeviceBindingProofJSON(data []byte) (parsedDeviceBindingProof, error) {
	var proof parsedDeviceBindingProof
	if err := json.Unmarshal(data, &proof); err != nil {
		return parsedDeviceBindingProof{}, err
	}
	return validateParsedDeviceBindingProof(proof)
}

func validateParsedDeviceBindingProof(proof parsedDeviceBindingProof) (parsedDeviceBindingProof, error) {
	proof.DeviceBindingID = strings.TrimSpace(proof.DeviceBindingID)
	proof.Secret = strings.TrimSpace(proof.Secret)
	if proof.DeviceBindingID == "" || len(proof.Secret) < 16 || len(proof.Secret) > 1024 {
		return parsedDeviceBindingProof{}, ErrDeviceBindingProofInvalid
	}
	return proof, nil
}

func (proof DeviceBindingProof) matchesStoredSecretHash(stored []byte) bool {
	if proof.AllowMissingSecret {
		return true
	}
	return len(stored) == safeDigestSize &&
		len(proof.SecretHash) == safeDigestSize &&
		hmac.Equal(stored, proof.SecretHash)
}
