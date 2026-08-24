import { useState } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { AccountDialog } from '../src/components/account/account-dialog';
import { AccountHeader } from '../src/components/account/account-header';
import { AccountSectionHeader } from '../src/components/account/account-section-header';
import { EmptyDevicesArt } from '../src/components/illustrations';
import { endLocalSession } from '../src/features/account/session';
import { hapticTap } from '../src/lib/haptics';
import { tokens } from '../src/theme/tokens';

export default function LogoutOptionsScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const [confirmLogout, setConfirmLogout] = useState(false);

  const logout = () => {
    setConfirmLogout(false);
    endLocalSession(router);
  };

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.grouped }}>
      <AccountHeader title="Logout Options" />
      <ScrollView contentContainerStyle={{ paddingBottom: insets.bottom + 32 }}>
        <AccountSectionHeader title="CURRENT DEVICE" />
        <View
          style={{
            minHeight: 80,
            paddingHorizontal: 16,
            flexDirection: 'row',
            alignItems: 'center',
            backgroundColor: tokens.color.surface,
          }}
        >
          <View
            style={{
              width: 42,
              height: 42,
              borderRadius: 12,
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: tokens.color.tileGrey,
            }}
          >
            <Ionicons name="phone-portrait-outline" size={23} color={tokens.color.inkMax} />
          </View>
          <View style={{ flex: 1, marginLeft: 14 }}>
            <Text
              style={{ color: tokens.color.inkMax, fontFamily: 'GilroyMedium', fontSize: 16, lineHeight: 21 }}
            >
              This device
            </Text>
            <Text
              style={{ marginTop: 2, color: tokens.color.savings, fontFamily: 'GilroyRegular', fontSize: 13, lineHeight: 17 }}
            >
              Active now
            </Text>
          </View>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Log out of this device"
            hitSlop={tokens.hitSlop.icon16}
            onPress={() => {
              hapticTap();
              setConfirmLogout(true);
            }}
          >
            <Text
              style={{ color: tokens.color.alert, fontFamily: 'GilroyBold', fontSize: 13, lineHeight: 17, letterSpacing: 0.7 }}
            >
              LOGOUT
            </Text>
          </Pressable>
        </View>

        <AccountSectionHeader title="OTHER LOGGED IN DEVICES" topGap={28} />
        {/* F-090 — this was the app's only bare-sentence empty state: "No other logged in devices"
            in body grey, then 1,500 px of nothing. Every other one (past orders, reorder, empty
            cart, no search results) gets art, a headline and a supporting line, at these exact
            token sizes. No CTA: there is nothing to do here, and inventing one would be a control
            with no destination. */}
        <View
          style={{
            alignItems: 'center',
            paddingHorizontal: tokens.space.screenHorizontal,
            paddingVertical: tokens.space.bannerTop,
            backgroundColor: tokens.color.surface,
          }}
        >
          <EmptyDevicesArt />
          <Text
            style={{
              marginTop: tokens.space.stateGap,
              color: tokens.color.inkMax,
              fontFamily: 'GilroyBold',
              fontSize: tokens.type.emptyStateTitle.size,
              lineHeight: tokens.type.emptyStateTitle.lh,
              textAlign: 'center',
            }}
          >
            You’re only signed in here
          </Text>
          <Text
            style={{
              marginTop: tokens.space.stateGap,
              color: tokens.color.inkMuted,
              fontFamily: 'GilroyRegular',
              fontSize: tokens.type.subtitle.size,
              lineHeight: tokens.type.subtitle.lh,
              textAlign: 'center',
            }}
          >
            Sign in on another device and it will show up in this list.
          </Text>
        </View>
      </ScrollView>

      <AccountDialog
        visible={confirmLogout}
        title="Log out of this device?"
        message="This resets the local profile, saved addresses, preferences, recent searches, membership status, cart and order history on this device. It does not delete your account, and you can sign in again."
        confirmLabel="Log out"
        cancelLabel="Cancel"
        // Logging out wipes the same local state `Delete local account data` warns about, so it
        // gets the same hierarchy: Cancel filled, Log out outlined in the negative role. Without
        // this the amber fill — the Add-to-cart fill — was the one that ends the session.
        destructive
        confirmAccessibilityLabel="Log out of this device"
        confirmAccessibilityHint="Clears this device's local profile, addresses, cart and order history"
        onConfirm={logout}
        onCancel={() => setConfirmLogout(false)}
      />
    </View>
  );
}
