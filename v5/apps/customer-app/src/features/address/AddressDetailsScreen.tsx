import {
  useCallback,
  useMemo,
  useState,
  type ComponentProps,
  type ReactNode,
} from 'react';
import {
  Alert,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
  type KeyboardTypeOptions,
} from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { StatusBar } from 'expo-status-bar';
import { Image } from 'expo-image';
import MapView, { PROVIDER_GOOGLE } from 'react-native-maps';
import * as Contacts from 'expo-contacts';
import { Directory, File, Paths } from 'expo-file-system';
import * as ImagePicker from 'expo-image-picker';
import { useRouter, type Href } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import Animated, {
  FadeIn,
  FadeInDown,
  FadeOut,
  LinearTransition,
  useReducedMotion,
} from 'react-native-reanimated';
import Svg, { Circle, Line, Path, Rect } from 'react-native-svg';

import { SEED_ADDRESSES } from '../../api/fixtures/onboarding';
import {
  confirmCustomerAddress,
  customerLocationSafeFailureCode,
} from '../../api/customer-location';
import type { AddressType } from '../../lib/addressBook';
import { hapticConfirm, hapticSelect, hapticTap } from '../../lib/haptics';
import { useAddresses } from '../../store/addresses';
import { dlsFonts, tokens } from '../../theme/tokens';
import {
  addressDetailsAreValid,
  normalizeIndianPhone,
  toAddressInput,
  validateAddressDetails,
  type AddressDetailsDraft,
  type AddressDetailsErrors,
  type AddressDetailsField,
} from './addressDetails';

interface AddressDetailsScreenProps {
  placeName: string;
  area: string;
  fullAddress?: string;
  addressLine1?: string;
  addressLine2?: string;
  city?: string;
  state?: string;
  postalCode?: string;
  providerPlaceId?: string;
  lat: number;
  lng: number;
  mode?: 'new' | 'confirm';
  from?: string;
}

type IoniconName = ComponentProps<typeof Ionicons>['name'];

/**
 * F-023: three vocabularies for two concepts — the selector said `House`/`Office`, the
 * `Save address as` field directly under it was pre-filled `Home`, and the saved row on
 * the previous screen was labelled `Home` too. The user-facing word is now `Home`/`Work`
 * everywhere. The stored keys stay `house`/`office`: they are persisted (`zapna-addresses`)
 * and renaming them would orphan every address already in the book for no visible gain.
 * `other` loses the `navigate` glyph for the same reason F-018 took it off the saved row.
 */
const TYPE_OPTIONS: {
  value: AddressType;
  label: string;
  icon: IoniconName;
}[] = [
  { value: 'house', label: 'Home', icon: 'home-outline' },
  { value: 'office', label: 'Work', icon: 'briefcase-outline' },
  { value: 'other', label: 'Other', icon: 'location-outline' },
];

function SectionTitle({
  children,
  badge,
}: {
  children: ReactNode;
  badge?: string;
}) {
  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: tokens.space.stateGap,
        marginBottom: tokens.space.addressFormTitleGap,
        marginLeft: tokens.size.hairline * 2,
      }}
    >
      <Text
        style={{
          color: tokens.color.inkMax,
          fontFamily: dlsFonts.bold,
          fontSize: tokens.type.addressFormSection.size,
          lineHeight: tokens.type.addressFormSection.lh,
          letterSpacing: tokens.type.addressFormSection.ls,
        }}
      >
        {children}
      </Text>
      {badge ? (
        <View
          style={{
            borderRadius: tokens.radius.addressFormCheckbox,
            backgroundColor: tokens.color.primary,
            paddingHorizontal: tokens.space.stateGap / 2,
            paddingVertical: tokens.size.hairline * 2,
          }}
        >
          <Text
            style={{
              color: tokens.color.onPrimary,
              fontFamily: dlsFonts.bold,
              fontSize: tokens.type.addressFormBadge.size,
              lineHeight: tokens.type.addressFormBadge.lh,
            }}
          >
            {badge}
          </Text>
        </View>
      ) : null}
    </View>
  );
}

interface OutlinedFieldProps {
  testID?: string;
  label: string;
  value: string;
  onChangeText: (value: string) => void;
  error?: string;
  required?: boolean;
  editable?: boolean;
  keyboardType?: KeyboardTypeOptions;
  returnKeyType?: 'next' | 'done';
  multiline?: boolean;
  maxLength?: number;
  height?: number;
  trailing?: ReactNode;
}

