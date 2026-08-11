import { expect, test } from 'bun:test';
import { useCartCroutonPresence } from '../cartCroutonPresence';

test('presence defaults to hidden and toggles', () => {
  useCartCroutonPresence.setState({ visible: false });
  useCartCroutonPresence.getState().setVisible(true);
  expect(useCartCroutonPresence.getState().visible).toBe(true);
});

test('setting the same value keeps referential identity (no needless re-render)', () => {
  useCartCroutonPresence.setState({ visible: true });
  const before = useCartCroutonPresence.getState();
  before.setVisible(true);
  expect(useCartCroutonPresence.getState()).toBe(before);
});
