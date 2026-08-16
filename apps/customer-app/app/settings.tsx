import { useState } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { AccountDialog } from '../src/components/account/account-dialog';
import { AccountHeader } from '../src/components/account/account-header';
import { AccountSectionHeader } from '../src/components/account/account-section-header';
import { SettingsToggleRow } from '../src/components/account/settings-toggle-row';
import { endLocalSession } from '../src/features/account/session';
import { RECOMMENDATION_CHANNELS } from '../src/features/account/settings';
import { hapticTap } from '../src/lib/haptics';
import { useAccountSettings } from '../src/store/accountSettings';
import { tokens } from '../src/theme/tokens';

export default function SettingsScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const channels = useAccountSettings((state) => state.channels);
  const setChannel = useAccountSettings((state) => state.setChannel);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const deleteAccount = () => {
    setConfirmDelete(false);
    endLocalSession(router);
  };

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.grouped }}>
      <AccountHeader title="Settings" />
      <ScrollView
        contentContainerStyle={{ paddingBottom: insets.bottom + 32 }}
        showsVerticalScrollIndicator={false}
      >
        {/* "Order related" -> "order-related": it is a compound modifier on `messages`. */}
        <AccountSectionHeader
          title="ORDER-RELATED MESSAGES"
          description="Order-related SMS cannot be disabled as they are critical to provide service"
        />
        <View style={{ backgroundColor: tokens.color.surface }}>
          <SettingsToggleRow label="SMS" value disabled last />
        </View>

        <AccountSectionHeader
          title="RECOMMENDATIONS & REMINDERS"
          description="Keep this on to receive offer recommendations & timely reminders based on your interests"
          topGap={28}
        />
        <View style={{ backgroundColor: tokens.color.surface }}>
          {RECOMMENDATION_CHANNELS.map((channel, index) => (
            <SettingsToggleRow
              key={channel.key}
              label={channel.label}
              value={channels[channel.key]}
              last={index === RECOMMENDATION_CHANNELS.length - 1}
              onValueChange={(value) => setChannel(channel.key, value)}
            />
          ))}
        </View>

        <AccountSectionHeader title="ACCOUNT DELETION" topGap={30} />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Delete local account data"
          onPress={() => {
            hapticTap();
            setConfirmDelete(true);
          }}
          android_ripple={tokens.ripple.onLight}
          style={{
            minHeight: 60,
            paddingHorizontal: 16,
            flexDirection: 'row',
            alignItems: 'center',
            backgroundColor: tokens.color.surface,
          }}
        >
          <Text
            style={{
              flex: 1,
              color: tokens.color.alert,
              fontFamily: 'GilroyMedium',
              fontSize: 16,
              lineHeight: 21,
            }}
          >
            Delete local account data
          </Text>
        </Pressable>
      </ScrollView>

      <AccountDialog
        visible={confirmDelete}
        title="Delete local account data?"
        message="Your profile, saved addresses, preferences, recent searches, membership status, cart and order history stored on this device will be permanently removed. This cannot be undone."
        confirmLabel="Delete local data"
        cancelLabel="Cancel"
        destructive
        confirmAccessibilityLabel="Permanently delete local account data"
        confirmAccessibilityHint="Removes this device's local account data and cannot be undone"
        onConfirm={deleteAccount}
        onCancel={() => setConfirmDelete(false)}
      />
    </View>
  );
}
