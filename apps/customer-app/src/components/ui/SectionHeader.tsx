import { View, Text, Pressable } from 'react-native';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

interface SectionHeaderProps {
  title: string;
  subtitle?: string;
  actionLabel?: string;
  onAction?: () => void;
  compact?: boolean;
}

/**
 * Section header with measured spacing baked in (backlog W1-1):
 * title x 16 dp (px-4), ~28 dp top from the previous section (mt-7),
 * ~20 dp bottom to the first row (mb-5). Call sites must not re-apply
 * their own horizontal padding or vertical margins around this.
 */
export function SectionHeader({
  title,
  subtitle,
  actionLabel,
  onAction,
  compact = false,
}: SectionHeaderProps) {
  return (
    <View
      className="flex-row items-start justify-between px-4 mt-7"
      style={{
        marginBottom: compact
          ? tokens.space.categoriesSectionTop
          : tokens.space.bannerContent,
      }}
    >
      <View className="flex-1 pr-3">
        <Text className="font-figBold text-ink text-xl">{title}</Text>
        {subtitle && (
          <Text className="font-fig text-ink2 text-sm mt-0.5">{subtitle}</Text>
        )}
      </View>
      {actionLabel && (
        <Pressable
          onPress={() => {
            hapticTap();
            onAction?.();
          }}
          hitSlop={tokens.space.stateGap}
        >
          <Text className="font-figSemi text-accentInk text-sm">{actionLabel}</Text>
        </Pressable>
      )}
    </View>
  );
}
