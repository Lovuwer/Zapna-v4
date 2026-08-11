import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { BackHandler, useWindowDimensions } from 'react-native';
import {
  useFocusEffect,
  useRouter,
  type Href,
} from 'expo-router';
import {
  WebView,
  type WebViewMessageEvent,
} from 'react-native-webview';

import { cartSnapshotItemCount } from '../../lib/cartSnapshot';
import { useSelectedAddress } from '../../store/addresses';
import { cartItemCount, useCart } from '../../store/cart';
import { tokens } from '../../theme/tokens';
import { verifiedCartDisplayTotal } from '../cart/cartPresentation';
import { useCartQueryState } from '../cart/cartQuery';
import {
  cartCloneAccessibleDocument,
  isAllowedCartCloneNavigation,
  parseCartCloneBridgeMessage,
  paymentCloneHydrateScript,
} from './bridge';
import { cloneDocumentWithZapnaColors } from './cart-document-presentation';
import { CheckoutSafeAreaSurface } from './CheckoutSafeAreaSurface';
import { PAYMENT_CLONE_HTML } from './paymentDocument.generated';

const CART_ROUTE = '/cart' as Href;
/** The splice anchor. `generated-contract.test.ts` pins one occurrence in every document. */
const DOCUMENT_HEAD = '<head>';
/**
 * Spliced into the head for the same reason the Cart's sheet is (`CartCloneRoute.tsx:59`):
 * both injection hooks land too late to be a reliable safety net, and the route already owns
 * the HTML string.
 *
 * The captured delivery-address summary and unsupported provider rows are not part of Zapna's
 * payment surface. Stable test ids keep the removal valid when the options template is restored.
 */
const PAYMENT_DOCUMENT_STYLE = `<style>
  :root {
    --sat: 0px !important;
    --status-bar-height: 0px !important;
  }
  .statusBar { height: 0 !important; }
  .statusBarPadTop { padding-top: 0 !important; }
  div:has(> [class^="Header_container_"] > [data-testid="header_back"]) {
    box-sizing: border-box;
    height: 52px !important;
    min-height: 52px !important;
    padding-top: 0 !important;
  }
  div[data-testid$="_subtext"] { white-space: normal; }
  [data-testid="pg_mo_fc"],
  [data-testid="pg_mo_other"] {
    display: none !important;
  }
  [class*="DeliveryAddressView_wrapper_"]:has([data-testid="dav_outlet_name"]) {
    display: none !important;
  }
</style>`;
const PAYMENT_DOCUMENT_PRUNE_SCRIPT = `<script>
  document.addEventListener('DOMContentLoaded', function () {
    document
      .querySelectorAll('[data-testid="dav_outlet_name"]')
      .forEach(function (outlet) {
        var address = outlet.closest('[class*="DeliveryAddressView_wrapper_"]');
        if (!address) return;
        var container = address.parentElement;
        if (container && container.children.length === 1) container.remove();
        else address.remove();
      });
    document
      .querySelectorAll('[data-testid="pg_mo_fc"], [data-testid="pg_mo_other"]')
      .forEach(function (method) { method.remove(); });
  });
</script>`;
/**
 * The list container, and the point the UPI group is spliced in front of. It occurs twice — once
 * in the live `#root`, once in `zapna-payment-options-template`, which `showPaymentSurface`
 * re-clones over `#root` every time a sub-surface is dismissed. Patching only the live copy would
 * make UPI disappear the first time the user came back from Netbanking.
 */
const PAYMENT_OPTIONS_ANCHOR =
  '<div class="PaymentUIHandler-v4_container_ZafSrbGX PaymentUIHandler-v4_containerUx4_KFNI8yaR">';
