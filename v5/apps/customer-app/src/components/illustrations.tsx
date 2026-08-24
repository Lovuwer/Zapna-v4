import type { ComponentType, ReactNode } from 'react';
import Svg, { Circle, Path, Rect } from 'react-native-svg';
import { BOLT_PATH } from './onboarding/icons';
import { tokens } from '../theme/tokens';

/**
 * Every empty/error-state illustration the app ships, in one file — the same rule
 * `onboarding/icons.tsx` follows for glyphs. All original SVG: nothing is traced from the
 * source app, and no raster art is bundled for these states.
 *
 * Colour comes only from `theme/tokens`, so the de-brand scan has nothing to find. The art
 * carries no text (that is where branding hides, and it would not localise) and is decorative —
 * the server-authored title/description beside it carries the meaning.
 *
 * Authored on a shared 160x120 grid so the set reads as one family. See
 * docs/live-blueprint/02-illustration-plan.md.
 */

const GRID_W = 160;
const GRID_H = 120;
const STROKE = 4;

export interface IllustrationProps {
  /** Rendered width in dp; height follows the shared 4:3 grid. */
  width?: number;
}

export type Illustration = ComponentType<IllustrationProps>;

function Frame({ width = tokens.size.stateIllustration, children }: IllustrationProps & { children: ReactNode }) {
  return (
    <Svg
      width={width}
      height={(width * GRID_H) / GRID_W}
      viewBox={`0 0 ${GRID_W} ${GRID_H}`}
      fill="none"
    >
      {children}
    </Svg>
  );
}

/** Cart: an empty basket on wheels, its two slots left bare. */
export function EmptyCartArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Path
        d="M58 52V44a22 22 0 0 1 44 0v8"
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
      <Path
        d="M40 52h80l-11 42H51z"
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
      <Path
        d="M69 64v18M91 64v18"
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
      <Circle cx={64} cy={104} r={6} fill={tokens.color.primary} />
      <Circle cx={96} cy={104} r={6} fill={tokens.color.primary} />
    </Frame>
  );
}

/** Reorder: a past-order receipt with the repeat loop badged over it. */
export function EmptyReorderArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Rect
        x={28}
        y={16}
        width={64}
        height={82}
        rx={8}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Path
        d="M44 40h32M44 55h32M44 70h20"
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
      <Circle
        cx={110}
        cy={80}
        r={24}
        fill={tokens.color.surface}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Path
        d="M121 74a13 13 0 1 0 1 10"
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
      <Path
        d="M122 63v12h-12"
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Frame>
  );
}

/** Search: a magnifier over a single flat dash — looked, found nothing. */
export function EmptySearchArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Circle
        cx={70}
        cy={52}
        r={30}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Path
        d="M92 74l22 22"
        stroke={tokens.color.primary}
        strokeWidth={6}
        strokeLinecap="round"
      />
      <Path
        d="M58 52h24"
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
    </Frame>
  );
}

/** Category: a tile grid with the last slot still outlined and unfilled. */
export function EmptyCategoryArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Rect
        x={43}
        y={22}
        width={32}
        height={32}
        rx={8}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Rect
        x={85}
        y={22}
        width={32}
        height={32}
        rx={8}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Rect
        x={43}
        y={64}
        width={32}
        height={32}
        rx={8}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Rect
        x={85}
        y={64}
        width={32}
        height={32}
        rx={8}
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeDasharray="7 7"
      />
    </Frame>
  );
}

/** Wishlist: an unfilled heart. */
export function EmptyWishlistArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Path
        d="M80 98C62 84 46 72 46 57a20 20 0 0 1 34-14 20 20 0 0 1 34 14c0 15-16 27-34 41Z"
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
    </Frame>
  );
}

/**
 * Devices: this phone, and the dashed slot where a second signed-in device would sit.
 *
 * Deliberately absent from `ILLUSTRATIONS` below: that map resolves *server* media identities, and
 * no control-plane response references this art — Logout Options is a local screen. Registering an
 * id the server never sends would invent wire surface.
 */
export function EmptyDevicesArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Rect
        x={30}
        y={20}
        width={46}
        height={80}
        rx={9}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Path
        d="M45 34h16"
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
      <Circle cx={53} cy={88} r={5} fill={tokens.color.primary} />
      <Rect
        x={94}
        y={34}
        width={38}
        height={52}
        rx={9}
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeDasharray="7 7"
      />
    </Frame>
  );
}

/** Orders: a sealed parcel, taped down the middle. */
export function EmptyOrdersArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Path
        d="M44 50h72v42a6 6 0 0 1-6 6H50a6 6 0 0 1-6-6z"
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
      <Rect
        x={34}
        y={30}
        width={92}
        height={20}
        rx={5}
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
      />
      <Path d="M80 30v68" stroke={tokens.color.hint} strokeWidth={STROKE} />
    </Frame>
  );
}

