import { forwardRef, useCallback, useImperativeHandle, useRef, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import {
  BottomSheetModal,
  BottomSheetTextInput,
  BottomSheetView,
} from '@gorhom/bottom-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { hapticSelect } from '../../lib/haptics';
import { SheetModal } from '../ui/SheetModal';
import { tokens } from '../../theme/tokens';

export interface VoiceSearchSheetHandle {
  present(): void;
}

const QUICK_PHRASES = ['Milk', 'Snacks', 'Sprite Zero', 'Shower Gel'];

/** Expo Go-safe voice affordance: an honest typed fallback, with no custom native module. */
export const VoiceSearchSheet = forwardRef<
  VoiceSearchSheetHandle,
  { onSubmit: (term: string) => void }
>(function VoiceSearchSheet({ onSubmit }, forwardedRef) {
  const sheetRef = useRef<BottomSheetModal>(null);
  const insets = useSafeAreaInsets();
  const [phrase, setPhrase] = useState('');

  useImperativeHandle(forwardedRef, () => ({
    present: () => sheetRef.current?.present(),
  }));

  const submit = useCallback(
    (value = phrase) => {
      const term = value.trim();
      if (!term) return;
      hapticSelect();
      sheetRef.current?.dismiss();
      setPhrase('');
      onSubmit(term);
    },
    [onSubmit, phrase]
  );

  return (
    <SheetModal
      ref={sheetRef}
      enableDynamicSizing
      keyboardBehavior="interactive"
      keyboardBlurBehavior="none"
    >
      <BottomSheetView style={{ paddingHorizontal: 20, paddingBottom: insets.bottom + 20 }}>
        <View className="items-center mt-2">
          <View
            className="items-center justify-center"
            style={{
              width: 64,
              height: 64,
              borderRadius: 32,
              backgroundColor: tokens.color.tileSelected,
            }}
          >
            <Ionicons name="mic-outline" size={30} color={tokens.color.accentInk} />
          </View>
          <Text className="font-figBold text-ink text-xl mt-3">Voice search</Text>
          <Text className="font-fig text-ink2 text-sm text-center mt-1">
            Live speech recognition needs a development build. In Expo Go, type a phrase or pick one below.
          </Text>
        </View>

        <View
          className="flex-row items-center bg-grouped mt-5"
          style={{ height: 48, borderRadius: 12, paddingHorizontal: 12 }}
        >
          <Ionicons name="search-outline" size={19} color={tokens.color.ink2} />
          <BottomSheetTextInput
            value={phrase}
            onChangeText={setPhrase}
            onSubmitEditing={() => submit()}
            returnKeyType="search"
            placeholder="Type what you want to find"
            placeholderTextColor={tokens.color.strike}
            accessibilityLabel="Voice search fallback input"
            style={{
              flex: 1,
              marginLeft: 9,
              color: tokens.color.ink,
              fontFamily: 'Figtree_400Regular',
              fontSize: 16,
            }}
          />
        </View>

        <View className="flex-row flex-wrap mt-4" style={{ gap: 8 }}>
          {QUICK_PHRASES.map((value) => (
            <Pressable
              key={value}
              onPress={() => submit(value)}
              accessibilityRole="button"
              accessibilityLabel={`Search ${value}`}
              style={{
                borderWidth: 1,
                borderColor: tokens.color.border,
                borderRadius: 18,
                paddingHorizontal: 12,
                paddingVertical: 8,
              }}
            >
              <Text className="font-figMed text-ink" style={{ fontSize: 14 }}>{value}</Text>
            </Pressable>
          ))}
        </View>
      </BottomSheetView>
    </SheetModal>
  );
});
