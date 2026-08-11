import assert from "node:assert/strict";
import test from "node:test";
import { donorRouteManifest } from "./donor-route-manifest.mjs";

const expectedDonorRoutes = [
  "app/(tabs)/_layout.tsx",
  "app/(tabs)/categories.tsx",
  "app/(tabs)/daily-picks.tsx",
  "app/(tabs)/index.tsx",
  "app/(tabs)/reorder.tsx",
  "app/_layout.tsx",
  "app/account.tsx",
  "app/account/saved-addresses/index.tsx",
  "app/cart-address.tsx",
  "app/cart.tsx",
  "app/category/[id].tsx",
  "app/edit-account.tsx",
  "app/logout-options.tsx",
  "app/onboarding/_layout.tsx",
  "app/onboarding/address-details.tsx",
  "app/onboarding/location.tsx",
  "app/onboarding/login.tsx",
  "app/onboarding/map.tsx",
  "app/onboarding/notifications.tsx",
  "app/onboarding/otp.tsx",
  "app/onboarding/phone.tsx",
  "app/onboarding/place-search.tsx",
  "app/order/[id].tsx",
  "app/payment.tsx",
  "app/profile-otp.tsx",
  "app/search.tsx",
  "app/settings.tsx",
  "app/wishlist.tsx",
].sort();

test("accounts for every donor Expo route without claiming it is wired", () => {
  const actualRoutes = donorRouteManifest
    .map((route) => route.donor_path)
    .sort();

  assert.deepEqual(actualRoutes, expectedDonorRoutes);
  assert.equal(new Set(actualRoutes).size, actualRoutes.length);
  assert.equal(
    donorRouteManifest.some((route) => route.adoption_status === "connected"),
    false,
  );
});

test("preserves deferred route sources outside the Expo route tree", () => {
  const deferred = donorRouteManifest.filter(
    (route) => route.target_disposition === "deferred_hidden",
  );

  assert.deepEqual(
    deferred.map((route) => route.donor_path).sort(),
    [
      "app/(tabs)/reorder.tsx",
      "app/onboarding/notifications.tsx",
      "app/wishlist.tsx",
    ],
  );
  assert.equal(
    deferred.every((route) =>
      route.canonical_path.startsWith("src/deferred-routes/")),
    true,
  );
});
