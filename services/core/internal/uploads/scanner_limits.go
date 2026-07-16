package uploads

const (
	RequiredClamdMaxScanSizeBytes = int64(160 * 1024 * 1024)
	RequiredClamdMaxFileSizeBytes = int64(40 * 1024 * 1024)
	RequiredClamdMaxRecursion     = 8
	RequiredClamdMaxFiles         = 5000
)

// ClamdProductionLimits is the sanitized, declared runtime contract. The
// application validates deployment input but does not claim remote clamd
// introspection; Plan 08 owns effective clamconf evidence.
type ClamdProductionLimits struct {
	MaxScanSizeBytes int64
	MaxFileSizeBytes int64
	MaxRecursion     int
	MaxFiles         int
	AlertExceedsMax  bool
}

func ValidateClamdProductionLimits(limits ClamdProductionLimits) error {
	if limits.MaxScanSizeBytes < RequiredClamdMaxScanSizeBytes ||
		limits.MaxFileSizeBytes < RequiredClamdMaxFileSizeBytes ||
		limits.MaxRecursion < RequiredClamdMaxRecursion ||
		limits.MaxFiles < RequiredClamdMaxFiles || !limits.AlertExceedsMax {
		return ErrUploadConfiguration
	}
	return nil
}
