package uploads

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

var (
	ErrScannerUnavailable        = errors.New("upload scanner is unavailable")
	ErrScannerDefinitionsStale   = errors.New("upload scanner definitions are stale")
	ErrScannerDefinitionsInvalid = errors.New("upload scanner definitions are invalid")
)

type ScanOutcome string

const (
	ScannerClean         ScanOutcome = "clean"
	ScannerInfected      ScanOutcome = "infected"
	ScannerLimitExceeded ScanOutcome = "limit_exceeded"
)

// ScanResult contains only bounded operational facts. Provider replies and
// threat names are deliberately absent from this type.
type ScanResult struct {
	Outcome         ScanOutcome
	EngineVersion   string
	DatabaseVersion string
	SignatureAt     time.Time
}

func (result ScanResult) String() string {
	return fmt.Sprintf("outcome=%s engine=%s database=%s signature_at=%s",
		result.Outcome, result.EngineVersion, result.DatabaseVersion, result.SignatureAt.UTC().Format(time.RFC3339))
}

type UploadScanner interface {
	Scan(context.Context, io.Reader) (ScanResult, error)
}
