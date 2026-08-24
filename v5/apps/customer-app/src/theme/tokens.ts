// `withAlpha` is a hoisted function declaration (bottom of file), so these evaluate fine here.
const RIPPLE_ON_DARK = withAlpha('#FFFFFF', 0.16);
const RIPPLE_ON_LIGHT = withAlpha('#02060C', 0.08);

export const tokens = {
  color: {
    // Brand = near-black chrome + hot-amber accent. The chrome is restrained and carries
    // no colour of its own; the CONTENT carries it. So `chrome` is every large brand
    // field (home header, tab bar, dark sheets) and `primary` is the accent that lands on
    // top of the white feed — CTAs, ADD, active states, links.
    //
    // The accent is fenced by de-brand on BOTH sides: the vendor owns the red-orange lane
    // from its 255/82/0 primary up through its 250/60/90 alert, so that whole band is
    // closed. #FF8A00 clears the lower fence by 56 on green and is its own hue — do NOT
    // warm it back toward red.
    //
    // Contrast, measured (WCAG 2.1): white on `chrome` 17.7:1; `chrome` ink on `primary`
    // 7.5:1; `primary` on `chrome` 7.5:1. White on `primary` is only 2.36:1 — amber is a
    // LIGHT colour, so an amber fill takes a dark label, never a white one.
    primary: '#FF8A00',
    /** The only legal label colour on a `primary` fill. White on amber is 2.36:1. */
    onPrimary: '#18181B',
    /**
     * The accent as INK. `primary` is a fill colour: it only ever reads with a dark label
     * sitting on it. The moment amber becomes the mark itself — link text, a glyph, a 1 dp
     * outline, an indicator ring — it is being read AGAINST a light surface, and #FF8A00 is
     * 2.36:1 on white. Measured (WCAG 2.1) on every light surface this lands on:
     * white 5.24:1, `tileBg` 4.90:1, `tileSelected` 4.72:1, `grouped` 4.61:1 — all clear
     * 4.5:1, so it is legal for body-size text, not just large. Its hue is 32.56° against
     * `primary`'s 32.47°: this is the accent darkened in place, one hair AWAY from the
     * fenced red-orange lane (Swiggy 255/82/0 is 19.29°), never warmed toward it.
     */
    accentInk: '#A45900',
    chrome: '#18181B',
    chromeDeep: '#0E0E10',
    // Body/ink reconciled to the reference DLS palette (see docs/):
    // colorFillPrimary/charcoalGrey = cool blue-charcoal, not a neutral grey.
    ink: '#3E4152',
    ink2: '#7E818C', // colorFillSecondary
    strike: '#93959F', // blackGrape50 (blue-tinted MRP strike)
    positive: '#0B5B3B', // Zapna positive/rating green
    savings: '#0B5B3B', // Zapna savings green
    alert: '#E53554', // color_negative / errorRed1
    soldOut: '#C43D5B', // Zapna sold-out stamp
    surface: '#FFFFFF',
    darkPopover: '#02060C',
    darkPopoverDivider: withAlpha('#FFFFFF', 0.15),
    /** Modal isolation for native Cart sheets and menus. */
    cartScrim: withAlpha('#02060C', 0.52),
    // Press feedback. NativeWind's jsx transform swallows Pressable's
    // `style={({ pressed }) => ...}` form, so press state is a native ripple.
    // Raw colours only — spend them through `tokens.ripple` below, never by hand: an
    // `android_ripple` without `foreground: true` is silently inert on this RN. See there.
    rippleOnDark: RIPPLE_ON_DARK,
    rippleOnLight: RIPPLE_ON_LIGHT,
    grouped: '#F0F0F5', // dls anti-flash grouped bg
    tileBg: '#FFF6EB',
    tileBgTransparent: '#FFF6EB00',
    // PLP sidebar selected image-tile tint (W4-1): primary @ ~8% over white.
    tileSelected: '#FFF1E0',
    // "Frequently bought together" band (W4-7): very light cyan fill + aqua notch line.
    fbtBand: '#E6F9FB',
    fbtLine: '#28C7D6',
    // Empty-cart delivery nudge: a restrained Zapna mint wash, distinct from source branding.
    freeDeliveryEdge: '#F2FAFA',
    freeDeliveryCenter: '#DDF4F2',
    // Home quick-tab skins (W3-1): per-tab header/tile tint + accent.
    freshSkin: '#D1E8DA',
    megaSkin: '#82097E',
    megaTint: '#F1E4F0',
    teal: '#0B5B3B',
    saverStart: '#13A64E',
    saverEnd: '#BCF134',
    saverBtn: '#00A068',
    oneMint: '#C8EED8',
    border: '#E4E4E7',
    // Role tokens reconciled from the reference DLS palette (see docs/):
    divider: '#E9E9EB', // real row separator (divider_color) — lighter/thinner than `border`
    dividerTransparent: '#E9E9EB00',
    hint: '#B0B1BB', // placeholder / hint text (colorFillHint)
    disabled: '#D6D6DB', // disabled fill (colorFillDisabled)
    star: '#FFC400', // rating star fill (rating_fill_color)
    ratingBg: '#F1FDF8', // light-green rating pill bg (rating_bg_default)
    // FSSAI food-type marks (#27): veg reuses `savings`; non-veg uses `nonveg`.
    nonveg: '#E43B4F', // non-veg mark red (fillColor #e43b4f)

    // --- Onboarding (blueprint §1.2). Every value is a DLS semantic colour already
    // composited over its real background, so builders use a flat hex, never alpha layers.

    // DLS emphasis ramp, composited on WHITE (slate = #02060C).
    inkMax: '#171A1F', // slateAlpha92 — screen titles, row labels, place names, notif headline
    inkMuted: '#696A6E', // slateAlpha60 — address body, chip labels, sub-lines, notif subtitle
    inkFaint: '#8D8F92', // slateAlpha45 — search placeholder, legal-footer body
    // DLS low-emphasis composited on the GROUPED background (#F0F0F5), not white.
    sectionLbl: '#86878B', // SAVED ADDRESSES / RECENTLY SEARCHED
    // border_secondary (#2602060C) on white — every 1dp outline in onboarding.
    hairline: '#DADBDD',
    tileGrey: '#F2F2F2', // #0D02060C on white — the 48x42 address icon tile
    selectedBg: '#DDFBEF', // positiveSub — SELECTED badge fill (text uses `savings`)
    alertSub: '#FFECEF', // errorRed2 — map "zoom in" warning box fill (text uses `alert`)
    // Login skip pill: rgba(255,255,255,0.12) over `chrome`, pre-composited. A WHITE
    // scrim, not the black one this was — a 15% black veil over near-black is invisible.
    skipFill: '#343436',
    brandDeep: '#D97200', // deeper accent: brand mark, pressed fills, gradient end
    // Local authentication controls. These are deliberately separate from generic
    // onboarding controls: the reference uses a lighter disabled fill than the shopping
    // surface, and its own grey for the unfocused verification slots. The focused field
    // outline is the accent — as `accentInk`, because a focus ring is read against the white
    // sheet, and `primary` is 2.36:1 there.
    authOtpOutline: '#B3B4B6',
    authDisabled: '#EBEBEB',
    authDisabledLabel: '#838488',
    authResendDisabledLabel: '#A5A6AA',
    // Fake-map palette (from the APK's address_map_v5.json map style).
    mapBase: '#FAFAFA',
    mapRoad: '#EAEBF1',
    mapWater: '#CCE6F0',
    mapLabel: '#898990', // POI label text
    mapPoi: '#9899A0', // POI icon / marker ring
  },
  radius: {
    card: 16,
    btn: 12,
    sheet: 24,
    chip: 18,
    pill: 999,
    tile: 10,
    freeDeliveryStripTop: 16,
    // Small thumbnail radii, previously inline literals. `thumbFrame`/`thumbArt` are the
    // recovered cart-pill anatomy (6 dp outer frame, 5 dp inner artwork; see
    // compactCartLayout); `thumbTile` is the 40 dp order/list row thumbnail.
    thumbFrame: 6,
    thumbArt: 5,
    thumbTile: 8,
    cartItemImage: 8,
    /** The corner-tag family's smallest radius — the PLP rail's STORE tag (F-110). */
    microBadge: 4,
    addressFormCard: 16,
    addressFormField: 12,
    addressFormCheckbox: 4,
    addressFormType: 20,
    addressSearch: 12, // cornerRadiusS under the source light theme (saved-address.md §C.3)
  },

  space: {
    screenHorizontal: 32,
    stateGap: 8,
    freeDeliveryStripInset: 8,
    feedEdge: 16,
    plpRailGap: 8,
    // The 4-dp rhythm (home.md §0). Adjacent captured card bounds leave 7.6190 dp, so the
    // shipped gap is 8 everywhere rather than a per-surface value; plp.md §1 requires the
    // same 16 dp row gap.
    gridColumnGap: 8,
    gridRowGap: 16,
    // home.md §1. [P] peek target for the product rail's 4th card; the evidence card node
    // is [M] x 341.7143, w 69.7143.
    homeRailPeek: 70,
    plpGridColumnGap: 8,
    plpBodyTop: 4,
    plpBodyBottom: 120,
    plpEmptyStateTop: 80,
    fbtNotchHalfWidth: 30,
    fbtLineWidth: 2,
    tileInset: 9,
    tileLabelGap: 8,
    bannerContent: 20,
    bannerTop: 24,
    categoriesToolbarTop: 12,
    categoriesToolbarBottom: 10,
    categoriesSectionTop: 12,
    categoriesFooterTop: 24,
    categoriesFooterBottom: 24,
    categoriesFooterCopyTop: 8,
    categoriesFooterHeartGap: 4,
    sheetHorizontal: 20,
    sheetBottom: 24,
    sheetTitleTop: 4,
    sheetTitleGap: 12,
    checkoutTabGap: 18,
    checkoutTabUnderlineGap: 6,
    paymentRowInset: 14,
    paymentSubGap: 2,
    touchTargetInset: 4,
    homeBottomBarItemGap: 2,
    homeBottomBarShadowOffset: -2,
    /** F-039. The bar's shadow rises into the feed; a pill floating over it casts downward. */
    homeBackToTopShadowOffset: 2,
    // account.md §1.
    accountBlockGap: 16, // [M] 16 exact — membership card -> tiles
    accountSectionGap: 32, // [M] 32.8 -> [P] 32 — last row -> PAST ORDERS
    // saved-address.md §C.3. Snapshot px ÷ 2.625 (§C.1), or a Compose/XML literal where named.
    // The three `addressEmpty*` values in §C.3 are deliberately absent: the spec calls them
    // "not permission to ship that state" while the search-empty pixels stay [needs-state].
    addressScreenInset: 16, // search/CTA 42 px
    addressSearchTop: 20, // 53 px
    addressSearchBottom: 16, // 42 px
    addressSearchInnerStart: 15, // XML literal
    addressSearchInnerEnd: 19, // XML literal
    addressSearchIconGap: 6, // XML text margins
    addressSearchVertical: 12, // XML text padding
    addressSectionInset: 16, // Compose header padding; label x=42 px
    addressRowStart: 20, // Compose row padding; row x=53 px
    addressRowTop: 20,
    addressRowEnd: 16,
    addressRowIconTop: 5, // Compose icon modifier
    addressRowTextGap: 10, // icon -> text column
    addressRowTextInset: 6, // title/detail/contact/action start
    addressDetailTop: 8,
    addressContactTop: 6,
    addressActionTop: 10,
    addressActionBottom: 20,
    addressActionGap: 24, // Edit -> Delete
    addressAddOuter: 16,
    addressAddHorizontal: 16,
    addressAddVertical: 10,
    // Live address-detail form, measured from the Android reference at 3x density.
    // These are deliberately separate from the saved-address list tokens above: the
    // detail form belongs to the newer DLS surface and uses a tighter 14dp outer inset.
    addressFormInset: 16,
    addressFormHeaderInset: 16,
    addressFormHeaderGap: 6,
    addressFormTop: 18,
    addressFormTitleGap: 6,
    addressFormSectionGap: 20,
    addressFormCardInset: 12,
    addressFormReceiverFieldsTop: 18,
    addressFormFieldGap: 15,
    addressFormTypeGap: 18,
    addressFormAccountGap: 8,
    addressFormPhotoTextInset: 12,
    addressFormSaveTop: 29,
    addressFormBottom: 24,
    // Cart live blueprint §C.5. These aliases keep the recovered rhythm named at the
    // feature boundary while remaining equal to the established 4/8dp scale.
    cartEdge: 16,
    cartSectionGap: 16,
    cartRowGap: 8,
    cartTextGap: 2,
    cartStoreHeaderBottom: 12,
    cartFooterGap: 12,
  },

  hitSlop: {
    icon16: 14,
    icon22: 11,
    icon20: 12,
    icon19: 13,
    compactText: 15,
    row40: { top: 2, bottom: 2, left: 0, right: 0 },
    filterPill: { top: 6, bottom: 6, left: 4, right: 4 },
  },

  /**
   * Android press + focus feedback, ready to spend as a `Pressable` `android_ripple` prop.
   *
   * **`foreground: true` is load-bearing, not taste.** React Native 0.81 ships
   * `enableNewBackgroundAndBorderDrawables` defaulted ON
   * (`ReactNativeFeatureFlagsDefaults.kt:86`), and on that path
   * `BackgroundStyleApplicator.setFeedbackUnderlay` builds the composite carrying the ripple
   * and then **discards the return value without assigning it to the view**
   * (`BackgroundStyleApplicator.kt:338-345` — the `else` branch assigns `view.background`,
   * the taken branch does not). So a default `android_ripple` is constructed and thrown away:
   * inert. Only `nativeForegroundAndroid` still lands on the view
   * (`ReactViewManager.kt:264-268`), and that is what `foreground: true` selects
   * (`useAndroidRippleForView.js:73-77`).
   *
   * The same discarded drawable is why Android paints its own focus highlight over our
   * controls. With nothing stateful on the view, `View.isDefaultFocusHighlightNeeded()` holds,
   * and any focusable view that takes focus out of touch mode — which happens app-wide the
   * moment the IME closes and `ReactEditText.clearFocus()` asks the root to re-home focus —
   * gets `default_focus_highlight` drawn on it: an unstyled grey rect at the view's exact
   * square bounds, ignoring our radii. `RippleDrawable` reports
   * `hasFocusStateSpecified() == true`, so a foreground ripple both suppresses that default
   * and supplies the indicator itself, shaped and coloured by us, for press and focus alike.
   * `focusable` and the a11y role are untouched, so keyboard and TalkBack order do not move.
   */
  ripple: {
    onLight: { color: RIPPLE_ON_LIGHT, foreground: true },
    /** Icon buttons: an unbounded circle, not a rect clipped to the glyph's tight box. */
    iconOnLight: { color: RIPPLE_ON_LIGHT, borderless: true, foreground: true },
    /** The same pair on a `chrome`/`primary` fill, where an 8% black wash is invisible. */
    onDark: { color: RIPPLE_ON_DARK, foreground: true },
    iconOnDark: { color: RIPPLE_ON_DARK, borderless: true, foreground: true },
  },

  media: {
    bannerAspectRatio: 9 / 16,
    bannerTextMaxWidth: '68%',
    categoriesStoreCardAspectRatio: 267 / 359,
    categoriesCategoryImageAspectRatio: 233 / 263,
    categoriesSkeletonTitleWidth: '60%',
    categoriesSkeletonSectionTitleWidth: '48%',
    fbtCardWidthRatio: 0.34,
    /** Neutral low-detail placeholder for server-authored remote feed media. */
    remotePlaceholderBlurhash: 'L6Pj0^j[00of~qay9Fay00ay?bay',
  },
  opacity: {
    hidden: 0,
    skeletonMin: 0.4,
    disabled: 0.5,
    pressed: 0.86,
    bottomBarShadow: 0.08,
    skeletonMax: 1,
    cartUnserviceable: 0.5,
    cartScrim: 0.52,
  },
  motion: {
    imageTransition: 150,
    skeletonPulse: 600,
    backToTopThresholdMultiplier: 5,
    backToTopFadeDistance: 36,
    categoriesTilePress: 50,
    categoriesTabPressIn: 100,
    categoriesTabPressOut: 300,
    categoriesTabPressedScale: 0.9,
    homeBottomTabPress: 100,
    homeBottomTabRestore: 300,
    categoriesShimmerLoop: 1500,
    categoriesCartBar: 500,
    // saved-address.md §F.2/§F.3 — recovered Compose AnimationSpec literals, not inferred.
    // The generic `Skeleton` pulses at 600 ms; §H.3 rules that this screen uses the recovered
    // 2000 ms shimmer instead, so the value travels as a token rather than a second primitive.
    addressLoaderShimmer: 2000,
    addressShimmerStart: 0,
    addressShimmerEnd: 1000,
    repeatForever: -1,
    restartNotReverse: false,
    /** FastOutSlowIn. Kept as the raw cubic so `tokens.ts` imports no animation library. */
    addressFastOutSlowInCubic: [0.4, 0, 0.2, 1],
    // Cart mobile-web measurements translated to UI-thread native motion.
    cartStepperReveal: 200,
    cartDialogScaleIn: 100,
    cartDialogScaleOut: 100,
    cartScrim: 300,
    cartSkeletonPulse: 1200,
    cartProgressWipe: 1500,
    cartBottomSheet: 250,
    cartOosSheet: 250,
    cartSavingsStrip: 500,
    /** The Cart clone's skeleton cross-fading out once its document has parsed and painted. */
    cartCloneReveal: 200,
    /**
     * Strand guard, not a target. The reveal is driven by the document telling us it parsed; if
     * that message never arrives the WebView is shown anyway, because a half-drawn cart is worth
     * more than a skeleton that never leaves.
     */
    cartCloneRevealTimeout: 8000,

    // --- Shopping-loop motion recovered live from the reference app
    // (`docs/live/_evidence/anim/_ANIMATION-PARAMS.md`, replayed into the per-screen
    // `docs/live-blueprint/*.md` motion tables). Every number below is a MEASURED runtime
    // duration. Where the capture recovered a duration but not the property target it drove,
    // that is said so on the token — the duration still travels, the target never gets
    // invented (`00-FORMAT.md`).

    /** Native route pair, right-to-left push and its reverse. plp.md §F.2, search.md §F.2, home.md §C.3, `[E-MOTION]`. */
    routePush: 200,
    /** The same push measured on the collection route. wishlist.md §F.2, `[E-MOTION]`, `[E-MOTION-RAW]`. */
    collectionRoutePush: 200,

    /**
     * Product-tile press animator. plp.md §F.5, `[E-MOTION-RAW]`.
     * The tile's scale TARGET was not captured — §F.5 says so in as many words — so nothing
     * scales. §F.5's alternative is to "retain the shared atom's already verified press
     * treatment", which here is `opacity.pressed`; this token times it. See `lib/motion.ts`.
     */
    productPress: 50,
    /** Row-press translationZ animator. wishlist.md §F.3, `[E-MOTION]`, `[E-MOTION-RAW]`. Same rule: elevation target uncaptured, so the shared press treatment carries it. */
    listItemElevationFeedback: 120,
    /**
     * Home press-dispatch translationZ (120 ms) and MXN grid-outline draw (80 ms).
     * home.md §C.3, `[E-MOTION]`, `[E-MOTION-RAW]` — but §F.4 gates them: "use the measured
     * durations only after the targets are recovered". Named so the blueprint↔token contract
     * is closed; deliberately NOT consumed yet, and Zapna renders no grid outline at all.
     */
    homeTileElevation: 120,
    homeGridOutline: 80,

    /** Filter sheet + its scrim, both tracks. plp.md §F.3, `[E-MOTION-RAW]`. */
    filterSheet: 300,
    /** Sort surface open controller. plp.md §F.4, `[E-MOTION-RAW]`. */
    sortOpen: 200,
    /** Sort content reveal (alpha→1, scale→1). plp.md §F.4, `[E-MOTION-RAW]`. Zapna's sort is a sheet, not the source's anchored dropdown, so only the alpha track is applied. */
    sortScaleIn: 300,
    /** Sort content dismiss (alpha→0, scale→0.5). plp.md §F.4, `[E-MOTION-RAW]`. Alpha track only, as above. */
    sortDismiss: 200,

    /**
     * Search-hint cross-fade — one measured 400 ms half, named once per asserting surface the
     * way the blueprints assert it (home.md §F.2 `homeHintHalf`, search-results.md §F
     * `searchHintSwap`, wishlist.md §F.4 `searchHintHalf`). `[E-MOTION]`, `[E-MOTION-RAW]`.
     * Only Home renders an animated hint: the Search route swaps a native TextInput
     * placeholder (no animatable surface) and wishlist.md rules its telemetry unrendered.
     */
    homeHintHalf: 400,
    searchHintSwap: 400,
    searchHintHalf: 400,

    /** PDP present translation track. pdp.md §G.1, `[E-MOTION-RAW]`. Replaces the invented 600 ms product-sheet morph (F-121). */
    pdpFlipTranslateIn: 300,

    // --- Batch 9: the rest of the declared-but-absent motion surface.
    // Same doctrine as the block above — every number is a MEASURED literal (a decompiled
    // Compose/tween constant, a captured mobile-web CSS declaration, or a Compose platform
    // default), carrying its blueprint citation and evidence tag. Where the capture recovered a
    // duration but no target, the token says so and stays unconsumed rather than acquiring an
    // invented end state (`00-FORMAT.md`).

    /**
     * account.md §F.2, `[E-MOTION-HEADER]` — `animateFloatAsState(tween(200 ms, LinearEasing))`
     * at `header/e1.java:482,746`, `m0.java:358`, `u0.java:165`. Curve is `Easing.linear`, and
     * unusually the *targets* were captured too: `0 deg` collapsed, `180 deg` expanded.
     * Unconsumed: Zapna's Account renders no expand/collapse disclosure. `MembershipCard`
     * deliberately drops the source's trailing glyph, and §F.4 rules the panel height animation
     * itself `[needs-motion]`, so there is nothing for the rotation to accompany.
     */
    accountChevron: 200,
    accountChevronCollapsed: 0,
    accountChevronExpanded: 180,
    /**
     * account.md §F.2, `[E-MOTION-SCREEN]` — four literal `tween(600 ms)` specs at
     * `screen/e0.java:428-442` (fadeIn + slideIn enter, slideOut + fadeOut exit).
     * Unconsumed: §F.3 withholds the slide displacement (`[needs-motion]`) and hands route
     * navigation to the native stack, which already owns Zapna's Account push. Fading the
     * screen body on top of that would double the platform transition, not reproduce it.
     */
    accountScreen: 600,
    /**
     * Compose's platform-default FastOutSlowIn, `cubic-bezier(0.4, 0, 0.2, 1)`. account.md §F.2,
     * `[E-MOTION]`. Numerically identical to `addressFastOutSlowInCubic` — one platform curve
     * asserted by two blueprints; a test pins them together so they cannot drift apart.
     */
    accountFastOutSlowIn: [0.4, 0, 0.2, 1],

    /**
     * address-selector.md §F.2, `[E-MOTION]` — the preserved Compose default-spring literal
     * (`animateFloatAsState`, damping ratio 1, stiffness 1500, nine call sites). `damping` is the
     * Reanimated conversion `2 × mass × √(stiffness × mass)` = 77.46, which keeps the source's
     * critical damping; `mass: 1` is Compose's own default and exists only for that conversion.
     * Unconsumed: it drives `addressSelectorPressScale` (0.95), and §F.3's pressed-scale target
     * belongs to a header-button surface Zapna has not built.
     */
    composeDefaultSpring: { stiffness: 1500, mass: 1, damping: 77.46 },
    /**
     * address-selector.md §F.2, `[E-APK-SHIMMER]`, `[E-MOTION]` — the tween duration inside
     * `withRepeat(withTiming(end, { duration, easing: FastOutSlowIn }), repeatForever,
     * restartNotReverse)`. The other two arguments are already tokens. Same measured 2000 ms as
     * `addressLoaderShimmer` under a second blueprint's name; a test pins the pair.
     * Unconsumed: no address-selector shimmer is built.
     */
    addressSelectorShimmer: 2000,

    /**
     * cart.md §F.2/§F.5, `[E-CSS-BOUNCE-_1fb2p]`, `[E-MOTION]` — the mobile-web add bounce:
     * `400 ms`, scale `1 ↔ 1.07`, `20` alternating iterations (a rare case where the capture
     * carries the target). Unconsumed, and deliberately so: §F.2 says in as many words that the
     * 20 iterations are "source evidence, not permission to run a cart mutation. Its native use
     * remains disabled while E.13 is BLOCKED." The native cart pill's own bounce is a different
     * animator on a different surface and does not inherit these.
     */
    cartAddBounceMs: 400,
    cartAddBounceIterations: 20,
    /**
     * cart.md §F.2, `[E-MOTION]` — campaign badge shimmer, linear translate X `-90% → 90%`,
     * started after a 1000 ms delay. Unconsumed by §F.7: "Campaign badge shimmer/savings motion
     * does not ship when its source module is refused", and the campaign modules are refused
     * (cart.md §C, §E). The measurement is kept; the surface is not built.
     */
    cartBadgeShimmerMs: 2500,
    cartBadgeShimmerDelayMs: 1000,

    /**
     * order-details.md §F.2, `[E-ORDER-CSS]`/`[E-TRACK-CSS]`, `[E-MOTION]` — 1200 ms repeating
     * pulse (order details `0.5 → 0.7`, tracking `1 → 0.7 → 1`). Same measured value as
     * `cartSkeletonPulse`, from the same mobile-web skeleton family. Unconsumed: neither the
     * order route nor its tracking block renders a skeleton — both read a local order record, so
     * there is no loading composition to place one in (§F.3: "build after loading capture").
     */
    orderSkeletonPulseMs: 1200,
    /**
     * order-details.md §F.2, `[E-TRACK-CSS]`, `[E-MOTION]` — tracking entry fade, `500 ms`,
     * CSS `ease-in`, opacity `0 → 1`. Duration AND curve AND target all captured, which is why
     * this one is wired: see `app/order/[id].tsx`.
     */
    orderTrackingEnterMs: 500,

    /**
     * refunds.md §F.2 — measured off the same shared mobile-web stylesheet as the cart's dialog
     * family, and under the same hashed class names: `.jPeuY` is `cartScrim`'s scrim and
     * `._1q42v` is `cartDialogScaleIn`'s modal. They are therefore one measurement each under two
     * blueprints' names, and a test pins each pair so a later edit cannot split them.
     * `refundsHalfCardIn` carries `ease-in` + scale `.5 → 1` + opacity `0 → 1`;
     * `refundsHalfCardOut` carries `ease-out` + the reverse.
     * All unconsumed: Zapna has no refunds route.
     */
    refundsScrimIn: 300,
    refundsHalfCardIn: 100,
    refundsHalfCardOut: 100,
    /**
     * refunds.md §F.2, `[E-CSS-STATUS:.W2MNt/._9z2uH]` — 1000 ms. The transform target is the web
     * value `104px` and §F.2 rules it out for native ("a web target, not a React Native dp
     * value"); the raw CSS also omits a timing function, so the curve is `[needs-motion]` too.
     * Duration only, unconsumed.
     */
    refundsNudge: 1000,
    /** refunds.md §F.2, `[E-CSS-STATUS:._3SX3P]`, `[E-MOTION]` — infinite linear, background `-1000px → 1000px`. Unconsumed: no refunds route. */
    refundsShimmer: 2000,
    /** refunds.md §F.2, `[E-CSS-STATUS:ONnfB]`, `[E-MOTION]` — infinite linear rotation `360 deg`. Unconsumed: no refunds route. */
    refundsSpinner: 1000,

    /**
     * saved-address.md §F.3, `[E-COMPOSE-SHIMMER]` — the remaining literals of the address
     * loader's infinite transition, whose duration/start/end are already above. Brush alpha and
     * origin are paint values the blueprint requires as motion tokens so the component can hold
     * no local literal. All unconsumed: §E.2 forbids inventing the skeleton's row count, line
     * widths, radii, positions and fade targets — i.e. the entire skeleton — so
     * `AddressBookLoading` shows one platform progress semantic and no shimmer exists to paint.
     */
    addressShimmerDelay: 0,
    addressShimmerBrushAlpha: 0.5,
    addressShimmerBrushOrigin: 10,
    /**
     * saved-address.md §F.4/§F.6/§F.7 — the address FORM's literals:
     * `AddressFormScreenKt.java:258` field visibility (`AnimatedVisibility` fade, 300 ms);
     * `buildingPhoto/b0.java:790` shared-photo enter 200 ms and exit 0 ms (an immediate
     * replacement, not a mistake); `buildingPhoto/u.java:23` content swap 300 ms;
     * `voice/i.java:246` voice shimmer 3000 ms. All on the default FastOutSlowIn curve.
     * All unconsumed: Zapna builds no account address form — F-092 deleted the placeholder route
     * and its affordances — and §F.4/§F.7 mark the form's geometry and the voice UI `[needs-state]`.
     */
    addressFormVisibility: 300,
    addressFormPhotoSharedEnter: 200,
    addressFormPhotoSharedExit: 0,
    addressFormContentSwap: 300,
    addressVoiceShimmer: 3000,
    /**
     * saved-address.md §F.5, `[E-FORM-EXPAND]` — the "use my account details" expander spring at
     * `formV2/ui/c0.java:217`: stiffness 400, damping ratio 0.75. `Mass` is Compose's default,
     * used only for the conversion; `damping` is the fixed adapter result
     * `2 × 0.75 × √(400 × 1)` = 30. Unconsumed with the rest of the form. §F.4 of account.md is
     * explicit that these must not be borrowed for the Account panel.
     */
    addressAccountExpandStiffness: 400,
    addressAccountExpandDampingRatio: 0.75,
    addressAccountExpandMass: 1,
    addressAccountExpandDamping: 30,

    /**
     * wishlist.md §F.5, `[E-MOTION]`, `[E-MOTION-RAW]` — the Wishlist shimmer animator, on
     * `Easing.linear`. Same measured 1500 ms as `categoriesShimmerLoop`; a test pins the pair.
     * Unconsumed: §F.5 authorizes the duration only, and the Wishlist loading skeleton is
     * `[needs-state]` (wishlist.md:910-935) — no skeleton response or loading screenshot exists,
     * so there is no geometry to shimmer.
     */
    shimmerLoop: 1500,
    /**
     * wishlist.md §F.6, `[E-MOTION]`, `[E-MOTION-RAW]` — the shared cart component's two
     * translationY tracks: pre-nudge 1000 ms, hide/root 500 ms. §F.6 says to spend them in the
     * shared cart component, and `cartHideSlide` is: it times the cart pill's exit slide
     * (`cartPillMotion.ts`), which is the same property at the same measured duration.
     * `cartPreNudgeSlide` is NOT: the only pre-nudge surface Zapna renders
     * (`FreeDeliveryStrip`) enters on opacity, §F.6 keeps the translation's displacement
     * `[needs-motion]`, and re-timing a fade to a translation's duration would invent the
     * mapping. Declared, unconsumed.
     */
    cartPreNudgeSlide: 1000,
    cartHideSlide: 500,
  },

  elevation: {
    bottomBar: 8,
    /** Material's resting floating-action elevation. F-039's Back-to-top pill is that control. */
    floatingPill: 6,
  },

  motionScale: {
    homeBottomTabPressed: 0.9,
  },

  /** Control heights the whole onboarding flow is built on (DLS button sizes). */
  size: {
    hairline: 1,
    iconSm: 16,
    iconMd: 20,
    iconLg: 24,
    cta: 54, // every primary button: login, notifications, map confirm
    control: 44, // outlined chips, turn-on-location row, DLS "medium" button
    field: 48, // search field (list screens)
    fieldSm: 40, // search bar floating over the map
    otp: 54, // segmented verification-code slots
    emptyStateIllustration: 80,
    /** Width of a `components/illustrations` state artwork; height follows its 4:3 grid. */
    stateIllustration: 160,
    /**
     * F-009. The same art rendered as an onboarding hero rather than an in-card empty state:
     * it anchors the whole ungranted half of `onboarding/location`, so it is sized against the
     * flow's other poster (`NotifyArt`, 288 on a 372 grid), not against `stateIllustration`.
     * 240 x 180 clears the gutters on every phone down to a 272 dp viewport.
     */
    locationPromptArt: 240,
    // home.md §1. Home chrome geometry: measured node bounds rounded to the 4-dp rhythm.
    homeAddressBar: 60, // [M] 60.5714 -> [P] 60
    homeCompactHeader: 56, // [M] 56.0000 -> [P] 56 (home.md §0, compact-header surface)
    homeRailCard: 101, // [M] 100.9524 -> [P] 101 — horizontal product rail column
    homeTabStrip: 72, // [P] ours, NOT the [M] 129.9048 (home.md H1)
    homePathwayItemWidth: 64,
    homePathwayImage: 26,
    homePathwayImageRow: 30,
    homePathwayLabel: 20,
    navigationStoreCard: 102,
    navigationTabCard: 76,
    categoriesToolbarAction: 36,
    categoriesSearchGlyph: 22,
    categoriesToolbarContent: 58,
    categoriesStoreCard: 102,
    categoriesCategoryImage: 100,
    categoriesDeliveryNudge: 33,
    categoriesTabBarContent: 58,
    categoriesSkeletonTitle: 30,
    categoriesSkeletonSectionTitle: 20,
    categoriesFooterHeart: 16,
    homeBottomBar: 56,
    // One icon box for every option, server-driven or not: a second, larger size pushed the odd
    // option's label 3 dp off the baseline its three neighbours share.
    homeBottomBarIcon: 22,
    homeBottomBarShadowRadius: 12,
    cartPill: 52, // [M] 52.5714 -> [P] 52
    plpRail: 76, // [M] 76.190 -> [P] 76
    plpRailItem: 111, // [M] 110.857 -> [P] 111
    plpRailImage: 56, // [M] 56 x 56 exact
    plpHeaderIcon: 36, // [M] 36.190 -> [P] 36 (44 target via hitSlop.icon20)
    // account.md §1.
    accountHeaderControl: 48, // [M] 48 x 48 exact — back and kebab
    accountMenuRow: 56, // [M] 55.6 -> [P] 56
    // saved-address.md §C.3. Named separately from `control`/`field` even where the number
    // matches: the evidence differs (116 px ÷ 2.625 here, DLS button sizes there), so coupling
    // them would let an onboarding change silently move the address book.
    addressSearchField: 44, // 116 px
    addressSearchIcon: 17, // vector intrinsic
    addressSearchClearIcon: 18, // vector intrinsic
    addressRowIcon: 16,
    addressPlaceResultRow: 96,
    addressPlaceLeading: 48,
    addressPlaceEmptyIcon: 32,
    addressInlineActionTarget: 48, // 126 px — Edit/Delete minimum target (§A.6)
    addressAddBar: 44, // 115 px = 43.81 dp
    addressAddStroke: 1.3, // Compose border literal
    addressFormHeader: 68,
    addressFormCheckbox: 15,
    addressFormCheckRow: 36,
    addressFormAccountCard: 58,
    addressFormField: 46,
    addressFormAreaField: 69,
    addressFormTypeBar: 38,
    addressFormMap: 69,
    addressFormMapWidth: 74,
    addressFormPhoto: 66,
    addressFormPhotoAction: 48,
    addressFormInstruction: 52,
    addressFormInstructionExpanded: 136,
    addressFormSave: 52,
    cartHeader: 60,
    cartItemImage: 50,
    cartStepperWidth: 76,
    cartStepperHeight: 32,
    cartStepperTarget: 48,
    cartStepperSemanticWidth: 108,
    cartFooterCtaHeight: 56,
    cartFooterSummary: 44,
    cartMenuRow: 48,
    cartAddressRow: 76,
    /** The Cart clone's mode-tab pill, measured off the capture's own `._2hNhm`. */
    cartCloneModePill: 46,
  },

  /** Onboarding type scale — the APK's declared dp is the Figtree fontSize verbatim. */
  type: {
    headline: { size: 24, lh: 28, ls: -0.5, weight: '700' }, // notif headline
    title: { size: 20, lh: 24, ls: -0.4, weight: '700' }, // auth sheet title (13.9 dp cap)
    subheading: { size: 18, lh: 24, ls: -0.4, weight: '700' }, // map place name
    subtitle: { size: 18, lh: 26, ls: -0.5, weight: '400' }, // notif subtitle
    emptyStateTitle: { size: 22, lh: 28, ls: 0, weight: '700' },
    cta: { size: 18, lh: 24, ls: -0.4, weight: '700' }, // primary button label
    body1: { size: 16, lh: 22, ls: 0, weight: '700' }, // screen title, row label, phone link
    body2: { size: 14, lh: 18, ls: 0 }, // address body, placeholder, legal, warning
    body3: { size: 13, lh: 16, ls: 0, weight: '700' }, // chip + toggle-row labels
    brandFooter: { size: 52, lh: 58, ls: -2, weight: '700' },
    bannerKicker: { size: 13, lh: 18, ls: 0, weight: '500' },
    bannerTitle: { size: 26, lh: 32, ls: 0, weight: '700' },
    overline: { size: 12, lh: 14, ls: 1.1, weight: '700' }, // section headers (0.09375em × 12)
    caption: { size: 10, lh: 12, ls: 0.4, weight: '700' }, // SELECTED badge, distance caption
    /**
     * `caption` one step down: the corner-tag lettering (CHILLED, the PLP rail's STORE). Same
     * 0.4 tracking, but 9 — not `caption`'s 10 — because these sit inside a tag box on top of
     * artwork, not on the surface. No `lh`: the tag boxes are sized by padding and the glyph's
     * own default leading, and asserting a line height here would resize them.
     */
    microBadge: { size: 9, ls: 0.4, weight: '700' },
    /**
     * The segmented verification-code glyph. Shares `headline`'s 24 but not its 28 leading —
     * the digit is vertically centred in a fixed 54 dp slot (`size.otp`), where the taller 30
     * is what keeps a descender-free numeral optically on the slot's centre line.
     */
    otpDigit: { size: 24, lh: 30 },
    // saved-address.md §C.3, rendered in Figtree like every other role here.
    addressToolbar: { size: 16, lh: 22, ls: 0, weight: '700' },
    addressSearch: { size: 16, lh: 22, ls: -0.48, weight: '400' }, // 16 dp, -0.03 em
    addressSection: { size: 11, lh: 14, ls: 1.1, weight: '700' }, // 11 sp, 0.1 em
    addressRowTitle: { size: 15, lh: 20, ls: 0, weight: '600' },
    addressRowBody: { size: 13, lh: 16, ls: 0, weight: '400' },
    addressRowAction: { size: 14, lh: 18, ls: 0, weight: '700' },
    addressAddAction: { size: 15, lh: 20, ls: 0, weight: '700' },
    addressFormHeader: { size: 15, lh: 20, ls: 0, weight: '700' },
    addressFormHeaderArea: { size: 15, lh: 20, ls: 0, weight: '400' },
    addressFormSection: { size: 17.5, lh: 23, ls: -0.3, weight: '700' },
    addressFormBody: { size: 14, lh: 18, ls: 0, weight: '400' },
    addressFormStrong: { size: 14, lh: 18, ls: 0, weight: '600' },
    addressFormSub: { size: 13, lh: 17, ls: 0, weight: '400' },
    addressFormAccount: { size: 13, lh: 17, ls: 0, weight: '400' },
    addressFormDescription: { size: 13.5, lh: 18, ls: 0, weight: '400' },
    addressFormFloating: { size: 12, lh: 15, ls: 0, weight: '400' },
    addressFormBadge: { size: 10, lh: 12, ls: 0, weight: '700' },
    addressFormButton: { size: 18, lh: 22, ls: 0, weight: '700' },
  },
} as const;

