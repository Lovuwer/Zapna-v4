package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/staffprovisioning"
)

const maximumStaffProvisionInputBytes = 16 * 1024

type environmentLookup func(string) string
type fileReader func(string, int64, int64) ([]byte, error)

type staffProvisioningService interface {
	Provision(context.Context, staffprovisioning.Request) (staffprovisioning.Result, error)
}

type serviceFactory func(
	context.Context,
	environmentLookup,
	fileReader,
) (staffProvisioningService, func(), error)

type provisionInput struct {
	TenantID    string                 `json:"tenant_id"`
	StoreID     string                 `json:"store_id"`
	OutletID    string                 `json:"outlet_id"`
	Name        string                 `json:"name"`
	PhoneE164   string                 `json:"phone_e164"`
	Role        staffprovisioning.Role `json:"role"`
	OperationID string                 `json:"operation_id"`
}

type safeProvisionOutput struct {
	ActorID  string                 `json:"actor_id"`
	TenantID string                 `json:"tenant_id"`
	StoreID  string                 `json:"store_id"`
	OutletID string                 `json:"outlet_id"`
	Role     staffprovisioning.Role `json:"role"`
	State    string                 `json:"state"`
	Replayed bool                   `json:"replayed"`
}

func main() {
	os.Exit(runCLI(
		context.Background(),
		os.Stdin,
		os.Stdout,
		os.Stderr,
		newProductionService,
		os.Getenv,
		readBoundedFile,
	))
}

func runCLI(
	ctx context.Context,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
	factory serviceFactory,
	lookup environmentLookup,
	readFile fileReader,
) int {
	correlationID := uuid.NewString()
	fail := func(reason string) int {
		_, _ = fmt.Fprintf(
			stderr,
			"staff provisioning failed reason=%s correlation_id=%s\n",
			safeProvisionFailureReason(reason),
			correlationID,
		)
		return 1
	}
	if stdin == nil || stdout == nil || stderr == nil || factory == nil {
		return fail("configuration_unavailable")
	}

	inputBytes, err := io.ReadAll(io.LimitReader(stdin, maximumStaffProvisionInputBytes+1))
	if err != nil || len(inputBytes) > maximumStaffProvisionInputBytes {
		return fail("request_invalid")
	}
	var input provisionInput
	decoder := json.NewDecoder(bytes.NewReader(inputBytes))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&input); err != nil {
		return fail("request_invalid")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fail("request_invalid")
	}
	input.OperationID = strings.TrimSpace(input.OperationID)
	if uuid.Validate(input.OperationID) != nil {
		return fail("request_invalid")
	}

	service, closeService, err := factory(ctx, lookup, readFile)
	if err != nil || service == nil || closeService == nil {
		return fail("configuration_unavailable")
	}
	defer closeService()

	result, err := service.Provision(ctx, staffprovisioning.Request{
		TenantID:       input.TenantID,
		StoreID:        input.StoreID,
		OutletID:       input.OutletID,
		Name:           input.Name,
		Phone:          input.PhoneE164,
		Role:           input.Role,
		IdempotencyKey: input.OperationID,
		RequestID:      input.OperationID,
	})
	if err != nil {
		return fail(provisionFailureReason(err))
	}
	if err := json.NewEncoder(stdout).Encode(safeProvisionOutput{
		ActorID:  result.ActorID,
		TenantID: result.TenantID,
		StoreID:  result.StoreID,
		OutletID: result.OutletID,
		Role:     result.Role,
		State:    result.State,
		Replayed: result.Replayed,
	}); err != nil {
		return fail("response_unavailable")
	}
	return 0
}

func provisionFailureReason(err error) string {
	switch {
	case errors.Is(err, staffprovisioning.ErrInvalidRequest):
		return "request_invalid"
	case errors.Is(err, staffprovisioning.ErrIdentityUnavailable):
		return "identity_unavailable"
	case errors.Is(err, staffprovisioning.ErrConflict):
		return "conflict"
	case errors.Is(err, staffprovisioning.ErrStoreUnavailable):
		return "store_unavailable"
	default:
		return "operation_unavailable"
	}
}

