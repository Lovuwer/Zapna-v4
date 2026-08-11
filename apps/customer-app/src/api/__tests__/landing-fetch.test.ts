import { afterEach, describe, expect, test } from 'bun:test';
import {
  FeedRequestError,
  getFeedErrorMessage,
  getLanding,
  getPage,
  isStaleFeed,
} from '../landing';
import { hasCard, TYPE_URLS, type CardInfo, type HomeFeedEnvelope } from '../envelope';
import { useSession } from '../../store/session';
import { decodeCard } from '../../../server/decode';

const realFetch = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = realFetch;
  useSession.setState({ lastFeeds: {}, lastSession: null, lastSessionKey: null });
});

function mockFetch(impl: (url: string) => Response | Promise<Response>) {
  const calls: string[] = [];
  globalThis.fetch = ((input: RequestInfo | URL) => {
    const url = typeof input === 'string' ? input : input.toString();
    calls.push(url);
    return Promise.resolve(impl(url));
  }) as typeof fetch;
  return calls;
}

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

function gridCard(childTypeUrl: string = TYPE_URLS.imageCardInfo, value: Record<string, unknown> = { image_id: 'served' }): CardInfo {
  return { card: { type_url: TYPE_URLS.gridWidget, value: {
    layout: { rows: 1, columns: 1 }, header_: null, footer: null,
    analytics: { screen_name: 'home', context: 'test', object_value: 'test', impression_object_name: 'test', click_object_name: 'test', attribution_context: '', position: 0, extra_fields: {} },
    frequency_capping: null, grid_elements: { info_with_style: { type_url: childTypeUrl, value } },
  } } };
}

const envelope = (cards: CardInfo[]): HomeFeedEnvelope => ({ request_id: 'req-1', page_id: 'home:test', success: { cards } });

