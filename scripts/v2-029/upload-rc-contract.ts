import { uploadRCSeaweedPatchedImage } from "./upload-rc-seaweed-patch.ts";

export const uploadRCRequiredServices = [
  "postgres",
  "kratos-migrate",
  "kratos",
  "openbao",
  "seaweed",
  "seaweed-bootstrap",
  "storage-ingress",
  "variant-cache",
  "clamd",
  "database-baseline",
  "database-authority",
  "database-migrate",
  "upload-cache-candidate",
  "core",
  "core-test",
  "storage-provision",
  "provider-verify",
  "upload-rollback-drill",
] as const;

export const uploadRCDeploymentSecretEnvironment = {
  upload_s3_credentials: "ZAPNA_V2_029_UPLOAD_S3_CREDENTIALS_FILE",
  upload_provider_environment: "ZAPNA_V2_029_UPLOAD_PROVIDER_ENVIRONMENT_FILE",
  seaweed_tls_cert: "ZAPNA_V2_029_SEAWEED_TLS_CERT_FILE",
  seaweed_tls_key: "ZAPNA_V2_029_SEAWEED_TLS_KEY_FILE",
  storage_ingress_tls_cert: "ZAPNA_V2_029_STORAGE_INGRESS_TLS_CERT_FILE",
  storage_ingress_tls_key: "ZAPNA_V2_029_STORAGE_INGRESS_TLS_KEY_FILE",
  internal_ca_cert: "ZAPNA_V2_029_INTERNAL_CA_CERT_FILE",
  core_internal_tls_cert: "ZAPNA_V2_029_CORE_INTERNAL_TLS_CERT_FILE",
  core_internal_tls_key: "ZAPNA_V2_029_CORE_INTERNAL_TLS_KEY_FILE",
  openbao_tls_cert: "ZAPNA_V2_029_OPENBAO_TLS_CERT_FILE",
  openbao_tls_key: "ZAPNA_V2_029_OPENBAO_TLS_KEY_FILE",
  openbao_transit_token: "ZAPNA_V2_029_OPENBAO_TRANSIT_TOKEN_FILE",
  upload_storage_ref_keyring: "ZAPNA_V2_029_UPLOAD_STORAGE_REF_KEYRING_FILE",
  postgres_password: "ZAPNA_V2_029_POSTGRES_PASSWORD_FILE",
  postgres_app_password: "ZAPNA_V2_029_POSTGRES_APP_PASSWORD_FILE",
  kratos_database_password: "ZAPNA_V2_029_KRATOS_DATABASE_PASSWORD_FILE",
  postgres_migrator_password: "ZAPNA_V2_029_POSTGRES_MIGRATOR_PASSWORD_FILE",
  candidate_sha: "ZAPNA_V2_029_CANDIDATE_SHA_FILE",
  release_id: "ZAPNA_V2_029_RELEASE_ID_FILE",
  migration_evidence_hash_salt: "ZAPNA_V2_029_MIGRATION_EVIDENCE_HASH_SALT_FILE",
  upload_variant_origin_token: "ZAPNA_V2_029_UPLOAD_VARIANT_ORIGIN_TOKEN_FILE",
  nginx_public_tls_cert: "ZAPNA_V2_029_NGINX_PUBLIC_TLS_CERT_FILE",
  nginx_public_tls_key: "ZAPNA_V2_029_NGINX_PUBLIC_TLS_KEY_FILE",
  nginx_origin_client_cert: "ZAPNA_V2_029_NGINX_ORIGIN_CLIENT_CERT_FILE",
  nginx_origin_client_key: "ZAPNA_V2_029_NGINX_ORIGIN_CLIENT_KEY_FILE",
  kratos_cookie_secret: "ZAPNA_V2_029_KRATOS_COOKIE_SECRET_FILE",
  kratos_cipher_secret: "ZAPNA_V2_029_KRATOS_CIPHER_SECRET_FILE",
  msg91_auth_key: "ZAPNA_V2_029_MSG91_AUTH_KEY_FILE",
  kratos_tls_cert: "ZAPNA_V2_029_KRATOS_TLS_CERT_FILE",
  kratos_tls_key: "ZAPNA_V2_029_KRATOS_TLS_KEY_FILE",
  core_google_maps_api_key: "ZAPNA_V2_029_CORE_GOOGLE_MAPS_API_KEY_FILE",
  core_catalog_read_cursor_secret: "ZAPNA_V2_029_CORE_CATALOG_READ_CURSOR_SECRET_FILE",
  core_auth_reference_hmac_secret: "ZAPNA_V2_029_CORE_AUTH_REFERENCE_HMAC_SECRET_FILE",
  core_step_up_jwks_public_keys: "ZAPNA_V2_029_CORE_STEP_UP_JWKS_PUBLIC_KEYS_FILE",
  core_step_up_signing_key: "ZAPNA_V2_029_CORE_STEP_UP_SIGNING_KEY_FILE",
  core_kratos_admin_bearer_token: "ZAPNA_V2_029_CORE_KRATOS_ADMIN_BEARER_TOKEN_FILE",
} as const;

export type UploadRCDeploymentSecretName = keyof typeof uploadRCDeploymentSecretEnvironment;

