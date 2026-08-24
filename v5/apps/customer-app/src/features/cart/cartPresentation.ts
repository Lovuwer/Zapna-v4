import type {
  CartAction,
  CartBill,
  CartLine,
  CartRetainedModule,
  CartShipmentServiceability,
  CartSnapshot,
} from '../../api/cart-contract';
import type { CartLine as DesiredCartLine } from '../../api/types';
import type { CartBillState } from '../../store/cartBillState';
import type { CartMutation } from '../../store/cartMutation';

/** Actions whose native destination is implemented and safe to expose as an active control. */
export function isSupportedCartAction(action: CartAction): boolean {
  return (
    action.kind === 'retry' ||
    action.kind === 'select_address' ||
    action.kind === 'clear_cart' ||
    action.kind === 'checkout_handoff'
  );
}

export interface CartLinePresentation {
  lineId: string;
  productId: string;
  variantId: string;
  displayName: string;
  displayVariant?: string;
  /** Server/Zapna-owned media identity; the de-branded renderer may deliberately ignore it. */
  imageRef?: string;
  displayPrice?: string;
  displayOriginalPrice?: string;
  availabilityDisplay?: string;
  quantityConstraintDisplay?: string;
  reconciledQuantity: number;
  displayedQuantity: number;
  pending: boolean;
  canIncrement: boolean;
  canDecrement: boolean;
  canRemove: boolean;
  disabled: boolean;
}

export type CartListItem =
  | {
      type: 'shipment-header';
      key: string;
      title?: string;
      etaText?: string;
      itemCountText?: string;
      serviceability: CartShipmentServiceability;
      serviceabilityDisplay?: string;
      topSpacing: boolean;
    }
  | {
      type: 'line';
      key: string;
      line: CartLinePresentation;
    }
  | {
      type: 'shipment-footer';
      key: string;
      showShoppingExit: boolean;
    }
  | {
      type: 'module';
      key: string;
      module: CartRetainedModule;
    };

export type CartPresentation =
  | { phase: 'empty' }
  | { phase: 'loading' }
  | { phase: 'error'; message: string; retryable: boolean }
  | {
      phase: 'content';
      listItems: CartListItem[];
      bill?: CartBill;
      displayTotal?: string;
      displayOriginalTotal?: string;
      footerStatus?: string;
      refreshing: boolean;
      refreshFailed: boolean;
      canClear: boolean;
      canCheckout: boolean;
    };

export interface CartPresentationInput {
  desiredLines: readonly DesiredCartLine[];
  snapshot: CartSnapshot | undefined;
  billState: CartBillState;
  mutation: CartMutation | undefined;
  syncing: boolean;
  syncFailed: boolean;
  hasLocation: boolean;
}

function desiredLineFor(
  line: CartLine,
  desiredLines: readonly DesiredCartLine[]
): DesiredCartLine | undefined {
  const exact = desiredLines.find(
    (candidate) => candidate.lineId === line.lineId
  );
  if (exact !== undefined) return exact;

  return desiredLines.find(
    (candidate) =>
      candidate.lineId === undefined &&
      candidate.productId === line.productId &&
      (line.variantId === undefined || candidate.variantId === line.variantId)
  );
}

function hasAction(line: CartLine, kind: CartLine['allowedActions'][number]['kind']): boolean {
  return line.allowedActions.some((action) => action.kind === kind);
}

function presentLine(
  line: CartLine,
  shipmentServiceability: CartShipmentServiceability,
  shipmentServiceabilityDisplay: string | undefined,
  input: CartPresentationInput
): CartLinePresentation {
  const desired = desiredLineFor(line, input.desiredLines);
  const pending =
    input.billState.kind === 'pending' &&
    (input.mutation?.lineId === undefined
      ? input.mutation?.productId === line.productId &&
        (line.variantId === undefined ||
          input.mutation.variantId === line.variantId)
      : input.mutation.lineId === line.lineId);
  const disabled =
    line.availability !== 'available' || shipmentServiceability !== 'serviceable';
  const canSetQuantity = hasAction(line, 'set_desired_quantity');
  const canRemove = hasAction(line, 'remove_line');
  return {
    lineId: line.lineId,
    productId: line.productId,
    variantId: line.variantId ?? desired?.variantId ?? '',
    displayName: line.displayName,
    ...(line.displayVariant === undefined ? {} : { displayVariant: line.displayVariant }),
    ...(line.imageRef === undefined ? {} : { imageRef: line.imageRef }),
    ...(line.displayPrice === undefined ? {} : { displayPrice: line.displayPrice }),
    ...(line.displayOriginalPrice === undefined
      ? {}
      : { displayOriginalPrice: line.displayOriginalPrice }),
    ...((line.availabilityDisplay ??
      (disabled ? shipmentServiceabilityDisplay : undefined)) === undefined
      ? {}
      : {
          availabilityDisplay:
            line.availabilityDisplay ?? shipmentServiceabilityDisplay,
        }),
    ...(line.quantityConstraintDisplay === undefined
      ? {}
      : { quantityConstraintDisplay: line.quantityConstraintDisplay }),
    reconciledQuantity: line.reconciledQuantity,
    displayedQuantity: pending ? (desired?.qty ?? 0) : line.reconciledQuantity,
    pending,
    canIncrement: !pending && !disabled && canSetQuantity,
    canDecrement: !pending && !disabled && canSetQuantity,
    canRemove: !pending && canRemove,
    disabled,
  };
}

