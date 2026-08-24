import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { getLanding, normalizeEnvelope } from '../landing';
import { useSession } from '../../store/session';

const realFetch = globalThis.fetch;
beforeEach(() => {
  useSession.setState({ lastFeeds: {}, lastSession: null, lastSessionKey: null });
});
afterEach(() => { globalThis.fetch = realFetch; });

describe('getLanding', () => {
  test('all fails closed when no control plane or exact cache exists', async () => {
    globalThis.fetch = (() => {
      throw new Error('offline');
    }) as unknown as typeof fetch;
    await expect(getLanding('all')).rejects.toMatchObject({
      kind: 'transport',
    });
  });

  test('defaults to requesting the all feed', async () => {
    let requestUrl = '';
    globalThis.fetch = ((input: RequestInfo | URL) => {
      requestUrl = String(input);
      return Promise.resolve(
        new Response(
          JSON.stringify({
            request_id: 'request-default',
            page_id: 'home:all',
            success: { cards: [] },
          }),
          { status: 200 }
        )
      );
    }) as typeof fetch;

    expect((await getLanding()).page_id).toBe('home:all');
    expect(requestUrl).toContain('/feed?tabId=all');
  });
});

for (const malformedConfig of [null, undefined]) {
  test(`drops a ${malformedConfig === null ? 'null' : 'undefined'} config entry without dropping its valid sibling`, () => {
    const validCard = { type_url: 'example.test/Card', value: {} };

    expect(normalizeEnvelope({
      request_id: 'r',
      page_id: 'all',
      success: {
        cards: [],
        configs: { PAGE: { config_info: [malformedConfig, { card: validCard }] } },
      },
    }, 'all')).toMatchObject({
      success: { configs: { PAGE: { config_info: [{ card: validCard }] } } },
    });
  });
}
