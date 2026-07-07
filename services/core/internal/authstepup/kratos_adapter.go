package authstepup

import (
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

var (
	ErrUnsupportedKratosEvidence = errors.New("unsupported Kratos session evidence")
	ErrZapnaSessionIDUnavailable = errors.New("Zapna session ID derivation unavailable")
)

const (
	AuditEventIdentityAdapterAccepted   = "auth.identity_adapter.accepted"
	AuditEventIdentityAdapterReconciled = "auth.identity_adapter.reconciled"
)

type KratosSessionEvidence struct {
	KratosIdentityID   string
	RawKratosSessionID string
	AssuranceLevel     string
	AuthTime           time.Time
	AuthenticatedAt    time.Time
	ExpiresAt          time.Time
	ActiveMethods      []string
	IdentityState      string
	SessionState       string
}

func KratosEvidenceFromSession(session KratosSessionEvidence) (KratosEvidence, error) {
	assurance, ok := kratosAssuranceLevel(session.AssuranceLevel)
	if !ok {
		return KratosEvidence{}, ErrUnsupportedKratosEvidence
	}
	methods, ok := kratosProofMethods(session.ActiveMethods)
	if !ok {
		return KratosEvidence{}, ErrUnsupportedKratosEvidence
	}
	identityState, ok := kratosIdentityState(session.IdentityState)
	if !ok {
		return KratosEvidence{}, ErrUnsupportedKratosEvidence
	}
	sessionState, ok := kratosSessionState(session.SessionState)
	if !ok {
		return KratosEvidence{}, ErrUnsupportedKratosEvidence
	}
	return KratosEvidence{
		KratosIdentityID:   session.KratosIdentityID,
		RawKratosSessionID: session.RawKratosSessionID,
		AssuranceLevel:     assurance,
		AuthTime:           session.AuthTime,
		AuthenticatedAt:    session.AuthenticatedAt,
		ExpiresAt:          session.ExpiresAt,
		ActiveMethods:      methods,
		IdentityState:      identityState,
		SessionState:       sessionState,
	}, nil
}

func DeriveZapnaSessionID(hasher ReferenceHasher, rawKratosSessionID string) (string, error) {
	digest, err := digestBytesFromReference(hasher.KratosSessionHash(rawKratosSessionID))
	if err != nil {
		return "", err
	}
	encoded := hex.EncodeToString(digest[:16])
	return "zs_" + encoded[:8] + "-" + encoded[8:16] + "-" + encoded[16:24] + "-" + encoded[24:32], nil
}

func (h ReferenceHasher) KratosIdentityDigest(rawIdentityID string) ([]byte, error) {
	return digestBytesFromReference(h.KratosIdentityHash(rawIdentityID))
}

func (h ReferenceHasher) KratosSessionDigest(rawSessionID string) ([]byte, error) {
	return digestBytesFromReference(h.KratosSessionHash(rawSessionID))
}

func kratosAssuranceLevel(value string) (AssuranceLevel, bool) {
	switch AssuranceLevel(strings.ToLower(strings.TrimSpace(value))) {
	case AssuranceLevel1:
		return AssuranceLevel1, true
	case AssuranceLevel2:
		return AssuranceLevel2, true
	default:
		return "", false
	}
}

func kratosProofMethods(values []string) ([]ProofMethod, bool) {
	methods := make([]ProofMethod, 0, len(values))
	for _, value := range values {
		switch ProofMethod(strings.ToLower(strings.TrimSpace(value))) {
		case ProofMethodPassword:
			methods = append(methods, ProofMethodPassword)
		case ProofMethodOTP:
			methods = append(methods, ProofMethodOTP)
		case ProofMethodTOTP:
			methods = append(methods, ProofMethodTOTP)
		case ProofMethodWebAuthn:
			methods = append(methods, ProofMethodWebAuthn)
		case ProofMethodPasskey:
			methods = append(methods, ProofMethodPasskey)
		default:
			return nil, false
		}
	}
	return methods, true
}

func kratosIdentityState(value string) (IdentityState, bool) {
	switch IdentityState(strings.ToLower(strings.TrimSpace(value))) {
	case IdentityStateActive:
		return IdentityStateActive, true
	case IdentityStateRecoveryPending:
		return IdentityStateRecoveryPending, true
	case IdentityStateVerificationRequired:
		return IdentityStateVerificationRequired, true
	case IdentityStateDisabled:
		return IdentityStateDisabled, true
	case IdentityStateUnknown:
		return IdentityStateUnknown, true
	default:
		return "", false
	}
}

func kratosSessionState(value string) (SessionState, bool) {
	switch SessionState(strings.ToLower(strings.TrimSpace(value))) {
	case SessionStateActive:
		return SessionStateActive, true
	case SessionStateMissing:
		return SessionStateMissing, true
	case SessionStateExpired:
		return SessionStateExpired, true
	case SessionStateRevoked:
		return SessionStateRevoked, true
	case SessionStateDowngraded:
		return SessionStateDowngraded, true
	case SessionStateReused:
		return SessionStateReused, true
	case SessionStateUnavailable:
		return SessionStateUnavailable, true
	case SessionStateAmbiguous:
		return SessionStateAmbiguous, true
	case SessionStateMismatched:
		return SessionStateMismatched, true
	default:
		return "", false
	}
}

func digestBytesFromReference(reference string) ([]byte, error) {
	const prefix = "hmac-sha256:"
	if !strings.HasPrefix(reference, prefix) {
		return nil, ErrZapnaSessionIDUnavailable
	}
	digest, err := hex.DecodeString(strings.TrimPrefix(reference, prefix))
	if err != nil || len(digest) != 32 {
		return nil, ErrZapnaSessionIDUnavailable
	}
	return digest, nil
}
