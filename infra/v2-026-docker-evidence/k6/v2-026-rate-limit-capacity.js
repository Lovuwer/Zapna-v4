import http from "k6/http";
import { Counter } from "k6/metrics";

export const otpSendAttempts = new Counter("v2_026_otp_send_attempts");
export const stepUpChallengeAttempts = new Counter("v2_026_step_up_challenge_attempts");
export const identityAdapterAttempts = new Counter("v2_026_identity_adapter_attempts");

http.setResponseCallback(http.expectedStatuses({ min: 200, max: 499 }, 503));

const PRODUCTION_DURATION = "15m";
const PRODUCTION_MINUTES = 15;
const PRODUCTION_OTP_SENDS_PER_MINUTE = 500;
const PRODUCTION_CHALLENGE_CREATES_PER_MINUTE = 100;
const PRODUCTION_ADAPTER_CONTEXT_CHECKS_PER_MINUTE = 200;
const SMOKE_OVERRIDE_ENV = "ZAPNA_V2026_K6_EVIDENCE_LIMITED_SMOKE";
const isEvidenceLimitedSmoke = __ENV[SMOKE_OVERRIDE_ENV] === "1";

const overrideEnvNames = [
  "ZAPNA_V2026_K6_DURATION",
  "ZAPNA_V2026_K6_OTP_RATE",
  "ZAPNA_V2026_K6_CHALLENGE_RATE",
  "ZAPNA_V2026_K6_ADAPTER_RATE",
];

if (!isEvidenceLimitedSmoke) {
  for (const name of overrideEnvNames) {
    if (__ENV[name]) {
      throw new Error(`${name} requires ${SMOKE_OVERRIDE_ENV}=1 because short or custom k6 runs are evidence-limited and are not production capacity evidence`);
    }
  }
}

const capacityContract = isEvidenceLimitedSmoke ? {
  mode: "evidence-limited-smoke",
  duration: __ENV.ZAPNA_V2026_K6_DURATION || "15s",
  timeUnit: "1s",
  otpRate: Number(__ENV.ZAPNA_V2026_K6_OTP_RATE || 34),
  challengeRate: Number(__ENV.ZAPNA_V2026_K6_CHALLENGE_RATE || 7),
  adapterRate: Number(__ENV.ZAPNA_V2026_K6_ADAPTER_RATE || 14),
  otpThreshold: 500,
  challengeThreshold: 100,
  adapterThreshold: 200,
} : {
  mode: "production-capacity-evidence",
  duration: PRODUCTION_DURATION,
  timeUnit: "1m",
  otpRate: PRODUCTION_OTP_SENDS_PER_MINUTE,
  challengeRate: PRODUCTION_CHALLENGE_CREATES_PER_MINUTE,
  adapterRate: PRODUCTION_ADAPTER_CONTEXT_CHECKS_PER_MINUTE,
  otpThreshold: PRODUCTION_OTP_SENDS_PER_MINUTE * PRODUCTION_MINUTES,
  challengeThreshold: PRODUCTION_CHALLENGE_CREATES_PER_MINUTE * PRODUCTION_MINUTES,
  adapterThreshold: PRODUCTION_ADAPTER_CONTEXT_CHECKS_PER_MINUTE * PRODUCTION_MINUTES,
};

if (isEvidenceLimitedSmoke) {
  console.warn(`V2-026 k6 rate-limit capacity drill is evidence-limited smoke only; ${SMOKE_OVERRIDE_ENV}=1 prevents this run from being treated as production capacity evidence.`);
}

