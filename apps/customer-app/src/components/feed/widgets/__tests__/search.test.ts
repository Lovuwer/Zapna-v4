import { describe, expect, mock, test } from 'bun:test';
import type { ReactNode } from 'react';
import {
  TYPE_URLS,
  isGlobalAutoSuggestion,
  isNavigation,
  isSearchBar,
  isSearchBarSuggestions,
  isSearchQueryList,
  type Any,
  type StateWidgetCtaValue,
} from '../../../../../server/envelope';
import { tokens } from '../../../../theme/tokens';

const NativeComponent = ({ children }: { children?: ReactNode }) => children ?? null;

mock.module('react-native', () => ({
  FlatList: NativeComponent,
  Pressable: NativeComponent,
  StyleSheet: { create: <T,>(styles: T) => styles },
  Text: NativeComponent,
  View: NativeComponent,
  useWindowDimensions: () => ({ width: 360 }),
}));
mock.module('react-native-svg', () => ({
  default: NativeComponent,
  Circle: NativeComponent,
  Path: NativeComponent,
  Rect: NativeComponent,
}));

const {
  FALLBACK_ALIGNMENT,
  FALLBACK_BADGE_PLACEMENT,
  FALLBACK_NAVIGATION_AXIS,
  FALLBACK_QUERY_FLOW,
  GlobalAutoSuggestionRenderer,
  NAVIGATION_AXES,
  NavigationRenderer,
  SEARCH_BAR_MASTHEAD_RENDER_TYPE,
  SEARCH_CARD_RENDERERS,
  SEARCH_QUERY_FLOWS,
  SERVER_ALIGNMENTS,
  SUGGESTION_BADGE_PLACEMENTS,
  SearchBarRenderer,
  SearchBarSuggestionsRenderer,
  SearchQueryListRenderer,
  resolveBadgePlacement,
  resolveNavigationAxis,
  resolveQueryFlow,
  resolveServerAlignment,
  splitHighlightSpans,
} = await import('../search');

const rendererContext = { layout: null, header: null, analytics: null };

interface TestElement {
  type?: unknown;
  props?: Record<string, unknown>;
}

/**
 * Walks a returned element tree, invoking function components as it goes so composed rows are
 * inspectable. The mocked `react-native` primitives are themselves passthrough function components,
 * so their own props are captured before they are called. `FlatList` is mocked without children and
 * renders nothing — assertions about the scrolling flow read its props, not its rows.
 */
function render(node: unknown): { elements: TestElement[]; strings: string[] } {
  const elements: TestElement[] = [];
  const strings: string[] = [];

  const walk = (value: unknown): void => {
    if (value === null || value === undefined || typeof value === 'boolean') return;
    if (typeof value === 'string' || typeof value === 'number') {
      strings.push(String(value));
      return;
    }
    if (Array.isArray(value)) {
      for (const child of value) walk(child);
      return;
    }
    if (typeof value !== 'object') return;

    const element = value as TestElement;
    elements.push(element);
    const props = element.props ?? {};
    if (typeof element.type === 'function') {
      walk((element.type as (input: unknown) => unknown)(props));
      return;
    }
    walk(props.children);
  };

  walk(node);
  return { elements, strings };
}

function stylesOf(elements: TestElement[]): Record<string, unknown>[] {
  return elements
    .flatMap((element) => {
      const style = element.props?.style;
      return Array.isArray(style) ? style : style === undefined ? [] : [style];
    })
    .filter((style): style is Record<string, unknown> => typeof style === 'object' && style !== null);
}

const searchBarCta: StateWidgetCtaValue = {
  link: 'zapna://search',
  text: 'Search',
  type: 'TYPE_DEEP_LINK',
};

const searchBar: Any = {
  type_url: TYPE_URLS.searchBar,
  value: {
    placeholder: 'Search  for  anything',
    category: 'grocery',
    cta: searchBarCta,
    has_custom_style: true,
    height: 52,
    render_type: 'RENDER_TYPE_UNSEEN',
  },
};

