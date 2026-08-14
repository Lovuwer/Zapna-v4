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

import {
  checkoutAttemptFingerprint,
  createCustomerCheckoutAttempt,
  shouldRotateCustomerCheckoutAttempt,
  submitCustomerCODOrder,
  type CustomerCheckoutAttempt,
  type CustomerCODCheckoutScope,
} from '../../api/checkout';
import { useServiceabilityVerdict } from '../../hooks/useServiceabilityVerdict';
import { canEnterPayment } from '../../lib/checkoutGate';
import { cartSnapshotItemCount } from '../../lib/cartSnapshot';
import { hapticSuccess } from '../../lib/haptics';
import { useSelectedAddress } from '../../store/addresses';
import { cartItemCount, useCart } from '../../store/cart';
import { useOrders } from '../../store/orders';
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
  [data-testid="pg_container"]:not([data-zapna-active-payment="true"]),
  [data-testid="pg_mo_fc"],
  [data-testid="pg_mo_other"] {
    display: none !important;
  }
  [data-zapna-cod-submit="true"] { cursor: pointer; }
  [data-zapna-checkout-status="true"] {
    color: ${tokens.color.alert};
    font-size: 13px;
    padding: 10px 16px 14px;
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
  });
</script>`;
/**
 * The list container, and the point the COD group is spliced in front of. It occurs twice — once
 * in the live `#root`, once in `zapna-payment-options-template`, which `showPaymentSurface`
 * re-clones over `#root` every time a sub-surface is dismissed. Patching only the live copy would
 * make COD disappear the first time a captured sub-surface is dismissed.
 */
const PAYMENT_OPTIONS_ANCHOR =
  '<div class="PaymentUIHandler-v4_container_ZafSrbGX PaymentUIHandler-v4_containerUx4_KFNI8yaR">';
/**
 * Phase 1 exposes exactly one payment method: COD. Unsupported captured providers remain in the
 * immutable document for later restoration but are hidden by the route stylesheet. This row
 * carries no client authority beyond the literal method; native code derives every checkout fact
 * from the current server-bound address, slot, bill and session.
 */
const PAYMENT_COD_SECTION = `
  <div class="PaymentGroup-v4_paymentGroup_0k-vdimf" data-testid="pg_container" data-zapna-active-payment="true">
    <div class="PaymentGroup-v4_paymentGroupHeader_PWDWqIFq">
      <div class="PaymentGroup-v4_paymentGroupHeaderTitleContainer_-ve1foNY">
        <h2 class="PaymentGroup-v4_paymentGroupHeaderTitle_RFR6vb1U" data-testid="pg_cod_title">Pay on delivery</h2>
      </div>
    </div>
    <div class="PaymentGroup-v4_paymentGroupContainer_CSUE8HfG">
      <div class="PaymentOption-v4_containerBorder_z9xLmonW" data-testid="pg_cod">
        <div
          class="PaymentOption-v4_container_P6OI6mk1"
          data-zapna-cod-submit="true"
          role="button"
          tabindex="0"
          aria-label="Cash on delivery. Pay when your order arrives. Place order"
          aria-disabled="true"
          onclick="if(this.getAttribute('aria-disabled')==='true')return false;event.preventDefault();event.stopPropagation();window.ReactNativeWebView&&window.ReactNativeWebView.postMessage(JSON.stringify({type:'checkout',paymentMethod:'cod'}));return false;"
          onkeydown="if((event.key==='Enter'||event.key===' ')&&this.getAttribute('aria-disabled')!=='true'){event.preventDefault();this.click();}"
        >
          <div class="styles-v4_iconContainer_l2BLdPDo styles-v4_icon_kITk8E8l PaymentOption-v4_containerIconParent_EnBLsdK0" data-testid="pg_cod_icon" aria-hidden="true">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
              <rect x="1.75" y="3.75" width="20.5" height="16.5" rx="3.25" stroke="${tokens.color.accentInk}" stroke-width="1.5"></rect>
              <text x="12" y="16.5" text-anchor="middle" font-size="11" font-weight="700" fill="${tokens.color.accentInk}">₹</text>
            </svg>
          </div>
          <div class="PaymentOption-v4_containerTextWrapper_qAzJlNAj">
            <div class="PaymentOption-v4_containerText_PmIDtUBB" data-testid="pg_cod_header" aria-hidden="true">Cash on delivery</div>
            <div class="PaymentOption-v4_containerSubtext_H8PhgKId" data-testid="pg_cod_subtext" aria-hidden="true">Pay when your order arrives · Place order</div>
          </div>
          <div class="PaymentOption-v4_containerArrowIconWrapper_sBkDyQv-" aria-hidden="true">
            <svg width="8" height="12" viewBox="0 0 8 12" fill="none" class="PaymentOption-v4_containerArrowIcon_y49T-0BZ">
              <path d="M1 1.00024L6 6.00024L1 11.0002" stroke="#BABBC0" stroke-width="1.5"></path>
            </svg>
          </div>
        </div>
        <div data-zapna-checkout-status="true" role="status" aria-live="polite" hidden></div>
      </div>
    </div>
  </div>`;