/** Derives an alpha variant of a token hex color, e.g. withAlpha(tokens.color.grouped, 0). */
export function withAlpha(hex: string, alpha: number): string {
  return hex + Math.round(alpha * 255).toString(16).padStart(2, '0');
}

/** Figtree faces used when server-authored typography roles resolve to native styles. */
export const semanticFonts = {
  regular: 'Figtree_400Regular',
  medium: 'Figtree_500Medium',
  semibold: 'Figtree_600SemiBold',
  bold: 'Figtree_700Bold',
} as const;

/** Recovered native DLS faces used by the live Android address-detail surface. */
export const dlsFonts = {
  regular: 'GilroyRegular',
  medium: 'GilroyMedium',
  semibold: 'GilroyMedium',
  bold: 'GilroyBold',
  black: 'GilroyBlack',
} as const;

function numericServerFontRole(fontName: number): string {
  if ([7, 16, 21, 24, 27].includes(fontName)) return semanticFonts.medium;
  if (fontName === 9) return semanticFonts.semibold;
  if (
    [
      1, 2, 3, 5, 10, 12, 13, 14, 17, 19, 22, 25, 28, 29, 34, 35, 36, 37,
      38, 39, 42, 49,
    ].includes(fontName)
  ) {
    return semanticFonts.bold;
  }
  return semanticFonts.regular;
}

