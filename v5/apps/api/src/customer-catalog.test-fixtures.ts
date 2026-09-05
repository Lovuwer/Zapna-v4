import { createCatalogState, type CatalogProductRecord, type CatalogState } from "./catalog-state.js";

export const TEST_PILOT_CATALOG: readonly CatalogProductRecord[] = [
  {
    id: "product:coca-cola-original",
    name: "Coca-Cola Original Taste",
    brand: "Coca-Cola",
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "cold-drinks-juices",
    etaMins: 0,
    variants: [
      {
        id: "listing:coca-cola-original:750ml",
        label: "750 ml",
        price: 4000,
        mrp: 4500,
        displayPrice: "Ã¢â€šÂ¹40",
        displayOriginalPrice: "Ã¢â€šÂ¹45",
        displayDiscount: "11% OFF",
        unitLabel: "750 ml",
        inStock: true,
        packBaseQuantity: 750,
      },
      {
        id: "listing:coca-cola-original:2l",
        label: "2 L",
        price: 9500,
        mrp: 10000,
        displayPrice: "Ã¢â€šÂ¹95",
        displayOriginalPrice: "Ã¢â€šÂ¹100",
        displayDiscount: "5% OFF",
        unitLabel: "2 L",
        inStock: false,
        packBaseQuantity: 2000,
      },
      {
        id: "listing:coca-cola-original:250ml",
        label: "250 ml",
        price: 2000,
        mrp: 2000,
        displayPrice: "Ã¢â€šÂ¹20",
        unitLabel: "250 ml",
        inStock: true,
        packBaseQuantity: 250,
      },
    ],
  },
  {
    id: "product:festival-sweets",
    name: "Assorted Festival Sweets",
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "sweet-corner",
    etaMins: 0,
    variants: [
      {
        id: "listing:festival-sweets:family-box",
        label: "Family box",
        price: 14900,
        mrp: 14900,
        displayPrice: "Ã¢â€šÂ¹149",
        unitLabel: "Family box",
        inStock: true,
      },
      {
        id: "listing:festival-sweets:value-box",
        label: "Value box",
        price: 9900,
        mrp: 9900,
        displayPrice: "Ã¢â€šÂ¹99",
        unitLabel: "Value box",
        inStock: true,
      },
    ],
  },
  {
    id: "product:orange-sorbet",
    name: "Orange Sorbet",
    images: [],
    categoryId: "ice-creams-frozen-desserts",
    etaMins: 0,
    variants: [
      {
        id: "listing:orange-sorbet:b",
        label: "500 ml",
        price: 18000,
        mrp: 18000,
        displayPrice: "Ã¢â€šÂ¹180",
        unitLabel: "500 ml",
        inStock: false,
        packBaseQuantity: 500,
      },
      {
        id: "listing:orange-sorbet:a",
        label: "100 ml",
        price: 6000,
        mrp: 6000,
        displayPrice: "Ã¢â€šÂ¹60",
        unitLabel: "100 ml",
        inStock: false,
        packBaseQuantity: 100,
      },
    ],
  },
];

export const TEST_SECONDARY_CATALOG: readonly CatalogProductRecord[] = [
  {
    id: "product:coca-cola-original",
    name: "Coca-Cola Original Taste",
    brand: "Coca-Cola",
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "cold-drinks-juices",
    etaMins: 0,
    variants: [
      {
        id: "listing:secondary:coca-cola-original:250ml",
        label: "250 ml",
        price: 2300,
        mrp: 2500,
        displayPrice: "Ã¢â€šÂ¹23",
        displayOriginalPrice: "Ã¢â€šÂ¹25",
        displayDiscount: "8% OFF",
        unitLabel: "250 ml",
        inStock: false,
        packBaseQuantity: 250,
      },
      {
        id: "listing:secondary:coca-cola-original:750ml",
        label: "750 ml",
        price: 4300,
        mrp: 4500,
        displayPrice: "Ã¢â€šÂ¹43",
        displayOriginalPrice: "Ã¢â€šÂ¹45",
        displayDiscount: "4% OFF",
        unitLabel: "750 ml",
        inStock: false,
        packBaseQuantity: 750,
      },
    ],
  },
];

export const TEST_CUSTOMER_CATALOG_SCOPES = [
  { storeId: "store:pilot", outletId: "outlet:pilot", products: TEST_PILOT_CATALOG },
  { storeId: "store:secondary", outletId: "outlet:secondary", products: TEST_SECONDARY_CATALOG },
] as const;


export async function createTestCustomerCatalogState(): Promise<CatalogState> {
  const state = createCatalogState();
  for (const scope of TEST_CUSTOMER_CATALOG_SCOPES) {
    await state.publishFirstScope(scope.storeId, scope.outletId, {
      publicationKey: `test-fixture:${scope.storeId}:${scope.outletId}`,
      products: scope.products,
      result: { summary: { total: scope.products.length, published: scope.products.length, unpublished: 0 }, rows: [] },
    });
  }
  return state;
}
