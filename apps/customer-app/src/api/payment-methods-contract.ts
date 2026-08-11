export type CheckoutPaymentMethodKind =
  | 'card'
  | 'upi'
  | 'wallet'
  | 'net-banking'
  | 'pay-later'
  | 'cod'
  | 'other';

export interface CheckoutPaymentMethod {
  id: string;
  /** Semantic Zapna icon role; never a provider asset identity. */
  kind: CheckoutPaymentMethodKind;
  displayName: string;
  supportingText?: string;
  payUsingDisplay: string;
  actionDisplay?: string;
  enabled: boolean;
}

export interface CheckoutPaymentMethodGroup {
  groupId: string;
  displayTitle: string;
  methods: CheckoutPaymentMethod[];
}

export interface CheckoutPaymentMethods {
  checkoutContextId: string;
  groups: CheckoutPaymentMethodGroup[];
  selectedMethodId?: string;
}

const knownKinds = new Set<CheckoutPaymentMethodKind>([
  'card',
  'upi',
  'wallet',
  'net-banking',
  'pay-later',
  'cod',
  'other',
]);

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function parseMethod(value: unknown): CheckoutPaymentMethod | undefined {
  if (
    !isRecord(value) ||
    typeof value.id !== 'string' ||
    typeof value.kind !== 'string' ||
    typeof value.displayName !== 'string' ||
    typeof value.payUsingDisplay !== 'string' ||
    typeof value.enabled !== 'boolean' ||
    (value.actionDisplay !== undefined &&
      typeof value.actionDisplay !== 'string') ||
    (value.supportingText !== undefined &&
      typeof value.supportingText !== 'string')
  ) {
    return undefined;
  }
  return {
    id: value.id,
    kind: knownKinds.has(value.kind as CheckoutPaymentMethodKind)
      ? (value.kind as CheckoutPaymentMethodKind)
      : 'other',
    displayName: value.displayName,
    payUsingDisplay: value.payUsingDisplay,
    enabled: value.enabled,
    ...(value.supportingText === undefined
      ? {}
      : { supportingText: value.supportingText }),
    ...(value.actionDisplay === undefined
      ? {}
      : { actionDisplay: value.actionDisplay }),
  };
}

export function parseCheckoutPaymentMethods(
  value: unknown
): CheckoutPaymentMethods {
  if (
    !isRecord(value) ||
    typeof value.checkoutContextId !== 'string' ||
    !Array.isArray(value.groups) ||
    (value.selectedMethodId !== undefined &&
      typeof value.selectedMethodId !== 'string')
  ) {
    throw new Error('malformed payment-method response');
  }

  const groups = value.groups.flatMap((candidate) => {
    if (
      !isRecord(candidate) ||
      typeof candidate.groupId !== 'string' ||
      typeof candidate.displayTitle !== 'string' ||
      !Array.isArray(candidate.methods)
    ) {
      return [];
    }
    const methods = candidate.methods.flatMap((method) => {
      const parsed = parseMethod(method);
      return parsed ? [parsed] : [];
    });
    return methods.length > 0
      ? [
          {
            groupId: candidate.groupId,
            displayTitle: candidate.displayTitle,
            methods,
          },
        ]
      : [];
  });

  return {
    checkoutContextId: value.checkoutContextId,
    groups,
    ...(value.selectedMethodId === undefined
      ? {}
      : { selectedMethodId: value.selectedMethodId }),
  };
}
