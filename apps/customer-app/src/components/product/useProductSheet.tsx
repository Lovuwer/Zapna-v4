import type { BottomSheetModal } from '@gorhom/bottom-sheet';
import { useCallback, useRef, useState } from 'react';

import { getProduct } from '../../api/catalog';
import type { Product } from '../../api/types';
import { ProductSheet } from './ProductSheet';

/**
 * One product sheet per screen. A card contributes only its listing ID; current detail
 * facts are loaded before the sheet opens. Render the returned `sheet` once.
 */
export function useProductSheet() {
  const ref = useRef<BottomSheetModal>(null);
  const loadSequence = useRef(0);
  const [product, setProduct] = useState<Product | null>(null);

  const openPdp = useCallback((next: Product) => {
    const sequence = ++loadSequence.current;
    void getProduct(next.id)
      .then((current) => {
        if (sequence !== loadSequence.current) return;
        setProduct(current);
        ref.current?.present();
      })
      .catch(() => {
        if (sequence !== loadSequence.current) return;
        setProduct(null);
      });
  }, []);

  const onClose = useCallback(() => {
    loadSequence.current += 1;
    setProduct(null);
  }, []);

  const sheet = (
    <ProductSheet
      ref={ref}
      product={product}
      initialIndex={1}
      onClose={onClose}
    />
  );

  return { openPdp, sheet };
}
