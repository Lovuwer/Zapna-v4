import { forwardRef, useImperativeHandle, useRef, useState } from 'react';
import { Pressable, Text } from 'react-native';
import { BottomSheetModal, BottomSheetView } from '@gorhom/bottom-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import type { Address } from '../../../lib/addressBook';
import { hapticTap } from '../../../lib/haptics';
import { SheetModal } from '../../ui/SheetModal';
import { tokens } from '../../../theme/tokens';

export interface AddressActionSheetHandle {
  present(address: Address): void;
  dismiss(): void;
}

interface AddressActionSheetProps {
  onEdit(address: Address): void;
  onShare(address: Address): void;
  onDelete(address: Address): void;
}

/**
 * The kebab's overflow menu. The source never opens it on camera, so the contents are
 * inferred: three actions, nothing more. Delete is the only destructive one.
 */
export const AddressActionSheet = forwardRef<AddressActionSheetHandle, AddressActionSheetProps>(
  function AddressActionSheet({ onEdit, onShare, onDelete }, ref) {
    const modalRef = useRef<BottomSheetModal>(null);
    const insets = useSafeAreaInsets();
    const [address, setAddress] = useState<Address | null>(null);

    useImperativeHandle(ref, () => ({
      present: (a) => {
        setAddress(a);
        modalRef.current?.present();
      },
      dismiss: () => modalRef.current?.dismiss(),
    }));

    const act = (run: (a: Address) => void) => () => {
      if (!address) return;
      hapticTap();
      modalRef.current?.dismiss();
      run(address);
    };

    const actions: { label: string; color: string; onPress: () => void }[] = [
      { label: 'Edit', color: tokens.color.inkMax, onPress: act(onEdit) },
      { label: 'Share', color: tokens.color.inkMax, onPress: act(onShare) },
      { label: 'Delete', color: tokens.color.alert, onPress: act(onDelete) },
    ];

    return (
      <SheetModal
        ref={modalRef}
        enableDynamicSizing
        backgroundStyle={{
          backgroundColor: tokens.color.surface,
          borderRadius: tokens.radius.sheet,
        }}
        handleIndicatorStyle={{ backgroundColor: tokens.color.hairline }}
      >
        <BottomSheetView style={{ paddingHorizontal: 20, paddingBottom: insets.bottom + 12 }}>
          <Text
            className="font-figBold"
            numberOfLines={1}
            style={{
              marginBottom: 4,
              fontSize: tokens.type.body1.size,
              lineHeight: 22,
              color: tokens.color.inkMax,
              includeFontPadding: false,
            }}
          >
            {address?.saveAs ?? ''}
          </Text>

          {actions.map((a) => (
            <Pressable
              key={a.label}
              accessibilityRole="button"
              onPress={a.onPress}
              className="justify-center"
              style={{ height: tokens.size.control }}
            >
              <Text
                className="font-figBold"
                style={{
                  fontSize: tokens.type.body1.size,
                  lineHeight: 22,
                  color: a.color,
                  includeFontPadding: false,
                }}
              >
                {a.label}
              </Text>
            </Pressable>
          ))}
        </BottomSheetView>
      </SheetModal>
    );
  }
);
