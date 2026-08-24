import { describe, expect, test } from 'bun:test';
import { ServiceabilityStatus } from '../../api/serviceability';
import { SERVER_BILL } from '../../api/__tests__/cartFixture';
import { canEnterPayment, canSubmitPayment } from '../checkoutGate';

const slot = { id: 'slot-1' };
const location = { lat: 9.6, lng: 76.52 };

describe('payment serviceability gate', () => {
  test('deep-link payment fails closed without a current serviceability verdict', () => {
    expect(
      canEnterPayment({
        itemCount: 1,
        bill: SERVER_BILL,
        serviceabilityStatus: undefined,
      })
    ).toBe(false);
    expect(
      canEnterPayment({
        itemCount: 1,
        bill: SERVER_BILL,
        serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
      })
    ).toBe(true);
  });

  test('method selection can open before a slot exists but placement cannot', () => {
    expect(
      canEnterPayment({
        itemCount: 1,
        bill: SERVER_BILL,
        snapshotLocation: location,
        orderLocation: location,
        serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
      })
    ).toBe(true);
    expect(
      canSubmitPayment({
        methodId: 'pod',
        slot: undefined,
        bill: SERVER_BILL,
        snapshotLocation: location,
        orderLocation: location,
        serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
        paid: false,
      })
    ).toBe(false);
  });

  test('a verdict that degrades while payment is mounted closes submission', () => {
    const base = {
      methodId: 'pod' as const,
      slot,
      bill: SERVER_BILL,
      snapshotLocation: location,
      orderLocation: location,
      paid: false,
    };

    expect(
      canSubmitPayment({
        ...base,
        serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
      })
    ).toBe(true);
    expect(
      canSubmitPayment({
        ...base,
        serviceabilityStatus:
          ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER,
      })
    ).toBe(false);
    expect(
      canSubmitPayment({
        ...base,
        serviceabilityStatus:
          ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE,
      })
    ).toBe(false);
  });

  test('placement fails closed when the bill snapshot belongs to another location', () => {
    expect(
      canSubmitPayment({
        methodId: 'pod',
        slot,
        bill: SERVER_BILL,
        snapshotLocation: location,
        orderLocation: { lat: 9.61, lng: 76.53 },
        serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
        paid: false,
      })
    ).toBe(false);
  });
});
