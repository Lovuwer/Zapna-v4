import type { PageConfigs, PageConfigsValue } from '../../api/envelope';
import {
  normalizeServiceabilityType,
  normalizeStatus,
  ServiceabilityStatus,
  ServiceabilityType,
  type ServiceabilityDetails,
} from '../../api/serviceability';

export type PageConfigCardinality =
  | 'absent'
  | 'single'
  | 'ambiguous'
  | 'malformed';

export interface ResolvedPageConfig {
  cardinality: PageConfigCardinality;
  /** The one server-authored value, or null when no deterministic value exists. */
  value: PageConfigsValue | null;
  serviceabilityStatus: ServiceabilityStatus | null;
  serviceabilityType: ServiceabilityType | null;
}

/**
 * Resolves repeated page-level config without inventing precedence.
 *
 * A missing config is allowed because not every surface consumes PageConfigs. More than one
 * config is ambiguous: wire order is meaningful, but the recovered contract contains no
 * "first wins" or "last wins" rule. Consumers therefore receive an invalid serviceability
 * verdict instead of choosing one arbitrarily.
 */
export function resolvePageConfig(
  configs: readonly PageConfigs[],
  occurrenceCount: number = configs.length
): ResolvedPageConfig {
  if (occurrenceCount === 0 && configs.length === 0) {
    return {
      cardinality: 'absent',
      value: null,
      serviceabilityStatus: null,
      serviceabilityType: null,
    };
  }

  if (
    !Number.isInteger(occurrenceCount) ||
    occurrenceCount < 0 ||
    occurrenceCount !== configs.length
  ) {
    return {
      cardinality: 'malformed',
      value: null,
      serviceabilityStatus:
        ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID,
      serviceabilityType: ServiceabilityType.SERVICEABILITY_TYPE_INVALID,
    };
  }

  if (configs.length !== 1) {
    return {
      cardinality: 'ambiguous',
      value: null,
      serviceabilityStatus:
        ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID,
      serviceabilityType: ServiceabilityType.SERVICEABILITY_TYPE_INVALID,
    };
  }

  const value = configs[0].value;
  return {
    cardinality: 'single',
    value,
    serviceabilityStatus: normalizeStatus(value.serviceability_status),
    serviceabilityType: normalizeServiceabilityType(
      value.serviceability_type
    ),
  };
}

/**
 * Applies only the verdict fields owned by PageConfigs. SLA and banner copy remain the
 * session serviceability response's server-authored display values; the client neither
 * composes nor derives them from pod details.
 */
export function applyPageConfigServiceability(
  base: ServiceabilityDetails | null,
  configs: readonly PageConfigs[],
  occurrenceCount: number = configs.length
): ServiceabilityDetails | null {
  if (!base) return null;

  const resolved = resolvePageConfig(configs, occurrenceCount);
  if (resolved.cardinality === 'absent') return base;

  return {
    ...base,
    serviceabilityStatus:
      resolved.serviceabilityStatus ??
      ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID,
    serviceabilityType:
      resolved.serviceabilityType ??
      ServiceabilityType.SERVICEABILITY_TYPE_INVALID,
  };
}
