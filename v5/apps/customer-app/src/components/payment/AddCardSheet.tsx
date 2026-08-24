import { forwardRef, useImperativeHandle, useRef, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import {
  BottomSheetModal,
  BottomSheetView,
  BottomSheetTextInput,
} from '@gorhom/bottom-sheet';
import { Ionicons } from '@expo/vector-icons';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { SheetModal } from '../ui/SheetModal';
import { tokens } from '../../theme/tokens';
import {
  cardLast4,
  formatCardNumber,
  formatExpiry,
  isValidCardNumber,
  isValidCvv,
  isValidExpiry,
} from '../../lib/cards';
import { hapticConfirm } from '../../lib/haptics';
import type { SheetHandle } from '../../lib/sheet';

interface AddCardSheetProps {
  /** Fired with the card's last 4 digits after a valid save. */
  onSave(last4: string): void;
}

const fieldStyle = (invalid: boolean) =>
  ({
    height: 52,
    borderWidth: 1,
    borderRadius: tokens.radius.btn,
    paddingHorizontal: 16,
    borderColor: invalid ? tokens.color.alert : tokens.color.border,
  }) as const;

/** Demo card capture — validates format only; nothing leaves the device. */
export const AddCardSheet = forwardRef<SheetHandle, AddCardSheetProps>(({ onSave }, ref) => {
  const modalRef = useRef<BottomSheetModal>(null);
  const insets = useSafeAreaInsets();
  const [number, setNumber] = useState('');
  const [expiry, setExpiry] = useState('');
  const [cvv, setCvv] = useState('');

  useImperativeHandle(ref, () => ({
    present: () => {
      setNumber('');
      setExpiry('');
      setCvv('');
      modalRef.current?.present();
    },
    dismiss: () => modalRef.current?.dismiss(),
  }));

  const numberOk = isValidCardNumber(number);
  const expiryOk = isValidExpiry(expiry);
  const cvvOk = isValidCvv(cvv);
  const valid = numberOk && expiryOk && cvvOk;

  const save = () => {
    if (!valid) return;
    hapticConfirm();
    onSave(cardLast4(number));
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
        <Text className="font-figBold text-ink text-lg mb-1 mt-2">Add New Card</Text>
        <Text className="font-fig text-ink2 text-sm mb-4">Save and Pay via Cards.</Text>

        <BottomSheetTextInput
          value={number}
          onChangeText={(t) => setNumber(formatCardNumber(t))}
          keyboardType="number-pad"
          maxLength={19}
          placeholder="Card number"
          placeholderTextColor={tokens.color.hint}
          accessibilityLabel="Card number"
          className="font-figSemi text-ink text-base"
          style={[fieldStyle(number.length > 0 && !numberOk), { letterSpacing: 1 }]}
        />

        <View className="flex-row mt-3" style={{ gap: 12 }}>
          <BottomSheetTextInput
            value={expiry}
            onChangeText={(t) => setExpiry(formatExpiry(t))}
            keyboardType="number-pad"
            maxLength={5}
            placeholder="MM/YY"
            placeholderTextColor={tokens.color.hint}
            accessibilityLabel="Expiry date"
            className="font-figSemi text-ink text-base flex-1"
            style={fieldStyle(expiry.length === 5 && !expiryOk)}
          />
          <BottomSheetTextInput
            value={cvv}
            onChangeText={(t) => setCvv(t.replace(/\D/g, '').slice(0, 4))}
            keyboardType="number-pad"
            maxLength={4}
            secureTextEntry
            placeholder="CVV"
            placeholderTextColor={tokens.color.hint}
            accessibilityLabel="CVV"
            className="font-figSemi text-ink text-base flex-1"
            style={fieldStyle(false)}
          />
        </View>

        <View className="flex-row items-center mt-3" style={{ gap: 6 }}>
          <Ionicons name="lock-closed" size={12} color={tokens.color.ink2} />
          <Text className="font-fig text-ink2 text-xs">
            Demo only — your card is never stored or charged.
          </Text>
        </View>

        <Pressable
          accessibilityRole="button"
          disabled={!valid}
          onPress={save}
          className="rounded-btn items-center justify-center mt-5"
          style={{ height: 52, backgroundColor: valid ? tokens.color.primary : tokens.color.disabled }}
        >
          <Text className="font-figBold text-onPrimary text-base">Save Card</Text>
        </Pressable>
      </BottomSheetView>
    </SheetModal>
  );
});

AddCardSheet.displayName = 'AddCardSheet';
