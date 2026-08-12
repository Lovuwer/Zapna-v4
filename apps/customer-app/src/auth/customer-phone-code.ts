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
  const client = createCustomerPhoneCodeClient();
  activeFlow = await startZapnaNativePhoneCode({
    client,
    clientSurface: 'customer_app',
    phoneE164: phone,
  });
}

export async function verifyCustomerPhoneCode(code: string): Promise<CustomerPhoneCodeResult> {
  const flow = activeFlow;
  if (flow === null) {
    return { status: 'error', message: 'Verification is unavailable. Try again.' };
  }
  let storage: Awaited<ReturnType<typeof createExpoSecureAuthStorage>> | null = null;
  try {
    const client = createCustomerPhoneCodeClient();
    const verified = await completeZapnaNativePhoneCode({
      client,
      clientSurface: 'customer_app',
      appVersion: appMetadata.nativeVersion,
      runtimeVersion: appMetadata.runtimeVersion,
      flow,
      code,
    });
    storage = await createExpoSecureAuthStorage({ surface: 'customer-app' });
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    await storage.storeZapnaDeviceBindingProof(verified.deviceBindingProof);
    try {
      await establishCustomerSession({
        client,
        storage,
        appVersion: appMetadata.nativeVersion,
        runtimeVersion: appMetadata.runtimeVersion,
        preEnrolledDeviceBindingProof: verified.deviceBindingProof,
        identityContext: verified.identityContext
      });
    } catch {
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
    await storage?.clearAuthSession();
    return { status: 'error', message: 'Verification is unavailable. Try again.' };
  }
}

export async function resendCustomerPhoneCode(phone: string): Promise<void> {
  await startCustomerPhoneCode(phone);
}

export function clearCustomerPhoneCodeFlow(): void {
  activeFlow = null;
}

function createCustomerPhoneCodeClient() {
  const platform = nativePlatform();
  if (platform === null) {
    throw new ZapnaNativePhoneCodeError('provider_unavailable', false);
  }
  return createCustomerAppApiClient({
    baseUrl: appConfig.expo.extra.zapna.apiBaseUrl,
    platform,
  });
}

function nativePlatform(): 'android' | 'ios' | null {
  return Platform.OS === 'android' || Platform.OS === 'ios' ? Platform.OS : null;
}
