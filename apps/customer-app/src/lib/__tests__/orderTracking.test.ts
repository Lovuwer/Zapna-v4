import { describe, expect, test } from 'bun:test';

import {
  orderTrackingPresentation,
  TRACKING_STEPS,
} from '../orderTracking';

describe('orderTrackingPresentation', () => {
  test('maps server lifecycle states without a device clock', () => {
    expect(orderTrackingPresentation('confirmed').stage).toBe(0);
    expect(orderTrackingPresentation('scheduled').stage).toBe(0);
    expect(orderTrackingPresentation('picking').stage).toBe(1);
    expect(orderTrackingPresentation('packed').stage).toBe(1);
    expect(orderTrackingPresentation('rider_claimed').stage).toBe(1);
    expect(orderTrackingPresentation('out_for_delivery').stage).toBe(2);
    expect(orderTrackingPresentation('delivered')).toMatchObject({
      stage: 3,
      terminal: true,
      exception: false,
    });
  });

  test('keeps cancelled and failed delivery terminal without inventing success', () => {
    expect(orderTrackingPresentation('cancelled')).toMatchObject({
      terminal: true,
      exception: true,
      title: 'Order cancelled',
    });
    expect(orderTrackingPresentation('delivery_failed')).toMatchObject({
      stage: 2,
      terminal: true,
      exception: true,
      title: 'Delivery needs attention',
    });
  });
});

describe('TRACKING_STEPS', () => {
  test('preserves the donor four-step layout', () => {
    expect(TRACKING_STEPS.map((step) => step.label)).toEqual([
      'Ordered',
      'Packing',
      'Out for Delivery',
      'Delivered',
    ]);
  });
});
