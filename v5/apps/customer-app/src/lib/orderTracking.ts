import type { OrderStatus } from './orderBook';

export interface TrackingStep {
  key: 'ordered' | 'packing' | 'out' | 'delivered';
  label: string;
  title: string;
  sub: string;
}

export const TRACKING_STEPS: readonly TrackingStep[] = [
  {
    key: 'ordered',
    label: 'Ordered',
    title: 'Order placed',
    sub: 'The store has received your order.',
  },
  {
    key: 'packing',
    label: 'Packing',
    title: 'Packing your order',
    sub: 'Your items are being picked and packed.',
  },
  {
    key: 'out',
    label: 'Out for Delivery',
    title: 'Out for delivery',
    sub: 'Your order is on its way to you.',
  },
  {
    key: 'delivered',
    label: 'Delivered',
    title: 'Delivered',
    sub: 'Enjoy! See you again soon.',
  },
] as const;

export interface OrderTrackingPresentation {
  stage: number;
  progress: number;
  title: string;
  sub: string;
  terminal: boolean;
  exception: boolean;
}

export function orderTrackingPresentation(
  status: OrderStatus,
): OrderTrackingPresentation {
  switch (status) {
    case 'confirmed':
    case 'scheduled':
      return {
        stage: 0,
        progress: 0,
        title: 'Order placed',
        sub: 'The store has received your order.',
        terminal: false,
        exception: false,
      };
    case 'picking':
    case 'packed':
    case 'rider_claimed':
      return {
        stage: 1,
        progress: 1,
        title:
          status === 'packed'
            ? 'Order packed'
            : status === 'rider_claimed'
              ? 'Rider assigned'
              : 'Packing your order',
        sub:
          status === 'rider_claimed'
            ? 'Your rider will collect the packed order shortly.'
            : 'Your items are being picked and packed.',
        terminal: false,
        exception: false,
      };
    case 'out_for_delivery':
      return {
        stage: 2,
        progress: 2,
        title: 'Out for delivery',
        sub: 'Your order is on its way to you.',
        terminal: false,
        exception: false,
      };
    case 'delivered':
      return {
        stage: 3,
        progress: 3,
        title: 'Delivered',
        sub: 'Enjoy! See you again soon.',
        terminal: true,
        exception: false,
      };
    case 'cancelled':
      return {
        stage: 0,
        progress: 0,
        title: 'Order cancelled',
        sub: 'This order will not be fulfilled.',
        terminal: true,
        exception: true,
      };
    case 'delivery_failed':
      return {
        stage: 2,
        progress: 2,
        title: 'Delivery needs attention',
        sub: 'The store has recorded a delivery problem.',
        terminal: true,
        exception: true,
      };
  }
}
