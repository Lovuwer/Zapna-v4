import { forwardRef, useImperativeHandle, useRef, useState } from 'react';
import { Text } from 'react-native';
import { BottomSheetModal, BottomSheetView } from '@gorhom/bottom-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { SheetModal } from '../ui/SheetModal';
import { tokens } from '../../theme/tokens';

export type CheckoutInfoKind = 'coupon' | 'cancellation';

export interface CheckoutInfoSheetHandle {
  present(kind: CheckoutInfoKind): void;
  dismiss(): void;
}

const COPY: Record<CheckoutInfoKind, { title: string; body: string }> = {
  coupon: {
    title: 'Coupons',
    body: 'No coupons are available for this order.',
  },
  cancellation: {
    title: 'Cancellation policy',
    body: 'Cancellation depends on whether packing has started. Once packed for delivery, an order cannot be cancelled or refunded.',
  },
};

export const CheckoutInfoSheet = forwardRef<CheckoutInfoSheetHandle, unknown>((_props, ref) => {
  const modalRef = useRef<BottomSheetModal>(null);
  const insets = useSafeAreaInsets();
  const [kind, setKind] = useState<CheckoutInfoKind>('coupon');

  useImperativeHandle(ref, () => ({
    present: (nextKind) => {
      setKind(nextKind);
      modalRef.current?.present();
    },
    dismiss: () => modalRef.current?.dismiss(),
  }));

  const copy = COPY[kind];

  return (
    <SheetModal
      ref={modalRef}
      enableDynamicSizing
      backgroundStyle={{
        backgroundColor: tokens.color.surface,
        borderRadius: tokens.radius.sheet,
      }}
      handleIndicatorStyle={{ backgroundColor: tokens.color.strike }}
    >
      <BottomSheetView
        style={{
          paddingHorizontal: tokens.space.sheetHorizontal,
          paddingBottom: insets.bottom + tokens.space.sheetBottom,
        }}
      >
        <Text
          accessibilityRole="header"
          className="font-figBold"
          style={{
            marginTop: tokens.space.sheetTitleTop,
            marginBottom: tokens.space.sheetTitleGap,
            color: tokens.color.ink,
            fontSize: tokens.type.title.size,
            lineHeight: tokens.type.title.lh,
          }}
        >
          {copy.title}
        </Text>
        <Text
          accessibilityRole="text"
          accessibilityLabel={copy.body}
          className="font-fig"
          style={{
            color: tokens.color.ink2,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
          }}
        >
          {copy.body}
        </Text>
      </BottomSheetView>
    </SheetModal>
  );
});

CheckoutInfoSheet.displayName = 'CheckoutInfoSheet';
