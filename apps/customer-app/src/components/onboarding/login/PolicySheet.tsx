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
    title: 'Privacy policy',
    body: [
      'This is a demo build. Nothing you do here leaves the device: there is no account, no server and no analytics, and every address, order and payment on these screens is a local fixture.',
      'A shipping build would explain here what is collected, why, how long it is kept and how to have it deleted.',
    ],
  },
  terms: {
    title: 'Terms of use',
    body: [
      'This is a demo build. The catalogue, prices, delivery estimates and offers are fictional, no order can be placed and no money can change hands.',
      'A shipping build would set out here the terms of sale, delivery and returns, and the limits of liability.',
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
