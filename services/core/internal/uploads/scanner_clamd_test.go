package uploads

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/observability"
)

func TestUploadScanClamdRecordsOnlyHealthAndSignatureFreshness(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	telemetry, err := NewUploadObservability("test")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 12, 10, 30, 0, 0, time.UTC)
	scanner := newTestClamdScanner(t, now, 1<<20,
		newScriptedClamdConn("PONG\x00"),
		newScriptedClamdConn("ClamAV 1.4.3/27650/Sat Jul 12 10:00:00 2026\x00"),
		newScriptedClamdConn("stream: OK\x00"),
	)
	scanner.config.Telemetry = telemetry
	if _, err := scanner.Scan(context.Background(), strings.NewReader("safe fixture")); err != nil {
		t.Fatal(err)
	}
	metricNames := map[string]bool{}
	for _, sample := range observability.StorefrontMetricSamples() {
		metricNames[sample.Name] = true
		for key, value := range sample.Labels {
			if strings.Contains(key, "version") || strings.Contains(value, "1.4.3") || strings.Contains(value, "27650") {
				t.Fatalf("scanner metric leaked version material: %#v", sample)
			}
		}
	}
	for _, name := range []string{"upload_scanner_up", "upload_scanner_signature_age_seconds", "upload_scanner_signatures_fresh"} {
		if !metricNames[name] {
			t.Fatalf("missing scanner metric %s: %#v", name, metricNames)
		}
	}
}

func TestUploadScanClamdFramingAndSafeOutcomes(t *testing.T) {
	now := time.Date(2026, 7, 12, 10, 30, 0, 0, time.UTC)
	for _, test := range []struct {
		name      string
		reply     string
		want      ScanOutcome
		wantErr   error
		forbidden string
	}{
		{name: "clean", reply: "stream: OK\x00", want: ScannerClean},
		{name: "infected", reply: "stream: Eicar-Test-Signature FOUND\x00", want: ScannerInfected, forbidden: "Eicar-Test-Signature"},
		{name: "heuristic limit before infected", reply: "stream: Heuristics.Limits.Exceeded FOUND\x00", want: ScannerLimitExceeded, forbidden: "Heuristics.Limits.Exceeded"},
		{name: "instream limit", reply: "INSTREAM size limit exceeded. ERROR\x00", want: ScannerLimitExceeded, forbidden: "size limit exceeded"},
		{name: "partial scan", reply: "stream: partial scan ERROR\x00", want: ScannerLimitExceeded, forbidden: "partial scan"},
		{name: "unknown truncated", reply: "stream: unexpected\x00", wantErr: ErrScannerUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			pingConn := newScriptedClamdConn("PONG\x00")
			versionConn := newScriptedClamdConn("ClamAV 1.4.3/27650/Sat Jul 12 10:00:00 2026\x00")
			scanConn := newScriptedClamdConn(test.reply)
			scanner := newTestClamdScanner(t, now, 1<<20, pingConn, versionConn, scanConn)
			result, err := scanner.Scan(context.Background(), strings.NewReader("safe fixture"))
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("Scan error = %v, want %v", err, test.wantErr)
				}
				return
			}
			if err != nil || result.Outcome != test.want || result.EngineVersion != "1.4.3" || result.DatabaseVersion != "27650" {
				t.Fatalf("Scan result=%#v error=%v", result, err)
			}
			if test.forbidden != "" && strings.Contains(strings.ToLower(result.String()), strings.ToLower(test.forbidden)) {
				t.Fatalf("safe result retained raw provider text %q: %s", test.forbidden, result.String())
			}
			assertClamdVersionCommands(t, pingConn.written.Bytes(), versionConn.written.Bytes())
			assertClamdInstreamFrame(t, scanConn.written.Bytes(), []byte("safe fixture"))
		})
	}
}

