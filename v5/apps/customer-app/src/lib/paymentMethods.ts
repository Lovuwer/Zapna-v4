export type PaymentMethodId =
  | 'upi'
  | 'card'
  | 'paylater'
  | 'wallets'
  | 'netbanking'
  | 'pod';

export interface PaymentMethod {
  id: PaymentMethodId;
  name: string;
  sub?: string;
  payUsing: string;
}

export const PAYMENT_METHODS = [
  { id: 'upi', name: 'UPI', payUsing: 'UPI' },
  { id: 'card', name: 'Credit & debit cards', payUsing: 'Card' },
  { id: 'paylater', name: 'Pay Later', payUsing: 'Pay Later' },
  { id: 'wallets', name: 'Wallets', payUsing: 'Wallet' },
  { id: 'netbanking', name: 'Netbanking', payUsing: 'Netbanking' },
  {
    id: 'pod',
    name: 'Pay on Delivery',
    sub: 'Pay when your order arrives.',
    payUsing: 'Pay on Delivery',
  },
] as const satisfies readonly PaymentMethod[];

/**
 * The payment-method half of the placement gate. Deliberately separate from SYS-17's
 * `canPlaceOrder(status)` serviceability gate — both must pass, and merging them would lose
 * which one refused (cart.md §5, C7).
 */
export const isPayableMethod = (id: PaymentMethodId | null | undefined): boolean => id === 'pod';

export const defaultPaymentMethodId = (
  methods: readonly PaymentMethod[] = PAYMENT_METHODS
): PaymentMethodId | null => methods.find(({ id }) => isPayableMethod(id))?.id ?? null;
