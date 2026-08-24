import { Text } from 'react-native';
import { tokens } from '../../../theme/tokens';

interface LegalFooterProps {
  onOpenPrivacy: () => void;
  onOpenTerms: () => void;
  /** 40 dp under the login stack; the phone screen's CTA sits 20 dp above it. */
  marginTop?: number;
  /**
   * The sentence measures 347 dp at 14 dp, so it holds a single line in the login sheet's
   * full 352 dp column — which is what that reference shows. The phone reference gives it
   * less room and folds "terms of use" onto a second line, so that screen caps the box.
   */
  maxWidth?: number;
}

/** U+00A0 — a link run never splits, so the only break either box can take is between runs. */
const NBSP = '\u00A0';

/**
 * F-002. The visible runs are joined by U+00A0 so they cannot fold mid-link, and the
 * accessibility tree drops that character rather than speaking it as a space — the two links
 * were announced as "privacypolicy" and "termsofuse", and the parent sentence inherited both.
 * Each run therefore carries its own label written in ordinary spaces, and the parent's label
 * spells the same sentence the eye reads, so voice control ("tap privacy policy") matches
 * what is on screen.
 */
const PRIVACY_LABEL = 'privacy policy';
const TERMS_LABEL = 'terms of use';
const SENTENCE_LABEL = `By clicking, I accept the ${PRIVACY_LABEL} and ${TERMS_LABEL}`;

const LINK = {
  fontSize: 14,
  lineHeight: 19,
  letterSpacing: -0.1,
  color: tokens.color.ink,
  textDecorationLine: 'underline',
  includeFontPadding: false,
} as const;

/**
 * One 14 dp sentence, centred, with both links bold + underlined. Neither link has a real
 * URL (the source resolves both through a runtime config method, C19), so both open a local
 * sheet. How it folds is purely a function of the box it is given — see `maxWidth`.
 */
export function LegalFooter({
  onOpenPrivacy,
  onOpenTerms,
  marginTop = 40,
  maxWidth,
}: LegalFooterProps) {
  return (
    <Text
      accessibilityLabel={SENTENCE_LABEL}
      className="font-fig text-center"
      style={{
        marginTop,
        maxWidth,
        alignSelf: 'center',
        fontSize: 14,
        lineHeight: 19,
        letterSpacing: -0.1,
        color: tokens.color.inkFaint,
        includeFontPadding: false,
      }}
    >
      {'By clicking, I accept the '}
      <Text
        accessibilityRole="link"
        accessibilityLabel={PRIVACY_LABEL}
        accessibilityHint="Read Privacy Policy"
        onPress={onOpenPrivacy}
        className="font-figBold"
        style={LINK}
      >
        {`privacy${NBSP}policy`}
      </Text>
      {' and '}
      <Text
        accessibilityRole="link"
        accessibilityLabel={TERMS_LABEL}
        accessibilityHint="Read Terms and Conditions"
        onPress={onOpenTerms}
        className="font-figBold"
        style={LINK}
      >
        {`terms${NBSP}of${NBSP}use`}
      </Text>
    </Text>
  );
}