export const options = {
  scenarios: {
    otp_send: {
      executor: "constant-arrival-rate",
      rate: capacityContract.otpRate,
      timeUnit: capacityContract.timeUnit,
      duration: capacityContract.duration,
      preAllocatedVUs: 8,
      exec: "otpSend",
    },
    step_up_challenge_create: {
      executor: "constant-arrival-rate",
      rate: capacityContract.challengeRate,
      timeUnit: capacityContract.timeUnit,
      duration: capacityContract.duration,
      preAllocatedVUs: 4,
      exec: "stepUpChallenge",
    },
    identity_adapter_context: {
      executor: "constant-arrival-rate",
      rate: capacityContract.adapterRate,
      timeUnit: capacityContract.timeUnit,
      duration: capacityContract.duration,
      preAllocatedVUs: 4,
      exec: "identityAdapter",
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<500"],
    v2_026_otp_send_attempts: [`count>=${capacityContract.otpThreshold}`],
    v2_026_step_up_challenge_attempts: [`count>=${capacityContract.challengeThreshold}`],
    v2_026_identity_adapter_attempts: [`count>=${capacityContract.adapterThreshold}`],
  },
};

const baseURL = __ENV.ZAPNA_CORE_BASE_URL || "http://core:8080";
const jsonHeaders = { "Content-Type": "application/json" };

export function otpSend() {
  const response = http.post(`${baseURL}/v1/auth/otp/send`, JSON.stringify({
    phone_e164: phoneE164(),
    purpose: "login",
    tenant_hint: "tenant-public-hint",
    register_if_missing: false,
    client_surface: "customer_app",
  }), {
    headers: {
      ...jsonHeaders,
      "Idempotency-Key": idempotencyKey("otp-send"),
    },
    tags: { v2_026_flow: "otp_send" },
  });
  if (isRouteEvidence(response)) {
    otpSendAttempts.add(1);
  }
}

export function stepUpChallenge() {
  const response = http.post(`${baseURL}/v1/auth/step-up/challenges`, JSON.stringify({
    action_key: "session_logout_all",
    target_type: "actor",
    target_id: "customer:v2-026-docker",
    case_id: null,
    device_binding_proof: "opaque-client-proof",
  }), {
    headers: {
      ...jsonHeaders,
      Authorization: invalidBearer(),
      "Idempotency-Key": idempotencyKey("step-up"),
    },
    tags: { v2_026_flow: "step_up_challenge_create" },
  });
  if (isRouteEvidence(response)) {
    stepUpChallengeAttempts.add(1);
  }
}

export function identityAdapter() {
  const response = http.post(`${baseURL}/v1/auth/session/context`, JSON.stringify({
    client_surface: "customer_app",
    device_binding_proof: "opaque-client-proof",
  }), {
    headers: {
      ...jsonHeaders,
      Authorization: invalidBearer(),
      "Idempotency-Key": idempotencyKey("session-context"),
    },
    tags: { v2_026_flow: "identity_adapter_context" },
  });
  if (isRouteEvidence(response)) {
    identityAdapterAttempts.add(1);
  }
}

function phoneE164() {
  if (!__ENV.ZAPNA_V2026_K6_PHONE_E164) {
    throw new Error("ZAPNA_V2026_K6_PHONE_E164 is required");
  }
  return __ENV.ZAPNA_V2026_K6_PHONE_E164;
}

function invalidBearer() {
  if (!__ENV.ZAPNA_V2026_K6_INVALID_BEARER) {
    throw new Error("ZAPNA_V2026_K6_INVALID_BEARER is required");
  }
  return __ENV.ZAPNA_V2026_K6_INVALID_BEARER;
}

function idempotencyKey(scope) {
  return `v2-026-${scope}-${__VU}-${__ITER}-${Date.now()}`;
}

function isRouteEvidence(response) {
  return response.status !== 0 && response.status !== 404 && (response.status < 500 || response.status === 503);
}

export function handleSummary() {
  return {
    stdout: `${JSON.stringify({
      schema_version: "v2-026.rate-limit-capacity.k6-summary.v1",
      capacity_contract: capacityContract,
      evidence_limited: isEvidenceLimitedSmoke,
      production_capacity_evidence: !isEvidenceLimitedSmoke,
    }, null, 2)}\n`,
  };
}
