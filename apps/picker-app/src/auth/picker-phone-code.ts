import {
  ZapnaNativePhoneCodeError,
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode,
  type ZapnaNativePhoneCodeFlow,
} from "@zapna/api-client-ts/native-phone-code-auth";
import { Platform } from "react-native";

import appConfig from "../../app.config";
import { appMetadata } from "../app-metadata";
import { createPickerAppApiClient } from "../api-client";
import { createExpoSecureAuthStorage } from "../security/secure-auth-storage";
import {
  establishPickerSession,
  type PickerSession,
} from "./picker-session-bootstrap";

export type PickerPhoneCodeResult =
  | { status: "success"; session: PickerSession }
  | {
      status: "error";
      message:
        | "That verification code is not valid. Try again."
        | "Verification is unavailable. Try again.";
    };

let activeFlow: ZapnaNativePhoneCodeFlow | null = null;

export async function startPickerPhoneCode(phone: string): Promise<void> {
  const client = createPickerPhoneCodeClient();
  activeFlow = await startZapnaNativePhoneCode({
    client,
    clientSurface: 'picker_app',
    phoneE164: phone,
  });
}

export async function verifyPickerPhoneCode(
  code: string,
): Promise<PickerPhoneCodeResult> {
  const flow = activeFlow;
  if (flow === null) {
    return {
      status: "error",
      message: "Verification is unavailable. Try again.",
    };
  }
  let storage: Awaited<ReturnType<typeof createExpoSecureAuthStorage>> | null = null;
  try {
    const client = createPickerPhoneCodeClient();
    const verified = await completeZapnaNativePhoneCode({
      client,
      clientSurface: 'picker_app',
      appVersion: appMetadata.nativeVersion,
      runtimeVersion: appMetadata.runtimeVersion,
      flow,
      code,
    });
    storage = await createExpoSecureAuthStorage({
      surface: "picker-app",
    });
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    await storage.storeZapnaDeviceBindingProof(verified.deviceBindingProof);
    try {
      const session = await establishPickerSession({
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
      throw new Error("picker_session_unavailable");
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

export async function resendPickerPhoneCode(phone: string): Promise<void> {
  await startPickerPhoneCode(phone);
}

export function clearPickerPhoneCodeFlow(): void {
  activeFlow = null;
}

function createPickerPhoneCodeClient() {
  const platform = nativePlatform();
  if (platform === null) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", false);
  }
  return createPickerAppApiClient({
    baseUrl: appConfig.expo.extra.zapna.apiBaseUrl,
    platform,
  });
}

function nativePlatform(): "android" | "ios" | null {
  return Platform.OS === "android" || Platform.OS === "ios" ? Platform.OS : null;
}
