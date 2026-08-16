import { canPlaceOrder } from '../api/serviceability';
import type { CartBill } from '../api/cart-contract';
import { cartLocationsMatch, type CartCoordinates } from './cartSnapshot';
import {
  isPayableMethod,
  type PaymentMethodId,
} from './paymentMethods';

export interface PaymentEntryGateInput {
  itemCount: number;
  bill: CartBill | undefined;
  snapshotLocation?: CartCoordinates;
  orderLocation?: CartCoordinates;
  serviceabilityStatus: unknown;
}

const snapshotLocationMatchesOrder = (
  snapshotLocation: CartCoordinates | undefined,
  orderLocation: CartCoordinates | undefined
): boolean =>
  snapshotLocation === undefined && orderLocation === undefined
    ? true
    : cartLocationsMatch(snapshotLocation, orderLocation);

/**
 * Method-selection entry gate. A delivery slot is intentionally not required here: Cart hands
 * off to this screen before placement details are complete. The stricter submit gate below still
 * requires the slot, so reaching payment methods never authorizes an order.
 */
export function canEnterPayment({
  itemCount,
  bill,
  snapshotLocation,
  orderLocation,
  serviceabilityStatus,
}: PaymentEntryGateInput): boolean {
  return (
    itemCount > 0 &&
    Boolean(bill) &&
    snapshotLocationMatchesOrder(snapshotLocation, orderLocation) &&
    canPlaceOrder(serviceabilityStatus)
  );
}

export interface PaymentSubmitGateInput {
  methodId: PaymentMethodId | null | undefined;
  slot: unknown;
  bill: CartBill | undefined;
  snapshotLocation?: CartCoordinates;
  orderLocation?: CartCoordinates;
  serviceabilityStatus: unknown;
  paid: boolean;
}

/** Placement gate: payment method, slot, fresh bill, and current serviceability all pass. */
export function canSubmitPayment({
  methodId,
  slot,
  bill,
  snapshotLocation,
  orderLocation,
  serviceabilityStatus,
  paid,
}: PaymentSubmitGateInput): boolean {
  return (
    isPayableMethod(methodId) &&
    Boolean(slot) &&
    Boolean(bill) &&
    snapshotLocationMatchesOrder(snapshotLocation, orderLocation) &&
    canPlaceOrder(serviceabilityStatus) &&
    !paid
  );
}
