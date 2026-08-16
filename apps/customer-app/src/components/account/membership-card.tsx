import { Text, View } from 'react-native';

import { BRAND } from '../../brand';
import { membershipCardView } from '../../lib/accountView';
import { useMembership } from '../../store/membership';
import { tokens } from '../../theme/tokens';
import { ZapnaMark } from '../onboarding/login/ZapnaMark';

const MARK = 40;

/** Badge chip roles, one per `MembershipCardView.tone` — a server-free variant map (§6). */
const BADGE_TONE = {
  positive: { fill: tokens.color.selectedBg, ink: tokens.color.savings },
  negative: { fill: tokens.color.alertSub, ink: tokens.color.alert },
  offer: { fill: tokens.color.tileBg, ink: tokens.color.accentInk },
} as const;

/**
 * account.md §3.4 — brand mark, badge, savings line, renew line. The mark is ours (the
 * shared `ZapnaMark` bolt): theirs is a logo, and logos are the one thing we never copy.
 *
 * Display-only. Every string derives from `useMembership` (§6.C.7) and nothing here
 * writes to it: SYS-37 A1 makes activation server-authoritative (`POST
 * /api/v1/instamart/pass/activate`), and membership waives the delivery fee on the
 * server-authored bill, so granting it client-side would be the client editing its own bill.
 * §3.4's trailing glyph is omitted along with the renewal flow it belongs to — a
 * chevron with no destination is the tombstone §0 forbids.
 */
export function MembershipCard() {
  const active = useMembership((s) => s.active);
  const renewsAt = useMembership((s) => s.renewsAt);
  const view = membershipCardView({ active, renewsAt });
  const badge = BADGE_TONE[view.tone];

  return (
    <View
      accessibilityLabel={`${BRAND.membership}, ${view.badge}. ${view.renew}`}
      className="flex-row items-center bg-surface rounded-card"
      style={{
        marginHorizontal: tokens.space.feedEdge,
        marginTop: tokens.space.accountBlockGap,
        padding: 12,
        borderWidth: 1,
        borderColor: tokens.color.hairline,
      }}
    >
      <ZapnaMark size={MARK} />
      <View className="flex-1" style={{ marginLeft: 12 }}>
        <View className="flex-row items-center">
          <Text
            className="font-figBold"
            style={{ fontSize: tokens.type.body3.size, color: tokens.color.inkMax }}
          >
            {BRAND.membership}
          </Text>
          <View
            className="rounded-full"
            style={{
              marginLeft: 8,
              paddingHorizontal: 6,
              paddingVertical: 2,
              backgroundColor: badge.fill,
            }}
          >
            <Text
              className="font-figBold"
              style={{
                fontSize: tokens.type.caption.size,
                lineHeight: tokens.type.caption.lh,
                letterSpacing: tokens.type.caption.ls,
                color: badge.ink,
              }}
            >
              {view.badge}
            </Text>
          </View>
        </View>
        <Text
          className="font-figMed"
          numberOfLines={1}
          style={{ marginTop: 4, fontSize: tokens.type.body2.size, color: tokens.color.ink }}
        >
          {view.savings}
        </Text>
        <Text
          className="font-fig"
          numberOfLines={1}
          style={{ marginTop: 2, fontSize: tokens.type.body2.size, color: tokens.color.inkMuted }}
        >
          {view.renew}
        </Text>
      </View>
    </View>
  );
}
