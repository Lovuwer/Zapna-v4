import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import {
  BackHandler,
  Pressable,
  StyleSheet,
  Text,
  useWindowDimensions,
  View,
} from 'react-native';
import Animated, { FadeOut, useReducedMotion } from 'react-native-reanimated';
import {
  useFocusEffect,
  useLocalSearchParams,
  useRouter,
  type Href,
} from 'expo-router';
import { useQuery } from '@tanstack/react-query';
import {
  WebView,
  type WebViewMessageEvent,
} from 'react-native-webview';

import { CartBackIcon } from '../../components/cart/CartIcons';
import { CartSkeleton } from '../../components/cart/CartSkeleton';
import { DeliverySlotSheet } from '../../components/cart/DeliverySlotSheet';

import {
  getAllProducts,
  getPriceDropProducts,
  getProductsByIds,
  selectCategoryProducts,
} from '../../api/catalog';
import type { Product, Variant } from '../../api/types';
import { useServiceabilityVerdict } from '../../hooks/useServiceabilityVerdict';
import { deliveryPromiseLabel } from '../../lib/deliverySlots';
import type { SheetHandle } from '../../lib/sheet';
import {
  useSelectedAddress,
  useSelectedAddressDisplay,
} from '../../store/addresses';
import { useCart } from '../../store/cart';
import { tokens } from '../../theme/tokens';
import { verifiedCartDisplayTotal } from '../cart/cartPresentation';
import { useCartQueryState } from '../cart/cartQuery';
import {
  cartCloneAccessibleDocument,
  cartCloneBill,
  cartCloneFooterAmount,
  cartCloneHydrateScript,
  cartCloneHydrationLines,
  cartCloneRecommendationDocument,
  cartCloneRecommendationTiles,
  cartCloneSurface,
  cartLineCloneId,
  isAllowedCartCloneNavigation,
  isCartCloneProductLine,
  parseCartCloneBridgeMessage,
  CART_CLONE_PRODUCT_PREFIX,
} from './bridge';
import { cartClonePresentationDocument } from './cart-document-presentation';
import { CheckoutSafeAreaSurface } from './CheckoutSafeAreaSurface';
import { CART_CLONE_HTML } from './cartDocument.generated';
import { CART_COUPON_CLONE_HTML } from './cartCouponDocument.generated';
import { CART_EMPTY_CLONE_HTML } from './cartEmptyDocument.generated';

const HOME_ROUTE = '/' as Href;
const ADDRESS_ROUTE = '/onboarding/location?from=cart' as Href;
const ADD_ADDRESS_ROUTE = '/onboarding/map?mode=new&from=cart' as Href;
const PAYMENT_ROUTE = '/payment' as Href;
/** What `Did you forget?` cross-sells, as the dormant native rail already decided. */
const RECOMMENDATION_CATEGORY = 'fresh-vegetables';
/** The wider of the two captured rails. A shorter rail hides its spare cards. */
const RECOMMENDATION_SLOTS = 8;
const RECOMMENDATION_CATALOG = new Map<
  string,
  {
    rootId: string;
    price: number;
    mrp: number;
  }
