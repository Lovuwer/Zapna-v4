import path from 'node:path';
import { describe, expect, test } from 'bun:test';

const ENTRY_POINTS = [
  '../../../src/components/home/SearchBar.tsx',
  '../../../app/(tabs)/categories.tsx',
  '../../../app/category/[id].tsx',
];

describe('product Search entry points', () => {
  for (const relativePath of ENTRY_POINTS) {
    test(`${relativePath} calls the shared navigator`, async () => {
      const source = await Bun.file(path.join(import.meta.dir, relativePath)).text();

      expect(source).toContain('openProductSearch(router)');
    });
  }
});
