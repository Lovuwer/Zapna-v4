# Make Products with Variants the native v5 customer catalog contract

The v5 customer API will return customer Product families containing one or more sellable Variants instead of adapting every backend listing into a separate one-variant Product. The existing customer app and cart already model `productId + variantId`, and preserving that capability is more important than keeping v4's listing-shaped read contract; changing this boundary after catalog/order data accumulates would be expensive and would otherwise keep the real backend permanently weaker than the proven customer UX.