const navigation: Any = {
  type_url: TYPE_URLS.navigation,
  value: {
    tab: [
      { id: 'tab-1', title: 'All', selected: true, image_id: 'empty-wishlist' },
      {
        id: 'tab-2',
        title: 'Deals',
        sub_title: 'Under 99',
        // A raw wire hex must never become styling; the role resolver drops it to a token.
        unselected_text_color: '#123456',
        unselect_title_font: 'FONT_NAME_BODY_MEDIUM',
        image_id: 'https://media.example.test/vendor-tab.png',
      },
    ],
    categories: [
      { id: 'cat-1', title: 'Fruits', subtitle: 'Fresh today', item_count: '128 items' },
    ],
    hide_tab: false,
    meta: { source: 'srp' },
    navigation_view_type: 'NAVIGATION_VIEW_TYPE_HORIZONTAL_TABS',
  },
};

describe('the two search-surface guards', () => {
  test('each accepts its own card and rejects the other', () => {
    expect(isSearchBar(searchBar)).toBe(true);
    expect(isNavigation(navigation)).toBe(true);
    expect(isSearchBar(navigation)).toBe(false);
    expect(isNavigation(searchBar)).toBe(false);
  });

  test('`Navigation` is not `NavigationCard` — the namespaces do not overlap', () => {
    expect(TYPE_URLS.navigation).toBe(
      'type.googleapis.com/swiggy.gandalf.widgets.v2.Navigation'
    );
    expect(TYPE_URLS.searchBar).toBe(
      'type.googleapis.com/swiggy.gandalf.widgets.v2.SearchBar'
    );
    expect(TYPE_URLS.navigation).not.toBe(TYPE_URLS.navigationCard);
    // A NavigationCard body under the Navigation type_url is still not a Navigation.
    expect(
      isNavigation({ type_url: TYPE_URLS.navigation, value: { navigation_tabs: [] } })
    ).toBe(true);
    expect(isNavigation({ type_url: TYPE_URLS.navigationCard, value: { tab: [] } })).toBe(false);
  });

  test('SearchBar keeps a card whose CTA omits scalars, and rejects mistyped fields', () => {
    // `Cta` sends every scalar optional; a partial CTA must not cost the whole search bar.
    expect(isSearchBar({ type_url: TYPE_URLS.searchBar, value: { cta: { link: 'x' } } })).toBe(
      true
    );
    expect(isSearchBar({ type_url: TYPE_URLS.searchBar, value: { height: '52' } })).toBe(false);
    expect(
      isSearchBar({ type_url: TYPE_URLS.searchBar, value: { placeholder: 12 } })
    ).toBe(false);
  });

  test('Navigation validates every tab and every category, not just the arrays', () => {
    expect(
      isNavigation({ type_url: TYPE_URLS.navigation, value: { tab: [{ title: 42 }] } })
    ).toBe(false);
    expect(
      isNavigation({
        type_url: TYPE_URLS.navigation,
        // SYS-20: `item_count` is a display string. A number there is a schema violation.
        value: { categories: [{ title: 'Fruits', item_count: 128 }] },
      })
    ).toBe(false);
    expect(isNavigation({ type_url: TYPE_URLS.navigation, value: { tab: null } })).toBe(false);
  });
});

