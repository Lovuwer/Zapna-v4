export const donorRouteManifest = [
  active("app/_layout.tsx"),
  active("app/(tabs)/_layout.tsx"),
  active("app/(tabs)/index.tsx"),
  active("app/(tabs)/categories.tsx"),
  active("app/(tabs)/daily-picks.tsx"),
  deferred("app/(tabs)/reorder.tsx", "src/deferred-routes/reorder.tsx"),
  active("app/account.tsx"),
  active("app/account/saved-addresses/index.tsx"),
  active("app/cart.tsx"),
  active("app/cart-address.tsx"),
  active("app/category/[id].tsx"),
  active("app/edit-account.tsx"),
  active("app/logout-options.tsx"),
  active("app/onboarding/_layout.tsx"),
  active("app/onboarding/address-details.tsx"),
  active("app/onboarding/location.tsx"),
  active("app/onboarding/login.tsx"),
  active("app/onboarding/map.tsx"),
  deferred(
    "app/onboarding/notifications.tsx",
    "src/deferred-routes/onboarding-notifications.tsx",
  ),
  active("app/onboarding/otp.tsx"),
  active("app/onboarding/phone.tsx"),
  active("app/onboarding/place-search.tsx"),
  active("app/order/[id].tsx"),
  active("app/payment.tsx"),
  active("app/profile-otp.tsx"),
  active("app/search.tsx"),
  active("app/settings.tsx"),
  deferred("app/wishlist.tsx", "src/deferred-routes/wishlist.tsx"),
];

function active(path) {
  return {
    donor_path: path,
    canonical_path: path,
    target_disposition: "active_wired",
    adoption_status: "source_adopted_unwired",
  };
}

function deferred(donorPath, canonicalPath) {
  return {
    donor_path: donorPath,
    canonical_path: canonicalPath,
    target_disposition: "deferred_hidden",
    adoption_status: "source_preserved_hidden",
  };
}
