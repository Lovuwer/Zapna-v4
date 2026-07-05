//go:build productionreadiness

package main

import (
	"strings"
	"testing"
)

func TestProductionReadinessRequiresDurableIdempotencyStoreConfiguration(t *testing.T) {
	env := readyProductionEnv()
	delete(env, "ZAPNA_CORE_ROUTE_REGISTRY_DATABASE_URL")
	delete(env, "ZAPNA_DATABASE_URL")

	_, err := loadRuntimeConfig([]string{"--environment=production", "--listener=public", "--addr=:0"}, env.lookup)
	if err == nil {
		t.Fatal("V2-004 production readiness blocked: production startup must reject missing durable idempotency store configuration before serving idempotency-scoped mutations")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "idempotency") {
		t.Fatalf("production idempotency configuration error = %v, want message naming durable idempotency store configuration", err)
	}
}
