import { describe, expect, test } from 'bun:test';

import { TYPE_URLS, type CardInfo } from '../../../api/envelope';
import { resolveCategoriesBodyState } from '../presentation';

const search: CardInfo = {
  card: {
    type_url: TYPE_URLS.searchBar,
    value: { placeholder: 'Search' },
  },
};
const directory: CardInfo = {
  card: {
    type_url: TYPE_URLS.gridWidget,
    value: {
      layout: { rows: 1, columns: 4 },
      analytics: {
        screen_name: 'categories',
        context: 'categories',
        object_value: 'directory',
        impression_object_name: 'directory',
        click_object_name: 'directory',
        attribution_context: 'categories',
        position: 0,
        extra_fields: {},
      },
      grid_elements: {
        info_with_style: {
          type_url: TYPE_URLS.imageInfoLayoutCard,
          value: {
            header: { title: 'Server section' },
            image_cards: [],
          },
        },
      },
    },
  },
};
const serverState: CardInfo = {
  card: {
    type_url: TYPE_URLS.noItemWidget,
    value: { title: 'Server-authored state' },
  },
};

describe('Categories atomic page-body state', () => {
  test('applies loading and error precedence before decoded content', () => {
    expect(
      resolveCategoriesBodyState({
        isPending: true,
        isError: true,
        cards: [directory],
      }),
    ).toBe('loading');
    expect(
      resolveCategoriesBodyState({
        isPending: false,
        isError: true,
        cards: [directory],
      }),
    ).toBe('error');
  });

  test('distinguishes populated, server-owned, and genuinely empty responses', () => {
    expect(
      resolveCategoriesBodyState({
        isPending: false,
        isError: false,
        cards: [search, directory],
      }),
    ).toBe('populated');
    expect(
      resolveCategoriesBodyState({
        isPending: false,
        isError: false,
        cards: [search, serverState],
      }),
    ).toBe('server-state');
    expect(
      resolveCategoriesBodyState({
        isPending: false,
        isError: false,
        cards: [search],
      }),
    ).toBe('empty');
  });
});
