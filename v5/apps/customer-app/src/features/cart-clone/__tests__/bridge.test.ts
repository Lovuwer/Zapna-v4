import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { Script } from 'node:vm';

import {
  CART_CLONE_LINE_ARTWORK,
  cartCloneAccessibleDocument,
  cartCloneBill,
  cartCloneFooterAmount,
  cartCloneHydrateScript,
  cartCloneHydrationLines,
  cartCloneRecommendationTiles,
  cartCloneSurface,
  cartLineCloneId,
  isAllowedCartCloneNavigation,
  parseCartCloneBridgeMessage,
  paymentCloneHydrateScript,
  type CartCloneHydration,
} from '../bridge';
import type { CartBill } from '../../../api/cart-contract';
import type { CartLine, Product, Variant } from '../../../api/types';
import { tokens, withAlpha } from '../../../theme/tokens';

const variant = (id: string, label: string, price: number, mrp: number): Variant => ({
  id,
  label,
  price,
  mrp,
  unitLabel: label,
  inStock: true,
});

const paneer: CartLine = {
  lineId: 'fresh-malai-paneer:fresh-malai-paneer-200g',
  productId: 'fresh-malai-paneer',
  variantId: 'fresh-malai-paneer-200g',
  name: 'Dairora Fresh Paneer',
  image: '',
  label: '200 g',
  qty: 2,
};
const milk: CartLine = {
  productId: 'full-cream-milk',
  variantId: 'full-cream-milk-1l',
  name: 'Dairora Gold Full Cream Milk',
  image: '',
  label: '1 L',
  qty: 1,
};
const variants = new Map([
  ['fresh-malai-paneer-200g', variant('fresh-malai-paneer-200g', '200 g', 82, 105)],
  ['full-cream-milk-1l', variant('full-cream-milk-1l', '1 L', 74, 80)],
]);

describe('Cart clone surface', () => {
  test('a cold, still-empty store that later adopts the server cart lands on cart', () => {
    // The desired list is not persisted, so entering /cart cold always starts here.
    expect(cartCloneSurface([], false)).toBe('empty');
    // CartReconciliationHost adopts the durable server snapshot a moment later. The surface is
    // a function of the lines, not a value captured at mount, so it follows.
    expect(cartCloneSurface([paneer, milk], false)).toBe('cart');
  });

  test('removing the last line anywhere returns the empty surface', () => {
    expect(cartCloneSurface([milk], false)).toBe('cart');
    expect(cartCloneSurface([], false)).toBe('empty');
  });

  test('the coupon overlay outranks both', () => {
    expect(cartCloneSurface([paneer], true)).toBe('coupon');
    expect(cartCloneSurface([], true)).toBe('coupon');
  });
});

