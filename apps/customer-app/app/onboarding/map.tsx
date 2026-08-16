import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Pressable, View } from 'react-native';
import {
  useFocusEffect,
  useLocalSearchParams,
  useRouter,
} from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { LinearGradient } from 'expo-linear-gradient';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import MapView, {
  PROVIDER_GOOGLE,
  type Region,
} from 'react-native-maps';
import Animated, {
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';

import {
  reverseGeocodeCustomerLocation,
  type CustomerResolvedLocation,
} from '../../src/api/customer-location';
import { MapPin } from '../../src/components/onboarding/map/MapPin';
import { PlaceCard } from '../../src/components/onboarding/map/PlaceCard';
import { SearchField } from '../../src/components/onboarding/SearchField';
import { OutlinedChip } from '../../src/components/onboarding/OutlinedChip';
import { BackArrow, Crosshair } from '../../src/components/onboarding/icons';
import { consumePendingPlaceSelection } from '../../src/features/address/placeSearch';
import { currentFix } from '../../src/lib/locationPermission';
import { hapticConfirm, hapticTap } from '../../src/lib/haptics';
import { tokens } from '../../src/theme/tokens';

const PILOT_REGION: Region = {
  latitude: 9.5916,
  longitude: 76.5222,
  latitudeDelta: 0.012,
  longitudeDelta: 0.012,
};

function numberParam(value: string | undefined): number | null {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : null;
}

function regionFor(latitude: number, longitude: number): Region {
  return {
    latitude,
    longitude,
    latitudeDelta: 0.006,
    longitudeDelta: 0.006,
  };
}

function BackButton({ onPress }: { onPress: () => void }) {
  const pressed = useSharedValue(0);
  const style = useAnimatedStyle(() => ({
    transform: [{ scale: 1 - pressed.value * 0.06 }],
  }));

  return (
    <Animated.View style={style}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Go back"
        hitSlop={8}
        onPressIn={() => {
          pressed.value = withTiming(1, { duration: 90 });
        }}
        onPressOut={() => {
          pressed.value = withTiming(0, { duration: 140 });
        }}
        onPress={() => {
          hapticTap();
          onPress();
        }}
        style={{
          width: 36,
          height: 36,
          borderRadius: 18,
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: tokens.color.surface,
          borderWidth: 1,
          borderColor: tokens.color.hairline,
        }}
      >
        <BackArrow size={20} />
      </Pressable>
    </Animated.View>
  );
}

export default function MapScreen() {
  const { mode, from, lat, lng } = useLocalSearchParams<{
    mode?: 'new' | 'confirm';
    from?: string;
    lat?: string;
    lng?: string;
  }>();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const reducedMotion = useReducedMotion();
  const mapRef = useRef<MapView>(null);
  const generation = useRef(0);
  const activeRequest = useRef<AbortController | null>(null);

  const initialRegion = useMemo(() => {
    const latitude = numberParam(lat);
    const longitude = numberParam(lng);
    return latitude !== null && longitude !== null
      ? regionFor(latitude, longitude)
      : PILOT_REGION;
  }, [lat, lng]);
  const currentRegion = useRef(initialRegion);
  const [place, setPlace] = useState<CustomerResolvedLocation | null>(null);
  const [loading, setLoading] = useState(true);
  const [dragging, setDragging] = useState(false);

  const resolveRegion = useCallback((region: Region) => {
    currentRegion.current = region;
    const mine = ++generation.current;
    activeRequest.current?.abort();
    const controller = new AbortController();
    activeRequest.current = controller;
    setLoading(true);
    void reverseGeocodeCustomerLocation(region.latitude, region.longitude, {
      signal: controller.signal,
    }).then(
      (resolved) => {
        if (controller.signal.aborted || mine !== generation.current) return;
        setPlace(resolved);
        setLoading(false);
      },
      () => {
        if (controller.signal.aborted || mine !== generation.current) return;
        setPlace(null);
        setLoading(false);
      },
    );
  }, []);

  useEffect(() => {
    resolveRegion(initialRegion);
    return () => activeRequest.current?.abort();
  }, [initialRegion, resolveRegion]);

  useFocusEffect(
    useCallback(() => {
      const selected = consumePendingPlaceSelection();
      if (!selected) return;
      const target = regionFor(selected.latitude, selected.longitude);
      currentRegion.current = target;
      setPlace(selected);
      setLoading(false);
      mapRef.current?.animateToRegion(target, reducedMotion ? 1 : 450);
    }, [reducedMotion]),
  );

  const flyHome = useCallback(async () => {
    hapticTap();
    setLoading(true);
    try {
      const fix = await currentFix();
      const target = regionFor(fix.lat, fix.lng);
      currentRegion.current = target;
      mapRef.current?.animateToRegion(target, reducedMotion ? 1 : 450);
      resolveRegion(target);
    } catch {
      setLoading(false);
    }
  }, [reducedMotion, resolveRegion]);

  const onConfirm = useCallback(() => {
    if (!place || loading) return;
    hapticConfirm();
    router.push({
      pathname: '/onboarding/address-details',
      params: {
        placeName: place.addressLine1,
        area: [place.addressLine2, place.city, place.state, place.postalCode]
          .filter(Boolean)
          .join(', '),
        fullAddress: place.formattedAddress,
        addressLine1: place.addressLine1,
        ...(place.addressLine2 ? { addressLine2: place.addressLine2 } : {}),
        city: place.city,
        state: place.state,
        postalCode: place.postalCode,
        providerPlaceId: place.providerPlaceId,
        lat: String(place.latitude),
        lng: String(place.longitude),
        mode: mode ?? 'new',
        ...(from ? { from } : {}),
      },
    });
  }, [from, loading, mode, place, router]);

  return (
    <View
      testID="golden-customer-map-screen"
      style={{ flex: 1, backgroundColor: tokens.color.mapBase }}
    >
      <StatusBar style="dark" />
      <View
        accessible={false}
        importantForAccessibility="no-hide-descendants"
        style={{ flex: 1 }}
      >
        <MapView
          ref={mapRef}
          provider={PROVIDER_GOOGLE}
          style={{ flex: 1 }}
          initialRegion={initialRegion}
          showsUserLocation
          showsMyLocationButton={false}
          toolbarEnabled={false}
          loadingEnabled
          mapPadding={{ top: 100, right: 16, bottom: 260, left: 16 }}
          onPanDrag={() => {
            activeRequest.current?.abort();
            generation.current += 1;
            setDragging(true);
            setLoading(true);
          }}
          onRegionChangeComplete={(region) => {
            setDragging(false);
            resolveRegion(region);
          }}
        />
      </View>

      <LinearGradient
        pointerEvents="none"
        colors={['rgba(0,0,0,0.028)', 'rgba(0,0,0,0)']}
        style={{ position: 'absolute', top: 0, left: 0, right: 0, height: 110 }}
      />

      <View
        style={{
          position: 'absolute',
          top: insets.top + 24,
          left: 16,
          right: 16,
          height: tokens.size.fieldSm,
          flexDirection: 'row',
          alignItems: 'center',
          gap: 12,
        }}
      >
        <BackButton onPress={() => router.back()} />
        <SearchField
          size="sm"
          readOnly
          placeholder="Search an area or address"
          style={{ flex: 1 }}
          onPress={() =>
            router.push({
              pathname: '/onboarding/place-search',
              params: {
                mode: mode ?? 'new',
                ...(from ? { from } : {}),
              },
            })
          }
        />
      </View>

      <View
        pointerEvents="none"
        style={{ position: 'absolute', inset: 0 }}
      >
        <MapPin
          dragging={dragging}
          precise={Boolean(place) && !loading}
          reduced={reducedMotion}
        />
      </View>

      <View
        style={{
          position: 'absolute',
          left: 16,
          right: 16,
          bottom: insets.bottom + 16,
        }}
      >
        <OutlinedChip
          icon={<Crosshair size={16} />}
          label="Current location"
          testID="golden-customer-map-current-location"
          onPress={() => void flyHome()}
          minWidth={124}
          gap={8}
          style={{
            alignSelf: 'center',
            marginBottom: 12,
            paddingHorizontal: 12,
            paddingVertical: 14,
          }}
        />
        <PlaceCard
          place={
            place
              ? {
                  name: place.addressLine1,
                  sub: place.formattedAddress,
                }
              : null
          }
          loading={loading}
          showCta={Boolean(place) && !loading}
          dragging={dragging}
          onConfirm={onConfirm}
          reduced={reducedMotion}
        />
      </View>
    </View>
  );
}