>();
/** The splice anchor. `generated-contract.test.ts` pins one occurrence in every document. */
const DOCUMENT_HEAD = '<head>';
/**
 * Spliced into the document head rather than injected, because both injection hooks land too
 * late to be a safety net: `injectedJavaScript` waits for `load`, and on Android
 * `injectedJavaScriptBeforeContentLoaded` can run while `document.head` and `documentElement`
 * are still null, so the append silently does nothing. The route already owns the HTML string,
 * so the stylesheet is part of the document from the first paint and never a timing question.
 *
 * Rule 1: the document ships its captured demo row visible, and the row is never the user's
 * cart (`primaryQuantity: 0`). `!important` is what makes that true. The rule is spliced at the
 * top of the head, but the capture's own sheet carries `._3BZ3_,… {display:flex}` a third of a
 * megabyte later and the demo row is a `._3BZ3_`; both selectors are specificity (0,1,0), so
 * without `!important` the later rule wins and the row paints. It then disappeared only once
 * `syncPrimaryLineVisuals` wrote an inline `display:none`, which is a hydrate away — long enough
 * on a cold open for the user to read a fake `Nandini GoodLife Toned Milk … ₹70` line under a
 * `25 Mins / 1 item` header and take it for their own cart. `!important` also outranks the
 * inline `display: ''` the hydrate would restore, which is the behaviour this comment always
 * claimed: the sheet keeps winning. The template every real line is cloned from is a `._3BZ3_`
 * too but carries no `data-zapna-primary-line`, so no real row is hidden with it.
 * Rule 2: "Add Address" — the only route a first-time buyer has out of the address prompt —
 * ships as an 18 dp text link (F-080). The generated document must not be hand-edited, so the
 * 44 dp floor is layered on as a transparent overlay: the DOM's `hitSlop`. It grows the target
 * without moving a pixel of the clone.
 * Rule 3: the footer title the delivery address is written into (F-079) has no overflow
 * behaviour of its own — a real address is three wrapped lines where the captured sentence was
 * one, which would grow the footer. The attribute is set only by the write that puts an address
 * there, so no other state of that element changes shape.
 * Rule 4: a footer amount the server has not answered for. Emptying the node is not enough —
 * both amounts render their `₹` from a captured `:before`, so a blank one still shows a lone
 * currency sign. The footer row is a fixed 34 dp flex line, so removing the amounts leaves
 * `To Pay:` in place and moves nothing.
 * Rule 5: the tip widget's "add this tip to future orders" row paints TWO boxes — the raw
 * `input[type=checkbox]` as an empty white square at x=32, and the styled `.custom-checkbox`
 * tick beside it at x=48. The capture carries no rule for either class (`.caLpUM` and
 * `.custom-checkbox` have no declarations anywhere in it), so whatever normally collapses the
 * native control onto the styled one was lost in the capture. Stacking the input over the span
 * at zero opacity paints one box and leaves the native control hittable and focusable, which
 * `display:none` or `visibility:hidden` would not. Scoped through the row's own testids, so
 * nothing else in the document is reached.
 *
 * Rule 6: a recommendation slot the catalogue has nothing to put in — a surplus card, one of the
 * rail's own empty lazy-load placeholders, or a whole widget whose rail came back empty
 * (`CART_CLONE_RECOMMENDATION_PASS`). Hiding by attribute rather than by an inline `display`
 * keeps the hide reversible from the next hydrate, and `!important` for the same reason Rule 1
 * needs it: the capture's sheet declares `display:flex`/`display:inline-block` on these cards'
 * own classes at equal specificity, and a later equal-specificity rule wins.
 *
 * Rule 7: the other half of the tip widget Rule 5 already repairs — the `Most tipped` chip. Its
 * blue ribbon is `position:absolute; bottom:0` inside a chip the capture gives `border-radius:8px`
 * and no `overflow`, so the ribbon's own 8 px corners are drawn against the chip's 7 px INNER
 * curve (the radius less its 1 px border) and blue spills past it at both bottom corners, over the
 * border, squaring off a rounded chip. `overflow:hidden` on the chip clips the ribbon to that
 * inner curve, which is also what puts the grey outline back around the bottom of the shape: the
 * border is painted on the chip's border box and the clip stops the ribbon reaching it. The second
 * declaration re-centres the numeral. The capture leaves `20` at `padding-top:6px` in a chip whose
 * usable band above the 17 px ribbon is 23 px, so an 18 px line box starting at 6 runs INTO the
 * ribbon, and against a sibling whose numeral is centred on the whole 40 px it reads 5 px high.
 * 2.5/19.5 keeps the inner box at the same 40 px — so no chip in the stretched row changes
 * height — and lands the measured glyph ink 6.0 px clear of the band top and 6.0 px clear of the
 * ribbon. Fractional because the band is odd-numbered; the capture ships 1.5 px borders of its
 * own, so sub-pixel is not new here. Both rules stop
 * matching by themselves the moment a tip is chosen, because `renderTipSelection` swaps the whole
 * widget for `zapna-selected-tip-template`, which ships no ribbon and no `._1KavZ`.
 * Rule 8: the MAXXSAVER tab's decorative coins. The capture sizes the lottie
 * `width:100%; top:50%` with no height, so its 516x144 viewBox keeps its aspect and the artwork
 * renders 52 px tall inside a 46 px pill that carries `overflow:hidden` and `border-radius:100px`
 * — the left coin is sliced flat along the pill's top edge and the right coin along its rounded
 * end, and both sit ON TOP of the padlock and the `MAXXSAVER CART` wordmark at `z-index:30`.
 * Coins whole AND clear of the type is geometrically impossible here: clearing the padlock needs
 * the artwork scaled to >= 1.13, clearing `CART` to >= 1.08, and fitting the pill's 44 px inner
 * height to <= 0.85. So the garnish yields — 78% narrows it until both coins are wholly inside the
 * pill's rounded bounds, and `z-index:-1` drops it behind the tab's own in-flow children so the
 * type stays crisp. Negative z-index cannot escape the tab (`.XKKqv` is a stacking context at
 * `z-index:21`), so the coins still paint over the pill's white fill. Done on the lottie alone
 * rather than by lifting its siblings: a `[tab] > :not([lottie])` rule outranks
 * `.novMV{position:absolute;clip:rect(0,0,0,0)}` and would turn the screen-reader-only
 * `Maxxsaver cart locked` span into visible 1 px text.
 *
 * Rules 2-4 win their cascade races without `!important`: the capture declares no `position`
 * for the Add Address button's classes, no `white-space`/`overflow` for `.dMSjBl`, and no
 * `display` for `._2XIQw`/`._3qRjT`. Only Rules 1 and 6 were losing one. Rules 7 and 8 outrank
 * theirs on specificity alone — (0,2,0) and (0,3,0) against the capture's single classes, and
 * (0,2,0) against `._2Iu64` — so splice order does not decide them either.
 */
