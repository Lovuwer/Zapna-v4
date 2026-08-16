package uploadrc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/transporttls"
	"github.com/zapna/core/internal/uploads"
)

func TestDiagnoseSignedUploadRetainsOnlyBoundedProviderFacts(t *testing.T) {
	const privateBody = "provider-private-detail-must-not-escape"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, privateBody, http.StatusForbidden)
	}))
	defer server.Close()

	diagnostic := diagnoseSignedUpload(
		context.Background(),
		server.Client(),
		uploads.UploadTransferTarget{
			URL:    server.URL,
			Fields: map[string]string{"policy": "opaque-private-field"},
		},
		DeterministicCandidatePNG(),
	)
	if diagnostic.Category != "provider-status" || diagnostic.Status != http.StatusForbidden {
		t.Fatalf("diagnostic category/status = %s/%d", diagnostic.Category, diagnostic.Status)
	}
	if len(diagnostic.ResponseSHA256) != 64 || diagnostic.ResponseBytes == 0 || diagnostic.Truncated {
		t.Fatalf("diagnostic response facts = %#v", diagnostic)
	}
	if strings.Contains(diagnostic.Error(), privateBody) ||
		strings.Contains(diagnostic.Error(), "opaque-private-field") ||
		strings.Contains(diagnostic.Error(), server.URL) {
		t.Fatalf("diagnostic leaked private detail: %q", diagnostic.Error())
	}
}

// TestProductionCacheTransferDiagnostic is an opt-in retained-stack diagnostic.
// It emits only an allowlisted category, HTTP status, bounded response length,
// and SHA-256. It never emits the signed target, fields, response body, or
// wrapped provider/transport error.
func TestProductionCacheTransferDiagnostic(t *testing.T) {
	if os.Getenv("ZAPNA_UPLOAD_RC_TRANSFER_DIAGNOSTIC") != "true" {
		t.Skip("retained cache transfer diagnostic is not enabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	config, err := LoadCandidateRuntimeConfig(os.Getenv)
	if err != nil {
		t.Fatal("cache transfer diagnostic category=configuration")
	}
	keyring, err := loadCandidateStorageReferenceKeyring(config)
	if err != nil {
		t.Fatal("cache transfer diagnostic category=configuration")
	}
	pool, err := pgxpool.New(ctx, config.DatabaseURL)
	if err != nil {
		t.Fatal("cache transfer diagnostic category=database")
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal("cache transfer diagnostic category=database")
	}
	storage, err := uploads.NewS3Storage(ctx, config.Storage, keyring)
	if err != nil {
		t.Fatal("cache transfer diagnostic category=storage-configuration")
	}
	client, err := transporttls.NewClient(config.Storage.TLSCAFile)
	if err != nil {
		t.Fatal("cache transfer diagnostic category=tls-configuration")
	}
	client.Timeout = 30 * time.Second
	store := uploads.NewPostgresUploadStore(pool)
	creator := uploads.NewUploadService(uploads.UploadServiceConfig{Transactions: store, Storage: storage})
	finalizer := uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
		Store: store, Storage: storage, ExecutorActorID: config.FinalizerActorID,
	})
	_, err = SeedCacheCandidate(ctx, uuid.NewString(), CandidateDependencies{
		Bootstrap: func(ctx context.Context, scope uploads.Scope, actorID string) error {
			return bootstrapSyntheticCacheScope(ctx, pool, scope, actorID)
		},
		Create: creator.Create,
		Transfer: func(ctx context.Context, target uploads.UploadTransferTarget, body []byte) error {
			diagnostic := diagnoseSignedUpload(ctx, client, target, body)
			if diagnostic.Category != "success" {
				return diagnostic
			}
			return nil
		},
		Finalize: finalizer.Finalize,
	})
	if err == nil {
		t.Log("cache transfer diagnostic category=success")
		return
	}
	var diagnostic cacheTransferDiagnostic
	if errors.As(err, &diagnostic) {
		t.Fatalf(
			"cache transfer diagnostic category=%s status=%d response_sha256=%s response_bytes=%d truncated=%t",
			diagnostic.Category,
			diagnostic.Status,
			diagnostic.ResponseSHA256,
			diagnostic.ResponseBytes,
			diagnostic.Truncated,
		)
	}
	t.Fatalf("cache transfer diagnostic category=workflow stage=%s", CandidateFailureStageOf(err))
}

type cacheTransferDiagnostic struct {
	Category       string
	Status         int
	ResponseSHA256 string
	ResponseBytes  int
	Truncated      bool
}

func (diagnostic cacheTransferDiagnostic) Error() string {
	return "cache transfer diagnostic"
}

func diagnoseSignedUpload(
	ctx context.Context,
	client *http.Client,
	target uploads.UploadTransferTarget,
	body []byte,
) cacheTransferDiagnostic {
	if client == nil || strings.TrimSpace(target.URL) == "" || len(target.Fields) == 0 || len(body) == 0 {
		return cacheTransferDiagnostic{Category: "request"}
	}
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)
	keys := make([]string, 0, len(target.Fields))
	for key := range target.Fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := writer.WriteField(key, target.Fields[key]); err != nil {
			return cacheTransferDiagnostic{Category: "multipart"}
		}
	}
	file, err := writer.CreateFormFile("file", "cache-candidate.png")
	if err != nil {
		return cacheTransferDiagnostic{Category: "multipart"}
	}
	if _, err := file.Write(body); err != nil {
		return cacheTransferDiagnostic{Category: "multipart"}
	}
	if err := writer.Close(); err != nil {
		return cacheTransferDiagnostic{Category: "multipart"}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, &requestBody)
	if err != nil {
		return cacheTransferDiagnostic{Category: "request"}
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := client.Do(request)
	if err != nil {
		return cacheTransferDiagnostic{Category: safeTransportCategory(err)}
	}
	defer response.Body.Close()
	responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, 4097))
	if readErr != nil {
		return cacheTransferDiagnostic{Category: "response-read", Status: response.StatusCode}
	}
	truncated := len(responseBody) > 4096
	if truncated {
		responseBody = responseBody[:4096]
	}
	responseHash := sha256.Sum256(responseBody)
	diagnostic := cacheTransferDiagnostic{
		Category:       "success",
		Status:         response.StatusCode,
		ResponseSHA256: hex.EncodeToString(responseHash[:]),
		ResponseBytes:  len(responseBody),
		Truncated:      truncated,
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		diagnostic.Category = "provider-status"
	}
	return diagnostic
}

func safeTransportCategory(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "transport-timeout"
	}
	var dnsError *net.DNSError
	if errors.As(err, &dnsError) {
		return "transport-dns"
	}
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		return "transport-timeout"
	}
	if strings.Contains(strings.ToLower(fmt.Sprintf("%T", err)), "tls") {
		return "transport-tls"
	}
	return "transport"
}
