// Local mirror of the customer-facing Product/Variant shape used by this throwaway
// web prototype. Keeping the shape local makes the prototype runnable on its own;
// production preview must still consume the real customer projection/components.
export type DemoVariant = Readonly<{
  id: string;
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayOriginalPrice?: string;
  unitLabel: string;
  inStock: boolean;
}>;

export type DemoProduct = Readonly<{
  id: string;
  name: string;
  images: readonly string[];
  categoryId: string;
  etaMins: number;
  variants: readonly DemoVariant[];
}>;

// Customer Product/Variant projection; demo identities never cross a network boundary.
export const products: DemoProduct[] = [
  {
    id: "demo-milk",
    name: "Toned Milk",
    images: ["/products/toned-milk-pouch.webp"],
    categoryId: "Dairy, bread & eggs",
    etaMins: 0,
    variants: [
      {
        id: "demo-milk-500",
        label: "500 ml",
        price: 2800,
        mrp: 3000,
        displayPrice: "₹28",
        displayOriginalPrice: "₹30",
        unitLabel: "500 ml",
        inStock: true,
      },
      {
        id: "demo-milk-1l",
        label: "1 litre",
        price: 5600,
        mrp: 6000,
        displayPrice: "₹56",
        displayOriginalPrice: "₹60",
        unitLabel: "1 litre",
        inStock: true,
      },
    ],
  },
  {
    id: "demo-rice",
    name: "Basmati Rice",
    images: ["/products/basmati-rice.webp"],
    categoryId: "Atta, rice & dal",
    etaMins: 0,
    variants: [
      {
        id: "demo-rice-1",
        label: "1 kg",
        price: 14900,
        mrp: 18000,
        displayPrice: "₹149",
        displayOriginalPrice: "₹180",
        unitLabel: "1 kg",
        inStock: true,
      },
    ],
  },
  {
    id: "demo-bread",
    name: "Milk Bread",
    images: ["/products/milk-bread.webp"],
    categoryId: "Dairy, bread & eggs",
    etaMins: 0,
    variants: [
      {
        id: "demo-bread-400",
        label: "400 g",
        price: 4500,
        mrp: 4500,
        displayPrice: "₹45",
        unitLabel: "400 g",
        inStock: true,
      },
    ],
  },
  {
    id: "demo-banana",
    name: "Bananas",
    images: ["/products/bananas.webp"],
    categoryId: "Fruits & vegetables",
    etaMins: 0,
    variants: [
      {
        id: "demo-banana-6",
        label: "6 pieces",
        price: 4800,
        mrp: 4800,
        displayPrice: "₹48",
        unitLabel: "6 pieces",
        inStock: false,
      },
    ],
  },
];
export const modeCopy = {
  Open: "Customers can place orders in eligible delivery windows.",
  Busy: "The nearest delivery window is protected. Later eligible windows may still accept orders.",
  Paused: "New orders are paused. Existing orders still need to be fulfilled.",
};
export function orderingModeDescription(
  mode: keyof typeof modeCopy,
  fulfilment: { deliveryEnabled: boolean; pickupEnabled: boolean },
) {
  if (mode === "Paused") return modeCopy.Paused;
  if (fulfilment.pickupEnabled && !fulfilment.deliveryEnabled) {
    return mode === "Open"
      ? "Customers can place store-pickup orders during available collection hours."
      : "New pickup orders are still accepted, but customers are given later collection times while the store catches up. Existing pickup orders continue.";
  }
  if (fulfilment.pickupEnabled && fulfilment.deliveryEnabled) {
    return mode === "Open"
      ? "Customers can place delivery or store-pickup orders while eligible capacity is available."
      : "The nearest delivery window is protected. Pickup orders can still be accepted with later collection times, and later delivery windows may remain available.";
  }
  return modeCopy[mode];
}
export const navItems = [
  ["Overview", "home"],
  ["Orders", "orders"],
  ["Catalog", "box"],
  ["Inventory", "upload"],
  ["Fulfilment", "truck"],
  ["Settings", "settings"],
] as const;
export type Page = (typeof navItems)[number][0];
export const steps = [
  "Welcome",
  "Verify",
  "Store",
  "Upload",
  "Inspect",
  "Columns",
  "Prepare",
  "Delivery",
  "Location",
  "Payments",
  "Review",
  "Preview",
  "Business",
  "Publish",
  "Live",
] as const;
export type Step = (typeof steps)[number];
export const families: Record<Step, number> = {
  Welcome: 0,
  Verify: 0,
  Store: 0,
  Upload: 1,
  Inspect: 1,
  Columns: 1,
  Prepare: 1,
  Delivery: 2,
  Location: 2,
  Payments: 3,
  Review: 4,
  Preview: 4,
  Business: 5,
  Publish: 5,
  Live: 5,
};
