export enum ServiceabilityStatus {
  SERVICEABILITY_STATUS_INVALID = 'SERVICEABILITY_STATUS_INVALID',
  SERVICEABILITY_STATUS_NON_SERVICEABLE = 'SERVICEABILITY_STATUS_NON_SERVICEABLE',
  SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER = 'SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER',
  SERVICEABILITY_STATUS_SERVICEABLE = 'SERVICEABILITY_STATUS_SERVICEABLE',
}

export enum ServiceabilityType {
  SERVICEABILITY_TYPE_INVALID = 'SERVICEABILITY_TYPE_INVALID',
  SERVICEABILITY_TYPE_DEFAULT = 'SERVICEABILITY_TYPE_DEFAULT',
  SERVICEABILITY_TYPE_FAST_SERVICEABLE = 'SERVICEABILITY_TYPE_FAST_SERVICEABLE',
  SERVICEABILITY_TYPE_REGULAR_SERVICEABLE = 'SERVICEABILITY_TYPE_REGULAR_SERVICEABLE',
}

// SYS-17 A2 documents 19 wire values. This bounded slice ships only the reasons its
// configured zones can produce, plus the proto identity default.
export enum NonServiceableReason {
  NON_SERVICEABLE_REASON_INVALID = 'NON_SERVICEABLE_REASON_INVALID',
  NON_SERVICEABLE_REASON_RESTAURANT_NOT_OPEN = 'NON_SERVICEABLE_REASON_RESTAURANT_NOT_OPEN',
  NON_SERVICEABLE_REASON_OUT_OF_ZONE = 'NON_SERVICEABLE_REASON_OUT_OF_ZONE',
}

export interface Sla {
  text: string;
}

export interface UnserviceableBanner {
  imageId: string;
  title: string;
  subtitle: string;
  description: string;
}

export interface ServiceabilityDetails {
  serviceabilityStatus: ServiceabilityStatus;
  serviceabilityType: ServiceabilityType;
  sla: Sla | null;
  banner: UnserviceableBanner | null;
  nonServiceableReason: NonServiceableReason;
}

const KNOWN_STATUSES = new Set<string>(Object.values(ServiceabilityStatus));
const KNOWN_TYPES = new Set<string>(Object.values(ServiceabilityType));

export function normalizeStatus(raw: unknown): ServiceabilityStatus {
  return typeof raw === 'string' && KNOWN_STATUSES.has(raw)
    ? (raw as ServiceabilityStatus)
    : ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID;
}

export function normalizeServiceabilityType(raw: unknown): ServiceabilityType {
  return typeof raw === 'string' && KNOWN_TYPES.has(raw)
    ? (raw as ServiceabilityType)
    : ServiceabilityType.SERVICEABILITY_TYPE_INVALID;
}

export function canBrowseFeed(status: unknown): boolean {
  return (
    status === ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE ||
    status === ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER
  );
}

export function canPlaceOrder(status: unknown): boolean {
  return status === ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE;
}

const KNOWN_REASONS = new Set<string>(Object.values(NonServiceableReason));

const asString = (value: unknown): string => (typeof value === 'string' ? value : '');

/**
 * Reads a wire verdict into the shape the client renders.
 *
 * Every field degrades to its proto identity default rather than throwing (SYS-17 A2/A4): an
 * absent enum IS its zero value, not "missing", and a status we cannot interpret is never
 * rendered as serviceable. A malformed payload therefore lands on the non-orderable fallback,
 * which is the safe direction — the failure that matters here is showing an orderable feed for
 * a location that is not.
 */
export function normalizeServiceability(raw: unknown): ServiceabilityDetails {
  const source = (raw ?? {}) as Record<string, unknown>;
  const sla = source.sla as Record<string, unknown> | null | undefined;
  const banner = source.banner as Record<string, unknown> | null | undefined;
  const reason = asString(source.nonServiceableReason);

  return {
    serviceabilityStatus: normalizeStatus(source.serviceabilityStatus),
    serviceabilityType: normalizeServiceabilityType(source.serviceabilityType),
    // An SLA with no text is no SLA: the header falls back to address-only (SYS-17 A5).
    sla: sla && asString(sla.text) ? { text: asString(sla.text) } : null,
    // Each line defaults to '' so the renderer can omit it. '' means the operator left it
    // blank — never substitute a placeholder.
    banner: banner
      ? {
          imageId: asString(banner.imageId),
          title: asString(banner.title),
          subtitle: asString(banner.subtitle),
          description: asString(banner.description),
        }
      : null,
    nonServiceableReason: KNOWN_REASONS.has(reason)
      ? (reason as NonServiceableReason)
      : NonServiceableReason.NON_SERVICEABLE_REASON_INVALID,
  };
}
