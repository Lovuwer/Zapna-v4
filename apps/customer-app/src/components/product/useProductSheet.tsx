// zapna/src/components/product/useProductSheet.tsx
import { useCallback, useRef, useState } from 'react';
import type { BottomSheetModal } from '@gorhom/bottom-sheet';
import type { Product } from '../../api/types';
import { ProductSheet } from './ProductSheet';

/**
 * One product sheet per screen. A card body opens the PDP on the Product the card
 * already holds — no fetch — where its variant options remain selectable. Render the
 * returned `sheet` once.
 */
export function useProductSheet() {
  const ref = useRef<BottomSheetModal>(null);
  // The tapped card's Product, held as-is — the sheet renders it without a fetch.
  const [product, setProduct] = useState<Product | null>(null);

  // The cart pill hides while this sheet is open. Registered by `SheetModal` now, for every
  // sheet — this hook used to be the app's only `sheetPresence` caller.

  const openPdp = useCallback((next: Product) => {
    setProduct(next);
    ref.current?.present();
  }, []);

  const onClose = useCallback(() => setProduct(null), []);

  const sheet = (
    <ProductSheet ref={ref} product={product} initialIndex={1} onClose={onClose} />
  );

  return { openPdp, sheet };
}
