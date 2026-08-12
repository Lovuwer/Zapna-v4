import {
  ZapnaNativePhoneCodeError,
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode,
  type ZapnaNativePhoneCodeFlow,
} from "@zapna/api-client-ts/native-phone-code-auth";
import { Platform } from "react-native";

import appConfig from "../../app.config";
import { appMetadata } from "../app-metadata";
import { createRiderAppApiClient } from "../api-client";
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
  const platform = nativePlatform();
  if (platform === null) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", false);
  }
  return createRiderAppApiClient({
    baseUrl: appConfig.expo.extra.zapna.apiBaseUrl,
    platform,
  });
}

function nativePlatform(): "android" | "ios" | null {
  return Platform.OS === "android" || Platform.OS === "ios" ? Platform.OS : null;
}
