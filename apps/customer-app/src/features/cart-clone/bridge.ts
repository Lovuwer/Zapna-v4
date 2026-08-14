import type { CartBill } from '../../api/cart-contract';
import type { CartLine, Product, Variant } from '../../api/types';
import { tokens, withAlpha } from '../../theme/tokens';

/** The document only renders a line whose id lives in its own namespace. */
export const CART_CLONE_PRODUCT_PREFIX = 'instamart-clone:';
const CART_CLONE_LINE_PREFIX = `${CART_CLONE_PRODUCT_PREFIX}zapna:`;

export type CartCloneSurface = 'cart' | 'coupon' | 'empty';

/**
 * Derived every render, never stored. The desired-list store starts empty on every cold launch
 * and adopts the durable server cart a moment later, so a surface captured at mount locks the
 * page to the empty clone for the rest of the visit.
 */
export function cartCloneSurface(
  lines: readonly CartLine[],
  couponOpen: boolean
): CartCloneSurface {
  if (couponOpen) return 'coupon';
  return lines.length === 0 ? 'empty' : 'cart';
}

export type CartCloneBridgeMessage =
  | {
      type: 'ready';
      scrollHeight: number;
    }
  | {
      type: 'cart-scroll';
      destination: 'bill-details';
    }
  | {
      type: 'navigate';
      destination:
        | 'back'
        | 'address'
        | 'add-address'
        | 'select-address'
        | 'payment'
        | 'shop';
    }
  | {
      type: 'checkout';
      paymentMethod: 'cod';
    }
  | {
      type: 'quantity';
      delta: -1 | 1;
    }
  | {
      type: 'recommendation';
      action: 'add' | 'increment' | 'decrement';
      item: CartCloneRecommendationItem;
    }
  | {
      type: 'gstin';
      value: string;
    }
  | {
      type: 'bag-preference';
      optOut: boolean;
    }
  | {
      type: 'ui-state';
      canHandleBack: boolean;
    }
  | {
      type: 'cart-state';
      state: 'cart' | 'coupon' | 'coupon-applied' | 'empty';
    };

export interface CartCloneRecommendationItem {
  id: string;
  rootId: string;
  name: string;
  label: string;
  price: number;
  mrp: number;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function isBoundedText(
  value: unknown,
  maximumLength: number
): value is string {
  return (
    typeof value === 'string' &&
    value.length > 0 &&
    value.length <= maximumLength
  );
}

function parseRecommendationItem(
  value: unknown
): CartCloneRecommendationItem | undefined {
  if (
    !isRecord(value) ||
    !isBoundedText(value.id, 96) ||
    !value.id.startsWith('instamart-clone:') ||
    !isBoundedText(value.rootId, 96) ||
    !value.rootId.startsWith('instamart-clone:') ||
    !isBoundedText(value.name, 180) ||
    !isBoundedText(value.label, 80) ||
    typeof value.price !== 'number' ||
    !Number.isFinite(value.price) ||
    value.price < 0 ||
    value.price > 100_000 ||
    typeof value.mrp !== 'number' ||
    !Number.isFinite(value.mrp) ||
    value.mrp < value.price ||
    value.mrp > 100_000
  ) {
    return undefined;
  }
  return {
    id: value.id,
    rootId: value.rootId,
    name: value.name,
    label: value.label,
    price: value.price,
    mrp: value.mrp,
  };
}

/**
 * Treat WebView messages as an untrusted boundary even though the document is bundled.
 * Only the small, local Cart interaction vocabulary is allowed to reach native code.
 */
export function parseCartCloneBridgeMessage(
  raw: string
): CartCloneBridgeMessage | undefined {
  let value: unknown;
  try {
    value = JSON.parse(raw);
  } catch {
    return undefined;
  }
  if (!isRecord(value) || typeof value.type !== 'string') return undefined;

  if (
    value.type === 'ready' &&
    typeof value.scrollHeight === 'number' &&
    Number.isFinite(value.scrollHeight) &&
    value.scrollHeight >= 0
  ) {
    return { type: 'ready', scrollHeight: value.scrollHeight };
  }
  if (
    value.type === 'cart-scroll' &&
    value.destination === 'bill-details'
  ) {
    return { type: 'cart-scroll', destination: 'bill-details' };
  }
  if (
    value.type === 'checkout' &&
    value.paymentMethod === 'cod' &&
    Object.keys(value).length === 2
  ) {
    return { type: 'checkout', paymentMethod: 'cod' };
  }
  if (
    value.type === 'navigate' &&
    (value.destination === 'back' ||
      value.destination === 'address' ||
      value.destination === 'add-address' ||
      value.destination === 'select-address' ||
      value.destination === 'payment' ||
      value.destination === 'shop')
  ) {
    return { type: 'navigate', destination: value.destination };
  }
  if (
    value.type === 'quantity' &&
    (value.delta === -1 || value.delta === 1)
  ) {
    return { type: 'quantity', delta: value.delta };
  }
  if (
    value.type === 'recommendation' &&
    (value.action === 'add' ||
      value.action === 'increment' ||
      value.action === 'decrement')
  ) {
    const item = parseRecommendationItem(value.item);
    if (!item) return undefined;
    return {
      type: 'recommendation',
      action: value.action,
      item,
    };
  }
  if (
    value.type === 'gstin' &&
    typeof value.value === 'string' &&
    /^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][0-9A-Z]Z[0-9A-Z]$/.test(
      value.value
    )
  ) {
    return { type: 'gstin', value: value.value };
  }
  if (
    value.type === 'bag-preference' &&
    typeof value.optOut === 'boolean'
  ) {
    return {
      type: 'bag-preference',
      optOut: value.optOut,
    };
  }
  if (
    value.type === 'ui-state' &&
    typeof value.canHandleBack === 'boolean'
  ) {
    return {
      type: 'ui-state',
      canHandleBack: value.canHandleBack,
    };
  }
  if (
    value.type === 'cart-state' &&
    (value.state === 'cart' ||
      value.state === 'coupon' ||
      value.state === 'coupon-applied' ||
      value.state === 'empty')
  ) {
    return { type: 'cart-state', state: value.state };
  }
  return undefined;
}

