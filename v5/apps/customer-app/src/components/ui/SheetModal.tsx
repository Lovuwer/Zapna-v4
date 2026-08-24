import { forwardRef, useCallback, useEffect, useRef, useState } from 'react';
import { BackHandler } from 'react-native';
import {
  BottomSheetBackdrop,
  BottomSheetModal,
  type BottomSheetBackdropProps,
  type BottomSheetModalProps,
} from '@gorhom/bottom-sheet';
import { useSheetPresence } from '../../store/sheetPresence';
import { tokens } from '../../theme/tokens';

const renderBackdrop = (props: BottomSheetBackdropProps) => (
  <BottomSheetBackdrop {...props} appearsOnIndex={0} disappearsOnIndex={-1} pressBehavior="close" />
);

/**
 * BottomSheetModal with the shared backdrop, surface background and handle styling — and the
 * Android hardware-back handling the library does not ship (F-116). Without it back skips the
 * sheet entirely: on a pushed route the navigator pops the screen *behind* the sheet, and on a
 * root tab it exits the app.
 *
 * Arming is monotonic — on at the first frame of the open animation (`onAnimate`, so a back
 * press mid-morph is still caught), off only once the sheet has fully closed.
 * RN dispatches back subscriptions newest-first, so stacked sheets close LIFO with no registry.
 *
 * The same `open` flag registers the sheet with `sheetPresence`, which is what takes the floating
 * cart pill off the bottom edge. That registration used to live in `useProductSheet` alone, so of
 * the app's eleven sheets exactly one armed it — and the pill draws at `elevation: 12`
 * (`CartPillView`), which on Android outranks draw order, so every other sheet got the pill
 * painted over its surface *and* over its own scrim. Owning it here means a sheet cannot be
 * added without the arbiter seeing it.
 */
export const SheetModal = forwardRef<BottomSheetModal, BottomSheetModalProps>(
  function SheetModal({ children, onAnimate, onChange, onDismiss, ...props }, ref) {
    const modalRef = useRef<BottomSheetModal>(null);
    const [open, setOpen] = useState(false);

    // Callers present/dismiss through the forwarded ref; back needs the same instance, so one
    // callback ref feeds both.
    const attach = useCallback(
      (node: BottomSheetModal | null) => {
        modalRef.current = node;
        if (typeof ref === 'function') ref(node);
        else if (ref) ref.current = node;
      },
      [ref]
    );

    useEffect(() => {
      if (!open) return;
      const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
        modalRef.current?.dismiss();
        return true; // consume it — the navigator must not also pop the screen behind
      });
      return () => subscription.remove();
    }, [open]);

    useEffect(() => {
      if (!open) return;
      const { acquire, release } = useSheetPresence.getState();
      acquire();
      return release;
    }, [open]);

    return (
      <BottomSheetModal
        ref={attach}
        backdropComponent={renderBackdrop}
        backgroundStyle={{ backgroundColor: tokens.color.surface }}
        handleIndicatorStyle={{ backgroundColor: tokens.color.strike }}
        {...props}
        onAnimate={(fromIndex, toIndex, fromPosition, toPosition) => {
          if (toIndex >= 0) setOpen(true);
          onAnimate?.(fromIndex, toIndex, fromPosition, toPosition);
        }}
        onChange={(index, position, type) => {
          if (index < 0) setOpen(false);
          onChange?.(index, position, type);
        }}
        onDismiss={() => {
          setOpen(false);
          onDismiss?.();
        }}
      >
        {children}
      </BottomSheetModal>
    );
  }
);
