"use client";

import React, {
  useCallback,
  useEffect,
  useRef,
  useState
} from "react";
import { newIdempotencyKey } from "./operator-session-bootstrap";
import type { StepUpProofEvidenceSource } from "./operator-step-up-coordinator";
import type { OperatorTotpApi } from "./operator-totp-api";

type EvidenceRequest = Parameters<StepUpProofEvidenceSource>[0];
type EvidenceResult = Awaited<ReturnType<StepUpProofEvidenceSource>>;

type DialogState =
  | Readonly<{
      kind: "proof";
      request: EvidenceRequest;
      busy: boolean;
      enrolledNow: boolean;
      error?: string;
    }>
  | Readonly<{
      kind: "enrollment";
      request: EvidenceRequest;
      enrollmentId: string;
      provisioningUri: string;
      busy: boolean;
      error?: string;
    }>;

type PendingEvidence = {
  controller: AbortController;
  detachAbort: () => void;
  resolve: (value: EvidenceResult) => void;
};

export function useOperatorTotpEvidenceDialog(api?: OperatorTotpApi): Readonly<{
  dialog: React.ReactNode;
  evidenceSource?: StepUpProofEvidenceSource;
}> {
  const [dialogState, setDialogState] = useState<DialogState | null>(null);
  const pendingRef = useRef<PendingEvidence | null>(null);

  const finish = useCallback((value: EvidenceResult, abortRequest: boolean) => {
    const pending = pendingRef.current;
    if (!pending) return;
    pendingRef.current = null;
    pending.detachAbort();
    if (abortRequest) pending.controller.abort();
    setDialogState(null);
    pending.resolve(value);
  }, []);

  const evidenceSource: StepUpProofEvidenceSource | undefined = api
    ? (request) => {
        if (request.signal?.aborted) return Promise.reject(abortError());
        if (!request.requiredProofMethods.includes("totp")) {
          return Promise.resolve(undefined);
        }
        if (pendingRef.current) {
          const previous = pendingRef.current;
          pendingRef.current = null;
          previous.detachAbort();
          previous.controller.abort();
          previous.resolve(undefined);
        }
        return new Promise<EvidenceResult>((resolve, reject) => {
          const controller = new AbortController();
          const onAbort = () => {
            if (pendingRef.current?.controller !== controller) return;
            pendingRef.current = null;
            controller.abort();
            setDialogState(null);
            reject(abortError());
          };
          request.signal?.addEventListener("abort", onAbort, { once: true });
          pendingRef.current = {
            controller,
            detachAbort: () => request.signal?.removeEventListener("abort", onAbort),
            resolve
          };
          setDialogState({
            kind: "proof",
            request,
            busy: false,
            enrolledNow: false
          });
        });
      }
    : undefined;

  useEffect(() => () => {
    const pending = pendingRef.current;
    pendingRef.current = null;
    if (!pending) return;
    pending.detachAbort();
    pending.controller.abort();
    pending.resolve(undefined);
  }, []);

  async function beginEnrollment() {
    const pending = pendingRef.current;
    if (!api || !pending || !dialogState || dialogState.busy) return;
    setDialogState({ ...dialogState, busy: true, error: undefined });
    let result: Awaited<ReturnType<OperatorTotpApi["beginEnrollment"]>>;
    try {
      result = await api.beginEnrollment({
        idempotencyKey: newIdempotencyKey(),
        signal: pending.controller.signal
      });
    } catch (error) {
      if (isAbortError(error)) return;
      if (pendingRef.current === pending) {
        setDialogState({ ...dialogState, busy: false, error: "Authenticator setup is unavailable." });
      }
      return;
    }
    if (pendingRef.current !== pending || pending.controller.signal.aborted) return;
    if (!result.ok) {
      setDialogState({ ...dialogState, busy: false, error: result.error.title });
      return;
    }
    setDialogState({
      kind: "enrollment",
      request: dialogState.request,
      enrollmentId: result.data.enrollmentId,
      provisioningUri: result.data.provisioningUri,
      busy: false
    });
  }

  async function confirmEnrollment(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const pending = pendingRef.current;
    if (!api || !pending || dialogState?.kind !== "enrollment" || dialogState.busy) return;
    const code = totpCode(new FormData(event.currentTarget).get("totpCode"));
    if (!code) {
      setDialogState({ ...dialogState, error: "Enter the six-digit code from your authenticator." });
      return;
    }
    setDialogState({ ...dialogState, busy: true, error: undefined });
    let result: Awaited<ReturnType<OperatorTotpApi["confirmEnrollment"]>>;
    try {
      result = await api.confirmEnrollment({
        enrollmentId: dialogState.enrollmentId,
        totpCode: code,
        idempotencyKey: newIdempotencyKey(),
        signal: pending.controller.signal
      });
    } catch (error) {
      if (isAbortError(error)) return;
      if (pendingRef.current === pending) {
        setDialogState({ ...dialogState, busy: false, error: "Authenticator setup could not be confirmed." });
      }
      return;
    }
    if (pendingRef.current !== pending || pending.controller.signal.aborted) return;
    if (!result.ok) {
      setDialogState({ ...dialogState, busy: false, error: result.error.title });
      return;
    }
    setDialogState({
      kind: "proof",
      request: dialogState.request,
      busy: false,
      enrolledNow: true
    });
  }

  async function createEvidence(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const pending = pendingRef.current;
    if (!api || !pending || dialogState?.kind !== "proof" || dialogState.busy) return;
    const code = totpCode(new FormData(event.currentTarget).get("totpCode"));
    if (!code) {
      setDialogState({ ...dialogState, error: "Enter the six-digit code from your authenticator." });
      return;
    }
    setDialogState({ ...dialogState, busy: true, error: undefined });
    let result: Awaited<ReturnType<OperatorTotpApi["createChallengeEvidence"]>>;
    try {
      result = await api.createChallengeEvidence({
        challengeId: dialogState.request.challengeId,
        challengeNonce: dialogState.request.nonce,
        totpCode: code,
        idempotencyKey: newIdempotencyKey(),
        signal: pending.controller.signal
      });
    } catch (error) {
      if (isAbortError(error)) return;
      if (pendingRef.current === pending) {
        setDialogState({ ...dialogState, busy: false, error: "Authenticator verification is unavailable." });
      }
      return;
    }
    if (pendingRef.current !== pending || pending.controller.signal.aborted) return;
    if (!result.ok) {
      setDialogState({ ...dialogState, busy: false, error: result.error.title });
      return;
    }
    finish({
      proofMethod: result.data.proofMethod,
      proofEvidenceRef: result.data.proofEvidenceRef
    }, false);
  }

  const manualSecret = dialogState?.kind === "enrollment"
    ? provisioningSecret(dialogState.provisioningUri)
    : undefined;

  return {
    evidenceSource,
    dialog: dialogState ? (
      <div className="totp-dialog-backdrop">
        <section
          aria-labelledby="totp-dialog-title"
          aria-modal="true"
          className="totp-dialog"
          role="dialog"
        >
          {dialogState.kind === "enrollment" ? (
            <>
              <p className="eyebrow">First-time security setup</p>
              <h2 id="totp-dialog-title">Set up authenticator</h2>
              <p>Open the setup link on the device that holds your authenticator, or enter the key manually.</p>
              <a className="totp-setup-link" href={dialogState.provisioningUri}>
                Open in authenticator app
              </a>
              {manualSecret && (
                <div className="totp-manual-secret">
                  <span>Manual setup key</span>
                  <code>{manualSecret}</code>
                </div>
              )}
              <form className="settings-form" onSubmit={confirmEnrollment}>
                <label>Enrollment code<input
                  autoComplete="one-time-code"
                  inputMode="numeric"
                  maxLength={6}
                  name="totpCode"
                  pattern="[0-9]{6}"
                  required
                /></label>
                {dialogState.error && <p className="error-note" role="alert">{dialogState.error}</p>}
                <button className="action-button" disabled={dialogState.busy} type="submit">
                  {dialogState.busy ? "Confirming setup…" : "Confirm setup"}
                </button>
              </form>
            </>
          ) : (
            <>
              <p className="eyebrow">Protected checkout change</p>
              <h2 id="totp-dialog-title">Confirm with authenticator</h2>
              <p>{dialogState.enrolledNow
                ? "Setup is complete. Enter a fresh authenticator code to activate pricing."
                : "Enter the current six-digit code from your authenticator."}</p>
              <form className="settings-form" key={dialogState.enrolledNow ? "fresh" : "existing"} onSubmit={createEvidence}>
                <label>{dialogState.enrolledNow ? "Fresh authenticator code" : "Authenticator code"}<input
                  autoComplete="one-time-code"
                  autoFocus
                  inputMode="numeric"
                  maxLength={6}
                  name="totpCode"
                  pattern="[0-9]{6}"
                  required
                /></label>
                {dialogState.error && <p className="error-note" role="alert">{dialogState.error}</p>}
                <button className="action-button" disabled={dialogState.busy} type="submit">
                  {dialogState.busy ? "Verifying…" : "Verify code"}
                </button>
              </form>
              {!dialogState.enrolledNow && (
                <button
                  className="secondary-button"
                  disabled={dialogState.busy}
                  onClick={beginEnrollment}
                  type="button"
                >
                  Set up authenticator
                </button>
              )}
            </>
          )}
          <button
            className="secondary-button"
            onClick={() => finish(undefined, true)}
            type="button"
          >
            Cancel verification
          </button>
          <p className="totp-privacy">Codes and setup material are kept only for this dialog and are never stored in the browser.</p>
        </section>
      </div>
    ) : null
  };
}

function totpCode(value: FormDataEntryValue | null): string | null {
  return typeof value === "string" && /^\d{6}$/.test(value) ? value : null;
}

function provisioningSecret(uri: string): string | undefined {
  try {
    const value = new URL(uri).searchParams.get("secret")?.trim();
    return value || undefined;
  } catch {
    return undefined;
  }
}

function abortError(): DOMException {
  return new DOMException("The request was aborted.", "AbortError");
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