/**
 * `ProductArtwork` as a document image (F-007, owner-set).
 *
 * A real cart line renders through the capture's own line renderer, whose item shape resolves
 * artwork as `rootItem?.image || ''` — and a Zapna line's `rootId` is its own id, which the
 * capture's recommendation catalogue has never heard of. So every row the user actually added
 * inherited the template's artwork, which is a photograph of a bowl of eggs: the de-brand
 * absolute says no product photography ships, and `ProductArtwork` is "the ONE place product
 * artwork is decided".
 *
 * This is that tile, redrawn for a document that can only take a URL: the flat `tileBg` field,
 * one generic packet mark at `primary` @ 20%, the same 20%x9% cap over the same 46%x44% body,
 * the pair centred. Self-contained, so nothing is fetched and the capture's CSP is untouched.
 * The mark is IDENTICAL for every product and is never selected from the product id.
 *
 * Sized to the capture's own thumbnail box (`._291Op` is 50x50 with `overflow:hidden` and an
 * 8 px radius, which is `size.cartItemImage`/`radius.cartItemImage`), so the container does the
 * clipping and the tile carries no radius of its own — the same division of labour
 * `ProductArtwork`'s `borderRadius` prop documents.
 */
const LINE_ART_BOX = tokens.size.cartItemImage;
const LINE_ART_MARK = withAlpha(tokens.color.primary, 0.2);
const LINE_ART_CAP = { w: LINE_ART_BOX * 0.2, h: LINE_ART_BOX * 0.09 };
const LINE_ART_BODY = { w: LINE_ART_BOX * 0.46, h: LINE_ART_BOX * 0.44 };
const LINE_ART_CAP_X = (LINE_ART_BOX - LINE_ART_CAP.w) / 2;
const LINE_ART_CAP_Y = (LINE_ART_BOX - LINE_ART_CAP.h - LINE_ART_BODY.h) / 2;
/**
 * React Native clamps a corner radius to what the side can carry, and the cap is shorter than
 * `thumbArt`; clamping here the same way is what keeps the mark identical to the native tile
 * instead of an over-rounded lozenge. The cap needs a path rather than a `<rect rx>` because
 * only its top corners are rounded and the body below it is wider, so it cannot hide them.
 */
