import {
  forwardRef, useCallback, useEffect, useImperativeHandle, useRef, useState, type ReactNode,
} from 'react';
import {
  Dimensions, Pressable, Text, View,
  type NativeScrollEvent, type NativeSyntheticEvent,
} from 'react-native';
// Nested horizontal list inside the sheet's BottomSheetScrollView: importing FlatList
// from gesture-handler (not react-native) hands its pan off to the sheet so vertical
// drags scroll the PDP instead of being swallowed by the carousel (gorhom troubleshooting).
import { FlatList } from 'react-native-gesture-handler';
import { LinearGradient } from 'expo-linear-gradient';
import { Ionicons } from '@expo/vector-icons';
import Animated, {
  runOnJS, useAnimatedReaction, useAnimatedStyle, useReducedMotion, useSharedValue,
} from 'react-native-reanimated';
import {
  BottomSheetModal, BottomSheetScrollView, useBottomSheetTimingConfigs,
  type BottomSheetScrollViewMethods,
} from '@gorhom/bottom-sheet';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { usePathname, useRouter } from 'expo-router';
import type { Product, Variant } from '../../api/types';
import { ProductArtwork } from './ProductArtwork';
import { BRAND } from '../../brand';
import { hapticTap } from '../../lib/haptics';
import { platformDefaultViewEasing } from '../../lib/motion';
import { AddStepper } from '../ui/AddStepper';
import { PriceBlock } from '../ui/PriceBlock';
import { RatingRow } from '../ui/RatingRow';
import { SheetModal } from '../ui/SheetModal';
import { VariantOptionCards } from './VariantOptionCards';
import { pdpSections } from './pdpSections';
import {
  isVariantInteractive, pdpLayerOpacity, variantLayerOpacity,
} from './productSheetMotion';
import { tokens, withAlpha } from '../../theme/tokens';

const SCREEN_WIDTH = Dimensions.get('window').width;
const SCREEN_HEIGHT = Dimensions.get('window').height;
// Real PDP hero is a 1:1 square = full screen width and ≈42.3% of screen height
// (measured 990×990 on a 1080×2340 device). We render it full-width and cap the
// height at 44% of the screen, clamped to the width so it stays square-ish on any
// aspect. Packshots are square white cut-outs, so we use contentFit="contain" (not
// "cover") to show the whole product instead of cropping it.
const CAROUSEL_HEIGHT = Math.round(Math.min(SCREEN_WIDTH, SCREEN_HEIGHT * 0.44));
// Top snap is full-height ('100%'): the sheet rests at position 0 → gorhom reports
// FILL_PARENT, which unconditionally unlocks the inner scrollable (see useScrollable).
// That's what lets a direct PDP open scroll from the first frame — the 85% snap rested
// at a position that failed gorhom's exact-equality EXTENDED check, so the scrollable
// stayed LOCKED until a re-layout. topInset keeps the full height below the status bar.
const SNAP_POINTS = ['45%', '100%'];
// F-121: this was an invented 600 ms, measured on device at 617 ms open / 655 ms close — the
// app's most-travelled transition taking roughly double what a sheet of this size should. The
// reference's own PDP present translation track is 300 ms (`tokens.motion.pdpFlipTranslateIn`,
// pdp.md §G.1, `[E-MOTION-RAW]`), so the fix is the measured number rather than a nicer-feeling
// guess. Halving it also halves the symmetric curve's slow ramp-in, which is the other half of
// the finding: the report suggested Easing.out(Easing.cubic) on present, but no capture supports
// that curve, so this runs on the platform default the blueprints prescribe (lib/motion.ts).
const MORPH_MS = tokens.motion.pdpFlipTranslateIn;
/** Breathing room left above the details row when a tap scrolls it into view (F-060). */
const DETAILS_REVEAL_INSET = 16;

// Carousel pages are exactly one screen wide — give FlatList the layout so it skips
// per-item measurement and paging stays stable.
const getCarouselItemLayout = (_: ArrayLike<string | undefined> | null | undefined, index: number) => ({
  length: SCREEN_WIDTH,
  offset: SCREEN_WIDTH * index,
  index,
});