/**
 * F-081. UPI is how India pays for groceries and it belongs at the top of this list, but the
 * capture contains no occurrence of the string at all — the account it was taken from had no UPI
 * instrument, so the surface was rebuilt without the section that is normally first.
 *
 * Built from the capture's own row construction — `PaymentGroup` header, `PaymentOption` border,
 * icon parent, text wrapper, chevron — so it reads as part of the list rather than bolted onto
 * it, and nothing about the surface is de-branded to make room for it.
 *
 * Inert, like every other method here: the document's click delegate maps a fixed set of labels
 * to sub-surfaces and `UPI` is not one of them, so the row goes nowhere. There is deliberately no
 * credential surface — no UPI-ID field, no PIN, no verify — and no third-party app marks: the
 * icon is drawn here from the capture's own accent, not lifted from anyone's brand.
 */
const PAYMENT_UPI_SECTION =
  '<div class="PaymentGroup-v4_paymentGroup_0k-vdimf" data-testid="pg_container">' +
  '<div class="PaymentGroup-v4_paymentGroupHeader_PWDWqIFq">' +
  '<div class="PaymentGroup-v4_paymentGroupHeaderTitleContainer_-ve1foNY">' +
  '<h2 class="PaymentGroup-v4_paymentGroupHeaderTitle_RFR6vb1U" data-testid="pg_upi_title">UPI</h2>' +
  '</div></div>' +
  '<div class="PaymentGroup-v4_paymentGroupContainer_CSUE8HfG">' +
  '<div class="PaymentOption-v4_containerBorder_z9xLmonW" data-testid="pg_upi">' +
  '<div class="PaymentOption-v4_container_P6OI6mk1">' +
  '<div class="styles-v4_iconContainer_l2BLdPDo styles-v4_icon_kITk8E8l PaymentOption-v4_containerIconParent_EnBLsdK0" data-testid="pg_upi_icon" aria-hidden="true">' +
  '<svg width="24" height="24" viewBox="0 0 24 24" fill="none">' +
  `<rect x="1.75" y="3.75" width="20.5" height="16.5" rx="3.25" stroke="${tokens.color.accentInk}" stroke-width="1.5"></rect>` +
  `<text x="12" y="16.5" text-anchor="middle" font-size="11" font-weight="700" fill="${tokens.color.accentInk}">₹</text>` +
  '</svg></div>' +
  '<div class="PaymentOption-v4_containerTextWrapper_qAzJlNAj" role="button" tabindex="0" aria-label="UPI. Pay using any UPI app">' +
  '<div class="PaymentOption-v4_containerText_PmIDtUBB" data-testid="pg_upi_header" aria-hidden="true">UPI</div>' +
  '<div class="PaymentOption-v4_containerSubtext_H8PhgKId" data-testid="pg_upi_subtext" aria-hidden="true">Pay using any UPI app</div>' +
  '</div>' +
  '<div class="PaymentOption-v4_containerArrowIconWrapper_sBkDyQv-" aria-hidden="true">' +
  '<svg width="8" height="12" viewBox="0 0 8 12" fill="none" class="PaymentOption-v4_containerArrowIcon_y49T-0BZ">' +
  '<path d="M1 1.00024L6 6.00024L1 11.0002" stroke="#BABBC0" stroke-width="1.5"></path>' +
  '</svg></div></div><div></div></div></div></div>';

/**
 * Offline reconstruction of Instamart's Cart-owned payment-options surface.
 *
 * Provider bodies and payment execution are intentionally not wired: the rendered source is
 * local, its network APIs are disabled, and only the back intent crosses the WebView bridge.
 */
