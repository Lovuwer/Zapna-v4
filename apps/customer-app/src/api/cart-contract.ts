export type CartOpaqueId = string;

export type CartLineAvailability =
  | 'available'
  | 'out_of_stock'
  | 'unserviceable'
  | 'unknown';

export type CartShipmentServiceability =
  | 'serviceable'
  | 'unserviceable'
  | 'closed'
  | 'unknown';

export type CartFulfillmentMode = 'single' | 'split' | 'unknown';

export type CartBillEmphasisRole = 'standard' | 'muted' | 'savings' | 'total';

export const CART_ALLOWED_ACTION_KINDS = [
  'set_desired_quantity',
  'remove_line',
  'clear_cart',
  'retry',
  'select_address',
  'open_product',
  'open_policy',
  'checkout_handoff',
] as const;

export type CartActionKind = (typeof CART_ALLOWED_ACTION_KINDS)[number];

export type CartActionDestination =
  | { kind: 'product'; productId: CartOpaqueId }
  | { kind: 'address_selector' }
  | { kind: 'policy'; policyId: CartOpaqueId };

export interface CartAction {
  actionId: CartOpaqueId;
  kind: CartActionKind;
  lineId?: CartOpaqueId;
  destination?: CartActionDestination;
}

export const CART_RETAINED_MODULE_KINDS = [
  'reusable_packaging',
  'delivery_instructions',
  'fee_breakup',
  'cancellation_policy',
  'serviceability_notice',
] as const;

export type CartRetainedModuleKind = (typeof CART_RETAINED_MODULE_KINDS)[number];

export interface CartRetainedModule {
  moduleId: CartOpaqueId;
  kind: CartRetainedModuleKind;
  displayTitle?: string;
  displayBody?: string;
  action?: CartAction;
}

export interface CartBillLine {
  lineId: CartOpaqueId;
  label: string;
  displayValue: string;
  displayOriginalValue?: string;
  displayDescription?: string;
  emphasisRole: CartBillEmphasisRole;
  action?: CartAction;
}

export interface CartBill {
  /** Server order is presentation order. Consumers must not sort these lines. */
  lines: CartBillLine[];
  displayOriginalTotal?: string;
  displayTotal?: string;
}

export interface CartLine {
  lineId: CartOpaqueId;
  productId: CartOpaqueId;
  variantId?: CartOpaqueId;
  storeId?: CartOpaqueId;
  shipmentId: CartOpaqueId;
  displayName: string;
  displayVariant?: string;
  imageRef?: string;
  displayPrice?: string;
  displayOriginalPrice?: string;
  reconciledQuantity: number;
  availability: CartLineAvailability;
  availabilityDisplay?: string;
  quantityConstraintDisplay?: string;
  allowedActions: CartAction[];
}

export interface CartShipment {
  shipmentId: CartOpaqueId;
  storeId?: CartOpaqueId;
  displayTitle?: string;
  displayEta?: string;
  serviceability: CartShipmentServiceability;
  serviceabilityDisplay?: string;
  lines: CartLine[];
}

export interface CartHeader {
  displayTitle?: string;
  displayItemCount?: string;
  displayEta?: string;
}

export interface CartFooter {
  displayTotal?: string;
  displayStatus?: string;
  allowedActions: CartAction[];
}

export interface CartSnapshot {
  cartId?: CartOpaqueId;
  revision: CartOpaqueId;
  header?: CartHeader;
  fulfillment: {
    mode: CartFulfillmentMode;
    displayMessage?: string;
  };
  shipments: CartShipment[];
  retainedModules: CartRetainedModule[];
  bill: CartBill;
  footer?: CartFooter;
  availableActions: CartAction[];
}

export interface CartDesiredItem {
  lineId?: CartOpaqueId;
  productId: CartOpaqueId;
  variantId?: CartOpaqueId;
  storeId?: CartOpaqueId;
  desiredQuantity: number;
}

export interface CartDesiredListMutation {
  cartId?: CartOpaqueId;
  baseRevision: CartOpaqueId;
  idempotencyKey: CartOpaqueId;
  /** Opaque, non-PII session partition. It is not authentication. */
  cacheIdentity: CartOpaqueId;
  locationKey: CartOpaqueId;
  storeId: CartOpaqueId;
  outletId: CartOpaqueId;
  /** This is the complete desired list, never a per-line delta. */
  items: CartDesiredItem[];
}

export interface CartSnapshotPartition {
  /** Opaque, non-PII cache partition. It is never sent as authentication. */
  cacheIdentity: CartOpaqueId;
  /** Opaque fulfillment partition; not coordinates or an address. */
  locationKey: CartOpaqueId;
  /** Server-issued scope returned by the current address/serviceability decision. */
  storeId: CartOpaqueId;
  outletId: CartOpaqueId;
}

export interface CartUpstreamAction {
  actionId?: unknown;
  kind?: unknown;
  lineId?: unknown;
  destination?: unknown;
}

export interface CartUpstreamBillLine {
  lineId?: unknown;
  label?: unknown;
  displayValue?: unknown;
  displayOriginalValue?: unknown;
  displayDescription?: unknown;
  emphasisRole?: unknown;
  action?: CartUpstreamAction;
}

export interface CartUpstreamLine {
  lineId?: unknown;
  productId?: unknown;
  variantId?: unknown;
  storeId?: unknown;
  displayName?: unknown;
  displayVariant?: unknown;
  imageRef?: unknown;
  displayPrice?: unknown;
  displayOriginalPrice?: unknown;
  reconciledQuantity?: unknown;
  availability?: unknown;
  availabilityDisplay?: unknown;
  quantityConstraintDisplay?: unknown;
  allowedActions?: readonly CartUpstreamAction[];
}

export interface CartUpstreamShipment {
  shipmentId?: unknown;
  storeId?: unknown;
  displayTitle?: unknown;
  displayEta?: unknown;
  serviceability?: unknown;
  serviceabilityDisplay?: unknown;
  lines?: readonly CartUpstreamLine[];
}

export interface CartUpstreamRetainedModule {
  moduleId?: unknown;
  kind?: unknown;
  displayTitle?: unknown;
  displayBody?: unknown;
  action?: CartUpstreamAction;
}

export interface CartUpstreamSnapshot {
  cartId?: unknown;
  revision?: unknown;
  header?: {
    displayTitle?: unknown;
    displayItemCount?: unknown;
    displayEta?: unknown;
  };
  fulfillment?: {
    mode?: unknown;
    displayMessage?: unknown;
  };
  shipments?: readonly CartUpstreamShipment[];
  retainedModules?: readonly CartUpstreamRetainedModule[];
  bill?: {
    lines?: readonly CartUpstreamBillLine[];
    displayOriginalTotal?: unknown;
    displayTotal?: unknown;
  };
  footer?: {
    displayTotal?: unknown;
    displayStatus?: unknown;
    allowedActions?: readonly CartUpstreamAction[];
  };
  availableActions?: readonly CartUpstreamAction[];
}