const LINE_ART_CAP_R = Math.min(
  tokens.radius.thumbArt,
  LINE_ART_CAP.h,
  LINE_ART_CAP.w / 2
);
export const CART_CLONE_LINE_ARTWORK = `data:image/svg+xml,${encodeURIComponent(
  `<svg xmlns="http://www.w3.org/2000/svg" width="${LINE_ART_BOX}" height="${LINE_ART_BOX}" viewBox="0 0 ${LINE_ART_BOX} ${LINE_ART_BOX}">` +
    `<rect width="${LINE_ART_BOX}" height="${LINE_ART_BOX}" fill="${tokens.color.tileBg}"/>` +
    `<path fill="${LINE_ART_MARK}" d="M${LINE_ART_CAP_X + LINE_ART_CAP_R} ${LINE_ART_CAP_Y}` +
    `h${LINE_ART_CAP.w - LINE_ART_CAP_R * 2}` +
    `a${LINE_ART_CAP_R} ${LINE_ART_CAP_R} 0 0 1 ${LINE_ART_CAP_R} ${LINE_ART_CAP_R}` +
    `v${LINE_ART_CAP.h - LINE_ART_CAP_R}h-${LINE_ART_CAP.w}v-${LINE_ART_CAP.h - LINE_ART_CAP_R}` +
    `a${LINE_ART_CAP_R} ${LINE_ART_CAP_R} 0 0 1 ${LINE_ART_CAP_R} -${LINE_ART_CAP_R}z"/>` +
    `<rect fill="${LINE_ART_MARK}" x="${(LINE_ART_BOX - LINE_ART_BODY.w) / 2}" y="${
      LINE_ART_CAP_Y + LINE_ART_CAP.h
    }" width="${LINE_ART_BODY.w}" height="${LINE_ART_BODY.h}" rx="${tokens.radius.thumbArt}"/>` +
    `</svg>`
)}`;

/** One entry of `__ZAPNA_CART_CLONE_HYDRATE__(state).recommendations`. */
export interface CartCloneHydrationLine {
  id: string;
  rootId?: string;
  name: string;
  label: string;
  price?: number;
  mrp?: number;
  qty: number;
  /**
   * The row's artwork. Only a real Zapna line carries one: a line the document itself
   * contributed resolves its own captured art through `rootItem`, and that trade dress stays.
   */
  image?: string;
}

/**
 * A real cart line borrows the document's id namespace so its generic line renderer accepts it.
 * The server mints `lineId` as `productId:variantId`, which is also the pre-reconciliation
 * fallback here, so a line keeps one id across reconciliation instead of cloning a second row.
 */
export function cartLineCloneId(line: CartLine): string {
  return `${CART_CLONE_LINE_PREFIX}${
    line.lineId ?? `${line.productId}:${line.variantId}`
  }`;
}

export const isCartCloneProductLine = (line: CartLine): boolean =>
  line.productId.startsWith(CART_CLONE_PRODUCT_PREFIX);

/**
 * Every cart line as a document line. Real lines carry the catalogue variant's own
 * `price`/`mrp` (a catalogue fact, never a computed amount — SYS-20); lines the document
 * itself contributed keep their captured catalogue entry.
 */
export function cartCloneHydrationLines(
  lines: readonly CartLine[],
  variants: ReadonlyMap<string, Variant>,
  cloneCatalog: ReadonlyMap<string, { rootId: string; price: number; mrp: number }>
): CartCloneHydrationLine[] {
  return [
    ...lines.flatMap((line) => {
      const variant = variants.get(line.variantId);
      if (isCartCloneProductLine(line) || !variant) return [];
      const id = cartLineCloneId(line);
      return [
        {
          id,
          rootId: id,
          name: line.name,
          label: line.label || variant.label,
          price: variant.price,
          mrp: variant.mrp,
          qty: line.qty,
          image: CART_CLONE_LINE_ARTWORK,
        },
      ];
    }),
    ...lines.flatMap((line) =>
      isCartCloneProductLine(line)
        ? [
            {
              ...cloneCatalog.get(line.productId),
              id: line.productId,
              name: line.name,
              label: line.label,
              qty: line.qty,
            },
          ]
        : []
    ),
  ];
}

export function isAllowedCartCloneNavigation(url: string): boolean {
  return url === 'about:blank' || url.startsWith('about:blank#');
}

/**
 * Every `<img>` in these captures is an inline `data:` URI carrying no `alt`, so the exposed
 * accessibility name is the tail of the base64 blob and TalkBack spells it out character by
 * character (F-075). The cure is `alt=""`, which a stylesheet cannot express — but the routes
 * already own the HTML string, so this is a source transform rather than a DOM pass. That also
 * reaches the images inside `<template>` elements, which a one-shot DOM pass would miss and a
 * mutation observer would have to watch for.
 *
 * The same pass promotes the section titles the capture renders as plain `<div>`s so heading
 * navigation has somewhere to land. `role`/`aria-level` move no pixels, and the items header
 * (`25 Mins, Total N items`) already carries them. Savings Corner is the one widget whose
 * `role="group"` has no `aria-label` and whose title is not `aria-hidden` — Steal Deals, the
 * tip widget and Swiggy One all name their own group, so they need nothing. Its text is
 * upper-case in the capture; the casing is pinned in `generated-contract.test.ts` because a
 * re-capture that changes it would drop the heading silently.
 */
export function cartCloneAccessibleDocument(captured: string): string {
  return captured
    .replace(/<img (?![^>]*\balt=)/g, '<img alt="" ')
    .replace(
      /<div([^>]*)>Your Cart<\/div>/g,
      '<div$1 role="heading" aria-level="1">Your Cart</div>'
    )
    .replace(
      /<div([^>]*)>SAVINGS CORNER<\/div>/g,
      '<div$1 role="heading" aria-level="2">SAVINGS CORNER</div>'
    )
    .replace(
      /<div([^>]*)>Bill Details<\/div>/g,
      '<div$1 role="heading" aria-level="2">Bill Details</div>'
    );
}

/**
 * What the two recommendation widgets cannot be given a system for, removed at the source.
 *
 * `CART_CLONE_RECOMMENDATION_PASS` restates every tile the catalogue can stand behind. Three
 * things in the capture are outside what a DOM pass can hold:
 *
 * 1. **The other three carousel tabs.** `Did you forget?` is one of four; the document's shim
 *    swaps the rail on a tab tap by cloning `zapna-recommendations-<tab>-template`, and template
 *    content is inert — `querySelectorAll` from the document never reaches inside one, so the
 *    pass cannot hydrate those rails and a tap would paint 8 captured tiles with `4 MINS` on
 *    them straight back over hydrated ones. The templates go and the unselected tabs go with
 *    them; `cloneTemplate` already returns null for a missing id and its caller bails. The
 *    selected tab stays, which is the widget's own title. The dormant native rail
 *    (`components/cart/DidYouForget.tsx`) shows one live tab too.
 * 2. **`claim-stealdeal-item-comm`** — `Shop for ₹329 more to claim your deal` over a progress
 *    bar frozen at 17%, identical on all six cards. It is a threshold computed against a basket,
 *    which is precisely the arithmetic no client may do (SYS-20), and the server states no such
 *    threshold. There is nothing to hydrate it with, so it is not shown.
 * 3. **The same sentence again as each card's `aria-label`**, which is what a screen reader would
 *    have read after the visible copy was gone.
 *
 * Structural only — it deletes, and it hands no data to anything. That is what lets it run in the
 * route's `surface`-keyed memo beside `cartCloneAccessibleDocument`: a document that changed with
 * the cart would reload a 2.6 MB source and remount the WebView on every quantity tap.
 */
export function cartCloneRecommendationDocument(captured: string): string {
  return (
    captured
      .replace(
        /<template id="zapna-recommendations-[a-z-]+">[\s\S]*?<\/template>/g,
        ''
      )
      // Only ever three, and only in the one tab strip the templates leave behind. The selected
      // tab carries a trailing underline element the unselected ones do not, so matching
      // `aria-selected="false"` cannot reach it.
      .replace(
        /<div><div class="kCRB9[^"]*" role="tab" aria-labelledby="[^"]*" aria-selected="false" tabindex="0"><div id="[^"]*" aria-hidden="true" class="[^"]*">[^<]*<\/div><\/div><\/div>/g,
        ''
      )
      .replace(
        /<div class="[^"]*" data-testid="claim-stealdeal-item-comm"[\s\S]{0,900}?data-testid="claim-stealdeal-item-comm-text"[^>]*>[^<]*<\/div><\/div><\/div>/g,
        ''
      )
      .replace(/ aria-label="Shop for ₹[0-9,]+ more to claim your deal"/g, '')
  );
}

/**
 * The footer's two amount nodes draw their own `₹` from a stylesheet `:before`, so the text they
 * carry is the server's finished string with that one glyph removed — no arithmetic, no
 * rounding, no reformatting. Anything that is not a plain rupee amount (a re-captured currency
 * shape, a `FREE`) is withheld rather than guessed at, and withheld renders as no amount at all
 * (SYS-20). What survives is also exactly the shape the spoken `… N rupees` label needs.
 */
export function cartCloneFooterAmount(
  displayAmount: string | undefined
): string | undefined {
  const digits = displayAmount?.replace(/^₹/, '');
  return digits !== undefined && /^[0-9][0-9,.]*$/.test(digits)
    ? digits
    : undefined;
}

/**
 * One tile of `Did you forget?` or `Steal Deals`, already finished by the catalogue.
 *
 * Two shapes of the same money, because the document needs both and neither is derived from the
 * other: the tile *shows* `displayPrice` (the catalogue's own finished string, minus the `₹` the
 * capture draws from a `:before`), and the document's bridge *parses* `price`/`mrp` with
 * `Number()` off the descriptor attributes before it posts an add back. Both are copied from the
 * same variant; nothing here adds, discounts or rounds (SYS-20).
 */
export interface CartCloneRecommendationTile {
  /** `instamart-clone:` + the catalogue product id — the namespace the document's own bridge
   *  requires, so the add it posts back still parses. */
  id: string;
  name: string;
  /** The variant's pack size, e.g. `400 g`. */
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayMrp?: string;
  /** `24% OFF`, the catalogue's string verbatim. Never present without a struck price. */
  displayDiscount?: string;
  image: string;
}

/** Both rails of one hydrate, in the order they are shown. */
export interface CartCloneRecommendations {
  forget: CartCloneRecommendationTile[];
  deals: CartCloneRecommendationTile[];
}

/**
 * Catalogue products as tiles, in the order given.
 *
 * The caller chooses *which* products with the app's own rules; this only decides which of them
 * can be stated honestly. A product is dropped — not patched, not defaulted — when it is sold
 * out, when its variant is out of stock, or when the catalogue has no finished price string for
 * it. A tile the screen cannot back with a real add is worse than a shorter rail.
 */
export function cartCloneRecommendationTiles(
  products: readonly Product[],
  excludeProductIds: ReadonlySet<string>,
  limit: number
): CartCloneRecommendationTile[] {
  const tiles: CartCloneRecommendationTile[] = [];
  for (const product of products) {
    if (tiles.length >= limit) break;
    const variant = product.variants[0];
    const displayPrice = cartCloneFooterAmount(variant?.displayPrice);
    if (
      variant === undefined ||
      displayPrice === undefined ||
      product.soldOut === true ||
      !variant.inStock ||
      excludeProductIds.has(product.id)
    ) {
      continue;
    }
    const displayMrp = cartCloneFooterAmount(variant.displayOriginalPrice);
    tiles.push({
      id: `${CART_CLONE_PRODUCT_PREFIX}${product.id}`,
      name: product.name,
      label: variant.label,
      price: variant.price,
      mrp: variant.mrp,
      displayPrice,
      ...(displayMrp === undefined ? {} : { displayMrp }),
      // A struck price is what makes a discount readable; one without the other is a claim the
      // tile cannot show its working for.
      ...(displayMrp !== undefined && variant.displayDiscount !== undefined
        ? { displayDiscount: variant.displayDiscount }
        : {}),
      image: CART_CLONE_LINE_ARTWORK,
    });
  }
  return tiles;
}

/** One row of the `View Detailed Bill` sheet, already finished by the server. */
export interface CartCloneBillLine {
  label: string;
  value: string;
  originalValue?: string;
  description?: string;
}

/** The sheet's whole content. Its absence is the fail-closed state, not an empty bill. */
export interface CartCloneBill {
  /** Server order is presentation order — the pass renders these top to bottom, never sorts. */
  lines: CartCloneBillLine[];
  toPay: string;
  toPayOriginal?: string;
  /** The server's own delivery line reads `FREE`. Nothing else may claim free delivery. */
  freeDelivery: boolean;
}

/**
 * The bill sheet's content, from the same snapshot and the same guard as the footer's money.
 *
 * `To Pay` here and `To Pay` in the footer are the same server string put through the same shape
 * check, so the sheet cannot disagree with the button the user is about to press — and when the
 * check rejects either, both go dark together rather than one of them falling back to the
 * capture's own arithmetic (SYS-20, F-077/F-067).
 *
 * The lines are copied, not interpreted: label, value, struck original and description are the
 * server's finished strings. `freeDelivery` is the one derived flag, and it reads the server's
 * stable `lineId` rather than matching on a label, because the captured sheet's `Delivery Partner
 * Fee` and the server's `Delivery Fee` are not known to be the same row.
 */
export function cartCloneBill(
  bill: CartBill,
  verifiedDisplayTotal: string | undefined
): CartCloneBill | undefined {
  if (
    verifiedDisplayTotal === undefined ||
    cartCloneFooterAmount(verifiedDisplayTotal) === undefined
  ) {
    return undefined;
  }
  const original = bill.displayOriginalTotal;
  return {
    lines: bill.lines.map((line) => ({
      label: line.label,
      value: line.displayValue,
      ...(line.displayOriginalValue === undefined
        ? {}
        : { originalValue: line.displayOriginalValue }),
      ...(line.displayDescription === undefined
        ? {}
        : { description: line.displayDescription }),
    })),
    toPay: verifiedDisplayTotal,
    ...(original !== undefined && cartCloneFooterAmount(original) !== undefined
      ? { toPayOriginal: original }
      : {}),
    freeDelivery: bill.lines.some(
      (line) => line.lineId === 'deliveryFee' && line.displayValue === 'FREE'
    ),
  };
}

/** The single `__ZAPNA_CART_CLONE_HYDRATE__` payload, and the a11y pass's own input. */
export interface CartCloneHydration {
  primaryQuantity: number;
  gstin?: string;
  bagOptOut: boolean;
  addressReady: boolean;
  /** `Home · Flat 4B, Marian Residency` — already joined, never re-derived in the document. */
  addressSummary: string;
  /**
   * The server's verified `To Pay`, through `cartCloneFooterAmount`. Absent means the server has
   * not answered for this basket, and the footer then shows no amount rather than the
   * document's own (F-077/F-067).
   */
  footerTotal?: string;
  /** Its struck original. Only ever present when `footerTotal` is. */
  footerOriginalTotal?: string;
  /**
   * The `View Detailed Bill` sheet. Absent for the same reason `footerTotal` is absent, and the
   * sheet then shows no rows at all rather than the capture's own fee schedule.
   */
  bill?: CartCloneBill;
  /** `Schedule delivery` or the selected two-hour slot label, already formatted by the app. */
  deliveryPromise: string;
  recommendations: CartCloneHydrationLine[];
  /**
   * The two recommendation widgets, from the catalogue the rest of the app shops from. Absent
   * means the catalogue has not answered yet and the capture's own tiles stand for that moment —
   * the same fail-closed rule as `sla`, and the reason a cold open never blinks two empty rails.
   */
  recommendationTiles?: CartCloneRecommendations;
}

/**
 * The footer's money, replaced with the server's own before anything else reads it.
 *
 * The capture ships a footer that bills itself inside the WebView — its own fee schedule, its
 * own free-delivery threshold — so `To Pay` and the payment header disagreed by ₹64.60 on the
 * same two-item basket (F-077/F-067). Nothing here adds, rounds or thresholds: the route hands
 * over finished server strings and this writes them (SYS-20).
 *
 * Ordering. This runs before the accessibility pass, which reads the footer's painted text. The
 * footer's own `aria-label` is written here rather than there, because the label has to follow
 * the amount through footer replacements the pass never sees; the pass keeps the line summaries.
 *
 * Holding the line. The document repaints this footer on its own — after an in-WebView quantity
 * tap, after a tip, and wholesale when the address-choice footer is swapped in and back out
 * (`footer.innerHTML = …`, restoring the captured markup verbatim). Re-hydration is a server
 * round-trip away, so the computed number would flash back in between. A `MutationObserver`
 * scoped to `#cart_footer` — the one stable, non-minified anchor that survives every one of
 * those swaps, including the templated copy that lands inside it — puts the server amount back
 * in the same microtask checkpoint, before paint. Its scope is a few dozen footer nodes, not the
 * megabyte document.
 *
 * No amount is better than a computed one. With no verified server total the amounts are
 * emptied, hidden by the route's stylesheet, and the number is taken out of the spoken label:
 * the footer reads `To Pay:` and nothing else, the way payment omits its total rather than
 * inventing one.
 */