export function PaymentCloneRoute() {
  const router = useRouter();
  const webViewRef = useRef<WebView>(null);
  const [webBackAvailable, setWebBackAvailable] = useState(false);
  const { fontScale } = useWindowDimensions();
  // 22 of this document's 26 images are unlabelled inline `data:` URIs, which a screen reader
  // announces as base64 (F-075). The transform is the cart's, unchanged.
  const source = useMemo(
    () => ({
      html: cartCloneAccessibleDocument(
        cloneDocumentWithZapnaColors(PAYMENT_CLONE_HTML)
      )
        .replace(
          DOCUMENT_HEAD,
          DOCUMENT_HEAD + PAYMENT_DOCUMENT_STYLE + PAYMENT_DOCUMENT_PRUNE_SCRIPT
        )
        .replaceAll(
          PAYMENT_OPTIONS_ANCHOR,
          PAYMENT_OPTIONS_ANCHOR + PAYMENT_UPI_SECTION
        ),
    }),
    []
  );

  const lines = useCart((state) => state.lines);
  const address = useSelectedAddress();
  const coordinates = useMemo(
    () =>
      address &&
      Number.isFinite(address.lat) &&
      Number.isFinite(address.lng)
        ? { lat: address.lat, lng: address.lng }
        : undefined,
    [address]
  );
  // The same projection the Cart and the cart pill read, so payment cannot be the fourth
  // different answer to "what am I buying" (F-077).
  const { billState } = useCartQueryState(coordinates);
  const itemCount =
    billState.kind === 'ready'
      ? cartSnapshotItemCount(billState.cart)
      : cartItemCount(lines);
  /**
   * The amount is the server's own finished string — the one the Cart footer prints, taken
   * through the same `verifiedCartDisplayTotal` guard so a snapshot that disagrees with itself
   * yields nothing. Until the snapshot is `ready` there is no server total to mirror, and the
   * subtitle then states the count alone: an honest partial rather than an amount this device
   * added up (SYS-20).
   */
  const displayTotal =
    billState.kind === 'ready'
      ? verifiedCartDisplayTotal(billState.cart)
      : undefined;
  /** The payment clone only receives cart-owned summary copy. */
  const hydration = useMemo(
    () => ({
      headerSubtitle: `${itemCount} ${itemCount === 1 ? 'item' : 'items'}${
        displayTotal ? `. Total: ${displayTotal}` : ''
      }`,
    }),
    [displayTotal, itemCount]
  );

  /**
   * Safe at any point in the document's life: every selector tolerates a missing node, and the
   * writes converge on the same values however many times they run.
   */
  const hydrateWebView = useCallback(() => {
    webViewRef.current?.injectJavaScript(paymentCloneHydrateScript(hydration));
  }, [hydration]);

  useEffect(() => {
    hydrateWebView();
  }, [hydrateWebView]);

  const goBack = useCallback(() => {
    if (router.canGoBack()) router.back();
    else router.replace(CART_ROUTE);
  }, [router]);

  useFocusEffect(
    useCallback(() => {
      const subscription = BackHandler.addEventListener(
        'hardwareBackPress',
        () => {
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
    }, [goBack, webBackAvailable])
  );

  const handleMessage = useCallback(
    (event: WebViewMessageEvent) => {
      const message = parseCartCloneBridgeMessage(event.nativeEvent.data);
      if (message?.type === 'ui-state') {
        setWebBackAvailable(message.canHandleBack);
        return;
      }
      if (
        message?.type !== 'navigate' ||
        message.destination !== 'back'
      ) {
        return;
      }
      goBack();
    },
    [goBack]
  );

  return (
    <CheckoutSafeAreaSurface
      contentBackgroundColor={tokens.color.grouped}
      testID="instamart-payment-clone"
    >
      <WebView
        ref={webViewRef}
        source={source}
        style={{ flex: 1, backgroundColor: tokens.color.grouped }}
        originWhitelist={['about:blank']}
        onLoadStart={() => setWebBackAvailable(false)}
        // `load` waits for every subresource of a 3 MB document, and this capture posts no
        // `ready`. Progress fires long before that and the nodes being written are static
        // markup, so the first progress event that carries them is enough.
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
        // Same as the cart (F-102): a WebView ignores Android's font scale unless it is told.
        textZoom={Math.round(fontScale * 100)}
        androidLayerType="hardware"
        accessibilityLabel="Payment options"
        testID="instamart-payment-webview"
      />
    </CheckoutSafeAreaSurface>
  );
}
