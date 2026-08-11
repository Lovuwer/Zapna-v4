import { hasCard, isGridWidget, isItemCollectionCard, type CardInfo, type HomeFeedEnvelope, type LayoutValue } from '../api/envelope';
import { extractPageChrome } from '../components/feed/pageConfig';
import type { Product } from '../api/types';

export type CategoryListItem =
  | { kind: 'product'; key: string; product: Product; columns: number; columnIndex: number }
  | { kind: 'card'; key: string; cardInfo: CardInfo };

export function categoryPageId(categoryId: string, subcategoryId?: string | null): string {
  return `category:${categoryId}${subcategoryId ? `:${subcategoryId}` : ''}`;
}

/**
 * Which axis a collection is laid out on is a `Layout` question, and the wire already answers it:
 * `swiggy.gandalf.widgets.v2.Layout.horizontal_scroll_enabled` (field 3, `messages.proto:5132`,
 * recovered from `Layout.java` and already authored from a live capture at `assemble.ts`). A Home
 * rail sets it; a PLP grid leaves it at the proto default, so the client walks the collection down
 * the page in `layout.columns` columns instead of across it in one row.
 *
 * This deliberately does NOT read `ItemCollectionCard.view_type`. The enum value meaning "grid" was
 * never recovered ([needs-state], `cards.ts`), and minting one would be fabricated ground truth.
 * `layout.columns` alone cannot decide it either — Home's rails carry `columns: 3` and use it to
 * size their peeking cards, so "has columns" is true of rails too.
 */
export function shouldFlattenItemCollectionForCategoryPage(layout: LayoutValue): boolean {
  return layout.horizontal_scroll_enabled !== true;
}

function gridCollection(cardInfo: CardInfo) {
  if (!hasCard(cardInfo) || !isGridWidget(cardInfo.card)) return null;
  const child = cardInfo.card.value.grid_elements?.info_with_style;
  return child && isItemCollectionCard(child) ? { grid: cardInfo.card, collection: child } : null;
}

export function isEmptyCategoryPage(feed: HomeFeedEnvelope): boolean {
  const grids = extractPageChrome(feed.success).contentCards.flatMap((cardInfo) => {
    const entry = gridCollection(cardInfo);
    return entry && shouldFlattenItemCollectionForCategoryPage(entry.grid.value.layout)
      ? [entry.collection.value.items] : [];
  });
  return grids.length > 0 && grids.every((items) => items.length === 0);
}

export function categoryListItems(feed: HomeFeedEnvelope): CategoryListItem[] {
  const occurrences = new Map<string, number>();
  return extractPageChrome(feed.success).contentCards.flatMap<CategoryListItem>((cardInfo, index) => {
    const entry = gridCollection(cardInfo);
    if (entry && shouldFlattenItemCollectionForCategoryPage(entry.grid.value.layout)) {
      const columns = Math.max(1, entry.grid.value.layout.columns);
      return entry.collection.value.items.map((product, productIndex) => {
        const occurrence = occurrences.get(product.id) ?? 0;
        occurrences.set(product.id, occurrence + 1);
        return { kind: 'product' as const, key: `product:${product.id}${occurrence ? `:${occurrence}` : ''}`, product, columns, columnIndex: productIndex % columns };
      });
    }
    const typeUrl = hasCard(cardInfo) ? cardInfo.card.type_url : 'card-info-oneof';
    return [{ kind: 'card' as const, key: `card:${typeUrl}:${index}`, cardInfo }];
  });
}

export function categoryListColumnCount(items: CategoryListItem[]): number {
  return items.reduce((count, item) => item.kind === 'product' ? leastCommonMultiple(count, item.columns) : count, 1);
}
function leastCommonMultiple(left: number, right: number): number { return Math.abs(left * right) / greatestCommonDivisor(left, right); }
function greatestCommonDivisor(left: number, right: number): number { let a = Math.abs(left); let b = Math.abs(right); while (b) { const r = a % b; a = b; b = r; } return a || 1; }
