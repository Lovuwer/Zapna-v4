/**
 * Base URL of the control plane (see `server/`).
 *
 * `localhost` only works for the web target and the iOS simulator, which share the dev
 * machine's loopback. A physical device or Android emulator resolves `localhost` to ITSELF,
 * so override this with the same API origin used by the native Zapna client:
 *   Android emulator   EXPO_PUBLIC_ZAPNA_API_URL=http://10.0.2.2:3001
 *   physical device    EXPO_PUBLIC_ZAPNA_API_URL=http://<your-LAN-IP>:3001
 *
 * `EXPO_PUBLIC_` values are inlined at BUILD time — restart the dev server after changing it.
 */
export const API_BASE_URL =
  process.env.EXPO_PUBLIC_ZAPNA_API_URL ??
  process.env.EXPO_PUBLIC_API_URL ??
  'http://localhost:3001';

export const APP_CONFIG = {
  freeDeliveryThreshold: 99,
  zapSaverThreshold: 500,
  handlingFee: 11.15,
  handlingFeeDiscounted: 1,
  deliveryFee: 30,
  gstCharges: 5.4,
  baseEtaMins: 15,
  tipOptions: [10, 20, 30],
} as const;
export type AppConfig = typeof APP_CONFIG;