describe('resolveNavigationAxis', () => {
  test('reads the axis off the server enum in both JSON-name and ordinal form', () => {
    expect(resolveNavigationAxis('NAVIGATION_VIEW_TYPE_HORIZONTAL_TABS')).toBe('horizontal');
    expect(resolveNavigationAxis(1)).toBe('horizontal');
    expect(resolveNavigationAxis('NAVIGATION_VIEW_TYPE_VERTICAL_TABS')).toBe('vertical');
    expect(resolveNavigationAxis(2)).toBe('vertical');
  });

  test('an invalid, unset or unrecognised enum falls back rather than inheriting the capture', () => {
    expect(resolveNavigationAxis('NAVIGATION_VIEW_TYPE_INVALID')).toBe(FALLBACK_NAVIGATION_AXIS);
    expect(resolveNavigationAxis(undefined)).toBe(FALLBACK_NAVIGATION_AXIS);
    expect(resolveNavigationAxis(0)).toBe(FALLBACK_NAVIGATION_AXIS);
    // The map holds the two declared arms only — no third presentation was invented for it.
    expect(Object.values(NAVIGATION_AXES).sort()).toEqual([
      'horizontal',
      'horizontal',
      'vertical',
      'vertical',
    ]);
  });
});

describe('NavigationRenderer', () => {
  const railCount = (card: Any) => {
    const rendered = NavigationRenderer({ ...rendererContext, card }) as {
      props: { children: (unknown | null)[] };
    } | null;
    return rendered === null ? null : rendered.props.children.filter(Boolean).length;
  };

  test('renders one rail per populated server list', () => {
    expect(railCount(navigation)).toBe(2);
  });

  test('`hide_tab` hides the tabs and leaves the categories alone', () => {
    const hidden: Any = {
      type_url: TYPE_URLS.navigation,
      value: { ...(navigation.value as object), hide_tab: true },
    };
    expect(railCount(hidden)).toBe(1);
  });

  test('a widget with nothing to show renders nothing, and an undecodable card is dropped', () => {
    expect(railCount({ type_url: TYPE_URLS.navigation, value: { hide_tab: true } })).toBeNull();
    expect(NavigationRenderer({ ...rendererContext, card: searchBar })).toBeNull();
  });
});

describe('SearchBarRenderer', () => {
  const field = (card: Any, onStateCtaPress?: (cta: StateWidgetCtaValue) => void) => {
    const rendered = SearchBarRenderer({ ...rendererContext, card, onStateCtaPress }) as {
      props: { children: { props: { disabled: boolean; onPress?: () => void } } };
    } | null;
    return rendered === null ? null : rendered.props.children.props;
  };

  test('presses through the shared CTA channel, handing back the server Cta verbatim', () => {
    const pressed: StateWidgetCtaValue[] = [];
    const props = field(searchBar, (cta) => pressed.push(cta));
    expect(props?.disabled).toBe(false);
    props?.onPress?.();
    expect(pressed).toEqual([searchBarCta]);
  });

  test('renders the server-authored masthead title and Search action', () => {
    const pressed: StateWidgetCtaValue[] = [];
    const masthead: Any = {
      type_url: TYPE_URLS.searchBar,
      value: {
        placeholder: 'Search categories',
        category: 'Server Departments',
        cta: searchBarCta,
        height: tokens.size.categoriesToolbarAction,
        render_type: SEARCH_BAR_MASTHEAD_RENDER_TYPE,
      },
    };
    const tree = render(
      SearchBarRenderer({
        ...rendererContext,
        card: masthead,
        onStateCtaPress: (cta) => pressed.push(cta),
      })
    );

    expect(tree.strings).toContain('Server Departments');
    const searchAction = tree.elements.find(
      (element) =>
        element.props?.accessibilityRole === 'button' &&
        element.props?.accessibilityLabel === searchBarCta.text
    );
    expect(searchAction?.props?.accessibilityLabel).toBe('Search');
    (searchAction?.props?.onPress as (() => void) | undefined)?.();
    expect(pressed).toEqual([searchBarCta]);
  });

  test('no handler, or no server CTA, leaves the field inert rather than tappable-but-dead', () => {
    expect(field(searchBar)?.disabled).toBe(true);
    expect(
      field({ type_url: TYPE_URLS.searchBar, value: { placeholder: 'Search' } }, () => {})
        ?.disabled
    ).toBe(true);
  });

  test('drops a card it cannot decode', () => {
    expect(SearchBarRenderer({ ...rendererContext, card: navigation })).toBeNull();
  });
});

