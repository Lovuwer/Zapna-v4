export type OperatorAuthMode = "cookie" | "bearer";

export type OperatorRuntimeConfig = Readonly<{
  apiOrigin: string;
  authMode: OperatorAuthMode;
  uploadStorageOrigins: ReadonlySet<string>;
  production: boolean;
}>;

export type OperatorApiRuntimeConfig = Readonly<{
  apiOrigin: string;
  authMode: OperatorAuthMode;
  production: boolean;
}>;

export type OperatorLoginRuntimeConfig = Readonly<{
  authMode: "cookie";
  kratosPublicOrigin: string;
  production: boolean;
}>;

type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  authMode?: unknown;
  kratosPublicOrigin?: unknown;
  uploadStorageOrigins?: unknown;
  production?: unknown;
}>;

export class OperatorRuntimeConfigError extends Error {
  readonly code: string;

  constructor(code: string) {
    super(code);
    this.name = "OperatorRuntimeConfigError";
    this.code = code;
  }
}

/**
 * Parse deployment-owned configuration once, before any protected query is
 * rendered. The result contains no credentials and is safe to pass to the
 * browser transfer seam.
 */
export function parseOperatorRuntimeConfig(input: RuntimeInput = readDeploymentInput()): OperatorRuntimeConfig {
  const production = input.production === true || input.production === "true";
  const apiOrigin = parseCanonicalOrigin(input.apiOrigin, { production, field: "api_origin" });
  const authMode = parseAuthMode(input.authMode);
  const uploadStorageOrigins = parseStorageOrigins(input.uploadStorageOrigins, production);
  return Object.freeze({ apiOrigin, authMode, uploadStorageOrigins, production });
}

export function parseOperatorApiRuntimeConfig(input: RuntimeInput = readDeploymentInput()): OperatorApiRuntimeConfig {
  const production = input.production === true || input.production === "true";
  const apiOrigin = parseCanonicalOrigin(input.apiOrigin, { production, field: "api_origin" });
  const authMode = parseAuthMode(input.authMode);
  return Object.freeze({ apiOrigin, authMode, production });
}

export function parseOperatorLoginRuntimeConfig(input: RuntimeInput = readDeploymentInput()): OperatorLoginRuntimeConfig {
  const production = input.production === true || input.production === "true";
  const authMode = parseAuthMode(input.authMode);
  if (authMode !== "cookie") {
    throw new OperatorRuntimeConfigError("login_auth_mode_requires_cookie");
  }
  const kratosPublicOrigin = parseCanonicalOrigin(input.kratosPublicOrigin, {
    production,
    field: "kratos_public_origin"
  });
  return Object.freeze({ authMode, kratosPublicOrigin, production });
}

export function parseCanonicalOrigin(value: unknown, options: { production: boolean; field?: string }): string {
  if (typeof value !== "string" || value.trim() === "") {
    throw new OperatorRuntimeConfigError(`${options.field ?? "origin"}_missing`);
  }
  let parsed: URL;
  try {
    parsed = new URL(value);
  } catch {
    throw new OperatorRuntimeConfigError(`${options.field ?? "origin"}_invalid`);
  }
  if (parsed.username || parsed.password || parsed.pathname !== "/" || parsed.search || parsed.hash) {
    throw new OperatorRuntimeConfigError(`${options.field ?? "origin"}_not_origin`);
  }
  if (parsed.origin === "null" || (options.production && parsed.protocol !== "https:")) {
    throw new OperatorRuntimeConfigError(`${options.field ?? "origin"}_must_use_https`);
  }
  if (!options.production && parsed.protocol !== "https:" && !isLocalHttpOrigin(parsed)) {
    throw new OperatorRuntimeConfigError(`${options.field ?? "origin"}_http_not_local`);
  }
  return parsed.origin;
}

export function parseAuthMode(value: unknown): OperatorAuthMode {
  if (value === "cookie" || value === "bearer") return value;
  throw new OperatorRuntimeConfigError("auth_mode_invalid");
}

export function parseStorageOrigins(value: unknown, production: boolean): ReadonlySet<string> {
  const values = Array.isArray(value)
    ? value
    : typeof value === "string"
      ? value.split(",").map((item) => item.trim()).filter(Boolean)
      : [];
  if (values.length === 0) throw new OperatorRuntimeConfigError("upload_storage_origins_missing");
  const origins = new Set<string>();
  for (const valueItem of values) {
    const origin = parseCanonicalOrigin(valueItem, { production, field: "upload_storage_origin" });
    if (origins.has(origin)) throw new OperatorRuntimeConfigError("upload_storage_origin_duplicate");
    origins.add(origin);
  }
  return new Set(origins);
}

function readDeploymentInput(): RuntimeInput {
  const env = typeof process !== "undefined" ? process.env : undefined;
  return {
    apiOrigin: env?.ZAPNA_OPERATOR_API_ORIGIN,
    authMode: env?.ZAPNA_OPERATOR_AUTH_MODE,
    kratosPublicOrigin: env?.ZAPNA_OPERATOR_KRATOS_PUBLIC_ORIGIN,
    uploadStorageOrigins: env?.ZAPNA_OPERATOR_UPLOAD_STORAGE_ORIGINS,
    production: env?.NODE_ENV === "production"
  };
}

function isLocalHttpOrigin(url: URL): boolean {
  return url.protocol === "http:" &&
    (url.hostname === "localhost" || url.hostname === "127.0.0.1") &&
    url.port !== "";
}
