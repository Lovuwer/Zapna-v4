import { describe, expect, test } from 'bun:test';

import { API_BASE_URL } from '../config';
import { resolveServerAnimationUri, resolveServerMediaUri } from '../media';

describe('server media URI boundary', () => {
  test('resolves only control-plane media paths against the configured API origin', () => {
    expect(resolveServerMediaUri('/media/tiles/fresh-vegetables.webp')).toBe(
      `${API_BASE_URL}/media/tiles/fresh-vegetables.webp`
    );
    expect(resolveServerMediaUri(' /media/tiles/fresh-fruits.webp ')).toBe(
      `${API_BASE_URL}/media/tiles/fresh-fruits.webp`
    );
  });

  test('preserves HTTPS sources and rejects opaque identities or unsafe schemes', () => {
    expect(resolveServerMediaUri('https://assets.zapna.app/card.webp')).toBe(
      'https://assets.zapna.app/card.webp'
    );
    expect(resolveServerMediaUri('category/fresh-vegetables')).toBeNull();
    expect(resolveServerMediaUri('/media/../private.txt')).toBeNull();
    expect(resolveServerMediaUri('file:///private.txt')).toBeNull();
    expect(resolveServerMediaUri('data:image/png;base64,AAAA')).toBeNull();
  });

  test('keeps animation sources on the bounded Lottie surface', () => {
    expect(resolveServerAnimationUri('/media/motion/daily-picks.json')).toBe(
      `${API_BASE_URL}/media/motion/daily-picks.json`
    );
    expect(resolveServerAnimationUri('https://assets.zapna.app/picks.lottie?rev=2')).toBe(
      'https://assets.zapna.app/picks.lottie?rev=2'
    );
    expect(resolveServerAnimationUri('/media/tiles/fresh-fruits.webp')).toBeNull();
    expect(resolveServerAnimationUri('http://assets.zapna.app/picks.json')).toBeNull();
    expect(resolveServerAnimationUri('data:application/json,{}')).toBeNull();
  });
});
