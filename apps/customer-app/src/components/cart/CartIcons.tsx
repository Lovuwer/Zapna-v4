import Svg, { Circle, Path } from 'react-native-svg';

interface CartIconProps {
  color: string;
  size?: number;
}

const strokeProps = {
  fill: 'none',
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
  strokeWidth: 1.8,
};

export function CartBackIcon({ color, size = 24 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path d="m15 18-6-6 6-6" stroke={color} {...strokeProps} />
    </Svg>
  );
}
export function CartMoreIcon({ color, size = 24 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Circle cx="12" cy="5" r="1.25" fill={color} />
      <Circle cx="12" cy="12" r="1.25" fill={color} />
      <Circle cx="12" cy="19" r="1.25" fill={color} />
    </Svg>
  );
}

export function CartChevronIcon({ color, size = 20 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path d="m9 6 6 6-6 6" stroke={color} {...strokeProps} />
    </Svg>
  );
}

export function CartLocationIcon({ color, size = 20 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path
        d="M20 10c0 5-8 11-8 11S4 15 4 10a8 8 0 1 1 16 0Z"
        stroke={color}
        {...strokeProps}
      />
      <Circle cx="12" cy="10" r="2.25" stroke={color} {...strokeProps} />
    </Svg>
  );
}

export function CartTrashIcon({ color, size = 20 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path d="M4 7h16M9 7V4h6v3m-9 0 1 13h10l1-13M10 11v5m4-5v5" stroke={color} {...strokeProps} />
    </Svg>
  );
}

export function CartPlusIcon({ color, size = 18 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path d="M12 5v14M5 12h14" stroke={color} {...strokeProps} />
    </Svg>
  );
}

export function CartMinusIcon({ color, size = 18 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path d="M5 12h14" stroke={color} {...strokeProps} />
    </Svg>
  );
}

export function CartReceiptIcon({ color, size = 20 }: CartIconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" accessibilityElementsHidden>
      <Path
        d="M7 3h10v18l-2.5-1.5L12 21l-2.5-1.5L7 21V3Zm3 5h4m-4 4h4m-4 4h2"
        stroke={color}
        {...strokeProps}
      />
    </Svg>
  );
}