const CART_CLONE_TOTAL_PASS = `
  window.__ZAPNA_CART_FOOTER_AMOUNTS__ = s;
  var footerLabel = function (node, amount) {
    var carrier = node.closest('[aria-label]');
    if (!carrier) return;
    // The pristine sentence, kept so an amount that arrives after a failed sync can go back
    // into it. A replaced footer brings its own captured copy and is re-read from scratch.
    var template = carrier.getAttribute('data-zapna-amount-label');
    if (template === null) {
      template = carrier.getAttribute('aria-label') || '';
      carrier.setAttribute('data-zapna-amount-label', template);
    }
    var next = amount
      ? template.replace(/[0-9][0-9,.]*(?=\\s*rupees?\\b)/i, amount)
      : template.replace(/\\s*[0-9][0-9,.]*\\s*rupees?\\b/i, '');
    if (next !== carrier.getAttribute('aria-label')) {
      carrier.setAttribute('aria-label', next);
    }
  };
  var writeFooterAmount = function (testId, amount, spoken) {
    document
      .querySelectorAll('[data-testid="' + testId + '"]')
      .forEach(function (node) {
        if (node.textContent !== (amount || '')) {
          node.textContent = amount || '';
        }
        if (amount) node.removeAttribute('data-zapna-amount-unset');
        else node.setAttribute('data-zapna-amount-unset', 'true');
        if (spoken) footerLabel(node, amount);
      });
  };
  var applyServerAmounts = function () {
    var amounts = window.__ZAPNA_CART_FOOTER_AMOUNTS__;
    writeFooterAmount('cart-footer-mini-bill-total', amounts.footerTotal, true);
    writeFooterAmount(
      'cart-footer-mini-bill-total-strike',
      amounts.footerOriginalTotal,
      false
    );
  };
  applyServerAmounts();
  var cartFooter = document.querySelector('#cart_footer');
  if (cartFooter && !window.__ZAPNA_CART_FOOTER_WATCH__) {
    window.__ZAPNA_CART_FOOTER_WATCH__ = new MutationObserver(
      applyServerAmounts
    );
    window.__ZAPNA_CART_FOOTER_WATCH__.observe(cartFooter, {
      childList: true,
      characterData: true,
      subtree: true,
    });
  }
`;

