//go:build integration

package uploads

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClamdIntegrationCleanEICARLimitAndOutage(t *testing.T) {
	address := os.Getenv("ZAPNA_TEST_CLAMD_ADDRESS")
	if address == "" {
		t.Skip("ZAPNA_TEST_CLAMD_ADDRESS is not set")
	}
	scanner, err := NewClamdScanner(ClamdScannerConfig{
		Address: address, DialTimeout: 2 * time.Second, ScanTimeout: 15 * time.Second,
		MaximumStreamBytes: 5 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		body []byte
		want ScanOutcome
	}{
		{name: "clean", body: []byte("bounded clean upload fixture"), want: ScannerClean},
		{name: "EICAR", body: []byte("X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*"), want: ScannerInfected},
		{name: "clamd stream limit", body: bytes.Repeat([]byte{'x'}, 4*1024*1024+1), want: ScannerLimitExceeded},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := scanner.Scan(context.Background(), bytes.NewReader(test.body))
			if err != nil || result.Outcome != test.want {
				t.Fatalf("outcome=%s error=%v", result.Outcome, err)
			}
			if strings.Contains(result.String(), "EICAR") || strings.Contains(result.String(), "Heuristics") {
				t.Fatalf("scan result retained raw provider data: %s", result.String())
			}
		})
	}

	outage, err := NewClamdScanner(ClamdScannerConfig{
		Address: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, ScanTimeout: time.Second,
		MaximumStreamBytes: 5 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := outage.Scan(context.Background(), strings.NewReader("clean")); !errors.Is(err, ErrScannerUnavailable) {
		t.Fatalf("outage error = %v", err)
	}
}

func TestClamdSignatureFreshnessIntegration(t *testing.T) {
	address := os.Getenv("ZAPNA_TEST_CLAMD_ADDRESS")
	if address == "" {
		t.Skip("ZAPNA_TEST_CLAMD_ADDRESS is not set")
	}
	now := time.Now().UTC()
	scanner, err := NewClamdScanner(ClamdScannerConfig{
		Address: address, DialTimeout: 2 * time.Second, ScanTimeout: 15 * time.Second,
		MaximumStreamBytes: 5 * 1024 * 1024, Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	version, err := scanner.freshVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := validateClamdSignatureTime(version.signatureAt.Add(24*time.Hour), version.signatureAt); err != nil {
		t.Fatalf("exact freshness boundary: %v", err)
	}
	if err := validateClamdSignatureTime(version.signatureAt.Add(24*time.Hour+time.Nanosecond), version.signatureAt); !errors.Is(err, ErrScannerDefinitionsStale) {
		t.Fatalf("past freshness boundary error = %v", err)
	}
}

func TestClamdSignatureFreshnessRealProviderFaultMatrixIntegration(t *testing.T) {
	upstream := os.Getenv("ZAPNA_TEST_CLAMD_ADDRESS")
	if upstream == "" {
		t.Skip("ZAPNA_TEST_CLAMD_ADDRESS is not set")
	}
	now := time.Now().UTC()
	for _, test := range []struct {
		name      string
		transform func(string) string
		wantErr   error
	}{
		{name: "fresh", transform: func(reply string) string { return reply }},
		{name: "stale", transform: func(string) string {
			return "ClamAV 1.4.5/real-provider/" + now.Add(-25*time.Hour).Format(clamdVersionTimestampLayout)
		}, wantErr: ErrScannerDefinitionsStale},
		{name: "malformed", transform: func(string) string { return "ClamAV malformed" }, wantErr: ErrScannerDefinitionsInvalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			proxy := startRealClamdFaultProxy(t, upstream, test.transform, nil, 0)
			scanner := newIntegrationClamdScanner(t, proxy.address, func() time.Time { return now }, time.Second)
			_, err := scanner.freshVersion(context.Background())
			if test.wantErr == nil && err != nil {
				t.Fatal(err)
			}
			if test.wantErr != nil && !errors.Is(err, test.wantErr) {
				t.Fatalf("freshVersion error=%v want=%v", err, test.wantErr)
			}
			if proxy.versionCount() != 1 {
				t.Fatalf("real upstream VERSION count=%d", proxy.versionCount())
			}
		})
	}

	proxy := startRealClamdFaultProxy(t, upstream, nil, nil, 0)
	clock := now
	scanner := newIntegrationClamdScanner(t, proxy.address, func() time.Time { return clock }, time.Second)
	version, err := scanner.freshVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	clock = now.Add(4 * time.Minute)
	if _, err := scanner.freshVersion(context.Background()); err != nil {
		t.Fatal(err)
	}
	if proxy.versionCount() != 1 {
		t.Fatalf("network cache was not reused: VERSION count=%d", proxy.versionCount())
	}
	clock = now.Add(6 * time.Minute)
	if _, err := scanner.freshVersion(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock = now.Add(-time.Minute)
	if _, err := scanner.freshVersion(context.Background()); err != nil {
		t.Fatal(err)
	}
	if proxy.versionCount() != 3 {
		t.Fatalf("cache expiry/clock jump did not refetch: VERSION count=%d", proxy.versionCount())
	}

	boundaryProxy := startRealClamdFaultProxy(t, upstream, nil, nil, 0)
	boundaryClock := version.signatureAt.Add(24*time.Hour - time.Minute)
	boundaryScanner := newIntegrationClamdScanner(t, boundaryProxy.address, func() time.Time { return boundaryClock }, time.Second)
	if _, err := boundaryScanner.freshVersion(context.Background()); err != nil {
		t.Fatal(err)
	}
	boundaryClock = boundaryClock.Add(2 * time.Minute)
	if _, err := boundaryScanner.freshVersion(context.Background()); !errors.Is(err, ErrScannerDefinitionsStale) {
		t.Fatalf("hard boundary error=%v", err)
	}
	if boundaryProxy.versionCount() != 2 {
		t.Fatalf("24-hour boundary did not override network cache: VERSION count=%d", boundaryProxy.versionCount())
	}
}

func TestClamdRealProviderTimeoutAndMalformedScanIntegration(t *testing.T) {
	upstream := os.Getenv("ZAPNA_TEST_CLAMD_ADDRESS")
	if upstream == "" {
		t.Skip("ZAPNA_TEST_CLAMD_ADDRESS is not set")
	}
	for _, test := range []struct {
		name      string
		transform func(string) string
		delay     time.Duration
	}{
		{name: "malformed scan reply", transform: func(string) string { return "stream: malformed real-provider reply" }},
		{name: "scan timeout", delay: 200 * time.Millisecond},
	} {
		t.Run(test.name, func(t *testing.T) {
			proxy := startRealClamdFaultProxy(t, upstream, nil, test.transform, test.delay)
			scanner := newIntegrationClamdScanner(t, proxy.address, time.Now, 50*time.Millisecond)
			if _, err := scanner.Scan(context.Background(), strings.NewReader("clean fixture")); !errors.Is(err, ErrScannerUnavailable) {
				t.Fatalf("scan error=%v", err)
			}
			if proxy.scanCount() != 1 {
				t.Fatalf("real upstream scan count=%d", proxy.scanCount())
			}
		})
	}
}

func newIntegrationClamdScanner(t *testing.T, address string, now func() time.Time, scanTimeout time.Duration) *ClamdScanner {
	t.Helper()
	scanner, err := NewClamdScanner(ClamdScannerConfig{
		Address: address, DialTimeout: time.Second, ScanTimeout: scanTimeout,
		MaximumStreamBytes: 5 * 1024 * 1024, Now: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return scanner
}

type realClamdFaultProxy struct {
	address          string
	upstream         string
	listener         net.Listener
	versionTransform func(string) string
	scanTransform    func(string) string
	scanDelay        time.Duration
	mu               sync.Mutex
	versions         int
	scans            int
}

func startRealClamdFaultProxy(t *testing.T, upstream string, versionTransform, scanTransform func(string) string, scanDelay time.Duration) *realClamdFaultProxy {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	proxy := &realClamdFaultProxy{
		address: listener.Addr().String(), upstream: upstream, listener: listener,
		versionTransform: versionTransform, scanTransform: scanTransform, scanDelay: scanDelay,
	}
	t.Cleanup(func() { _ = listener.Close() })
	go proxy.serve()
	return proxy
}

func (proxy *realClamdFaultProxy) serve() {
	for {
		client, err := proxy.listener.Accept()
		if err != nil {
			return
		}
		go proxy.handle(client)
	}
}

func (proxy *realClamdFaultProxy) handle(client net.Conn) {
	defer client.Close()
	reader := bufio.NewReader(client)
	command, err := reader.ReadString(0)
	if err != nil {
		return
	}
	upstream, err := net.DialTimeout("tcp", proxy.upstream, time.Second)
	if err != nil {
		return
	}
	defer upstream.Close()
	if _, err := io.WriteString(upstream, command); err != nil {
		return
	}
	if command == "zINSTREAM\x00" {
		proxy.incrementScan()
		for {
			var header [4]byte
			if _, err := io.ReadFull(reader, header[:]); err != nil {
				return
			}
			if _, err := upstream.Write(header[:]); err != nil {
				return
			}
			length := int(binary.BigEndian.Uint32(header[:]))
			if length == 0 {
				break
			}
			if _, err := io.CopyN(upstream, reader, int64(length)); err != nil {
				return
			}
		}
	}
	reply, err := readNullTerminated(upstream, clamdMaximumResponseBytes)
	if err != nil {
		return
	}
	if command == "zVERSION\x00" {
		proxy.incrementVersion()
		if proxy.versionTransform != nil {
			reply = proxy.versionTransform(reply)
		}
	}
	if command == "zINSTREAM\x00" {
		if proxy.scanDelay > 0 {
			time.Sleep(proxy.scanDelay)
		}
		if proxy.scanTransform != nil {
			reply = proxy.scanTransform(reply)
		}
	}
	_, _ = client.Write(append([]byte(reply), 0))
}

func (proxy *realClamdFaultProxy) incrementVersion() {
	proxy.mu.Lock()
	proxy.versions++
	proxy.mu.Unlock()
}
func (proxy *realClamdFaultProxy) incrementScan() { proxy.mu.Lock(); proxy.scans++; proxy.mu.Unlock() }
func (proxy *realClamdFaultProxy) versionCount() int {
	proxy.mu.Lock()
	defer proxy.mu.Unlock()
	return proxy.versions
}
func (proxy *realClamdFaultProxy) scanCount() int {
	proxy.mu.Lock()
	defer proxy.mu.Unlock()
	return proxy.scans
}

func TestClamdIntegrationArchiveLimitsFailClosed(t *testing.T) {
	address := os.Getenv("ZAPNA_TEST_CLAMD_ADDRESS")
	if address == "" {
		t.Skip("ZAPNA_TEST_CLAMD_ADDRESS is not set")
	}
	scanner, err := NewClamdScanner(ClamdScannerConfig{
		Address: address, DialTimeout: 2 * time.Second, ScanTimeout: 15 * time.Second,
		MaximumStreamBytes: 5 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	nested := zipIntegrationFixture(t, map[string][]byte{"level-1.zip": zipIntegrationFixture(t, map[string][]byte{
		"level-2.zip": zipIntegrationFixture(t, map[string][]byte{
			"level-3.zip": zipIntegrationFixture(t, map[string][]byte{"leaf.txt": []byte("clean")}),
		}),
	})})
	fixtures := map[string][]byte{
		"nested recursion": nested,
		"file count": zipIntegrationFixture(t, map[string][]byte{
			"one.txt": []byte("1"), "two.txt": []byte("2"), "three.txt": []byte("3"), "four.txt": []byte("4"),
		}),
		"expanded scan size": zipIntegrationFixture(t, map[string][]byte{
			"one.bin": bytes.Repeat([]byte{0}, 800*1024), "two.bin": bytes.Repeat([]byte{0}, 800*1024), "three.bin": bytes.Repeat([]byte{0}, 800*1024),
		}),
		"inner file size": zipIntegrationFixture(t, map[string][]byte{
			"large.bin": deterministicNoise(1024*1024 + 1),
		}),
	}
	for name, fixture := range fixtures {
		t.Run(name, func(t *testing.T) {
			result, err := scanner.Scan(context.Background(), bytes.NewReader(fixture))
			if err != nil || result.Outcome != ScannerLimitExceeded {
				t.Fatalf("outcome=%s error=%v", result.Outcome, err)
			}
			if strings.Contains(result.String(), "Heuristics") || strings.Contains(result.String(), name) {
				t.Fatalf("bounded result retained provider detail: %s", result.String())
			}
		})
	}
}

func deterministicNoise(size int) []byte {
	result := make([]byte, size)
	state := uint32(0x9e3779b9)
	for index := range result {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		result[index] = byte(state)
	}
	return result
}

func zipIntegrationFixture(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, body := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestUploadProcessProviderIntegration(t *testing.T) {
	address := os.Getenv("ZAPNA_TEST_CLAMD_ADDRESS")
	if address == "" {
		t.Skip("ZAPNA_TEST_CLAMD_ADDRESS is not set")
	}
	fixture := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	fixture.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, fixture); err != nil {
		t.Fatal(err)
	}
	scanner, err := NewClamdScanner(ClamdScannerConfig{
		Address: address, DialTimeout: 2 * time.Second, ScanTimeout: 15 * time.Second,
		MaximumStreamBytes: 5 * 1024 * 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := scanner.Scan(context.Background(), bytes.NewReader(encoded.Bytes()))
	if err != nil || result.Outcome != ScannerClean {
		t.Fatalf("provider scan outcome=%s error=%v", result.Outcome, err)
	}
	processed, err := NormalizeProductImage(bytes.NewReader(encoded.Bytes()), MIMEImagePNG)
	if err != nil || len(processed.Variants) != 3 {
		t.Fatalf("processed=%#v error=%v", processed, err)
	}
}
