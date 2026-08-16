import { expect, test } from 'bun:test';
import { nextPlaceholderIndex } from '../placeholders';

test('advances to the next index', () => {
  expect(nextPlaceholderIndex(0, 5)).toBe(1);
  expect(nextPlaceholderIndex(3, 5)).toBe(4);
});

test('wraps around at the end', () => {
  expect(nextPlaceholderIndex(4, 5)).toBe(0);
});

test('a full cycle visits every index once then repeats', () => {
  const len = 5;
  const seen: number[] = [];
  let i = 0;
  for (let step = 0; step < len; step++) {
    seen.push(i);
    i = nextPlaceholderIndex(i, len);
  }
  expect(seen).toEqual([0, 1, 2, 3, 4]);
  expect(i).toBe(0); // back to start
});
