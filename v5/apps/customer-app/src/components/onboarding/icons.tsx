import Svg, { Circle, Path, Rect } from 'react-native-svg';
import { tokens } from '../../theme/tokens';

/**
 * Every glyph the onboarding flow uses, in one file. All original SVG — nothing is
 * traced from the source app; these are ordinary UI marks redrawn from scratch.
 * Screens must import from here rather than re-draw a one-off icon (blueprint §6.6).
 */
interface IconProps {
  /** Rendered box, in dp. Defaults to the size the flow actually uses it at. */
  size?: number;
  color?: string;
}

/** 30 dp in the location header; 20 dp inside the map's 36 dp back circle. */
export function BackArrow({ size = 30, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Path
        d="M20 12H4.5M10.5 5.5 4 12l6.5 6.5"
        stroke={color}
        strokeWidth={2.2}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

export function Search({ size = 20, color = tokens.color.inkMuted }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Circle cx={10.5} cy={10.5} r={6.5} stroke={color} strokeWidth={2} />
      <Path d="M15.4 15.4 20 20" stroke={color} strokeWidth={2} strokeLinecap="round" />
    </Svg>
  );
}

export function Clear({ size = 20, color = tokens.color.inkMuted }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Path
        d="M7 7l10 10M17 7 7 17"
        stroke={color}
        strokeWidth={1.8}
        strokeLinecap="round"
      />
    </Svg>
  );
}

/** Compact disclosure chevron used by the fixed India country selector. */
export function ChevronDown({ size = 20, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Path
        d="m6.5 9 5.5 5.5L17.5 9"
        stroke={color}
        strokeWidth={2.4}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

/** The verification screen's explicit edit-phone affordance. */
export function EditSquare({ size = 20, color = tokens.color.accentInk }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Path
        d="M13.2 5H6.8A1.8 1.8 0 0 0 5 6.8v10.4A1.8 1.8 0 0 0 6.8 19h10.4a1.8 1.8 0 0 0 1.8-1.8v-6.4"
        stroke={color}
        strokeWidth={2.1}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <Path
        d="m13.6 6.4 2-2a1.7 1.7 0 0 1 2.4 2.4l-8 8-3 0.6 0.6-3 8-8Z"
        stroke={color}
        strokeWidth={2.1}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

/**
 * The two chip glyphs (Use Current Location / Add New Address, and the map's pill). The
 * pale amber is the glyph's own INTERIOR — the fill inside the ring and inside the square,
 * not a plate sitting behind it. A plate would box the plus inside a second square, which
 * is the giveaway. Ink fills the box: 20 dp here reads as the source's 17 dp of ink.
 */
export function Crosshair({ size = 20, color = tokens.color.accentInk }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Circle cx={12} cy={12} r={6.5} fill={tokens.color.tileSelected} stroke={color} strokeWidth={2} />
      <Circle cx={12} cy={12} r={2.6} fill={color} />
      <Path
        d="M12 4.5V2M12 19.5V22M4.5 12H2M19.5 12H22"
        stroke={color}
        strokeWidth={2}
        strokeLinecap="round"
      />
    </Svg>
  );
}

export function PlusSquare({ size = 20, color = tokens.color.accentInk }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 20 20" fill="none">
      <Rect
        x={2}
        y={2}
        width={16}
        height={16}
        rx={4}
        fill={tokens.color.tileSelected}
        stroke={color}
        strokeWidth={2}
      />
      <Path d="M10 6.2v7.6M6.2 10h7.6" stroke={color} strokeWidth={2} strokeLinecap="round" />
    </Svg>
  );
}

/** Address-tile glyphs — 16 dp inside the 48 x 42 tile. */
export function House({ size = 16, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 16 16" fill="none">
      <Path
        d="M2 6.6 8 1.8l6 4.8M3.4 6.9V14h9.2V6.9M6.4 14v-3.1h3.2V14"
        stroke={color}
        strokeWidth={1.8}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

export function Briefcase({ size = 16, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 16 16" fill="none">
      <Rect x={1.6} y={4.8} width={12.8} height={9} rx={2} stroke={color} strokeWidth={1.8} />
      <Path
        d="M5.6 4.8V3.6a1.4 1.4 0 0 1 1.4-1.4h2a1.4 1.4 0 0 1 1.4 1.4v1.2"
        stroke={color}
        strokeWidth={1.8}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

export function NavArrow({ size = 16, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 16 16" fill="none">
      <Path
        d="M14.2 1.8 1.8 6.9l5.1 2.2 2.2 5.1z"
        stroke={color}
        strokeWidth={1.8}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

/**
 * The neutral saved-address glyph (F-018). `other` used to borrow `NavArrow`, which is the
 * "navigate here / current position" metaphor — the same one the Use Current Location
 * crosshair 200 px above it is already using. A saved address is a place, not a heading.
 */
export function Pin({ size = 16, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 16 16" fill="none">
      <Path
        d="M8 14.4c3-4.2 4.5-6.6 4.5-8.4a4.5 4.5 0 1 0-9 0c0 1.8 1.5 4.2 4.5 8.4Z"
        stroke={color}
        strokeWidth={1.8}
        strokeLinejoin="round"
      />
      <Circle cx={8} cy={6} r={1.6} stroke={color} strokeWidth={1.6} />
    </Svg>
  );
}

export function Clock({ size = 16, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 16 16" fill="none">
      <Circle cx={8} cy={8} r={6.4} stroke={color} strokeWidth={1.8} />
      <Path
        d="M8 4.4V8l2.6 1.6"
        stroke={color}
        strokeWidth={1.8}
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </Svg>
  );
}

/** Vertical overflow dots — the address row's action affordance. */
export function Kebab({ size = 16, color = tokens.color.inkMax }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 16 16" fill="none">
      <Circle cx={8} cy={2.8} r={1.6} fill={color} />
      <Circle cx={8} cy={8} r={1.6} fill={color} />
      <Circle cx={8} cy={13.2} r={1.6} fill={color} />
    </Svg>
  );
}

/** The small solid pin used inside cards (not the map's big draggable marker). */
export function MapPinSmall({ size = 24, color = tokens.color.accentInk }: IconProps) {
  return (
    <Svg width={size} height={size} viewBox="0 0 24 24" fill="none">
      <Path
        d="M12 22c4.33-6.4 6.5-9.9 6.5-12a6.5 6.5 0 1 0-13 0c0 2.1 2.17 5.6 6.5 12Z"
        fill={color}
      />
      <Circle cx={12} cy={9.5} r={2.5} fill={tokens.color.surface} />
    </Svg>
  );
}

/**
 * The Zapna lightning "Z" — the brand device. Shared by the login icon tile and the
 * courier's chest mark, so the two always speak the same language.
 */
/**
 * The bolt outline on its own 58-unit grid, so surfaces that compose the mark into a larger
 * drawing (`components/illustrations` `PickLocationArt`) place the shared device rather than
 * re-draw a one-off. Bounds x 18.8-39.2, y 12-46; centre (29, 29).
 */
export const BOLT_PATH = 'M34.2 12 18.8 30.6H26.6L23.8 46 39.2 27.4H31.4Z';

export function Bolt({ size = 24, color }: IconProps & { color: string }) {
  return (
    <Svg width={size} height={size} viewBox="0 0 58 58" fill="none">
      <Path
        d={BOLT_PATH}
        fill={color}
        stroke={color}
        strokeWidth={3.6}
        strokeLinejoin="round"
      />
    </Svg>
  );
}