/**
 * The `View Detailed Bill` sheet, rendered from the server's ordered lines.
 *
 * Batch 17 replaced the footer's money; the sheet behind it was still the capture's own bill —
 * its fee schedule, its thresholds, its arithmetic — so the two disagreed on the same basket. The
 * capture ships eight rows (Item Total, Handling Fee, Small Cart Fee, Delivery Partner Tip,
 * Delivery Partner Fee, Rain Fee, GST and Charges, To Pay); the server composes four plus a
 * total. Nothing here is de-branded: the rows keep the capture's classes, colour and type, and
 * every string written into them is the server's own.
 *
 * Positional, not by name. The server's array order *is* the presentation order
 * (`server/cart-upstream.ts:117-118`), so line `n` is written into row `n` and the row is given
 * the server's own label. Matching the captured labels instead would mean deciding that
 * `Delivery Fee` and `Delivery Partner Fee` are the same row, which is a guess, and re-sorting
 * the server's lines to match the capture, which the contract forbids.
 *
 * Rows the server has no line for are hidden — not zeroed, not invented, and not deleted, so a
 * longer bill can light them again. Two of the sheet's three rules bracket groups that are now
 * hidden; only the one above `To Pay` still separates anything.
 *
 * Fail closed. With no verified server bill — or with more lines than the captured sheet has rows
 * to carry — every row goes dark, exactly as the footer prints no amount. A partial bill, or the
 * capture's own, would be a wrong number rather than a missing one (SYS-20).
 *
 * Holding the line. `refreshCartSummary` restores these rows from `baseBillRowState.html` and
 * rewrites them on every quantity tap, tip and address-choice toggle. A `MutationObserver` on
 * `#bill_details` — the sheet's one stable, non-minified anchor — puts the server's rows back in
 * the same microtask, before paint, the way `CART_CLONE_TOTAL_PASS` holds the footer.
 *
 * Every write below is guarded by comparing what the row currently *renders*, which is both what
 * makes the observer settle in one extra pass and what makes it correct. Guarding on a marker
 * attribute instead does not work here: `refreshCartSummary` rewrites `To Pay` and `Item Total` by
 * setting `innerHTML` on the value node itself, so the node — and the marker — survive while its
 * contents become the document's own arithmetic, and the pass then skips the row it most needs to
 * fix. That is how the sheet once showed `₹143` under a footer reading `₹78.40`.
 */