const CLONE_DOCUMENT_STYLE = `<style>
  :root {
    --sat: 0px !important;
    --status-bar-height: 0px !important;
  }
  [data-testid="cart-header-container"].statusBarPadTop {
    padding-top: 0 !important;
  }
  [data-zapna-primary-line="true"] { display: none !important; }
  [data-testid="multiple-store-add-button"] { position: relative; }
  [data-testid="multiple-store-add-button"]::after {
    content: ''; position: absolute; left: 0; right: 0; top: 50%;
    height: ${tokens.size.control}px; transform: translateY(-50%);
  }
  [data-zapna-address-summary="true"] {
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
  }
  [data-zapna-amount-unset="true"] { display: none; }
  [data-zapna-recommendation-empty="true"] { display: none !important; }
</style>`;
/**
 * The reveal signal for the skeleton below, spliced in for the same reason the stylesheet is:
 * both injection hooks land too late to be one.
 *
 * The document already posts `ready`, but it posts it from `window.onload` — the event the
 * WebView's own `onLoadProgress` comment calls "a minute on a cold WebView", because `load` waits
 * for every one of the capture's inlined `data:` images to decode. Gating a skeleton on that would
 * hold it over a cart that finished painting seconds earlier. `DOMContentLoaded` is the honest
 * signal — the HTML is parsed and laid out — and the double `requestAnimationFrame` after it means
 * the frame carrying that layout has been composited before the skeleton starts to leave.
 *
 * It reuses the existing `ready` type rather than adding one: the bridge already parses it, and
 * the handler behind it only calls `hydrateWebView`, which the route's own comment states is safe
 * at any point in the document's life and which `onLoadProgress` is already calling anyway. The
 * document's later `onload` copy then arrives as a no-op. `script-src 'unsafe-inline'` in the
 * capture's own CSP is what lets this run at all.
 */
const CLONE_DOCUMENT_READY_SCRIPT = `<script>
  document.addEventListener('DOMContentLoaded', function () {
    requestAnimationFrame(function () {
      requestAnimationFrame(function () {
        if (!window.ReactNativeWebView) return;
        window.ReactNativeWebView.postMessage(JSON.stringify({
          type: 'ready',
          scrollHeight: document.documentElement.scrollHeight,
        }));
      });
    });
  });
</script>`;
const CART_CLONE_SESSION_STATE = {
  bagOptOut: false,
};

function recommendationVariantId(productId: string): string {
  return `${productId}:default`;
}

