// src/store/persist.ts
import { createJSONStorage, type StateStorage } from 'zustand/middleware';

/**
 * In-memory fallback used when the native AsyncStorage module is unavailable
 * (bun/node during unit tests). Keeps store modules importable off-device.
 */
const memory = new Map<string, string>();
const memoryStorage: StateStorage = {
  getItem: (name) => (memory.has(name) ? memory.get(name)! : null),
  setItem: (name, value) => void memory.set(name, value),
  removeItem: (name) => void memory.delete(name),
};

function loadNativeStorage(): StateStorage {
  // Only real device/web app runtimes should touch AsyncStorage. Under a bun/node
  // unit-test runtime the package resolves but its web shim throws on
  // `window.localStorage`, so `require` alone never falls back. Detect the test
  // runtime explicitly — native and web app runtimes have no `process.versions.bun`
  // or `.node`, so this cannot misfire on-device and drop us to in-memory storage.
  const versions = typeof process !== 'undefined' ? process.versions : undefined;
  if (versions && (versions.bun || versions.node)) return memoryStorage;
  try {
    // Loaded lazily via require so a throwing native import degrades gracefully.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('@react-native-async-storage/async-storage').default as StateStorage;
  } catch {
    return memoryStorage;
  }
}

/** Shared JSON storage for all persisted zustand stores. */
export const persistStorage = createJSONStorage(loadNativeStorage);
