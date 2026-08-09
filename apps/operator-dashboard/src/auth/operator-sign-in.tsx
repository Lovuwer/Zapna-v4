"use client";

import { useRef, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import {
  completeKratosCodeLogin,
  KratosCodeLoginError,
  startKratosCodeLogin,
  type KratosCodeLoginFlow
} from "./kratos-code-login";
import {
  clearTransientOperatorSessionToken,
  setTransientOperatorSessionToken
} from "./operator-auth-token";
import {
  parseOperatorLoginRuntimeConfig,
  type OperatorLoginRuntimeConfig
} from "../config/operator-runtime-config";

type RuntimeInput = Readonly<{
  authMode?: unknown;
  kratosPublicOrigin?: unknown;
  production?: unknown;
}>;

export function OperatorSignIn({ runtimeInput }: { runtimeInput: RuntimeInput }) {
  const router = useRouter();
  const [runtime] = useState<OperatorLoginRuntimeConfig | null>(() => {
    try {
      return parseOperatorLoginRuntimeConfig(runtimeInput);
    } catch {
      return null;
    }
  });
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [flow, setFlow] = useState<KratosCodeLoginFlow | null>(null);
  const [status, setStatus] = useState<"idle" | "sending" | "verifying">("idle");
  const [message, setMessage] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);

  async function start(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!runtime || status !== "idle") return;
    abortRef.current?.abort();
    const abort = new AbortController();
    abortRef.current = abort;
    clearTransientOperatorSessionToken();
    setStatus("sending");
    setMessage(null);
    try {
      const nextFlow = await startKratosCodeLogin({
        kratosPublicOrigin: runtime.kratosPublicOrigin,
        ownerPhone: phone,
        signal: abort.signal
      });
      setFlow(nextFlow);
      setMessage("If this operator account is active, a sign-in code was sent by SMS.");
    } catch (error) {
      setMessage(loginMessage(error, "The sign-in service is temporarily unavailable."));
    } finally {
      if (!abort.signal.aborted) setStatus("idle");
    }
  }

  async function verify(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!runtime || !flow || status !== "idle") return;
    abortRef.current?.abort();
    const abort = new AbortController();
    abortRef.current = abort;
    setStatus("verifying");
    setMessage(null);
    try {
      const session = await completeKratosCodeLogin({
        kratosPublicOrigin: runtime.kratosPublicOrigin,
        flow,
        code,
        signal: abort.signal
      });
      setTransientOperatorSessionToken(session.sessionToken);
      router.replace("/operator/imports");
    } catch (error) {
      setMessage(loginMessage(error, "The code could not be verified."));
    } finally {
      if (!abort.signal.aborted) setStatus("idle");
    }
  }

  if (!runtime) {
    return <section className="boundary-message" role="alert">
      <p className="eyebrow">Operator sign in</p>
      <h1>Sign-in configuration is unavailable.</h1>
      <p>The deployment must provide the approved Kratos HTTPS origin and bearer authentication mode.</p>
    </section>;
  }

  return <section className="sign-in-page">
    <div className="sign-in-panel">
      <p className="eyebrow">Protected operator access</p>
      <h1>Sign in to Zapna</h1>
      <p className="muted-copy">Use the individual Indian mobile number assigned to your owner or operator account.</p>
      {!flow
        ? <form onSubmit={start} className="sign-in-form">
          <label htmlFor="operator-phone">Mobile number</label>
          <input
            id="operator-phone"
            name="phone"
            type="tel"
            autoComplete="tel"
            inputMode="tel"
            placeholder="+91 98765 43210"
            value={phone}
            onChange={(event) => setPhone(event.target.value)}
            required
          />
          <button className="action-button" type="submit" disabled={status !== "idle"}>
            {status === "sending" ? "Sending code…" : "Send SMS code"}
          </button>
        </form>
        : <form onSubmit={verify} className="sign-in-form">
          <label htmlFor="operator-code">6-digit code</label>
          <input
            id="operator-code"
            name="code"
            type="text"
            autoComplete="one-time-code"
            inputMode="numeric"
            pattern="[0-9]{6}"
            maxLength={6}
            value={code}
            onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
            required
          />
          <button className="action-button" type="submit" disabled={status !== "idle"}>
            {status === "verifying" ? "Verifying…" : "Continue"}
          </button>
          <button type="button" onClick={() => {
            abortRef.current?.abort();
            setFlow(null);
            setCode("");
            setMessage(null);
          }}>Use another number</button>
        </form>}
      {message ? <p className="sign-in-message" role="status">{message}</p> : null}
      <p className="sign-in-privacy">The session stays in memory and is cleared when this tab reloads. Codes and phone numbers are never placed in URLs.</p>
    </div>
  </section>;
}

function loginMessage(error: unknown, fallback: string): string {
  if (error instanceof KratosCodeLoginError && error.code === "invalid_input") {
    return "Enter a valid Indian mobile number or 6-digit code.";
  }
  if (error instanceof KratosCodeLoginError && error.code === "invalid_code") {
    return "That code is invalid or expired. Request a new code and try again.";
  }
  return fallback;
}
