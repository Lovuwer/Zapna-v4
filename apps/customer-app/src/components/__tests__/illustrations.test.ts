import { describe, expect, mock, test } from 'bun:test';

const Stub = () => null;

mock.module('react-native-svg', () => ({
  default: Stub,
  Circle: Stub,
  Path: Stub,
  Rect: Stub,
}));

const { EmptyDevicesArt, ILLUSTRATIONS, PickLocationArt, resolveIllustration } = await import(
  '../illustrations'
);

const source = await Bun.file(new URL('../illustrations.tsx', import.meta.url)).text();

describe('resolveIllustration', () => {
  test('resolves every registered media identity', () => {
    for (const [id, art] of Object.entries(ILLUSTRATIONS)) {
      expect(resolveIllustration(id)).toBe(art);
    }
  });

  test('normalizes case, underscores, spaces and padding', () => {
    expect(resolveIllustration('  EMPTY_CART ')).toBe(ILLUSTRATIONS['empty-cart']);
    expect(resolveIllustration('Empty Search')).toBe(ILLUSTRATIONS['empty-search']);
  });

  test('renders nothing for an unknown or absent identity', () => {
    expect(resolveIllustration('no-such-state')).toBeNull();
    expect(resolveIllustration('')).toBeNull();
    expect(resolveIllustration(undefined)).toBeNull();
  });

  // The de-brand guarantee: the live capture's image_id is a vendor CDN URL. It must never
  // become a fetched image, so a URL-shaped identity resolves to nothing rather than falling
  // back to the remote source the way lib/images.ts#resolveTile deliberately does for tiles.
  test('never resolves a URL to artwork', () => {
    expect(resolveIllustration('https://media.example.test/server-empty-state.png')).toBeNull();
    expect(resolveIllustration('http://cdn.example.test/reorder.webp')).toBeNull();
    expect(resolveIllustration('//cdn.example.test/empty-cart.png')).toBeNull();
  });
});

describe('the illustration set', () => {
  test('every entry is a component', () => {
    for (const art of Object.values(ILLUSTRATIONS)) {
      expect(typeof art).toBe('function');
    }
  });

  test('carries no colour literals — every value comes from theme tokens', () => {
    expect(source).not.toMatch(/#[0-9a-fA-F]{3,8}/);
  });

  test('bundles no raster art', () => {
    expect(source).not.toMatch(/require\(|\.webp|\.png|\.jpg/);
  });

  // Art for a LOCAL screen is drawn in the same family but deliberately left unregistered:
  // ILLUSTRATIONS resolves *server* media identities, and no control-plane response names
  // Logout Options or onboarding/location. Registering an id the server never sends would
  // invent wire surface, so the omission is a decision and this is what holds it.
  test('local-only art is a component and stays out of the server registry', () => {
    const registered: unknown[] = Object.values(ILLUSTRATIONS);
    for (const art of [EmptyDevicesArt, PickLocationArt]) {
      expect(typeof art).toBe('function');
      expect(registered).not.toContain(art);
    }
    expect(resolveIllustration('pick-location')).toBeNull();
    expect(resolveIllustration('empty-devices')).toBeNull();
  });

  // The brand device is composed, not re-drawn (icons.tsx §6.6): PickLocationArt places the
  // shared BOLT_PATH. If someone inlines a second copy of that outline here, this fails.
  test('carries the shared bolt rather than a re-drawn one', () => {
    expect(source).toMatch(/\bBOLT_PATH\b/);
    expect(source).not.toMatch(/34\.2 12/);
  });
});
