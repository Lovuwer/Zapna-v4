//go:build integration

package importparser

import (
	"context"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

var parseRunFixtureLoginPattern = regexp.MustCompile(`^zapna_it_(?:runtime|raw|maintenance)_[0-9a-f]{24}$`)

func openParseRunPrivilegeFixture(t *testing.T) (context.Context, integrationdb.V2033PrivilegeFixture) {
	t.Helper()
	ctx := context.Background()
	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	fixture, cleanup, err := integrationdb.OpenV2033PrivilegeFixtureHead(ctx, migrationDir)
	if err != nil {
		t.Fatalf("allocate V2-033 privilege fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-033 privilege fixture: %v", err)
		}
	})
	return ctx, fixture
}

func assertParseRunFixtureLogin(t *testing.T, ctx context.Context, pool *pgxpool.Pool, group string) {
	t.Helper()
	var currentUser string
	var superuser, bypassRLS bool
	var memberships []string
	if err := pool.QueryRow(ctx, `
		SELECT current_user, login.rolsuper, login.rolbypassrls,
		  ARRAY(SELECT granted.rolname
		    FROM pg_auth_members AS membership
		    JOIN pg_roles AS member ON member.oid = membership.member
		    JOIN pg_roles AS granted ON granted.oid = membership.roleid
		    WHERE member.rolname = current_user ORDER BY granted.rolname)
		FROM pg_roles AS login WHERE login.rolname = current_user
	`).Scan(&currentUser, &superuser, &bypassRLS, &memberships); err != nil {
		t.Fatalf("inspect %s login: %v", group, err)
	}
	if !parseRunFixtureLoginPattern.MatchString(currentUser) || superuser || bypassRLS ||
		len(memberships) != 1 || memberships[0] != group {
		t.Fatalf("%s authority = %s super=%t bypass=%t memberships=%v", group, currentUser, superuser, bypassRLS, memberships)
	}
}
