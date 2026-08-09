package stagingproof

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
)

const authorityKeyBytes = 32

type Payload struct {
	JTIHash            []byte `json:"jti_hash"`
	ChallengeID        string `json:"challenge_id"`
	SessionID          string `json:"session_id"`
	DeviceBindingID    string `json:"device_binding_id"`
	TenantID           string `json:"tenant_id"`
	ActionKey          string `json:"action_key"`
	Capability         string `json:"capability"`
	TargetHash         string `json:"target_hash"`
	ChallengeNonceHash string `json:"challenge_nonce_hash"`
	RegistryVersion    int    `json:"registry_version"`
	Status             string `json:"status"`
	IssuedAtUnixMicro  int64  `json:"issued_at_unix_micro"`
	ExpiresAtUnixMicro int64  `json:"expires_at_unix_micro"`
	ProofAtUnixMicro   int64  `json:"proof_at_unix_micro"`
}

type Proof struct {
	tag [sha256.Size]byte
}

type Authority struct {
	key [authorityKeyBytes]byte
}

type Verifier struct {
	key [authorityKeyBytes]byte
}

func NewAuthority() (*Authority, error) {
	authority := &Authority{}
	if _, err := rand.Read(authority.key[:]); err != nil {
		return nil, err
	}
	return authority, nil
}

func (a *Authority) Issue(payload Payload) (Proof, error) {
	if a == nil {
		return Proof{}, nil
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Proof{}, err
	}
	mac := hmac.New(sha256.New, a.key[:])
	_, _ = mac.Write(encoded)
	var proof Proof
	copy(proof.tag[:], mac.Sum(nil))
	return proof, nil
}

func (a *Authority) Verifier() Verifier {
	if a == nil {
		return Verifier{}
	}
	return Verifier{key: a.key}
}

func (v Verifier) Verify(payload Payload, proof Proof) bool {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, v.key[:])
	_, _ = mac.Write(encoded)
	return hmac.Equal(proof.tag[:], mac.Sum(nil))
}

func (proof Proof) Present() bool {
	var zero [sha256.Size]byte
	return !hmac.Equal(proof.tag[:], zero[:])
}
