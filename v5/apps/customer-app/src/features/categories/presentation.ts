import {
  isGridWidget,
  isSearchBar,
  type CardInfo,
} from '../../api/envelope';

export type CategoriesBodyState =
  | 'loading'
  | 'error'
  | 'empty'
  | 'server-state'
  | 'populated';

interface CategoriesBodyStateInput {
  isPending: boolean;
  isError: boolean;
  cards: CardInfo[];
}

/**
 * Makes one atomic body decision without confusing an unsupported card with an empty taxonomy.
 * Copy and CTAs remain server-owned; this layer never invents a visual fallback.
 */
export function resolveCategoriesBodyState({
  isPending,
  isError,
  cards,
}: CategoriesBodyStateInput): CategoriesBodyState {
  if (isPending) return 'loading';
  if (isError) return 'error';
  if (cards.some(({ card }) => card !== undefined && isGridWidget(card))) {
    return 'populated';
  }
  if (cards.some(({ card }) => card !== undefined && !isSearchBar(card))) {
    return 'server-state';
  }
  return 'empty';
}
