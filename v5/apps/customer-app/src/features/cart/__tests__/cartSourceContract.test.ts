import { describe, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

const nativeCartSources = [
  '../../../components/cart/CartScreen.tsx',
  '../../../components/cart/CartItemRow.tsx',
  '../../../components/cart/CartBillSheet.tsx',
  '../../../components/cart/BillDetails.tsx',
  '../CartRoute.tsx',
].map((relative) => readFileSync(join(import.meta.dir, relative), 'utf8'));

describe('Cart source contract', () => {
  test('the retained native Cart stays isolated from captured campaign modules', () => {
    const source = nativeCartSources.join('\n');
    for (const refused of [
      'WebView',
      'Ionicons',
      'DidYouForget',
      'DeliverySlotSheet',
      'GstinSheet',
      'Apply Coupon',
      'tokens.color.savings',
    ]) {
      expect(source).not.toContain(refused);
    }
  });

  test('active Cart components contain no inline color literals', () => {
    for (const source of nativeCartSources) {
      expect(source).not.toMatch(/#[0-9a-f]{3,8}\b/i);
    }
  });

  test('the expo-router route stays a thin adapter', () => {
    const route = readFileSync(
      join(import.meta.dir, '../../../../app/cart.tsx'),
      'utf8'
    );
    expect(route.trim().split(/\r?\n/)).toHaveLength(3);
    expect(route).toContain('CartCloneRoute');
    expect(route).toContain('export default CartCloneRoute');
  });

  test('destructive server actions keep confirmation and direct address entry keeps an exit', () => {
    const cartRoute = readFileSync(
      join(import.meta.dir, '../CartRoute.tsx'),
      'utf8'
    );
    const addressRoute = readFileSync(
      join(import.meta.dir, '../CartAddressRoute.tsx'),
      'utf8'
    );

    expect(cartRoute).toContain("case 'clear_cart':");
    expect(cartRoute).toContain('confirmClear();');
    expect(cartRoute).toContain('const confirmRemove = useCallback(');
    expect(cartRoute).toContain('onDecrement={decrementLine}');
    expect(cartRoute).toContain('onRemove={remove}');
    expect(cartRoute).not.toContain("case 'clear_cart':\n          clear();");
    expect(addressRoute).toContain('router.canGoBack()');
    expect(addressRoute).toContain('router.replace(CART_ROUTE)');
  });

  test('React Query owns authoritative cart reads and replacements', () => {
    const query = readFileSync(join(import.meta.dir, '../cartQuery.ts'), 'utf8');
    const store = readFileSync(
      join(import.meta.dir, '../../../store/cart.ts'),
      'utf8'
    );

    expect(query).toContain('useQuery({');
    expect(query).toContain('useMutation({');
    expect(query).toContain('getCartSnapshot');
    expect(query).toContain('replaceCartDesiredList');
    expect(query).toContain('cancelQueries({ queryKey, exact: true })');
    expect(query).toContain('ObsoleteCartReconciliationError');
    expect(store).not.toContain('getCartSnapshot');
    expect(store).not.toContain('replaceCartDesiredList');
    expect(store).not.toContain('serverCart:');
  });

  test('the routed donor payment surface submits the atomic COD checkout', () => {
    const route = readFileSync(
      join(import.meta.dir, '../../../../app/payment.tsx'),
      'utf8'
    );
    const payment = readFileSync(
      join(import.meta.dir, '../../cart-clone/PaymentCloneRoute.tsx'),
      'utf8'
    );
    expect(route.trim().split(/\r?\n/)).toHaveLength(1);
    expect(route).toContain('PaymentCloneRoute as default');
    for (const required of [
      'submitCustomerCODOrder',
      'createCustomerCheckoutAttempt',
      'shouldRotateCustomerCheckoutAttempt',
      'useOrders',
      'clearCart',
      '/order/',
      'PAYMENT_COD_SECTION',
      'data-zapna-cod-submit',
    ]) {
      expect(payment).toContain(required);
    }
    for (const deferredOrDisconnected of [
      'PAYMENT_UPI_SECTION',
      'pg_upi',
      'Provider bodies and payment execution are intentionally not wired',
    ]) {
      expect(payment).not.toContain(deferredOrDisconnected);
    }
    expect(payment).toContain('<WebView');
    expect(payment).toContain("originWhitelist={['about:blank']}");
    expect(payment).toContain('isAllowedCartCloneNavigation');
    expect(payment).toContain('parseCartCloneBridgeMessage');
    expect(payment).toContain('domStorageEnabled={false}');
    expect(payment).toContain('cacheEnabled={false}');
    expect(payment).toContain('sharedCookiesEnabled={false}');
    expect(payment).toContain('thirdPartyCookiesEnabled={false}');
    expect(payment).toContain('router.canGoBack()');
    expect(payment).toContain('router.replace(CART_ROUTE)');
  });

  test('bill sheet bounds dynamic content without deprecated layout props', () => {
    const sheet = readFileSync(
      join(import.meta.dir, '../../../components/cart/CartBillSheet.tsx'),
      'utf8'
    );
    const bill = readFileSync(
      join(import.meta.dir, '../../../components/cart/BillDetails.tsx'),
      'utf8'
    );
    expect(sheet).not.toContain('containerHeight=');
    expect(sheet).not.toContain('containerHeight:');
    expect(sheet).toContain('maxDynamicContentSize={height');
    expect(sheet).toContain('useWindowDimensions()');
    expect(bill).toContain('memo(function BillDetails');
  });

  test('unsupported product and policy destinations are feature-gated', () => {
    const route = readFileSync(join(import.meta.dir, '../CartRoute.tsx'), 'utf8');
    const row = readFileSync(
      join(import.meta.dir, '../../../components/cart/CartItemRow.tsx'),
      'utf8'
    );
    const screen = readFileSync(
      join(import.meta.dir, '../../../components/cart/CartScreen.tsx'),
      'utf8'
    );
    const bill = readFileSync(
      join(import.meta.dir, '../../../components/cart/BillDetails.tsx'),
      'utf8'
    );

    expect(route).not.toContain('getProduct');
    expect(route).not.toContain('useProductSheet');
    expect(route).not.toContain("'Policy details'");
    expect(row).not.toContain("'Unavailable'");
    expect(row).not.toContain('onOpenProduct');
    expect(screen).toContain('isSupportedCartAction(action)');
    expect(bill).toContain('isSupportedCartAction(line.action)');
  });
});