function buildListItems(input: CartPresentationInput, snapshot: CartSnapshot): CartListItem[] {
  const listItems: CartListItem[] = [];
  snapshot.shipments.forEach((shipment, shipmentIndex) => {
    listItems.push({
      type: 'shipment-header',
      key: `shipment:${shipment.shipmentId}:header`,
      ...((shipment.displayTitle ?? snapshot.header?.displayTitle) === undefined
        ? {}
        : { title: shipment.displayTitle ?? snapshot.header?.displayTitle }),
      ...((shipment.displayEta ?? snapshot.header?.displayEta) === undefined
        ? {}
        : { etaText: shipment.displayEta ?? snapshot.header?.displayEta }),
      ...(shipmentIndex !== 0 || snapshot.header?.displayItemCount === undefined
        ? {}
        : { itemCountText: snapshot.header.displayItemCount }),
      serviceability: shipment.serviceability,
      ...(shipment.serviceabilityDisplay === undefined
        ? {}
        : { serviceabilityDisplay: shipment.serviceabilityDisplay }),
      topSpacing: shipmentIndex > 0,
    });

    shipment.lines.forEach((line) => {
      listItems.push({
        type: 'line',
        key: `line:${line.lineId}`,
        line: presentLine(
          line,
          shipment.serviceability,
          shipment.serviceabilityDisplay,
          input
        ),
      });
    });

    listItems.push({
      type: 'shipment-footer',
      key: `shipment:${shipment.shipmentId}:footer`,
      showShoppingExit: shipmentIndex === snapshot.shipments.length - 1,
    });
  });

  snapshot.retainedModules.forEach((module) => {
    listItems.push({
      type: 'module',
      key: `module:${module.moduleId}`,
      module,
    });
  });
  return listItems;
}

/**
 * A footer total is renderable only when the ordered bill and footer agree inside the same
 * authoritative snapshot. A mismatch fails closed; the device never chooses or computes a winner.
 */
export function verifiedCartDisplayTotal(snapshot: CartSnapshot): string | undefined {
  const billTotal = snapshot.bill.displayTotal;
  const footerTotal = snapshot.footer?.displayTotal;
  if (billTotal === undefined || footerTotal === undefined) return undefined;
  return billTotal === footerTotal ? billTotal : undefined;
}

export function deriveCartPresentation(input: CartPresentationInput): CartPresentation {
  const desiredHasItems = input.desiredLines.some((line) => line.qty > 0);
  const snapshotHasItems = Boolean(
    input.snapshot?.shipments.some((shipment) => shipment.lines.length > 0)
  );

  if (!input.snapshot) {
    if (input.syncFailed || !input.hasLocation) {
      return {
        phase: 'error',
        message: input.hasLocation
          ? 'We could not refresh your cart.'
          : 'Choose a delivery address to review this cart.',
        retryable: input.hasLocation,
      };
    }
    return { phase: 'loading' };
  }
  if (!snapshotHasItems) {
    if (desiredHasItems) {
      if (input.syncFailed) {
        return {
          phase: 'error',
          message: 'We could not refresh your cart.',
          retryable: input.hasLocation,
        };
      }
      return { phase: 'loading' };
    }
    return { phase: 'empty' };
  }

  const displayTotal =
    input.billState.kind === 'ready' ? verifiedCartDisplayTotal(input.billState.cart) : undefined;
  const bill =
    input.billState.kind === 'ready' && displayTotal !== undefined
      ? input.billState.bill
      : undefined;
  const checkoutAllowed = input.snapshot.footer?.allowedActions.some(
    (action) => action.kind === 'checkout_handoff'
  );
  const shipmentsServiceable = input.snapshot.shipments.every(
    (shipment) => shipment.serviceability === 'serviceable'
  );

  return {
    phase: 'content',
    listItems: buildListItems(input, input.snapshot),
    ...(bill === undefined ? {} : { bill }),
    ...(displayTotal === undefined ? {} : { displayTotal }),
    ...(displayTotal !== undefined &&
    input.billState.kind === 'ready' &&
    input.billState.bill.displayOriginalTotal !== undefined
      ? { displayOriginalTotal: input.billState.bill.displayOriginalTotal }
      : {}),
    ...(input.snapshot.footer?.displayStatus === undefined
      ? {}
      : { footerStatus: input.snapshot.footer.displayStatus }),
    refreshing: input.syncing,
    refreshFailed: input.syncFailed,
    canClear: input.snapshot.availableActions.some(
      (action) => action.kind === 'clear_cart'
    ),
    canCheckout:
      displayTotal !== undefined &&
      checkoutAllowed === true &&
      shipmentsServiceable &&
      input.hasLocation &&
      !input.syncing &&
      !input.syncFailed,
  };
}
