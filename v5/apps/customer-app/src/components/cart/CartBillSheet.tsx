import {
  forwardRef,
  useImperativeHandle,
  useRef,
  useState,
  type RefObject,
} from 'react';
import {
  AccessibilityInfo,
  findNodeHandle,
  Text,
  useWindowDimensions,
  type View,
} from 'react-native';
import {
  BottomSheetBackdrop,
  BottomSheetModal,
  BottomSheetScrollView,
  useBottomSheetTimingConfigs,
  type BottomSheetBackdropProps,
} from '@gorhom/bottom-sheet';
import { Easing, ReduceMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import type { CartAction, CartBill } from '../../api/cart-contract';
import { SheetModal } from '../ui/SheetModal';
import { tokens } from '../../theme/tokens';
import { BillDetails } from './BillDetails';

export interface CartBillSheetHandle {
  present(): void;
  dismiss(): void;
}

interface CartBillSheetProps {
  bill: CartBill;
  returnFocusRef: RefObject<View | null>;
  onOpenChange(open: boolean): void;
  onAction(action: CartAction): void;
}

function CartBackdrop(props: BottomSheetBackdropProps) {
  return (
    <BottomSheetBackdrop
      {...props}
      appearsOnIndex={0}
      disappearsOnIndex={-1}
      opacity={tokens.opacity.cartScrim}
      pressBehavior="close"
      style={[props.style, { backgroundColor: tokens.color.chromeDeep }]}
    />
  );
}

export const CartBillSheet = forwardRef<CartBillSheetHandle, CartBillSheetProps>(
  ({ bill, returnFocusRef, onOpenChange, onAction }, ref) => {
    const modalRef = useRef<BottomSheetModal>(null);
    const headingRef = useRef<Text>(null);
    const [open, setOpen] = useState(false);
    const insets = useSafeAreaInsets();
    const { height } = useWindowDimensions();
    const animationConfigs = useBottomSheetTimingConfigs({
      duration: tokens.motion.cartBottomSheet,
      easing: Easing.out(Easing.cubic),
      reduceMotion: ReduceMotion.System,
    });

    useImperativeHandle(ref, () => ({
      present: () => modalRef.current?.present(),
      dismiss: () => modalRef.current?.dismiss(),
    }));

    const focus = (target: Text | View | null) => {
      const tag = target ? findNodeHandle(target) : null;
      if (tag !== null) AccessibilityInfo.setAccessibilityFocus(tag);
    };

    return (
      <SheetModal
        ref={modalRef}
        enableDynamicSizing
        enablePanDownToClose
        maxDynamicContentSize={height - insets.top - tokens.size.cartHeader}
        animationConfigs={animationConfigs}
        backdropComponent={CartBackdrop}
        overrideReduceMotion={ReduceMotion.System}
        backgroundStyle={{
          backgroundColor: tokens.color.surface,
          borderTopLeftRadius: tokens.radius.sheet,
          borderTopRightRadius: tokens.radius.sheet,
        }}
        handleIndicatorStyle={{ backgroundColor: tokens.color.strike }}
        onChange={(index) => {
          const open = index >= 0;
          setOpen(open);
          onOpenChange(open);
          if (open) requestAnimationFrame(() => focus(headingRef.current));
        }}
        onDismiss={() => {
          setOpen(false);
          onOpenChange(false);
          requestAnimationFrame(() => focus(returnFocusRef.current));
        }}
      >
        <BottomSheetScrollView
          accessibilityViewIsModal
          accessibilityElementsHidden={!open}
          importantForAccessibility={open ? 'yes' : 'no-hide-descendants'}
          contentContainerStyle={{
            paddingHorizontal: tokens.space.sheetHorizontal,
            paddingBottom: insets.bottom + tokens.space.sheetBottom,
          }}
        >
          <BillDetails bill={bill} headingRef={headingRef} onAction={onAction} />
        </BottomSheetScrollView>
      </SheetModal>
    );
  }
);

CartBillSheet.displayName = 'CartBillSheet';
