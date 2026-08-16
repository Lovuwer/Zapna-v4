import { useEffect, useRef } from 'react';
import {
  Pressable,
  Text,
  TextInput,
  View,
  type KeyboardTypeOptions,
} from 'react-native';

import { tokens } from '../../theme/tokens';

interface ProfileFieldProps {
  label: string;
  value: string;
  editing: boolean;
  /**
   * Shown when the field is empty (F-087). Without one the Email row was an outlined box with a
   * floating label and nothing inside, which next to two filled rows reads as content that failed
   * to load rather than a field waiting to be filled.
   */
  placeholder?: string;
  keyboardType?: KeyboardTypeOptions;
  autoCapitalize?: 'none' | 'sentences' | 'words' | 'characters';
  maxLength?: number;
  onEdit: () => void;
  onChangeText: (value: string) => void;
}

export function ProfileField({
  label,
  value,
  editing,
  placeholder,
  keyboardType = 'default',
  autoCapitalize = 'sentences',
  maxLength,
  onEdit,
  onChangeText,
}: ProfileFieldProps) {
  const inputRef = useRef<TextInput>(null);

  /**
   * F-085 — tapping EDIT did nothing visible. `focus()` ran in the same commit that first sets
   * `editable`, and on Android focusing a still-`editable={false}` input is a no-op, so the
   * keyboard never came up and the caret never landed. One frame later the input takes it.
   * Deferring is the smaller of the two fixes: a permanently editable input would let a tap
   * anywhere on a row start an edit the screen has not opened.
   */
  useEffect(() => {
    if (!editing) return;
    const frame = requestAnimationFrame(() => inputRef.current?.focus());
    return () => cancelAnimationFrame(frame);
  }, [editing]);

  return (
    <View
      style={{
        height: 56,
        flexDirection: 'row',
        alignItems: 'center',
        borderWidth: 1.5,
        borderColor: editing ? tokens.color.accentInk : 'rgba(2, 6, 12, 0.15)',
        borderRadius: 16,
        paddingHorizontal: 16,
      }}
    >
      <View
        pointerEvents="none"
        style={{
          position: 'absolute',
          top: -9,
          left: 16,
          paddingHorizontal: 4,
          backgroundColor: tokens.color.surface,
        }}
      >
        <Text
          style={{
            color: editing ? tokens.color.accentInk : tokens.color.inkMuted,
            fontFamily: 'GilroyRegular',
            fontSize: 13,
            lineHeight: 17,
            letterSpacing: -0.33,
            includeFontPadding: false,
          }}
        >
          {label}
        </Text>
      </View>
      <TextInput
        ref={inputRef}
        accessibilityLabel={label}
        value={value}
        placeholder={placeholder}
        placeholderTextColor={tokens.color.hint}
        editable={editing}
        selectTextOnFocus={editing}
        keyboardType={keyboardType}
        autoCapitalize={autoCapitalize}
        autoCorrect={false}
        maxLength={maxLength}
        onChangeText={onChangeText}
        style={{
          flex: 1,
          padding: 0,
          color: tokens.color.inkMax,
          fontFamily: 'GilroyRegular',
          fontSize: 16,
          lineHeight: 21,
          letterSpacing: -0.4,
          includeFontPadding: false,
        }}
      />
      {!editing ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Edit ${label}`}
          hitSlop={tokens.hitSlop.icon20}
          onPress={onEdit}
          style={{ marginLeft: 12, paddingVertical: 8 }}
        >
          <Text
            style={{
              color: tokens.color.accentInk,
              fontFamily: 'GilroyBold',
              fontSize: 14,
              lineHeight: 18,
              includeFontPadding: false,
            }}
          >
            EDIT
          </Text>
        </Pressable>
      ) : null}
    </View>
  );
}