/**
 * What stands in for the clone while its document parses — a wait the owner measured at 4-7 s of
 * bare grey, because the WebView is mounted behind a `cartResolved` gate and then paints nothing
 * until a 2.6 MB document has been read.
 *
 * Deliberately the cart's own chrome and not a centred spinner: a spinner held for five seconds
 * reads as a hang, while a header and a mode pill that land on the same pixels the document draws
 * make the reveal a cross-fade rather than a change of scene. The header is real, not a
 * silhouette — the title and the back affordance are known before anything loads, and a chevron
 * drawn but not wired would be a lie, so it is a live control on the route's own `goBack`. Below
 * it the body is the native Cart's `CartSkeleton`, which already owns the pulse, the reduced-motion
 * branch and the one `progressbar` announcement; this adds no second one.
 */
function CartCloneSkeleton({ onBack }: { onBack(): void }) {
  return (
    <View
      style={{ flex: 1, backgroundColor: tokens.color.grouped }}
      testID="instamart-cart-clone-skeleton"
    >
      <View
        style={{
          height: tokens.size.cartHeader,
          flexDirection: 'row',
          alignItems: 'center',
          paddingHorizontal: tokens.space.cartRowGap,
          gap: tokens.space.cartRowGap,
          backgroundColor: tokens.color.surface,
        }}
      >
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Go back"
          android_ripple={tokens.ripple.iconOnLight}
          onPress={onBack}
          style={{
            width: tokens.size.cartStepperTarget,
            height: tokens.size.cartStepperTarget,
            alignItems: 'center',
            justifyContent: 'center',
            borderRadius: tokens.radius.pill,
          }}
        >
          <CartBackIcon color={tokens.color.ink} size={tokens.size.iconLg} />
        </Pressable>
        <Text
          className="font-figBold"
          accessibilityRole="header"
          style={{
            color: tokens.color.ink,
            fontSize: tokens.type.body1.size,
            lineHeight: tokens.type.body1.lh,
          }}
        >
          Your Cart
        </Text>
      </View>
      <View
        accessibilityElementsHidden
        importantForAccessibility="no-hide-descendants"
        style={{
          height: tokens.size.cartCloneModePill,
          marginTop: tokens.space.cartTextGap,
          marginHorizontal: tokens.space.cartEdge,
          padding: tokens.space.cartTextGap,
          flexDirection: 'row',
          borderRadius: tokens.radius.pill,
          borderWidth: tokens.size.hairline,
          borderColor: tokens.color.hairline,
          backgroundColor: tokens.color.surface,
        }}
      >
        <View
          style={{
            flex: 1,
            borderRadius: tokens.radius.pill,
            backgroundColor: tokens.color.disabled,
          }}
        />
        <View style={{ flex: 1 }} />
      </View>
      <CartSkeleton />
    </View>
  );
}

/**
 * Offline visual reconstruction of the live Instamart Cart WebView.
 *
 * The bundled document owns pixels and its internal scroll behavior. This adapter owns only
 * safe-area placement, navigation, and the existing local Zapna cart intent store.
 */
