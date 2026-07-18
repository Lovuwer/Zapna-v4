package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/zapna/core/internal/uploads/storagebootstrap"
)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "storage bootstrap failed: %s\n", storagebootstrap.FailureCode(err))
		os.Exit(1)
	}
}

func run() error {
	config, err := storagebootstrap.LoadConfig(
		os.Getenv("ZAPNA_STORAGE_BOOTSTRAP_ENDPOINT"),
		os.Getenv("ZAPNA_STORAGE_BOOTSTRAP_CA_FILE"),
		os.Getenv("ZAPNA_UPLOAD_PROVIDER_ENVIRONMENT_FILE"),
	)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client, err := storagebootstrap.NewClient(ctx, config)
	if err != nil {
		return err
	}
	return storagebootstrap.Provision(ctx, client, config)
}
