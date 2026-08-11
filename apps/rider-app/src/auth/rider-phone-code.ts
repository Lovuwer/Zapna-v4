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
  activeFlow = await startZapnaNativePhoneCode({
    kratosPublicOrigin: appConfig.expo.extra.zapna.kratosPublicOrigin,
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
  try {
    const verified = await completeZapnaNativePhoneCode({
      kratosPublicOrigin: appConfig.expo.extra.zapna.kratosPublicOrigin,
      flow,
      code,
    });
    const storage = await createExpoSecureAuthStorage({
      surface: "rider-app",
    });
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    if (Platform.OS !== "android" && Platform.OS !== "ios") {
      await storage.clearAuthSession();
      throw new Error("rider_session_unavailable");
    }
    const client = createRiderAppApiClient({
      baseUrl: appConfig.expo.extra.zapna.apiBaseUrl,
      platform: Platform.OS,
      authToken: storage.getKratosNativeSessionToken,
      deviceBindingProof: storage.getZapnaDeviceBindingProof,
    });
    try {
      const session = await establishRiderSession({
        client,
        storage,
        appVersion: appMetadata.nativeVersion,
        runtimeVersion: appMetadata.runtimeVersion,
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
