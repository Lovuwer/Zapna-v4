//go:build integration

package databasemigrate

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestAcceptedFunctionInventoryMatchesBaseline(t *testing.T) {
	databaseURL := os.Getenv("ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("ZAPNA_TEST_NOBYPASS_BASELINE_DATABASE_URL is required")
	}
	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	var applicationRole string
	if err := database.QueryRowContext(context.Background(), `SELECT current_user`).Scan(&applicationRole); err != nil {
		t.Fatal(err)
	}
	_, fingerprint, err := loadFunctionInventory(context.Background(), database, applicationRole)
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint != acceptedFunctionInventorySHA256 {
		t.Fatalf("accepted function inventory fingerprint = %s, want %s", fingerprint, acceptedFunctionInventorySHA256)
	}
}
