import type {
  OperatorApiError,
  OperatorApiResult
} from "../api-client";

const MAX_OPAQUE_REFERENCE_LENGTH = 1024;
const MAX_ENROLLMENT_LIFETIME_SECONDS = 900;
const TOTP_CODE_PATTERN = /^\d{6}$/;

export type OperatorTotpApi = Readonly<{
  beginEnrollment(input: Readonly<{
    idempotencyKey: string;
    signal?: AbortSignal;
  }>): Promise<OperatorApiResult<Readonly<{
    enrollmentId: string;
    provisioningUri: string;
    expiresInSeconds: number;
  }>>>;
  confirmEnrollment(input: Readonly<{
    enrollmentId: string;
    totpCode: string;
    idempotencyKey: string;
    signal?: AbortSignal;
  }>): Promise<OperatorApiResult<Readonly<{ state: "enrolled" }>>>;
  createChallengeEvidence(input: Readonly<{
    challengeId: string;
    challengeNonce: string;
    totpCode: string;
    idempotencyKey: string;
    signal?: AbortSignal;
  }>): Promise<OperatorApiResult<Readonly<{
    proofMethod: "totp";
    proofEvidenceRef: string;
  }>>>;
}>;

type OperatorTotpApiFactoryOptions = Readonly<{
  apiOrigin: string;
  deviceBindingProof(signal?: AbortSignal): Promise<string>;
  fetch?: (request: Request) => Promise<Response>;
}>;

/**
 * Temporary typed facade for the three Core TOTP operations. The generated
 * client can replace this boundary once the new OpenAPI operations land.
 */
export function createOperatorTotpApi(
  options: OperatorTotpApiFactoryOptions
): OperatorTotpApi {
  const origin = normalizedOrigin(options.apiOrigin);
  const fetchImpl = options.fetch ?? ((request: Request) => fetch(request));

  const post = async (
    path: string,
    body: Record<string, unknown>,
    idempotencyKey: string,
    signal?: AbortSignal
  ): Promise<OperatorApiResult<unknown>> => {
    if (!validIdempotencyKey(idempotencyKey)) return invalidRequest();
    try {
      const deviceProof = await options.deviceBindingProof(signal);
      if (!opaqueReference(deviceProof)) return dependencyUnavailable();
      const response = await fetchImpl(new Request(new URL(path, origin), {
        method: "POST",
        credentials: "include",
        headers: {
          "Accept": "application/json",
          "Content-Type": "application/json",
          "Idempotency-Key": idempotencyKey,
          "X-Device-Binding-Proof": deviceProof,
          "X-Zapna-Client-Surface": "operator_web"
        },
        body: JSON.stringify(body),
        signal
      }));
      const payload = await readJSON(response);
      if (!response.ok) return apiFailure(payload, response.status);
      const data = unwrapData(payload);
      if (data === undefined) return dependencyUnavailable(response.status);
      return { ok: true, data, status: response.status };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return dependencyUnavailable();
    }
  };

  return {
    async beginEnrollment(input) {
      const result = await post(
        "/v1/auth/step-up/totp/enrollments",
        {},
        input.idempotencyKey,
        input.signal
      );
      if (!result.ok) return result;
      const data = result.data;
      if (
        !isRecord(data) ||
        !opaqueReference(data.enrollment_id) ||
        !validProvisioningURI(data.provisioning_uri) ||
        !validLifetime(data.expires_in_seconds)
      ) return dependencyUnavailable(result.status);
      return {
        ok: true,
        data: {
          enrollmentId: data.enrollment_id,
          provisioningUri: data.provisioning_uri,
          expiresInSeconds: data.expires_in_seconds
        },
        status: result.status
      };
    },

    async confirmEnrollment(input) {
      if (
        !opaqueReference(input.enrollmentId) ||
        !TOTP_CODE_PATTERN.test(input.totpCode)
      ) return invalidRequest();
      const result = await post(
        `/v1/auth/step-up/totp/enrollments/${encodeURIComponent(input.enrollmentId)}/confirm`,
        { totp_code: input.totpCode },
        input.idempotencyKey,
        input.signal
      );
      if (!result.ok) return result;
      if (!isRecord(result.data) || result.data.state !== "enrolled") {
        return dependencyUnavailable(result.status);
      }
      return {
        ok: true,
        data: { state: "enrolled" },
        status: result.status
      };
    },

    async createChallengeEvidence(input) {
      if (
        !opaqueReference(input.challengeId) ||
        !opaqueReference(input.challengeNonce) ||
        !TOTP_CODE_PATTERN.test(input.totpCode)
      ) return invalidRequest();
      const result = await post(
        `/v1/auth/step-up/challenges/${encodeURIComponent(input.challengeId)}/totp-evidence`,
        {
          challenge_nonce: input.challengeNonce,
          totp_code: input.totpCode
        },
        input.idempotencyKey,
        input.signal
      );
      if (!result.ok) return result;
      if (
        !isRecord(result.data) ||
        result.data.proof_method !== "totp" ||
        !opaqueReference(result.data.proof_evidence_ref)
      ) return dependencyUnavailable(result.status);
      return {
        ok: true,
        data: {
          proofMethod: "totp",
          proofEvidenceRef: result.data.proof_evidence_ref
        },
        status: result.status
      };
    }
  };
}