/** Failure: the one state drawn in the alert role rather than the accent. */
export function ErrorGenericArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Path
        d="M80 24l46 76a6 6 0 0 1-5 9H39a6 6 0 0 1-5-9z"
        fill={tokens.color.tileBg}
        stroke={tokens.color.alert}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
      <Path
        d="M80 54v22"
        stroke={tokens.color.alert}
        strokeWidth={5}
        strokeLinecap="round"
      />
      <Circle cx={80} cy={90} r={4} fill={tokens.color.alert} />
    </Frame>
  );
}

/** Unserviceable: a pin sitting outside the dashed delivery radius. */
export function UnserviceableArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      <Circle
        cx={80}
        cy={60}
        r={44}
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeDasharray="8 9"
      />
      <Path
        d="M80 30a20 20 0 0 1 20 20c0 15-20 34-20 34S60 65 60 50a20 20 0 0 1 20-20Z"
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
      <Circle cx={80} cy={50} r={7} fill={tokens.color.primary} />
    </Frame>
  );
}

/**
 * Location prompt: the pin planted on a folded map, its head carrying the Zapna bolt.
 *
 * F-009. `onboarding/location` before a grant is the one screen in the flow with no art and no
 * brand on it, so this is the mark rather than a generic pin: `BOLT_PATH` is the same device the
 * login lockup and `icons.Bolt` draw, composed into this grid instead of re-drawn (icons.tsx §6.6).
 * The pin silhouette is `UnserviceableArt`'s, shifted — one pin shape across the set, and the
 * dashed radius is what distinguishes "we don't deliver here" from "tell us where you are".
 *
 * Local art, so — like `EmptyDevicesArt` — deliberately absent from `ILLUSTRATIONS`: no
 * control-plane response names it, and registering an id the server never sends invents wire
 * surface. A test pins that.
 */
export function PickLocationArt(props: IllustrationProps) {
  return (
    <Frame {...props}>
      {/* Tri-fold sheet: panels at x 22-58, 58-102, 102-138, corners alternating up and down. */}
      <Path
        d="M22 32 58 20 102 32 138 20 138 88 102 100 58 88 22 100Z"
        fill={tokens.color.tileBg}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
      <Path
        d="M58 20v68M102 32v68"
        stroke={tokens.color.hint}
        strokeWidth={STROKE}
        strokeLinecap="round"
      />
      <Path
        d="M80 24a20 20 0 0 1 20 20c0 14-20 40-20 40S60 58 60 44a20 20 0 0 1 20-20Z"
        fill={tokens.color.surface}
        stroke={tokens.color.primary}
        strokeWidth={STROKE}
        strokeLinejoin="round"
      />
      {/* The bolt, scaled about its own centre into the pin head (r 20, inner r 18): the mark
          spans 12.2 x 20.4 here, so its far corner sits 11.9 from the centre. */}
      <Path
        d={BOLT_PATH}
        transform="translate(80 44) scale(0.6) translate(-29 -29)"
        fill={tokens.color.primary}
        stroke={tokens.color.primary}
        strokeWidth={3.6}
        strokeLinejoin="round"
      />
    </Frame>
  );
}

/**
 * Server media identity -> artwork. This is a server-enum-to-variant map, so it satisfies the
 * one rule (00-FORMAT.md §6): it keys on the media identity the server sends, never on a
 * screen, product, campaign, store or cart id.
 */
export const ILLUSTRATIONS = {
  'empty-cart': EmptyCartArt,
  'empty-reorder': EmptyReorderArt,
  'empty-search': EmptySearchArt,
  'empty-category': EmptyCategoryArt,
  'empty-wishlist': EmptyWishlistArt,
  'empty-orders': EmptyOrdersArt,
  'error-generic': ErrorGenericArt,
  unserviceable: UnserviceableArt,
} as const satisfies Record<string, Illustration>;

export type IllustrationId = keyof typeof ILLUSTRATIONS;

/**
 * Resolves a server media identity to bundled artwork.
 *
 * Unknown identities — including any URL — resolve to `null` and render nothing. That is the
 * de-brand guarantee: a captured vendor CDN identity can never become a fetched image. It is
 * deliberately stricter than `lib/images.ts#resolveTile`, whose remote-URL fallback is a
 * dev-fixture affordance for category tiles and must not be reused here.
 */
export function resolveIllustration(id: string | undefined): Illustration | null {
  if (typeof id !== 'string') return null;
  const normalized = id.trim().toLowerCase().replaceAll('_', '-').replaceAll(' ', '-');
  return (ILLUSTRATIONS as Record<string, Illustration>)[normalized] ?? null;
}
