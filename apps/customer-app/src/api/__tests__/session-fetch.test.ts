import { afterEach, beforeEach, expect, test } from 'bun:test';
import { TYPE_URLS, type HomeFeedEnvelope } from '../envelope';
import { getLanding } from '../landing';
import { getSession, type Session } from '../session';
import {
  NonServiceableReason,
  ServiceabilityStatus,
  ServiceabilityType,
} from '../serviceability';
import { useSession } from '../../store/session';

const realFetch = globalThis.fetch;
const LOCATION = { lat: 9.594, lng: 76.5238 };
const servedSession: Session = {
  serviceability: {
    serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE,
    serviceabilityType: ServiceabilityType.SERVICEABILITY_TYPE_FAST_SERVICEABLE,
    sla: { text: '10–15 mins' },
    banner: null,
    nonServiceableReason: NonServiceableReason.NON_SERVICEABLE_REASON_INVALID,
  },
  tabs: [{ id: 'fresh', label: 'Fresh', icon: 'leaf' }],
};

const servedFeed = {
  request_id: 'req-cached',
  page_id: 'home:fresh',
  success: {
    cards: [
      {
        card: {
          type_url: TYPE_URLS.gridWidget,
          value: {
            layout: { rows: 1, columns: 1 },
            header_: null,
            footer: null,
            analytics: {
              screen_name: 'home',
              context: 'test',
              object_value: 'test',
              impression_object_name: 'home-hero',
              click_object_name: 'home-hero-click',
              attribution_context: '',
              position: 0,
              extra_fields: {},
            },
            frequency_capping: null,
            grid_elements: { info_with_style: { type_url: TYPE_URLS.imageCardInfo, value: { image_id: 'fresh', title: 'Fresh' } } },
          },
        },
      },
    ],
  },
} as unknown as HomeFeedEnvelope;

const respondWith = (body: unknown) => {
  globalThis.fetch = ((_url: string | URL | Request, _init?: RequestInit) =>
    Promise.resolve(new Response(JSON.stringify(body), { status: 200 }))) as unknown as typeof fetch;
};

beforeEach(() => {
  useSession.setState({ lastSession: null, lastSessionKey: null, lastFeeds: {} });
});

afterEach(() => {
  globalThis.fetch = realFetch;
});

test('a cached session and feed survive a transport failure', async () => {
  respondWith(servedSession);
  expect(await getSession(LOCATION.lat, LOCATION.lng)).toEqual(servedSession);

  respondWith(servedFeed);
  await expect(getLanding('fresh', LOCATION)).resolves.toEqual(servedFeed);

  globalThis.fetch = (() => Promise.reject(new Error('offline'))) as unknown as typeof fetch;
  await expect(getSession(LOCATION.lat, LOCATION.lng)).resolves.toEqual(servedSession);
  await expect(getLanding('fresh', LOCATION)).resolves.toEqual(servedFeed);
});

test('never puts coordinates in the request URL', async () => {
  let requestUrl = '';
  let requestInit: RequestInit | undefined;
  globalThis.fetch = ((url: string | URL | Request, init?: RequestInit) => {
    requestUrl = String(url);
    requestInit = init;
    return Promise.resolve(new Response(JSON.stringify(servedSession), { status: 200 }));
  }) as unknown as typeof fetch;

  await getSession(LOCATION.lat, LOCATION.lng);

  expect(requestUrl).not.toContain('lat');
  expect(requestUrl).not.toContain('lng');
  expect(requestUrl).not.toContain('?');
  expect(requestInit?.method).toBe('POST');
  expect(JSON.parse(requestInit?.body as string)).toEqual(LOCATION);
});

// A session resolved for one address must not authorise tabs for a different one.
test('a cached session is not reused for a different location', async () => {
  respondWith(servedSession);
  await getSession(LOCATION.lat, LOCATION.lng);

  globalThis.fetch = (() => Promise.reject(new Error('offline'))) as unknown as typeof fetch;
  await expect(getSession(12.9716, 77.5946)).rejects.toThrow();
});

// Reporting `serviceable: false` because a request failed would tell the user they live
// outside the delivery area. Throwing surfaces it as the network problem it is.
test('a transport failure with no cached session throws rather than claiming unserviceable', async () => {
  globalThis.fetch = (() => Promise.reject(new Error('offline'))) as unknown as typeof fetch;
  await expect(getSession(LOCATION.lat, LOCATION.lng)).rejects.toThrow();
});

test('a browsable session with no tabs is rejected as malformed', async () => {
  respondWith({ serviceability: servedSession.serviceability, tabs: [] });
  await expect(getSession(LOCATION.lat, LOCATION.lng)).rejects.toThrow();
});

// The banner state is browsable too, so the empty-tabs rule has to cover it — not just the
// plainly serviceable one.
test('a serviceable-with-banner session with no tabs is also rejected', async () => {
  respondWith({
    serviceability: {
      ...servedSession.serviceability,
      serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_SERVICEABLE_WITH_BANNER,
    },
    tabs: [],
  });
  await expect(getSession(LOCATION.lat, LOCATION.lng)).rejects.toThrow();
});

// SYS-17 A3/A4: a status the client cannot interpret is never rendered as serviceable, but it
// must not throw either — throwing would route it to the transport-failure path, which claims
// something different about the world.
test('an unknown status resolves to the non-orderable fallback instead of throwing', async () => {
  respondWith({ serviceability: { serviceabilityStatus: 'SOMETHING_NEW' }, tabs: [] });
  const session = await getSession(LOCATION.lat, LOCATION.lng);

  expect(session.serviceability.serviceabilityStatus).toBe(
    ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID
  );
});

test('a response with no serviceability at all falls back to invalid, not serviceable', async () => {
  respondWith({ tabs: [] });
  const session = await getSession(LOCATION.lat, LOCATION.lng);

  expect(session.serviceability.serviceabilityStatus).toBe(
    ServiceabilityStatus.SERVICEABILITY_STATUS_INVALID
  );
  expect(session.serviceability.sla).toBeNull();
  expect(session.serviceability.banner).toBeNull();
});

// An operator who blanks a line means "omit it". Rendering '' as a placeholder would put copy
// on screen that nobody authored.
test('blank banner lines survive as empty strings rather than becoming placeholders', async () => {
  respondWith({
    serviceability: {
      serviceabilityStatus: ServiceabilityStatus.SERVICEABILITY_STATUS_NON_SERVICEABLE,
      banner: { title: 'We do not deliver here yet' },
    },
    tabs: [],
  });
  const session = await getSession(LOCATION.lat, LOCATION.lng);

  expect(session.serviceability.banner).toEqual({
    imageId: '',
    title: 'We do not deliver here yet',
    subtitle: '',
    description: '',
  });
});
