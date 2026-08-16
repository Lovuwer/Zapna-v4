import { useRouter } from 'expo-router';
import LottieView from 'lottie-react-native';
import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import Animated, {
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import Svg, { Circle, Path, Rect } from 'react-native-svg';
import type { BottomBarOptionValue } from '../../api/envelope';
import { getBottomBar } from '../../api/bottom-bar';
import { resolveServerAnimationUri } from '../../api/media';
import { hapticTap } from '../../lib/haptics';
import { useBottomBar } from '../../store/bottomBar';
import { useCartCroutonPresence } from '../../store/cartCroutonPresence';
import { semanticFonts, tokens } from '../../theme/tokens';
import { ServerImageArtwork } from './ServerImageArtwork';
import {
  bottomBarOptionAsset,
  bottomBarOptionDestination,
  bottomBarOptionLabel,
  destinationTabRoute,
  identifiedBottomBarOptions,
  type BottomTabRouteName,
} from './bottomBarModel';

type AppGlyph = 'home' | 'categories' | 'reorder' | 'picks';
type BottomBarLoadState = 'loading' | 'error';
type BottomBarRoute = Readonly<{ key: string; name: string }>;
type BottomBarRendererProps = Readonly<{
  state: Readonly<{
    index: number;
    routes: readonly BottomBarRoute[];
  }>;
  // Expo Router SDK 56 vendors its navigation types. Keep this boundary
  // structural so a second, incompatible React Navigation package is not
  // installed just to type the custom tab renderer.
  navigation: {
    emit(event: {
      type: 'tabPress';
      target: string;
      canPreventDefault: true;
    }): { defaultPrevented: boolean };
    navigate(name: string): void;
  };
}>;
const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/**
 * Bundled asset registry. The renderer resolves only the supplied asset reference; it never maps a
 * campaign id, option id, title, tab id, or CTA to art.
 */
const APP_GLYPH_ASSETS: Readonly<Record<string, { glyph: AppGlyph; filled: boolean }>> = {
  'zapna-glyph://home': { glyph: 'home', filled: false },
  'zapna-glyph://home-selected': { glyph: 'home', filled: true },
  'zapna-glyph://categories': { glyph: 'categories', filled: false },
  'zapna-glyph://categories-selected': { glyph: 'categories', filled: true },
  'zapna-glyph://reorder': { glyph: 'reorder', filled: false },
  'zapna-glyph://reorder-selected': { glyph: 'reorder', filled: true },
  'zapna-glyph://picks': { glyph: 'picks', filled: false },
  'zapna-glyph://picks-selected': { glyph: 'picks', filled: true },
};

function BottomBarGlyph({
  source,
  color,
}: {
  source: string;
  color: string;
}) {
  const asset = APP_GLYPH_ASSETS[source];
  if (!asset) return null;

  return (
    <Svg
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      width={tokens.size.homeBottomBarIcon}
      height={tokens.size.homeBottomBarIcon}
      viewBox="0 0 24 24"
    >
      {asset.glyph === 'home' ? (
        <Path
          d="M3 10.8 12 3l9 7.8v9.1a1.1 1.1 0 0 1-1.1 1.1H15v-6H9v6H4.1A1.1 1.1 0 0 1 3 19.9Z"
          fill={asset.filled ? color : 'none'}
          stroke={color}
          strokeLinejoin="round"
          strokeWidth="1.9"
        />
      ) : null}
      {asset.glyph === 'categories'
        ? [
            [3, 3],
            [14, 3],
            [3, 14],
            [14, 14],
          ].map(([x, y]) => (
            <Rect
              key={`${x}-${y}`}
              x={x}
              y={y}
              width="7"
              height="7"
              rx="1.8"
              fill={asset.filled ? color : 'none'}
              stroke={color}
              strokeWidth="1.8"
            />
          ))
        : null}
      {asset.glyph === 'reorder' ? (
        <>
          <Path
            d="M5.1 8.2A8 8 0 1 1 4 14"
            fill="none"
            stroke={color}
            strokeLinecap="round"
            strokeWidth="1.9"
          />
          <Path
            d="M3.2 4.8v4.5h4.5"
            fill="none"
            stroke={color}
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth="1.9"
          />
          <Circle
            cx="12"
            cy="12"
            r={asset.filled ? '1.4' : '1'}
            fill={color}
          />
          <Path
            d="M12 7.6V12l3 1.8"
            fill="none"
            stroke={color}
            strokeLinecap="round"
            strokeWidth="1.9"
          />
        </>
      ) : null}
      {asset.glyph === 'picks' ? (
        <Path
          d="M12 3.4 14.23 9.33 20.56 9.62 15.61 13.57 17.29 19.68 12 16.2 6.71 19.68 8.39 13.57 3.44 9.62 9.77 9.33Z"
          fill={asset.filled ? color : 'none'}
          stroke={color}
          strokeLinejoin="round"
          strokeWidth="1.8"
        />
      ) : null}
    </Svg>
  );
}

function BottomBarAsset({
  option,
  selected,
}: {
  option: BottomBarOptionValue;
  selected: boolean;
}) {
  const reducedMotion = useReducedMotion();
  const { source, placeholder } = bottomBarOptionAsset(option, selected);
  const color = selected ? tokens.color.accentInk : tokens.color.ink2;
  if (!source) return <View style={styles.icon} />;

  const glyph = APP_GLYPH_ASSETS[source];
  if (glyph) return <BottomBarGlyph source={source} color={color} />;

  const isLottie =
    option.asset_media_type === 'CREATIVE_TYPE_LOTTE' ||
    option.asset_media_type === 2;
  const animationUri = isLottie ? resolveServerAnimationUri(source) : null;
  const size = tokens.size.homeBottomBarIcon;

  if (animationUri) {
    return (
      <View style={{ width: size, height: size }}>
        <ServerImageArtwork
          source={placeholder}
          name={option.title ?? ''}
          borderRadius={tokens.radius.pill}
          contentFit="cover"
          style={StyleSheet.absoluteFill}
        />
        {/* Plays once, never loops. Permanent chrome is on screen on every tab, so a looping
            composition is motion the user cannot stop (WCAG 2.2.2) and it keeps the view
            hierarchy from ever reaching idle — `uiautomator dump` and snapshot capture both
            stall on it. `useReducedMotion` still pins frame 0 for users who opted out. */}
        <LottieView
          source={{ uri: animationUri }}
          autoPlay={!reducedMotion}
          loop={false}
          progress={reducedMotion ? 0 : undefined}
          style={StyleSheet.absoluteFill}
        />
      </View>
    );
  }

  return (
    <ServerImageArtwork
      source={source}
      name={option.title ?? ''}
      borderRadius={tokens.radius.pill}
      contentFit="contain"
      style={{ width: size, height: size }}
    />
  );
}

function routeByName(
  state: BottomBarRendererProps['state'],
  routeName: BottomTabRouteName
) {
  return state.routes.find((route) => route.name === routeName);
}

function BottomBarFallback({
  bottomInset,
  status,
  onRetry,
}: {
  bottomInset: number;
  status: BottomBarLoadState;
  onRetry(): void;
}) {
  return (
    <View
      style={{
        backgroundColor: tokens.color.surface,
        paddingBottom: bottomInset,
      }}
    >
      <View style={styles.fallback}>
        {status === 'loading' ? (
          <ActivityIndicator
            accessibilityLabel="Loading navigation"
            accessibilityRole="progressbar"
            color={tokens.color.accentInk}
          />
        ) : (
          <Pressable
            accessibilityLabel="Retry navigation"
            accessibilityRole="button"
            onPress={onRetry}
            style={({ pressed }) => [
              styles.retry,
              pressed ? styles.retryPressed : undefined,
            ]}
          >
            <Text style={styles.retryText}>Retry navigation</Text>
          </Pressable>
        )}
      </View>
    </View>
  );
}

function BottomBarOptionButton({
  option,
  index,
  count,
  selected,
  enabled,
  onPress,
}: {
  option: BottomBarOptionValue;
  index: number;
  count: number;
  selected: boolean;
  enabled: boolean;
  onPress(): void;
}) {
  const reducedMotion = useReducedMotion();
  const scale = useSharedValue(1);
  const animatedStyle = useAnimatedStyle(() => ({
    transform: [{ scale: scale.value }],
  }));
  const label = bottomBarOptionLabel(option);

  const setPressed = (pressed: boolean) => {
    scale.value = reducedMotion
      ? 1
      : withTiming(
          pressed ? tokens.motionScale.homeBottomTabPressed : 1,
          {
            duration: pressed
              ? tokens.motion.homeBottomTabPress
              : tokens.motion.homeBottomTabRestore,
          }
        );
  };

  return (
    <AnimatedPressable
      accessibilityRole="tab"
      accessibilityLabel={`${label}, tab ${index + 1} of ${count}`}
      accessibilityState={{ selected, disabled: !enabled }}
      disabled={!enabled}
      onPress={onPress}
      onPressIn={() => setPressed(true)}
      onPressOut={() => setPressed(false)}
      android_ripple={tokens.ripple.onLight}
      style={[styles.option, animatedStyle]}
    >
      <BottomBarAsset option={option} selected={selected} />
      {option.title ? (
        <Text
          numberOfLines={1}
          style={{
            color: selected ? tokens.color.accentInk : tokens.color.ink2,
            fontFamily: selected
              ? semanticFonts.semibold
              : semanticFonts.regular,
            fontSize: tokens.type.body3.size,
            lineHeight: tokens.type.body3.lh,
            letterSpacing: tokens.type.body3.ls,
            maxWidth: '100%',
          }}
        >
          {option.title}
        </Text>
      ) : null}
    </AnimatedPressable>
  );
}

/**
 * Fixed server-driven BottomBar. The three shell destinations and any injected content option go
 * through the same repeated option renderer; only allow-listed CTAs become interactive.
 */
export function BottomBarRenderer({
  state,
  navigation,
}: BottomBarRendererProps) {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const card = useBottomBar((value) => value.card);
  const publish = useBottomBar((value) => value.publish);
  const croutonVisible = useCartCroutonPresence((value) => value.visible);
  const [loadState, setLoadState] = useState<BottomBarLoadState>('loading');
  const [retryKey, setRetryKey] = useState(0);
  const options = useMemo(
    () => identifiedBottomBarOptions(card?.value.options ?? []),
    [card]
  );

  useEffect(() => {
    if (card) return;

    const controller = new AbortController();
    setLoadState('loading');
    void getBottomBar(controller.signal)
      .then((nextCard) => {
        if (!controller.signal.aborted) publish(nextCard);
      })
      .catch(() => {
        if (!controller.signal.aborted) setLoadState('error');
      });
    return () => controller.abort();
  }, [card, publish, retryKey]);

  const retry = useCallback(() => {
    publish(null);
    setRetryKey((value) => value + 1);
  }, [publish]);

  if (options.length === 0) {
    return (
      <BottomBarFallback
        bottomInset={insets.bottom}
        status={card ? 'error' : loadState}
        onRetry={retry}
      />
    );
  }

  const activeRouteName = state.routes[state.index]?.name;

  return (
    <View
      style={{
        backgroundColor: tokens.color.surface,
        paddingBottom: insets.bottom,
        ...(croutonVisible
          ? {
              shadowColor: tokens.color.chrome,
              shadowOpacity: tokens.opacity.bottomBarShadow,
              shadowRadius: tokens.size.homeBottomBarShadowRadius,
              shadowOffset: {
                width: 0,
                height: tokens.space.homeBottomBarShadowOffset,
              },
              elevation: tokens.elevation.bottomBar,
            }
          : null),
      }}
    >
      <View
        style={{
          borderTopColor: tokens.color.divider,
          borderTopWidth: croutonVisible ? 0 : tokens.size.hairline,
          flexDirection: 'row',
          height: tokens.size.homeBottomBar,
        }}
      >
        {options.map(({ identity, option }, index) => {
          const destination = bottomBarOptionDestination(option);
          const tabRouteName = destinationTabRoute(destination);
          const selected =
            tabRouteName !== null && tabRouteName === activeRouteName;
          const enabled = destination !== null;

          const onPress = () => {
            if (!destination) return;
            hapticTap();
            if (tabRouteName) {
              const route = routeByName(state, tabRouteName);
              if (!route) return;
              const event = navigation.emit({
                type: 'tabPress',
                target: route.key,
                canPreventDefault: true,
              });
              if (!selected && !event.defaultPrevented) {
                navigation.navigate(route.name);
              }
              return;
            }
            router.push(destination);
          };

          return (
            <BottomBarOptionButton
              key={identity}
              option={option}
              index={index}
              count={options.length}
              selected={selected}
              enabled={enabled}
              onPress={onPress}
            />
          );
        })}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  option: {
    alignItems: 'center',
    flex: 1,
    gap: tokens.space.homeBottomBarItemGap,
    justifyContent: 'center',
    paddingHorizontal: tokens.space.touchTargetInset,
  },
  icon: {
    height: tokens.size.homeBottomBarIcon,
    width: tokens.size.homeBottomBarIcon,
  },
  fallback: {
    alignItems: 'center',
    borderTopColor: tokens.color.divider,
    borderTopWidth: tokens.size.hairline,
    height: tokens.size.homeBottomBar,
    justifyContent: 'center',
  },
  retry: {
    alignItems: 'center',
    justifyContent: 'center',
    minHeight: tokens.size.control,
    paddingHorizontal: tokens.space.screenHorizontal,
  },
  retryPressed: {
    opacity: tokens.opacity.pressed,
  },
  retryText: {
    color: tokens.color.accentInk,
    fontFamily: semanticFonts.semibold,
    fontSize: tokens.type.body2.size,
    letterSpacing: tokens.type.body2.ls,
    lineHeight: tokens.type.body2.lh,
  },
});