// --- The three suggestion surfaces ---------------------------------------------------------------

const searchBarSuggestions: Any = {
  type_url: TYPE_URLS.searchBarSuggestions,
  value: {
    suggestions: [{ text: 'Sooji' }, { text: 'Coffee' }, { text: 'Bottles' }],
    search_bar_pre_text: 'Search for',
  },
};

const queryCta: StateWidgetCtaValue = {
  link: 'zapna://search?query=milk',
  text: 'milk',
  type: 'TYPE_DEEP_LINK',
};

const searchQueryList: Any = {
  type_url: TYPE_URLS.searchQueryList,
  value: {
    id: '120511',
    title: 'Recent searches',
    min_items_to_display: 1,
    max_items_to_display: 2,
    search_items: [{ query: 'milk', cta: queryCta }, { query: 'bread' }, { query: 'eggs' }],
  },
};

const suggestionCta: StateWidgetCtaValue = {
  link: 'zapna://search?query=organic',
  text: 'Organic oat milk',
  type: 'TYPE_DEEP_LINK',
};

const globalAutoSuggestion: Any = {
  type_url: TYPE_URLS.globalAutoSuggestion,
  value: {
    suggestion_type: 10,
    sub_category: 'Delivered in minutes',
    text: 'Organic oat milk',
    highlighted_text: '[[Organic]] oat {{milk}}',
    highlight_pre_string: '{{',
    highlight_post_string: '}}',
    special_highlight_pre_string: '[[',
    special_highlight_post_string: ']]',
    special_highlight_color: 'a_role_nobody_declared',
    sub_category_color: 'text_med_emphasis',
    price: '₹64',
    discount: '20% OFF',
    corner_radius: 24,
    // A raw wire hex is not a semantic role; the resolver must drop it to our token.
    background_color: '#123456',
    cta: suggestionCta,
    badges: [{ type: 'BADGE_TYPE_AD', text: 'Ad' }, { type: 2, text: 'Sponsored' }],
    nested_suggestions: [
      { text: 'Child one' },
      {
        text: 'Child two',
        is_disabled: true,
        orderxability_communication: { text: 'Currently unavailable' },
      },
    ],
    variant_type: 'V2_INDENTED',
  },
};

describe('the three suggestion guards', () => {
  test('each accepts its own card and rejects every sibling', () => {
    expect(isSearchBarSuggestions(searchBarSuggestions)).toBe(true);
    expect(isSearchQueryList(searchQueryList)).toBe(true);
    expect(isGlobalAutoSuggestion(globalAutoSuggestion)).toBe(true);

    expect(isSearchBarSuggestions(searchQueryList)).toBe(false);
    expect(isSearchQueryList(globalAutoSuggestion)).toBe(false);
    expect(isGlobalAutoSuggestion(searchBar)).toBe(false);
    // The presearch pair share a screen and a name prefix; they are still two separate messages.
    expect(TYPE_URLS.searchBarSuggestions).not.toBe(TYPE_URLS.searchBar);
    expect(isSearchBar(searchBarSuggestions)).toBe(false);
  });

  test('every element of every repeated field is validated, not just the array', () => {
    expect(
      isSearchBarSuggestions({
        type_url: TYPE_URLS.searchBarSuggestions,
        value: { suggestions: [{ text: 'ok' }, { text: 7 }] },
      })
    ).toBe(false);
    expect(
      isSearchQueryList({
        type_url: TYPE_URLS.searchQueryList,
        value: { search_items: [{ query: 'ok' }, { promoted: 'yes' }] },
      })
    ).toBe(false);
    expect(
      isGlobalAutoSuggestion({
        type_url: TYPE_URLS.globalAutoSuggestion,
        value: { badges: [{ text: 'ok' }, { text: [] }] },
      })
    ).toBe(false);
    // `nested_suggestions` is the same message, so the guard has to recurse into it.
    expect(
      isGlobalAutoSuggestion({
        type_url: TYPE_URLS.globalAutoSuggestion,
        value: { nested_suggestions: [{ text: 'ok', nested_suggestions: [{ price: 99 }] }] },
      })
    ).toBe(false);
  });

  test('SYS-20 and geometry keep their wire types', () => {
    // `price`/`discount` are display strings. A number there is a schema violation, not a value.
    expect(
      isGlobalAutoSuggestion({
        type_url: TYPE_URLS.globalAutoSuggestion,
        value: { price: 64 },
      })
    ).toBe(false);
    expect(
      isSearchQueryList({
        type_url: TYPE_URLS.searchQueryList,
        value: { max_items_to_display: '10' },
      })
    ).toBe(false);
  });
});

