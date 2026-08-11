import { View, Text } from 'react-native';

interface PriceBlockProps {
  displayPrice?: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel?: string;
  size?: 'sm' | 'lg';
}

export function PriceBlock({
  displayPrice,
  displayOriginalPrice,
  displayDiscount,
  unitLabel,
  size = 'sm',
}: PriceBlockProps) {
  const lg = size === 'lg';
  return (
    <View>
      {(displayPrice || displayOriginalPrice || displayDiscount) && (
        <View className="flex-row items-baseline">
          {displayPrice && (
            <Text className={`font-figBold text-ink ${lg ? 'text-2xl' : 'text-base'}`}>
              {displayPrice}
            </Text>
          )}
          {displayOriginalPrice && (
            <Text
              className={`font-fig text-strike line-through ml-1.5 ${lg ? 'text-base' : 'text-xs'}`}
            >
              {displayOriginalPrice}
            </Text>
          )}
          {displayDiscount && (
            <Text className={`font-figSemi text-savings ml-1.5 ${lg ? 'text-sm' : 'text-xs'}`}>
              {displayDiscount}
            </Text>
          )}
        </View>
      )}
      {unitLabel && (
        <Text className={`font-fig text-ink2 ${lg ? 'text-sm' : 'text-xs'}`}>{unitLabel}</Text>
      )}
    </View>
  );
}
