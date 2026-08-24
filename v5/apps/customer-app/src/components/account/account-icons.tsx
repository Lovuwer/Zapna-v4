import Svg, { Path } from 'react-native-svg';

interface IconProps {
  color?: string;
  size?: number;
}

export function AccountBackIcon({ color = '#02060C', size = 21 }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 21 21" fill="none">
      <Path
        fill={color}
        d="M9.356 3.45c.404-.377 1.037-.355 1.413.049.377.404.356 1.036-.048 1.413L5.893 9.417c-.237.222-.44.412-.613.578h13.714a1 1 0 1 1 0 2H5.216c.187.181.41.389.677.639l4.77 4.451a1 1 0 0 1-1.365 1.462l-4.817-4.495c-.546-.51-1.03-.961-1.367-1.376-.366-.449-.665-.979-.665-1.65 0-.672.299-1.202.665-1.651C3.451 8.96 3.935 8.509 4.481 8l4.875-4.55Z"
      />
    </Svg>
  );
}

export function AccountKebabIcon({ color = '#02060C', size = 16 }: IconProps) {
  return (
    <Svg width={size} height={size + 1} viewBox="0 0 16 17" fill="none">
      <Path
        fill={color}
        d="M9.8 14.993c0 .992-.807 1.8-1.8 1.8s-1.8-.808-1.8-1.8c0-.993.807-1.8 1.8-1.8s1.8.807 1.8 1.8ZM8 7.193a1.8 1.8 0 1 1 0 3.6 1.8 1.8 0 0 1 0-3.6Zm0-6a1.8 1.8 0 1 1 0 3.6 1.8 1.8 0 0 1 0-3.6Z"
      />
    </Svg>
  );
}
