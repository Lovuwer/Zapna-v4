import { describe, expect, test } from 'bun:test';
import { MAX_PAST_SEARCHES, pushSearch, type PastSearch } from '../searchHistory';

describe('pushSearch', () => {
  test('prepends and trims the term', () => {
    expect(pushSearch([], { term: '  milk ' })).toEqual([{ term: 'milk' }]);
  });

  test('ignores empty terms', () => {
    const list: PastSearch[] = [{ term: 'milk' }];
    expect(pushSearch(list, { term: '   ' })).toBe(list);
  });

  test('dedupes case-insensitively, newest entry wins', () => {
    const list = pushSearch([{ term: 'Milk' }, { term: 'atta' }], { term: 'milk', image: 'x' });
    expect(list).toEqual([{ term: 'milk', image: 'x' }, { term: 'atta' }]);
  });

  test('caps the list length', () => {
    let list: PastSearch[] = [];
    for (let i = 0; i < MAX_PAST_SEARCHES + 3; i++) {
      list = pushSearch(list, { term: `term-${i}` });
    }
    expect(list).toHaveLength(MAX_PAST_SEARCHES);
    expect(list[0].term).toBe(`term-${MAX_PAST_SEARCHES + 2}`);
  });
});
