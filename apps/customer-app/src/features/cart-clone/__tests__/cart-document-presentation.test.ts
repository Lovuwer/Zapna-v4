import { describe, expect, test } from 'bun:test';

import { tokens } from '../../../theme/tokens';
import { cartClonePresentationDocument } from '../cart-document-presentation';

describe('Cart clone presentation projection', () => {
  test('removes the source-product widgets with semantic selectors', () => {
    const projected = cartClonePresentationDocument('<html><head></head></html>');

    for (const selector of [
      '#de-tipping-widget-cart',
      '[role="group"][aria-label="Savings widget"]',
      '[data-testid="cart-filler-widget-offer-text"]',
      '[data-testid="swiggy-one-widget-title"]',
      '[aria-label^="Delivery in "]',
      '[data-testid="toggle-switch-container"][aria-label="Enable incognito mode"]',
      '[data-testid="maxx-saver-cart-tab-MAX_SAVER"]',
    ]) {
      expect(projected).toContain(selector);
    }
    expect(projected).toContain("node.closest('[data-testid=\"cart-widget\"]')");
    expect(projected).toContain('(widget || node).remove()');
  });

  test('maps captured brand colours onto Zapna semantic tokens', () => {
    const projected = cartClonePresentationDocument(
      '<html><head><style>.cta{color:#ff5200;background:rgb(0,80,255)}.saved{color:#1ba672}</style></head></html>'
    );

    expect(projected.toLowerCase()).not.toContain('#ff5200');
    expect(projected.toLowerCase()).not.toContain('rgb(0,80,255)');
    expect(projected.toLowerCase()).not.toContain('#1ba672');
    expect(projected).toContain(tokens.color.accentInk);
    expect(projected).toContain(tokens.color.savings);
  });

  test('renders the surviving Cart mode as one uninterrupted surface', () => {
    const projected = cartClonePresentationDocument('<html><head></head></html>');

    expect(projected).toContain(
      '[data-testid="maxx-saver-cart-tabs"] > [role="group"] > [aria-hidden="true"]'
    );
    expect(projected).toContain('flex-basis: 100% !important;');
    expect(projected).toContain('animation: none !important;');
    expect(projected).toContain('transform: none !important;');
    expect(projected).toContain('box-shadow: none !important;');
  });
});