func TestUploadScanClamdSignatureFreshnessAndCacheBoundaries(t *testing.T) {
	base := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name    string
		version string
		wantErr error
	}{
		{name: "exactly 24 hours old", version: "ClamAV 1.4.3/27650/Sat Jul 11 12:00:00 2026\x00"},
		{name: "within future skew", version: "ClamAV 1.4.3/27650/Sun Jul 12 12:05:00 2026\x00"},
		{name: "stale", version: "ClamAV 1.4.3/27650/Sat Jul 11 11:59:59 2026\x00", wantErr: ErrScannerDefinitionsStale},
		{name: "excessively future", version: "ClamAV 1.4.3/27650/Sun Jul 12 12:05:01 2026\x00", wantErr: ErrScannerDefinitionsInvalid},
		{name: "missing timestamp", version: "ClamAV 1.4.3/27650\x00", wantErr: ErrScannerDefinitionsInvalid},
		{name: "malformed timestamp", version: "ClamAV 1.4.3/27650/not-a-time\x00", wantErr: ErrScannerDefinitionsInvalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			pingConn := newScriptedClamdConn("PONG\x00")
			versionConn := newScriptedClamdConn(test.version)
			scanConn := newScriptedClamdConn("stream: OK\x00")
			scanner := newTestClamdScanner(t, base, 1024, pingConn, versionConn, scanConn)
			_, err := scanner.Scan(context.Background(), strings.NewReader("fixture"))
			if test.wantErr == nil && err != nil {
				t.Fatalf("fresh signature rejected: %v", err)
			}
			if test.wantErr != nil && !errors.Is(err, test.wantErr) {
				t.Fatalf("signature error = %v, want %v", err, test.wantErr)
			}
		})
	}

	clock := base
	connections := []*scriptedClamdConn{
		newScriptedClamdConn("PONG\x00"),
		newScriptedClamdConn("ClamAV 1.4.3/27650/Sat Jul 11 12:04:00 2026\x00"),
		newScriptedClamdConn("stream: OK\x00"),
		newScriptedClamdConn("stream: OK\x00"),
		newScriptedClamdConn("PONG\x00"),
		newScriptedClamdConn("ClamAV 1.4.3/27651/Sun Jul 12 12:05:30 2026\x00"),
		newScriptedClamdConn("stream: OK\x00"),
		newScriptedClamdConn("PONG\x00"),
		newScriptedClamdConn("ClamAV 1.4.3/27652/Sun Jul 12 12:00:00 2026\x00"),
		newScriptedClamdConn("stream: OK\x00"),
	}
	scanner := newTestClamdScannerWithClock(t, func() time.Time { return clock }, 1024, connections...)
	if _, err := scanner.Scan(context.Background(), strings.NewReader("first")); err != nil {
		t.Fatal(err)
	}
	clock = base.Add(3 * time.Minute)
	if _, err := scanner.Scan(context.Background(), strings.NewReader("cached")); err != nil {
		t.Fatalf("valid cache rejected: %v", err)
	}
	clock = base.Add(5*time.Minute + time.Second)
	if _, err := scanner.Scan(context.Background(), strings.NewReader("network ttl expired")); err != nil {
		t.Fatalf("cache refresh failed: %v", err)
	}
	clock = base.Add(-time.Minute)
	if _, err := scanner.Scan(context.Background(), strings.NewReader("backward clock")); err != nil {
		t.Fatalf("backward-clock refetch failed: %v", err)
	}
	if got := scanner.dialCount(); got != len(connections) {
		t.Fatalf("dial count = %d, want %d; cache was extended across a boundary", got, len(connections))
	}
}

func TestUploadScanClamdRejectsOversizeAndDeadlineFailures(t *testing.T) {
	now := time.Date(2026, 7, 12, 10, 30, 0, 0, time.UTC)
	pingConn := newScriptedClamdConn("PONG\x00")
	versionConn := newScriptedClamdConn("ClamAV 1.4.3/27650/Sat Jul 12 10:00:00 2026\x00")
	scanConn := newScriptedClamdConn("stream: OK\x00")
	scanner := newTestClamdScanner(t, now, 8, pingConn, versionConn, scanConn)
	result, err := scanner.Scan(context.Background(), strings.NewReader("123456789"))
	if err != nil || result.Outcome != ScannerLimitExceeded {
		t.Fatalf("oversize result=%#v error=%v", result, err)
	}
	if bytes.Contains(scanConn.written.Bytes(), []byte("123456789")) {
		t.Fatal("oversize byte escaped the bounded stream")
	}

	scanner = newTestClamdScanner(t, now, 1024,
		&scriptedClamdConn{readErr: context.DeadlineExceeded},
	)
	if _, err := scanner.Scan(context.Background(), strings.NewReader("fixture")); !errors.Is(err, ErrScannerUnavailable) {
		t.Fatalf("deadline error = %v", err)
	}
}

