import { describe, expect, test } from 'bun:test';
import { openProductSearch } from '../search-navigation';

describe('openProductSearch', () => {
  test('pushes the canonical Search route', () => {
    const pushed: string[] = [];

    openProductSearch({ push: (href) => pushed.push(href) });

    expect(pushed).toEqual(['/search']);
  });
});
