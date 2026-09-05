import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const adoptionRoot = dirname(fileURLToPath(import.meta.url));
const appRoot = join(adoptionRoot, '..', '..');
const v5Root = join(adoptionRoot, '..', '..', '..', '..');
const repoRoot = join(adoptionRoot, '..', '..', '..', '..', '..');

test('customer catalog consumes the native Product-family API without listing or fixture fallback', async () => {
  const source = await readFile(join(appRoot, 'src', 'api', 'catalog.ts'), 'utf8');

  assert.match(source, /getCustomerAppApiClient/);
  assert.match(source, /\/v1\/catalog\/categories/);
  assert.match(source, /\/v1\/catalog\/products/);
  assert.doesNotMatch(source, /\/v1\/catalog\/listings/);
  assert.doesNotMatch(source, /adaptCatalogListing/);
  assert.doesNotMatch(source, /fixtures\/products|fixtures\/categories|fakeFetch/);
});

test('Phase 1 generated client exposes native Product routes without a temporary bridge', async () => {
  const [generated, client, catalog] = await Promise.all([
    readFile(join(v5Root, 'packages', 'api-client-ts', 'src', 'generated', 'catalog.ts'), 'utf8'),
    readFile(join(v5Root, 'packages', 'api-client-ts', 'src', 'client.ts'), 'utf8'),
    readFile(join(appRoot, 'src', 'api', 'catalog.ts'), 'utf8'),
  ]);

  assert.match(generated, /"\/v1\/catalog\/products"/);
  assert.match(generated, /"\/v1\/catalog\/products\/\{product_id\}"/);
  assert.match(client, /LegacyPaths\s*&\s*CatalogPaths/);
  assert.doesNotMatch(catalog, /as unknown as NativeProductCatalogClient/);
  assert.doesNotMatch(catalog, /nativeProductCatalogClient/);
});

test('category PLP delegates price-drop filtering and counts to the catalog server', async () => {
  const [catalog, landing, cartClone] = await Promise.all([
    readFile(join(appRoot, 'src', 'api', 'catalog.ts'), 'utf8'),
    readFile(join(appRoot, 'src', 'api', 'landing.ts'), 'utf8'),
    readFile(join(appRoot, 'src', 'features', 'cart-clone', 'CartCloneRoute.tsx'), 'utf8'),
  ]);

  assert.match(catalog, /priceDrop\?: boolean/);
  assert.match(catalog, /price_drop: options\.priceDrop/);
  assert.match(catalog, /getCategoryProductPage/);
  assert.match(landing, /getCategoryProductPage/);
  assert.match(landing, /productPage\.facets\.priceDropCount/);
  assert.doesNotMatch(catalog, /getCategoryPriceDropCount/);
  assert.doesNotMatch(landing, /filter\(hasPriceDrop\)/);
  assert.match(catalog, /getPriceDropProducts/);
  assert.match(cartClone, /getPriceDropProducts\(RECOMMENDATION_SLOTS, priceDropExclusions\)/);
  assert.match(cartClone, /price-drop-recommendations', priceDropExclusions/);
  assert.doesNotMatch(cartClone, /hasPriceDrop/);
  assert.doesNotMatch(cartClone, /sortProducts/);
});

test('cart recommendation architecture has no captured-descriptor Product fallback', async () => {
  const [cartClone, bridge] = await Promise.all([
    readFile(join(appRoot, 'src', 'features', 'cart-clone', 'CartCloneRoute.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'features', 'cart-clone', 'bridge.ts'), 'utf8'),
  ]);

  assert.doesNotMatch(cartClone, /RECOMMENDATION_CATALOG\.set/);
  assert.doesNotMatch(cartClone, /categoryId:\s*'cart-recommendations'/);
  assert.doesNotMatch(cartClone, /recommendationVariantId/);
  assert.match(cartClone, /if \(!tileProduct \|\| !tileVariant\) return;/);
  assert.match(bridge, /if \(!s\.recommendationTiles\)/);
  assert.match(bridge, /recShow\(forgetWidget, false\)/);
  assert.match(bridge, /recShow\(dealsWidget, false\)/);
});
test('product cards, PDP, and add-stepper preserve the default Variant and exact cart identity', async () => {
  const [card, sheet, stepper, cart] = await Promise.all([
    readFile(join(appRoot, 'src', 'components', 'product', 'ProductCard.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'components', 'product', 'ProductSheet.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'components', 'ui', 'AddStepper.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'store', 'cart.ts'), 'utf8'),
  ]);

  assert.match(card, /const variant = product\.variants\[0\]/);
  assert.match(sheet, /setVariantId\(product\?\.variants\[0\]\?\.id \?\? null\)/);
  assert.match(stepper, /add\(product, variant\)/);
  assert.match(
    cart,
    /line\.productId === product\.id\s*&&\s*line\.variantId === variant\.id/,
  );
  assert.match(
    cart,
    /productId: product\.id,\s*variantId: variant\.id/,
  );
});

test('PDP refreshes the authoritative Product family instead of trusting the card snapshot', async () => {
  const source = await readFile(
    join(appRoot, 'src', 'components', 'product', 'useProductSheet.tsx'),
    'utf8',
  );

  assert.match(source, /getProduct\(next\.id\)/);
  assert.doesNotMatch(source, /renders it without a fetch|no fetch/);
});

test('customer product artwork safely transitions from placeholder to accepted server imagery', async () => {
  const [artwork, card, sheet, media, apiConfig, productionAndroid] = await Promise.all([
    readFile(join(appRoot, 'src', 'components', 'product', 'ProductArtwork.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'components', 'product', 'ProductCard.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'components', 'product', 'ProductSheet.tsx'), 'utf8'),
    readFile(join(appRoot, 'src', 'api', 'media.ts'), 'utf8'),
    readFile(join(appRoot, 'src', 'api', 'config.ts'), 'utf8'),
    readFile(join(repoRoot, '.github', 'workflows', 'production-android.yml'), 'utf8'),
  ]);

  assert.match(card, /source=\{product\.images\[0\]\}/);
  assert.match(sheet, /source=\{product\.images\[0\]\}/);
  assert.match(artwork, /resolveServerMediaUri\(source\)/);
  assert.match(artwork, /uri \? \(/);
  assert.match(artwork, /<Image/);
  assert.match(artwork, /styles\.cap/);
  assert.match(artwork, /styles\.body/);
  assert.match(media, /CONTROL_PLANE_MEDIA/);
  assert.match(media, /media\\\/\[a-z0-9-\]\+/);
  assert.match(media, /file\/data\/content schemes never cross/);
  assert.match(apiConfig, /EXPO_PUBLIC_ZAPNA_API_URL/);
  assert.match(productionAndroid, /EXPO_PUBLIC_ZAPNA_API_URL:\s*https:\/\/api\.zapna\.shop/);
});
