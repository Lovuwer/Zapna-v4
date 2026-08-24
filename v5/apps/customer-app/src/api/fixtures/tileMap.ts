/**
 * Static map of subcategory id → bundled tile asset. Keys follow the unified
 * Categories-tab taxonomy (docs/blueprint/ASSET-MANIFEST.md §A: 36 tiles across
 * 5 categories) shared by the Home grids and the Categories tab. Old ids were
 * migrated per ASSET-MANIFEST §F. IDs without bundled art intentionally render
 * the caller's token-coloured fallback through resolveTile in src/lib/images.ts.
 */
export const tileMap: Record<string, number> = {
  // Fresh items
  'fresh-vegetables': require('../../../assets/tiles/fresh-vegetables.webp'),
  'fresh-fruits': require('../../../assets/tiles/fresh-fruits.webp'),
  'dairy-bread-eggs': require('../../../assets/tiles/dairy-bread-eggs.webp'),
  'meat-seafood': require('../../../assets/tiles/meat-seafood.webp'),

  // Grocery & Kitchen
  'atta-rice-dal': require('../../../assets/tiles/atta-rice-dal.webp'),
  'masalas': require('../../../assets/tiles/masalas.webp'),
  'oils-ghee': require('../../../assets/tiles/oils-ghee.webp'),
  'cereals-breakfast': require('../../../assets/tiles/cereals-breakfast.webp'),

  // Snacks & drinks
  'cold-drinks-juices': require('../../../assets/tiles/cold-drinks-juices.webp'),
  'ice-creams-frozen-desserts': require('../../../assets/tiles/ice-creams-frozen-desserts.webp'),
  'chips-namkeens': require('../../../assets/tiles/chips-namkeens.webp'),
  'chocolates': require('../../../assets/tiles/chocolates.webp'),
  'biscuits-cakes': require('../../../assets/tiles/biscuits-cakes.webp'),
  'tea-coffee-milk-drinks': require('../../../assets/tiles/tea-coffee-milk-drinks.webp'),
  'sauces-spreads': require('../../../assets/tiles/sauces-spreads.webp'),
  'sweet-corner': require('../../../assets/tiles/sweet-corner.webp'),
  'noodles-pasta-vermicelli': require('../../../assets/tiles/noodles-pasta-vermicelli.webp'),
  'frozen-food': require('../../../assets/tiles/frozen-food.webp'),
  'dry-fruits-seeds-mix': require('../../../assets/tiles/dry-fruits-seeds-mix.webp'),
  'paan-corner': require('../../../assets/tiles/paan-corner.webp'),

  // Beauty & Wellness
  'bath-body': require('../../../assets/tiles/bath-body.webp'),
  'hair-care': require('../../../assets/tiles/hair-care.webp'),
  'skincare': require('../../../assets/tiles/skincare.webp'),
  'makeup': require('../../../assets/tiles/makeup.webp'),
  'feminine-hygiene': require('../../../assets/tiles/feminine-hygiene.webp'),
  'sexual-wellness': require('../../../assets/tiles/sexual-wellness.webp'),
  'health-pharma': require('../../../assets/tiles/health-pharma.webp'),
  'baby-care': require('../../../assets/tiles/baby-care.webp'),

  // Household & Lifestyle
  'home-kitchen': require('../../../assets/tiles/home-kitchen.webp'),
  'puja-store': require('../../../assets/tiles/puja-store.webp'),
  'cleaners-repellents': require('../../../assets/tiles/cleaners-repellents.webp'),
  'toys-stationery': require('../../../assets/tiles/toys-stationery.webp'),
  'electronics-appliances': require('../../../assets/tiles/electronics-appliances.webp'),
  'fashion': require('../../../assets/tiles/fashion.webp'),
  'pet-supplies': require('../../../assets/tiles/pet-supplies.webp'),
  'sports-fitness': require('../../../assets/tiles/sports-fitness.webp'),

  // PLP sidebar tiles (ASSET-MANIFEST §C; blueprint plp.md sidebars).
  'leafy-seasonings': require('../../../assets/tiles/leafy-seasonings.webp'),
  'exotic-vegetables': require('../../../assets/tiles/exotic-vegetables.webp'),
  'necta-store': require('../../../assets/tiles/necta-store.webp'),
  'certified-organics': require('../../../assets/tiles/certified-organics.webp'),
  'frozen-vegetables': require('../../../assets/tiles/frozen-vegetables.webp'),
  'bouquet-plants': require('../../../assets/tiles/bouquet-plants.webp'),
  'veg-frozen-snacks': require('../../../assets/tiles/veg-frozen-snacks.webp'),
  'non-veg-frozen-snacks': require('../../../assets/tiles/non-veg-frozen-snacks.webp'),
  'cold-cuts': require('../../../assets/tiles/cold-cuts.webp'),
  'kebabs': require('../../../assets/tiles/kebabs.webp'),
  'regional-favourites': require('../../../assets/tiles/regional-favourites.webp'),
  'seafood': require('../../../assets/tiles/seafood.webp'),
};