function normalizedOrigin(value: string): string {
  const url = new URL(value);
  if (url.username || url.password || url.pathname !== "/" || url.search || url.hash) {
    throw new Error("operator_totp_api_origin_invalid");
  }
  return url.origin;
}

function validProvisioningURI(value: unknown): value is string {
  if (typeof value !== "string" || value.length > 4096) return false;
  try {
    const uri = new URL(value);
    return uri.protocol === "otpauth:" &&
      uri.hostname === "totp" &&
      opaqueReference(uri.searchParams.get("secret"));
  } catch {
    return false;
  }
}

function validLifetime(value: unknown): value is number {
  return typeof value === "number" &&
    Number.isSafeInteger(value) &&
    value > 0 &&
    value <= MAX_ENROLLMENT_LIFETIME_SECONDS;
}

function opaqueReference(value: unknown): value is string {
  return typeof value === "string" &&
    value.trim() !== "" &&
    value.length <= MAX_OPAQUE_REFERENCE_LENGTH;
}

function validIdempotencyKey(value: string): boolean {
  return value.length >= 8 && value.length <= 128 && value.trim() === value;
}

async function readJSON(response: Response): Promise<unknown> {
  if (!response.headers.get("content-type")?.includes("application/json")) {
    return undefined;
  }
  try {
    return await response.json();
  } catch {
    return undefined;
  }
}

function unwrapData(value: unknown): unknown {
  return isRecord(value) && "data" in value ? value.data : value;
}

function apiFailure(value: unknown, status: number): OperatorApiResult<never> {
  const problem = isRecord(value) ? value : {};
  const error: OperatorApiError = {
    code: typeof problem.code === "string"
      ? problem.code
      : "system.dependency_unready",
    title: typeof problem.title === "string"
      ? problem.title
      : "Authenticator verification is unavailable.",
    retryable: problem.retryable === true || status === 429 || status === 503,
    status
  };
  return { ok: false, error, status };
}

function invalidRequest(): OperatorApiResult<never> {
  return {
    ok: false,
    error: {
      code: "request.validation_failed",
      title: "Enter a valid six-digit authenticator code.",
      retryable: false
    }
  };
}

function dependencyUnavailable(status?: number): OperatorApiResult<never> {
  return {
    ok: false,
    error: {
      code: "system.dependency_unready",
      title: "Authenticator verification is unavailable.",
      retryable: true,
      ...(status === undefined ? {} : { status })
    },
    ...(status === undefined ? {} : { status })
  };
}

function isRecord(value: unknown): value is Record<string, any> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
