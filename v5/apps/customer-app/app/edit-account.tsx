import { useEffect, useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  Text,
  View,
} from 'react-native';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { AccountButton } from '../src/components/account/account-button';
import { AccountDialog } from '../src/components/account/account-dialog';
import { AccountHeader } from '../src/components/account/account-header';
import { ProfileField } from '../src/components/account/profile-field';
import {
  getProfileChangeConfirmation,
  isProfileUpdateAllowed,
  normaliseMobileNumber,
  type ProfileFieldName,
} from '../src/features/account/profile';
import { useProfile } from '../src/store/profile';
import { tokens } from '../src/theme/tokens';

const FIELD_COPY: Record<ProfileFieldName, string> = {
  name: 'Name',
  email: 'Email',
  mobile: 'Mobile Number',
};

/**
 * F-087 — only Email can legitimately be empty (`DEFAULT_PROFILE.email` is ''), and only Email was
 * rendering as a blank outlined box. Name and mobile are always populated, so neither needs one.
 */
const FIELD_PLACEHOLDER: Partial<Record<ProfileFieldName, string>> = {
  email: 'Add your email',
};

const SUCCESS_COPY: Record<Exclude<ProfileFieldName, 'mobile'>, string> = {
  name: 'Name updated.',
  email: 'An email has been sent to your email for verification.',
};

/**
 * F-097 — leaving the OTP step used to discard the pending number in silence, dropping the user
 * back here on the old one with nothing said. Both outcomes now announce themselves.
 */
const RETURN_COPY: Record<string, string> = {
  mobile: 'Mobile number updated',
  'mobile-cancelled': 'Mobile number unchanged',
};

export default function EditAccountScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { updated } = useLocalSearchParams<{ updated?: string }>();
  const profile = useProfile();
  const [editing, setEditing] = useState<ProfileFieldName | null>(null);
  const [draft, setDraft] = useState('');
  const [confirming, setConfirming] = useState(false);
  const [notice, setNotice] = useState(updated ? (RETURN_COPY[updated] ?? '') : '');

  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setNotice(''), 2800);
    return () => clearTimeout(timer);
  }, [notice]);

  const currentValue = editing ? profile[editing] : '';
  const canUpdate =
    editing !== null && isProfileUpdateAllowed(editing, currentValue, draft);

  const beginEdit = (field: ProfileFieldName) => {
    setEditing(field);
    setDraft(profile[field]);
    setNotice('');
  };

  const cancelEdit = () => {
    setEditing(null);
    setDraft('');
    setConfirming(false);
  };

  const applyUpdate = () => {
    if (!editing || !canUpdate) return;

    if (editing === 'mobile') {
      profile.beginMobileUpdate(draft);
      cancelEdit();
      router.push('/profile-otp');
      return;
    }

    profile.updateField(editing, draft);
    setNotice(SUCCESS_COPY[editing]);
    cancelEdit();
  };

  const requestUpdate = () => {
    if (!editing || !canUpdate) return;
    if (profile[editing] && getProfileChangeConfirmation(editing, profile[editing])) {
      setConfirming(true);
    }
    else applyUpdate();
  };

  const confirmation = editing
    ? getProfileChangeConfirmation(editing, profile[editing])
    : undefined;

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.surface }}>
      <AccountHeader title="Edit Account" />
      <KeyboardAvoidingView
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        style={{ flex: 1 }}
      >
        <ScrollView
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{ paddingHorizontal: 16, paddingTop: 32, paddingBottom: insets.bottom + 32 }}
        >
          {(['name', 'email', 'mobile'] as const).map((field, index) => (
            <View key={field} style={{ marginTop: index === 0 ? 0 : 32 }}>
              <ProfileField
                label={FIELD_COPY[field]}
                value={editing === field ? draft : profile[field]}
                editing={editing === field}
                placeholder={FIELD_PLACEHOLDER[field]}
                keyboardType={
                  field === 'mobile' ? 'number-pad' : field === 'email' ? 'email-address' : 'default'
                }
                autoCapitalize={field === 'email' ? 'none' : 'words'}
                maxLength={field === 'mobile' ? 10 : undefined}
                onEdit={() => beginEdit(field)}
                onChangeText={(value) =>
                  setDraft(field === 'mobile' ? normaliseMobileNumber(value) : value)
                }
              />
              {editing === field ? (
                <View style={{ flexDirection: 'row', gap: 12, marginTop: 16 }}>
                  <AccountButton
                    label="Update"
                    disabled={!canUpdate}
                    onPress={requestUpdate}
                    style={{ flex: 1 }}
                  />
                  <AccountButton
                    label="Cancel"
                    variant="secondary"
                    onPress={cancelEdit}
                    style={{ flex: 1 }}
                  />
                </View>
              ) : null}
            </View>
          ))}
        </ScrollView>
      </KeyboardAvoidingView>

      {notice ? (
        <View
          accessibilityLiveRegion="polite"
          style={{
            position: 'absolute',
            left: 16,
            right: 16,
            bottom: insets.bottom + 16,
            borderRadius: 12,
            paddingHorizontal: 16,
            paddingVertical: 14,
            backgroundColor: '#02060C',
          }}
        >
          <Text
            style={{ color: tokens.color.surface, fontFamily: 'GilroyMedium', fontSize: 14, lineHeight: 18 }}
          >
            {notice}
          </Text>
        </View>
      ) : null}

      <AccountDialog
        visible={confirming && confirmation !== undefined}
        title={confirmation?.title ?? ''}
        message={confirmation?.message ?? ''}
        // The third confirmation in the app, and the one with the strongest irreversibility claim
        // in its own copy ("not able to reuse … for the next 6 months"). It promoted `Yes` in the
        // primary fill until now; the safe answer is the filled one here too.
        destructive
        onConfirm={() => {
          setConfirming(false);
          applyUpdate();
        }}
        onCancel={() => setConfirming(false)}
      />
    </View>
  );
}
