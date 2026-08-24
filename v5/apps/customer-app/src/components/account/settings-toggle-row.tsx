import { Switch, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';

import { tokens } from '../../theme/tokens';

interface SettingsToggleRowProps {
  label: string;
  value: boolean;
  onValueChange?: (value: boolean) => void;
  disabled?: boolean;
  last?: boolean;
}

export function SettingsToggleRow({
  label,
  value,
  onValueChange,
  disabled = false,
  last = false,
}: SettingsToggleRowProps) {
  return (
    <View
      style={{
        minHeight: 56,
        flexDirection: 'row',
        alignItems: 'center',
        marginLeft: 16,
        paddingRight: 12,
        borderBottomWidth: last ? 0 : 1,
        borderBottomColor: tokens.color.divider,
      }}
    >
      <Text
        style={{
          flex: 1,
          color: disabled ? tokens.color.inkMuted : tokens.color.inkMax,
          fontFamily: 'GilroyMedium',
          fontSize: 16,
          lineHeight: 21,
          includeFontPadding: false,
        }}
      >
        {label}
      </Text>
      {/* WCAG 1.4.1: TalkBack already announced the locked switch, sighted users got nothing —
          the locked track was pixel-identical to the four live ones. A glyph plus the shared
          disabled opacity is the same treatment every other dead control in the app carries. */}
      {disabled ? (
        <Ionicons
          name="lock-closed"
          size={14}
          color={tokens.color.inkMuted}
          style={{ marginRight: 8 }}
        />
      ) : null}
      <Switch
        accessibilityLabel={label}
        accessibilityState={{ disabled, checked: value }}
        disabled={disabled}
        value={value}
        onValueChange={onValueChange}
        trackColor={{ false: tokens.color.disabled, true: tokens.color.primary }}
        thumbColor={tokens.color.surface}
        style={{ opacity: disabled ? tokens.opacity.disabled : 1 }}
      />
    </View>
  );
}