/**
 * The font sibling of `resolveServerColorRole`: a server font identity becomes one of *our*
 * families, never a family the server named. That closed codomain is what stops a captured vendor
 * typeface from being applied by any widget that carries a font field — `Label.font_name` sends the
 * `FontName` enum (name or ordinal), `InfoCard.Styling` sends free strings, and both land here.
 *
 * Lives in the theme rather than beside its first caller because a renderer module that imports UI
 * components cannot be reached from a widget test: the react-native mock those tests install is
 * process-global, and the component tree pulls modules that need the real one.
 */
export function resolveServerFontRole(fontName: string | number | undefined): string {
  if (typeof fontName === 'number') return numericServerFontRole(fontName);
  const role = fontName?.toUpperCase() ?? '';
  if (role.includes('SEMI_BOLD')) return semanticFonts.semibold;
  if (role.includes('MED')) return semanticFonts.medium;
  if (role.includes('REG') || role.includes('LIGHT')) return semanticFonts.regular;
  if (
    role.includes('BOLD') ||
    role.includes('HEADER') ||
    role.includes('BUTTON') ||
    role.includes('ALL_CAPS')
  ) {
    return semanticFonts.bold;
  }
  return semanticFonts.regular;
}

/**
 * Server colour fields are semantic roles at the renderer boundary. Unknown values—including
 * captured literal colours—degrade to the caller's semantic fallback instead of becoming styling.
 */
