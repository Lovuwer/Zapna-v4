package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/databasemigrate"
)

func TestRunCLIUsesOnlyAuthorityInputs(t *testing.T) {
	values := validAuthorityEnvironment()
	values["ZAPNA_MIGRATOR_DATABASE_URL"] = "postgres://must-not-be-read"
	values["ZAPNA_DATABASE_URL"] = "postgres://must-not-be-read"
	requested := map[string]bool{}
	var received databasemigrate.AuthorityConfig
	var stdout, stderr strings.Builder
	code := runCLI(context.Background(), []string{"cutover"}, func(name string) string {
		requested[name] = true
		return values[name]
	}, &stdout, &stderr, func(_ context.Context, config databasemigrate.AuthorityConfig) error {
		received = config
		return nil
	})
	if code != 0 || received.AdminDatabaseURL != values["ZAPNA_DATABASE_ADMIN_URL"] || received.MigratorPassword != values["ZAPNA_MIGRATOR_PASSWORD"] {
		t.Fatalf("runCLI code/config = %d %#v", code, received)
	}
	if requested["ZAPNA_MIGRATOR_DATABASE_URL"] || requested["ZAPNA_DATABASE_URL"] {
		t.Fatalf("authority requested forbidden URL: %#v", requested)
	}
	if stdout.String() != "database authority established\n" || stderr.Len() != 0 || strings.Contains(stdout.String(), "postgres://") {
		t.Fatalf("bounded output stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestRunCLIFailsClosedWithoutPrintingSecrets(t *testing.T) {
	for _, test := range []struct {
		name   string
		args   []string
		mutate func(map[string]string)
		run    authorityRunner
	}{
		{name: "arguments", args: []string{"unexpected"}},
		{name: "missing admin URL", args: []string{"cutover"}, mutate: func(values map[string]string) { delete(values, "ZAPNA_DATABASE_ADMIN_URL") }},
		{name: "missing password", args: []string{"cutover"}, mutate: func(values map[string]string) { delete(values, "ZAPNA_MIGRATOR_PASSWORD") }},
		{name: "missing application role", args: []string{"cutover"}, mutate: func(values map[string]string) { delete(values, "ZAPNA_APPLICATION_ROLE") }},
		{name: "runner failure", args: []string{"cutover"}, run: func(context.Context, databasemigrate.AuthorityConfig) error {
			return errors.New("secret provider detail")
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := validAuthorityEnvironment()
			if test.mutate != nil {
				test.mutate(values)
			}
			run := test.run
			if run == nil {
				run = func(context.Context, databasemigrate.AuthorityConfig) error { return nil }
			}
			var stdout, stderr strings.Builder
			if code := runCLI(context.Background(), test.args, func(name string) string { return values[name] }, &stdout, &stderr, run); code == 0 {
				t.Fatal("runCLI unexpectedly succeeded")
			}
			if stdout.Len() != 0 || stderr.String() != "database authority failed\n" || strings.Contains(stderr.String(), "secret provider") {
				t.Fatalf("unbounded output stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunCLIReportsOnlyAllowlistedAuthorityFailureClass(t *testing.T) {
	values := validAuthorityEnvironment()
	var stdout, stderr strings.Builder
	code := runCLI(
		context.Background(),
		[]string{"cutover"},
		func(name string) string { return values[name] },
		&stdout,
		&stderr,
		func(context.Context, databasemigrate.AuthorityConfig) error {
			return errors.New("owner-bootstrap dependency ACL contract failed: secret detail")
		},
	)
	if code != 1 || stdout.Len() != 0 || stderr.String() != "database authority failed class=owner_bootstrap_acl\n" {
		t.Fatalf("bounded output code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if strings.Contains(stderr.String(), "secret detail") {
		t.Fatal("authority diagnostic exposed raw failure detail")
	}
}

func validAuthorityEnvironment() map[string]string {
	return map[string]string{
		"ZAPNA_DATABASE_ADMIN_URL":     "postgres://admin:opaque@postgres:5432/zapna?sslmode=disable",
		"ZAPNA_MIGRATOR_PASSWORD":      strings.Repeat("p", 32),
		"ZAPNA_APPLICATION_ROLE":       "zapna_application",
		"ZAPNA_CANDIDATE_SHA":          strings.Repeat("a", 40),
		"ZAPNA_RELEASE_ID":             "release-1",
		"ZAPNA_EVIDENCE_HASH_SALT":     strings.Repeat("s", 32),
		"ZAPNA_AUTHORITY_EVIDENCE_OUT": "C:/evidence/authority.json",
	}
}
