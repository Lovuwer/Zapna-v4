package uploads

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/zapna/core/internal/safecast"
)

const (
	clamdStreamChunkBytes       = 64 * 1024
	clamdMaximumResponseBytes   = 4 * 1024
	clamdVersionCacheTTL        = 5 * time.Minute
	clamdSignatureMaximumAge    = 24 * time.Hour
	clamdSignatureFutureSkew    = 5 * time.Minute
	clamdVersionTimestampLayout = "Mon Jan _2 15:04:05 2006"
)

var clamdBoundedVersion = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)

type ClamdScannerConfig struct {
	Network            string
	Address            string
	DialTimeout        time.Duration
	ScanTimeout        time.Duration
	MaximumStreamBytes int64
	Now                func() time.Time
	Telemetry          *UploadObservability
}

type clamdVersion struct {
	engine      string
	database    string
	signatureAt time.Time
	observedAt  time.Time
	expiresAt   time.Time
}

type ClamdScanner struct {
	config        ClamdScannerConfig
	dialContext   func(context.Context, string, string) (net.Conn, error)
	testDialCount func() int

	versionMu sync.Mutex
	version   *clamdVersion
}

func NewClamdScanner(config ClamdScannerConfig) (*ClamdScanner, error) {
	config.Network = strings.TrimSpace(config.Network)
	config.Address = strings.TrimSpace(config.Address)
	if config.Network == "" {
		config.Network = "tcp"
		if strings.HasPrefix(config.Address, "/") {
			config.Network = "unix"
		}
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.Address == "" || (config.Network != "tcp" && config.Network != "unix") ||
		config.DialTimeout <= 0 || config.ScanTimeout <= 0 || config.MaximumStreamBytes <= 0 {
		return nil, ErrUploadConfiguration
	}
	dialer := &net.Dialer{Timeout: config.DialTimeout}
	return &ClamdScanner{config: config, dialContext: dialer.DialContext}, nil
}

func (scanner *ClamdScanner) Scan(ctx context.Context, source io.Reader) (result ScanResult, err error) {
	if scanner == nil || source == nil || scanner.dialContext == nil {
		return ScanResult{}, ErrScannerUnavailable
	}
	defer func() {
		if err == nil {
			scanner.config.Telemetry.recordScannerAvailability(true)
		} else if errors.Is(err, ErrScannerUnavailable) {
			scanner.config.Telemetry.recordScannerAvailability(false)
		}
	}()
	version, err := scanner.freshVersion(ctx)
	if err != nil {
		return ScanResult{}, err
	}
	result = ScanResult{
		EngineVersion: version.engine, DatabaseVersion: version.database, SignatureAt: version.signatureAt,
	}
	connection, err := scanner.dial(ctx)
	if err != nil {
		return ScanResult{}, scannerUnavailable(err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(scanner.config.ScanTimeout)); err != nil {
		return ScanResult{}, scannerUnavailable(err)
	}
	if err := writeAll(connection, []byte("zINSTREAM\x00")); err != nil {
		return ScanResult{}, scannerUnavailable(err)
	}
	outcome, err := scanner.writeStream(connection, source)
	if err != nil {
		return ScanResult{}, err
	}
	if outcome == ScannerLimitExceeded {
		result.Outcome = outcome
		return result, nil
	}
	reply, err := readNullTerminated(connection, clamdMaximumResponseBytes)
	if err != nil {
		return ScanResult{}, scannerUnavailable(err)
	}
	result.Outcome, err = parseClamdScanReply(reply)
	if err != nil {
		return ScanResult{}, err
	}
	if result.Outcome == ScannerClean {
		if err := validateClamdSignatureTime(scanner.config.Now().UTC(), version.signatureAt); err != nil {
			return ScanResult{}, err
		}
	}
	return result, nil
}

func (scanner *ClamdScanner) dial(ctx context.Context) (net.Conn, error) {
	dialContext, cancel := context.WithTimeout(ctx, scanner.config.DialTimeout)
	defer cancel()
	return scanner.dialContext(dialContext, scanner.config.Network, scanner.config.Address)
}

func (scanner *ClamdScanner) freshVersion(ctx context.Context) (clamdVersion, error) {
	scanner.versionMu.Lock()
	defer scanner.versionMu.Unlock()
	now := scanner.config.Now().UTC()
	if scanner.version != nil && !now.Before(scanner.version.observedAt) && !now.After(scanner.version.expiresAt) {
		if err := validateClamdSignatureTime(now, scanner.version.signatureAt); err == nil {
			scanner.config.Telemetry.recordScannerAvailability(true)
			scanner.config.Telemetry.recordScannerSignature(now, scanner.version.signatureAt, true)
			return *scanner.version, nil
		}
	}
	version, err := scanner.fetchVersion(ctx, now)
	if err != nil {
		return clamdVersion{}, err
	}
	scanner.version = &version
	return version, nil
}

func (scanner *ClamdScanner) fetchVersion(ctx context.Context, observedAt time.Time) (clamdVersion, error) {
	pong, err := scanner.runCommand(ctx, observedAt, "zPING\x00")
	if err != nil || pong != "PONG" {
		scanner.config.Telemetry.recordScannerAvailability(false)
		return clamdVersion{}, scannerUnavailable(err)
	}
	reply, err := scanner.runCommand(ctx, observedAt, "zVERSION\x00")
	if err != nil {
		scanner.config.Telemetry.recordScannerAvailability(false)
		return clamdVersion{}, err
	}
	scanner.config.Telemetry.recordScannerAvailability(true)
	version, err := parseClamdVersion(reply)
	if err != nil {
		return clamdVersion{}, err
	}
	if err := validateClamdSignatureTime(observedAt, version.signatureAt); err != nil {
		scanner.config.Telemetry.recordScannerSignature(observedAt, version.signatureAt, false)
		return clamdVersion{}, err
	}
	scanner.config.Telemetry.recordScannerSignature(observedAt, version.signatureAt, true)
	version.observedAt = observedAt
	version.expiresAt = observedAt.Add(clamdVersionCacheTTL)
	hardBoundary := version.signatureAt.Add(clamdSignatureMaximumAge)
	if hardBoundary.Before(version.expiresAt) {
		version.expiresAt = hardBoundary
	}
	return version, nil
}

func (scanner *ClamdScanner) runCommand(ctx context.Context, observedAt time.Time, command string) (string, error) {
	connection, err := scanner.dial(ctx)
	if err != nil {
		return "", scannerUnavailable(err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(scanner.config.DialTimeout)); err != nil {
		return "", scannerUnavailable(err)
	}
	if err := writeAll(connection, []byte(command)); err != nil {
		return "", scannerUnavailable(err)
	}
	reply, err := readNullTerminated(connection, clamdMaximumResponseBytes)
	if err != nil {
		return "", scannerUnavailable(err)
	}
	return reply, nil
}

func (scanner *ClamdScanner) writeStream(destination io.Writer, source io.Reader) (ScanOutcome, error) {
	limited := io.LimitReader(source, scanner.config.MaximumStreamBytes+1)
	buffer := make([]byte, clamdStreamChunkBytes)
	var written int64
	for {
		count, readErr := limited.Read(buffer)
		if count > 0 {
			written += int64(count)
			if written > scanner.config.MaximumStreamBytes {
				return ScannerLimitExceeded, nil
			}
			chunkSize, err := safecast.FromInt[uint32](count)
			if err != nil {
				return "", scannerUnavailable(err)
			}
			var header [4]byte
			binary.BigEndian.PutUint32(header[:], chunkSize)
			if err := writeAll(destination, header[:]); err != nil {
				return "", scannerUnavailable(err)
			}
			if err := writeAll(destination, buffer[:count]); err != nil {
				return "", scannerUnavailable(err)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return "", scannerUnavailable(readErr)
		}
	}
	if err := writeAll(destination, []byte{0, 0, 0, 0}); err != nil {
		return "", scannerUnavailable(err)
	}
	return "", nil
}

func parseClamdVersion(reply string) (clamdVersion, error) {
	if !strings.HasPrefix(reply, "ClamAV ") {
		return clamdVersion{}, ErrScannerDefinitionsInvalid
	}
	parts := strings.Split(strings.TrimPrefix(reply, "ClamAV "), "/")
	if len(parts) != 3 || !clamdBoundedVersion.MatchString(parts[0]) || !clamdBoundedVersion.MatchString(parts[1]) {
		return clamdVersion{}, ErrScannerDefinitionsInvalid
	}
	signatureAt, err := time.ParseInLocation(clamdVersionTimestampLayout, parts[2], time.UTC)
	if err != nil {
		return clamdVersion{}, ErrScannerDefinitionsInvalid
	}
	return clamdVersion{engine: parts[0], database: parts[1], signatureAt: signatureAt.UTC()}, nil
}

func validateClamdSignatureTime(now time.Time, signatureAt time.Time) error {
	if signatureAt.After(now.Add(clamdSignatureFutureSkew)) {
		return ErrScannerDefinitionsInvalid
	}
	if now.Sub(signatureAt) > clamdSignatureMaximumAge {
		return ErrScannerDefinitionsStale
	}
	return nil
}

func parseClamdScanReply(reply string) (ScanOutcome, error) {
	normalized := strings.ToLower(strings.TrimSpace(reply))
	for _, marker := range []string{
		"heuristics.limits.exceeded", "size limit exceeded", "scan size limit", "file size limit",
		"recursion limit", "maxfiles", "max files", "limits exceeded", "partial scan", "truncated",
	} {
		if strings.Contains(normalized, marker) {
			return ScannerLimitExceeded, nil
		}
	}
	if normalized == "stream: ok" {
		return ScannerClean, nil
	}
	if strings.HasPrefix(normalized, "stream: ") && strings.HasSuffix(normalized, " found") {
		return ScannerInfected, nil
	}
	return "", ErrScannerUnavailable
}

func readNullTerminated(reader io.Reader, maximum int) (string, error) {
	if reader == nil || maximum <= 0 {
		return "", io.ErrUnexpectedEOF
	}
	buffer := make([]byte, 0, 128)
	var single [1]byte
	for len(buffer) <= maximum {
		count, err := reader.Read(single[:])
		if count == 1 {
			if single[0] == 0 {
				return string(buffer), nil
			}
			buffer = append(buffer, single[0])
		}
		if err != nil {
			return "", io.ErrUnexpectedEOF
		}
	}
	return "", fmt.Errorf("%w: response exceeded bound", ErrScannerUnavailable)
}

func writeAll(writer io.Writer, body []byte) error {
	for len(body) > 0 {
		count, err := writer.Write(body)
		if err != nil {
			return err
		}
		if count <= 0 || count > len(body) {
			return io.ErrShortWrite
		}
		body = body[count:]
	}
	return nil
}

func scannerUnavailable(err error) error {
	if err == nil {
		return ErrScannerUnavailable
	}
	return fmt.Errorf("%w: %v", ErrScannerUnavailable, err)
}

func (scanner *ClamdScanner) dialCount() int {
	if scanner == nil || scanner.testDialCount == nil {
		return 0
	}
	return scanner.testDialCount()
}

var _ UploadScanner = (*ClamdScanner)(nil)
