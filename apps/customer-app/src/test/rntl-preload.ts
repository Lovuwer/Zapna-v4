import { expect as bunExpect, mock } from 'bun:test';

// Bun cannot parse React Native's Flow entrypoint. RNTL only needs StyleSheet
// for its accessibility helpers, so keep the component smoke test host-only.
mock.module('react-native', () => ({
  StyleSheet: {
    flatten: (style: unknown) => style ?? null,
  },
}));

// RNTL's v14 entrypoint extends the global expect at import time. Bun exposes
// the same matcher through the named bun:test export, so make the preload
// ordering explicit without introducing Jest globals.
(globalThis as typeof globalThis & { expect: typeof bunExpect }).expect = bunExpect;
await import('@testing-library/react-native');
mock.restore();
