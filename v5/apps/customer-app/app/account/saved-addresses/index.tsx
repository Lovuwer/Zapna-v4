import { useCallback, useMemo, useState } from 'react';
import { Text, View } from 'react-native';
import { FlashList } from '@shopify/flash-list';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import type { AddressRecord } from '../../../src/api/address-contract';
import { AccountHeader } from '../../../src/components/account/account-header';
import {
  AddressBookLoading,
  AddressNotice,
} from '../../../src/components/address/AddressBookStates';
import { AddressSearchField } from '../../../src/components/address/AddressSearchField';
import { SavedAddressRow } from '../../../src/components/address/SavedAddressRow';
import { DEMO_ADDRESS_SCOPE } from '../../../src/features/address/scope';
import { useAddressList } from '../../../src/features/address/useAddressList';
import { filterSavedAddresses } from '../../../src/lib/savedAddressBook';
import { tokens } from '../../../src/theme/tokens';

/**
 * Saved addresses — `docs/live-blueprint/saved-address.md`, the captured populated default (§E.1).
 *
 * This screen is explicitly **not a feed**. §H.7 records "exact feed occurrence list: not
 * applicable, correctly *no feed — Compose*", and §B.5 goes further: adding an `AddressCard`
 * `type_url`, a fake feed response or a registry renderer here "would violate the live transport".
 * So there is no `getPage`, no `extractPageChrome` and no `FeedCard` anywhere below — the data
 * comes from a REST domain adapter (`server/address.ts` → `src/api/address.ts` → `useAddressList`).
 *
 * Chrome: `AccountHeader`, not the Expo Router native stack header §D.1 nominates. The spec's stated
 * reason for the native header is title/back/safe-area ownership, which `AccountHeader` already
 * does — and every route in this app runs `headerShown: false`, so a native header here would be
 * the only screen in the Account section with different chrome.
 *
 * The addresses are remote, not local. §H.3 rules the seed addresses out of this screen and
 * `server/address-demo.ts` holds the book instead, which is what makes the loading and error states
 * reachable at all. `src/store/addresses.ts` keeps only its narrow selection state (§H.5.8) and is
 * deliberately not read here.
 *
 * Safe area: the header owns the top inset and the list owns the rest, padding by the runtime bottom
 * inset — never a hard-coded viewport value (§A.5).
 *
 * **Read-only until F-091 is settled.** The Add CTA and the per-row Edit link both routed to a
 * placeholder page that said the form was not built; four affordances, one dead end (F-092). The
 * app's one complete address form (`AddressDetailsScreen`) writes the *local* book, not this remote
 * one, so pointing them at it would file the new address somewhere this screen cannot read. Both
 * affordances and both placeholder routes are deleted rather than greyed out, and come back with
 * whichever book wins.
 */

/** Trusted UI copy, never a record (§A.6). */
const SECTION_LABEL = 'SAVED ADDRESSES';

export default function SavedAddressesScreen() {
  const insets = useSafeAreaInsets();
  const [query, setQuery] = useState('');
  const { status, data, error, retry } = useAddressList(DEMO_ADDRESS_SCOPE);

  const records = data?.records;
  const filtered = useMemo(() => filterSavedAddresses(records ?? [], query), [records, query]);

  const renderItem = useCallback(
    ({ item }: { item: AddressRecord }) => <SavedAddressRow record={item} />,
    []
  );

  // §E.0 state precedence, top to bottom. Delete confirmation and the blocking mutation overlay sit
  // above these in the spec's order and are BLOCKED / `[needs-state]`, so they have no arm here.
  const body = () => {
    if (status === 'idle' || status === 'loading') return <AddressBookLoading />;

    if (status === 'error') {
      return (
        <AddressNotice
          testID="address_book_error"
          // The failure code never carries upstream detail (§E.5), so neither does this copy.
          message={
            error === 'timeout'
              ? 'Your saved addresses took too long to load.'
              : 'Your saved addresses could not be loaded.'
          }
          actionLabel="Retry"
          onAction={retry}
        />
      );
    }

    // A successful list with zero records — never a network error, never a filtered no-match, and
    // never a fixture standing in for an empty book (§E.3).
    if (data?.isEmpty) {
      return (
        <AddressNotice testID="address_book_empty" message="You have no saved addresses yet." />
      );
    }

    if (filtered.length === 0) {
      return (
        <AddressNotice
          testID="address_book_no_matches"
          message="No saved address matches your search."
        />
      );
    }

    return (
      <FlashList
        data={filtered}
        // The opaque server id (§D.3). Never a positional key — row identity is what recycling and
        // any future delete-by-id both depend on not being.
        keyExtractor={(record) => record.id}
        renderItem={renderItem}
        contentInsetAdjustmentBehavior="automatic"
        ListHeaderComponent={
          <Text
            accessibilityRole="header"
            className="font-figBold"
            style={{
              paddingHorizontal: tokens.space.addressSectionInset,
              fontSize: tokens.type.addressSection.size,
              lineHeight: tokens.type.addressSection.lh,
              letterSpacing: tokens.type.addressSection.ls,
              color: tokens.color.sectionLbl,
              includeFontPadding: false,
            }}
          >
            {SECTION_LABEL}
          </Text>
        }
        contentContainerStyle={{
          // Nothing overlays the bottom now that the Add CTA is gone (F-092), so the list pads by
          // one screen inset plus the runtime safe area (§A.5).
          paddingBottom: tokens.space.addressScreenInset + insets.bottom,
        }}
      />
    );
  };

  // Search is mounted only over a populated book. §E.3 lists "whether search remains" as blocked
  // pending capture, so the empty state does not answer that question either way.
  const showSearch = status === 'ready' && !data?.isEmpty;

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.surface }}>
      {/* Named exactly as the account row that opens it (F-088) — it was `Saved Address` there and
          `Addresses` here, with `SAVED ADDRESSES` inside. */}
      <AccountHeader title="Saved Addresses" />
      {showSearch ? <AddressSearchField value={query} onChangeText={setQuery} /> : null}
      {body()}
    </View>
  );
}
