import { tokens } from '../../theme/tokens';

/**
 * Home quick-tab definitions. Every tab shares one on-brand skin: the charcoal chrome
 * field the header sits on, white on-colour foregrounds, and the warm tile tint.
 * Tapping a tab only moves the folder indicator, swaps the active glyph/label, and
 * remounts the content below — it does NOT recolour anything, because every skin here
 * carries the identical field. Zapna is a single-brand RetailOS layer, not a per-store
 * reskin, so there is no per-tab "15 min" ETA and no green/purple theming.
 * `headerBg`/`accent`/`tileBg` are retained (all pointing at the one skin) so the
 * theming hook stays available if a real store ever needs a branded tab.
 *
 * `icon` is an Ionicons base name; the strip renders `${icon}-outline` when inactive
 * and the filled `${icon}` when active. Pure data only (no RN imports) so it stays
 * unit-testable under bun.
 */
export interface HomeSkin {
  id: string;
  label: string;
  /** Ionicons base glyph name (filled when active, `-outline` when inactive). */
  icon: string;
  /** Header + quick-tab strip background: the colour field the whole block sits on. */
  headerBg: string;
  /** On-colour foreground: icon/label tint that has to read ON `headerBg`. */
  accent: string;
  /** Category-tile background tint for this skin. */
  tileBg: string;
}

// One field for every tab. A per-tab colour map here would be presentation selected by tab
// id (00-FORMAT.md §6); a single shared colour is not.
const ALL_SKIN = {
  headerBg: tokens.color.chrome,
  accent: tokens.color.surface,
  tileBg: tokens.color.tileBg,
} as const;

export const HOME_SKINS: HomeSkin[] = [
  { id: 'all', label: 'All', icon: 'basket', ...ALL_SKIN },
  { id: 'fresh', label: 'Fresh', icon: 'leaf', ...ALL_SKIN },
  { id: 'home-care', label: 'Home Care', icon: 'sparkles', ...ALL_SKIN },
  { id: 'fifty-off', label: '50% Off', icon: 'pricetag', ...ALL_SKIN },
  { id: 'monsoon', label: 'Monsoon', icon: 'umbrella', ...ALL_SKIN },
  { id: 'kids', label: 'Kids', icon: 'happy', ...ALL_SKIN },
];

/** Keeps server-sent tabs visually safe even before the client knows their campaign skin. */
export const NEUTRAL_HOME_SKIN: HomeSkin = {
  id: 'neutral',
  label: '',
  icon: '',
  ...ALL_SKIN,
};

/** Visual lookup only; the session endpoint decides which tabs exist. */
export function getHomeSkin(tabId: string): HomeSkin {
  return HOME_SKINS.find((skin) => skin.id === tabId) ?? NEUTRAL_HOME_SKIN;
}