describe('Cart clone WebView boundary', () => {
  test('accepts only the local interaction vocabulary', () => {
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'navigate', destination: 'address' })
      )
    ).toEqual({ type: 'navigate', destination: 'address' });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'navigate', destination: 'add-address' })
      )
    ).toEqual({ type: 'navigate', destination: 'add-address' });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'navigate', destination: 'select-address' })
      )
    ).toEqual({ type: 'navigate', destination: 'select-address' });
    expect(
      parseCartCloneBridgeMessage(JSON.stringify({ type: 'quantity', delta: -1 }))
    ).toEqual({ type: 'quantity', delta: -1 });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'cart-state', state: 'coupon' })
      )
    ).toEqual({ type: 'cart-state', state: 'coupon' });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'gstin',
          value: '29ABCDE1234F1Z5',
        })
      )
    ).toEqual({ type: 'gstin', value: '29ABCDE1234F1Z5' });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'bag-preference',
          optOut: true,
        })
      )
    ).toEqual({ type: 'bag-preference', optOut: true });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'ui-state',
          canHandleBack: true,
        })
      )
    ).toEqual({ type: 'ui-state', canHandleBack: true });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'checkout', paymentMethod: 'cod' })
      )
    ).toEqual({ type: 'checkout', paymentMethod: 'cod' });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'checkout', paymentMethod: 'upi' })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'checkout',
          paymentMethod: 'cod',
          quoteId: 'caller-controlled',
        })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'cart-state', state: 'remote-url' })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'quantity', delta: 5 })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({ type: 'navigate', destination: 'https://swiggy.com' })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'gstin',
          value: 'not-a-gstin',
        })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'tip',
          amount: 501,
          autoApply: false,
        })
      )
    ).toBeUndefined();
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'recommendation',
          action: 'add',
          item: {
            id: 'instamart-clone:fresh-eggs:12-pieces',
            rootId: 'instamart-clone:fresh-eggs',
            name: 'Fresh Eggs White eggs',
            label: '12 Pieces',
            price: 108,
            mrp: 145,
          },
        })
      )
    ).toEqual({
      type: 'recommendation',
      action: 'add',
      item: {
        id: 'instamart-clone:fresh-eggs:12-pieces',
        rootId: 'instamart-clone:fresh-eggs',
        name: 'Fresh Eggs White eggs',
        label: '12 Pieces',
        price: 108,
        mrp: 145,
      },
    });
    expect(
      parseCartCloneBridgeMessage(
        JSON.stringify({
          type: 'recommendation',
          action: 'add',
          item: {
            id: 'instamart-clone:fresh-eggs',
            rootId: 'https://remote.example/product',
            name: 'Fresh Eggs White eggs',
            label: '12 Pieces',
            price: 108,
            mrp: 145,
          },
        })
      )
    ).toBeUndefined();
    expect(parseCartCloneBridgeMessage('{bad json')).toBeUndefined();
  });

  test('hydrates every real cart line, not just the first', () => {
    const hydrated = cartCloneHydrationLines(
      [paneer, milk],
      variants,
      new Map()
    );
    expect(hydrated).toEqual([
      {
        id: 'instamart-clone:zapna:fresh-malai-paneer:fresh-malai-paneer-200g',
        rootId:
          'instamart-clone:zapna:fresh-malai-paneer:fresh-malai-paneer-200g',
        name: 'Dairora Fresh Paneer',
        label: '200 g',
        price: 82,
        mrp: 105,
        qty: 2,
        image: CART_CLONE_LINE_ARTWORK,
      },
      {
        id: 'instamart-clone:zapna:full-cream-milk:full-cream-milk-1l',
        rootId: 'instamart-clone:zapna:full-cream-milk:full-cream-milk-1l',
        name: 'Dairora Gold Full Cream Milk',
        label: '1 L',
        price: 74,
        mrp: 80,
        qty: 1,
        image: CART_CLONE_LINE_ARTWORK,
      },
    ]);
  });

  test('a real line carries the drawn Zapna tile, never photography', () => {
    // F-007: the tile is `ProductArtwork`'s, resolved from tokens rather than restated as hexes,
    // and it is the same mark for every product — nothing about it is derived from the item.
    const svg = decodeURIComponent(
      CART_CLONE_LINE_ARTWORK.replace('data:image/svg+xml,', '')
    );
    expect(svg).toStartWith('<svg xmlns="http://www.w3.org/2000/svg"');
    expect(svg).toContain(`fill="${tokens.color.tileBg}"`);
    expect(svg).toContain(`fill="${withAlpha(tokens.color.primary, 0.2)}"`);
    expect(svg).toContain(`width="${tokens.size.cartItemImage}"`);
    // A raster payload here would be a captured photograph, which is the thing being replaced.
    expect(CART_CLONE_LINE_ARTWORK).not.toContain('base64');
    const [first, second] = cartCloneHydrationLines(
      [paneer, milk],
      variants,
      new Map()
    );
    expect(first?.image).toBe(second?.image);
  });

  test('a hydrated line id survives the document round trip back to its own line', () => {
    const [line] = cartCloneHydrationLines([paneer], variants, new Map());
    const echoed = parseCartCloneBridgeMessage(
      JSON.stringify({
        type: 'recommendation',
        action: 'decrement',
        item: { ...line, qty: undefined },
      })
    );
    expect(echoed?.type).toBe('recommendation');
    expect(
      new Map([paneer, milk].map((entry) => [cartLineCloneId(entry), entry])).get(
        echoed?.type === 'recommendation' ? echoed.item.id : ''
      )
    ).toBe(paneer);
  });

  test('an unreconciled line keeps the id the server will mint for it', () => {
    const { lineId, ...unreconciled } = paneer;
    expect(lineId).toBeString();
    expect(cartLineCloneId(unreconciled)).toBe(cartLineCloneId(paneer));
  });

  test('document-contributed lines keep their captured catalogue entry', () => {
    const cloneLine: CartLine = {
      productId: 'instamart-clone:fresh-eggs:12-pieces',
      variantId: 'instamart-clone:fresh-eggs:12-pieces:default',
      name: 'Fresh Eggs White eggs',
      image: '',
      label: '12 Pieces',
      qty: 1,
    };
    expect(
      cartCloneHydrationLines(
        [milk, cloneLine],
        variants,
        new Map([
          [
            cloneLine.productId,
            { rootId: 'instamart-clone:fresh-eggs', price: 108, mrp: 145 },
          ],
        ])
      )
    ).toEqual([
      {
        id: 'instamart-clone:zapna:full-cream-milk:full-cream-milk-1l',
        rootId: 'instamart-clone:zapna:full-cream-milk:full-cream-milk-1l',
        name: 'Dairora Gold Full Cream Milk',
        label: '1 L',
        price: 74,
        mrp: 80,
        qty: 1,
        image: CART_CLONE_LINE_ARTWORK,
      },
      // No `image`: the document resolves this row's artwork from its own captured catalogue,
      // and that trade dress is deliberately kept.
      {
        id: 'instamart-clone:fresh-eggs:12-pieces',
        rootId: 'instamart-clone:fresh-eggs',
        name: 'Fresh Eggs White eggs',
        label: '12 Pieces',
        price: 108,
        mrp: 145,
        qty: 1,
      },
    ]);
  });

  test('a line with no catalogue variant is withheld rather than mispriced', () => {
    expect(cartCloneHydrationLines([paneer, milk], new Map(), new Map())).toEqual(
      []
    );
  });

  test('silences unlabelled images without renaming the labelled ones', () => {
    const transformed = cartCloneAccessibleDocument(
      '<img src="data:image/avif;base64,AAAA" width="20">' +
        '<img alt="PhonePe" src="data:image/avif;base64,BBBB">'
    );
    expect(transformed).toBe(
      '<img alt="" src="data:image/avif;base64,AAAA" width="20">' +
        '<img alt="PhonePe" src="data:image/avif;base64,BBBB">'
    );
  });

  test('promotes the section titles to headings without touching their markup', () => {
    expect(
      cartCloneAccessibleDocument(
        '<div class="sc-gEvEer ilLMA-d">Your Cart</div>' +
          '<div data-testid="savings-corner-widget-title" class="sc-gEvEer iQsncR">SAVINGS CORNER</div>' +
          '<div class="R9GFj"><div class="sc-gEvEer hQsUkS">Bill Details</div></div>'
      )
    ).toBe(
      '<div class="sc-gEvEer ilLMA-d" role="heading" aria-level="1">Your Cart</div>' +
        '<div data-testid="savings-corner-widget-title" class="sc-gEvEer iQsncR" role="heading" aria-level="2">SAVINGS CORNER</div>' +
        '<div class="R9GFj"><div class="sc-gEvEer hQsUkS" role="heading" aria-level="2">Bill Details</div></div>'
    );
  });

  const hydration = (
    money: Pick<CartCloneHydration, 'footerTotal' | 'footerOriginalTotal'>
  ): CartCloneHydration => ({
    primaryQuantity: 0,
    bagOptOut: false,
    addressReady: true,
    addressSummary: 'Home · Flat 4B, Marian Residency',
    deliveryPromise: 'Schedule delivery',
    recommendations: [],
    ...money,
  });

  test('one write carries the hydrate and the accessibility pass that follows it', () => {
    const script = cartCloneHydrateScript(hydration({}));
    // The document's own hydrate paints the visible values; the pass can only mirror them
    // afterwards, so both have to travel in the same injected string.
    expect(script.indexOf('__ZAPNA_CART_CLONE_HYDRATE__')).toBeLessThan(
      script.indexOf('aria-label')
    );
    expect(script).toContain('Home · Flat 4B, Marian Residency');
    expect(script).toEndWith('true;');
  });

  test('the footer prints the server amount without the sign the capture draws itself', () => {
    // Both footer amounts render `₹` from a captured `:before`, so the hydration carries the
    // server's string minus that one glyph — nothing is re-derived from the digits.
    expect(cartCloneFooterAmount('₹120.40')).toBe('120.40');
    expect(cartCloneFooterAmount('₹185')).toBe('185');
    expect(cartCloneFooterAmount('₹1,204.50')).toBe('1,204.50');
    // Anything else is not an amount this footer can print, and a blank beats a guess.
    expect(cartCloneFooterAmount(undefined)).toBeUndefined();
    expect(cartCloneFooterAmount('')).toBeUndefined();
    expect(cartCloneFooterAmount('FREE')).toBeUndefined();
    expect(cartCloneFooterAmount('Rs. 120.40')).toBeUndefined();
    expect(cartCloneFooterAmount('-₹5')).toBeUndefined();
  });

  test("the footer's money is the server's, written before anything reads it", () => {
    const script = cartCloneHydrateScript(
      hydration({ footerTotal: '120.40', footerOriginalTotal: '156.55' })
    );
    expect(script).toContain('"footerTotal":"120.40"');
    expect(script).toContain('"footerOriginalTotal":"156.55"');
    expect(script).toContain('cart-footer-mini-bill-total-strike');
    // The captured footer's own number may not survive anywhere as a fallback.
    expect(script).not.toContain('171');
    // Document hydrate, then the server's money, then the pass that mirrors what is finally
    // painted — that pass copies the DOM, so a later money write would leave a screen reader
    // reading the number the document computed for itself.
    expect(script.indexOf('__ZAPNA_CART_CLONE_HYDRATE__')).toBeLessThan(
      script.indexOf('cart-footer-mini-bill-total')
    );
    expect(script.indexOf('cart-footer-mini-bill-total')).toBeLessThan(
      script.indexOf('cart-item-price')
    );
  });

  test('the server amount is held against the document repainting its own footer', () => {
    const script = cartCloneHydrateScript(hydration({ footerTotal: '120.40' }));
    // An in-WebView quantity tap, a tip, and the address-choice footer swap each repaint this
    // footer from the document's own arithmetic, and re-hydration is a server round trip away.
    // `#cart_footer` survives all three; `generated-contract.test.ts` pins that it exists.
    expect(script).toContain('MutationObserver');
    expect(script).toContain("querySelector('#cart_footer')");
    // The spoken label carries the amount too and has to survive the same swaps, so the
    // pristine sentence is stashed rather than re-derived from whatever is there now.
    expect(script).toContain('data-zapna-amount-label');
  });

  test('a basket the server has not answered for shows no amount at all', () => {
    const script = cartCloneHydrateScript(hydration({}));
    // Not zero, and not the document's arithmetic left standing as if it were the price: the
    // footer reads `To Pay:` and nothing else, the way payment omits its total (SYS-20).
    expect(script).not.toContain('"footerTotal"');
    expect(script).not.toContain('"footerOriginalTotal"');
    expect(script).toContain('data-zapna-amount-unset');
    // Emptying the node is not enough — it still draws its own `₹` — so the rule that removes it
    // lives in the route's stylesheet, and neither file fails loudly without the other.
    expect(
      readFileSync(join(import.meta.dir, '../CartCloneRoute.tsx'), 'utf8')
    ).toContain('[data-zapna-amount-unset="true"] { display: none; }');
  });

  // The shape `server/cart-upstream.ts:138-182` composes: four ordered lines, one of them free.
  const serverBill: CartBill = {
    lines: [
      {
        lineId: 'itemTotal',
        label: 'Item Total',
        displayValue: '₹140',
        displayOriginalValue: '₹168',
        emphasisRole: 'standard',
      },
      {
        lineId: 'handlingFee',
        label: 'Handling Fee',
        displayValue: '₹7',
        displayOriginalValue: '₹12.07',
        emphasisRole: 'standard',
      },
      {
        lineId: 'deliveryFee',
        label: 'Delivery Fee',
        displayValue: '₹30',
        displayDescription: 'Add items worth ₹59 to avail Free Delivery',
        emphasisRole: 'standard',
      },
      {
        lineId: 'gst',
        label: 'GST and Charges',
        displayValue: '₹5.40',
        emphasisRole: 'muted',
      },
    ],
    displayTotal: '₹182.40',
    displayOriginalTotal: '₹215.47',
  };

  test('the bill sheet carries the server lines in the server order, unlabelled by the capture', () => {
    const bill = cartCloneBill(serverBill, '₹182.40');
    // Server order is presentation order (`cart-contract.ts:73`): copied, never sorted, and the
    // labels are the server's own rather than the captured sheet's `Delivery Partner Fee`.
    expect(bill?.lines.map((line) => line.label)).toEqual([
      'Item Total',
      'Handling Fee',
      'Delivery Fee',
      'GST and Charges',
    ]);
    expect(bill?.lines[2]).toEqual({
      label: 'Delivery Fee',
      value: '₹30',
      description: 'Add items worth ₹59 to avail Free Delivery',
    });
    expect(bill?.lines[0]?.originalValue).toBe('₹168');
    expect(bill?.toPay).toBe('₹182.40');
    expect(bill?.toPayOriginal).toBe('₹215.47');
  });

  test("the sheet's To Pay is the string the footer prints, and fails closed with it", () => {
    // One guard, one string: the footer draws its own `₹`, the sheet spells it, and neither is
    // reachable without `verifiedCartDisplayTotal` having answered.
    expect(cartCloneBill(serverBill, '₹182.40')?.toPay).toBe('₹182.40');
    expect(cartCloneFooterAmount('₹182.40')).toBe('182.40');
    expect(cartCloneBill(serverBill, undefined)).toBeUndefined();
    // A shape the footer would refuse to print may not be spelled out in the sheet either.
    expect(cartCloneBill(serverBill, 'Rs. 182.40')).toBeUndefined();
    expect(
      cartCloneBill({ ...serverBill, displayOriginalTotal: 'FREE' }, '₹182.40')
        ?.toPayOriginal
    ).toBeUndefined();
  });

  test('free delivery is claimed only when the server line says so', () => {
    expect(cartCloneBill(serverBill, '₹182.40')?.freeDelivery).toBe(false);
    const waived: CartBill = {
      ...serverBill,
      lines: serverBill.lines.map((line) =>
        line.lineId === 'deliveryFee'
          ? { ...line, displayValue: 'FREE', displayOriginalValue: '₹30' }
          : line
      ),
    };
    expect(cartCloneBill(waived, '₹182.40')?.freeDelivery).toBe(true);
    // Keyed on the server's own id, so re-wording the label cannot silently switch it off.
    const relabelled: CartBill = {
      ...waived,
      lines: waived.lines.map((line) => ({ ...line, label: 'Shipping' })),
    };
    expect(cartCloneBill(relabelled, '₹182.40')?.freeDelivery).toBe(true);
  });

  test('the sheet renders the server rows and hides the ones it has no line for', () => {
    const script = cartCloneHydrateScript({
      ...hydration({ footerTotal: '182.40' }),
      bill: cartCloneBill(serverBill, '₹182.40'),
    });
    expect(script).toContain('"toPay":"₹182.40"');
    expect(script).toContain('"footerTotal":"182.40"');
    // Positional: line n into row n, so the capture's own row set never decides what shows.
    expect(script).toContain("querySelectorAll('[role=\"listitem\"]')");
    expect(script).toContain('bill.lines[index]');
    // Hidden, not zeroed and not invented — including the rules that bracketed them.
    expect(script).toContain("_1r10z");
    expect(script).toContain("display = shown ? '' : 'none'");
    // Held against `refreshCartSummary`, which restores every row from its captured HTML.
    expect(script).toContain("querySelector('#bill_details')");
    expect(script).toContain('__ZAPNA_CART_BILL_WATCH__');
    // The wallet card's own free-delivery claim answers to the same server line.
    expect(script).toContain('cart-filler-widget-tag');
    // The capture's fee schedule may not survive anywhere as a fallback.
    expect(script).not.toContain('Small Cart Fee');
    expect(script).not.toContain('Rain Fee');
  });

  test('the row writer decides from what the row renders, not from a marker it wrote', () => {
    // The device bug this replaces: the writer skipped a row when a marker attribute it had
    // stamped was still there. `refreshCartSummary` rewrites `To Pay` and `Item Total` with
    // `._2B_Hy.innerHTML = …`, which swaps the children and leaves the element and the marker
    // standing, so the pass read "already ours" and left the document's ₹143 under a footer
    // reading ₹78.40. Any guard that consults an attribute has the same hole.
    const script = cartCloneHydrateScript({
      ...hydration({ footerTotal: '78.40' }),
      bill: cartCloneBill(serverBill, '₹78.40'),
    });
    const writer = script.slice(
      script.indexOf('var writeBillRow'),
      script.indexOf('var applyServerBill')
    );
    expect(writer).not.toContain('getAttribute');
    expect(writer).not.toContain('data-zapna-bill-value');
    expect(writer).toContain(
      "value.textContent !== (line.originalValue || '') + line.value"
    );
  });

  test('every injected write parses as JavaScript', () => {
    // These passes are hand-written JS inside a template literal, so a stray brace or an escape
    // the outer literal eats is a silent no-op inside the WebView with nothing to fail on.
    for (const state of [
      hydration({}),
      { ...hydration({ footerTotal: '182.40' }), bill: cartCloneBill(serverBill, '₹182.40') },
    ]) {
      // Compiled, never run: `vm.Script` reports the syntax error and executes nothing.
      expect(() => new Script(cartCloneHydrateScript(state))).not.toThrow();
    }
  });

  test('an unanswered basket leaves the sheet dark rather than the capture standing', () => {
    const script = cartCloneHydrateScript(hydration({}));
    expect(script).not.toContain('"bill"');
    // With no `s.bill` the pass hides every row, so the capture's arithmetic is not on screen.
    expect(script).toContain('billShow(row, Boolean(line))');
    expect(script).toContain('billShow(totalRow, Boolean(bill))');
  });

  test('the address the pass writes is truncated by the route stylesheet', () => {
    // A real address is several lines where the capture was one; the attribute and the rule
    // that ellipsises it live in different files and neither fails loudly without the other.
    const attribute = 'data-zapna-address-summary';
    expect(
      cartCloneHydrateScript({
        primaryQuantity: 0,
        bagOptOut: false,
        addressReady: true,
        addressSummary: 'Home · Flat 4B, Marian Residency',
        deliveryPromise: 'Schedule delivery',
        recommendations: [],
      })
    ).toContain(attribute);
    expect(
      readFileSync(join(import.meta.dir, '../CartCloneRoute.tsx'), 'utf8')
    ).toContain(`[${attribute}="true"] {\n    white-space: nowrap;`);
  });

  test("the captured demo row is hidden by a rule the capture's own sheet cannot outrank", () => {
    // The row is never the user's cart, but the capture carries `._3BZ3_{display:flex}` a third
    // of a megabyte after this rule at equal specificity, so without `!important` it paints
    // until a hydrate writes an inline `display:none` — long enough to be read as a real line.
    expect(
      readFileSync(join(import.meta.dir, '../CartCloneRoute.tsx'), 'utf8')
    ).toContain('[data-zapna-primary-line="true"] { display: none !important; }');
  });

  test("the user's own rows are repointed at the drawn tile, the capture's are not", () => {
    const script = cartCloneHydrateScript({
      ...hydration({}),
      recommendations: cartCloneHydrationLines(
        [paneer, { ...paneer, productId: 'instamart-clone:fresh-eggs' }],
        variants,
        new Map()
      ),
    });
    // Matched the way the document matches its own rows, so a re-capture that renames the
    // minified classes cannot silently strand the write.
    expect(script).toContain('[data-zapna-recommendation-line="true"]');
    expect(script).toContain('CSS.escape(line.id)');
    expect(script).toContain('cart-item-thumbnail-container');
    // The pass can only run once the hydrate has cloned the rows it repoints.
    expect(script.indexOf('__ZAPNA_CART_CLONE_HYDRATE__')).toBeLessThan(
      script.indexOf('cart-item-thumbnail-container')
    );
    // One image in the payload: the clone-contributed line keeps its captured artwork.
    expect(script.split('data:image/svg+xml').length - 1).toBe(1);
  });

  test('one scheduled-delivery promise reaches the cart header', () => {
    const withPromise = cartCloneHydrateScript({
      ...hydration({}),
      deliveryPromise: 'Today, 6 – 8 PM',
    });
    expect(withPromise).toContain(
      '"deliveryPromise":"Today, 6 – 8 PM"'
    );
    expect(withPromise).toContain('[data-testid="sla"]');
    // The visible node is inside an `aria-hidden` wrapper; what is spoken is the heading label
    // the document rebuilds as `25 Mins, Total N items`, so only its ETA clause is replaced.
    expect(withPromise).toContain("closest('[role=\"heading\"]')");
    expect(withPromise).toContain('/^[^,]*/');
    expect(withPromise).not.toContain("'Delivery in ' +");
  });

  const catalogProduct = (
    id: string,
    name: string,
    money: Partial<Variant>,
    soldOut?: true
  ): Product => ({
    id,
    name,
    images: [],
    categoryId: 'fresh-items',
    subcategoryId: 'fresh-vegetables',
    etaMins: 12,
    isVeg: true,
    ...(soldOut ? { soldOut } : {}),
    variants: [{ ...variant(`${id}-1`, '400 g', 42, 55), ...money }],
  });

  const carrot = catalogProduct('ooty-carrot', 'Ooty Carrot', {
    displayPrice: '₹42',
    displayOriginalPrice: '₹55',
    displayDiscount: '24% OFF',
  });

  test('a recommendation tile carries the catalogue string, never a computed one', () => {
    const [tile] = cartCloneRecommendationTiles([carrot], new Set(), 8);
    // The tile shows the catalogue's finished strings minus the glyph the capture draws itself,
    // and hands the document's own bridge the same variant's raw numbers to post back — two
    // shapes of one fact, neither derived from the other (SYS-20).
    expect(tile).toEqual({
      id: 'instamart-clone:ooty-carrot',
      name: 'Ooty Carrot',
      label: '400 g',
      price: 42,
      mrp: 55,
      displayPrice: '42',
      displayMrp: '55',
      displayDiscount: '24% OFF',
      image: CART_CLONE_LINE_ARTWORK,
    });
    // The document's bridge only accepts an id in its own namespace, and it parses the
    // descriptor with `Number()`.
    expect(tile?.id.startsWith('instamart-clone:')).toBe(true);
    expect(Number(tile?.displayPrice)).toBe(tile?.price);
  });

  test('a tile the catalogue cannot back is dropped, never patched', () => {
    const unsellable = [
      // Sold out, and in stock but the product is not.
      catalogProduct('chips', 'Crispora Chips', { displayPrice: '₹100' }, true),
      catalogProduct('curd', 'Dairora Curd', {
        displayPrice: '₹52',
        inStock: false,
      }),
      // No finished price string: nothing to show but a number this device made up.
      catalogProduct('garlic', 'Garlic', {}),
      // A discount with no struck price is a claim the tile cannot show its working for.
      catalogProduct('cola', 'Cola Can', {
        displayPrice: '₹40',
        displayDiscount: '20% OFF',
      }),
    ];
    const tiles = cartCloneRecommendationTiles(unsellable, new Set(), 8);
    expect(tiles.map((tile) => tile.name)).toEqual(['Cola Can']);
    expect(tiles[0]?.displayDiscount).toBeUndefined();
    expect(tiles[0]?.displayMrp).toBeUndefined();
    // Already in the basket, and past the rail's last slot.
    expect(
      cartCloneRecommendationTiles([carrot], new Set(['ooty-carrot']), 8)
    ).toEqual([]);
    expect(
      cartCloneRecommendationTiles([carrot, carrot], new Set(), 1)
    ).toHaveLength(1);
  });

  test('both recommendation widgets are hydrated from the catalogue, or left alone', () => {
    const script = cartCloneHydrateScript({
      ...hydration({}),
      deliveryPromise: 'Schedule delivery',
      recommendationTiles: {
        forget: cartCloneRecommendationTiles([carrot], new Set(), 8),
        deals: [],
      },
    });
    // Both rails, found by the capture's own stable ids rather than a minified class.
    expect(script).toContain("getElementById('item-carousel_collection-ux4')");
    expect(script).toContain('[data-testid="claim-stealdeal-container"]');
    // The descriptor is rewritten too — it is what the document's ADD posts back, so a tile that
    // displayed our product while describing the capture's would add the capture's.
    expect(script).toContain("'data-zapna-recommendation-id', item.id");
    expect(script).toContain('"id":"instamart-clone:ooty-carrot"');
    // The capture's own item may not survive anywhere as a fallback.
    expect(script).not.toContain('Fresh Eggs White eggs');
    // A rail with nothing to show hides its widget rather than standing there empty.
    expect(script).toContain('[data-testid="cart-widget"]');
    // The pass can only rewrite tiles after the document's own hydrate has settled.
    expect(script.indexOf('__ZAPNA_CART_CLONE_HYDRATE__')).toBeLessThan(
      script.indexOf('item-carousel_collection-ux4')
    );
    expect(script).not.toContain('[aria-label^="Delivery in "]');
    // Fail closed: before the catalogue answers, the whole pass is skipped and the capture's own
    // tiles stand rather than fourteen slots blinking empty.
    expect(script).toContain('if (s.recommendationTiles)');
    expect(cartCloneHydrateScript(hydration({}))).not.toContain(
      '"recommendationTiles"'
    );
  });

  test('an address that contains markup cannot close the injected script', () => {
    const script = cartCloneHydrateScript({
      primaryQuantity: 0,
      bagOptOut: false,
      addressReady: true,
      addressSummary: 'Home · </script><script>alert(1)',
      deliveryPromise: 'Schedule delivery',
      recommendations: [],
    });
    expect(script).not.toContain('</script>');
    expect(script).toContain('\\u003c/script');
  });

  test('the payment hydrate writes only the basket summary it was handed', () => {
    const script = paymentCloneHydrateScript({
      headerSubtitle: '2 items. Total: ₹182',
      checkoutState: 'submitting',
    });
    // The captured amount is replaced; removed address markup is not hydrated.
    expect(script).not.toContain('₹146');
    expect(script).toContain('2 items. Total: ₹182');
    expect(script).not.toContain('dav_addr_dtls');
    expect(script).not.toContain('deliveryTimeText');
    // It must not drag the cart's hydrate into a document that has no cart.
    expect(script).not.toContain('__ZAPNA_CART_CLONE_HYDRATE__');
    expect(script).toContain('Placing order');
    expect(script).toContain('data-zapna-cod-submit');
    expect(script).toContain("setAttribute('aria-disabled'");
    expect(script).toEndWith('true;');
  });

  test('payment summary markup cannot close the injected script', () => {
    const script = paymentCloneHydrateScript({
      headerSubtitle: '</script><script>alert(1)',
      checkoutState: 'failed',
    });
    expect(script).not.toContain('</script>');
    expect(script).toContain('\\u003c/script');
  });

  test('payment method subtitles are allowed to wrap', () => {
    // F-081 lives entirely in that sheet: nothing else in this file would fail if the rule went
    // away, and the capture would silently truncate mid-word again.
    expect(
      readFileSync(join(import.meta.dir, '../PaymentCloneRoute.tsx'), 'utf8')
    ).toContain('div[data-testid$="_subtext"] { white-space: normal; }');
  });

  test('blocks every top-level navigation outside the bundled document', () => {
    expect(isAllowedCartCloneNavigation('about:blank')).toBeTrue();
    expect(isAllowedCartCloneNavigation('about:blank#bill')).toBeTrue();
    expect(
      isAllowedCartCloneNavigation('https://stores.swiggy.com/instamart/cart')
    ).toBeFalse();
    expect(isAllowedCartCloneNavigation('file:///data/cart.html')).toBeFalse();
    expect(isAllowedCartCloneNavigation('javascript:alert(1)')).toBeFalse();
  });
});
