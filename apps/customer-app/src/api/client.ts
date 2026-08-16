export class ApiError extends Error {
  constructor(public code: 'unserviceable' | 'not_found') {
    super(code);
  }
}

let failureMode = false;
let latencyMin = 300;
let latencyMax = 600;

export interface RequestOptions {
  signal?: AbortSignal;
}

export class RequestAbortedError extends Error {
  override name = 'AbortError';

  constructor() {
    super('The request was cancelled');
  }
}

export function setFailureMode(on: boolean): void {
  failureMode = on;
}

export function __setLatencyForTests(min: number, max: number): void {
  latencyMin = min;
  latencyMax = max;
}

function delay(signal?: AbortSignal): Promise<void> {
  const ms = latencyMin + Math.random() * (latencyMax - latencyMin);
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(new RequestAbortedError());
      return;
    }

    const timer = setTimeout(() => {
      signal?.removeEventListener('abort', onAbort);
      resolve();
    }, ms);
    const onAbort = () => {
      clearTimeout(timer);
      signal?.removeEventListener('abort', onAbort);
      reject(new RequestAbortedError());
    };
    signal?.addEventListener('abort', onAbort, { once: true });
  });
}

export async function fakeFetch<T>(data: T, options: RequestOptions = {}): Promise<T> {
  await delay(options.signal);
  if (failureMode) {
    throw new ApiError('unserviceable');
  }
  return JSON.parse(JSON.stringify(data)) as T;
}