describe('getLanding transport', () => {
  test('requests the tab it was given', async () => {
    const calls = mockFetch(() => jsonResponse(envelope([])));
    await getLanding('monsoon');
    expect(calls).toHaveLength(1);
    expect(calls[0]).toContain('tabId=monsoon');
  });

  test('percent-encodes an awkward tab id', async () => {
    const calls = mockFetch(() => jsonResponse(envelope([])));
    await getLanding('50% off/summer');
    expect(calls[0]).toContain('tabId=50%25%20off%2Fsummer');
  });

  test('returns the served envelope, not the bundled fixture', async () => {
    const served = envelope([gridCard()]);
    mockFetch(() => jsonResponse(served));
    expect(await getLanding('fresh')).toEqual(served);
  });

  test('a transport failure with no exact cache fails closed', async () => {
    mockFetch(() => { throw new Error('ECONNREFUSED'); });
    await expect(getLanding('fresh')).rejects.toMatchObject({
      kind: 'transport',
      serverMessage: undefined,
    });
  });

  test('a transport failure reuses only the exact location-scoped last-good feed', async () => {
    const served = envelope([gridCard()]);
    const location = { lat: 9.59409, lng: 76.5238 };
    mockFetch(() => jsonResponse(served));
    await getLanding('fresh', location);
    mockFetch(() => { throw new Error('offline'); });
    expect(await getLanding('fresh', location)).toEqual(served);
    await expect(
      getLanding('fresh', { lat: 9.6178, lng: 76.4303 })
    ).rejects.toMatchObject({ kind: 'transport' });
  });

  test('marks a cache-served envelope stale, and a live one not (F-071 / F-072)', async () => {
    const served = envelope([gridCard()]);
    const location = { lat: 9.59409, lng: 76.5238 };
    mockFetch(() => jsonResponse(served));
    const fresh = await getLanding('fresh', location);
    // A successful fetch is never stale — including the one whose body gets cached.
    expect(isStaleFeed(fresh)).toBe(false);

    mockFetch(() => { throw new Error('offline'); });
    const cached = await getLanding('fresh', location);
    expect(cached).toEqual(served);
    // Same content, but the caller can now tell the user it is the last update rather than
    // letting a failed refresh look exactly like a successful one.
    expect(isStaleFeed(cached)).toBe(true);
    // Marked per serve, so a second failure re-renders instead of hitting reference equality.
    expect(cached).not.toBe(fresh);
    expect(isStaleFeed(null)).toBe(false);
    expect(isStaleFeed(undefined)).toBe(false);
  });

  test('sends the selected location on the Home request', async () => {
    const calls = mockFetch(() => jsonResponse(envelope([])));
    await getLanding('all', { lat: 9.59409, lng: 76.5238 });
    expect(calls[0]).toContain(
      'tabId=all&lat=9.59409&lng=76.5238'
    );
  });

  test('an HTTP error throws instead of falling back', () => {
    mockFetch(() => jsonResponse({ error: 'unknown tab' }, 404));
    return expect(getLanding('nope')).rejects.toThrow();
  });

  test('a 500 throws too', () => {
    mockFetch(() => new Response('boom', { status: 500 }));
    return expect(getLanding('fresh')).rejects.toThrow();
  });

  test('a payload with no cards array throws', () => {
    mockFetch(() => jsonResponse({ request_id: 'r', page_id: 'p', success: {} }));
    return expect(getLanding('fresh')).rejects.toThrow();
  });

  test('an unknown card type is diagnosed and the remaining cards decode', async () => {
    mockFetch(() => jsonResponse(envelope([
      gridCard(TYPE_URLS.imageCardInfo, { image_id: 'keep' }),
      { card: { type_url: 'type.googleapis.com/swiggy.im.v1.SomeFutureCard', value: { anything: true } } },
      gridCard(TYPE_URLS.itemCollectionCard, { title: 'Keep me too', view_type: 'VIEW_TYPE_OIC_V4', items: [] }),
    ])));
    const feed = await getLanding('fresh');
    const decoded = feed.success.cards.flatMap((info) => hasCard(info) ? [decodeCard(info.card)] : []);
    expect(decoded.filter((card) => 'reason' in card)).toEqual([
      expect.objectContaining({ typeUrl: 'type.googleapis.com/swiggy.im.v1.SomeFutureCard', reason: expect.stringContaining('No recovered decoder') }),
    ]);
    expect(decoded.filter((card) => !('reason' in card))).toHaveLength(2);
  });
});

