import { afterEach, describe, expect, test } from 'bun:test';
import { useSearchSurface } from '../searchSurface';

afterEach(() => {
  useSearchSurface.setState({ mode: 'idle', owners: [] });
});

describe('Search surface ownership', () => {
  test('popping a newer Search route restores the older mounted route mode', () => {
    const surface = useSearchSurface.getState();

    surface.mount('search-a', 'suggest');
    surface.mount('search-b', 'idle');
    expect(useSearchSurface.getState().mode).toBe('idle');

    useSearchSurface.getState().unmount('search-b');
    expect(useSearchSurface.getState().mode).toBe('suggest');
  });

  test('updating a background owner never steals presentation ownership', () => {
    const surface = useSearchSurface.getState();

    surface.mount('search-a', 'suggest');
    surface.mount('search-b', 'results');
    useSearchSurface.getState().update('search-a', 'idle');

    expect(useSearchSurface.getState().mode).toBe('results');
  });
});
