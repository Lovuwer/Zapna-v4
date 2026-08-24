import { API_BASE_URL } from './config';
import { isBottomBar, type Any, type BottomBar } from './envelope';

const BOTTOM_BAR_TIMEOUT_MS = 4000;

export type BottomBarRequestFailureKind = 'transport' | 'http' | 'decode';

export class BottomBarRequestError extends Error {
  override name = 'BottomBarRequestError';

  constructor(
    public readonly kind: BottomBarRequestFailureKind,
    cause?: unknown
  ) {
    super(kind);
    this.cause = cause;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

async function fetchWithTimeout(signal?: AbortSignal): Promise<Response> {
  const controller = new AbortController();
  const abortFromCaller = () => controller.abort();
  if (signal?.aborted) controller.abort();
  else signal?.addEventListener('abort', abortFromCaller, { once: true });
  const timer = setTimeout(() => controller.abort(), BOTTOM_BAR_TIMEOUT_MS);
  try {
    return await fetch(`${API_BASE_URL}/chrome/bottom-bar`, {
      signal: controller.signal,
    });
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener('abort', abortFromCaller);
  }
}

/** Loads fixed shell chrome independently of whichever tab route mounted first. */
export async function getBottomBar(signal?: AbortSignal): Promise<BottomBar> {
  let response: Response;
  try {
    response = await fetchWithTimeout(signal);
  } catch (error) {
    if (signal?.aborted) throw error;
    throw new BottomBarRequestError('transport', error);
  }
  if (!response.ok) throw new BottomBarRequestError('http');

  let payload: unknown;
  try {
    payload = await response.json();
  } catch (error) {
    throw new BottomBarRequestError('decode', error);
  }
  if (!isRecord(payload) || !isRecord(payload.success)) {
    throw new BottomBarRequestError('decode');
  }
  const card = payload.success.card;
  const anyCard = card as Any;
  if (!isRecord(card) || !isBottomBar(anyCard)) {
    throw new BottomBarRequestError('decode');
  }
  return anyCard;
}
