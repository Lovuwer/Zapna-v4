import { ScrollView, Pressable, Text, View } from 'react-native';
import { Image } from 'expo-image';
import type { RailEntry } from '../../api/envelope';
import { resolveTile } from '../../lib/images';
import { hapticSelect } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

export const SIDEBAR_WIDTH = tokens.size.plpRail;

const TILE = tokens.size.plpRailImage;
const TILE_RADIUS = 14;
const IMAGE_INSET = 9;

interface SubcatSidebarProps {
  /** Server-authored rail (plp.md §5). `entry.id === null` is the PLP's own (first) entry. */
  entries: RailEntry[];
  /** null == the PLP's own (first) entry — its default, unfiltered grid. */
  selectedSubId: string | null;
  onSelect: (subId: string | null) => void;
}

/** tileMap keys are asset basenames; a curated self-entry's art can differ from its id. */
function assetIdOf(image: string, fallback: string): string {
  const base = image.split('/').pop()?.replace(/\.\w+$/, '');
  return base || fallback;
}

/**
 * Left rail of the PLP. Composition is server-authored (plp.md §5): the first tile is the
 * PLP itself — NEVER an "All" entry — followed by the entries the control plane sent. The
 * selected state is a pale-amber tint + 1 px primary border on the IMAGE TILE ONLY plus an
 * ink figSemi caption — there is NO left rail bar and NO full-row highlight (W4-1).
 */
export function SubcatSidebar({ entries, selectedSubId, onSelect }: SubcatSidebarProps) {
  return (
    <View style={{ width: SIDEBAR_WIDTH }}>
      <ScrollView
        style={{ flex: 1 }}
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{ paddingBottom: 120 }}
      >
        {entries.map((tile) => {
          const selected = tile.id === selectedSubId;
          return (
            <Pressable
              key={tile.id ?? 'self'}
              accessibilityRole="button"
              accessibilityLabel={tile.store ? `${tile.name}, store` : tile.name}
              accessibilityState={{ selected }}
              onPress={() => {
                hapticSelect();
                onSelect(tile.id);
              }}
              className="items-center py-3"
              style={{ minHeight: tokens.size.plpRailItem }}
            >
              <View
                style={{
                  width: TILE,
                  height: TILE,
                  borderRadius: TILE_RADIUS,
                  padding: IMAGE_INSET,
                  overflow: 'hidden',
                  backgroundColor: selected ? tokens.color.tileSelected : tokens.color.tileBg,
                  borderWidth: 1,
                  borderColor: selected ? tokens.color.accentInk : 'transparent',
                }}
              >
                <Image
                  source={resolveTile(tile.image, assetIdOf(tile.image, tile.id ?? ''))}
                  contentFit="contain"
                  transition={150}
                  style={{ flex: 1 }}
                />
              </View>
              <Text
                numberOfLines={2}
                className={`text-xs text-center mt-1 px-1 ${
                  selected ? 'font-figSemi text-ink' : 'font-figMed text-ink2'
                }`}
              >
                {tile.name}
              </Text>
              {/* F-110 — six title-case category names and one lowercase brand, with nothing to
                  say the odd one out is a store. Same badge treatment the CHILLED corner tag uses,
                  so it reads as a label on the tile rather than another rail entry. */}
              {tile.store ? (
                <View
                  style={{
                    marginTop: 2,
                    paddingHorizontal: 5,
                    borderRadius: tokens.radius.microBadge,
                    backgroundColor: tokens.color.tileBg,
                  }}
                >
                  <Text
                    className="font-figBold text-accentInk"
                    style={{
                      fontSize: tokens.type.microBadge.size,
                      letterSpacing: tokens.type.microBadge.ls,
                    }}
                  >
                    STORE
                  </Text>
                </View>
              ) : null}
            </Pressable>
          );
        })}
      </ScrollView>
    </View>
  );
}
