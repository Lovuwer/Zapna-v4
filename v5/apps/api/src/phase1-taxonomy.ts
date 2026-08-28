export type Phase1TaxonomyCategory = Readonly<{
  categoryId: string;
  displayName: string;
  parentCategoryId?: string;
  sortOrder: number;
}>;

type TaxonomySeed = Readonly<{
  id: string;
  name: string;
  children: readonly Readonly<{ id: string; name: string }>[];
}>;

const SEED: readonly TaxonomySeed[] = [
  {
    id: "fresh-items",
    name: "Fresh items",
    children: [
      { id: "fresh-vegetables", name: "Fresh Vegetables" },
      { id: "fresh-fruits", name: "Fresh Fruits" },
      { id: "dairy-bread-eggs", name: "Dairy, Bread and Eggs" },
      { id: "meat-seafood", name: "Meat and Seafood" },
    ],
  },
  {
    id: "grocery-kitchen",
    name: "Grocery & kitchen",
    children: [
      { id: "atta-rice-dal", name: "Atta, Rice and Dal" },
      { id: "masalas", name: "Masalas" },
      { id: "oils-ghee", name: "Oils and Ghee" },
      { id: "cereals-breakfast", name: "Cereals and Breakfast" },
    ],
  },
  {
    id: "snacks-drinks",
    name: "Snacks & drinks",
    children: [
      { id: "cold-drinks-juices", name: "Cold Drinks and Juices" },
      { id: "ice-creams-frozen-desserts", name: "Ice Creams and Frozen Desserts" },
      { id: "chips-namkeens", name: "Chips and Namkeens" },
      { id: "chocolates", name: "Chocolates" },
      { id: "biscuits-cakes", name: "Biscuits and Cakes" },
      { id: "tea-coffee-milk-drinks", name: "Tea, Coffee and Milk drinks" },
      { id: "sauces-spreads", name: "Sauces and Spreads" },
      { id: "sweet-corner", name: "Sweet Corner" },
      { id: "noodles-pasta-vermicelli", name: "Noodles, Pasta and Vermicelli" },
      { id: "frozen-food", name: "Frozen Food" },
      { id: "dry-fruits-seeds-mix", name: "Dry Fruits and Seeds Mix" },
      { id: "paan-corner", name: "Paan Corner" },
    ],
  },
  {
    id: "beauty-wellness",
    name: "Beauty & wellness",
    children: [
      { id: "bath-body", name: "Bath and Body" },
      { id: "hair-care", name: "Hair Care" },
      { id: "skincare", name: "Skincare" },
      { id: "makeup", name: "Makeup" },
      { id: "feminine-hygiene", name: "Feminine Hygiene" },
      { id: "sexual-wellness", name: "Sexual Wellness" },
      { id: "health-pharma", name: "Health and Pharma" },
      { id: "baby-care", name: "Baby Care" },
    ],
  },
  {
    id: "household-lifestyle",
    name: "Household & lifestyle",
    children: [
      { id: "home-kitchen", name: "Home and Kitchen" },
      { id: "puja-store", name: "Puja Store" },
      { id: "cleaners-repellents", name: "Cleaners and Repellents" },
      { id: "toys-stationery", name: "Toys and Stationery" },
      { id: "electronics-appliances", name: "Electronics" },
      { id: "fashion", name: "Fashion" },
      { id: "pet-supplies", name: "Pet Supplies" },
      { id: "sports-fitness", name: "Sports and Fitness" },
    ],
  },
];

export const PHASE1_TAXONOMY: readonly Phase1TaxonomyCategory[] = SEED.flatMap(
  (root, rootIndex) => [
    {
      categoryId: root.id,
      displayName: root.name,
      sortOrder: rootIndex,
    },
    ...root.children.map((child, childIndex) => ({
      categoryId: child.id,
      displayName: child.name,
      parentCategoryId: root.id,
      sortOrder: childIndex,
    })),
  ],
);

export function hasPhase1TaxonomyCategory(categoryId: string): boolean {
  return PHASE1_TAXONOMY.some((category) => category.categoryId === categoryId);
}

export function categoryPlacement(categoryId: string): Readonly<{
  rootCategoryId: string;
  subcategoryId?: string;
}> | null {
  const category = PHASE1_TAXONOMY.find((candidate) => candidate.categoryId === categoryId);
  if (!category) return null;
  return category.parentCategoryId
    ? { rootCategoryId: category.parentCategoryId, subcategoryId: category.categoryId }
    : { rootCategoryId: category.categoryId };
}
