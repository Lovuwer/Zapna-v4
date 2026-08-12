import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const appRoot = join(dirname(fileURLToPath(import.meta.url)), '..', '..');

test('customer catalog uses generated APIs without fixture fallback', async () => {
  const source = await readFile(join(appRoot, 'src', 'api', 'catalog.ts'), 'utf8');

  assert.match(source, /getCustomerAppApiClient/);
  assert.match(source, /\/v1\/catalog\/categories/);
  assert.match(source, /\/v1\/catalog\/listings/);
  assert.doesNotMatch(source, /fixtures\/products|fixtures\/categories|fakeFetch/);
});

test('PDP refreshes the authoritative listing instead of trusting the card snapshot', async () => {
  const source = await readFile(
    join(appRoot, 'src', 'components', 'product', 'useProductSheet.tsx'),
    'utf8',
  );

  assert.match(source, /getProduct/);
  assert.doesNotMatch(source, /renders it without a fetch|no fetch/);
});