interface ProductSheetProps {
  /**
   * The product the user tapped, held by the host. Rendered as-is — the sheet performs
   * no fetch, so a cached feed opens the PDP offline (blueprint pdp.md §5).
   */
  product: Product | null;
  /** 0 = open at the variant-select layer (chip entry); 1 = open straight to the PDP. */
  initialIndex: 0 | 1;
  onClose: () => void;
}

/**
 * The single product surface. A gorhom BottomSheetModal with two snap points:
 * index 0 (45%) shows the "Select variant" overlay; tapping the product-row
 * chevron snaps to index 1 (85%) — the full PDP — while the overlay cross-fades
 * out (driven by animatedIndex). Card-body entries open directly at index 1.
 * Controlled by the host via the forwarded ref (present / dismiss / snapToIndex).
 */
export const ProductSheet = forwardRef<BottomSheetModal, ProductSheetProps>(
  ({ product, initialIndex, onClose }, ref) => {
    const innerRef = useRef<BottomSheetModal>(null);
    useImperativeHandle(ref, () => innerRef.current as BottomSheetModal, []);
    const insets = useSafeAreaInsets();
    const router = useRouter();
    const pathname = usePathname();

    const animatedIndex = useSharedValue<number>(initialIndex);
    // Entry intent: 1 while the variant-select layer owns this open (index-0 entry),
    // 0 for a direct PDP open. Gates the cross-fade so an index-1 entry never flashes
    // the variant overlay as animatedIndex sweeps -1 → 0 → 1 on the way up.
    const variantActive = useSharedValue<number>(initialIndex === 0 ? 1 : 0);
    const reduceMotion = useReducedMotion();
    const timing = useBottomSheetTimingConfigs({
      duration: reduceMotion ? 0 : MORPH_MS,
      easing: platformDefaultViewEasing,
    });

    const variantEntry = initialIndex === 0;
    // Does the variant overlay currently own interaction? Derived off the live
    // animatedIndex via useAnimatedReaction (below): one deduped boolean bridged to JS,
    // instead of thrashing the sheet subtree from an onAnimate→setState on every frame.
    // The overlay stays mounted the whole time (bottom-sheet always-mount rule); this
    // gates its pointerEvents/accessibility, and its inverse gates the PDP layer's.
    const [variantInteractive, setVariantInteractive] = useState(variantEntry);
    // Bound-product identity: null while closed, so every effect keyed on it re-fires on
    // the next open even when the same product is reopened.
    const productId = product?.id ?? null;
    const [variantId, setVariantId] = useState<string | null>(null);
    const [imageIndex, setImageIndex] = useState(0);
    // F-060: open. The sheet used to lead with the returns policy and the FSSAI licence expanded
    // while Highlights and the Description — the reason a person opens a product page — sat behind
    // a collapsed disclosure. The two boilerplate sections default the other way now
    // (`CollapsibleSection`), so the sheet leads with the product.
    const [detailsOpen, setDetailsOpen] = useState(true);
    // FIX — frozen PDP scroll (Fabric + RNGH 2.28 + gorhom v5.2): on first open the
    // scroll view's NativeViewGestureHandler can end up attached to a stale host view
    // (Fabric swaps the host during the open animation without refiring React refs), so
    // the content pan cancels every drag. Re-rendering the sheet subtree makes RNGH
    // revalidate each GestureDetector's view tag and re-send its relation config
    // (useDetectorUpdater), reattaching to the live view. Confirmed on device 2026-07-09:
    // gesture spy showed no native handler on the scroll view's live tag ("NO-NATIVE"),
    // and a manual resync re-render restored scrolling.
    const [, setResyncTick] = useState(0);
    const resyncGestures = useCallback(() => setResyncTick((t) => t + 1), []);
    useEffect(() => {
      if (!productId) return;
      // Once right after the content mounts, once after the open animation settles —
      // the host swap that orphans the handler happens inside that window.
      const t1 = setTimeout(resyncGestures, 80);
      const t2 = setTimeout(resyncGestures, MORPH_MS + 160);
      return () => {
        clearTimeout(t1);
        clearTimeout(t2);
      };
    }, [productId, resyncGestures]);

    // Per-product view state — reset whenever the sheet binds a (new) product.
    useEffect(() => {
      setImageIndex(0);
      setDetailsOpen(true);
      setVariantId(product?.variants[0]?.id ?? null);
    }, [product]);

    // Keep the entry-intent gate in sync with the committed entry index, and reset the
    // one-way morph latch whenever the sheet is (re)opened at a new product / index.
    useEffect(() => {
      variantActive.value = initialIndex === 0 ? 1 : 0;
      setVariantInteractive(initialIndex === 0);
    }, [initialIndex, productId, variantActive]);

    // Bridge the variant/PDP interactivity boolean off the UI thread, deduped so React
    // re-renders only when the surface actually flips (not on every animation frame).
    useAnimatedReaction(
      () => isVariantInteractive(animatedIndex.value, variantActive.value),
      (cur, prev) => {
        if (cur !== prev) runOnJS(setVariantInteractive)(cur);
      }
    );

    const onCarouselScroll = useCallback((e: NativeSyntheticEvent<NativeScrollEvent>) => {
      setImageIndex(Math.round(e.nativeEvent.contentOffset.x / SCREEN_WIDTH));
    }, []);

    const morphToPdp = useCallback(() => innerRef.current?.snapToIndex(1), []);

    // The sheet is a modal over the host screen, so the PLP can only be reached by closing it
    // first — pushing underneath leaves the sheet covering the destination. On that same PLP
    // there is nowhere to go, so no link is offered rather than stacking a duplicate route.
    const categoryId = product?.subcategoryId;
    const destination = categoryId ? (`/category/${categoryId}` as const) : null;
    const canExplore = destination !== null && destination !== pathname;
    const exploreCategory = useCallback(() => {
      if (!destination) return;
      innerRef.current?.dismiss();
      router.push(destination);
    }, [destination, router]);

    const selectedVariant: Variant | undefined =
      product?.variants.find((v) => v.id === variantId) ?? product?.variants[0];

    // Cross-fade math lives in ./productSheetMotion (pure worklets, unit-tested). The ✕
    // FAB (above the sheet) belongs to the variant state, so it shares the overlay's fade.
    const fabStyle = useAnimatedStyle(() => ({
      opacity: variantLayerOpacity(animatedIndex.value, variantActive.value),
    }));
    const variantLayerStyle = useAnimatedStyle(() => ({
      opacity: variantLayerOpacity(animatedIndex.value, variantActive.value),
    }));
    const pdpLayerStyle = useAnimatedStyle(() => ({
      opacity: pdpLayerOpacity(animatedIndex.value, variantActive.value),
    }));

    const flags = product ? pdpSections(product) : null;

    const renderHandle = useCallback(
      () => (
        <View style={{ alignItems: 'center' }}>
          {/* ✕ FAB belongs to the variant state only — non-interactive (and faded) elsewhere,
              so a full PDP can't be dismissed by tapping the invisible FAB at top-center. */}
          <Animated.View style={fabStyle} pointerEvents={variantInteractive ? 'auto' : 'none'}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Close"
              hitSlop={8}
              onPress={() => innerRef.current?.dismiss()}
              style={{
                position: 'absolute', top: -56, alignSelf: 'center',
                width: 44, height: 44, borderRadius: 22,
                backgroundColor: tokens.color.chrome,
                alignItems: 'center', justifyContent: 'center',
              }}
            >
              <Ionicons name="close" size={22} color={tokens.color.surface} />
            </Pressable>
          </Animated.View>
        </View>
      ),
      [fabStyle, variantInteractive]
    );

    const ready = !!product && !!selectedVariant;

    const pdpBody = ready ? (
      <PdpBody
        product={product!}
        selectedVariant={selectedVariant!}
        imageIndex={imageIndex}
        onCarouselScroll={onCarouselScroll}
        onSelectVariant={setVariantId}
        detailsOpen={detailsOpen}
        onToggleDetails={() => setDetailsOpen((o) => !o)}
        flags={flags!}
        onDismiss={() => innerRef.current?.dismiss()}
        onExploreCategory={canExplore ? exploreCategory : undefined}
      />
    ) : null;

    return (
      <SheetModal
        ref={innerRef}
        index={initialIndex}
        snapPoints={SNAP_POINTS}
        // The library defaults the container to role `adjustable` / label "Bottom Sheet", so a
        // screen reader announces the PDP as a seek bar and offers adjust-value gestures (F-059).
        // RN has no `dialog` role, so drop the role and name the surface after the product.
        accessibilityRole="none"
        accessibilityLabel={product?.name ?? 'Product'}
        animatedIndex={animatedIndex}
        animationConfigs={timing}
        enableDynamicSizing={false}
        // Rests the full-height sheet below the status bar; combined with the '100%' top
        // snap it keeps the resting position at 0 → FILL_PARENT → scrollable unlocked,
        // while content panning stays enabled so pull-down-at-scroll-top still dismisses.
        topInset={insets.top}
        enablePanDownToClose
        onDismiss={onClose}
        handleComponent={renderHandle}
      >
        {!ready ? null : variantEntry ? (
          // Variant entry: the PDP cross-fades in beneath the variant overlay, so it lives
          // in an opacity-animated wrapper. (The direct-open path below does NOT wrap, so
          // gorhom can link its content-panning pan to the scroll view's scroll gesture.)
          <View style={{ flex: 1 }}>
            <Animated.View
              style={[{ flex: 1 }, pdpLayerStyle]}
              pointerEvents={variantInteractive ? 'none' : 'auto'}
            >
              {pdpBody}
            </Animated.View>

            {/* Variant-select overlay — stays MOUNTED across the morph and fades out via
                variantLayerStyle; pointerEvents + accessibility gate off variantInteractive
                so it can't cover/intercept the scrollview once the PDP owns the surface. */}
            <Animated.View
              style={[
                {
                  position: 'absolute', top: 0, left: 0, right: 0,
                  backgroundColor: tokens.color.surface,
                  paddingHorizontal: 20, paddingTop: 8, paddingBottom: 24,
                },
                variantLayerStyle,
              ]}
              pointerEvents={variantInteractive ? 'auto' : 'none'}
              accessibilityElementsHidden={!variantInteractive}
              importantForAccessibility={variantInteractive ? 'auto' : 'no-hide-descendants'}
            >
              <VariantSelectLayer
                product={product!}
                selectedVariant={selectedVariant!}
                onSelectVariant={setVariantId}
                onMorph={morphToPdp}
              />
            </Animated.View>
          </View>
        ) : (
          // Direct PDP open (card body): render the scroll view as a DIRECT child
          // of the sheet — no flex/opacity wrapper. gorhom pairs its content-panning pan
          // with the scroll view's native scroll gesture (simultaneous) via the registered
          // scrollable; burying the scroll view under a wrapper left the two gestures
          // EXCLUSIVE, so the pan captured every drag and content never scrolled — only the
          // sheet's pull-to-dismiss responded. As a direct child the two are linked again.
          pdpBody
        )}
      </SheetModal>
    );
  }
);