function OutlinedField({
  testID,
  label,
  value,
  onChangeText,
  error,
  required,
  editable = true,
  keyboardType = 'default',
  returnKeyType = 'next',
  multiline = false,
  maxLength = keyboardType === 'phone-pad' ? 10 : 120,
  height = tokens.size.addressFormField,
  trailing,
}: OutlinedFieldProps) {
  const [focused, setFocused] = useState(false);
  const floats = focused || value.length > 0;
  const placeholder = `${label}${required ? ' *' : ''}`;

  return (
    <View>
      <View
        style={{
          height,
          borderWidth: tokens.size.hairline,
          borderColor: error ? tokens.color.alert : tokens.color.hairline,
          borderRadius: tokens.radius.addressFormField,
          backgroundColor: tokens.color.surface,
          justifyContent: 'center',
          paddingLeft: tokens.space.addressFormCardInset + 3,
          paddingRight: trailing
            ? tokens.space.addressFormCardInset
            : tokens.space.addressFormCardInset + 3,
        }}
      >
        {floats ? (
          <View
            pointerEvents="none"
            style={{
              position: 'absolute',
              left: tokens.space.addressFormCardInset - 1,
              top: -tokens.space.stateGap,
              paddingHorizontal: tokens.space.stateGap / 2,
              backgroundColor: tokens.color.surface,
              zIndex: 2,
            }}
          >
            <Text
              style={{
                color: error ? tokens.color.alert : tokens.color.inkMuted,
                fontFamily: dlsFonts.regular,
                fontSize: tokens.type.addressFormFloating.size,
                lineHeight: tokens.type.addressFormFloating.lh,
              }}
            >
              {placeholder}
            </Text>
          </View>
        ) : null}
        <View
          style={{
            flexDirection: 'row',
            alignItems: multiline ? 'stretch' : 'center',
            flex: 1,
          }}
        >
          <TextInput
            testID={testID}
            accessibilityLabel={label}
            value={value}
            onChangeText={onChangeText}
            placeholder={floats ? undefined : placeholder}
            placeholderTextColor={tokens.color.inkMuted}
            editable={editable}
            keyboardType={keyboardType}
            returnKeyType={returnKeyType}
            multiline={multiline}
            maxLength={maxLength}
            onFocus={() => setFocused(true)}
            onBlur={() => setFocused(false)}
            selectionColor={tokens.color.primary}
            style={{
              flex: 1,
              // F-024: a disabled field painted its *value* in the same grey as unfilled
              // hint text, so the one field the user cannot supply was also the one that
              // read as empty. Grey means "nothing here", not "you cannot edit this".
              color:
                editable || value.length > 0
                  ? tokens.color.inkMax
                  : tokens.color.hint,
              fontFamily: dlsFonts.medium,
              fontSize: tokens.type.addressFormBody.size,
              lineHeight: tokens.type.addressFormBody.lh,
              padding: 0,
              paddingTop: multiline
                ? floats
                  ? tokens.space.addressFormCardInset + 3
                  : tokens.space.addressFormCardInset
                : floats
                  ? tokens.space.stateGap / 2
                  : 0,
              textAlignVertical: multiline ? 'top' : 'center',
            }}
          />
          {trailing}
        </View>
      </View>
      {error ? (
        <Text
          accessibilityRole="alert"
          style={{
            color: tokens.color.alert,
            fontFamily: dlsFonts.medium,
            fontSize: tokens.type.addressFormFloating.size,
            lineHeight: tokens.type.addressFormFloating.lh,
            marginTop: tokens.space.stateGap / 2,
            marginLeft: tokens.space.stateGap,
          }}
        >
          {error}
        </Text>
      ) : null}
    </View>
  );
}

function ContactBookGlyph({ onPress }: { onPress: () => void }) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel="Choose receiver from contacts"
      onPress={onPress}
      hitSlop={tokens.hitSlop.icon20}
      style={{
        width: tokens.size.iconLg,
        height: tokens.size.iconLg,
        alignItems: 'center',
        justifyContent: 'center',
      }}
    >
      <Svg
        width={tokens.size.iconMd}
        height={tokens.size.iconMd}
        viewBox="0 0 20 20"
      >
        <Line x1="1" y1="6" x2="4" y2="6" stroke={tokens.color.inkMuted} strokeWidth="1.5" />
        <Line x1="1" y1="10" x2="4" y2="10" stroke={tokens.color.inkMuted} strokeWidth="1.5" />
        <Line x1="1" y1="14" x2="4" y2="14" stroke={tokens.color.inkMuted} strokeWidth="1.5" />
        <Rect
          x="4"
          y="2"
          width="14"
          height="16"
          rx="3"
          fill="none"
          stroke={tokens.color.inkMuted}
          strokeWidth="1.5"
        />
        <Circle
          cx="11"
          cy="8"
          r="2.2"
          fill="none"
          stroke={tokens.color.inkMuted}
          strokeWidth="1.4"
        />
        <Path
          d="M7.5 15c.5-2.2 1.7-3.3 3.5-3.3s3 1.1 3.5 3.3"
          fill="none"
          stroke={tokens.color.inkMuted}
          strokeWidth="1.4"
          strokeLinecap="round"
        />
      </Svg>
    </Pressable>
  );
}

