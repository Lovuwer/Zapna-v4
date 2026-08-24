import type { JestNativeMatchers } from '@testing-library/react-native/dist/matchers/types';

declare module 'bun:test' {
  // RNTL's matcher interface is intentionally composed entirely by extension.
  // eslint-disable-next-line @typescript-eslint/no-empty-object-type
  interface Matchers<T = unknown> extends JestNativeMatchers<T> {}
}
