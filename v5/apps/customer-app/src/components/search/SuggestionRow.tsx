import { Pressable, Text, View } from 'react-native';
import { Image } from 'expo-image';
import { Ionicons } from '@expo/vector-icons';
import { splitByQuery, type SearchSuggestion } from '../../lib/searchSuggestions';
import { resolveTile } from '../../lib/images';
import { ProductArtwork } from '../product/ProductArtwork';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

// RE metrics (item_search_suggestion_result_instamart_v2): 40dp thumb, 12dp title gap,
// 16dp row inset, 4dp vertical margins, trailing 38dp white tile w/ 18dp icon,
// 1dp connector at 36dp for indented brand children.
const THUMB = 40;
const CONNECTOR_X = 36;

interface SuggestionRowProps {
  suggestion: SearchSuggestion;
  query: string;
  /** Indented child of a brand parent (connector rail is drawn by the parent list). */
  indented?: boolean;
  /** Grey suffix after the label, e.g. "in brands" on the parent row. */
  suffix?: string;
  onPress: (suggestion: SearchSuggestion) => void;
}

export function SuggestionRow({ suggestion, query, indented, suffix, onPress }: SuggestionRowProps) {
  const trending = !!suggestion.trending;
  // Brand parents emphasize the whole name in ink even though it equals the query.
  const regularColor = suggestion.kind === 'brand' ? tokens.color.inkMax : tokens.color.ink2;
  const parts = splitByQuery(suggestion.term, query);

  return (
    <Pressable
      onPress={() => {
        hapticTap();
        onPress(suggestion);
      }}
      accessibilityRole="button"
      accessibilityLabel={`Search ${suggestion.term}`}
      className="flex-row items-center"
      style={{
        paddingVertical: 6,
        paddingRight: 16,
        paddingLeft: indented ? CONNECTOR_X + 20 : 16,
      }}
    >
      <View
        className="bg-grouped items-center justify-center overflow-hidden"
        style={{ width: THUMB, height: THUMB, borderRadius: 8 }}
      >
        {suggestion.image && suggestion.productId ? (
          <ProductArtwork name={suggestion.term} size={THUMB - 4} />
        ) : suggestion.image && suggestion.collectionId ? (
          <Image
            source={resolveTile(suggestion.image, suggestion.collectionId)}
            style={{ width: THUMB - 4, height: THUMB - 4 }}
            contentFit="contain"
          />
        ) : (
          <Ionicons name="search-outline" size={18} color={tokens.color.ink2} />
        )}
      </View>

      <Text className="flex-1 font-fig" numberOfLines={1} style={{ fontSize: 16, marginLeft: 12 }}>
        {parts.map((part, i) => (
          <Text
            key={i}
            className={part.bold ? 'font-figSemi' : 'font-fig'}
            style={{
              color: part.bold
                ? trending
                  ? tokens.color.accentInk
                  : tokens.color.inkMax
                : regularColor,
            }}
          >
            {part.text}
          </Text>
        ))}
        {suffix ? (
          <Text className="font-fig" style={{ color: tokens.color.ink2 }}>
            {' '}
            {suffix}
          </Text>
        ) : null}
      </Text>

      {suggestion.sponsored ? (
        <Text className="font-figMed text-ink2" style={{ fontSize: 10, marginRight: 8 }}>Ad</Text>
      ) : null}

      {/* Trailing 38dp white tile: magnifier, or the accent insert-arrow on the one
          promoted trending row. */}
      <View
        className="bg-surface items-center justify-center"
        style={{ width: 38, height: 38, borderRadius: 20 }}
      >
        <Ionicons
          name={trending ? 'arrow-up-outline' : 'search-outline'}
          size={18}
          color={trending ? tokens.color.accentInk : withOpacityIcon}
          style={trending ? { transform: [{ rotate: '45deg' }] } : undefined}
        />
      </View>
    </Pressable>
  );
}

// RE: im_auto_suggest_search_icon_color = #7302060C (slate @ 45%).
const withOpacityIcon = '#02060C73';
