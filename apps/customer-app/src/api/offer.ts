import { API_BASE_URL } from './config';

export type {
  ImOfferData,
  OfferColorRole,
  OfferTitle,
  OfferProgressBar,
  OfferProgressBarData,
  ProgressNudge,
  PostNudge,
} from './offer-contract';
import type { ImOfferData } from './offer-contract';

function isImOfferData(value: unknown): value is ImOfferData {
  const v = value as ImOfferData | null;
  return (
    !!v &&
    typeof v.movCrossed === 'boolean' &&
    !!v.progressBarData &&
    typeof v.progressBarData.progressBarCount === 'number' &&
    Array.isArray(v.progressingNudges) &&
    Array.isArray(v.postNudges) &&
    !!v.emptyCartTitle &&
    typeof v.emptyCartTitle.text === 'string' &&
    typeof v.emptyCartTitle.colorRole === 'string'
  );
}

/**
 * The offer is a decoration on a cart the client already owns. A transport or shape failure
 * returns `null` — the pill renders the count without the nudge — rather than throwing or
 * inventing an offer. An abort is deliberate (a newer cart change superseded this fetch) and
 * is re-thrown so the caller can distinguish it from a real failure.
 *
 * A non-empty cart is addressed by `cartId`, never by a total. An id-less request is the
 * server-defined empty-cart offer. A client-supplied total would be a second bill authority
 * that could disagree with the first.
 */
export async function getCartOffer(
  cartId?: string,
  opts: { signal?: AbortSignal } = {}
): Promise<ImOfferData | null> {
  let response: Response;
  try {
    response = await fetch(
      `${API_BASE_URL}/cart-offer${cartId ? `?cartId=${encodeURIComponent(cartId)}` : ''}`,
      { signal: opts.signal }
    );
  } catch (error) {
    if ((error as Error)?.name === 'AbortError') throw error;
    console.warn('[offer] control plane unreachable, hiding offer:', error);
    return null;
  }
  if (!response.ok) return null;
  const body = (await response.json()) as { success?: unknown };
  return isImOfferData(body?.success) ? body.success : null;
}