export const uploadRCS3Endpoint = "https://storage-ingress:8333";
export const uploadRCCoreSyntheticRuntimeEnvironment = "ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME";

export const uploadRCKratosHealthcheck = [
  "CMD",
  "env",
  "SSL_CERT_FILE=/run/secrets/internal_ca_cert",
  "wget",
  "-q",
  "-O",
  "/dev/null",
  "https://kratos:4433/health/ready",
] as const;

export const uploadRCStorageIngressHealthcheck = [
  "CMD",
  "env",
  "SSL_CERT_FILE=/run/secrets/internal_ca_cert",
  "wget",
  "-q",
  "--spider",
  "https://storage-ingress:8333/healthz",
] as const;

export const uploadRCSeaweedHealthcheck = [
  "CMD-SHELL",
  "wget -q -O - http://127.0.0.1:9333/cluster/status >/dev/null && nc -z 127.0.0.1 8333",
] as const;

export const uploadRCCaddyFailureMarker = "zapna_storage_upstream_failure";

export const uploadRCProductionServices = ["postgres", "kratos", "openbao", "seaweed", "storage-ingress", "clamd", "core", "variant-cache"] as const;

export const uploadRCServiceSecretMounts: Readonly<Record<string, readonly UploadRCDeploymentSecretName[]>> = {
  postgres: ["postgres_password", "postgres_app_password", "kratos_database_password"],
  "kratos-migrate": ["kratos_database_password", "kratos_cookie_secret", "kratos_cipher_secret", "kratos_tls_cert", "kratos_tls_key"],
  kratos: ["kratos_database_password", "kratos_cookie_secret", "kratos_cipher_secret", "kratos_tls_cert", "kratos_tls_key", "internal_ca_cert"],
  openbao: ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key"],
  seaweed: ["internal_ca_cert", "openbao_transit_token", "upload_s3_credentials", "upload_provider_environment", "seaweed_tls_cert", "seaweed_tls_key"],
  "seaweed-bootstrap": ["internal_ca_cert", "seaweed_tls_cert", "seaweed_tls_key"],
  "storage-ingress": ["storage_ingress_tls_cert", "storage_ingress_tls_key", "internal_ca_cert"],
  clamd: [],
  "database-baseline": ["postgres_app_password"],
  "database-authority": ["postgres_password", "postgres_migrator_password", "candidate_sha", "release_id", "migration_evidence_hash_salt"],
  "database-migrate": ["postgres_migrator_password", "candidate_sha", "release_id", "migration_evidence_hash_salt"],
  "upload-cache-candidate": ["postgres_app_password", "internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
  core: ["postgres_app_password", "internal_ca_cert", "core_internal_tls_cert", "core_internal_tls_key", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring", "upload_variant_origin_token", "core_google_maps_api_key", "core_catalog_read_cursor_secret", "core_auth_reference_hmac_secret", "core_step_up_jwks_public_keys", "core_step_up_signing_key", "msg91_auth_key", "core_kratos_admin_bearer_token"],
  "variant-cache": ["internal_ca_cert", "nginx_public_tls_cert", "nginx_public_tls_key", "nginx_origin_client_cert", "nginx_origin_client_key", "upload_variant_origin_token"],
  "core-test": ["postgres_app_password", "internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
  "storage-provision": ["internal_ca_cert", "upload_provider_environment"],
  "provider-verify": ["internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
  "upload-rollback-drill": ["postgres_app_password", "internal_ca_cert", "upload_provider_environment", "upload_s3_credentials", "upload_storage_ref_keyring"],
};

export const uploadRCStartStackServices = ["postgres", "kratos-migrate", "kratos", "seaweed", "storage-ingress", "clamd", "database-baseline", "database-authority", "database-migrate", "core", "variant-cache"] as const;

export const uploadRCSyntheticStartStackServices = [
  "postgres", "kratos-migrate", "kratos", "seaweed", "storage-ingress", "clamd", "database-baseline", "database-authority", "database-migrate", "upload-cache-candidate", "core", "variant-cache",
] as const;

export const uploadRCStartStackSecretMounts: readonly UploadRCDeploymentSecretName[] = [
  ...new Set(uploadRCStartStackServices.flatMap((name) => uploadRCServiceSecretMounts[name])),
];

export const uploadRCImages = {
  seaweed: uploadRCSeaweedPatchedImage,
  openbao: "quay.io/openbao/openbao:2.5.5@sha256:e59b4c73cfce6875363d25548222819433c6ce0af9c6d3ec9ede220e905723f9",
  postgres: "postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1",
  clamd: "clamav/clamav:1.4.5@sha256:48eaad9644475c2d466ce6d4ba2da892dbd4dcd47713201d31b665364655cc3c",
  storageIngress: "caddy:2.11.4-alpine@sha256:98eb57d882ccd5213d1688764db10c1ca2c58a1ca3a6717a3411ad798f7a423a",
  variantCache: "nginx:1.30.0-alpine@sha256:0272e4604ed93c1792f03695a033a6e8546840f86e0de20a884bb17d2c924883",
  kratos: "oryd/kratos:v1.3.1@sha256:fe2428f103a6240c064b6ea77d3088610865c55fcebccb30355857eccdc25b4b",
} as const;
