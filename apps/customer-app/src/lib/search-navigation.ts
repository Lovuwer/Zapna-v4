export interface SearchNavigator {
  push(href: '/search'): void;
}

/** Single navigation contract used by every product-search entry point. */
export function openProductSearch(router: SearchNavigator): void {
  router.push('/search');
}