ProductSheet.displayName = 'ProductSheet';

/** Index-0 compact layout: title, quantity, grid, product row (chevron → morph), action bar. */
function VariantSelectLayer({
  product, selectedVariant, onSelectVariant, onMorph,
}: {
  product: Product;
  selectedVariant: Variant;
  onSelectVariant: (id: string) => void;
  onMorph: () => void;
}) {
  return (
    <View>
      <Text className="font-figSemi text-ink" style={{ fontSize: 18 }}>Select variant</Text>
      <Text className="font-figMed text-ink2 text-sm mt-1">Quantity: {selectedVariant.label}</Text>

      {product.variants.length > 1 && (
        <View className="mt-3">
          <VariantOptionCards
            variants={product.variants}
            selectedId={selectedVariant.id}
            onSelect={onSelectVariant}
          />
        </View>
      )}

      <View className="border-b border-border mt-4" />

      {/* Product row — the morph affordance. Chevron signals "opens detail". */}
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`View ${product.name} details`}
        onPress={() => {
          hapticTap();
          onMorph();
        }}
        className="flex-row items-center mt-3"
      >
        <ProductArtwork
          name={product.name}
          source={product.images[0]}
          size={44}
          borderRadius={tokens.radius.tile}
        />
        <Text className="flex-1 font-figSemi text-ink ml-3" style={{ fontSize: 16 }} numberOfLines={1}>
          {product.name}
        </Text>
        <Ionicons name="chevron-forward" size={20} color={tokens.color.ink2} />
      </Pressable>

      <View className="flex-row items-center justify-between mt-4">
        <View>
          <View className="mt-0.5">
            <PriceBlock
              displayPrice={selectedVariant.displayPrice}
              displayOriginalPrice={selectedVariant.displayOriginalPrice}
              displayDiscount={selectedVariant.displayDiscount}
              unitLabel={selectedVariant.unitLabel}
            />
          </View>
        </View>
        <View style={{ width: 150 }}>
          {selectedVariant.inStock ? (
            <AddStepper product={product} variant={selectedVariant} size="wide" />
          ) : (
            <UnavailableVariantAction />
          )}
        </View>
      </View>
    </View>
  );
}

