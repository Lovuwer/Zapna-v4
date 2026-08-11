import { forwardRef, useImperativeHandle, useRef, useState } from 'react';
import { Pressable, Text } from 'react-native';
import {
  BottomSheetModal,
  BottomSheetView,
  BottomSheetTextInput,
} from '@gorhom/bottom-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { SheetModal } from '../ui/SheetModal';
import { tokens } from '../../theme/tokens';
import { useCart } from '../../store/cart';
import { isValidGstin, normalizeGstin } from '../../lib/gstin';
import { hapticConfirm, hapticTap } from '../../lib/haptics';
import type { SheetHandle } from '../../lib/sheet';

/**
 * Minimal GSTIN capture (LOCKED #12) — GST invoicing is genuinely relevant to a real
 * Indian supermarket. A single validated field; the value rides onto the placed order.
 */
export const GstinSheet = forwardRef<SheetHandle, unknown>((_props, ref) => {
  const modalRef = useRef<BottomSheetModal>(null);
  const insets = useSafeAreaInsets();
  const gstin = useCart((s) => s.gstin);
  const setGstin = useCart((s) => s.setGstin);
  const [value, setValue] = useState('');

  useImperativeHandle(
    ref,
    () => ({
      present: () => {
        setValue(gstin ?? '');
        modalRef.current?.present();
      },
      dismiss: () => modalRef.current?.dismiss(),
    }),
    [gstin]
  );

  const valid = isValidGstin(value);

  const save = () => {
    if (!valid) return;
    setGstin(normalizeGstin(value));
    modalRef.current?.dismiss();
  };

  const remove = () => {
    setGstin(undefined);
    modalRef.current?.dismiss();
  };

  return (
    <SheetModal
      ref={modalRef}
      enableDynamicSizing
      keyboardBehavior="interactive"
      android_keyboardInputMode="adjustResize"
    >
      <BottomSheetView style={{ paddingHorizontal: 20, paddingBottom: insets.bottom + 24 }}>
        <Text className="font-figBold text-ink text-lg mb-1 mt-2">Add GSTIN</Text>
        <Text className="font-fig text-ink2 text-sm mb-4">
          Enter your 15-character GST number to get a GST invoice for this order.
        </Text>

        <BottomSheetTextInput
          value={value}
          onChangeText={(t) => setValue(t.toUpperCase())}
          autoCapitalize="characters"
          autoCorrect={false}
          maxLength={15}
          placeholder="22AAAAA0000A1Z5"
          placeholderTextColor={tokens.color.hint}
          className="font-figSemi text-ink text-base border rounded-btn px-4"
          style={{
            height: 52,
            letterSpacing: 1,
            borderColor: value.length === 0 || valid ? tokens.color.border : tokens.color.alert,
          }}
        />
        {value.length > 0 && !valid && (
          <Text className="font-fig text-alert text-xs mt-2">That doesn’t look like a valid GSTIN.</Text>
        )}

        <Pressable
          accessibilityRole="button"
          disabled={!valid}
          onPress={() => {
            hapticConfirm();
            save();
          }}
          className="rounded-btn items-center justify-center mt-5"
          style={{ height: 52, backgroundColor: valid ? tokens.color.primary : tokens.color.disabled }}
        >
          <Text className="font-figBold text-onPrimary text-base">Save GSTIN</Text>
        </Pressable>

        {gstin && (
          <Pressable
            accessibilityRole="button"
            onPress={() => {
              hapticTap();
              remove();
            }}
            className="items-center mt-3"
            style={{ height: 24 }}
          >
            <Text className="font-figSemi text-alert text-sm">Remove GSTIN</Text>
          </Pressable>
        )}
      </BottomSheetView>
    </SheetModal>
  );
});

GstinSheet.displayName = 'GstinSheet';