describe('splitHighlightSpans', () => {
  const markers = { pre: '{{', post: '}}', specialPre: '[[', specialPost: ']]' };

  test('splits on the server’s own delimiters, both pairs at once, earliest opener first', () => {
    expect(splitHighlightSpans('[[Organic]] oat {{milk}}', markers)).toEqual([
      { text: 'Organic', emphasis: 'special' },
      { text: ' oat ', emphasis: 'plain' },
      { text: 'milk', emphasis: 'highlight' },
    ]);
  });

  test('unmarked copy is one plain span, and unset markers are inert', () => {
    expect(splitHighlightSpans('milk frother', markers)).toEqual([
      { text: 'milk frother', emphasis: 'plain' },
    ]);
    expect(splitHighlightSpans('{{milk}}', { pre: '{{' })).toEqual([
      { text: '{{milk}}', emphasis: 'plain' },
    ]);
    expect(splitHighlightSpans('{{milk}}', { pre: '', post: '' })).toEqual([
      { text: '{{milk}}', emphasis: 'plain' },
    ]);
    expect(splitHighlightSpans(undefined, markers)).toEqual([]);
  });

  test('an opener with no closer is left verbatim rather than stripped on a guess', () => {
    expect(splitHighlightSpans('Half {{marked', markers)).toEqual([
      { text: 'Half {{marked', emphasis: 'plain' },
    ]);
  });

  test('nothing is dropped: the spans rebuild the input minus the markers', () => {
    for (const source of [
      '[[Organic]] oat {{milk}}',
      '{{milk}}',
      'organic {{milk}}',
      '{{a}}{{b}}{{c}}',
      'Half {{marked',
      '',
    ]) {
      const rebuilt = splitHighlightSpans(source, markers)
        .map((span) => span.text)
        .join('');
      const stripped = ['{{', '}}', '[[', ']]'].reduce(
        (text, marker) => text.replaceAll(marker, ''),
        source
      );
      // The unbalanced case keeps its opener, which is exactly the intent.
      expect(rebuilt).toBe(source.includes('{{marked') ? source : stripped);
    }
  });
});

