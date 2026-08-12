import { forwardRef, useImperativeHandle, useRef, useState } from 'react';
import { Text } from 'react-native';
import { BottomSheetModal, BottomSheetScrollView } from '@gorhom/bottom-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { SheetModal } from '../../ui/SheetModal';
import { tokens } from '../../../theme/tokens';

export type PolicyKind = 'privacy' | 'terms';

export interface PolicySheetHandle {
  present(kind: PolicyKind): void;
  dismiss(): void;
}

const COPY: Record<PolicyKind, { title: string; body: string[] }> = {
  privacy: {
    title: 'Pilot privacy notice',
    body: [
      'Zapna uses your phone number, profile, saved addresses, cart and order details to authenticate you, check delivery serviceability, fulfil orders, provide support and meet legal obligations.',
      'Your supermarket and its authorised picker receive the order details needed to prepare it. The assigned rider receives only the delivery and contact details needed to complete that delivery. You can request account deletion from your profile.',
    ],
  },
  terms: {
    title: 'Pilot terms of use',
    body: [
      'Product availability, current price, delivery fee, delivery window and the cash-on-delivery amount are confirmed by Zapna at checkout. An order is accepted only after stock and delivery capacity are committed.',
      'Items the supermarket cannot supply are not delivered and the final amount due is reconciled. Order cancellation and refund eligibility follow the current order status shown in the app.',
    ],
  },
};

/**
 * The legal links have no URL to open — the source resolves both through a runtime
 * config method, so no literal exists (blueprint C19). They open this local sheet
 * instead: never a third-party link, never an invented one.
 */
export const PolicySheet = forwardRef<PolicySheetHandle, unknown>((_props, ref) => {
  const modalRef = useRef<BottomSheetModal>(null);
  const insets = useSafeAreaInsets();
  const [kind, setKind] = useState<PolicyKind>('privacy');

  useImperativeHandle(ref, () => ({
    present: (next: PolicyKind) => {
      setKind(next);
      modalRef.current?.present();
    },
    dismiss: () => modalRef.current?.dismiss(),
  }));

  const { title, body } = COPY[kind];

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
      <BottomSheetScrollView
        style={{ paddingHorizontal: 20 }}
        contentContainerStyle={{ paddingBottom: insets.bottom + 24 }}
      >
        <Text
          className="font-figBold"
          style={{
            marginTop: 4,
            marginBottom: 12,
            fontSize: tokens.type.headline.size,
            lineHeight: tokens.type.headline.lh,
            letterSpacing: tokens.type.headline.ls,
            color: tokens.color.inkMax,
            includeFontPadding: false,
          }}
        >
          {title}
        </Text>
        {body.map((para) => (
          <Text
            key={para}
            className="font-fig"
            style={{
              marginBottom: 12,
              fontSize: tokens.type.body2.size,
              lineHeight: 20,
              color: tokens.color.inkMuted,
              includeFontPadding: false,
            }}
          >
            {para}
          </Text>
        ))}
      </BottomSheetScrollView>
    </SheetModal>
  );
});

PolicySheet.displayName = 'PolicySheet';