func safeProvisionFailureReason(reason string) string {
	switch reason {
	case "configuration_unavailable",
		"conflict",
		"identity_unavailable",
		"operation_unavailable",
		"request_invalid",
		"response_unavailable",
		"store_unavailable":
		return reason
	default:
		return "operation_unavailable"
	}
}

func newProductionService(
	ctx context.Context,
	lookup environmentLookup,
	readFile fileReader,
) (staffProvisioningService, func(), error) {
	if lookup == nil || readFile == nil {
		return nil, nil, errors.New("staff provisioning configuration unavailable")
	}
	databaseURL := strings.TrimSpace(lookup("ZAPNA_DATABASE_URL"))
	adminURL := strings.TrimSpace(lookup("ZAPNA_CORE_KRATOS_ADMIN_URL"))
	schemaID := strings.TrimSpace(lookup("ZAPNA_CORE_OWNER_SIGNUP_KRATOS_SCHEMA_ID"))
	phoneTrait := strings.TrimSpace(lookup("ZAPNA_CORE_OWNER_SIGNUP_KRATOS_PHONE_TRAIT"))
	hmacFile := strings.TrimSpace(lookup("ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET_FILE"))
	adminTokenFile := strings.TrimSpace(lookup("ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN_FILE"))
	caFile := strings.TrimSpace(lookup("ZAPNA_CORE_KRATOS_TLS_CA_FILE"))
	if databaseURL == "" || adminURL == "" || schemaID == "" || phoneTrait == "" ||
		hmacFile == "" || adminTokenFile == "" || caFile == "" {
		return nil, nil, errors.New("staff provisioning configuration unavailable")
	}

	hmacSecret, err := readFile(hmacFile, 32, 64*1024)
	if err != nil {
		return nil, nil, errors.New("staff provisioning HMAC unavailable")
	}
	hmacSecret = []byte(strings.TrimSpace(string(hmacSecret)))
	if len(hmacSecret) < 32 {
		return nil, nil, errors.New("staff provisioning HMAC unavailable")
	}
	adminToken, err := readFile(adminTokenFile, 1, 64*1024)
	if err != nil {
		return nil, nil, errors.New("staff provisioning identity authority unavailable")
	}
	adminTokenValue := strings.TrimSpace(string(adminToken))
	if adminTokenValue == "" {
		return nil, nil, errors.New("staff provisioning identity authority unavailable")
	}
	certificate, err := readFile(caFile, 1, 64*1024)
	if err != nil {
		return nil, nil, errors.New("staff provisioning identity CA unavailable")
	}
	client, err := newKratosClient(certificate)
	if err != nil {
		return nil, nil, err
	}
	identity, err := staffprovisioning.NewKratosProvisioner(staffprovisioning.KratosConfig{
		AdminURL:   adminURL,
		AdminToken: adminTokenValue,
		SchemaID:   schemaID,
		PhoneTrait: phoneTrait,
		Client:     client,
	})
	if err != nil {
		return nil, nil, errors.New("staff provisioning identity authority unavailable")
	}
	references, err := authstepup.NewReferenceHasher(hmacSecret)
	if err != nil {
		return nil, nil, errors.New("staff provisioning reference authority unavailable")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, nil, errors.New("staff provisioning database unavailable")
	}
	store := staffprovisioning.NewPostgresStore(pool, audit.NewPostgresWriter(pool))
	service := staffprovisioning.NewService(store, identity, hmacSecret, references)
	return service, pool.Close, nil
}

func newKratosClient(certificate []byte) (*http.Client, error) {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(certificate) {
		return nil, errors.New("staff provisioning identity CA unavailable")
	}
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("staff provisioning transport unavailable")
	}
	cloned := transport.Clone()
	cloned.TLSClientConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    roots,
	}
	return &http.Client{
		Transport: cloned,
		Timeout:   15 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func readBoundedFile(path string, minimum, maximum int64) ([]byte, error) {
	if !filepath.IsAbs(path) || minimum < 0 || maximum < minimum {
		return nil, errors.New("invalid private file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("open private file")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() ||
		info.Size() < minimum || info.Size() > maximum {
		return nil, errors.New("unsafe private file")
	}
	content, err := io.ReadAll(io.LimitReader(file, maximum+1))
	if err != nil || int64(len(content)) > maximum {
		return nil, errors.New("read private file")
	}
	return content, nil
}
