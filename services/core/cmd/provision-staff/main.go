package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/staffprovisioning"
)

const (
	databaseURLEnv         = "ZAPNA_CORE_DATABASE_URL"
	staffPhoneEnv          = "ZAPNA_PILOT_STAFF_PHONE_E164"
	staffDisplayNameEnv    = "ZAPNA_PILOT_STAFF_DISPLAY_NAME"
	staffPhoneHMACKeyEnv   = "ZAPNA_STAFF_PHONE_HMAC_KEY_B64"
	staffIdempotencyKeyEnv = "ZAPNA_PILOT_STAFF_IDEMPOTENCY_KEY"
	authReferenceSecretEnv = "ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET"
	kratosAdminURLEnv      = "ZAPNA_CORE_KRATOS_ADMIN_URL"
	kratosAdminTokenEnv    = "ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN"
	kratosSchemaIDEnv      = "ZAPNA_CORE_OWNER_SIGNUP_KRATOS_SCHEMA_ID"
	kratosPhoneTraitEnv    = "ZAPNA_CORE_OWNER_SIGNUP_KRATOS_PHONE_TRAIT"
)

type commandConfig struct {
	tenantID         string
	storeID          string
	outletID         string
	role             staffprovisioning.Role
	displayName      string
	phone            string
	idempotencyKey   string
	databaseURL      string
	phoneHMACKey     []byte
	referenceSecret  string
	kratosAdminURL   string
	kratosAdminToken string
	kratosSchemaID   string
	kratosPhoneTrait string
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
	if err := run(
		context.Background(),
		os.Args[1:],
		os.Getenv,
		os.Stdout,
	); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "pilot staff provisioning failed")
		os.Exit(1)
	}
}

func run(
	ctx context.Context,
	args []string,
	getenv func(string) string,
	stdout io.Writer,
) error {
	config, err := loadCommandConfig(args, getenv)
	if err != nil {
		return err
	}
	references, err := authstepup.NewReferenceHasher(
		[]byte(config.referenceSecret),
	)
	if err != nil {
		return errors.New("configure staff reference protection")
	}
	kratos, err := staffprovisioning.NewKratosProvisioner(
		staffprovisioning.KratosConfig{
			AdminURL:   config.kratosAdminURL,
			AdminToken: config.kratosAdminToken,
			SchemaID:   config.kratosSchemaID,
			PhoneTrait: config.kratosPhoneTrait,
			Client:     &http.Client{Timeout: 15 * time.Second},
		},
	)
	if err != nil {
		return errors.New("configure staff identity provider")
	}
	pool, err := pgxpool.New(ctx, config.databaseURL)
	if err != nil {
		return errors.New("connect staff provisioning store")
	}
	defer pool.Close()
	store := staffprovisioning.NewPostgresStore(
		pool,
		audit.NewPostgresWriter(pool),
	)
	service := staffprovisioning.NewService(
		store,
		kratos,
		config.phoneHMACKey,
		references,
	)
	result, err := service.Provision(ctx, staffprovisioning.Request{
		TenantID:       config.tenantID,
		StoreID:        config.storeID,
		OutletID:       config.outletID,
		Name:           config.displayName,
		Phone:          config.phone,
		Role:           config.role,
		IdempotencyKey: config.idempotencyKey,
		RequestID:      uuid.NewString(),
	})
	if err != nil {
		return errors.New("provision staff identity")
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
		return errors.New("write safe staff receipt")
	}
	return nil
}

func loadCommandConfig(
	args []string,
	getenv func(string) string,
) (commandConfig, error) {
	flags := flag.NewFlagSet("provision-staff", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var config commandConfig
	var role string
	flags.StringVar(&config.tenantID, "tenant-id", "", "pilot tenant UUID")
	flags.StringVar(&config.storeID, "store-id", "", "pilot store UUID")
	flags.StringVar(&config.outletID, "outlet-id", "", "pilot outlet UUID")
	flags.StringVar(&role, "role", "", "operator, picker, or rider")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return commandConfig{}, errors.New("invalid staff provisioning arguments")
	}
	config.tenantID = strings.TrimSpace(config.tenantID)
	config.storeID = strings.TrimSpace(config.storeID)
	config.outletID = strings.TrimSpace(config.outletID)
	config.role = staffprovisioning.Role(strings.TrimSpace(role))
	config.displayName = strings.TrimSpace(getenv(staffDisplayNameEnv))
	config.phone = strings.TrimSpace(getenv(staffPhoneEnv))
	config.idempotencyKey = strings.TrimSpace(getenv(staffIdempotencyKeyEnv))
	config.databaseURL = strings.TrimSpace(getenv(databaseURLEnv))
	config.referenceSecret = strings.TrimSpace(getenv(authReferenceSecretEnv))
	config.kratosAdminURL = strings.TrimSpace(getenv(kratosAdminURLEnv))
	config.kratosAdminToken = strings.TrimSpace(getenv(kratosAdminTokenEnv))
	config.kratosSchemaID = strings.TrimSpace(getenv(kratosSchemaIDEnv))
	config.kratosPhoneTrait = strings.TrimSpace(getenv(kratosPhoneTraitEnv))
	encodedPhoneKey := strings.TrimSpace(getenv(staffPhoneHMACKeyEnv))
	phoneKey, err := base64.StdEncoding.DecodeString(encodedPhoneKey)
	if err != nil {
		return commandConfig{}, errors.New("invalid staff phone protection key")
	}
	config.phoneHMACKey = phoneKey

	if uuid.Validate(config.tenantID) != nil ||
		uuid.Validate(config.storeID) != nil ||
		uuid.Validate(config.outletID) != nil ||
		(config.role != staffprovisioning.RoleOperator &&
			config.role != staffprovisioning.RolePicker &&
			config.role != staffprovisioning.RoleRider) ||
		len(config.displayName) < 2 ||
		config.phone == "" ||
		config.idempotencyKey == "" ||
		config.databaseURL == "" ||
		len(config.phoneHMACKey) < 32 ||
		len(config.referenceSecret) < 32 ||
		config.kratosAdminURL == "" ||
		config.kratosAdminToken == "" ||
		config.kratosSchemaID == "" ||
		config.kratosPhoneTrait == "" {
		return commandConfig{}, errors.New(
			"incomplete staff provisioning configuration",
		)
	}
	return config, nil
}
