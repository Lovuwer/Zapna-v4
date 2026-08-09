package main

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadCommandConfigKeepsPhoneAndKeyOutOfArguments(t *testing.T) {
	secretFile := filepath.Join(t.TempDir(), "owner-invite.json")
	phone := "+919876543210"
	key := strings.Repeat("k", 32)
	env := map[string]string{
		databaseURLEnv: "postgres://test",
		phoneHMACEnv:   base64.StdEncoding.EncodeToString([]byte(key)),
		ownerPhoneEnv:  phone,
	}

	config, err := loadCommandConfig([]string{
		"--supermarket-ref", "pilot-supermarket",
		"--store-name", "Pilot Supermarket",
		"--secret-file", secretFile,
		"--expires-in", "24h",
	}, func(name string) string { return env[name] })
	if err != nil {
		t.Fatal(err)
	}
	if config.ownerPhone != phone || string(config.phoneHMACKey) != key {
		t.Fatal("sensitive environment configuration was not loaded")
	}
	for _, argument := range []string{
		config.supermarketRef,
		config.storeName,
		config.secretFile,
		config.expiresIn.String(),
	} {
		if strings.Contains(argument, phone) || strings.Contains(argument, key) {
			t.Fatal("sensitive owner invite material escaped into ordinary command arguments")
		}
	}
}

func TestLoadCommandConfigRejectsRelativeSecretPathAndInvalidTTL(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	env := func(name string) string {
		switch name {
		case databaseURLEnv:
			return "postgres://test"
		case phoneHMACEnv:
			return key
		case ownerPhoneEnv:
			return "+919876543210"
		default:
			return ""
		}
	}
	for name, arguments := range map[string][]string{
		"relative-path": {
			"--supermarket-ref", "pilot-supermarket",
			"--store-name", "Pilot Supermarket",
			"--secret-file", "owner-invite.json",
		},
		"short-ttl": {
			"--supermarket-ref", "pilot-supermarket",
			"--store-name", "Pilot Supermarket",
			"--secret-file", filepath.Join(t.TempDir(), "owner-invite.json"),
			"--expires-in", (owneronboardingMinimumTTL() - time.Second).String(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadCommandConfig(arguments, env); err == nil {
				t.Fatal("expected unsafe command configuration to be rejected")
			}
		})
	}
}

func owneronboardingMinimumTTL() time.Duration {
	return 15 * time.Minute
}
