package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/zapna/core/internal/databasemigrate"
)

type authorityRunner func(context.Context, databasemigrate.AuthorityConfig) error

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	os.Exit(runCLI(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, databasemigrate.Cutover))
}

func runCLI(ctx context.Context, args []string, lookup func(string) string, stdout, stderr io.Writer, run authorityRunner) int {
	if len(args) != 1 || args[0] != "cutover" || lookup == nil || stdout == nil || stderr == nil || run == nil {
		_, _ = io.WriteString(stderr, "database authority failed\n")
		return 1
	}
	config := databasemigrate.AuthorityConfig{
		AdminDatabaseURL: strings.TrimSpace(lookup("ZAPNA_DATABASE_ADMIN_URL")),
		MigratorPassword: lookup("ZAPNA_MIGRATOR_PASSWORD"),
		ApplicationRole:  strings.TrimSpace(lookup("ZAPNA_APPLICATION_ROLE")),
		CandidateSHA:     strings.TrimSpace(lookup("ZAPNA_CANDIDATE_SHA")),
		ReleaseID:        strings.TrimSpace(lookup("ZAPNA_RELEASE_ID")),
		EvidenceHashSalt: lookup("ZAPNA_EVIDENCE_HASH_SALT"),
		EvidenceOut:      strings.TrimSpace(lookup("ZAPNA_AUTHORITY_EVIDENCE_OUT")),
	}
	if config.AdminDatabaseURL == "" || config.MigratorPassword == "" || config.ApplicationRole == "" || config.CandidateSHA == "" ||
		config.ReleaseID == "" || config.EvidenceHashSalt == "" || config.EvidenceOut == "" {
		_, _ = io.WriteString(stderr, "database authority failed\n")
		return 1
	}
	if err := run(ctx, config); err != nil {
		if failureClass := authorityFailureClass(err); failureClass != "" {
			_, _ = fmt.Fprintf(stderr, "database authority failed class=%s\n", failureClass)
		} else {
			_, _ = io.WriteString(stderr, "database authority failed\n")
		}
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "database authority established")
	return 0
}

func authorityFailureClass(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "owner-bootstrap dependency") && strings.Contains(message, "ACL"):
		return "owner_bootstrap_acl"
	case strings.Contains(message, "owner-bootstrap relation inventory"):
		return "owner_bootstrap_inventory"
	case strings.Contains(message, "unrelated relation"):
		return "unrelated_relation"
	case strings.Contains(message, "unmanaged legacy owner authority"):
		return "unmanaged_authority"
	case strings.Contains(message, "security definer"):
		return "security_definer"
	case strings.Contains(message, "connection boundary"):
		return "connection_boundary"
	case strings.Contains(message, "migration authority owner"):
		return "migration_owner"
	case strings.Contains(message, "V2-033"):
		return "v2033_authority"
	case strings.Contains(message, "V2-026 registry"):
		return "registry_authority"
	case strings.Contains(message, "managed upload"):
		return "upload_authority"
	case strings.Contains(message, "catalog"):
		return "catalog_authority"
	case strings.Contains(message, "default ACL"):
		return "default_acl"
	case strings.Contains(message, "schema"):
		return "schema_authority"
	case strings.Contains(message, "role"):
		return "role_authority"
	case strings.Contains(message, "owner"):
		return "owner_authority"
	case strings.Contains(message, "stock snapshot"):
		return "stock_policy"
	case strings.Contains(message, "privilege"):
		return "privilege_state"
	case strings.Contains(message, "migrator"):
		return "migrator_authority"
	case strings.Contains(message, "application role"):
		return "application_role"
	case strings.Contains(message, "snapshot"):
		return "catalog_snapshot"
	case strings.Contains(message, "cutover"):
		return "cutover_contract"
	default:
		return ""
	}
}
