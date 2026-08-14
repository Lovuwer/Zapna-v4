import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

import {
  cartCloneAccessibleDocument,
  cartCloneRecommendationDocument,
} from '../bridge';
import { CART_CLONE_HTML } from '../cartDocument.generated';
import { CART_COUPON_CLONE_HTML } from '../cartCouponDocument.generated';
import { CART_EMPTY_CLONE_HTML } from '../cartEmptyDocument.generated';
import { PAYMENT_CLONE_HTML } from '../paymentDocument.generated';

describe('generated Cart clone interaction contracts', () => {
  // CartCloneRoute splices its stylesheet in after this marker. A `replace` that matches
  // nothing fails silently, which is exactly how the injected version of that stylesheet
  // stopped working, so pin the anchor.
  test('every Cart surface exposes exactly one head splice anchor', () => {
    for (const document of [
      CART_CLONE_HTML,
      CART_COUPON_CLONE_HTML,
      CART_EMPTY_CLONE_HTML,
      // PaymentCloneRoute splices its own stylesheet in after the same marker (F-081).
      PAYMENT_CLONE_HTML,
    ]) {
      expect(document.split('<head>')).toHaveLength(2);
    }
  });

  test('only the populated Cart document ships the captured demo row', () => {
    // That stylesheet reaches all three surfaces, so its hide rule may only ever match the one
    // captured row. Every other mention is the document script's own `[…]` selector.
    const capturedRows = (document: string): number =>
      document.split('data-zapna-primary-line').length -
      document.split('[data-zapna-primary-line').length;
    expect(capturedRows(CART_CLONE_HTML)).toBe(1);
    expect(capturedRows(CART_COUPON_CLONE_HTML)).toBe(0);
    expect(capturedRows(CART_EMPTY_CLONE_HTML)).toBe(0);
  });

  test('cart document preserves stateful recommendation, tip, GSTIN, and back behavior', () => {
    expect(CART_CLONE_HTML).toContain(
      'window.__ZAPNA_CART_CLONE_HYDRATE__'
    );
    expect(CART_CLONE_HTML).toContain(
      'window.__ZAPNA_CART_CLONE_BACK__'
    );
    expect(CART_CLONE_HTML).toContain("type: 'recommendation'");
    expect(CART_CLONE_HTML).toContain("type: 'tip'");
    expect(CART_CLONE_HTML).toContain("type: 'gstin'");
    expect(CART_CLONE_HTML).toContain('renderTipSelection');
    expect(CART_CLONE_HTML).toContain('renderGstinSummary');
  });

  test('the recommendation transform leaves only what the catalogue can stand behind', () => {
    const before = CART_CLONE_HTML;
    const after = cartCloneRecommendationDocument(before);
    const count = (document: string, needle: RegExp): number =>
      (document.match(needle) ?? []).length;

    // The three tabs whose rails live in templates a DOM pass cannot reach, and the templates.
    expect(count(before, /<template id="zapna-recommendations-/g)).toBe(4);
    expect(count(after, /<template id="zapna-recommendations-/g)).toBe(0);
    expect(count(after, /role="tab" aria-labelledby="[^"]*" aria-selected="false"/g)).toBe(0);
    expect(after).toContain('>Did you forget?</div>');
    // The two templates the document's own line renderer clones from are a different thing and
    // must survive; deleting one empties every real cart row.
    expect(after).toContain('id="zapna-recommendation-line-template"');
    expect(after).toContain('id="zapna-recommendation-picker-template"');

    // 14 hydratable tiles left — 8 carousel, 6 steal — plus the three times the document's own
    // script names the attribute in a selector. 32 of the 49 were inside the templates.
    expect(count(before, /data-zapna-recommendation-control="true"/g)).toBe(49);
    expect(count(after, /data-zapna-recommendation-control="true"/g)).toBe(17);

    // A threshold computed against a basket, with no server line behind it (SYS-20) — gone from
    // the card and from the label a screen reader would have read in its place.
    expect(count(before, /claim-stealdeal-item-comm/g)).toBe(12);
    expect(count(after, /claim-stealdeal-item-comm/g)).toBe(0);
    expect(after).not.toContain('to claim your deal');
    expect(count(after, /data-testid="claim-stealdeal-item-container"/g)).toBe(6);

    // Every surviving `4 MINS` is on a tile badge the SLA pass reaches: an `aria-label` and the
    // node inside it, nothing else.
    expect(count(after, /4 MINS/g)).toBe(
      count(after, /aria-label="Delivery in 4 MINS"/g) * 2
    );

    // Structural only. The other surfaces carry none of this and must come through untouched.
    expect(cartCloneRecommendationDocument(CART_EMPTY_CLONE_HTML)).toBe(
      CART_EMPTY_CLONE_HTML
    );
    expect(cartCloneRecommendationDocument(CART_COUPON_CLONE_HTML)).toBe(
      CART_COUPON_CLONE_HTML
    );
  });

  test('every visible auxiliary Cart action has an offline interaction contract', () => {
    expect(CART_CLONE_HTML).toContain(
      '[data-testid="save-for-later-tag"]'
    );
    expect(CART_CLONE_HTML).toContain(
      '[data-testid="wishlist-tag"]'
    );
    expect(CART_CLONE_HTML).toContain(
      '[data-testid="cart-filler-widget-info-icon"]'
    );
    expect(CART_CLONE_HTML).toContain(
      '[data-testid="cart-filler-widget-cta"]'
    );
    expect(CART_CLONE_HTML).toContain('view all benefits');
    expect(CART_CLONE_HTML).toContain(
      '[data-testid="swiggy-one-widget-plan-add-cta"] button'
    );
    expect(CART_CLONE_HTML).toContain(
      'read cancellation policy'
    );
    expect(CART_CLONE_HTML).toContain(
      'Delivery partner tip'
    );
    expect(CART_CLONE_HTML).toContain('showInfoSurface');
    expect(CART_CLONE_HTML).toContain('showToast');
  });

  test('coupon document supports typed apply and inline invalid feedback', () => {
    expect(CART_COUPON_CLONE_HTML).toContain('applyEnteredCoupon');
    expect(CART_COUPON_CLONE_HTML).toContain(
      'Coupon code is invalid or not applicable'
    );
    expect(CART_COUPON_CLONE_HTML).toContain(
      'input[placeholder="Enter Coupon Code"]'
    );
  });

  // Every fix below is a `replace` or a `querySelector` against a capture nobody hand-edits, and
  // all of them fail silently when the capture is re-taken. Same reason the head anchor is pinned.
  test('no captured surface can announce an image as base64', () => {
    for (const document of [
      CART_CLONE_HTML,
      CART_COUPON_CLONE_HTML,
      CART_EMPTY_CLONE_HTML,
      PAYMENT_CLONE_HTML,
    ]) {
      const unlabelled = /<img (?![^>]*\balt=)/;
      expect(document).toMatch(unlabelled);
      expect(cartCloneAccessibleDocument(document)).not.toMatch(unlabelled);
    }
    // …and the four real `alt`s the payment capture ships survive it.
    expect(cartCloneAccessibleDocument(PAYMENT_CLONE_HTML)).toContain(
      'alt="PhonePe"'
    );
  });

  test('the cart document still carries the three titles worth promoting', () => {
    const promoted = cartCloneAccessibleDocument(CART_CLONE_HTML);
    expect(promoted).toContain('role="heading" aria-level="1">Your Cart<');
    // Upper-case in the capture, and the replace is case-sensitive: a re-capture that title-cases
    // it would drop the middle section out of heading navigation without failing anything else.
    expect(promoted).toContain('role="heading" aria-level="2">SAVINGS CORNER<');
    expect(promoted).toContain('role="heading" aria-level="2">Bill Details<');
  });

  test('the cart document exposes every node the accessibility pass mirrors', () => {
    for (const selector of [
      // F-076: the baked total label and the amount the hydrate rewrites under it.
      'aria-label="Total amount to pay',
      'data-testid="cart-footer-mini-bill-total"',
      // F-076: the visually-hidden line summary and the visible text it is rebuilt from.
      'class="novMV"',
      'data-testid="add_buttons_center"',
      'data-testid="cart-item-price"',
      // F-079: the element the delivery address is written into.
      'data-testid="cart-footer-generic-type-wrapper-title"',
    ]) {
      expect(CART_CLONE_HTML).toContain(selector);
    }
  });

  test('the cart document exposes every node the image and SLA passes write', () => {
    // F-007: the thumbnail the user's own rows are repointed at. The document's line renderer
    // only writes `src` when the item carries an image, and a Zapna line's never does, so this
    // selector is the whole fix — a rename would put the captured photograph back silently.
    expect(CART_CLONE_HTML).toContain(
      'data-testid="cart-item-thumbnail-container"'
    );
    expect(CART_CLONE_HTML).toContain(
      "line.setAttribute('data-zapna-recommendation-line', 'true')"
    );
    expect(CART_CLONE_HTML).toContain('if (image && item.image) image.src');
    // One order, one ETA. The visible node, and the heading whose `aria-label` is what a screen
    // reader actually reads — the document rebuilds it with the captured `25 Mins` hard-coded,
    // which is why the pass replaces the clause before its first comma rather than the whole
    // sentence the item count also lives in.
    expect(CART_CLONE_HTML).toContain('data-testid="sla"');
    expect(CART_CLONE_HTML).toContain('aria-label="25 Mins, Total 1 item"');
    expect(CART_CLONE_HTML).toContain("'25 Mins, Total '");
    // F-082: the tip row's two checkboxes. The route's stylesheet stacks the native input over
    // the styled span; both testids have to survive a re-capture for that rule to reach them.
    expect(CART_CLONE_HTML).toContain('data-testid="style-check-box"');
    expect(CART_CLONE_HTML).toContain('data-testid="input-box"');
  });

  test('the cart document exposes every node the footer total pass writes', () => {
    // F-077/F-067: the capture runs its own fee schedule and its own free-delivery threshold
    // inside the WebView, so both of these are overwritten with the server's finished amounts.
    expect(CART_CLONE_HTML).toContain(
      'data-testid="cart-footer-mini-bill-total-strike"'
    );
    // Both amounts draw their rupee sign from the capture's own stylesheet. That is why the
    // hydration carries digits, and why a footer with no server answer has to be hidden rather
    // than merely emptied — an emptied node still shows a lone `₹`.
    expect(CART_CLONE_HTML).toContain('content:"\\20B9"');
    // The observer that holds the server amount against the document's own repaints is scoped
    // to this id. The address-choice swap replaces the footer's innerHTML and leaves it
    // standing, which is the only reason a single observer covers every copy of the footer.
    expect(CART_CLONE_HTML).toContain('id="cart_footer"');
    expect(CART_CLONE_HTML).toContain('footer.innerHTML');
  });

  test('the cart document exposes every node the bill pass writes', () => {
    // The `View Detailed Bill` sheet. Every one of these is a minified class the bill pass
    // reaches by selector, and a re-capture that renames one would silently leave the sheet
    // showing the capture's own fee schedule again.
    expect(CART_CLONE_HTML).toContain('id="bill_details"');
    for (const selector of [
      // The row, its label side, its value side, its helper line, and the rules between groups.
      'class=\\"_1hlnr\\" role=\\"listitem\\"',
      'class=\\"_2w8Td\\"',
      'class=\\"_2B_Hy\\"',
      '_2j-f3\\">',
      'class=\\"_1r10z\\"',
      // The emphasis classes the pass reuses so a rewritten row keeps the capture's own look.
      'sc-gEvEer duHClz Pgpvd',
      'sc-gEvEer cPUNds Pgpvd',
      'sc-gEvEer hhVPwl Pgpvd',
      'sc-gEvEer ymEfJ Pgpvd _3WrNp',
      'data-testid=\\"billline-segment-text\\"',
      // The wallet card's own free-delivery claim, which now answers to the server's line.
      'data-testid=\\"cart-filler-widget-tag\\"',
    ]) {
      expect(JSON.stringify(CART_CLONE_HTML)).toContain(selector);
    }
    // The sheet has one more row than the server has lines, and three rules; the pass hides the
    // surplus rather than inventing rows, so it needs the capture to keep carrying them.
    const billDetails = CART_CLONE_HTML.slice(
      CART_CLONE_HTML.indexOf('id="bill_details"')
    );
    expect(billDetails.split('class="_1r10z"')).toHaveLength(4);
    // The document restores each row from its captured HTML on every refresh — the reason the
    // pass needs an observer rather than a single write.
    expect(CART_CLONE_HTML).toContain('baseBillRowState');
    expect(CART_CLONE_HTML).toContain('row.innerHTML = state.html');
  });

  test('the payment document exposes every node its hydrate writes', () => {
    // The payment header amount is captured literal text with no renderer behind it.
    expect(PAYMENT_CLONE_HTML).toContain('data-testid="header_subtitle"');
    // F-081: the subtitle the route's stylesheet un-clamps. Its full text is in the document;
    // only the captured `white-space: nowrap` truncates it.
    expect(PAYMENT_CLONE_HTML).toContain('data-testid="pg_mo_fc_subtext"');
    expect(PAYMENT_CLONE_HTML).toContain(
      'Pluxee card valid only on Restaurants &amp; Instamart'
    );
  });

  test('the payment document has no UPI of its own and two places to splice one', () => {
    // F-081. The capture contains no occurrence of the string at all — the account it was taken
    // from had no UPI instrument — so the whole section is the route's, not the capture's.
    expect(PAYMENT_CLONE_HTML).not.toContain('UPI');
    // It is spliced in front of the options list, which exists twice: the live `#root` and the
    // template `showPaymentSurface('options')` re-clones over it on every dismissal. Patching one
    // would make the section vanish the first time the user came back from a sub-surface.
    expect(
      PAYMENT_CLONE_HTML.split(
        '<div class="PaymentUIHandler-v4_container_ZafSrbGX PaymentUIHandler-v4_containerUx4_KFNI8yaR">'
      )
    ).toHaveLength(3);
    expect(PAYMENT_CLONE_HTML).toContain('id="zapna-payment-options-template"');
    // The row construction the section reuses, so it reads as part of the list.
    for (const selector of [
      'PaymentGroup-v4_paymentGroupHeaderTitle_RFR6vb1U',
      'PaymentOption-v4_containerBorder_z9xLmonW',
      'PaymentOption-v4_containerIconParent_EnBLsdK0',
      'PaymentOption-v4_containerTextWrapper_qAzJlNAj',
      'PaymentOption-v4_containerArrowIcon_y49T-0BZ',
    ]) {
      expect(PAYMENT_CLONE_HTML).toContain(selector);
    }
    // Deferred captured providers remain in the immutable donor document but are hidden by the
    // route. Phase 1 adds exactly one active, local COD row at the stable list anchor.
    expect(PAYMENT_CLONE_HTML).toContain('const destinations = [');
    expect(PAYMENT_CLONE_HTML).not.toContain('UPI. Pay using any UPI app');
    // The splice lives in the route; the anchor lives here. Neither fails loudly without the
    // other, and a `replace` in place of `replaceAll` would patch only the live copy.
    const route = readFileSync(
      join(import.meta.dir, '../PaymentCloneRoute.tsx'),
      'utf8'
    );
    expect(route).toContain('.replaceAll(\n          PAYMENT_OPTIONS_ANCHOR,');
    expect(route).toContain('aria-label="Cash on delivery. Pay when your order arrives. Place order"');
    // No credential surface, and no third-party marks: a single COD action and a generic icon.
    const declaration = route.slice(route.indexOf('const PAYMENT_COD_SECTION ='));
    const markup = declaration.slice(0, declaration.indexOf('\n\n'));
    expect(markup).toContain('data-testid="pg_cod"');
    expect(markup).toContain('data-zapna-cod-submit="true"');
    expect(markup).toContain("paymentMethod:'cod'");
    expect(markup).not.toMatch(/<input|<form|UPI ID|VPA|PIN|verify/i);
    expect(markup).not.toMatch(
      /PhonePe|Google ?Pay|GPay|Paytm|BHIM|Amazon ?Pay|CRED|\.(?:png|jpe?g|avif|webp)|base64/i
    );
  });

  test('the payment route removes the captured delivery-address summary and its spacing', () => {
    const route = readFileSync(
      join(import.meta.dir, '../PaymentCloneRoute.tsx'),
      'utf8'
    );

    expect(route).toContain(
      '[class*="DeliveryAddressView_wrapper_"]:has([data-testid="dav_outlet_name"])'
    );
    expect(route).toContain('display: none !important;');
    expect(route).toContain('container.children.length === 1');
    expect(route).toContain('--status-bar-height: 0px !important;');
    expect(route).toContain('height: 52px !important;');
    expect(route).toContain('cloneDocumentWithZapnaColors(PAYMENT_CLONE_HTML)');
    expect(route).toContain('[data-testid="pg_mo_fc"]');
    expect(route).toContain('[data-testid="pg_mo_other"]');
  });

  test('checkout reuses the existing delivery-slot sheet before payment', () => {
    const route = readFileSync(
      join(import.meta.dir, '../CartCloneRoute.tsx'),
      'utf8'
    );

    expect(route).toContain(
      'const deliverySlotSheetRef = useRef<SheetHandle>(null);'
    );
    expect(route).toContain('if (!slot) {');
    expect(route).toContain('deliverySlotSheetRef.current?.present();');
    expect(route).toContain(
      '<DeliverySlotSheet ref={deliverySlotSheetRef} />'
    );
    const sheet = readFileSync(
      join(import.meta.dir, '../../../components/cart/DeliverySlotSheet.tsx'),
      'utf8'
    );
    expect(sheet).toContain('listCustomerFulfilmentWindows');
    expect(sheet).toContain('serverAddressId');
    expect(sheet).toContain('addressVersion');
    expect(sheet).not.toContain('generateSlots');
  });

  test('cart removes the captured status-bar inset', () => {
    const route = readFileSync(
      join(process.cwd(), 'src/features/cart-clone/CartCloneRoute.tsx'),
      'utf8'
    );

    expect(route).toContain(
      '[data-testid="cart-header-container"].statusBarPadTop'
    );
    expect(route).toContain('--status-bar-height: 0px !important;');
  });

  test('checkout reserves the real native top inset outside both WebViews', () => {
    const safeAreaSurface = readFileSync(
      join(import.meta.dir, '../CheckoutSafeAreaSurface.tsx'),
      'utf8'
    );
    const cartRoute = readFileSync(
      join(import.meta.dir, '../CartCloneRoute.tsx'),
      'utf8'
    );
    const paymentRoute = readFileSync(
      join(import.meta.dir, '../PaymentCloneRoute.tsx'),
      'utf8'
    );

    expect(safeAreaSurface).toContain('const insets = useSafeAreaInsets();');
    expect(safeAreaSurface).toContain('height: insets.top');
    expect(cartRoute).toContain('<CheckoutSafeAreaSurface');
    expect(paymentRoute).toContain('<CheckoutSafeAreaSurface');
  });

  test('payment subpages expose an internal back contract', () => {
    expect(PAYMENT_CLONE_HTML).toContain(
      'window.__ZAPNA_CART_CLONE_BACK__'
    );
    expect(PAYMENT_CLONE_HTML).toContain("type: 'ui-state'");
    expect(PAYMENT_CLONE_HTML).toContain(
      'data-zapna-payment-transition'
    );
  });
});
