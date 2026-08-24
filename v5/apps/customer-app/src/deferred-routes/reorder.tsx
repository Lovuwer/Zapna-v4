// Preserved donor source. Reorder is deferred and this file is not an Expo route.
import { useCallback, useEffect, useRef, useState } from 'react';
import { View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { useRouter } from 'expo-router';
import { hasCard, isNoItemWidget, type HomeFeedEnvelope } from '../../src/api/envelope';
import { getFeedErrorMessage, getPage, isStaleFeed } from '../../src/api/landing';
import { FeedCard } from '../../src/components/feed/FeedCard';
import { FeedErrorState } from '../../src/components/feed/FeedErrorState';
import { StaleFeedNotice } from '../../src/components/feed/StaleFeedNotice';
import { extractPageChrome } from '../../src/components/feed/pageConfig';
import { resolveCtaDestination } from '../../src/lib/cta-navigation';

/**
 * Reorder — the captured empty surface (`reorder.md` §E.1).
 *
 * The captured response carries exactly one card, `swiggy.im.v1.NoItemWidget`, and that is the
 * complete occurrence list (`reorder.md:278-282`). Emptiness is therefore a card the server sends,
 * never `cards.length === 0` (`reorder.md:312-313`) — an empty array, a failure response and a
 * serviceability response stay three distinguishable control-plane states.
 *
 * Deliberately absent, each forbidden by `reorder.md:869-878`: a screen header the capture does not
 * show, a pull-to-refresh affordance, and any local fallback copy. Every string on screen is a
 * decoded server field.
 *
 * The free-delivery strip and the bottom tab bar are host chrome mounted once above every screen
 * (`CartPillHost`, `app/_layout.tsx`); this screen must not own or duplicate them
 * (`reorder.md:118`, `reorder.md:285`).
 */
export default function ReorderScreen() {
  const router = useRouter();
  const [feed, setFeed] = useState<HomeFeedEnvelope | null>(null);
  const [error, setError] = useState<unknown>(null);
  const seq = useRef(0);

  // One /page fetch, and only the newest request may land — the same discipline as Categories.
  const load = useCallback(() => {
    const current = ++seq.current;
    setError(null);
    void getPage('reorder')
      .then((nextFeed) => {
        if (current === seq.current) setFeed(nextFeed);
      })
      .catch((nextError) => {
        // F-071. This used to be a bare `console.warn` with no error branch to render, on the
        // grounds that `reorder.md:953-958` leaves the *server's* `FailureResponse`
        // presentation `[needs-state]`. But a client transport failure is not a server
        // response, and falling through left the server's empty card as the only thing on
        // screen — so a returning customer with a year of orders was told their history was
        // empty and invited to buy their "first item". That is not an unspecified state, it is
        // a wrong statement about the user's account. The shared `FeedErrorState` (Home,
        // Categories, Search) is what the other surfaces already show; nothing is invented
        // here beyond reusing it.
        if (current !== seq.current) return;
        console.warn('[reorder] page unavailable:', nextError);
        setError(nextError);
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

  const contentCards = feed ? extractPageChrome(feed.success).contentCards : [];

  return (
    <SafeAreaView className="flex-1 bg-surface" edges={['top']}>
      {/* Nothing renders while the page is in flight. The Reorder loading skeleton is
          `[needs-state]` (`reorder.md:880-885`): the motion trace proves a shimmer animator, but no
          loading screenshot or skeleton response was ever captured, so there is no geometry to
          render and none may be invented (`reorder.md` H.4.10). */}
      {/* A transport failure with no last-good page to fall back on. Same component the other
          surfaces use, so "the network is down" reads the same everywhere in the app. */}
      {error !== null && !feed && (
        <FeedErrorState message={getFeedErrorMessage(error)} onRetry={load} />
      )}

      {/* F-071's other half: with a cached page the fetch *succeeds*, so the error branch above
          never fires and the server's empty card is served silently — which is how a network
          failure came to be presented as a fact about the user's order history. */}
      {isStaleFeed(feed) && <StaleFeedNotice />}

      {feed && (
        // A plain View, not a list: the captured page is a single card. The populated Reorder
        // response is capture-gated and forbidden to build (`reorder.md:269-272`); when it is
        // captured, this becomes a virtualized list.
        //
        // F-050: `justify-center`. The state used to sit against the top with ~1,200 px of white
        // under it, which reads as "failed to load" on the one screen whose whole job is to say
        // "nothing here yet, and that's fine" — the search no-results state next door is centred
        // and reads as deliberate for exactly that reason. The capture's own `illustration top
        // 195.43 dp` (`reorder.md` §E.1) is not usable as a substitute: it is measured against the
        // vendor's 379.43 × 164.19 dp artwork, and the de-brand decision replaced that with an
        // original on the shared 4:3 illustration grid at a different size, so the captured offset
        // reproduces neither the captured composition nor a centred one.
        <View className="flex-1 justify-center">
          {contentCards.map((cardInfo, index) => {
            const destination =
              hasCard(cardInfo) && isNoItemWidget(cardInfo.card)
                ? resolveCtaDestination(cardInfo.card.value.cta)
                : null;

            return (
              <FeedCard
                key={hasCard(cardInfo) ? `${cardInfo.card.type_url}:${index}` : `card-info-oneof:${index}`}
                cardInfo={cardInfo}
                // An unresolvable action passes no handler, which is what disables the CTA in
                // `ServerCta`. Unknown actions are disabled with a development diagnostic, never
                // guessed (`reorder.md:337`).
                onStateCtaPress={destination ? () => router.push(destination) : undefined}
              />
            );
          })}
        </View>
      )}
    </SafeAreaView>
  );
}
