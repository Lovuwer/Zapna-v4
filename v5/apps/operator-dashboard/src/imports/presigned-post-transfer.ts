import type { components } from "@zapna/api-client-ts";

const MAX_TRANSFER_SECONDS = 10 * 60;
const MAX_FIELD_COUNT = 32;
const MAX_FIELD_LENGTH = 4096;

export type PresignedTransferInput = Readonly<{
  target: components["schemas"]["TransferTarget"];
  source: Blob;
  declaredSizeBytes: number;
  declaredContentType: string;
  declaredSha256: string;
  allowedOrigins: ReadonlySet<string>;
  production?: boolean;
  signal?: AbortSignal;
  fetchImpl?: typeof fetch;
}>;

export type PresignedTransferResult = Readonly<{
  status: number;
  transferred: true;
}>;

export async function transferPresignedPost(input: PresignedTransferInput): Promise<PresignedTransferResult> {
  validateTarget(input.target, input.allowedOrigins, input.production === true);
  if (!Number.isSafeInteger(input.declaredSizeBytes) || input.declaredSizeBytes < 0 || input.source.size !== input.declaredSizeBytes) {
    throw new Error("upload_size_mismatch");
  }
  if (input.source.type !== input.declaredContentType) throw new Error("upload_content_type_mismatch");
  if (!/^sha256:[0-9a-f]{64}$/.test(input.declaredSha256)) throw new Error("upload_checksum_invalid");
  const digest = await sha256Blob(input.source, input.signal);
  if (digest !== input.declaredSha256) throw new Error("upload_checksum_mismatch");
  const fields = input.target.fields;
  const names = Object.keys(fields);
  if (names.length === 0 || names.length > MAX_FIELD_COUNT || names.includes("file")) throw new Error("upload_signed_fields_invalid");
  const form = new FormData();
  for (const name of names) {
    const value = fields[name];
    if (!name || name.length > MAX_FIELD_LENGTH || typeof value !== "string" || value.length === 0 || value.length > MAX_FIELD_LENGTH) {
      throw new Error("upload_signed_fields_invalid");
    }
    form.append(name, value);
  }
  form.append("file", input.source);
  const fetchImpl = input.fetchImpl ?? globalThis.fetch;
  const response = await fetchImpl(input.target.url, {
    method: "POST",
    body: form,
    signal: input.signal,
    credentials: "omit",
    cache: "no-store",
    redirect: "error",
    referrerPolicy: "no-referrer"
  });
  if (!response.ok) throw new Error("upload_storage_rejected");
  return { status: response.status, transferred: true };
}

export async function transferAndFinalizePresignedPost(
  input: PresignedTransferInput,
  finalize: () => Promise<void>
): Promise<PresignedTransferResult> {
  const result = await transferPresignedPost(input);
  await finalize();
  return result;
}

function validateTarget(target: components["schemas"]["TransferTarget"], allowedOrigins: ReadonlySet<string>, production: boolean): void {
  if (!target || typeof target.url !== "string" || !target.fields || allowedOrigins.size === 0) throw new Error("upload_target_invalid");
  let url: URL;
  try { url = new URL(target.url); } catch { throw new Error("upload_target_invalid"); }
  if (url.origin === "null" || !allowedOrigins.has(url.origin) || url.username || url.password || url.hash) throw new Error("upload_target_origin_invalid");
  if (production && url.protocol !== "https:") throw new Error("upload_target_https_required");
  const expiry = Date.parse(target.expires_at);
  const remainingSeconds = (expiry - Date.now()) / 1000;
  if (!Number.isFinite(expiry) || remainingSeconds <= 0 || remainingSeconds > MAX_TRANSFER_SECONDS) throw new Error("upload_target_expired");
}

export async function sha256Blob(source: Blob, signal?: AbortSignal): Promise<string> {
  if (signal?.aborted) throw signal.reason ?? new DOMException("The request was aborted.", "AbortError");
  const bytes = await source.arrayBuffer();
  if (signal?.aborted) throw signal.reason ?? new DOMException("The request was aborted.", "AbortError");
  const hash = await crypto.subtle.digest("SHA-256", bytes);
  return `sha256:${Array.from(new Uint8Array(hash), (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
}