function UnavailableVariantAction() {
  return (
    <View
      accessibilityRole="text"
      accessibilityLabel="Sold out"
      className="h-12 rounded-btn bg-grouped items-center justify-center"
    >
      <Text className="font-figSemi text-ink2 text-base">Sold out</Text>
    </View>
  );
}

/** Index-1 full PDP scroll content. */
function PdpBody(props: {
  product: Product;
  selectedVariant: Variant;
  imageIndex: number;
  onCarouselScroll: (e: NativeSyntheticEvent<NativeScrollEvent>) => void;
  onSelectVariant: (id: string) => void;
  detailsOpen: boolean;
  onToggleDetails: () => void;
  flags: ReturnType<typeof pdpSections>;
  onDismiss: () => void;
  /** Undefined when the sheet is already open over that category's PLP; the link is then hidden. */
  onExploreCategory?: () => void;
}) {
  const {
    product, selectedVariant, imageIndex, onCarouselScroll,
    onSelectVariant, detailsOpen, onToggleDetails, flags, onDismiss, onExploreCategory,
  } = props;
  // Edge-to-edge is enforced (SDK 54) — the last section must clear the system
  // navigation area, so the scroll padding is inset-aware.
  const insets = useSafeAreaInsets();
  const reduceMotion = useReducedMotion();
  const carouselImages = product.images.length > 0 ? product.images : [undefined];

  // F-060, second half: expanding "View product details" revealed its content entirely below the
  // fold and left the tapped row exactly where it was, so the only feedback was the label
  // flipping. The row's own position does not change when the block opens, so scrolling it to the
  // top of the viewport on the same tap is enough to bring the first lines of the revealed content
  // into view. `layout.y` is parent-relative, hence the two offsets.
  const scrollRef = useRef<BottomSheetScrollViewMethods>(null);
  const bodyTop = useRef(0);
  const detailsRowTop = useRef(0);
  const toggleDetails = useCallback(() => {
    hapticTap();
    if (!detailsOpen) {
      scrollRef.current?.scrollTo({
        y: Math.max(bodyTop.current + detailsRowTop.current - DETAILS_REVEAL_INSET, 0),
        animated: !reduceMotion,
      });
    }
    onToggleDetails();
  }, [detailsOpen, onToggleDetails, reduceMotion]);

  // Every carousel page was product photography — remote pages included — so the whole
  // carousel renders the artwork tile. Paging geometry is unchanged.
  const renderCarouselItem = useCallback(
    ({ item }: { item: string | undefined }) => (
      <ProductArtwork
        name={product.name}
        source={item}
        style={{ width: SCREEN_WIDTH, height: CAROUSEL_HEIGHT }}
      />
    ),
    [product.name]
  );

  return (
    // flex:1 gives the scroll view a bounded viewport (a bare RN ScrollView grows to its
    // content and would have no scroll range). The scroll UNLOCK itself comes from the
    // sheet resting at FILL_PARENT — see the modal's '100%' top snap + topInset.
    <BottomSheetScrollView
      ref={scrollRef}
      style={{ flex: 1 }}
      showsVerticalScrollIndicator={false}
      contentContainerStyle={{ paddingBottom: insets.bottom + 40 }}
    >
      <View>
        <FlatList
          data={carouselImages}
          keyExtractor={(uri, i) => `${uri ?? 'placeholder'}-${i}`}
          horizontal
          pagingEnabled
          showsHorizontalScrollIndicator={false}
          onMomentumScrollEnd={onCarouselScroll}
          getItemLayout={getCarouselItemLayout}
          renderItem={renderCarouselItem}
        />
        {/* "Close", not "Collapse" (F-059) — it dismisses the sheet, it does not shrink it. */}
        <CarouselFab icon="chevron-down" accessibilityLabel="Close" onPress={onDismiss} style={{ top: 12, left: 12 }} />
        {/* No Save or Share FABs. Both were handler-less Pressables carrying `role="button"`, so
            TalkBack promised an action the app never performed. Neither has anything behind it:
            nothing in the build stores a saved item (the Wishlist page is a server-authored empty
            state), and the PDP is a sheet with no route, so a share has no link to carry. They go
            back when a wishlist and a product URL exist — a missing control costs less than a
            dead one. */}
        {product.images.length > 1 && (
          <View className="flex-row justify-center mt-3" style={{ gap: 6 }}>
            {product.images.map((uri, i) => (
              <View
                key={`${uri}-dot-${i}`}
                className={`h-1.5 rounded-full ${i === imageIndex ? 'bg-primary' : 'bg-border'}`}
                style={{ width: i === imageIndex ? 16 : 6 }}
              />
            ))}
          </View>
        )}
      </View>

      <View
        className="px-4 mt-4"
        onLayout={({ nativeEvent }) => {
          bodyTop.current = nativeEvent.layout.y;
        }}
      >
        {/* Rating meta row — plain "4.6 (33.1k)" text under the hero (real PDP treatment),
            not a dark overlay pill on the image. Shared with the product card since F-053. */}
        {flags.hasRating && product.rating && (
          <View className="mb-2">
            <RatingRow value={product.rating.value} count={product.rating.count} />
          </View>
        )}

        {/* Was the most link-looking thing on the sheet and had no `onPress` at all. It names the
            category now rather than the brand, because the category PLP is the listing that
            exists — nothing in the app lists a brand. Absent when that listing is the screen the
            sheet is already sitting on: pushing it again stacked two identical routes and made
            the back button look broken. */}
        {onExploreCategory ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Explore this category"
            hitSlop={tokens.hitSlop.compactText}
            onPress={() => {
              hapticTap();
              onExploreCategory();
            }}
            className="flex-row items-center self-start"
            style={{ gap: 2 }}
          >
            <Text className="font-figSemi text-accentInk text-sm">Explore this category</Text>
            <Ionicons name="chevron-forward" size={14} color={tokens.color.accentInk} />
          </Pressable>
        ) : null}

        <Text className="font-figBold text-ink mt-2" style={{ fontSize: 20, lineHeight: 26 }}>
          {product.name}
        </Text>
        {flags.hasTagline && (
          <Text className="font-fig text-ink2 text-sm mt-1">{product.tagline}</Text>
        )}
        <Text className="font-fig text-ink2 text-sm mt-1">{selectedVariant.label}</Text>

        {product.variants.length > 1 && (
          <View className="mt-3">
            <VariantOptionCards
              variants={product.variants}
              selectedId={selectedVariant.id}
              onSelect={onSelectVariant}
            />
          </View>
        )}

        <View className="flex-row items-center justify-between mt-2">
          <PriceBlock
            displayPrice={selectedVariant.displayPrice}
            displayOriginalPrice={selectedVariant.displayOriginalPrice}
            displayDiscount={selectedVariant.displayDiscount}
            unitLabel={selectedVariant.unitLabel}
            size="lg"
          />
          <View style={{ width: 150 }}>
            {selectedVariant.inStock ? (
              <AddStepper product={product} variant={selectedVariant} size="wide" />
            ) : (
              <UnavailableVariantAction />
            )}
          </View>
        </View>

        <LinearGradient
          colors={['#FBE7D4', '#F1E4F4']}
          start={{ x: 0, y: 0 }}
          end={{ x: 1, y: 0 }}
          style={{
            borderRadius: tokens.radius.card, flexDirection: 'row', alignItems: 'center',
            paddingHorizontal: 12, paddingVertical: 12, gap: 10, marginTop: 20,
          }}
        >
          <Ionicons name="card" size={20} color={tokens.color.alert} />
          <Text className="flex-1 font-figMed text-ink text-sm">
            Get up to <Text className="text-savings font-figSemi">10%</Text> cashback with {BRAND.bank} Cards
          </Text>
          <Ionicons name="chevron-forward" size={16} color={tokens.color.accentInk} />
        </LinearGradient>

        {flags.hasAnyDetails && (
          <>
            <Pressable
              accessibilityRole="button"
              accessibilityState={{ expanded: detailsOpen }}
              accessibilityLabel={detailsOpen ? 'Hide product details' : 'View product details'}
              onPress={toggleDetails}
              onLayout={({ nativeEvent }) => {
                detailsRowTop.current = nativeEvent.layout.y;
              }}
              className="flex-row items-center justify-center py-3 mt-2"
              style={{ gap: 6 }}
            >
              <Text className="font-figBold text-accentInk text-base">
                {detailsOpen ? 'Hide product details' : 'View product details'}
              </Text>
              <Ionicons name={detailsOpen ? 'chevron-up' : 'chevron-down'} size={18} color={tokens.color.accentInk} />
            </Pressable>

            {detailsOpen && (
              <View>
                <View className="flex-row rounded-card border border-border mt-1">
                  {/* F-052: was "72 Hours" / "Refund*" — a generic badge stating a refund window
                      130 px above a per-category policy that says "report quality issues within 24
                      hours", with an asterisk whose footnote does not exist anywhere on the sheet.
                      The badge has no per-category source to read from, so it states no window and
                      no condition; the policy section below is the single place a window is
                      claimed. No number here means nothing here can contradict it. */}
                  <TrustBadge icon="refresh-outline" title="Easy" caption="Refunds" divider />
                  <TrustBadge icon="bicycle-outline" title="Fast" caption="Delivery" divider />
                  <TrustBadge icon="headset-outline" title="24/7" caption="Support" />
                </View>

                {flags.hasHighlights && product.highlights && (
                  <>
                    <Text className="font-figSemi text-ink text-lg mt-6 mb-2">Highlights</Text>
                    <View className="rounded-card overflow-hidden border border-border">
                      {product.highlights.map((row, i) => (
                        <View key={row.label} className={`flex-row px-3 py-2.5 ${i % 2 === 0 ? 'bg-grouped' : 'bg-surface'}`}>
                          <Text className="font-figMed text-ink2 text-sm" style={{ width: 120 }}>{row.label}</Text>
                          <Text className="flex-1 font-figMed text-ink text-sm">{row.value}</Text>
                        </View>
                      ))}
                    </View>
                  </>
                )}

                {flags.hasKeyFeatures && product.keyFeatures && (
                  <>
                    <Text className="font-figSemi text-ink text-lg mt-6 mb-2">Key features</Text>
                    <View style={{ gap: 6 }}>
                      {product.keyFeatures.map((feat) => (
                        <View key={feat} className="flex-row" style={{ gap: 8 }}>
                          <Text className="font-figBold text-accentInk">•</Text>
                          <Text className="flex-1 font-fig text-ink2 text-sm" style={{ lineHeight: 20 }}>{feat}</Text>
                        </View>
                      ))}
                    </View>
                  </>
                )}

                <Text className="font-figSemi text-ink text-lg mt-6 mb-2">Description</Text>
                <Text className="font-fig text-ink2 text-sm" style={{ lineHeight: 20 }}>
                  Freshly sourced and quality-checked, {product.name} is delivered fast to your door.
                  Store as recommended for the best taste and shelf life.
                </Text>
              </View>
            )}
          </>
        )}
      </View>

      {/* No Similar-products rail: per blueprint pdp.md §5 it may render only from a
          server-supplied SYS-01 card, never from a client-side category query. Nothing
          supplies one today, and absence occupies no space. */}

      <View className="px-4">
        {/* Returns & Refund Policy — real per-SKU copy when present, else a shared link. */}
        <CollapsibleSection title="Returns & refund policy">
          {flags.hasReturns ? (
            <Text className="font-fig text-ink2 text-sm" style={{ lineHeight: 22 }}>{product.returnsPolicy}</Text>
          ) : (
            <Pressable accessibilityRole="button" accessibilityLabel="View store returns policy">
              <Text className="font-figSemi text-accentInk text-sm">View store returns &amp; refund policy →</Text>
            </Pressable>
          )}
        </CollapsibleSection>

        {flags.hasSeller && product.seller && (
          <CollapsibleSection title="Seller details">
            <Text className="font-fig text-ink2 text-sm" style={{ lineHeight: 22 }}>Seller Name: {product.seller.name}</Text>
            <Text className="font-fig text-ink2 text-sm mt-2" style={{ lineHeight: 22 }}>FSSAI Number: {product.seller.fssai}</Text>
          </CollapsibleSection>
        )}
      </View>
    </BottomSheetScrollView>
  );
}

