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
  activeFlow = await startZapnaNativePhoneCode({
    kratosPublicOrigin: appConfig.expo.extra.zapna.kratosPublicOrigin,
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
  try {
    const verified = await completeZapnaNativePhoneCode({
      kratosPublicOrigin: appConfig.expo.extra.zapna.kratosPublicOrigin,
      flow,
      code,
    });
    const storage = await createExpoSecureAuthStorage({
      surface: "picker-app",
    });
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    if (Platform.OS !== "android" && Platform.OS !== "ios") {
      await storage.clearAuthSession();
      throw new Error("picker_session_unavailable");
    }
    const client = createPickerAppApiClient({
      baseUrl: appConfig.expo.extra.zapna.apiBaseUrl,
      platform: Platform.OS,
      authToken: storage.getKratosNativeSessionToken,
      deviceBindingProof: storage.getZapnaDeviceBindingProof,
    });
    try {
      const session = await establishPickerSession({
        client,
        storage,
        appVersion: appMetadata.nativeVersion,
        runtimeVersion: appMetadata.runtimeVersion,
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