const CART_CLONE_BILL_PASS = `
  window.__ZAPNA_CART_BILL__ = s.bill;
  var billSegment = function (text, className, hidden) {
    var node = document.createElement('div');
    node.className = 'sc-gEvEer ' + className;
    node.setAttribute('tabindex', '-1');
    node.setAttribute('data-testid', 'billline-segment-text');
    if (hidden) node.setAttribute('aria-hidden', 'true');
    node.textContent = text;
    return node;
  };
  var billShow = function (node, shown) {
    var display = shown ? '' : 'none';
    if (node && node.style.display !== display) node.style.display = display;
  };
  var writeBillRow = function (row, line, total) {
    var label = row.querySelector('._2w8Td [data-testid="billline-segment-text"]');
    if (label && label.textContent !== line.label) label.textContent = line.label;
    // The captured trailing glyph belongs to the captured label, not to the one now in the row.
    var icon = row.querySelector('[data-testid="billline-segment-image"]');
    if (icon) icon.remove();
    var value = row.querySelector('._2B_Hy');
    // Read what the row is showing, never a marker of our own. refreshCartSummary rewrites the
    // total and Item Total by setting innerHTML on this very node, which swaps its children and
    // leaves the element — and any attribute stamped on it — untouched. A marker guard reads as
    // "already ours" and skips, so the document's arithmetic survives the observer. Comparing the
    // rendered text is what makes this idempotent and still correct after someone else writes.
    if (value && value.textContent !== (line.originalValue || '') + line.value) {
      while (value.firstChild) value.removeChild(value.firstChild);
      if (line.originalValue) {
        value.appendChild(
          billSegment(line.originalValue, 'ymEfJ Pgpvd _3WrNp', true)
        );
      }
      // The capture's own emphasis: green for a waived fee, bold for a total or a discounted
      // amount, plain otherwise. Text and colour are the row's, the number is the server's.
      value.appendChild(
        billSegment(
          line.value,
          line.value === 'FREE'
            ? 'hhVPwl Pgpvd'
            : total || line.originalValue
              ? 'cPUNds Pgpvd'
              : 'duHClz Pgpvd',
          false
        )
      );
    }
    var description = row.querySelector('._2j-f3');
    if (line.description) {
      if (!description) {
        description = document.createElement('div');
        description.className = 'sc-gEvEer hxicKo _2j-f3';
        row.appendChild(description);
      }
      if (description.textContent !== line.description) {
        description.textContent = line.description;
      }
    }
    billShow(description, Boolean(line.description));
  };
  var applyServerBill = function () {
    var details = document.querySelector('#bill_details');
    if (!details) return;
    var rows = [].slice.call(details.querySelectorAll('[role="listitem"]'));
    if (rows.length < 2) return;
    var totalRow = rows.pop();
    var bill = window.__ZAPNA_CART_BILL__;
    if (bill && bill.lines.length > rows.length) bill = undefined;
    rows.forEach(function (row, index) {
      var line = bill && bill.lines[index];
      billShow(row, Boolean(line));
      if (line) writeBillRow(row, line, false);
    });
    billShow(totalRow, Boolean(bill));
    if (bill) {
      writeBillRow(
        totalRow,
        {
          label: 'To Pay',
          value: bill.toPay,
          originalValue: bill.toPayOriginal,
        },
        true
      );
    }
    var rules = [].slice.call(details.querySelectorAll('._1r10z'));
    rules.forEach(function (rule, index) {
      billShow(rule, Boolean(bill) && index === rules.length - 1);
    });
    // The wallet card's own "FREE Delivery on this order" is a second, unsourced claim about the
    // same charge. It stands only while the server's delivery line agrees (F-077).
    billShow(
      document.querySelector('[data-testid="cart-filler-widget-tag"]'),
      Boolean(bill && bill.freeDelivery)
    );
  };
  applyServerBill();
  var billDetails = document.querySelector('#bill_details');
  if (billDetails && !window.__ZAPNA_CART_BILL_WATCH__) {
    window.__ZAPNA_CART_BILL_WATCH__ = new MutationObserver(applyServerBill);
    window.__ZAPNA_CART_BILL_WATCH__.observe(billDetails, {
      childList: true,
      characterData: true,
      subtree: true,
    });
  }
`;

/**
 * The user's own rows, repointed at the Zapna placeholder tile.
 *
 * The document's line renderer sets a row's `<img>` only when its item carries an image
 * (`if (image && item.image) image.src = item.image`), and a Zapna line's item never does — the
 * capture resolves artwork from a recommendation catalogue that has no entry for it, so every
 * real row kept the template's photograph of a bowl of eggs. This writes the tile the rest of
 * the app draws for a product (`CART_CLONE_LINE_ARTWORK`).
 *
 * Only rows the hydration names, matched the way the document matches them — the
 * `data-zapna-recommendation-line`/`-id` pair through `CSS.escape`. The capture's own
 * recommendation rail is untouched: it is the trade dress the owner keeps, and its items never
 * carry an `image` from this side.
 *
 * One write per hydrate, no observer, unlike the money passes. Those exist because
 * `refreshCartSummary` restores the footer and every bill row from captured HTML on each
 * quantity tap. Nothing does that to a row's image: `[data-testid="item-list-available-items-container"]`
 * is only ever `appendChild`-ed into, no `innerHTML` write in the document reaches a row, and
 * `updateRecommendationLine` — the one thing that rewrites a row on a quantity change — leaves
 * `src` alone for exactly the reason this pass exists. A row is only ever re-cloned from the
 * template by the hydrate itself, which runs in this same injected write, immediately before.
 * The guard keeps the write idempotent across the several progress-driven injections a cold
 * open makes.
 *
 * `alt` is not touched: `cartCloneAccessibleDocument` blanked it at the source (F-075) and the
 * tile is not an accessibility stop in the native app either (F-063).
 */
const CART_CLONE_IMAGE_PASS = `
  s.recommendations.forEach(function (line) {
    if (!line.image) return;
    var row = document.querySelector(
      '[data-zapna-recommendation-line="true"][data-zapna-recommendation-id="' +
        CSS.escape(line.id) +
        '"]'
    );
    var art =
      row &&
      row.querySelector('[data-testid="cart-item-thumbnail-container"] img');
    if (art && art.getAttribute('src') !== line.image) {
      art.setAttribute('src', line.image);
    }
  });
`;

/**
 * `Did you forget?` and `Steal Deals`, given the stock the rest of the app sells.
 *
 * Both widgets shipped as pure capture: someone else's product photography, names, weights,
 * prices, discount percentages, and express-delivery badges. Fourteen tiles had no data behind
 * them, and an ADD that added a product invented from the tile's own descriptor.
 *
 * The seam is already in the capture: each tile's ADD control carries the whole item as
 * `data-zapna-recommendation-*`, and that descriptor is *both* what the document's bridge posts
 * back and what the tile displays. Rewriting it and the nodes beside it is enough to make the
 * widget real, so no markup is built here and no captured layout moves.
 *
 * Card by card, never by a minified class:
 * - The visible name and pack size are found by the text they are currently showing, which the
 *   descriptor states. That is one rule for two differently-built widgets, it reaches the
 *   visually-hidden summary span the steal card carries as well, and it is idempotent — the
 *   second hydrate finds the descriptor already saying what the card says.
 * - The amounts are written into the capture's own testids and are the catalogue's finished
 *   strings; the offer badge takes `displayDiscount` verbatim or is hidden. Nothing is computed,
 *   nothing is formatted, and a rail with no discount does not grow one (SYS-20).
 * - Artwork is `CART_CLONE_LINE_ARTWORK`, the same drawn tile every real row already uses, in
 *   place of the captured photograph — and the same `<img>` the document's own bridge reads back.
 * - The spoken sentences carry the amount too. They are patched rather than rebuilt, and only
 *   where they name rupees, so `add item` and `Delivery in …` are left to their owners.
 *
 * Slots the catalogue has nothing for are hidden by attribute, and so are the rail's own empty
 * lazy-load placeholders; a rail with no tiles at all hides its whole `cart-widget`. Hidden, not
 * removed — the next hydrate can light them again when the cart changes.
 *
 * Fail closed: with no `recommendationTiles` nothing here runs at all.
 */
