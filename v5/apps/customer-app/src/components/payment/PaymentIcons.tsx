import Svg, { Circle, Path, Rect } from 'react-native-svg';

import type { CheckoutPaymentMethodKind } from '../../api/payment-methods-contract';

interface IconProps {
  color: string;
  size: number;
}

export function PaymentBackIcon({ color, size }: IconProps) {
  return (
    <Svg
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
    >
      <Path
        d="M19 12H5m6-6-6 6 6 6"
        stroke={color}
        strokeWidth={2}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

export function PaymentRoleIcon({
  kind,
  color,
  size,
}: IconProps & { kind: CheckoutPaymentMethodKind }) {
  const common = {
    stroke: color,
    strokeWidth: 1.8,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  };

  return (
    <Svg
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
    >
      {kind === 'card' && (
        <>
          <Rect x="3" y="5" width="18" height="14" rx="2" {...common} />
          <Path d="M3 9h18M7 15h4" {...common} />
        </>
      )}
      {kind === 'upi' && (
        <>
          <Rect x="7" y="3" width="10" height="18" rx="2" {...common} />
          <Path d="M10 7h4M11 17h2" {...common} />
        </>
      )}
      {kind === 'wallet' && (
        <>
          <Path d="M4 6h14a2 2 0 0 1 2 2v10H6a2 2 0 0 1-2-2V6Z" {...common} />
          <Path d="M4 8V6a2 2 0 0 1 2-2h11" {...common} />
          <Path d="M15 11h5v4h-5a2 2 0 0 1 0-4Z" {...common} />
        </>
      )}
      {kind === 'net-banking' && (
        <>
          <Path d="m3 9 9-5 9 5M5 10h14M6 10v7m4-7v7m4-7v7m4-7v7M4 20h16" {...common} />
        </>
      )}
      {kind === 'pay-later' && (
        <>
          <Circle cx="12" cy="12" r="8" {...common} />
          <Path d="M12 8v4l3 2" {...common} />
        </>
      )}
      {kind === 'cod' && (
        <>
          <Rect x="3" y="6" width="18" height="12" rx="2" {...common} />
          <Circle cx="12" cy="12" r="3" {...common} />
          <Path d="M6 9h1M17 15h1" {...common} />
        </>
      )}
      {kind === 'other' && (
        <>
          <Rect x="4" y="5" width="16" height="14" rx="3" {...common} />
          <Circle cx="9" cy="12" r="1" fill={color} />
          <Circle cx="15" cy="12" r="1" fill={color} />
        </>
      )}
    </Svg>
  );
}
