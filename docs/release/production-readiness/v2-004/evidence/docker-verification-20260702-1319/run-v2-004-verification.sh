set +e
ln -sf /usr/local/go/bin/go /usr/local/bin/go
mkdir -p /work /artifacts
rm -rf /work/*
tar --exclude="./node_modules" --exclude="./*/node_modules" --exclude="./.git" -C /source -cf - . | tar -C /work -xf -
cd /work
failed=0
: > /artifacts/summary.txt
run_cmd() {
  name="$1"
  shift
  printf '%s\n' "$*" > "/artifacts/${name}.cmd.txt"
  "$@" > "/artifacts/${name}.out" 2>&1
  code=$?
  printf '%s: exit=%s\n' "$name" "$code" | tee -a /artifacts/summary.txt
  if [ "$code" -ne 0 ]; then failed=1; fi
}
run_shell() {
  name="$1"
  cmd="$2"
  printf '%s\n' "$cmd" > "/artifacts/${name}.cmd.txt"
  bash -lc "$cmd" > "/artifacts/${name}.out" 2>&1
  code=$?
  printf '%s: exit=%s\n' "$name" "$code" | tee -a /artifacts/summary.txt
  if [ "$code" -ne 0 ]; then failed=1; fi
}
run_shell toolchain "node --version && corepack --version && go version"
run_cmd pnpm_install corepack pnpm install --frozen-lockfile
run_cmd api_lint corepack pnpm api:lint --report json
run_cmd api_check_drift corepack pnpm api:check-drift --report json
run_cmd api_compat corepack pnpm api:compat --report json
run_cmd storefront_usage corepack pnpm storefront-api:usage --report json
run_cmd api_client_typecheck corepack pnpm --filter @zapna/api-client-ts typecheck
run_cmd api_client_build corepack pnpm --filter @zapna/api-client-ts build
run_cmd api_gate_test node --experimental-strip-types --test scripts/repo/api-gate.test.mjs
run_cmd storefront_usage_test node --test tools/storefront-api-usage/src/storefront-api-usage.test.mjs
run_shell go_plan02_tests "cd services/core && go test ./internal/api ./internal/httpserver ./cmd/core -count=1"
run_cmd db_migration_check corepack pnpm db:migration:check --report json
run_shell go_db_integration "cd services/core && go test ./internal/db ./internal/idempotency ./internal/webhooks -count=1"
exit "$failed"