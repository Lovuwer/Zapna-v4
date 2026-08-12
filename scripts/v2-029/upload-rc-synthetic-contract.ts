import { createHash, randomBytes } from "node:crypto";
import { resolve } from "node:path";

import { requireComposeProjectName } from "./upload-rc-compose.ts";

export const uploadRCSyntheticSecretFiles = {
  upload_s3_credentials: "upload_s3_credentials",
  upload_provider_environment: "upload_provider_environment",
  seaweed_tls_cert: "seaweed_tls_cert.pem",
  seaweed_tls_key: "seaweed_tls_key.pem",
  storage_ingress_tls_cert: "storage_ingress_tls_cert.pem",
  storage_ingress_tls_key: "storage_ingress_tls_key.pem",
  internal_ca_cert: "internal_ca_cert.pem",
  core_internal_tls_cert: "core_internal_tls_cert.pem",
  core_internal_tls_key: "core_internal_tls_key.pem",
  openbao_tls_cert: "openbao_tls_cert.pem",
  openbao_tls_key: "openbao_tls_key.pem",
  openbao_transit_token: "openbao_transit_token",
  upload_storage_ref_keyring: "upload_storage_ref_keyring.json",
  postgres_password: "postgres_password",
  postgres_app_password: "postgres_app_password",
  kratos_database_password: "kratos_database_password",
  postgres_migrator_password: "postgres_migrator_password",
  candidate_sha: "candidate_sha",
  release_id: "release_id",
  migration_evidence_hash_salt: "migration_evidence_hash_salt",
  upload_variant_origin_token: "upload_variant_origin_token",
  nginx_public_tls_cert: "nginx_public_tls_cert.pem",
  nginx_public_tls_key: "nginx_public_tls_key.pem",
  nginx_origin_client_cert: "nginx_origin_client_tls_cert.pem",
  nginx_origin_client_key: "nginx_origin_client_tls_key.pem",
  kratos_cookie_secret: "kratos_cookie_secret",
  kratos_cipher_secret: "kratos_cipher_secret",
  msg91_auth_key: "msg91_auth_key",
  kratos_msg91_template_id: "kratos_msg91_template_id",
  kratos_tls_cert: "kratos_tls_cert.pem",
  kratos_tls_key: "kratos_tls_key.pem",
  core_google_maps_api_key: "core_google_maps_api_key",
  core_catalog_read_cursor_secret: "core_catalog_read_cursor_secret",
  core_auth_reference_hmac_secret: "core_auth_reference_hmac_secret",
  core_step_up_jwks_public_keys: "core_step_up_jwks_public_keys.json",
  core_step_up_signing_key: "core_step_up_signing_key.json",
  core_kratos_admin_bearer_token: "core_kratos_admin_bearer_token",
} as const;

export const uploadRCSyntheticGeneratedFiles = [
  ...Object.values(uploadRCSyntheticSecretFiles).filter((name) => name !== "openbao_transit_token"),
  "synthetic-fixture.json",
  "synthetic-openbao-bootstrap.json",
].sort();

export const uploadRCSyntheticAuthorityFiles = {
  base: "synthetic-compose-base.snapshot.json",
  merged: "synthetic-compose-merged.snapshot.json",
  manifest: "synthetic-compose-authority.json",
} as const;

export const uploadRCSyntheticNetworkNames = [
  "data",
  "migration-control",
  "storage-client",
  "storage-origin",
  "kms",
  "storage-bootstrap",
  "signature-update",
  "edge",
  "variant-origin",
  "auth",
  "egress",
] as const;

export function syntheticNetworkSubnetEnvironment(root: string): Record<string, string> {
  const digest = createHash("sha256").update(resolve(root)).digest();
  const secondOctet = 192 + (digest[0] % 64);
  const thirdOctet = digest[1];
  return Object.fromEntries(uploadRCSyntheticNetworkNames.map((name, index) => [
    syntheticNetworkSubnetVariable(name),
    `10.${secondOctet}.${thirdOctet}.${index * 16}/28`,
  ]));
}

export function syntheticNetworkSubnetVariable(name: typeof uploadRCSyntheticNetworkNames[number]): string {
  return `ZAPNA_V2_029_SYNTHETIC_${name.replaceAll("-", "_").toUpperCase()}_SUBNET`;
}

export function generateSyntheticInstanceID(): string {
  return `syn-${randomBytes(16).toString("hex")}`;
}

export function isSyntheticInstanceID(value: unknown): value is string {
  return typeof value === "string" && syntheticInstanceIDPattern.test(value);
}

export function requireSyntheticInstanceID(value: unknown): string {
  if (!isSyntheticInstanceID(value)) throw new Error("synthetic instance identity is invalid");
  return value;
}

export function syntheticComposeProjectName(root: string): string {
  const suffix = createHash("sha256").update(resolve(root)).digest("hex").slice(0, 12);
  return requireComposeProjectName(`zapna-v2-029-synthetic-${suffix}`);
}

const syntheticInstanceIDPattern = /^syn-[a-f0-9]{32}$/;
