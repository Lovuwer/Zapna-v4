"use client";

import React, { useEffect, useRef, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import {
  completeZapnaBrowserPhoneCode,
  startZapnaNativePhoneCode,
  ZapnaNativePhoneCodeError,
  type ZapnaNativePhoneCodeFlow
} from "@zapna/api-client-ts";
import {
  parseOperatorLoginRuntimeConfig,
  type OperatorLoginRuntimeConfig
} from "../config/operator-runtime-config";
import { createOperatorDashboardApiClient } from "../api-client";
import {
  clearOperatorDeviceBindingProof,
  retainOperatorDeviceBindingProof
} from "./operator-device-binding";

type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  authMode?: unknown;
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
  const [flow, setFlow] = useState<ZapnaNativePhoneCodeFlow | null>(null);
  const [status, setStatus] = useState<"idle" | "sending" | "verifying">("idle");
  const [message, setMessage] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const operationRef = useRef(0);

  useEffect(() => () => {
    operationRef.current += 1;
    abortRef.current?.abort();
  }, []);

  async function start(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!runtime || status !== "idle") return;
    abortRef.current?.abort();
    const abort = new AbortController();
    const operation = ++operationRef.current;
    abortRef.current = abort;
    setStatus("sending");
    setMessage(null);
    try {
      clearOperatorDeviceBindingProof();
      const nextFlow = await startZapnaNativePhoneCode({
        client: createOperatorDashboardApiClient({
          baseUrl: runtime.apiOrigin,
          authMode: "cookie"
        }).generated,
        clientSurface: "operator_web",
        phoneE164: phone,
        signal: abort.signal
      });
      if (operation === operationRef.current) {
        setFlow(nextFlow);
        setMessage("If this operator account is active, a sign-in code was sent by SMS.");
      }
    } catch (error) {
      if (operation === operationRef.current && !abort.signal.aborted) {
        setMessage(loginMessage(error, "The sign-in service is temporarily unavailable."));
      }
    } finally {
      if (operation === operationRef.current) setStatus("idle");
    }
  }

  async function verify(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!runtime || !flow || status !== "idle") return;
    abortRef.current?.abort();
    const abort = new AbortController();
    const operation = ++operationRef.current;
    abortRef.current = abort;
    setStatus("verifying");
    setMessage(null);
    try {
      const verified = await completeZapnaBrowserPhoneCode({
        client: createOperatorDashboardApiClient({
          baseUrl: runtime.apiOrigin,
          authMode: "cookie"
        }).generated,
        clientSurface: "operator_web",
        appVersion: "operator-dashboard-0.0.0",
        runtimeVersion: "browser",
        flow,
        code,
        signal: abort.signal
      });
      if (operation === operationRef.current) {
        retainOperatorDeviceBindingProof(runtime.apiOrigin, verified.deviceBindingProof);
        router.replace("/operator/imports");
      }
    } catch (error) {
      if (operation === operationRef.current && !abort.signal.aborted) {
        setMessage(loginMessage(error, "The code could not be verified."));
      }
    } finally {
      if (operation === operationRef.current) setStatus("idle");
    }
  }

  if (!runtime) {
    return <section className="boundary-message" role="alert">
      <p className="eyebrow">Operator sign in</p>
      <h1>Sign-in configuration is unavailable.</h1>
      <p>The deployment must provide a same-origin Core HTTPS route and cookie authentication mode.</p>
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
            operationRef.current += 1;
            abortRef.current?.abort();
            abortRef.current = null;
            setFlow(null);
            setCode("");
            setMessage(null);
            setStatus("idle");
          }}>Use another number</button>
        </form>}
      {message ? <p className="sign-in-message" role="status">{message}</p> : null}
      <p className="sign-in-privacy">The protected session is held in a secure same-origin cookie. Codes and phone numbers are never placed in URLs.</p>
    </div>
  </section>;
}

function loginMessage(error: unknown, fallback: string): string {
  if (error instanceof ZapnaNativePhoneCodeError && error.code === "invalid_input") {
    return "Enter a valid Indian mobile number or 6-digit code.";
  }
  if (
    error instanceof ZapnaNativePhoneCodeError &&
    (error.code === "invalid_code" || error.code === "expired")
  ) {
    return "That code is invalid or expired. Request a new code and try again.";
  }
  return fallback;
}
