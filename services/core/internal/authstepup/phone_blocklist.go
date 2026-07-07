package authstepup

import (
	"errors"
	"time"
)

type BlocklistReason string

const (
	BlocklistReasonFraud          BlocklistReason = "fraud"
	BlocklistReasonAbuse          BlocklistReason = "abuse"
	BlocklistReasonChargeback     BlocklistReason = "chargeback"
	BlocklistReasonDPDPErasure    BlocklistReason = "dpdp_erasure"
	BlocklistReasonManualSecurity BlocklistReason = "manual_security"
	BlocklistReasonRecycledNumber BlocklistReason = "recycled_number"
)

type PhoneBlocklistEntry struct {
	PhoneHMAC        []byte
	Reason           BlocklistReason
	BlockedByActorID string
	CaseID           string
	BlockedAt        time.Time
	ExpiresAt        time.Time
}

func (e PhoneBlocklistEntry) ActiveAt(now time.Time) bool {
	if len(e.PhoneHMAC) == 0 || e.BlockedAt.IsZero() || e.BlockedAt.After(now) {
		return false
	}
	return e.ExpiresAt.IsZero() || e.ExpiresAt.After(now)
}

func ValidatePhoneBlocklistEntry(entry PhoneBlocklistEntry) error {
	if err := validateRequiredDigest("phone_hmac", entry.PhoneHMAC); err != nil {
		return err
	}
	if !validBlocklistReason(entry.Reason) {
		return errors.New("blocklist reason is invalid")
	}
	if entry.BlockedAt.IsZero() {
		return errors.New("blocked_at is required")
	}
	if !entry.ExpiresAt.IsZero() && !entry.ExpiresAt.After(entry.BlockedAt) {
		return errors.New("blocklist expiry must be after blocked_at")
	}
	if entry.Reason == BlocklistReasonManualSecurity && (entry.BlockedByActorID == "" || entry.CaseID == "") {
		return errors.New("manual security block requires actor and case")
	}
	return nil
}

func validBlocklistReason(reason BlocklistReason) bool {
	switch reason {
	case BlocklistReasonFraud,
		BlocklistReasonAbuse,
		BlocklistReasonChargeback,
		BlocklistReasonDPDPErasure,
		BlocklistReasonManualSecurity,
		BlocklistReasonRecycledNumber:
		return true
	default:
		return false
	}
}
