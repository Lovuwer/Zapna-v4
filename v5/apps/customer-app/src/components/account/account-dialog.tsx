import { Modal, Pressable, Text, View } from 'react-native';

import { tokens } from '../../theme/tokens';
import { AccountButton } from './account-button';

interface AccountDialogProps {
  visible: boolean;
  title: string;
  message?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  destructive?: boolean;
  confirmAccessibilityLabel?: string;
  confirmAccessibilityHint?: string;
  onConfirm: () => void;
  onCancel: () => void;
}

export function AccountDialog({
  visible,
  title,
  message,
  confirmLabel = 'Yes',
  cancelLabel = 'No',
  destructive = false,
  confirmAccessibilityLabel,
  confirmAccessibilityHint,
  onConfirm,
  onCancel,
}: AccountDialogProps) {
  return (
    <Modal
      animationType="fade"
      transparent
      visible={visible}
      statusBarTranslucent
      // F-082 — without its sibling the OS paints the gesture/nav bar solid black under every
      // modal, so a translucent scrim ends in a hard black band the app never asked for.
      navigationBarTranslucent
      onRequestClose={onCancel}
    >
      <View
        style={{
          flex: 1,
          justifyContent: 'center',
          padding: 16,
          backgroundColor: 'rgba(2, 6, 12, 0.60)',
        }}
      >
        <Pressable
          accessible={false}
          importantForAccessibility="no"
          onPress={onCancel}
          style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 }}
        />
        <View
          accessibilityViewIsModal
          style={{
            padding: 24,
            borderRadius: 24,
            borderWidth: 1,
            borderColor: 'rgba(2, 6, 12, 0.15)',
            backgroundColor: tokens.color.surface,
            shadowColor: '#02060C',
            shadowOpacity: 0.22,
            shadowRadius: 24,
            shadowOffset: { width: 0, height: 10 },
            elevation: 14,
          }}
        >
          <Text
            style={{
              color: tokens.color.inkMax,
              fontFamily: 'GilroyBold',
              fontSize: 20,
              lineHeight: 24,
              letterSpacing: -0.4,
              includeFontPadding: false,
            }}
          >
            {title}
          </Text>
          {message ? (
            <Text
              style={{
                marginTop: 12,
                color: tokens.color.ink,
                fontFamily: 'GilroyMedium',
                fontSize: 14,
                lineHeight: 18,
                includeFontPadding: false,
              }}
            >
              {message}
          </Text>
          ) : null}
          <View style={{ flexDirection: 'row', gap: 16, marginTop: 24 }}>
            <AccountButton
              label={cancelLabel}
              onPress={onCancel}
              variant={destructive ? 'primary' : 'secondary'}
              style={{ flex: 1 }}
            />
            <AccountButton
              label={confirmLabel}
              accessibilityLabel={confirmAccessibilityLabel}
              accessibilityHint={confirmAccessibilityHint}
              onPress={onConfirm}
              variant={destructive ? 'destructive' : 'primary'}
              style={{ flex: 1 }}
            />
          </View>
        </View>
      </View>
    </Modal>
  );
}
