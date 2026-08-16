package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestLoadCommandConfigKeepsStaffPIIAndSecretsOutOfArguments(t *testing.T) {
	phone := "+919876543210"
	displayName := "Pilot Picker"
	phoneKey := strings.Repeat("p", 32)
	referenceSecret := strings.Repeat("r", 32)
	adminToken := "kratos-admin-secret"
	idempotencyKey := "pilot-picker-provision-0001"
	env := map[string]string{
		databaseURLEnv:         "postgres://test",
		staffPhoneEnv:          phone,
		staffDisplayNameEnv:    displayName,
		staffPhoneHMACKeyEnv:   base64.StdEncoding.EncodeToString([]byte(phoneKey)),
		authReferenceSecretEnv: referenceSecret,
		kratosAdminURLEnv:      "https://kratos-admin.example.test",
		kratosAdminTokenEnv:    adminToken,
		kratosSchemaIDEnv:      "zapna-phone",
		kratosPhoneTraitEnv:    "phone",
		staffIdempotencyKeyEnv: idempotencyKey,
	}
	arguments := []string{
		"--tenant-id", "10000000-0000-4000-8000-000000000001",
		"--store-id", "10000000-0000-4000-8000-000000000002",
		"--outlet-id", "10000000-0000-4000-8000-000000000003",
		"--role", "picker",
	}
	config, err := loadCommandConfig(
		arguments,
		func(name string) string { return env[name] },
	)
	if err != nil {
		t.Fatal(err)
	}
	if config.phone != phone ||
		config.displayName != displayName ||
		string(config.phoneHMACKey) != phoneKey ||
		config.referenceSecret != referenceSecret ||
		config.kratosAdminToken != adminToken ||
		config.idempotencyKey != idempotencyKey {
		t.Fatal("sensitive environment configuration was not loaded")
	}
	joinedArguments := strings.Join(arguments, "\x00")
	for _, forbidden := range []string{
		phone, displayName, phoneKey, referenceSecret, adminToken, idempotencyKey,
	} {
		if strings.Contains(joinedArguments, forbidden) {
			t.Fatalf("sensitive value %q escaped into command arguments", forbidden)
		}
	}
}

func TestLoadCommandConfigRejectsUnsupportedRoleAndIncompleteSecrets(t *testing.T) {
	base := map[string]string{
		databaseURLEnv:      "postgres://test",
		staffPhoneEnv:       "+919876543210",
		staffDisplayNameEnv: "Pilot Picker",
		staffPhoneHMACKeyEnv: base64.StdEncoding.EncodeToString(
			[]byte(strings.Repeat("p", 32)),
		),
		authReferenceSecretEnv: strings.Repeat("r", 32),
		kratosAdminURLEnv:      "https://kratos-admin.example.test",
		kratosAdminTokenEnv:    "kratos-admin-secret",
		kratosSchemaIDEnv:      "zapna-phone",
		kratosPhoneTraitEnv:    "phone",
		staffIdempotencyKeyEnv: "pilot-picker-provision-0001",
	}
	arguments := []string{
		"--tenant-id", "10000000-0000-4000-8000-000000000001",
		"--store-id", "10000000-0000-4000-8000-000000000002",
		"--outlet-id", "10000000-0000-4000-8000-000000000003",
		"--role", "admin",
	}
	if _, err := loadCommandConfig(
		arguments,
		func(name string) string { return base[name] },
	); err == nil {
		t.Fatal("unsupported role was accepted")
	}
	arguments[len(arguments)-1] = "picker"
	delete(base, kratosAdminTokenEnv)
	if _, err := loadCommandConfig(
		arguments,
		func(name string) string { return base[name] },
	); err == nil {
		t.Fatal("missing Kratos credential was accepted")
	}
}