func TestUploadScanClamdRechecksFreshnessAfterCleanReply(t *testing.T) {
	signatureAt := time.Date(2026, 7, 11, 10, 30, 0, 0, time.UTC)
	beforeBoundary := signatureAt.Add(24*time.Hour - time.Second)
	afterBoundary := signatureAt.Add(24*time.Hour + time.Second)
	calls := 0
	scanner := newTestClamdScannerWithClock(t, func() time.Time {
		calls++
		if calls >= 2 {
			return afterBoundary
		}
		return beforeBoundary
	}, 1024,
		newScriptedClamdConn("PONG\x00"),
		newScriptedClamdConn("ClamAV 1.4.3/27650/Sat Jul 11 10:30:00 2026\x00"),
		newScriptedClamdConn("stream: OK\x00"),
	)
	if _, err := scanner.Scan(context.Background(), strings.NewReader("boundary crossing")); !errors.Is(err, ErrScannerDefinitionsStale) {
		t.Fatalf("clean boundary-crossing scan error = %v", err)
	}
}

func newTestClamdScanner(t *testing.T, now time.Time, maximum int64, connections ...*scriptedClamdConn) *ClamdScanner {
	t.Helper()
	return newTestClamdScannerWithClock(t, func() time.Time { return now }, maximum, connections...)
}

func newTestClamdScannerWithClock(t *testing.T, now func() time.Time, maximum int64, connections ...*scriptedClamdConn) *ClamdScanner {
	t.Helper()
	scanner, err := NewClamdScanner(ClamdScannerConfig{
		Address: "private-clamd:3310", DialTimeout: 3 * time.Second, ScanTimeout: 60 * time.Second,
		MaximumStreamBytes: maximum, Now: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	next := 0
	scanner.dialContext = func(context.Context, string, string) (net.Conn, error) {
		mu.Lock()
		defer mu.Unlock()
		if next >= len(connections) {
			return nil, errors.New("unexpected clamd dial")
		}
		connection := connections[next]
		next++
		return connection, nil
	}
	scanner.testDialCount = func() int {
		mu.Lock()
		defer mu.Unlock()
		return next
	}
	return scanner
}

func assertClamdVersionCommands(t *testing.T, ping []byte, version []byte) {
	t.Helper()
	if string(ping) != "zPING\x00" || string(version) != "zVERSION\x00" {
		t.Fatalf("version commands = %q/%q", ping, version)
	}
}

func assertClamdInstreamFrame(t *testing.T, written []byte, body []byte) {
	t.Helper()
	if !bytes.HasPrefix(written, []byte("zINSTREAM\x00")) {
		t.Fatalf("INSTREAM prefix = %q", written)
	}
	written = written[len("zINSTREAM\x00"):]
	var reconstructed bytes.Buffer
	for {
		if len(written) < 4 {
			t.Fatalf("truncated chunk header: %q", written)
		}
		length := int(binary.BigEndian.Uint32(written[:4]))
		written = written[4:]
		if length == 0 {
			break
		}
		if length > 64*1024 || length > len(written) {
			t.Fatalf("invalid chunk length %d", length)
		}
		reconstructed.Write(written[:length])
		written = written[length:]
	}
	if len(written) != 0 || !bytes.Equal(reconstructed.Bytes(), body) {
		t.Fatalf("INSTREAM body = %q trailing=%q", reconstructed.Bytes(), written)
	}
}

type scriptedClamdConn struct {
	read    *bytes.Reader
	readErr error
	written bytes.Buffer
	closed  bool
}

func newScriptedClamdConn(response string) *scriptedClamdConn {
	return &scriptedClamdConn{read: bytes.NewReader([]byte(response))}
}

func (connection *scriptedClamdConn) Read(body []byte) (int, error) {
	if connection.readErr != nil {
		return 0, connection.readErr
	}
	if connection.read == nil {
		return 0, io.EOF
	}
	return connection.read.Read(body)
}

func (connection *scriptedClamdConn) Write(body []byte) (int, error) {
	return connection.written.Write(body)
}

func (connection *scriptedClamdConn) Close() error          { connection.closed = true; return nil }
func (*scriptedClamdConn) LocalAddr() net.Addr              { return clamdTestAddr("local") }
func (*scriptedClamdConn) RemoteAddr() net.Addr             { return clamdTestAddr("remote") }
func (*scriptedClamdConn) SetDeadline(time.Time) error      { return nil }
func (*scriptedClamdConn) SetReadDeadline(time.Time) error  { return nil }
func (*scriptedClamdConn) SetWriteDeadline(time.Time) error { return nil }

type clamdTestAddr string

func (address clamdTestAddr) Network() string { return "tcp" }
func (address clamdTestAddr) String() string  { return string(address) }
