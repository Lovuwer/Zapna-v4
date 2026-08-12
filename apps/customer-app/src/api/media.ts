import { API_BASE_URL } from './config';

const HTTP_MEDIA = /^https:\/\/[^\s]+$/i;
const CONTROL_PLANE_MEDIA = /^\/media\/[a-z0-9-]+\/[a-z0-9-]+\.(?:avif|jpe?g|png|webp)$/i;
const PROCESSED_PRODUCT_VARIANT = /^\/variants\/staging\/[a-f0-9]{64}$/;
const HTTP_ANIMATION = /^https:\/\/[^\s]+\.(?:json|lottie)(?:\?[^\s]*)?$/i;
const CONTROL_PLANE_ANIMATION = /^\/media\/motion\/[a-z0-9-]+\.(?:json|lottie)$/i;

/**
 * Turns a server-authored media source into an Image-safe URI without interpreting its identity.
 *
 * Relative paths are deliberately restricted to the control plane's read-only media surface and
 * V2-029's processed product-variant namespace. Opaque image IDs remain opaque and fall back in
 * the renderer; file/data/content schemes never cross into `expo-image`.
 */
export function resolveServerMediaUri(source: string | null | undefined): string | null {
  const value = source?.trim();
  if (!value) return null;
  if (HTTP_MEDIA.test(value)) return value;
  if (!CONTROL_PLANE_MEDIA.test(value) && !PROCESSED_PRODUCT_VARIANT.test(value)) return null;
  return `${API_BASE_URL.replace(/\/+$/, '')}${value}`;
}

/** Lottie-specific sibling of `resolveServerMediaUri`; executable/file/data schemes stay closed. */
export function resolveServerAnimationUri(source: string | null | undefined): string | null {
  const value = source?.trim();
  if (!value) return null;
  if (HTTP_ANIMATION.test(value)) return value;
  if (!CONTROL_PLANE_ANIMATION.test(value)) return null;
  return `${API_BASE_URL.replace(/\/+$/, '')}${value}`;
}
