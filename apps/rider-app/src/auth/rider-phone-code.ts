import {
  ZapnaNativePhoneCodeError,
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode,
  type ZapnaNativePhoneCodeFlow,
} from "@zapna/api-client-ts/native-phone-code-auth";
import * as ExpoCrypto from "expo-crypto";

import { appMetadata } from "../app-metadata";
import { getRiderAppApiClient } from "../api-client";
import { createExpoSecureAuthStorage } from "../security/secure-auth-storage";
import {
  establishRiderSession,
  type RiderSession,
} from "./rider-session-bootstrap";

export type RiderPhoneCodeResult =
  | { status: "success"; session: RiderSession }
  | {
      status: "error";
      message:
        | "That verification code is not valid. Try again."
        | "Verification is unavailable. Try again.";
    };

let activeFlow: ZapnaNativePhoneCodeFlow | null = null;

export async function startRiderPhoneCode(phone: string): Promise<void> {
  const client = createRiderPhoneCodeClient();
  activeFlow = await startZapnaNativePhoneCode({
    client,
    clientSurface: 'rider_app',
    phoneE164: phone,
    randomUUID: secureRandomUUID,
    randomBytes: secureRandomBytes,
  });
}

export async function verifyRiderPhoneCode(
  code: string,
): Promise<RiderPhoneCodeResult> {
  const flow = activeFlow;
  if (flow === null) {
    return {
      status: "error",
      message: "Verification is unavailable. Try again.",
    };
  }
  let storage: Awaited<ReturnType<typeof createExpoSecureAuthStorage>> | null = null;
  try {
    const client = createRiderPhoneCodeClient();
    const verified = await completeZapnaNativePhoneCode({
      client,
      clientSurface: 'rider_app',
      appVersion: appMetadata.nativeVersion,
      runtimeVersion: appMetadata.runtimeVersion,
      flow,
      code,
    });
    storage = await createExpoSecureAuthStorage({
      surface: "rider-app",
    });
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    await storage.storeZapnaDeviceBindingProof(verified.deviceBindingProof);
    try {
      const session = await establishRiderSession({
        client,
        storage,
        appVersion: appMetadata.nativeVersion,
        runtimeVersion: appMetadata.runtimeVersion,
        preEnrolledDeviceBindingProof: verified.deviceBindingProof,
        identityContext: verified.identityContext,
        randomUUID: secureRandomUUID,
      });
      activeFlow = null;
      return { status: "success", session };
    } catch {
      await storage.clearAuthSession();
      throw new Error("rider_session_unavailable");
    }
  } catch (error) {
    if (
      error instanceof ZapnaNativePhoneCodeError &&
      (error.code === "invalid_code" || error.code === "expired")
    ) {
      return {
        status: "error",
        message: "That verification code is not valid. Try again.",
      };
    }
    await storage?.clearAuthSession();
    return {
      status: "error",
      message: "Verification is unavailable. Try again.",
    };
  }
}

export async function resendRiderPhoneCode(phone: string): Promise<void> {
  await startRiderPhoneCode(phone);
}

export function clearRiderPhoneCodeFlow(): void {
  activeFlow = null;
}

function createRiderPhoneCodeClient() {
  return getRiderAppApiClient();
}

function secureRandomBytes(size: number): Uint8Array {
  return ExpoCrypto.getRandomValues(new Uint8Array(size));
}

function secureRandomUUID(): string {
  const bytes = secureRandomBytes(16);
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (value) => value.toString(16).padStart(2, "0"));
  return [
    hex.slice(0, 4).join(""),
    hex.slice(4, 6).join(""),
    hex.slice(6, 8).join(""),
    hex.slice(8, 10).join(""),
    hex.slice(10).join(""),
  ].join("-");
}