const CART_CLONE_RECOMMENDATION_PASS = `
  if (s.recommendationTiles) {
    var recShow = function (node, shown) {
      if (!node) return;
      if (shown) node.removeAttribute('data-zapna-recommendation-empty');
      else node.setAttribute('data-zapna-recommendation-empty', 'true');
    };
    var recSwap = function (card, from, to) {
      if (!from || from === to) return;
      var walker = document.createTreeWalker(card, NodeFilter.SHOW_TEXT, null);
      var text;
      while ((text = walker.nextNode())) {
        if (text.nodeValue.indexOf(from) !== -1) {
          text.nodeValue = text.nodeValue.split(from).join(to);
        }
      }
      // The tile's spoken sentence names the item too, and it is an attribute rather than a text
      // node, so the walk above never reaches it.
      [].slice.call(card.querySelectorAll('[aria-label]')).forEach(function (node) {
        var label = node.getAttribute('aria-label');
        if (label && label.indexOf(from) !== -1) {
          node.setAttribute('aria-label', label.split(from).join(to));
        }
      });
    };
    var recMoney = function (node, amount) {
      recShow(node, Boolean(amount));
      if (!node || !amount) return;
      if (node.textContent !== amount) node.textContent = amount;
      if (node.hasAttribute('aria-label')) node.setAttribute('aria-label', amount);
    };
    var recSpoken = function (text, item) {
      var next = text.replace(/[0-9][0-9,.]*(?=\\s*rupees?\\b)/i, item.displayPrice);
      return item.displayDiscount
        ? next.replace(/[0-9]+% off/i, item.displayDiscount.toLowerCase())
        : next.replace(/,? ?offer [0-9]+% off/i, '');
    };
    var recFill = function (root, cardSelector, items) {
      if (!root) return;
      recShow(
        root.closest('[data-testid="cart-widget"]') || root,
        items.length > 0
      );
      var next = 0;
      [].slice.call(root.querySelectorAll(cardSelector)).forEach(function (card) {
        var control = card.querySelector(
          '[data-zapna-recommendation-control="true"]'
        );
        var item = control ? items[next++] : undefined;
        recShow(card, Boolean(item));
        if (!item) return;
        recSwap(card, control.getAttribute('data-zapna-recommendation-name'), item.name);
        recSwap(card, control.getAttribute('data-zapna-recommendation-label'), item.label);
        recMoney(
          card.querySelector(
            '[data-testid="item-offer-price"],[data-testid="cart-item-price"]'
          ),
          item.displayPrice
        );
        recMoney(
          card.querySelector(
            '[data-testid="item-mrp-price"],[data-testid="cart-item-strike-price"]'
          ),
          item.displayMrp
        );
        // The badge keeps the decorative rule element the capture puts beside its text.
        var offer = card.querySelector('[data-testid="offer-text"]');
        recShow(offer, Boolean(item.displayDiscount));
        if (offer && offer.firstChild && item.displayDiscount) {
          offer.firstChild.nodeValue = item.displayDiscount + ' ';
        }
        var art = card.querySelector('img');
        if (art && art.getAttribute('src') !== item.image) {
          art.setAttribute('src', item.image);
        }
        [].slice
          .call(card.querySelectorAll('[aria-label]'))
          .concat([card])
          .forEach(function (node) {
            var label = node.getAttribute('aria-label');
            if (label && /rupees?\\b/i.test(label)) {
              node.setAttribute('aria-label', recSpoken(label, item));
            }
          });
        var summary = card.querySelector('[role="listitem"] > span');
        if (summary && /rupees?\\b/i.test(summary.textContent || '')) {
          summary.textContent = recSpoken(summary.textContent, item);
        }
        control.setAttribute('data-zapna-recommendation-id', item.id);
        control.setAttribute('data-zapna-recommendation-name', item.name);
        control.setAttribute('data-zapna-recommendation-label', item.label);
        control.setAttribute('data-zapna-recommendation-price', String(item.price));
        control.setAttribute('data-zapna-recommendation-mrp', String(item.mrp));
      });
    };
    recFill(
      document.getElementById('item-carousel_collection-ux4'),
      '[role="list"] > [role="listitem"]',
      s.recommendationTiles.forget
    );
    recFill(
      document.querySelector('[data-testid="claim-stealdeal-container"]'),
      '[data-testid="claim-stealdeal-item-container"]',
      s.recommendationTiles.deals
    );
  }
`;

/**
 * Keeps the captured cart heading aligned with the selected scheduled-delivery slot. The visible
 * node and spoken heading are separate, so both are updated while the document-owned item count
 * remains intact.
 */
const CART_CLONE_DELIVERY_PROMISE_PASS = `
  if (s.deliveryPromise) {
    document.querySelectorAll('[data-testid="sla"]').forEach(function (node) {
      if (node.textContent !== s.deliveryPromise) {
        node.textContent = s.deliveryPromise;
      }
      var heading = node.closest('[role="heading"]');
      var spoken = heading && heading.getAttribute('aria-label');
      if (!spoken) return;
      var next = spoken.replace(/^[^,]*/, s.deliveryPromise);
      if (next !== spoken) heading.setAttribute('aria-label', next);
    });
  }
`;

