import { forwardRef, useImperativeHandle, useRef, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { BottomSheetModal, BottomSheetScrollView } from '@gorhom/bottom-sheet';
import { Ionicons } from '@expo/vector-icons';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { SheetModal } from '../ui/SheetModal';
import { tokens } from '../../theme/tokens';
import { useCart } from '../../store/cart';
import { hapticSelect } from '../../lib/haptics';
import {
  groupSlotsByDay,
  type DeliverySlot,
  type SlotGroup,
} from '../../lib/deliverySlots';
import type { SheetHandle } from '../../lib/sheet';
import { useSelectedAddress } from '../../store/addresses';
import { listCustomerFulfilmentWindows } from '../../api/fulfilment-windows';

/**
 * Scheduled-delivery window picker (slot-booking model — NOT an express 15-min ETA).
 * Lists bookable 2-hour windows across the next ~3 days grouped by day; tapping a
 * window writes it to the cart and closes. LOCKED delivery model: every order carries
 * a slot before Pay.
 */
export const DeliverySlotSheet = forwardRef<SheetHandle, unknown>((_props, ref) => {
  const modalRef = useRef<BottomSheetModal>(null);
  const insets = useSafeAreaInsets();
  const slot = useCart((s) => s.slot);
  const setSlot = useCart((s) => s.setSlot);
  const selectedAddress = useSelectedAddress();
  const requestRef = useRef<AbortController | null>(null);
  const [groups, setGroups] = useState<SlotGroup[]>([]);
  const [state, setState] = useState<'idle' | 'loading' | 'ready' | 'error'>('idle');

  useImperativeHandle(
    ref,
    () => ({
      present: () => modalRef.current?.present(),
      dismiss: () => modalRef.current?.dismiss(),
    }),
    []
  );

  const onChange = (index: number) => {
    if (index < 0) {
      requestRef.current?.abort();
      requestRef.current = null;
      return;
    }
    requestRef.current?.abort();
    const request = new AbortController();
    requestRef.current = request;
    if (
      !selectedAddress?.serverAddressId ||
      selectedAddress.addressVersion === undefined ||
      !selectedAddress.storeId ||
      !selectedAddress.outletId ||
      selectedAddress.serviceable !== true
    ) {
      setGroups([]);
      setState('ready');
      return;
    }
    setGroups([]);
    setState('loading');
    void listCustomerFulfilmentWindows(
      {
        addressId: selectedAddress.serverAddressId,
        addressVersion: selectedAddress.addressVersion,
        storeId: selectedAddress.storeId,
        outletId: selectedAddress.outletId,
      },
      { signal: request.signal },
    ).then((windows) => {
      if (request.signal.aborted) return;
      setGroups(groupSlotsByDay(windows));
      setState('ready');
    }).catch((error) => {
      if (request.signal.aborted || (error instanceof Error && error.name === 'AbortError')) return;
      setGroups([]);
      setState('error');
    });
  };

  const pick = (s: DeliverySlot) => {
    hapticSelect();
    setSlot(s);
    modalRef.current?.dismiss();
  };

  return (
    <SheetModal
      ref={modalRef}
      snapPoints={['70%']}
      enableDynamicSizing={false}
      onChange={onChange}
    >
      <BottomSheetScrollView contentContainerStyle={{ paddingHorizontal: 16, paddingBottom: insets.bottom + 24 }}>
        <Text className="font-figBold text-ink text-lg mb-1">Schedule delivery</Text>
        <Text className="font-fig text-ink2 text-sm mb-4">Pick a 2-hour window that works for you.</Text>

        {groups.map((group, groupIndex) => (
          <View key={group.date} className="mb-4">
            <Text className="font-figSemi text-ink2 text-xs mb-2" style={{ letterSpacing: 1 }}>
              {group.dayLabel.toUpperCase()}
            </Text>
            <View style={{ gap: 8 }}>
              {group.slots.map((s, slotIndex) => {
                const selected = slot?.id === s.id;
                return (
                  <Pressable
                    key={s.id}
                    accessibilityRole="button"
                    accessibilityState={{ selected }}
                    accessibilityLabel={`Deliver ${s.label}`}
                    onPress={() => pick(s)}
                    testID={
                      groupIndex === 0 && slotIndex === 0
                        ? 'golden-delivery-window-first'
                        : `golden-delivery-window-${s.id}`
                    }
                    className={`flex-row items-center justify-between rounded-card border px-4 ${
                      selected ? 'border-accentInk' : 'border-border'
                    }`}
                    style={{ height: 52, backgroundColor: selected ? tokens.color.tileSelected : undefined }}
                  >
                    <Text className={`font-figSemi text-base ${selected ? 'text-accentInk' : 'text-ink'}`}>
                      {s.timeLabel}
                    </Text>
                    {selected && <Ionicons name="checkmark-circle" size={22} color={tokens.color.accentInk} />}
                  </Pressable>
                );
              })}
            </View>
          </View>
        ))}

        {state === 'loading' && (
          <Text className="font-fig text-ink2 text-sm">Loading delivery windows…</Text>
        )}
        {state === 'error' && (
          <Text className="font-fig text-ink2 text-sm">Delivery windows could not be loaded. Close and reopen to retry.</Text>
        )}
        {state === 'ready' && groups.length === 0 && (
          <Text className="font-fig text-ink2 text-sm">No delivery windows available right now.</Text>
        )}
      </BottomSheetScrollView>
    </SheetModal>
  );
});

DeliverySlotSheet.displayName = 'DeliverySlotSheet';
