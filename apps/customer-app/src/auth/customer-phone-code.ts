import {
  ZapnaNativePhoneCodeError,
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode,
  type ZapnaNativePhoneCodeFlow,
} from '@zapna/api-client-ts/native-phone-code-auth';
import { Platform } from 'react-native';

import appConfig from '../../app.config';
import { appMetadata } from '../app-metadata';
import { createCustomerAppApiClient } from '../api-client';
import { createExpoSecureAuthStorage } from '../security/secure-auth-storage';
import { establishCustomerSession } from './customer-session-bootstrap';

export type CustomerPhoneCodeResult =
  | { status: 'success' }
  | {
      status: 'error';
      message: 'That verification code is not valid. Try again.' | 'Verification is unavailable. Try again.';
    };

let activeFlow: ZapnaNativePhoneCodeFlow | null = null;

export async function startCustomerPhoneCode(phone: string): Promise<void> {
  activeFlow = await startZapnaNativePhoneCode({
    kratosPublicOrigin: appConfig.expo.extra.zapna.kratosPublicOrigin,
    phoneE164: phone,
  });
}

export async function verifyCustomerPhoneCode(code: string): Promise<CustomerPhoneCodeResult> {
  const flow = activeFlow;
  if (flow === null) {
    return { status: 'error', message: 'Verification is unavailable. Try again.' };
  }
  try {
    const verified = await completeZapnaNativePhoneCode({
      kratosPublicOrigin: appConfig.expo.extra.zapna.kratosPublicOrigin,
      flow,
      code,
    });
    const storage = await createExpoSecureAuthStorage({ surface: 'customer-app' });
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    if (Platform.OS !== 'android' && Platform.OS !== 'ios') {
      await storage.clearAuthSession();
      throw new Error('customer_session_unavailable');
    }
    const client = createCustomerAppApiClient({
      baseUrl: appConfig.expo.extra.zapna.apiBaseUrl,
      platform: Platform.OS,
      authToken: storage.getKratosNativeSessionToken
    });
    try {
      await establishCustomerSession({
        client,
        storage,
        appVersion: appMetadata.nativeVersion,
        runtimeVersion: appMetadata.runtimeVersion
      });
    } catch {
      await storage.clearAuthSession();
      throw new Error('customer_session_unavailable');
    }
    activeFlow = null;
    return { status: 'success' };
  } catch (error) {
    if (
      error instanceof ZapnaNativePhoneCodeError &&
      (error.code === 'invalid_code' || error.code === 'expired')
    ) {
      return { status: 'error', message: 'That verification code is not valid. Try again.' };
    }
    return { status: 'error', message: 'Verification is unavailable. Try again.' };
  }
}

export async function resendCustomerPhoneCode(phone: string): Promise<void> {
  await startCustomerPhoneCode(phone);
}

export function clearCustomerPhoneCodeFlow(): void {
  activeFlow = null;
}
