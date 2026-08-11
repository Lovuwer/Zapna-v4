import { describe, expect, test } from 'bun:test';
import {
  NonServiceableReason,
  ServiceabilityStatus,
  ServiceabilityType,
  type ServiceabilityDetails,
} from '../../../api/serviceability';
import { TYPE_URLS, type PageConfigs } from '../../../api/envelope';
import {
  applyPageConfigServiceability,
  resolvePageConfig,
} from '../pageConfigController';

const base: ServiceabilityDetails = {
  serviceabilityStatus:
    ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER,
  serviceabilityType:
    ServiceabilityType.SERVICEABILITY_TYPE_REGULAR_SERVICEABLE,
  sla: { text: 'Server-authored SLA' },
  banner: {
    imageId: 'closed',
    title: 'Server-authored title',
    subtitle: 'Server-authored subtitle',
    description: 'Server-authored description',
  },
  nonServiceableReason:
    NonServiceableReason.NON_SERVICEABLE_REASON_RESTAURANT_NOT_OPEN,
};

const config = (
  serviceabilityStatus: string,
  serviceabilityType: string
): PageConfigs => ({
  type_url: TYPE_URLS.pageConfigs,
  value: {
    serviceability_status: serviceabilityStatus,
    serviceability_type: serviceabilityType,
  },
});

describe('PageConfigs nonvisual controller', () => {
  test('an absent config preserves the session verdict', () => {
    expect(resolvePageConfig([]).cardinality).toBe('absent');
    expect(applyPageConfigServiceability(base, [])).toBe(base);
  });

  test('one config replaces only the verdict fields', () => {
    const next = applyPageConfigServiceability(base, [
      config(
        ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
        ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE
      ),
    ]);

    expect(next).toEqual({
      ...base,
      serviceabilityStatus:
        ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
      serviceabilityType:
        ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE,
    });
    expect(next?.sla).toBe(base.sla);
    expect(next?.banner).toBe(base.banner);
  });

  test('unknown enum values fail closed instead of being treated as serviceable', () => {
    const next = applyPageConfigServiceability(base, [
      config('NEW_SERVER_STATUS', 'NEW_SERVER_TYPE'),
    ]);

    expect(next?.serviceabilityStatus).toBe(
      ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID
    );
    expect(next?.serviceabilityType).toBe(
      ServiceabilityType.SERVICEABILITY_TYPE_INVALID
    );
  });

  test('a malformed occurrence cannot masquerade as an absent controller', () => {
    expect(resolvePageConfig([], 1)).toMatchObject({
      cardinality: 'malformed',
      serviceabilityStatus:
        ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID,
      serviceabilityType:
        ServiceabilityType.SERVICEABILITY_TYPE_INVALID,
    });
    expect(
      applyPageConfigServiceability(base, [], 1)?.serviceabilityStatus
    ).toBe(ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID);
  });

  test('repeated configs are ambiguous and never acquire first- or last-wins precedence', () => {
    const configs = [
      config(
        ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
        ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE
      ),
      config(
        ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE,
        ServiceabilityType.SERVICEABILITY_TYPE_INVALID
      ),
    ];

    expect(resolvePageConfig(configs)).toMatchObject({
      cardinality: 'ambiguous',
      value: null,
      serviceabilityStatus:
        ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID,
      serviceabilityType:
        ServiceabilityType.SERVICEABILITY_TYPE_INVALID,
    });
    expect(applyPageConfigServiceability(base, configs)?.serviceabilityStatus).toBe(
      ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID
    );
  });

  test('no base session means PageConfigs cannot manufacture serviceability', () => {
    expect(
      applyPageConfigServiceability(null, [
        config(
          ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
          ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE
        ),
      ])
    ).toBeNull();
  });
});
