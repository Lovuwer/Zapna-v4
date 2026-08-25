export interface Variant {
  id: string;
  label: string;
  price: number;
  mrp: number;
  /** Server-authored money strings. Omit absent values; never derive a fallback on-device. */
  displayPrice?: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
}
export interface ProductRating { value: number; count: number }
export interface Seller { name: string; fssai: string }
export interface ProductHighlight { label: string; value: string }

export interface Product {
  id: string;
  name: string;
  images: string[];
  categoryId: string;
  /** Optional when the Product is assigned only to a canonical root taxonomy node. */
  subcategoryId?: string;
  etaMins: number; // vestigial - removed when the cart header adopts delivery slots (step 4)
  /** FSSAI veg/non-veg mark (#27). Required on every SKU. */
  isVeg?: boolean;
  brand?: string;
  tagline?: string;
  rating?: ProductRating;
  /** Out of stock: card greys out, shows the SOLD OUT stamp, and hides ADD. */
  soldOut?: boolean;
  seller?: Seller;
  highlights?: ProductHighlight[];
  keyFeatures?: string[];
  returnsPolicy?: string;
  variants: Variant[];
}
/**
 * `productIds`: a curated rail entry is a *view* over its owner's products, not a level the
 * catalogue tags — no product carries `subcategoryId: 'leafy-seasonings'`. Without the list the
 * entry lists nothing, which is how the whole curated rail came to navigate to blank pages.
 */
/** `store`: a curated rail entry that is an in-category store rather than a category (F-110). */
export interface Subcategory { id: string; name: string; image: string; productIds?: string[]; store?: boolean }
/**
 * `sidebar`: the PLP's ordered left-rail entries (first = the PLP itself, selected;
 * never an "All" tile). Present on subcategory-owned PLP payloads synthesized by
 * getCategory; absent on the 5 root categories (their rail = self + subcategories).
 */
export interface Category { id: string; name: string; image: string; subcategories: Subcategory[]; sidebar?: Subcategory[] }
/**
 * Configurable merchandising rails (LOCKED #26). Home and every future landing
 * are one `HomeFeed` of these; `getLanding(tabId)` selects which feed to serve.
 *   hero        → full-bleed banner creative
 *   deptGrid    → category/subcategory tile grid
 *   popularity  → "most shopped / trending" product rail
 *   collection  → curated product rail (offers, seasonal, store-authored)
 */
export interface HeroCreative {
  kicker: string | null;
  background_start: string;
  background_end: string;
  text_color: string;
}

export type HomeRail =
  | {
      type: 'hero';
      id: string;
      headline: string;
      creative?: HeroCreative;
      /** Where the banner goes. A hero without one renders as inert creative, never as a dead button. */
      action?: { link: string; text: string };
    }
  | { type: 'deptGrid'; title: string; categoryIds: string[] }
  | { type: 'popularity'; title: string; productIds: string[] }
  | { type: 'collection'; title: string; productIds: string[] };

/** Server assembler input: hero creative is data, never inferred from the campaign id. */
export type AuthoredHomeRail =
  | (Extract<HomeRail, { type: 'hero' }> & { creative: HeroCreative })
  | Exclude<HomeRail, { type: 'hero' }>;

export interface HomeFeed { rails: HomeRail[] }
/**
 * The device's *desired* cart line: what the user asked for, plus the artwork and labels a
 * reconciled snapshot may omit. It carries no money — every amount the cart shows is a
 * server-authored string on the snapshot (SYS-20).
 */
export interface CartLine {
  /** Opaque server identity once the desired line has been reconciled. */
  lineId?: string;
  shipmentId?: string;
  storeId?: string;
  productId: string;
  variantId: string;
  name: string;
  image: string;
  label: string;
  qty: number;
}