describe('getPage transport', () => {
  test('requests the page id it was given', async () => {
    const calls = mockFetch(() => jsonResponse(envelope([])));
    await getPage('category:fresh-items:fresh-vegetables');
    expect(calls[0]).toContain('pageId=category%3Afresh-items%3Afresh-vegetables');
  });

  test('sends sort in the page query', async () => {
    const calls = mockFetch(() => jsonResponse(envelope([])));
    await getPage('category:fresh-items', 'price_asc');
    expect(calls[0]).toContain('pageId=category%3Afresh-items&sort=price_asc');
  });

  test('sends the selected location and isolates its offline cache entry', async () => {
    const central = { ...envelope([]), request_id: 'central' };
    const outside = { ...envelope([]), request_id: 'outside' };
    const centralLocation = { lat: 12.9716, lng: 77.5946 };
    const outsideLocation = { lat: 0, lng: 0 };
    const calls = mockFetch((url) =>
      jsonResponse(url.includes('lat=12.9716') ? central : outside)
    );

    await getPage('categories', undefined, false, centralLocation);
    await getPage('categories', undefined, false, outsideLocation);
    expect(calls[0]).toContain('pageId=categories&lat=12.9716&lng=77.5946');
    expect(calls[1]).toContain('pageId=categories&lat=0&lng=0');

    mockFetch(() => {
      throw new Error('offline');
    });
    expect(await getPage('categories', undefined, false, centralLocation)).toEqual(central);
    expect(await getPage('categories', undefined, false, outsideLocation)).toEqual(outside);
  });

  test('sorted and unsorted pages keep separate offline cache entries', async () => {
    const unsorted = { ...envelope([]), request_id: 'unsorted' };
    const sorted = { ...envelope([]), request_id: 'sorted' };
    mockFetch((url) => jsonResponse(url.includes('sort=price_asc') ? sorted : unsorted));
    await getPage('category:fresh-items');
    await getPage('category:fresh-items', 'price_asc');
    mockFetch(() => { throw new Error('offline'); });
    expect(await getPage('category:fresh-items')).toEqual(unsorted);
    expect(await getPage('category:fresh-items', 'price_asc')).toEqual(sorted);
  });

  test('an unknown page propagates the control-plane error', () => {
    mockFetch(() => new Response('missing', { status: 404 }));
    return expect(getPage('category:missing')).rejects.toThrow();
  });

  test('preserves only server-authored HTTP error copy for the shared error state', async () => {
    mockFetch(() => jsonResponse({ error: 'This directory is temporarily unavailable' }, 503));
    try {
      await getPage('categories');
      throw new Error('expected getPage to reject');
    } catch (error) {
      expect(error).toBeInstanceOf(FeedRequestError);
      expect((error as FeedRequestError).kind).toBe('http');
      expect(getFeedErrorMessage(error)).toBe(
        'This directory is temporarily unavailable',
      );
    }
  });

  test('distinguishes transport and decode failures without inventing visible copy', async () => {
    mockFetch(() => {
      throw new Error('offline');
    });
    await expect(getPage('categories')).rejects.toMatchObject({
      kind: 'transport',
      serverMessage: undefined,
    });

    mockFetch(() => new Response('{broken', { status: 200 }));
    try {
      await getPage('categories');
      throw new Error('expected getPage to reject');
    } catch (error) {
      expect(error).toBeInstanceOf(FeedRequestError);
      expect((error as FeedRequestError).kind).toBe('decode');
      expect(getFeedErrorMessage(error)).toBeUndefined();
    }
  });

  test('the server-authored title and rail survive normalization', async () => {
    // `store` (F-110) is the flag that tells the rail one entry is a shop, not a category.
    const rail = [{ id: null, name: 'Fresh Vegetables', image: 'fresh-vegetables.jpg' }, { id: 'necta-store', name: 'necta', image: 'necta-store.jpg', store: true }];
    mockFetch(() => jsonResponse({ ...envelope([]), success: { cards: [], title: 'Fresh Vegetables', rail } }));
    const page = await getPage('category:fresh-vegetables');
    expect(page.success.title).toBe('Fresh Vegetables');
    expect(page.success.rail).toEqual(rail);
  });

  test('a malformed title or rail degrades instead of throwing', async () => {
    mockFetch(() => jsonResponse({ ...envelope([]), success: { cards: [], title: 42, rail: [{ id: 'keep', name: 'Keep', image: 'keep.jpg' }, { id: 'no-name', image: 'x.jpg' }, { id: 7, name: 'Bad id', image: 'x.jpg' }, { id: 'bad-store', name: 'Bad store', image: 'x.jpg', store: 'yes' }, 'not-an-entry'] } }));
    const page = await getPage('category:fresh-vegetables');
    expect(page.success.title).toBeUndefined();
    expect(page.success.rail).toEqual([{ id: 'keep', name: 'Keep', image: 'keep.jpg' }]);
  });

  test('a malformed facet entry is dropped without throwing', async () => {
    mockFetch(() => jsonResponse({ ...envelope([]), success: { cards: [], facets: [{ value: 'price_drop', label: 'Price Drop', count: 3 }, { value: 'brand', label: 'Brand', count: 'many' }, { value: 'type', label: 'Type', count: 1 }, 'not-an-entry'] } }));
    expect((await getPage('category:snacks-drinks')).success.facets).toEqual([{ value: 'price_drop', label: 'Price Drop', count: 3 }, { value: 'type', label: 'Type', count: 1 }]);
  });

  test('a home envelope stays free of the PLP-only fields', async () => {
    mockFetch(() => jsonResponse(envelope([])));
    const feed = await getLanding('fresh');
    expect('title' in feed.success).toBe(false);
    expect('rail' in feed.success).toBe(false);
  });
});