function CarouselFab({
  icon, accessibilityLabel, onPress, style,
}: {
  icon: keyof typeof Ionicons.glyphMap;
  accessibilityLabel: string;
  /** Required: a FAB that renders `role="button"` and does nothing is what F-105 was. */
  onPress: () => void;
  style?: { top?: number; left?: number; right?: number };
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      hitSlop={6}
      onPress={() => {
        hapticTap();
        onPress();
      }}
      style={{
        position: style ? 'absolute' : 'relative', ...style,
        width: 34, height: 34, borderRadius: 17,
        backgroundColor: withAlpha(tokens.color.surface, 0.75),
        alignItems: 'center', justifyContent: 'center',
      }}
    >
      <Ionicons name={icon} size={18} color={tokens.color.ink} />
    </Pressable>
  );
}

function TrustBadge({
  icon, title, caption, divider,
}: {
  icon: keyof typeof Ionicons.glyphMap;
  title: string; caption: string; divider?: boolean;
}) {
  return (
    <View className={`flex-1 items-center py-3 ${divider ? 'border-r border-border' : ''}`}>
      <Ionicons name={icon} size={22} color={tokens.color.ink} />
      <Text className="font-figSemi text-ink text-sm mt-1">{title}</Text>
      <Text className="font-fig text-ink2 text-xs">{caption}</Text>
    </View>
  );
}

function CollapsibleSection({ title, children }: { title: string; children: ReactNode }) {
  // Collapsed by default (F-060). Both call sites are legal boilerplate — the returns policy and
  // the seller's FSSAI licence — and having them open while the product's own details were shut
  // is what made the sheet lead with the small print.
  const [open, setOpen] = useState(false);
  return (
    <View className="border-t border-border mt-6 pt-4">
      <Pressable
        accessibilityRole="button"
        accessibilityState={{ expanded: open }}
        accessibilityLabel={title}
        // A full-width row that *looks* generous but is only its line box tall: the user aims at
        // the middle, between the title and the chevron, and hits nothing (F-114).
        hitSlop={tokens.hitSlop.compactText}
        onPress={() => {
          hapticTap();
          setOpen((o) => !o);
        }}
        className="flex-row items-center justify-between"
      >
        <Text className="font-figSemi text-ink text-lg">{title}</Text>
        <Ionicons name={open ? 'chevron-up' : 'chevron-down'} size={20} color={tokens.color.ink2} />
      </Pressable>
      {open && <View className="mt-3">{children}</View>}
    </View>
  );
}
