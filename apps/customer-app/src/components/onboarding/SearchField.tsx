import { useEffect } from 'react';
import {
  Pressable,
  Text,
  TextInput,
  View,
  type StyleProp,
  type ViewStyle,
} from 'react-native';
import Animated, {
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import { Clear, Search } from './icons';

interface SearchFieldProps {
  placeholder: string;
  /** 'md' = 48 dp list-screen field. 'sm' = 40 dp bar floating over the map. */
  size?: 'md' | 'sm';
  /** When true the whole thing is a Pressable button, not a live input. */
  readOnly?: boolean;
  value?: string;
  onChangeText?: (t: string) => void;
  onPress?: () => void;
  autoFocus?: boolean;
  style?: StyleProp<ViewStyle>;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/**
 * The outlined search field. Its border never changes colour — there is no focus ring
 * and no elevation in the source, focused or not. The magnifier sits on the RIGHT and
 * swaps to a clear "X" once there is text to clear.
 */
export function SearchField({
  placeholder,
  size = 'md',
  readOnly,
  value,
  onChangeText,
  onPress,
  autoFocus,
  style,
}: SearchFieldProps) {
  const sm = size === 'sm';
  const press = useSharedValue(0);

  useEffect(() => () => cancelAnimation(press), [press]);

  const animatedStyle = useAnimatedStyle(() => ({
    transform: [{ scale: 1 - press.value * 0.01 }], // → 0.99
    opacity: 1 - press.value * 0.1, // → 0.9
  }));

  const shell: ViewStyle = {
    height: sm ? tokens.size.fieldSm : tokens.size.field,
    paddingHorizontal: 16,
    paddingVertical: sm ? 10 : undefined,
    borderRadius: tokens.radius.btn,
    borderWidth: 1,
    borderColor: tokens.color.hairline,
    backgroundColor: tokens.color.surface,
    flexDirection: 'row',
    alignItems: 'center',
  };

  if (readOnly) {
    return (
      <AnimatedPressable
        accessibilityRole="button"
        accessibilityLabel={placeholder}
        onPressIn={() => {
          press.value = withTiming(1, { duration: 90 });
        }}
        onPressOut={() => {
          press.value = withTiming(0, { duration: 140 });
        }}
        onPress={() => {
          hapticTap();
          onPress?.();
        }}
        style={[shell, style, animatedStyle]}
      >
        {/* Weight 400, not 500: RN cannot weight a TextInput's placeholder separately from
            its value, so the live field's placeholder is 400 — and the map's read-only bar
            must be the same ink as the location screen's, or the two read as two fields. */}
        <Text
          className="font-fig flex-1"
          numberOfLines={1}
          style={{
            fontSize: tokens.type.body2.size,
            color: tokens.color.inkFaint,
            includeFontPadding: false,
          }}
        >
          {placeholder}
        </Text>
        <Search size={20} />
      </AnimatedPressable>
    );
  }

  const filled = (value?.length ?? 0) > 0;

  return (
    <View style={[shell, style]}>
      <TextInput
        accessibilityLabel={placeholder}
        value={value}
        onChangeText={onChangeText}
        placeholder={placeholder}
        placeholderTextColor={tokens.color.inkFaint}
        autoFocus={autoFocus}
        returnKeyType="search"
        // F-026: without this Android paints its own EditText underline INSIDE the shell,
        // so the composed control degrades to a bare underlined input the moment it has
        // focus or text. The shell is the only chrome this field is supposed to have.
        underlineColorAndroid="transparent"
        className="font-fig flex-1"
        style={{
          fontSize: tokens.type.body2.size,
          color: tokens.color.inkMax,
          includeFontPadding: false,
          padding: 0, // Android's default TextInput padding would break the 48 dp box
        }}
      />
      {filled ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Clear search"
          hitSlop={12} // 20 dp glyph + 12 all round ≈ the 44 dp hit area
          onPress={() => {
            hapticTap();
            onChangeText?.('');
          }}
        >
          <Clear size={20} />
        </Pressable>
      ) : (
        <Search size={20} />
      )}
    </View>
  );
}
