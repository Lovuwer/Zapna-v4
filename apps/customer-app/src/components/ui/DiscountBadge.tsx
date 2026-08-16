import { Text } from 'react-native';

interface DiscountBadgeProps {
  pct: number;
}

export function DiscountBadge({ pct }: DiscountBadgeProps) {
  return <Text className="font-figBold text-savings text-sm">{pct}% OFF</Text>;
}
