import type { ComponentType } from 'react';
import { Text, View } from 'react-native';
import type { AddressRecord } from '../../api/address-contract';
import { savedAddressLabel } from '../../lib/savedAddressBook';
import { tokens } from '../../theme/tokens';
import { Briefcase, House, MapPinSmall } from '../onboarding/icons';

interface SavedAddressRowProps {
  record: AddressRecord;
}

type Glyph = ComponentType<{ size?: number; color?: string }>;

/**
 * The one rule (`00-FORMAT.md` §6): presentation is selected by a *server enum* through a variant
 * map. `category` is that enum. Nothing here keys on an address id, a store, or a campaign, and the
 * default arm means an unrecognised category renders a row rather than crashing or falling through
 * to a hardcoded HOME.
 */
const CATEGORY_GLYPH: Record<string, Glyph> = {
  HOME: House,
  WORK: Briefcase,
};

function glyphFor(category: string | null): Glyph {
  return (category && CATEGORY_GLYPH[category]) || MapPinSmall;
}

/**
 * One saved address (§C.5, §D.4).
 *
 * Renders the label, the formatted address and a leading category glyph. `contact_name`,
 * coordinates, timestamps, version and enrichment metadata are fetched but deliberately never
 * displayed.
 *
 * Every affordance the capture shows is absent, each for its own reason:
 *
 * - **Row selection.** §E.1 step 9 wires it "only when its authoritative post-select contract is
 *   captured", and it is not. So the row is not a button — a row that highlights and then does
 *   nothing authoritative would be inventing the selection state machine.
 * - **Delete.** §E.11 is BLOCKED, not `[needs-state]`: the destructive flow was never captured and
 *   §D.4 forbids a first-tap mutation, so the button would have no legal target at all.
 * - **Edit** (F-092). Its only destination was a placeholder page reading "this form is not built
 *   yet"; three Edit links and the Add CTA all landed on it. The app's one working address form
 *   belongs to the *other* address book (F-091), so it cannot be pointed here until that
 *   data-ownership split is resolved. An affordance with no destination is removed, not greyed —
 *   the same §0 rule that deleted the account screen's Help pill.
 *
 * **Deviation from §B.3, deliberate (F-095):** the captured row carries a phone line and this one
 * does not. Every record in `server/address-demo.ts` carries the same synthetic `9000000000`, which
 * is also the profile's own number, so the line distinguished nothing and read as a placeholder —
 * and a delivery phone is the field a user trusts hardest. It comes back when the book carries a
 * real per-address receiver, not before.
 */
export function SavedAddressRow({ record }: SavedAddressRowProps) {
  const label = savedAddressLabel(record);
  const CategoryGlyph = glyphFor(label);
  const address = record.actual_address;

  return (
    <View>
      <View
        style={{
          flexDirection: 'row',
          paddingStart: tokens.space.addressRowStart,
          paddingTop: tokens.space.addressRowTop,
          paddingEnd: tokens.space.addressRowEnd,
          // The Edit action used to own the row's bottom gap through its own margin (F-092).
          paddingBottom: tokens.space.addressRowTop,
        }}
      >
        <View style={{ paddingTop: tokens.space.addressRowIconTop }}>
          <CategoryGlyph size={tokens.size.addressRowIcon} color={tokens.color.inkMax} />
        </View>

        <View
          style={{
            flex: 1,
            marginStart: tokens.space.addressRowTextGap,
            paddingStart: tokens.space.addressRowTextInset,
          }}
        >
          {label ? (
            <Text
              className="font-figSemi"
              style={{
                fontSize: tokens.type.addressRowTitle.size,
                lineHeight: tokens.type.addressRowTitle.lh,
                color: tokens.color.inkMax,
                includeFontPadding: false,
              }}
            >
              {label}
            </Text>
          ) : null}

          {/* Wraps to as many lines as the server string needs. §C.5: the captured row is taller
              only because its address wraps further — that is not a height to reproduce. */}
          {address?.formatted_address ? (
            <Text
              className="font-fig"
              style={{
                marginTop: tokens.space.addressDetailTop,
                fontSize: tokens.type.addressRowBody.size,
                lineHeight: tokens.type.addressRowBody.lh,
                color: tokens.color.inkMuted,
                includeFontPadding: false,
              }}
            >
              {address.formatted_address}
            </Text>
          ) : null}

        </View>
      </View>

      {/* §C.6 — the shared semantic hairline, not a local view colour. */}
      <View style={{ height: tokens.size.hairline, backgroundColor: tokens.color.divider }} />
    </View>
  );
}
