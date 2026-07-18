package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/safefile"
	"github.com/zapna/core/internal/serviceauth"
	"github.com/zapna/core/internal/uploads"
)

const (
	activationCredentialFileEnvironment = "ZAPNA_UPLOAD_VARIANT_ACTIVATION_TOKEN_FILE" // #nosec G101 -- environment variable name, not credential material.
	activationDatabaseFileEnvironment   = "ZAPNA_UPLOAD_VARIANT_ACTIVATION_DATABASE_URL_FILE"
	activationKeyringFileEnvironment    = "ZAPNA_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE"
)

type variantActivationAuthorization struct {
	Version             string `json:"version"`
	ActorID             string `json:"actor_id"`
	Capability          string `json:"capability"`
	TokenSHA256         string `json:"token_sha256"`
	TenantID            string `json:"tenant_id"`
	StoreID             string `json:"store_id"`
	OutletID            string `json:"outlet_id"`
	RevocationID        string `json:"revocation_id"`
	ImageWorkersStopped bool   `json:"image_workers_stopped"`
}

func parseVariantActivationAuthorization(data []byte, fixedScope uploads.Scope, credential string) (variantActivationAuthorization, error) {
	var authorization variantActivationAuthorization
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&authorization); err != nil {
		return variantActivationAuthorization{}, errors.New("activation authorization invalid")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return variantActivationAuthorization{}, errors.New("activation authorization invalid")
	}
	authorizedScope := uploads.Scope{TenantID: authorization.TenantID, StoreID: authorization.StoreID, OutletID: authorization.OutletID}
	if authorization.Version != "v1" || authorization.ActorID != uploads.VariantActivationActorID ||
		authorization.Capability != uploads.VariantActivationCapability || !fixedScope.CanonicalUUIDs() ||
		!authorizedScope.Matches(fixedScope) || !authorization.ImageWorkersStopped ||
		!exactBounded(authorization.RevocationID, 128) || credential == "" {
		return variantActivationAuthorization{}, errors.New("activation authorization denied")
	}
	identity, err := serviceauth.NewScopedServiceIdentity(serviceauth.ScopedServiceIdentityConfig{
		ActorID: authorization.ActorID, Capability: authorization.Capability,
		TokenSHA256: authorization.TokenSHA256, Scope: authorizedScope,
	})
	if err != nil || identity.AuthenticateBearer("Bearer "+credential, uploads.VariantActivationCapability, fixedScope) != nil {
		return variantActivationAuthorization{}, errors.New("activation authorization denied")
	}
	return authorization, nil
}

func exactBounded(value string, maximum int) bool {
	return value != "" && len(value) <= maximum && value == strings.TrimSpace(value)
}

func variantActivationExitCode(report uploads.VariantActivationReport, err error) int {
	if err != nil || !report.Complete || report.Remaining != 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(runVariantActivation(os.Args[1:]))
}

func runVariantActivation(arguments []string) int {
	flags := flag.NewFlagSet("upload-variant-activate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	authorizationFile := flags.String("authorization-file", "", "mounted one-time activation authorization")
	reportFile := flags.String("report", "", "activation report output")
	batchSize := flags.Int("batch-size", 25, "transactional activation batch size")
	if flags.Parse(arguments) != nil || flags.NArg() != 0 || !exactBounded(*authorizationFile, 4096) ||
		!exactBounded(*reportFile, 4096) || *batchSize < 1 || *batchSize > 100 {
		return 2
	}

	scope := uploads.Scope{
		TenantID: strings.TrimSpace(os.Getenv("ZAPNA_UPLOAD_VARIANT_ACTIVATION_TENANT_ID")),
		StoreID:  strings.TrimSpace(os.Getenv("ZAPNA_UPLOAD_VARIANT_ACTIVATION_STORE_ID")),
		OutletID: strings.TrimSpace(os.Getenv("ZAPNA_UPLOAD_VARIANT_ACTIVATION_OUTLET_ID")),
	}
	authorizationData, err := safefile.ReadExactLineWithinParent(*authorizationFile, 8192)
	if err != nil {
		return 1
	}
	credential, err := readMountedActivationSecretLine(os.Getenv(activationCredentialFileEnvironment), 4096)
	if err != nil {
		return 1
	}
	authorization, err := parseVariantActivationAuthorization(authorizationData, scope, credential)
	if err != nil {
		return 1
	}

	ctx := context.Background()
	databaseURL, err := readMountedActivationSecretLine(os.Getenv(activationDatabaseFileEnvironment), 4096)
	if err != nil {
		return 1
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return 1
	}
	defer pool.Close()
	keyring, err := activationStorageReferenceKeyring(os.Getenv(activationKeyringFileEnvironment))
	if err != nil {
		return 1
	}
	storage, err := uploads.NewS3Storage(ctx, activationS3StorageConfig(), keyring)
	if err != nil {
		return 1
	}
	service, err := uploads.NewVariantActivationService(uploads.VariantActivationServiceConfig{
		Store: uploads.NewPostgresUploadStore(pool), Storage: storage, Scope: scope,
		ActorID: authorization.ActorID, ImageWorkersStopped: authorization.ImageWorkersStopped, BatchSize: int32(*batchSize),
	})
	if err != nil {
		return 1
	}
	report, activationErr := service.Activate(ctx, uuid.NewString())
	if writeVariantActivationReport(*reportFile, report) != nil {
		return 1
	}
	return variantActivationExitCode(report, activationErr)
}

func readMountedActivationSecretLine(path string, maximum int) (string, error) {
	data, err := safefile.ReadExactLineWithinParent(path, maximum)
	if err != nil {
		return "", errors.New("mounted activation secret unavailable")
	}
	return string(data), nil
}

func activationStorageReferenceKeyring(path string) (*uploads.StorageReferenceKeyring, error) {
	return uploads.LoadStorageReferenceKeyringFile(path)
}

func activationS3StorageConfig() uploads.S3StorageConfig {
	allowInsecure, _ := strconv.ParseBool(strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_ALLOW_INSECURE_TEST_ENDPOINT")))
	return uploads.S3StorageConfig{
		Region: strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_REGION")), Bucket: strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_BUCKET")),
		KMSKeyID: strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID")), RawPrefix: environmentDefault("ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX", "raw"),
		VariantPrefix: environmentDefault("ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX", "variants"), TransferTTL: 10 * time.Minute,
		Environment: environmentDefault("ZAPNA_CORE_ENVIRONMENT", "local"), Endpoint: strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_ENDPOINT")),
		AddressingStyle:           uploads.S3AddressingStyle(strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE"))),
		AllowInsecureTestEndpoint: allowInsecure, TLSCAFile: strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE")),
		PublicBaseURL: strings.TrimSpace(os.Getenv("ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL")),
	}
}

func environmentDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func writeVariantActivationReport(path string, report uploads.VariantActivationReport) error {
	directory := filepath.Dir(path)
	temporary, err := os.CreateTemp(directory, ".variant-activation-*.json")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	encoder := json.NewEncoder(temporary)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("publish activation report: %w", err)
	}
	return nil
}