/**
 * Runs immediately after the document's own hydrate, inside the same write, because it can only
 * mirror values the hydrate has already painted.
 *
 * Every amount here is *copied* from the DOM, never computed (SYS-20): the label takes the digits
 * the screen is showing, whatever they are.
 *
 * 1. The line prices carry the same baked-label problem the footer had (F-076): the amount sits
 *    inside an `aria-hidden` subtree whose nearest labelled ancestor still spells out the
 *    captured number. Walking up to that ancestor reaches it without naming a minified class.
 *    The only other labelled ancestor a hydrated amount has in this document is the steal-deal
 *    card's `Shop for ₹329 more to claim your deal`, which carries no `rupees` and is left
 *    alone. The footer's own label is not handled here — `CART_CLONE_TOTAL_PASS` owns it,
 *    because it has to survive footer replacements that happen long after this pass has run.
 * 2. The line summary is a visually-hidden span, not a label. The document rewrites it for the
 *    lines it renders itself but not for the captured demo row, so rebuild it from the row's own
 *    visible text — quantity counted, price copied — and only where the text is in the format the
 *    document itself writes, which leaves the variant picker's differently-phrased rows alone.
 * 3. `renderAddressReadiness` prints `Delivering to your selected address`, which names neither of
 *    the saved addresses (F-079), and leaves the wrapper's `aria-label` on the pre-address copy.
 */
const CART_CLONE_A11Y_PASS = `
  var mirrorAmount = function (carrier, amount) {
    var label = carrier && carrier.getAttribute('aria-label');
    if (!label) return;
    var next = label.replace(/[0-9][0-9,.]*(?=\\s*rupees?\\b)/i, amount);
    if (next !== label) carrier.setAttribute('aria-label', next);
  };
  document
    .querySelectorAll('[data-testid="cart-item-price"]')
    .forEach(function (node) {
      var amount = (node.textContent || '').trim();
      if (!/^[0-9][0-9,.]*$/.test(amount)) return;
      mirrorAmount(node.closest('[aria-label]'), amount);
    });
  document
    .querySelectorAll('[data-testid="add_buttons_center"]')
    .forEach(function (center) {
      var row = center.closest('[role="listitem"]');
      var summary = row && row.querySelector('.novMV');
      if (
        !summary ||
        !/, quantity [0-9]+, price [0-9.]+ rupees$/.test(summary.textContent || '')
      ) {
        return;
      }
      var name = row.querySelector('[data-testid="cart-item-name"]');
      var unit = row.querySelector('[data-testid="cart-item-quantity"]');
      var price = row.querySelector('[data-testid="cart-item-price"]');
      var count = (center.textContent || '').trim();
      if (!name || !unit || !price || !/^[0-9]+$/.test(count)) return;
      summary.textContent =
        name.textContent.trim() +
        ', ' +
        unit.textContent.trim() +
        ', quantity ' +
        count +
        ', price ' +
        price.textContent.trim() +
        ' rupees';
    });
  var title = document.querySelector(
    '[data-testid="cart-footer-generic-type-wrapper-title"]'
  );
  if (title && s.addressSummary && /^Delivering to/.test(title.textContent || '')) {
    var delivering = 'Delivering to ' + s.addressSummary;
    title.textContent = delivering;
    // A real address is longer than the captured sentence and the element has no overflow
    // behaviour of its own; the attribute opts this one write into the stylesheet's ellipsis
    // rule so the footer keeps its captured height. Truncation is the element's, not ours —
    // the full string stays in the label the screen reader reads.
    title.setAttribute('data-zapna-address-summary', 'true');
    var holder = title.closest('[aria-label]');
    if (holder) holder.setAttribute('aria-label', delivering);
  }
`;

/**
 * One write per hydrate, in the only order that works: the document's own hydrate paints its
 * computed values and clones any new rows, the total and bill passes replace its money with the
 * server's, the image and recommendation passes replace the artwork and the tiles it baked in,
 * the delivery-promise pass then updates the cart heading, and the accessibility pass mirrors
 * what is finally painted. Safe
 * at any point in the document's life: the hydrate call is optional-chained and every selector
 * below tolerates a missing node.
 */
export function cartCloneHydrateScript(state: CartCloneHydration): string {
  const serialized = JSON.stringify(state).replaceAll('<', '\\u003c');
  return `(function (s) {
  window.__ZAPNA_CART_CLONE_HYDRATE__?.(s);${CART_CLONE_TOTAL_PASS}${CART_CLONE_BILL_PASS}${CART_CLONE_IMAGE_PASS}${CART_CLONE_RECOMMENDATION_PASS}${CART_CLONE_DELIVERY_PROMISE_PASS}${CART_CLONE_A11Y_PASS}})(${serialized}); true;`;
}

/** What the payment capture states about the basket, composed by the route (F-077). */
export interface PaymentCloneHydration {
  /** `2 items. Total: ₹182` — already joined; the document never re-derives it. */
  headerSubtitle: string;
  checkoutState: 'idle' | 'submitting' | 'failed' | 'unavailable';
}

/**
 * The payment capture has no hydrate of its own: its basket and its delivery address are
 * literal strings baked into the document (F-077), repeated on every pre-rendered payment
 * sub-surface. So this is the whole hydrate — one pass over every copy, one injected write.
 *
 * It is deliberately *not* `cartCloneHydrateScript`. That document's hydrate ships in this
 * capture too (same bundled script), but it drives cart nodes that do not exist here and would
 * run tip, GSTIN and bill-summary work for nothing.
 *
 * No amount is computed: `headerSubtitle` carries a server-authored total string the Cart
 * footer is already showing, or no amount at all (SYS-20).
 */
export function paymentCloneHydrateScript(state: PaymentCloneHydration): string {
  const serialized = JSON.stringify(state).replaceAll('<', '\\u003c');
  return `(function (s) {
  document
    .querySelectorAll('[data-testid="header_subtitle"]')
    .forEach(function (node) {
      node.textContent = s.headerSubtitle;
    });
  var disabled = s.checkoutState === 'submitting' || s.checkoutState === 'unavailable';
  document
    .querySelectorAll('[data-zapna-cod-submit="true"]')
    .forEach(function (node) {
      node.setAttribute('aria-disabled', disabled ? 'true' : 'false');
      node.setAttribute('aria-busy', s.checkoutState === 'submitting' ? 'true' : 'false');
      node.style.pointerEvents = disabled ? 'none' : 'auto';
      node.style.opacity = disabled ? '0.55' : '1';
    });
  var status =
    s.checkoutState === 'submitting'
      ? 'Placing order…'
      : s.checkoutState === 'failed'
        ? 'Couldn\\'t place order. Try again.'
        : s.checkoutState === 'unavailable'
          ? 'Checkout is unavailable. Return to cart.'
          : '';
  document
    .querySelectorAll('[data-zapna-checkout-status="true"]')
    .forEach(function (node) {
      node.textContent = status;
      node.hidden = status.length === 0;
    });
})(${serialized}); true;`;
}