function TypeSelector({
  value,
  onChange,
}: {
  value: AddressType;
  onChange: (value: AddressType) => void;
}) {
  return (
    <View
      accessibilityRole="radiogroup"
      style={{
        height: tokens.size.addressFormTypeBar,
        flexDirection: 'row',
        backgroundColor: tokens.color.grouped,
        borderRadius: tokens.radius.addressFormType,
        padding: tokens.size.hairline * 2,
      }}
    >
      {TYPE_OPTIONS.map((option) => {
        const selected = value === option.value;
        return (
          <Pressable
            key={option.value}
            accessibilityRole="radio"
            accessibilityLabel={option.label}
            accessibilityState={{ selected }}
            onPress={() => onChange(option.value)}
            android_ripple={
              selected ? tokens.ripple.onDark : tokens.ripple.onLight
            }
            style={{
              flex: 1,
              borderRadius: tokens.radius.addressFormType,
              backgroundColor: selected
                ? tokens.color.chrome
                : tokens.color.grouped,
              flexDirection: 'row',
              alignItems: 'center',
              justifyContent: 'center',
              gap: tokens.space.stateGap / 2,
              overflow: 'hidden',
            }}
          >
            <Ionicons
              name={option.icon}
              size={tokens.size.iconMd - 2}
              color={selected ? tokens.color.surface : tokens.color.inkMax}
            />
            <Text
              style={{
                color: selected ? tokens.color.surface : tokens.color.inkMax,
                fontFamily: dlsFonts.medium,
                fontSize: tokens.type.addressFormBody.size,
                lineHeight: tokens.type.addressFormBody.lh,
              }}
            >
              {option.label}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

function MapThumbnail({
  lat,
  lng,
  onPress,
}: {
  lat: number;
  lng: number;
  onPress: () => void;
}) {
  const size = tokens.size.addressFormMap;
  const width = tokens.size.addressFormMapWidth;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel="Change map location"
      onPress={onPress}
      android_ripple={tokens.ripple.onLight}
      style={{
        width,
        height: size,
        borderWidth: tokens.size.hairline,
        borderColor: tokens.color.hairline,
        borderRadius: tokens.radius.addressFormField,
        overflow: 'hidden',
        backgroundColor: tokens.color.mapBase,
      }}
    >
      <View
        accessible={false}
        importantForAccessibility="no-hide-descendants"
        pointerEvents="none"
        style={{
          position: 'absolute',
          inset: 0,
        }}
      >
        <MapView
          provider={PROVIDER_GOOGLE}
          liteMode
          scrollEnabled={false}
          zoomEnabled={false}
          rotateEnabled={false}
          pitchEnabled={false}
          toolbarEnabled={false}
          style={{ width, height: size }}
          initialRegion={{
            latitude: lat,
            longitude: lng,
            latitudeDelta: 0.004,
            longitudeDelta: 0.004,
          }}
        />
      </View>
      <Svg
        pointerEvents="none"
        width={tokens.size.iconMd}
        height={tokens.size.iconLg}
        viewBox="0 0 24 30"
        style={{
          position: 'absolute',
          left: (width - tokens.size.iconMd) / 2,
          top: tokens.space.stateGap / 2,
        }}
      >
        <Path
          d="M12 1.5a9 9 0 0 0-9 9c0 7.2 9 17.5 9 17.5s9-10.3 9-17.5a9 9 0 0 0-9-9z"
          fill={tokens.color.primary}
        />
        <Circle cx="12" cy="10.5" r="3.5" fill={tokens.color.surface} />
        <Circle cx="12" cy="28" r="1.8" fill={tokens.color.accentInk} />
      </Svg>
      <View
        pointerEvents="none"
        style={{
          position: 'absolute',
          left: 0,
          right: 0,
          bottom: tokens.space.stateGap / 2,
          alignItems: 'center',
        }}
      >
        <Text
          style={{
            color: tokens.color.accentInk,
            fontFamily: dlsFonts.bold,
            fontSize: tokens.type.addressFormSub.size,
            lineHeight: tokens.type.addressFormSub.lh,
          }}
        >
          Change
        </Text>
      </View>
    </Pressable>
  );
}

function ReceiverCard({
  useAccountDetails,
  receiverName,
  receiverPhone,
  errors,
  onToggle,
  onNameChange,
  onPhoneChange,
  onPickContact,
  reducedMotion,
}: {
  useAccountDetails: boolean;
  receiverName: string;
  receiverPhone: string;
  errors: AddressDetailsErrors;
  onToggle: () => void;
  onNameChange: (value: string) => void;
  onPhoneChange: (value: string) => void;
  onPickContact: () => void;
  reducedMotion: boolean;
}) {
  return (
    <Animated.View
      layout={
        reducedMotion
          ? undefined
          : LinearTransition.duration(180)
      }
      style={{
        borderRadius: tokens.radius.addressFormCard,
        backgroundColor: tokens.color.surface,
        overflow: 'hidden',
      }}
    >
      <Pressable
        accessibilityRole="checkbox"
        accessibilityLabel="Use my account details"
        accessibilityState={{ checked: useAccountDetails }}
        onPress={onToggle}
        android_ripple={tokens.ripple.onLight}
        style={{
          minHeight: useAccountDetails
            ? tokens.size.addressFormAccountCard
            : tokens.size.addressFormCheckRow,
          paddingHorizontal: tokens.space.addressFormCardInset + 5,
          paddingTop: useAccountDetails ? 14 : 0,
          paddingBottom: useAccountDetails ? 6 : 0,
          flexDirection: 'row',
          alignItems: useAccountDetails ? 'flex-start' : 'center',
          gap: tokens.space.addressFormAccountGap,
          backgroundColor: useAccountDetails
            ? tokens.color.surface
            : tokens.color.grouped,
          borderBottomWidth: useAccountDetails
            ? 0
            : tokens.size.hairline,
          borderBottomColor: tokens.color.divider,
        }}
      >
        <View
          style={{
            width: tokens.size.addressFormCheckbox,
            height: tokens.size.addressFormCheckbox,
            borderRadius: tokens.radius.addressFormCheckbox,
            marginTop: useAccountDetails ? -tokens.size.hairline : 0,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: useAccountDetails
              ? tokens.color.primary
              : tokens.color.surface,
            borderWidth: tokens.size.hairline,
            borderColor: useAccountDetails
              ? tokens.color.primary
              : tokens.color.inkMuted,
            transform: [
              { translateY: useAccountDetails ? 0 : 2 },
            ],
          }}
        >
          {useAccountDetails ? (
            <Ionicons
              name="checkmark"
              size={tokens.size.iconSm - 2}
              color={tokens.color.onPrimary}
            />
          ) : null}
        </View>
        <View
          style={{
            flex: 1,
            transform: [
              { translateY: useAccountDetails ? 0 : 2 },
            ],
          }}
        >
          <Text
            style={{
              color: tokens.color.inkMax,
              fontFamily: useAccountDetails
                ? dlsFonts.semibold
                : dlsFonts.regular,
              fontSize: tokens.type.addressFormAccount.size,
              lineHeight: tokens.type.addressFormAccount.lh,
            }}
          >
            Use my account details
          </Text>
          {useAccountDetails ? (
            <Animated.Text
              entering={reducedMotion ? undefined : FadeIn.duration(150)}
              exiting={reducedMotion ? undefined : FadeOut.duration(90)}
              numberOfLines={1}
              style={{
                color: tokens.color.inkMuted,
                fontFamily: dlsFonts.regular,
                fontSize: tokens.type.addressFormSub.size,
                lineHeight: tokens.type.addressFormSub.lh,
                marginTop: tokens.space.stateGap / 4,
                marginLeft: tokens.space.stateGap / 2,
              }}
            >
              {receiverName} , {receiverPhone}
            </Animated.Text>
          ) : null}
        </View>
      </Pressable>

      {!useAccountDetails ? (
        <Animated.View
          entering={reducedMotion ? undefined : FadeIn.duration(140)}
          exiting={reducedMotion ? undefined : FadeOut.duration(90)}
          style={{
            paddingHorizontal: tokens.space.addressFormCardInset,
            paddingTop: tokens.space.addressFormReceiverFieldsTop,
            paddingBottom: tokens.space.addressFormCardInset,
            gap: tokens.space.addressFormFieldGap,
          }}
        >
          <OutlinedField
            testID="golden-customer-address-receiver-name"
            label="Receiver name"
            required
            value={receiverName}
            onChangeText={onNameChange}
            error={errors.receiverName}
          />
          <OutlinedField
            testID="golden-customer-address-receiver-phone"
            label="Receiver’s number"
            required
            keyboardType="phone-pad"
            value={receiverPhone}
            onChangeText={onPhoneChange}
            error={errors.receiverPhone}
            trailing={<ContactBookGlyph onPress={onPickContact} />}
          />
        </Animated.View>
      ) : null}
    </Animated.View>
  );
}

export function AddressDetailsScreen({
  placeName,
  area,
  fullAddress,
  addressLine1,
  addressLine2,
  city,
  state,
  postalCode,
  providerPlaceId,
  lat,
  lng,
  mode = 'new',
  from,
}: AddressDetailsScreenProps) {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const reducedMotion = useReducedMotion();
  const add = useAddresses((state) => state.add);
  const update = useAddresses((state) => state.update);
  const selectedId = useAddresses((state) => state.selectedId);
  const selectedAddress = useAddresses((state) =>
    state.addresses.find((address) => address.id === state.selectedId)
  );
  const account = SEED_ADDRESSES[0];

  const initialDraft = useMemo<AddressDetailsDraft>(
    () => ({
      type:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.type
          : 'other',
      receiverName:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.receiverName
          : '',
      receiverPhone:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.receiverPhone
          : '',
      building:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.building
          : '',
      street:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.street ?? ''
          : '',
      area: fullAddress || area,
      saveAs:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.saveAs
          : '',
      instructions:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.instructions ?? ''
          : '',
      landmarkPhotoUris:
        mode === 'confirm' && selectedAddress
          ? selectedAddress.landmarkPhotoUris ?? []
          : [],
      lat,
      lng,
    }),
    [area, fullAddress, lat, lng, mode, selectedAddress]
  );

  const [draft, setDraft] = useState(initialDraft);
  // F-022: the box opened unchecked above two fields already holding the account's own
  // name and number, so it was lying about the form directly beneath it — and inviting the
  // user to skim past the number a rider calls. Tick it when it is in fact true.
  const [useAccountDetails, setUseAccountDetails] = useState(
    () =>
      initialDraft.receiverName === account.receiverName &&
      initialDraft.receiverPhone === account.receiverPhone
  );
  const [errors, setErrors] = useState<AddressDetailsErrors>({});
  const [showInstructions, setShowInstructions] = useState(
    Boolean(initialDraft.instructions)
  );
  const [saving, setSaving] = useState(false);
  const photoUris = draft.landmarkPhotoUris;

  const setField = useCallback(
    (field: keyof AddressDetailsDraft, value: string | AddressType) => {
      setDraft((current) => ({ ...current, [field]: value }));
      if (field in errors) {
        setErrors((current) => {
          const next = { ...current };
          delete next[field as AddressDetailsField];
          return next;
        });
      }
    },
    [errors]
  );

  const chooseType = useCallback((type: AddressType) => {
    hapticSelect();
    setDraft((current) => ({ ...current, type }));
  }, []);

  const toggleAccountDetails = useCallback(() => {
    hapticTap();
    setUseAccountDetails((current) => {
      const next = !current;
      setDraft((value) => ({
        ...value,
        receiverName: next ? account.receiverName : '',
        receiverPhone: next ? account.receiverPhone : '',
      }));
      return next;
    });
  }, [account]);

  const pickContact = useCallback(async () => {
    hapticTap();
    try {
      const permission = await Contacts.requestPermissionsAsync();
      if (!permission.granted) {
        Alert.alert(
          'Contacts access is off',
          'Allow contact access to choose a receiver from your phone.'
        );
        return;
      }

      const contact = await Contacts.presentContactPickerAsync();
      if (!contact) return;
      const phone = contact.phoneNumbers?.find((entry) => entry.number)?.number;
      const name =
        contact.name ||
        [contact.firstName, contact.lastName].filter(Boolean).join(' ');

      setUseAccountDetails(false);
      if (name) setField('receiverName', name);
      if (phone) {
        setField('receiverPhone', normalizeIndianPhone(phone));
      }
    } catch {
      Alert.alert(
        'Couldn’t open contacts',
        'Please enter the receiver details manually.'
      );
    }
  }, [setField]);

  const takeLandmarkPhoto = useCallback(async () => {
    hapticTap();
    if (photoUris.length >= 3) return;
    try {
      const permission = await ImagePicker.requestCameraPermissionsAsync();
      if (!permission.granted) {
        Alert.alert(
          'Camera access is off',
          'Allow camera access to add a landmark or entry photo.'
        );
        return;
      }

      const result = await ImagePicker.launchCameraAsync({
        mediaTypes: ['images'],
        cameraType: ImagePicker.CameraType.back,
        quality: 0.8,
      });
      if (result.canceled || !result.assets[0]?.uri) return;

      const source = new File(result.assets[0].uri);
      const photoDirectory = new Directory(Paths.document, 'landmark-photos');
      photoDirectory.create({ intermediates: true, idempotent: true });
      const sourceExtension = Paths.extname(source.uri).toLowerCase();
      const extension = /^\.[a-z0-9]{2,5}$/.test(sourceExtension)
        ? sourceExtension
        : '.jpg';
      const destination = new File(
        photoDirectory,
        `landmark-${Date.now()}-${photoUris.length}${extension}`
      );
      source.copy(destination);
      setDraft((current) => ({
        ...current,
        landmarkPhotoUris: [...current.landmarkPhotoUris, destination.uri].slice(
          0,
          3
        ),
      }));
    } catch {
      Alert.alert(
        'Couldn’t open the camera',
        'Try again, or continue without a landmark photo.'
      );
    }
  }, [photoUris.length]);

  const save = useCallback(async () => {
    if (saving) return;
    const nextErrors = validateAddressDetails(draft);
    setErrors(nextErrors);
    if (Object.keys(nextErrors).length > 0) return;

    setSaving(true);
    let confirmation;
    try {
      confirmation = await confirmCustomerAddress({
        label: draft.saveAs.trim(),
        addressLine1: [
          draft.building.trim(),
          draft.street.trim(),
          addressLine1?.trim(),
        ]
          .filter(Boolean)
          .join(', '),
        ...(addressLine2?.trim()
          ? { addressLine2: addressLine2.trim() }
          : {}),
        city: city?.trim() ?? '',
        state: state?.trim() ?? '',
        postalCode: postalCode?.trim() ?? '',
        latitude: draft.lat,
        longitude: draft.lng,
      });
    } catch (error) {
      setSaving(false);
      const safeFailureCode = customerLocationSafeFailureCode(error);
      console.warn(
        `[zapna-safe] customer-address-save ${safeFailureCode}`,
      );
      Alert.alert(
        'Couldn’t save this address',
        `Check your connection and try again. Reference: ${safeFailureCode}.`,
      );
      return;
    }
    if (!confirmation.serviceable) {
      setSaving(false);
      Alert.alert(
        'Outside the delivery area',
        'Move the pin to a serviceable address for this pilot supermarket.',
      );
      return;
    }

    const input = {
      ...toAddressInput(draft),
      ...(providerPlaceId ? { providerPlaceId } : {}),
      serverAddressId: confirmation.addressId,
      addressVersion: confirmation.addressVersion,
      serviceabilityDecisionId: confirmation.decisionId,
      serviceabilityVersion: confirmation.serviceabilityVersion,
      storeId: confirmation.storeId,
      outletId: confirmation.outletId,
      serviceable: confirmation.serviceable,
    };
    if (mode === 'confirm' && selectedId) update(selectedId, input);
    else add(input);
    hapticConfirm();

    if (from === 'cart') {
      router.dismissTo('/cart?addressReady=1' as Href);
    } else if (from === 'home') {
      router.dismissAll();
    } else {
      router.replace('/onboarding/notifications');
    }
  }, [
    add,
    addressLine1,
    addressLine2,
    city,
    draft,
    from,
    mode,
    postalCode,
    providerPlaceId,
    router,
    saving,
    selectedId,
    state,
    update,
  ]);

  const canSave = addressDetailsAreValid(draft);
  const showErrorSummary = Object.keys(errors).length > 0;
  const enter = FadeInDown.duration(reducedMotion ? 1 : 220);

  return (
    <KeyboardAvoidingView
      testID="golden-customer-address-form"
      // F-030: with `height`, Android's edge-to-edge window is compensated twice — it is
      // already resized for the IME — and the container came back ~73 dp short after the
      // keyboard hid, slicing the save button in half with no scroll extent to reach it.
      // Android needs no avoidance here; the ScrollView already handles the IME.
      behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      style={{ flex: 1, backgroundColor: tokens.color.grouped }}
    >
      <StatusBar style="dark" />
      <View
        style={{
          paddingTop: insets.top,
          backgroundColor: tokens.color.surface,
        }}
      >
        <View
          style={{
            height: tokens.size.addressFormHeader,
            paddingHorizontal: tokens.space.addressFormHeaderInset,
            flexDirection: 'row',
            alignItems: 'center',
            gap: tokens.space.addressFormHeaderGap,
          }}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Go back"
            onPress={() => {
              hapticTap();
              router.back();
            }}
            hitSlop={tokens.hitSlop.icon20}
            style={{
              width: tokens.size.iconLg,
              height: tokens.size.accountHeaderControl,
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <Ionicons
              name="arrow-back"
              size={tokens.size.iconLg}
              color={tokens.color.inkMax}
            />
          </Pressable>
          <Text
            numberOfLines={1}
            style={{
              flex: 1,
              color: tokens.color.inkMax,
              fontFamily: dlsFonts.bold,
              fontSize: tokens.type.addressFormHeader.size,
              lineHeight: tokens.type.addressFormHeader.lh,
            }}
          >
            {placeName}
            <Text
              style={{
                color: tokens.color.inkMuted,
                fontFamily: dlsFonts.regular,
                fontSize: tokens.type.addressFormHeaderArea.size,
                lineHeight: tokens.type.addressFormHeaderArea.lh,
              }}
            >
              {' | '}
              {area}
            </Text>
          </Text>
        </View>
      </View>

      <ScrollView
        keyboardShouldPersistTaps="handled"
        keyboardDismissMode="on-drag"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{
          paddingHorizontal: tokens.space.addressFormInset,
          paddingTop: tokens.space.addressFormTop,
          paddingBottom: insets.bottom + tokens.space.addressFormBottom,
        }}
      >
        <Animated.View entering={enter}>
          <SectionTitle>Receiver Details</SectionTitle>
          <ReceiverCard
            useAccountDetails={useAccountDetails}
            receiverName={draft.receiverName}
            receiverPhone={draft.receiverPhone}
            errors={errors}
            onToggle={toggleAccountDetails}
            onNameChange={(value) => setField('receiverName', value)}
            onPhoneChange={(value) =>
              setField('receiverPhone', normalizeIndianPhone(value))
            }
            onPickContact={() => {
              void pickContact();
            }}
            reducedMotion={reducedMotion}
          />
        </Animated.View>

        <Animated.View
          entering={enter.delay(reducedMotion ? 0 : 45)}
          style={{ marginTop: tokens.space.addressFormSectionGap }}
        >
          <SectionTitle>Location Details</SectionTitle>
          <View
            style={{
              borderRadius: tokens.radius.addressFormCard,
              backgroundColor: tokens.color.surface,
              paddingHorizontal: tokens.space.addressFormCardInset,
              paddingTop: tokens.space.addressFormHeaderInset,
              paddingBottom: tokens.space.addressFormCardInset - 1,
            }}
          >
            <TypeSelector value={draft.type} onChange={chooseType} />
            <View
              style={{
                marginTop: tokens.space.addressFormTypeGap,
                gap: tokens.space.addressFormFieldGap,
              }}
            >
              <OutlinedField
                testID="golden-customer-address-building"
                label="Building / Floor"
                required
                value={draft.building}
                onChangeText={(value) => setField('building', value)}
                error={errors.building}
              />
              <OutlinedField
                label="Street (Recommended)"
                value={draft.street}
                onChangeText={(value) => setField('street', value)}
              />
              <View
                style={{
                  flexDirection: 'row',
                  gap: tokens.space.stateGap,
                  alignItems: 'flex-start',
                }}
              >
                <View style={{ flex: 1 }}>
                  {/* F-024: no asterisk — this is derived from the map pin, not something
                      the user can fail to supply. `validateAddressDetails` still requires
                      it; what goes is the demand made of a reader who cannot act on it. */}
                  <OutlinedField
                    label="Area / Locality"
                    value={draft.area}
                    onChangeText={(value) => setField('area', value)}
                    error={errors.area}
                    editable={false}
                    multiline
                    height={tokens.size.addressFormAreaField}
                  />
                </View>
                <MapThumbnail
                  lat={draft.lat}
                  lng={draft.lng}
                  onPress={() => {
                    hapticTap();
                    router.back();
                  }}
                />
              </View>
              <OutlinedField
                testID="golden-customer-address-save-as"
                label="Save address as"
                required
                returnKeyType="done"
                value={draft.saveAs}
                onChangeText={(value) => setField('saveAs', value)}
                error={errors.saveAs}
              />
            </View>
          </View>
        </Animated.View>

        <Animated.View
          entering={enter.delay(reducedMotion ? 0 : 90)}
          style={{ marginTop: tokens.space.addressFormSectionGap }}
        >
          <SectionTitle badge="NEW">
            Landmark/Entry Photo (optional)
          </SectionTitle>
          <View
            style={{
              height: tokens.size.addressFormPhoto,
              borderRadius: tokens.radius.addressFormCard,
              backgroundColor: tokens.color.surface,
              paddingLeft: tokens.space.addressFormPhotoTextInset,
              paddingRight: tokens.space.stateGap,
              flexDirection: 'row',
              alignItems: 'center',
              gap: tokens.space.stateGap,
            }}
          >
            <Text
              style={{
                flex: 1,
                color: tokens.color.inkMuted,
                fontFamily: dlsFonts.regular,
                fontSize: tokens.type.addressFormDescription.size,
                lineHeight: tokens.type.addressFormDescription.lh,
              }}
            >
              Add photos to help us deliver faster, without any extra calls
              (max 3 photos allowed)
            </Text>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Add landmark photo"
              accessibilityState={{ disabled: photoUris.length >= 3 }}
              disabled={photoUris.length >= 3}
              onPress={() => {
                void takeLandmarkPhoto();
              }}
              style={{
                width: tokens.size.addressFormPhotoAction,
                height: tokens.size.addressFormPhotoAction,
                borderRadius: tokens.radius.addressFormField,
                borderWidth: tokens.size.hairline,
                borderStyle: 'dashed',
                borderColor: tokens.color.accentInk,
                alignItems: 'center',
                justifyContent: 'center',
                opacity:
                  photoUris.length >= 3
                    ? tokens.opacity.disabled
                    : tokens.opacity.skeletonMax,
                overflow: 'hidden',
              }}
            >
              {photoUris.length ? (
                <Image
                  source={{ uri: photoUris[photoUris.length - 1] }}
                  contentFit="cover"
                  style={{ width: '100%', height: '100%' }}
                />
              ) : (
                <>
                  <Ionicons
                    name="camera-outline"
                    size={tokens.size.iconLg}
                    color={tokens.color.accentInk}
                  />
                  <Ionicons
                    name="add"
                    size={tokens.type.addressFormBody.size}
                    color={tokens.color.accentInk}
                    style={{
                      position: 'absolute',
                      right: tokens.space.stateGap,
                      top: tokens.space.stateGap,
                    }}
                  />
                </>
              )}
              {photoUris.length ? (
                <View
                  style={{
                    position: 'absolute',
                    right: tokens.space.stateGap / 2,
                    top: tokens.space.stateGap / 2,
                  }}
                >
                    <Text
                    style={{
                      color: tokens.color.accentInk,
                      fontFamily: dlsFonts.bold,
                      fontSize: tokens.type.addressFormBadge.size,
                      lineHeight: tokens.type.addressFormBadge.lh,
                    }}
                  >
                    {photoUris.length}/3
                  </Text>
                </View>
              ) : null}
            </Pressable>
          </View>
        </Animated.View>

        <Animated.View
          entering={enter.delay(reducedMotion ? 0 : 135)}
          style={{ marginTop: tokens.space.addressFormSectionGap }}
        >
          <SectionTitle>Delivery Instructions (optional)</SectionTitle>
          {showInstructions ? (
            <Animated.View
              entering={reducedMotion ? undefined : FadeIn.duration(150)}
              style={{
                borderRadius: tokens.radius.addressFormCard,
                backgroundColor: tokens.color.surface,
                paddingHorizontal: tokens.space.addressFormCardInset,
                paddingTop: tokens.space.addressFormHeaderInset,
                paddingBottom: tokens.space.addressFormCardInset,
              }}
            >
              <OutlinedField
                label="Instructions to reach"
                multiline
                returnKeyType="done"
                maxLength={100}
                height={tokens.size.addressFormInstructionExpanded}
                value={draft.instructions}
                onChangeText={(value) => setField('instructions', value)}
                trailing={
                  <Text
                    style={{
                      alignSelf: 'flex-end',
                      marginBottom: tokens.space.stateGap,
                      color: tokens.color.inkMuted,
                      fontFamily: dlsFonts.regular,
                      fontSize: tokens.type.addressFormSub.size,
                      lineHeight: tokens.type.addressFormSub.lh,
                    }}
                  >
                    {draft.instructions.length}/100
                  </Text>
                }
              />
            </Animated.View>
          ) : (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Add delivery instructions"
              onPress={() => {
                hapticTap();
                setShowInstructions(true);
              }}
              android_ripple={tokens.ripple.onLight}
              style={{
                height: tokens.size.addressFormInstruction,
                borderRadius: tokens.radius.addressFormCard,
                backgroundColor: tokens.color.surface,
                paddingHorizontal: tokens.space.addressFormCardInset + 3,
                flexDirection: 'row',
                alignItems: 'center',
                justifyContent: 'space-between',
                overflow: 'hidden',
              }}
            >
              <Text
                style={{
                  color: tokens.color.inkMuted,
                  fontFamily: dlsFonts.regular,
                  fontSize: tokens.type.addressFormBody.size,
                  lineHeight: tokens.type.addressFormBody.lh,
                }}
              >
                Instructions to reach location
              </Text>
              <Text
                style={{
                  color: tokens.color.accentInk,
                  fontFamily: dlsFonts.bold,
                  fontSize: tokens.type.addressFormBody.size,
                  lineHeight: tokens.type.addressFormBody.lh,
                }}
              >
                Add
              </Text>
            </Pressable>
          )}
        </Animated.View>

        {/* F-029: the CTA was `disabled`, so tapping it did nothing at all — no message,
            no field highlight, no path from symptom to cause. It now always runs `save`,
            which validates first and returns early; the offending fields go red with their
            own inline errors, and this line says so from where the user's thumb already
            is. The muted fill still marks the state, but the control answers. */}
        {showErrorSummary ? (
          <Animated.Text
            entering={reducedMotion ? undefined : FadeIn.duration(150)}
            accessibilityRole="alert"
            style={{
              color: tokens.color.alert,
              fontFamily: dlsFonts.medium,
              fontSize: tokens.type.addressFormSub.size,
              lineHeight: tokens.type.addressFormSub.lh,
              marginTop: tokens.space.addressFormSaveTop,
              marginLeft: tokens.space.stateGap,
            }}
          >
            Fill in the highlighted fields to continue.
          </Animated.Text>
        ) : null}
        <Pressable
          testID="golden-customer-address-save"
          accessibilityRole="button"
          accessibilityLabel={
            mode === 'confirm' ? 'Update address' : 'Save address'
          }
          accessibilityHint={
            canSave ? undefined : 'Some required details are still missing'
          }
          disabled={saving}
          onPress={() => void save()}
          android_ripple={tokens.ripple.onLight}
          style={{
            height: tokens.size.addressFormSave,
            marginTop: showErrorSummary
              ? tokens.space.stateGap
              : tokens.space.addressFormSaveTop,
            borderRadius: tokens.radius.btn,
            backgroundColor: canSave
              ? tokens.color.primary
              : tokens.color.disabled,
            alignItems: 'center',
            justifyContent: 'center',
            overflow: 'hidden',
          }}
        >
          <Text
            style={{
              color: canSave
                ? tokens.color.onPrimary
                : tokens.color.inkMuted,
              fontFamily: dlsFonts.bold,
              fontSize: tokens.type.addressFormButton.size,
              lineHeight: tokens.type.addressFormButton.lh,
            }}
          >
            {saving
              ? 'Saving…'
              : mode === 'confirm'
                ? 'Update Address'
                : 'Save Address'}
          </Text>
        </Pressable>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
