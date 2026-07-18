// Package serviceauth owns fail-closed authentication for fixed-scope service
// identities. It deliberately has no HTTP or database dependencies.
package serviceauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/zapna/core/internal/tenantscope"
)

var (
	ErrScopedServiceConfiguration = errors.New("service identity configuration invalid")
	ErrScopedServiceDenied        = errors.New("service identity denied")
)

type ScopedServiceIdentityConfig struct {
	ActorID     string
	Capability  string
	TokenSHA256 string
	Scope       tenantscope.Scope
}

type ScopedServiceIdentity struct {
	actorID     string
	capability  string
	tokenSHA256 [sha256.Size]byte
	scope       tenantscope.Scope
}

func NewScopedServiceIdentity(config ScopedServiceIdentityConfig) (*ScopedServiceIdentity, error) {
	config.ActorID = strings.TrimSpace(config.ActorID)
	config.Capability = strings.TrimSpace(config.Capability)
	config.TokenSHA256 = strings.ToLower(strings.TrimSpace(config.TokenSHA256))
	decoded, err := hex.DecodeString(config.TokenSHA256)
	if err != nil || len(decoded) != sha256.Size || config.ActorID == "" || config.Capability == "" || !config.Scope.Complete() {
		return nil, ErrScopedServiceConfiguration
	}
	identity := &ScopedServiceIdentity{
		actorID:    config.ActorID,
		capability: config.Capability,
		scope:      config.Scope,
	}
	copy(identity.tokenSHA256[:], decoded)
	return identity, nil
}

func (identity *ScopedServiceIdentity) AuthenticateBearer(authorization, capability string, scope tenantscope.Scope) error {
	if identity == nil || capability != identity.capability || !identity.scope.Matches(scope) ||
		!BearerTokenMatchesSHA256(authorization, hex.EncodeToString(identity.tokenSHA256[:])) {
		return ErrScopedServiceDenied
	}
	return nil
}

func ValidTokenSHA256(value string) bool {
	decoded, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(value)))
	return err == nil && len(decoded) == sha256.Size
}

func BearerTokenMatchesSHA256(authorization, expectedHex string) bool {
	expected, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(expectedHex)))
	if err != nil || len(expected) != sha256.Size {
		return false
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(authorization, prefix) {
		return false
	}
	token := strings.TrimSpace(strings.TrimPrefix(authorization, prefix))
	if token == "" {
		return false
	}
	digest := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(digest[:], expected) == 1
}
