import { useEffect, useRef, useState } from 'react';
import { getCartOffer } from '../../api/offer';
import type { ImOfferData } from '../../api/offer';
import { CART_PILL_MOTION } from './cartPillMotion';

type FetchOffer = (
  cartId: string | undefined,
  opts: { signal?: AbortSignal }
) => Promise<ImOfferData | null>;

/**
 * Framework-free debounce + cancel-in-flight core (the tested unit). Each `request` coalesces
 * rapid cart edits over `debounceMs` and aborts the previous in-flight fetch — mirroring the
 * researched `p0.b(50L)` debounce + `A.g(null)` cancel. A zero count requests the
 * server-defined empty-cart offer without a cart id.
 *
 * A non-empty offer is addressed by `cartId`; the zero-count offer is explicitly id-less.
 * `count` never supplies an amount, so the server's bill stays the sole authority for what the
 * offer says.
 */
export function createOfferFetcher(
  fetchOffer: FetchOffer,
  debounceMs: number,
  onResult: (offer: ImOfferData | null) => void
) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let controller: AbortController | undefined;

  return {
    request(cartId: string | undefined, count: number) {
      clearTimeout(timer);
      controller?.abort();
      if (count > 0 && !cartId) {
        onResult(null);
        return;
      }
      const c = new AbortController();
      controller = c;
      timer = setTimeout(() => {
        fetchOffer(count === 0 ? undefined : cartId, { signal: c.signal })
          .then((offer) => {
            if (!c.signal.aborted) onResult(offer);
          })
          .catch((error) => {
            if ((error as Error)?.name !== 'AbortError') onResult(null);
          });
      }, debounceMs);
    },
    dispose() {
      clearTimeout(timer);
      controller?.abort();
    },
  };
}

export function useCartOffer(cartId: string | undefined, count: number): ImOfferData | null {
  const [offer, setOffer] = useState<ImOfferData | null>(null);
  const fetcherRef = useRef<ReturnType<typeof createOfferFetcher> | undefined>(undefined);
  if (!fetcherRef.current) {
    fetcherRef.current = createOfferFetcher(
      getCartOffer,
      CART_PILL_MOTION.offerDebounceMs,
      setOffer
    );
  }
  useEffect(() => {
    fetcherRef.current!.request(cartId, count);
  }, [cartId, count]);
  useEffect(() => () => fetcherRef.current!.dispose(), []);
  return offer;
}
