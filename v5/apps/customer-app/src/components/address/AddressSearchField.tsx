import { Pressable, TextInput, View } from 'react-native';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import { Clear, Search } from '../onboarding/icons';

interface AddressSearchFieldProps {
  value: string;
  onChangeText: (next: string) => void;
}

/** §A.6 — trusted UI copy, never a record. */
const PLACEHOLDER = 'Search your saved addresses';

/**
 * The address book's search field.
 *
 * Purpose-built rather than a variant of onboarding's `SearchField`, which §D.1 allows either way.
 * That component puts the magnifier on the RIGHT and *swaps* it for the clear button; here the
 * magnifier is leading and the clear button is a separate trailing control that appears alongside
 * it (§C.6). Threading a leading/trailing flag plus a simultaneous-clear branch through a shared
 * component with two live onboarding callers is a bigger, riskier diff than these forty lines.
 *
 * The outline never changes colour: there is no captured focus ring and no captured elevation
 * (§C.6), so focus adds nothing visual until the state is captured.
 */
export function AddressSearchField({ value, onChangeText }: AddressSearchFieldProps) {
  return (
    <View
      style={{
        marginHorizontal: tokens.space.addressScreenInset,
        marginTop: tokens.space.addressSearchTop,
        marginBottom: tokens.space.addressSearchBottom,
        height: tokens.size.addressSearchField,
        paddingStart: tokens.space.addressSearchInnerStart,
        paddingEnd: tokens.space.addressSearchInnerEnd,
        borderRadius: tokens.radius.addressSearch,
        borderWidth: tokens.size.hairline,
        borderColor: tokens.color.hairline,
        backgroundColor: tokens.color.surface,
        flexDirection: 'row',
        alignItems: 'center',
      }}
    >
      <Search size={tokens.size.addressSearchIcon} />
      <TextInput
        accessibilityRole="search"
        accessibilityLabel={PLACEHOLDER}
        value={value}
        onChangeText={onChangeText}
        placeholder={PLACEHOLDER}
        placeholderTextColor={tokens.color.inkFaint}
        autoCorrect={false}
        returnKeyType="search"
        className="font-fig flex-1"
        style={{
          marginHorizontal: tokens.space.addressSearchIconGap,
          fontSize: tokens.type.addressSearch.size,
          letterSpacing: tokens.type.addressSearch.ls,
          color: tokens.color.inkMax,
          includeFontPadding: false,
          // No `lineHeight`: Android clips a TextInput whose line box exceeds its own height, and
          // this field is a fixed 44 dp. The type token's `lh` is for the static rows.
          padding: 0, // Android's default TextInput padding would break the 44 dp box.
        }}
      />
      {/* §A.6 — a separate button, omitted entirely when the query is empty. */}
      {value.length > 0 ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Clear search"
          hitSlop={tokens.hitSlop.icon20}
          onPress={() => {
            hapticTap();
            onChangeText('');
          }}
        >
          <Clear size={tokens.size.addressSearchClearIcon} />
        </Pressable>
      ) : null}
    </View>
  );
}