/**
 * Offline reconstruction of Instamart's Cart-owned payment-options surface.
 *
 * The rendered source is local and its network APIs are disabled. Its bounded bridge can request
 * only the literal COD action; native code owns checkout authority and transport.
 */
export function PaymentCloneRoute() {
  const router = useRouter();
  const webViewRef = useRef<WebView>(null);
  const [webBackAvailable, setWebBackAvailable] = useState(false);
  const [submissionState, setSubmissionState] = useState<
    'idle' | 'submitting' | 'failed'
  >('idle');
  const attemptRef = useRef<CustomerCheckoutAttempt | undefined>(undefined);
  const requestControllerRef = useRef<AbortController | undefined>(undefined);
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
          PAYMENT_OPTIONS_ANCHOR + PAYMENT_COD_SECTION
        ),
    }),
    []
  );

  const lines = useCart((state) => state.lines);
  const slot = useCart((state) => state.slot);
  const clearCart = useCart((state) => state.clear);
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
  const serviceability = useServiceabilityVerdict(address?.lat, address?.lng);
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
  const bill = billState.kind === 'ready' ? billState.bill : undefined;
  const billLocation = billState.kind === 'ready' ? coordinates : undefined;
  const orderLocation = address
    ? { lat: address.lat, lng: address.lng }
    : undefined;
  const checkoutAvailable =
    canEnterPayment({
      itemCount,
      bill: displayTotal === undefined ? undefined : bill,
      snapshotLocation: billLocation,
      orderLocation,
      serviceabilityStatus: serviceability?.serviceabilityStatus,
    }) &&
    Boolean(
      address?.serverAddressId &&
      address.addressVersion &&
      address.storeId &&
      address.outletId &&
      slot?.id &&
      slot.version
    );
  /** The payment clone only receives cart-owned summary copy. */
  const hydration = useMemo(
    () => ({
      headerSubtitle: `${itemCount} ${itemCount === 1 ? 'item' : 'items'}${
        displayTotal ? `. Total: ${displayTotal}` : ''
      }`,
      checkoutState: checkoutAvailable ? submissionState : 'unavailable' as const,
    }),
    [checkoutAvailable, displayTotal, itemCount, submissionState]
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

  useEffect(
    () => () => {
      requestControllerRef.current?.abort();
    },
    []
  );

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

  const submitOrder = useCallback(async () => {
    if (submissionState === 'submitting') return;
    if (
      !checkoutAvailable ||
      !address?.serverAddressId ||
      !address.addressVersion ||
      !address.storeId ||
      !address.outletId ||
      !slot?.id ||
      !slot.version
    ) {
      setSubmissionState('failed');
      return;
    }

    const scope: CustomerCODCheckoutScope = {
      addressId: address.serverAddressId,
      addressVersion: address.addressVersion,
      storeId: address.storeId,
      outletId: address.outletId,
      windowSlotId: slot.id,
      windowSlotVersion: slot.version,
      paymentMethod: 'cod',
    };
    const fingerprint = checkoutAttemptFingerprint(scope);
    if (attemptRef.current?.fingerprint !== fingerprint) {
      attemptRef.current = createCustomerCheckoutAttempt(scope);
    }
    const attempt = attemptRef.current;
    const controller = new AbortController();
    requestControllerRef.current?.abort();
    requestControllerRef.current = controller;
    setSubmissionState('submitting');

    try {
      const order = await submitCustomerCODOrder(scope, {
        previewIdempotencyKey: attempt.previewIdempotencyKey,
        admissionIdempotencyKey: attempt.admissionIdempotencyKey,
        signal: controller.signal,
      });
      attemptRef.current = undefined;
      clearCart();
      await useOrders.getState().refresh();
      hapticSuccess();
      router.replace(`/order/${order.orderId}?celebrate=1`);
    } catch (error) {
      if (error instanceof Error && error.name === 'AbortError') return;
      if (shouldRotateCustomerCheckoutAttempt(error)) {
        attemptRef.current = undefined;
      }
      setSubmissionState('failed');
    } finally {
      if (requestControllerRef.current === controller) {
        requestControllerRef.current = undefined;
      }
    }
  }, [
    address,
    checkoutAvailable,
    clearCart,
    router,
    slot,
    submissionState,
  ]);

  const handleMessage = useCallback(
    (event: WebViewMessageEvent) => {
      const message = parseCartCloneBridgeMessage(event.nativeEvent.data);
      if (message?.type === 'ui-state') {
        setWebBackAvailable(message.canHandleBack);
        return;
      }
      if (message?.type === 'checkout' && message.paymentMethod === 'cod') {
        void submitOrder();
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
    [goBack, submitOrder]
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
