import { useEffect, useRef, useState } from 'react';
import {
  ActivityIndicator,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  Text,
  View,
} from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { StatusBar } from 'expo-status-bar';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import Animated, {
  FadeIn,
  FadeInDown,
  useReducedMotion,
} from 'react-native-reanimated';

import { SearchField } from '../../components/onboarding/SearchField';
import {
  autocompleteCustomerLocations,
  createLocationSearchSession,
  getCustomerLocationPlaceDetails,
} from '../../api/customer-location';
import { hapticSelect, hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import {
  setPendingPlaceSelection,
  toPlaceSearchResult,
  type PlaceSearchResult,
} from './placeSearch';

interface PlaceSearchScreenProps {
  mode?: 'new' | 'confirm';
  from?: string;
}

function ResultRow({
  result,
  onPress,
  last,
  index,
  reducedMotion,
  glyph,
}: {
  result: PlaceSearchResult;
  onPress: () => void;
  last: boolean;
  index: number;
  reducedMotion: boolean;
  /** F-027: a clock claims "you have been here"; a live match has not been. */
  glyph: 'location-outline' | 'time-outline';
}) {
  return (
    <Animated.View
      entering={FadeInDown.duration(reducedMotion ? 1 : 220).delay(
        reducedMotion ? 0 : index * 35
      )}
    >
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`${result.name}, ${result.sub}`}
        onPress={onPress}
        android_ripple={tokens.ripple.onLight}
        style={{
          minHeight: tokens.size.addressPlaceResultRow,
          flexDirection: 'row',
          alignItems: 'center',
          paddingHorizontal: tokens.space.addressScreenInset,
          gap: tokens.space.addressScreenInset,
        }}
      >
        <View
          style={{
            width: tokens.size.addressPlaceLeading,
            height: tokens.size.addressPlaceLeading,
            borderRadius: tokens.radius.tile,
            backgroundColor: tokens.color.grouped,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <Ionicons
            name={glyph}
            size={tokens.size.iconLg}
            color={tokens.color.inkMax}
          />
        </View>
        <View
          style={{
            flex: 1,
            alignSelf: 'stretch',
            justifyContent: 'center',
            borderBottomWidth: last ? 0 : tokens.size.hairline,
            borderBottomColor: tokens.color.divider,
          }}
        >
          <Text
            numberOfLines={1}
            className="font-figBold"
            style={{
              color: tokens.color.inkMax,
              fontSize: tokens.type.body1.size,
              lineHeight: tokens.type.body1.lh,
            }}
          >
            {result.name}
          </Text>
          <Text
            numberOfLines={2}
            className="font-figRegular"
            style={{
              color: tokens.color.inkMuted,
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
              marginTop: tokens.size.hairline * 3,
            }}
          >
            {result.sub}
          </Text>
        </View>
      </Pressable>
    </Animated.View>
  );
}

export function PlaceSearchScreen({
  mode,
  from,
}: PlaceSearchScreenProps) {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const reducedMotion = useReducedMotion();
  const [query, setQuery] = useState('');
  const [rows, setRows] = useState<PlaceSearchResult[]>([]);
  const [searching, setSearching] = useState(false);
  const [error, setError] = useState(false);
  const [selectingId, setSelectingId] = useState<string | null>(null);
  const sessionToken = useRef(createLocationSearchSession()).current;
  // F-028: no query is not "nothing to show" — it is the recents list the location screen
  // already renders from the same fixture.
  useEffect(() => {
    const normalized = query.trim();
    if (normalized.length < 2) {
      setRows([]);
      setSearching(false);
      setError(false);
      return;
    }
    const controller = new AbortController();
    const timer = setTimeout(() => {
      setSearching(true);
      setError(false);
      void autocompleteCustomerLocations(normalized, sessionToken, {
        signal: controller.signal,
      }).then(
        (suggestions) => {
          if (controller.signal.aborted) return;
          setRows(suggestions.map(toPlaceSearchResult));
          setSearching(false);
        },
        () => {
          if (controller.signal.aborted) return;
          setRows([]);
          setSearching(false);
          setError(true);
        },
      );
    }, 250);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [query, sessionToken]);

  const select = async (result: PlaceSearchResult) => {
    if (selectingId) return;
    hapticSelect();
    setSelectingId(result.id);
    setError(false);
    try {
      const resolved = await getCustomerLocationPlaceDetails(
        result.placeId,
        result.sessionToken,
      );
      setPendingPlaceSelection(resolved);
      router.back();
    } catch {
      setError(true);
      setSelectingId(null);
    }
  };

  return (
    <KeyboardAvoidingView
      // F-030: `height` double-compensates under Android edge-to-edge (the window is
      // already resized for the IME) and leaves the container permanently short after the
      // keyboard hides. Android needs no avoidance here at all.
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
        {/* F-025: only the title belongs to the resting state. The arrow stays mounted in
            both — hiding it while searching left the screen with no exit at all. */}
        <View
          key="location-title"
          style={{
            minHeight: tokens.size.cartHeader,
            paddingHorizontal: tokens.space.addressScreenInset,
            flexDirection: 'row',
            alignItems: 'center',
            gap: tokens.space.stateGap,
          }}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Go back"
            hitSlop={tokens.hitSlop.icon20}
            onPress={() => {
              hapticTap();
              router.back();
            }}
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
          {!query.length ? (
            <Animated.Text
              entering={FadeIn.duration(reducedMotion ? 1 : 180)}
              className="font-figBold"
              style={{
                color: tokens.color.inkMax,
                fontSize: tokens.type.title.size,
                lineHeight: tokens.type.title.lh,
              }}
            >
              Select Your Location
            </Animated.Text>
          ) : null}
        </View>

        {/* F-026: one composed control in both states. The old inline field dropped its
            border, padding and fill on the first keystroke and became a bare EditText —
            and it was a second implementation of the field the location screen already
            uses, so the two could drift. This is that field. */}
        <SearchField
          autoFocus
          placeholder="Search an area or address"
          value={query}
          onChangeText={setQuery}
          style={{
            marginHorizontal: tokens.space.addressScreenInset,
            marginBottom: tokens.space.addressSearchBottom,
          }}
        />
      </View>

      <ScrollView
        keyboardShouldPersistTaps="handled"
        keyboardDismissMode="on-drag"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{
          paddingHorizontal: tokens.space.addressScreenInset,
          paddingTop: tokens.space.addressSearchBottom,
          paddingBottom: insets.bottom + tokens.space.addressAddOuter,
        }}
      >
        <Text
          className="font-figBold"
          style={{
            color: tokens.color.inkMuted,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
            marginBottom: tokens.space.stateGap,
            letterSpacing: tokens.type.caption.ls,
          }}
        >
          {query.trim().length >= 2 ? 'SEARCH RESULTS' : 'SEARCH AN ADDRESS'}
        </Text>
        {searching || selectingId ? (
          <View
            accessibilityRole="progressbar"
            style={{
              minHeight: tokens.size.addressPlaceResultRow * 2,
              borderRadius: tokens.radius.card,
              backgroundColor: tokens.color.surface,
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <ActivityIndicator color={tokens.color.primary} />
          </View>
        ) : rows.length ? (
          <View
            style={{
              overflow: 'hidden',
              borderRadius: tokens.radius.card,
              backgroundColor: tokens.color.surface,
            }}
          >
            {rows.map((result, index) => (
              <ResultRow
                key={result.id}
                result={result}
                index={index}
                last={index === rows.length - 1}
                reducedMotion={reducedMotion}
                glyph="location-outline"
                onPress={() => void select(result)}
              />
            ))}
          </View>
        ) : (
          <Animated.View
            entering={FadeIn.duration(reducedMotion ? 1 : 180)}
            accessibilityRole="text"
            style={{
              minHeight: tokens.size.addressPlaceResultRow * 2,
              borderRadius: tokens.radius.card,
              backgroundColor: tokens.color.surface,
              alignItems: 'center',
              justifyContent: 'center',
              padding: tokens.space.addressAddOuter,
            }}
          >
            <Ionicons
              name="location-outline"
              size={tokens.size.addressPlaceEmptyIcon}
              color={tokens.color.inkMuted}
            />
            <Text
              className="font-figBold"
              style={{
                color: tokens.color.inkMax,
                fontSize: tokens.type.body1.size,
                lineHeight: tokens.type.body1.lh,
                marginTop: tokens.space.stateGap,
              }}
            >
              {error
                ? 'Location search unavailable'
                : query.trim().length < 2
                  ? 'Search for your delivery address'
                  : 'No matching locations'}
            </Text>
            <Text
              className="font-figRegular"
              style={{
                color: tokens.color.inkMuted,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                textAlign: 'center',
                marginTop: tokens.size.hairline * 3,
              }}
            >
              {error
                ? 'Check your connection and try again.'
                : query.trim().length < 2
                  ? 'Enter an area, address, or nearby landmark.'
                  : 'Check the spelling or try a nearby landmark.'}
            </Text>
          </Animated.View>
        )}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