export function resolveServerColorRole(role: string | undefined, fallback: string): string {
  const normalized = role?.trim()
    .replace(/([a-z0-9])([A-Z])/g, '$1_$2')
    .toUpperCase()
    .replaceAll('-', '_')
    .replaceAll(' ', '_')
    .replace(/^TEXT_COLOR_/, 'TEXT_')
    .replace(/^COLOR_/, '');
  switch (normalized) {
    case 'PRIMARY':
    case 'ACCENT':
    case 'BRAND':
      return tokens.color.primary;
    case 'INK':
    case 'TEXT':
    case 'TEXT_PRIMARY':
    case 'CONTENT_PRIMARY':
    case 'TEXT_HIGH_EMPHASIS':
    case 'TEXT_HIGHEST_EMPHASIS':
      return tokens.color.ink;
    case 'INK_SECONDARY':
    case 'TEXT_SECONDARY':
    case 'CONTENT_SECONDARY':
    case 'MUTED':
    case 'TEXT_MED_EMPHASIS':
      return tokens.color.ink2;
    case 'TEXT_LOW_EMPHASIS':
      return tokens.color.hint;
    case 'SURFACE':
    case 'BACKGROUND':
    case 'BACKGROUND_PRIMARY':
    case 'TEXT_HIGHEST_EMPHASIS_INVERSE':
      return tokens.color.surface;
    case 'GROUPED':
    case 'BACKGROUND_SECONDARY':
      return tokens.color.grouped;
    // Promotional creative asks for BACKDROP_PROMOTIONAL, never BACKDROP_PRIMARY: the primary
    // backdrop is the control accent, and white on it is 3.30:1 — no headline can sit there.
    // White on `megaSkin` is 9.17:1.
    case 'BACKDROP_PRIMARY':
      return tokens.color.brandDeep;
    case 'BACKDROP_PROMOTIONAL':
      return tokens.color.megaSkin;
    case 'BACKDROP_POSITIVE':
      return tokens.color.teal;
    case 'BACKDROP_DEEP':
      return tokens.color.chrome;
    case 'BORDER':
      return tokens.color.border;
    case 'DIVIDER':
      return tokens.color.divider;
    case 'POSITIVE':
    case 'SUCCESS':
      return tokens.color.positive;
    case 'BOLT':
      return tokens.color.primary;
    case 'NEGATIVE':
    case 'ERROR':
    case 'ALERT':
      return tokens.color.alert;
    default:
      return fallback;
  }
}
