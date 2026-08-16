package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/owneronboarding"
)

const (
	databaseURLEnv = "ZAPNA_CORE_DATABASE_URL"
	phoneHMACEnv   = "ZAPNA_OWNER_INVITE_PHONE_HMAC_KEY_B64"
	ownerPhoneEnv  = "ZAPNA_PILOT_OWNER_PHONE_E164"
)

type commandConfig struct {
	supermarketRef string
	storeName      string
	secretFile     string
	ownerPhone     string
	databaseURL    string
	phoneHMACKey   []byte
	expiresIn      time.Duration
}

type safeProvisionOutput struct {
	InvitationID    string    `json:"invitation_id"`
	PhoneBindingRef string    `json:"phone_binding_ref"`
	State           string    `json:"state"`
	ExpiresAt       time.Time `json:"expires_at"`
	SecretFile      string    `json:"secret_file"`
}

type secretFilePayload struct {
	InvitationID string    `json:"invitation_id"`
	InviteSecret string    `json:"invite_secret"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Getenv, os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "owner invite provisioning failed")
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	config, err := loadCommandConfig(args, getenv)
	if err != nil {
		return err
	}

	secretFile, err := os.OpenFile(
		config.secretFile,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o600,
	)
	if err != nil {
		return errors.New("create exclusive invite secret file")
	}
	removeSecretFile := true
	defer func() {
		_ = secretFile.Close()
		if removeSecretFile {
			_ = os.Remove(config.secretFile)
		}
	}()

	pool, err := pgxpool.New(ctx, config.databaseURL)
	if err != nil {
		return errors.New("connect owner invite store")
	}
	defer pool.Close()

	service, err := owneronboarding.NewService(
		owneronboarding.NewPostgresStore(pool),
		config.phoneHMACKey,
	)
	if err != nil {
		return errors.New("configure owner invite service")
	}
	var preparedResult owneronboarding.ProvisionResult
	result, err := service.ProvisionTo(
		ctx,
		owneronboarding.ProvisionRequest{
			SupermarketRef:   config.supermarketRef,
			StoreName:        config.storeName,
			OwnerPhoneE164:   config.ownerPhone,
			CreatedByActorID: owneronboarding.ProvisionerActorID,
			RequestID:        uuid.NewString(),
			ExpiresIn:        config.expiresIn,
		},
		func(result owneronboarding.ProvisionResult) error {
			preparedResult = result
			if err := json.NewEncoder(secretFile).Encode(secretFilePayload{
				InvitationID: result.InvitationID,
				InviteSecret: result.InviteSecret,
				ExpiresAt:    result.ExpiresAt,
			}); err != nil {
				return err
			}
			if err := secretFile.Sync(); err != nil {
				return err
			}
			if err := secretFile.Close(); err != nil {
				return err
			}
			if err := syncParentDirectory(config.secretFile); err != nil {
				return err
			}
			removeSecretFile = false
			return nil
		},
	)
	if err != nil {
		if preparedResult.InvitationID == "" {
			return errors.New("persist owner invitation")
		}
		reconciled, reconcileErr := service.Status(
			ctx,
			preparedResult.InvitationID,
			owneronboarding.ProvisionerActorID,
			uuid.NewString(),
		)
		if reconcileErr != nil ||
			reconciled.InvitationID != preparedResult.InvitationID ||
			reconciled.PhoneBindingRef != preparedResult.PhoneBindingRef ||
			reconciled.State != preparedResult.State ||
			!reconciled.ExpiresAt.Equal(preparedResult.ExpiresAt) {
			return errors.New("owner invitation outcome requires reconciliation")
		}
		result = preparedResult
	}
	removeSecretFile = false
	status, err := service.Status(
		ctx,
		result.InvitationID,
		owneronboarding.ProvisionerActorID,
		uuid.NewString(),
	)
	if err != nil ||
		status.InvitationID != result.InvitationID ||
		status.PhoneBindingRef != result.PhoneBindingRef ||
		status.State != result.State ||
		!status.ExpiresAt.Equal(result.ExpiresAt) {
		return errors.New("verify durable owner invitation")
	}

	if err := json.NewEncoder(stdout).Encode(safeProvisionOutput{
		InvitationID:    status.InvitationID,
		PhoneBindingRef: status.PhoneBindingRef,
		State:           status.State,
		ExpiresAt:       status.ExpiresAt,
		SecretFile:      config.secretFile,
	}); err != nil {
		return errors.New("write safe invite receipt")
	}
	return nil
}

func syncParentDirectory(path string) error {
	parent, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.Sync()
}

func loadCommandConfig(args []string, getenv func(string) string) (commandConfig, error) {
	flags := flag.NewFlagSet("owner-invite", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var config commandConfig
	flags.StringVar(&config.supermarketRef, "supermarket-ref", "", "stable pilot supermarket reference")
	flags.StringVar(&config.storeName, "store-name", "", "approved supermarket display name")
	flags.StringVar(&config.secretFile, "secret-file", "", "absolute path for a new 0600 invite secret file")
	flags.DurationVar(&config.expiresIn, "expires-in", 24*time.Hour, "invite lifetime from 15m through 72h")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return commandConfig{}, errors.New("invalid owner invite arguments")
	}

	config.supermarketRef = strings.TrimSpace(config.supermarketRef)
	config.storeName = strings.TrimSpace(config.storeName)
	config.secretFile = strings.TrimSpace(config.secretFile)
	config.ownerPhone = strings.TrimSpace(getenv(ownerPhoneEnv))
	config.databaseURL = strings.TrimSpace(getenv(databaseURLEnv))
	encodedKey := strings.TrimSpace(getenv(phoneHMACEnv))
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		return commandConfig{}, errors.New("invalid owner invite HMAC key")
	}
	config.phoneHMACKey = key

	if config.supermarketRef == "" ||
		config.storeName == "" ||
		config.ownerPhone == "" ||
		config.databaseURL == "" ||
		!filepath.IsAbs(config.secretFile) ||
		len(config.phoneHMACKey) < 32 ||
		config.expiresIn < owneronboarding.MinimumInviteTTL ||
		config.expiresIn > owneronboarding.MaximumInviteTTL {
		return commandConfig{}, errors.New("incomplete owner invite configuration")
	}
	return config, nil
}