export function CartCloneRoute() {
  const router = useRouter();
  const { addressReady: addressReadyParam } = useLocalSearchParams<{
    addressReady?: string;
  }>();
  const webViewRef = useRef<WebView>(null);
  const deliverySlotSheetRef = useRef<SheetHandle>(null);
  const lines = useCart((state) => state.lines);
  const slot = useCart((state) => state.slot);
  const add = useCart((state) => state.add);
  const increment = useCart((state) => state.increment);
  const decrement = useCart((state) => state.decrement);
  const clear = useCart((state) => state.clear);
  const gstin = useCart((state) => state.gstin);
  const setGstin = useCart((state) => state.setGstin);
  const [couponOpen, setCouponOpen] = useState(false);
  const surface = cartCloneSurface(lines, couponOpen);
  const { fontScale } = useWindowDimensions();
  const address = useSelectedAddress();
  const addressDisplay = useSelectedAddressDisplay();
  const coordinates = useMemo(
    () =>
      address &&
      Number.isFinite(address.lat) &&
      Number.isFinite(address.lng)
        ? { lat: address.lat, lng: address.lng }
        : undefined,
    [address]
  );
  const { billState, snapshot, syncFailed } = useCartQueryState(coordinates);
  /** Prefer the selected slot; otherwise show the shared scheduling prompt. */
  const serviceability = useServiceabilityVerdict(
    coordinates?.lat,
    coordinates?.lng
  );
  const deliveryPromise = deliveryPromiseLabel(
    slot,
    serviceability?.sla?.text
  );
  /**
   * The footer's money, taken from the one place payment takes it
   * (`PaymentCloneRoute.tsx:96-116`) so the two surfaces cannot be two answers to the same
   * basket (F-077/F-067). `verifiedCartDisplayTotal` fails closed when the ordered bill and the
   * footer disagree inside one snapshot, and the struck original rides on the total having
   * verified — the guard `deriveCartPresentation` uses at `cartPresentation.ts:281-285` — so the
   * pair can never come from two different answers. Before the snapshot is `ready` there is no
   * server total, and the footer then shows none: the document's own arithmetic is not a
   * fallback (SYS-20).
   */
  const verifiedTotal =
    billState.kind === 'ready'
      ? verifiedCartDisplayTotal(billState.cart)
      : undefined;
  const footerTotal = cartCloneFooterAmount(verifiedTotal);
  const footerOriginalTotal =
    footerTotal === undefined || billState.kind !== 'ready'
      ? undefined
      : cartCloneFooterAmount(billState.bill.displayOriginalTotal);
  /**
   * The `View Detailed Bill` sheet, from that same verified total. Memoised on the snapshot's own
   * bill — a stable reference out of the query cache — because an object rebuilt each render
   * would defeat `cartHydration` below and re-inject the hydrate script into a megabyte document
   * on every render.
   */
  const serverBill = billState.kind === 'ready' ? billState.bill : undefined;
  const bill = useMemo(
    () => (serverBill ? cartCloneBill(serverBill, verifiedTotal) : undefined),
    [serverBill, verifiedTotal]
  );
  /**
   * The durable cart lives on the server; the store is empty for the first moment of every cold
   * launch. Choosing a surface before the snapshot has answered once would mount the empty
   * clone, then throw a megabyte-scale document away and load another one. Paint the surface
   * colour until the answer is in — or until the query says it will not come.
   */
  const cartResolved =
    coordinates === undefined || snapshot !== undefined || syncFailed;
  const [bagOptOut, setBagOptOut] = useState(
    CART_CLONE_SESSION_STATE.bagOptOut
  );
  /**
   * The address book is the only thing that knows whether this user has an address, and it is
   * persisted and seeded, so a returning user is never "in a new location" (F-078). The
   * `?addressReady=1` the add-address flow appends stays honoured, but only as a redundant hint —
   * the module-scope flag it used to set was lost on every restart.
   */
  const addressReady = addressReadyParam === '1' || address !== undefined;
  const [webBackAvailable, setWebBackAvailable] = useState(false);
  /**
   * Whether the document behind the skeleton has parsed and composited a frame. False again on
   * every `onLoadStart`, which is what puts the skeleton back when `key={surface}` swaps one
   * megabyte-scale document for another.
   */
  const [webReady, setWebReady] = useState(false);
  const reduceMotion = useReducedMotion();
  // Memoised on `surface`: these documents are megabytes and the splice copies one.
  const html = useMemo(() => {
    const captured =
      surface === 'coupon'
        ? CART_COUPON_CLONE_HTML
        : surface === 'empty'
          ? CART_EMPTY_CLONE_HTML
          : CART_CLONE_HTML;
    return cartClonePresentationDocument(
      cartCloneRecommendationDocument(cartCloneAccessibleDocument(captured))
    ).replace(
      DOCUMENT_HEAD,
      DOCUMENT_HEAD + CLONE_DOCUMENT_STYLE + CLONE_DOCUMENT_READY_SCRIPT
    );
  }, [surface]);
  const source = useMemo(() => ({ html }), [html]);
  // Catalogue prices for the real lines. The document's line renderer refuses an entry without
  // `price`/`mrp`; these are the variant's own numbers, passed through untouched (SYS-20).
  const catalogIds = useMemo(
    () =>
      [
        ...new Set(
          lines
            .filter((line) => !isCartCloneProductLine(line))
            .map((line) => line.productId)
        ),
      ]
        .sort()
        .join(','),
    [lines]
  );
  const { data: catalogProducts } = useQuery({
    queryKey: ['cart-clone', 'line-catalog', catalogIds],
    enabled: catalogIds.length > 0,
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: () => getProductsByIds(catalogIds.split(',')),
  });
  const variantsById = useMemo(
    () =>
      new Map(
        (catalogProducts ?? []).flatMap((product) =>
          product.variants.map((variant) => [variant.id, variant] as const)
        )
      ),
    [catalogProducts]
  );
  /**
   * The stock behind the two recommendation widgets — the same catalogue Home's rails and the
   * search grid read, fetched once and never refetched (the fixture transport is stable for the
   * session). One read serves both rails: the selections below are pure.
   */
  const { data: allProducts } = useQuery({
    queryKey: ['cart-clone', 'recommendation-catalog'],
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: getAllProducts,
  });
  const { data: priceDropProducts } = useQuery({
    queryKey: ['cart-clone', 'price-drop-recommendations'],
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: () => getPriceDropProducts(RECOMMENDATION_SLOTS),
  });
  const cartProductIds = useMemo(
    () => new Set(lines.map((line) => line.productId)),
    [lines]
  );
  /**
   * Which products each widget shows, decided by rules the app already has rather than by new
   * ones invented for a WebView:
   *
   * - `Did you forget?` is the dormant native rail's own rule (`components/cart/DidYouForget.tsx`)
   *   — the first category's products, minus whatever is already in the cart.
   * - `Steal Deals` is returned already filtered and discount-ranked by the catalog server, so the
   *   customer device never becomes a second authority for money-derived membership or ordering.
   *
   * Undecided until the catalogue answers: `undefined`, not two empty rails, so the widgets are
   * not blanked for the moment before the first read lands.
   */
  const recommendationTiles = useMemo(
    () =>
      allProducts === undefined || priceDropProducts === undefined
        ? undefined
        : {
            forget: cartCloneRecommendationTiles(
              selectCategoryProducts(allProducts, RECOMMENDATION_CATEGORY),
              cartProductIds,
              RECOMMENDATION_SLOTS
            ),
            deals: cartCloneRecommendationTiles(
              priceDropProducts,
              cartProductIds,
              RECOMMENDATION_SLOTS
            ),
          },
    [allProducts, cartProductIds, priceDropProducts]
  );
  /** The catalogue product a hydrated tile stands for, by the id its ADD posts back. */
  const productsByTileId = useMemo(
    () =>
      new Map<string, Product>(
        [...(allProducts ?? []), ...(priceDropProducts ?? [])].map((product) => [
          `${CART_CLONE_PRODUCT_PREFIX}${product.id}`,
          product,
        ])
      ),
    [allProducts, priceDropProducts]
  );
  const linesByCloneId = useMemo(
    () =>
      new Map(
        lines
          .filter((line) => !isCartCloneProductLine(line))
          .map((line) => [cartLineCloneId(line), line] as const)
      ),
    [lines]
  );
  const cartHydration = useMemo(
    () => ({
      // The captured demo row is never the user's cart. Zero hides it
      // (`syncPrimaryLineVisuals`); every real line renders through the document's own
      // generic line renderer instead.
      primaryQuantity: 0,
      gstin,
      bagOptOut,
      addressReady,
      // Which of the saved addresses this order is going to (F-079). Joined here so the
      // document is handed a finished string and never re-derives one.
      addressSummary: [addressDisplay.label, addressDisplay.line]
        .filter(Boolean)
        .join(' · '),
      footerTotal,
      footerOriginalTotal,
      bill,
      deliveryPromise,
      recommendations: cartCloneHydrationLines(
        lines,
        variantsById,
        RECOMMENDATION_CATALOG
      ),
      ...(recommendationTiles === undefined ? {} : { recommendationTiles }),
    }),
    [
      addressDisplay.label,
      addressDisplay.line,
      addressReady,
      bagOptOut,
      bill,
      footerOriginalTotal,
      footerTotal,
      gstin,
      lines,
      recommendationTiles,
      deliveryPromise,
      variantsById,
    ]
  );

  /**
   * Safe to call at any point in the document's life: the injected call is optional-chained, so
   * it is a no-op until the inline script has parsed, and the document's own hydrate converges
   * on the supplied quantities however many times it runs.
   */
  const hydrateWebView = useCallback(() => {
    if (surface !== 'cart') return;
    webViewRef.current?.injectJavaScript(
      cartCloneHydrateScript(cartHydration)
    );
  }, [cartHydration, surface]);

  useEffect(() => {
    hydrateWebView();
  }, [hydrateWebView]);

  /**
   * The skeleton may not strand. If the reveal signal never lands — a document that fails to parse,
   * a WebView that never runs the splice — show whatever the WebView has after this long anyway.
   * Armed only once the WebView is actually mounted, and cancelled by the signal itself.
   */
  useEffect(() => {
    if (!cartResolved || webReady) return;
    const timer = setTimeout(
      () => setWebReady(true),
      tokens.motion.cartCloneRevealTimeout
    );
    return () => clearTimeout(timer);
  }, [cartResolved, webReady]);

  const goBack = useCallback(() => {
    if (router.canGoBack()) router.back();
    else router.replace(HOME_ROUTE);
  }, [router]);

  useFocusEffect(
    useCallback(() => {
      const subscription = BackHandler.addEventListener(
        'hardwareBackPress',
        () => {
          if (couponOpen) {
            setCouponOpen(false);
            return true;
          }
          if (webBackAvailable) {
            webViewRef.current?.injectJavaScript(
              'window.__ZAPNA_CART_CLONE_BACK__?.(); true;'
            );
            return true;
          }
          goBack();
          return true;
        }
      );
      return () => subscription.remove();
    }, [couponOpen, goBack, webBackAvailable])
  );

  const handleMessage = useCallback(
    (event: WebViewMessageEvent) => {
      const message = parseCartCloneBridgeMessage(event.nativeEvent.data);
      if (!message) return;

      // Backstop for the progress-driven hydrate: `ready` is the one signal guaranteed to land
      // after the document's script exists. It arrives twice — once from the spliced
      // `DOMContentLoaded` post, once from the capture's own `onload` — and both are idempotent.
      if (message.type === 'ready') {
        setWebReady(true);
        hydrateWebView();
        return;
      }

      if (message.type === 'ui-state') {
        setWebBackAvailable(message.canHandleBack);
        return;
      }

      if (message.type === 'gstin') {
        setGstin(message.value);
        return;
      }

      if (message.type === 'bag-preference') {
        CART_CLONE_SESSION_STATE.bagOptOut = message.optOut;
        setBagOptOut(message.optOut);
        return;
      }

      if (message.type === 'navigate') {
        switch (message.destination) {
          case 'back':
            if (couponOpen) {
              setCouponOpen(false);
              return;
            }
            goBack();
            return;
          case 'address':
          case 'select-address':
            router.push(ADDRESS_ROUTE);
            return;
          case 'add-address':
            router.push(ADD_ADDRESS_ROUTE);
            return;
          case 'payment':
            if (!slot) {
              deliverySlotSheetRef.current?.present();
              return;
            }
            router.push(PAYMENT_ROUTE);
            return;
          case 'shop':
            router.replace(HOME_ROUTE);
            return;
        }
      }

      // `quantity` drives the captured demo row, which `primaryQuantity: 0` keeps hidden. It
      // stands for no real line, so it may not mutate one.

      if (message.type === 'recommendation') {
        // A real cart line rendered through the document's line renderer reports as one of
        // these; route it back to the row it actually is.
        const storeLine = linesByCloneId.get(message.item.id);
        if (storeLine) {
          const mutate =
            message.action === 'decrement' ? decrement : increment;
          mutate(storeLine.productId, storeLine.variantId, storeLine.lineId);
          return;
        }
        // A tile the recommendation pass hydrated stands for a real catalogue product, and its
        // descriptor now carries that product's id. Add *that*, so what lands in the cart is an
        // ordinary Zapna line — the app's own artwork, prices and server reconciliation — rather
        // than a product synthesised from the tile's own descriptor below.
        const tileProduct = productsByTileId.get(message.item.id);
        const tileVariant = tileProduct?.variants[0];
        if (tileProduct && tileVariant) {
          if (message.action === 'add') add(tileProduct, tileVariant);
          else if (message.action === 'increment') {
            increment(tileProduct.id, tileVariant.id);
          } else decrement(tileProduct.id, tileVariant.id);
          return;
        }
        RECOMMENDATION_CATALOG.set(message.item.id, {
          rootId: message.item.rootId,
          price: message.item.price,
          mrp: message.item.mrp,
        });
        const variantId = recommendationVariantId(message.item.id);
        if (message.action === 'add') {
          const variant: Variant = {
            id: variantId,
            label: message.item.label,
            price: message.item.price,
            mrp: message.item.mrp,
            displayPrice: `₹${message.item.price}`,
            ...(message.item.mrp > message.item.price
              ? {
                  displayOriginalPrice: `₹${message.item.mrp}`,
                }
              : {}),
            unitLabel: message.item.label,
            inStock: true,
          };
          const product: Product = {
            id: message.item.id,
            name: message.item.name,
            images: [],
            categoryId: 'cart-recommendations',
            subcategoryId: 'cart-recommendations',
            etaMins: 25,
            isVeg: true,
            variants: [variant],
          };
          add(product, variant);
          return;
        }
        if (message.action === 'increment') {
          increment(message.item.id, variantId);
          return;
        }
        decrement(message.item.id, variantId);
        return;
      }

      if (message.type === 'cart-state') {
        switch (message.state) {
          case 'coupon':
            setCouponOpen(true);
            return;
          // `clear()` empties the desired list, which is what derives the empty surface.
          case 'empty':
            clear();
            RECOMMENDATION_CATALOG.clear();
            CART_CLONE_SESSION_STATE.bagOptOut = false;
            setBagOptOut(false);
            setWebBackAvailable(false);
            setCouponOpen(false);
            return;
          case 'cart':
          case 'coupon-applied':
            setCouponOpen(false);
            return;
        }
      }
    },
    [
      add,
      clear,
      couponOpen,
      decrement,
      goBack,
      hydrateWebView,
      increment,
      linesByCloneId,
      productsByTileId,
      router,
      setGstin,
      slot,
    ]
  );

  return (
    <CheckoutSafeAreaSurface
      contentBackgroundColor={tokens.color.surface}
      testID="instamart-cart-clone"
    >
      <View style={{ flex: 1, backgroundColor: tokens.color.surface }}>
        {cartResolved ? (
          <WebView
            ref={webViewRef}
            key={surface}
            source={source}
            style={{ flex: 1, backgroundColor: tokens.color.grouped }}
            originWhitelist={['about:blank']}
            onLoadStart={() => {
              setWebBackAvailable(false);
              setWebReady(false);
            }}
            // `load` waits for every subresource of a multi-megabyte document — a minute on a
            // cold WebView. Progress fires long before that, and the script that owns the
            // hydrate has parsed well before the last font does.
            onLoadProgress={hydrateWebView}
            onMessage={handleMessage}
            onShouldStartLoadWithRequest={({ url }) =>
              isAllowedCartCloneNavigation(url)
            }
            javaScriptEnabled
            domStorageEnabled={false}
            cacheEnabled={false}
            incognito
            sharedCookiesEnabled={false}
            thirdPartyCookiesEnabled={false}
            setSupportMultipleWindows={false}
            mixedContentMode="never"
            overScrollMode="never"
            bounces={false}
            nestedScrollEnabled
            allowsBackForwardNavigationGestures={false}
            // A WebView does not inherit Android's font scale (F-102): hardcoding 100 froze the
            // checkout path at 100% while every native screen grew. `useWindowDimensions`
            // re-renders on configuration change, which `PixelRatio.getFontScale()` does not.
            // Unclamped on purpose — a silent cap is the same WCAG 1.4.4 failure, quieter.
            textZoom={Math.round(fontScale * 100)}
            androidLayerType="hardware"
            accessibilityLabel="Shopping cart"
            testID="instamart-cart-webview"
          />
        ) : null}
        {cartResolved && webReady ? null : (
          // Over the WebView rather than instead of it, so the document parses behind the
          // skeleton and the reveal is a fade rather than a mount. Left hit-testable on purpose:
          // a half-parsed cart may not take taps.
          <Animated.View
            style={StyleSheet.absoluteFill}
            exiting={
              reduceMotion
                ? undefined
                : FadeOut.duration(tokens.motion.cartCloneReveal)
            }
          >
            <CartCloneSkeleton onBack={goBack} />
          </Animated.View>
        )}
      </View>
      <DeliverySlotSheet ref={deliverySlotSheetRef} />
    </CheckoutSafeAreaSurface>
  );
}
