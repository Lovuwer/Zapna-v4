import { describe, expect, test } from 'bun:test';
import { tokens } from '../../../theme/tokens';
// The layout maths lives in its own React-Native-free module precisely so this test can
// import the shipped function directly — CategoryGrid.tsx imports the same one.
import { categoryGridLayout } from '../categoryGridLayout';

const widths = [320, 360, 411.4286, 480, 768];

function innerWidth(width: number) {
  return width - tokens.space.feedEdge * 2;
}

describe('CategoryGrid layout', () => {
  test('fills the inner width across realistic widths and column counts', () => {
    for (const width of widths) {
      for (let columns = 1; columns <= 6; columns += 1) {
        const { tileWidth, columnGap } = categoryGridLayout(width, columns);
        const usedWidth = tileWidth * columns + columnGap * (columns - 1);

        if (columns === 1) {
          // A single tile has no inter-column gap to absorb a fractional remainder.
          expect(usedWidth).toBeLessThanOrEqual(innerWidth(width));
        } else {
          expect(usedWidth).toBeCloseTo(innerWidth(width), 8);
        }
      }
    }
  });

  test('floors tile widths without overflowing and keeps the minimum gap', () => {
    for (const width of widths) {
      for (let columns = 1; columns <= 6; columns += 1) {
        const { tileWidth, columnGap } = categoryGridLayout(width, columns);
        const usedWidth = tileWidth * columns + columnGap * (columns - 1);

        expect(Number.isInteger(tileWidth)).toBe(true);
        expect(usedWidth).toBeLessThanOrEqual(innerWidth(width) + 1e-9);
        if (columns > 1) {
          expect(columnGap).toBeGreaterThanOrEqual(tokens.space.gridColumnGap);
        }
      }
    }
  });

  test('matches the device-width four-column layout', () => {
    const width = 411.4286;
    const columns = 4;
    const { tileWidth, columnGap } = categoryGridLayout(width, columns);
    const expectedGap =
      (innerWidth(width) - 88 * columns) / (columns - 1);

    expect(tileWidth).toBe(88);
    expect(columnGap).toBeCloseTo(expectedGap, 6);
  });

  test('uses no column gap for a single column', () => {
    const { tileWidth, columnGap } = categoryGridLayout(360, 1);

    expect(Number.isInteger(tileWidth)).toBe(true);
    expect(columnGap).toBe(0);
  });
});