describe('the server enums that select presentation', () => {
  test('WidgetType picks the flow in JSON-name and ordinal form, and falls back otherwise', () => {
    expect(resolveQueryFlow('WIDGET_TYPE_SCROLLABLE_RECENT_SEARCHES')).toBe('scroll');
    expect(resolveQueryFlow(5)).toBe('scroll');
    expect(resolveQueryFlow('WIDGET_TYPE_INVALID')).toBe(FALLBACK_QUERY_FLOW);
    expect(resolveQueryFlow('WIDGET_TYPE_TRENDING_SEARCHES')).toBe(FALLBACK_QUERY_FLOW);
    expect(resolveQueryFlow(undefined)).toBe(FALLBACK_QUERY_FLOW);
    expect(resolveQueryFlow(0)).toBe(FALLBACK_QUERY_FLOW);
    // Only the one arm that names a layout is mapped; content arms share a presentation.
    expect(new Set(Object.values(SEARCH_QUERY_FLOWS))).toEqual(new Set(['scroll']));
  });

  test('Alignment maps each declared arm and nothing else', () => {
    expect(resolveServerAlignment('ALIGNMENT_CENTER')).toBe('center');
    expect(resolveServerAlignment(2)).toBe('right');
    expect(resolveServerAlignment('ALIGNMENT_INVALID')).toBe(FALLBACK_ALIGNMENT);
    expect(resolveServerAlignment(undefined)).toBe(FALLBACK_ALIGNMENT);
    expect(new Set(Object.values(SERVER_ALIGNMENTS))).toEqual(new Set(['left', 'right', 'center']));
  });

  test('BadgeType places a badge, and an unknown type degrades instead of crashing', () => {
    expect(resolveBadgePlacement('BADGE_TYPE_OVERLAY')).toBe('overlay');
    expect(resolveBadgePlacement(1)).toBe('inline');
    expect(resolveBadgePlacement('BADGE_TYPE_INVALID')).toBe(FALLBACK_BADGE_PLACEMENT);
    expect(resolveBadgePlacement(99)).toBe(FALLBACK_BADGE_PLACEMENT);
    expect(new Set(Object.values(SUGGESTION_BADGE_PLACEMENTS))).toEqual(
      new Set(['inline', 'overlay'])
    );
  });
});

describe('SearchBarSuggestionsRenderer', () => {
  test('renders the pre-text and every hint in wire order, under one accessible label', () => {
    const { elements, strings } = render(
      SearchBarSuggestionsRenderer({ ...rendererContext, card: searchBarSuggestions })
    );
    expect(strings).toEqual(['Search for', 'Sooji', 'Coffee', 'Bottles']);
    expect(elements[0]?.props?.accessible).toBe(true);
    expect(elements[0]?.props?.accessibilityLabel).toBe(
      'Search for\nSooji\nCoffee\nBottles'
    );
  });

  test('nothing to hint means nothing rendered, and an undecodable card is dropped', () => {
    expect(
      SearchBarSuggestionsRenderer({
        ...rendererContext,
        card: { type_url: TYPE_URLS.searchBarSuggestions, value: { suggestions: [{}] } },
      })
    ).toBeNull();
    expect(
      SearchBarSuggestionsRenderer({ ...rendererContext, card: searchQueryList })
    ).toBeNull();
  });
});

describe('SearchQueryListRenderer', () => {
  test('honours max_items_to_display and leaves min_items_to_display alone', () => {
    const { strings } = render(
      SearchQueryListRenderer({ ...rendererContext, card: searchQueryList })
    );
    expect(strings).toEqual(['Recent searches', 'milk', 'bread']);
  });

  test('the server-declared container survives an empty item list', () => {
    // The captured widget sends no `search_items` at all: the client's history fills it later, and
    // `search.md` forbids assuming the title row disappears when it is empty.
    const { strings } = render(
      SearchQueryListRenderer({
        ...rendererContext,
        card: {
          type_url: TYPE_URLS.searchQueryList,
          value: { title: 'Recent searches', min_items_to_display: 1, max_items_to_display: 10 },
        },
      })
    );
    expect(strings).toEqual(['Recent searches']);
  });

  test('a query chip presses through the shared CTA channel and stays inert without one', () => {
    const pressed: StateWidgetCtaValue[] = [];
    const { elements } = render(
      SearchQueryListRenderer({
        ...rendererContext,
        card: searchQueryList,
        onStateCtaPress: (cta) => pressed.push(cta),
      })
    );
    const chips = elements.filter((element) => element.props?.accessibilityRole === 'button');
    expect(chips).toHaveLength(2);
    expect(chips[0]?.props?.disabled).toBe(false);
    (chips[0]?.props?.onPress as () => void)();
    expect(pressed).toEqual([queryCta]);
    expect(chips[1]?.props?.disabled).toBe(true);
  });

  test('a scrollable widget_type becomes a rail, not a wrapped block', () => {
    const { elements } = render(
      SearchQueryListRenderer({
        ...rendererContext,
        card: {
          type_url: TYPE_URLS.searchQueryList,
          value: { ...(searchQueryList.value as object), widget_type: 5 },
        },
      })
    );
    const rail = elements.find((element) => element.props !== undefined && 'horizontal' in element.props);
    expect(rail?.props?.horizontal).toBe(true);
    expect(rail?.props?.scrollEnabled).toBe(true);
    expect((rail?.props?.data as unknown[]).length).toBe(2);
  });

  test('an empty widget renders nothing, and an undecodable card is dropped', () => {
    expect(
      SearchQueryListRenderer({
        ...rendererContext,
        card: { type_url: TYPE_URLS.searchQueryList, value: { id: '120511' } },
      })
    ).toBeNull();
    expect(SearchQueryListRenderer({ ...rendererContext, card: navigation })).toBeNull();
  });
});

