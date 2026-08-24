import { afterEach, describe, expect, mock, test } from 'bun:test';

import { getBottomBar } from '../bottom-bar';
import { TYPE_URLS } from '../envelope';

const originalFetch = globalThis.fetch;

afterEach(() => {
  globalThis.fetch = originalFetch;
});

function response(body: unknown, status = 200): Response {
  return Response.json(body, { status });
}

describe('fixed BottomBar transport', () => {
  test('loads independently of a Home route response', async () => {
    const fetchMock = mock(async (_input: RequestInfo | URL, _init?: RequestInit) =>
      response({
        request_id: 'chrome-request',
        success: {
          card: {
            type_url: TYPE_URLS.bottomBar,
            value: {
              options: [{
                id: 'home',
                title: 'Home',
                cta: { link: '/', text: 'Home', type: 'deeplink' },
              }],
            },
          },
        },
      })
    );
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    const card = await getBottomBar();
    expect(card.value.options?.[0]?.id).toBe('home');
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(String(fetchMock.mock.calls[0]?.[0])).toEndWith('/chrome/bottom-bar');
  });

  test('rejects malformed or failed shell responses without a fixture', async () => {
    globalThis.fetch = mock(async (_input: RequestInfo | URL, _init?: RequestInit) =>
      response({ success: { card: { type_url: TYPE_URLS.bottomBar, value: [] } } })
    ) as unknown as typeof fetch;
    await expect(getBottomBar()).rejects.toMatchObject({
      kind: 'decode',
    });

    globalThis.fetch = mock(async (_input: RequestInfo | URL, _init?: RequestInit) =>
      response({ error: 'down' }, 503)
    ) as unknown as typeof fetch;
    await expect(getBottomBar()).rejects.toMatchObject({
      kind: 'http',
    });
  });
});
