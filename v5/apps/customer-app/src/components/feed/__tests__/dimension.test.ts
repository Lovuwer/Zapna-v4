import { expect, test } from 'bun:test';
import { isControlScale, resolveDimension, resolveItemSize, resolvePadding } from '../dimension';

const CONTAINER = 327;

test('a relative height measures against the item width, not the container width', () => {
  // The Wishlist hero is width:1×container, height:1.352751×item-width (wishlist.md B.4). Both
  // references resolve to the same number only when the card fills its container, which is exactly
  // why a conflated implementation looks correct on this payload and mis-sizes every padded one.
  const { width, height } = resolveItemSize(
    {
      width: { type: 'TYPE_RELATIVE', value_: 0.5, reference: 'RELATIVE_DIMENSION_REFERENCE_CONTAINER_WIDTH' },
      height: { type: 'TYPE_RELATIVE', value_: 1.352751, reference: 'RELATIVE_DIMENSION_REFERENCE_WIDTH' },
    },
    CONTAINER
  );

  expect(width).toBe(CONTAINER * 0.5);
  expect(height).toBeCloseTo(CONTAINER * 0.5 * 1.352751, 5);
});

test('an unsized axis stays undefined so the caller keeps intrinsic layout', () => {
  expect(resolveItemSize(undefined, CONTAINER)).toEqual({ width: CONTAINER, height: undefined });
  expect(resolveDimension({ type: 'TYPE_RELATIVE', value_: 0 }, CONTAINER, CONTAINER)).toBeUndefined();
  expect(resolveDimension({ value_: 2 }, CONTAINER, CONTAINER)).toBeUndefined();
});

test('references this build has never decoded resolve to nothing rather than to a guess', () => {
  for (const reference of [
    'RELATIVE_DIMENSION_REFERENCE_DEVICE_WIDTH',
    'RELATIVE_DIMENSION_REFERENCE_DEVICE_HEIGHT',
    'RELATIVE_DIMENSION_REFERENCE_HEIGHT',
    'RELATIVE_DIMENSION_REFERENCE_DEVICE_FULL_HEIGHT',
  ] as const) {
    expect(resolveDimension({ type: 'TYPE_RELATIVE', value_: 1, reference }, CONTAINER, CONTAINER)).toBeUndefined();
  }

  expect(resolveDimension({ type: 'TYPE_ABSOLUTE', value_: 44 }, CONTAINER, CONTAINER)).toBe(44);
});

test("Wishlist's two ImageCardInfo boxes split into a button and a banner on geometry alone", () => {
  // Both cards arrive on the same type_url with the same padding; only the height ratio differs
  // (wishlist.md §C.3). The container is the hero/CTA width after the 33/50 wire insets.
  const CONTROL = 44; // tokens.size.control
  const cta = resolveItemSize(
    { height: { type: 'TYPE_RELATIVE', value_: 0.142395, reference: 'RELATIVE_DIMENSION_REFERENCE_WIDTH' } },
    CONTAINER
  );
  const hero = resolveItemSize(
    { height: { type: 'TYPE_RELATIVE', value_: 1.352751, reference: 'RELATIVE_DIMENSION_REFERENCE_WIDTH' } },
    CONTAINER
  );

  expect(isControlScale(cta.height, CONTROL)).toBe(true);
  expect(isControlScale(hero.height, CONTROL)).toBe(false);
  // An unsized height keeps the intrinsic banner layout rather than collapsing to a button.
  expect(isControlScale(undefined, CONTROL)).toBe(false);
  // The allowance stops just above the control height, so a squat banner is still a banner.
  expect(isControlScale(CONTROL * 1.5, CONTROL)).toBe(true);
  expect(isControlScale(CONTROL * 1.5 + 1, CONTROL)).toBe(false);
});

test('server padding overrides the token default per edge', () => {
  const fallback = { horizontal: 16, top: 24, bottom: 0 };

  expect(resolvePadding({ left: 33, top: 50, right: 33 }, fallback)).toEqual({
    paddingLeft: 33,
    paddingRight: 33,
    paddingTop: 50,
    // An unsent edge keeps the token, so a widget that sizes only its top inset does not collapse
    // its sides to zero.
    paddingBottom: 0,
  });
  expect(resolvePadding(undefined, fallback)).toEqual({
    paddingLeft: 16,
    paddingRight: 16,
    paddingTop: 24,
    paddingBottom: 0,
  });
});
