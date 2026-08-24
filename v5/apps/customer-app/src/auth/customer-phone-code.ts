import {
  ZapnaNativePhoneCodeError,
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode,
  type ZapnaNativePhoneCodeFlow,
} from '@zapna/api-client-ts/native-phone-code-auth';
import * as ExpoCrypto from 'expo-crypto';

import { appMetadata } from '../app-metadata';
import { getCustomerAppApiClient } from '../api-client';
import { createExpoSecureAuthStorage } from '../security/secure-auth-storage';
import { establishCustomerSession } from './customer-session-bootstrap';

export type CustomerPhoneCodeResult =
  | { status: 'success' }
  | {
      status: 'error';
      message: 'That verification code is not valid. Try again.' | 'Verification is unavailable. Try again.';
      failureStage?: CustomerPhoneCodeVerifyFailureStage;
    };

export type CustomerPhoneCodeVerifyFailureStage =
  | 'native_verify'
  | 'secure_store_open'
  | 'secure_store_session'
  | 'secure_store_proof'
  | 'secure_read_session'
  | 'secure_read_proof'
  | 'session_context'
  | 'session_context_transport'
  | 'session_context_response'
  | 'session_context_contract';

export type CustomerPhoneCodeStartErrorCode =
  | 'invalid_input'
  | 'provider_unavailable'
  | 'client_type_error'
  | 'client_reference_error'
  | 'client_exception'
  | 'runtime_platform'
  | 'secure_random_uuid'
  | 'secure_random_bytes'
  | 'send_response';

let activeFlow: ZapnaNativePhoneCodeFlow | null = null;

export async function startCustomerPhoneCode(phone: string): Promise<void> {
  const client = createCustomerPhoneCodeClient();
  activeFlow = await startZapnaNativePhoneCode({
    client,
    clientSurface: 'customer_app',
    phoneE164: phone,
    randomUUID: secureRandomUUID,
    randomBytes: secureRandomBytes,
  });
}

export async function verifyCustomerPhoneCode(code: string): Promise<CustomerPhoneCodeResult> {
  const flow = activeFlow;
  if (flow === null) {
    return {
      status: 'error',
      message: 'Verification is unavailable. Try again.',
      failureStage: 'native_verify',
    };
  }
  let storage: Awaited<ReturnType<typeof createExpoSecureAuthStorage>> | null = null;
  let failureStage: CustomerPhoneCodeVerifyFailureStage = 'native_verify';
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
    failureStage = 'secure_store_open';
    storage = await createExpoSecureAuthStorage({ surface: 'customer-app' });
    failureStage = 'secure_store_session';
    await storage.storeKratosNativeSessionToken(verified.sessionToken);
    failureStage = 'secure_store_proof';
    await storage.storeZapnaDeviceBindingProof(verified.deviceBindingProof);
    failureStage = 'secure_read_session';
    if (await storage.getKratosNativeSessionToken() !== verified.sessionToken) {
      throw new Error('secure_session_readback_mismatch');
    }
    failureStage = 'secure_read_proof';
    if (await storage.getZapnaDeviceBindingProof() !== verified.deviceBindingProof) {
      throw new Error('secure_proof_readback_mismatch');
    }
    failureStage = 'session_context';
    try {
      await establishCustomerSession({
        client,
        storage,
        appVersion: appMetadata.nativeVersion,
        runtimeVersion: appMetadata.runtimeVersion,
        preEnrolledDeviceBindingProof: verified.deviceBindingProof,
        identityContext: verified.identityContext,
        randomUUID: secureRandomUUID,
      });
    } catch (error) {
      const contextStage = customerSessionFailureStage(error);
      if (contextStage) failureStage = contextStage;
      throw error;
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
    return {
      status: 'error',
      message: 'Verification is unavailable. Try again.',
      failureStage,
    };
  }
}

function customerSessionFailureStage(
  error: unknown,
): CustomerPhoneCodeVerifyFailureStage | null {
  if (!(error instanceof Error)) return null;
  switch (error.message) {
    case 'customer_session_context_transport':
      return 'session_context_transport';
    case 'customer_session_context_response':
      return 'session_context_response';
    case 'customer_session_context_contract':
      return 'session_context_contract';
    default:
      return null;
  }
}

export async function resendCustomerPhoneCode(phone: string): Promise<void> {
  await startCustomerPhoneCode(phone);
}

export function clearCustomerPhoneCodeFlow(): void {
  activeFlow = null;
}

export function customerPhoneCodeStartErrorCode(error: unknown): CustomerPhoneCodeStartErrorCode {
  if (error instanceof ZapnaNativePhoneCodeError) {
    if (error.failureStage) return error.failureStage;
    return error.code === 'invalid_input' ? 'invalid_input' : 'provider_unavailable';
  }
  if (error instanceof ReferenceError) return 'client_reference_error';
  if (error instanceof TypeError) return 'client_type_error';
  return 'client_exception';
}

function createCustomerPhoneCodeClient() {
  return getCustomerAppApiClient();
}

function secureRandomBytes(size: number): Uint8Array {
  return ExpoCrypto.getRandomValues(new Uint8Array(size));
}

function secureRandomUUID(): string {
  const bytes = secureRandomBytes(16);
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (value) => value.toString(16).padStart(2, '0'));
  return [
    hex.slice(0, 4).join(''),
    hex.slice(4, 6).join(''),
    hex.slice(6, 8).join(''),
    hex.slice(8, 10).join(''),
    hex.slice(10).join(''),
  ].join('-');
}
