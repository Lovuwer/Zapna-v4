// Preserved donor source. Wishlist is deferred and this file is not an Expo route.
import { useCallback, useEffect, useRef, useState } from 'react';
import { View } from 'react-native';
import { FlashList } from '@shopify/flash-list';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { hasCard, type CardInfo, type HomeFeedEnvelope } from '../src/api/envelope';
import { getPage } from '../src/api/landing';
import { FeedCard } from '../src/components/feed/FeedCard';
import { ServerHeader } from '../src/components/feed/ServerHeader';
import { extractPageChrome } from '../src/components/feed/pageConfig';
import { resolveCtaDestination } from '../src/lib/cta-navigation';
import { tokens } from '../src/theme/tokens';

/**
 * Wishlist — the captured empty surface (`wishlist.md` §E.1). The captured default and the captured
 * empty state are the same state, so this route builds one state, not two.
 *
 * The response carries two `GridWidget → ImageInfoLayoutCard` body cards plus a `Header` in
 * `configs["HEADER"]` (`wishlist.md:696-711`). The Header is page chrome and arrives outside the
 * card list, so it is read through `extractPageChrome` and never dispatched as a top-level card —
 * that inversion is one of the two fatal mistakes `renderers/header.md` §I warns about.
 *
 * This is the first screen to mount `ServerHeader`, which is what makes the #56 hybrid concrete:
 * expo-router owns the shell so the route exists before the feed resolves, and the server owns the
 * title and the back affordance inside it.
 *
 * Safe area per `wishlist.md:153-164`: the header owns the top inset (it applies its own), the list
 * owns the body viewport, and the bottom inset is list padding. Deliberately no `SafeAreaView`
 * around the list and no `ScrollView` anywhere — both are named prohibitions (`wishlist.md:162`,
 * `wishlist.md:693-694`).
 */

/** Cards carry no server id, so type_url + wire position is the most stable key available. */
function cardKey(cardInfo: CardInfo, index: number): string {
  return hasCard(cardInfo) ? `${cardInfo.card.type_url}:${index}` : `card-info-oneof:${index}`;
}

/** Separates recycling pools by widget kind, as §D.4 requires of the future product grid. */
function cardType(cardInfo: CardInfo): string {
  return hasCard(cardInfo) ? cardInfo.card.type_url : 'card-info-oneof';
}

export default function WishlistScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const [feed, setFeed] = useState<HomeFeedEnvelope | null>(null);
  const seq = useRef(0);

  // One /page fetch, newest-request-wins — the same discipline as Reorder and Categories.
  const load = useCallback(() => {
    const current = ++seq.current;
    void getPage('wishlist')
      .then((nextFeed) => {
        if (current === seq.current) setFeed(nextFeed);
      })
      .catch((error) => {
        // No retry CTA and no error surface: the Wishlist error state is `[needs-state]`
        // (`wishlist.md:969-987`). Inventing one would fabricate a state the capture never showed.
        if (current === seq.current) console.warn('[wishlist] page unavailable:', error);
      });
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(
    () => () => {
      seq.current += 1;
    },
    []
  );

  const pageChrome = feed ? extractPageChrome(feed.success) : undefined;
  const header = pageChrome?.headers[0];
  const contentCards = pageChrome?.contentCards ?? [];

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.surface }}>
      {header ? <ServerHeader value={header.value} placement="page" /> : null}
      {/* Nothing renders while the page is in flight. The Wishlist loading skeleton is
          `[needs-state]` (`wishlist.md:910-935`) — no skeleton response or loading screenshot was
          captured, so there is no geometry to render and none may be invented. */}
      {feed ? (
        <FlashList
          data={contentCards}
          keyExtractor={cardKey}
          getItemType={cardType}
          renderItem={({ item }) => (
            <FeedCard
              cardInfo={item}
              // §E.1 step 7: validate the server action, then navigate to a typed Zapna route.
              // Resolution happens here rather than in the screen body because the action sits
              // three levels down (GridWidget → ImageInfoLayoutCard → ImageCardInfo.action). An
              // action outside the allow-list warns in development and goes nowhere.
              onStateCtaPress={(cta) => {
                const destination = resolveCtaDestination(cta);
                if (destination) router.push(destination);
              }}
            />
          )}
          contentContainerStyle={{ paddingBottom: insets.bottom }}
        />
      ) : null}
    </View>
  );
}