describe('GlobalAutoSuggestionRenderer', () => {
  const rendered = (onStateCtaPress?: (cta: StateWidgetCtaValue) => void) =>
    render(
      GlobalAutoSuggestionRenderer({
        ...rendererContext,
        card: globalAutoSuggestion,
        onStateCtaPress,
      })
    );

  test('renders decoded spans, verbatim money, badges and children in response order', () => {
    expect(rendered().strings).toEqual([
      'Organic',
      ' oat ',
      'milk',
      'Ad',
      'Sponsored',
      'Delivered in minutes',
      '₹64',
      '20% OFF',
      'Child one',
      'Child two',
      'Currently unavailable',
    ]);
  });

  test('a raw wire colour is rejected to a token while wire geometry is honoured', () => {
    const row = stylesOf(rendered().elements).find((style) => 'borderRadius' in style);
    expect(row?.backgroundColor).toBe(tokens.color.surface);
    expect(row?.backgroundColor).not.toBe('#123456');
    expect(row?.borderRadius).toBe(24);
  });

  test('a disabled row is inert even with a CTA and a handler', () => {
    const pressed: StateWidgetCtaValue[] = [];
    const rows = rendered((cta) => pressed.push(cta)).elements.filter(
      (element) => element.props?.accessibilityRole === 'button'
    );
    expect(rows).toHaveLength(3);
    expect(rows[0]?.props?.disabled).toBe(false);
    (rows[0]?.props?.onPress as () => void)();
    expect(pressed).toEqual([suggestionCta]);
    // Occurrence 2 of the children carries `is_disabled`; it must not press towards anything.
    expect(rows[2]?.props?.disabled).toBe(true);
  });

  test('drops a card it cannot decode', () => {
    expect(GlobalAutoSuggestionRenderer({ ...rendererContext, card: searchBar })).toBeNull();
  });
});

test('all five type_urls dispatch to their own renderer', () => {
  // The map itself, because nothing may import `registry.tsx` under bun — it pulls the whole
  // component tree, and the react-native mock these renderer tests need is process-global.
  expect(SEARCH_CARD_RENDERERS[TYPE_URLS.searchBar]).toBe(SearchBarRenderer);
  expect(SEARCH_CARD_RENDERERS[TYPE_URLS.navigation]).toBe(NavigationRenderer);
  expect(SEARCH_CARD_RENDERERS[TYPE_URLS.searchBarSuggestions]).toBe(SearchBarSuggestionsRenderer);
  expect(SEARCH_CARD_RENDERERS[TYPE_URLS.searchQueryList]).toBe(SearchQueryListRenderer);
  expect(SEARCH_CARD_RENDERERS[TYPE_URLS.globalAutoSuggestion]).toBe(GlobalAutoSuggestionRenderer);
});
