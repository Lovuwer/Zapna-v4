"use client";
import { useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { products } from "./seed";
import { AnimatedSelect, Icon, Skeleton } from "./ui";
// Web adaptation of customer ProductCard: grouped square artwork, pack choice,
// authored display prices, and stock-aware add control. No commerce calculation.
export function Storefront({
  name,
  compact = false,
  loading = false,
  serviceLabel = "Scheduled delivery",
}: {
  name: string;
  compact?: boolean;
  loading?: boolean;
  serviceLabel?: string;
}) {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("All");
  const [selected, setSelected] = useState<Record<string, number>>({});
  const [cart, setCart] = useState<Record<string, number>>({});
  const visible = products.filter(
    (p) =>
      p.name.toLowerCase().includes(query.toLowerCase()) &&
      (category === "All" || p.categoryId === category),
  );
  return (
    <div className={`storefront ${compact ? "compact" : ""}`}>
      <div className="storefront-top">
        <div>
          <small>Your neighbourhood store</small>
          <h2>{name}</h2>
          <p>
            <Icon name="pin" size={14} /> Indiranagar · {serviceLabel}
          </p>
        </div>
        <Icon name="store" size={27} />
      </div>
      <div className="shop-body">
        {loading ? (
          <Skeleton variant="Storefront" />
        ) : <>
        <label className="search">
          <Icon name="search" />
          <input
            aria-label="Search customer products"
            placeholder="Search for milk, bread and more"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </label>
        <div className="shop-categories">
          {[
            "All",
            "Dairy, bread & eggs",
            "Atta, rice & dal",
            "Fruits & vegetables",
          ].map((c) => (
            <button
              key={c}
              type="button"
              aria-pressed={category === c}
              onClick={() => setCategory(c)}
            >
              {c}
            </button>
          ))}
        </div>
        <h3>Everyday essentials</h3>
        <div className="product-grid">
          <AnimatePresence initial={false} mode="popLayout">
            {visible.map((p) => {
              const v = p.variants[selected[p.id] ?? 0];
              return (
              <motion.article
                layout
                className="product"
                key={p.id}
                initial={{ opacity: 0, y: 6 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -4 }}
                transition={{ duration: 0.18, ease: [0.22, 1, 0.36, 1] }}
              >
                <div className="product-art">
                  <img src={p.images[0]} alt={p.name} />
                  <button
                    type="button"
                    aria-label={`Add ${p.name}`}
                    disabled={!v.inStock}
                    onClick={() =>
                      setCart({ ...cart, [v.id]: (cart[v.id] ?? 0) + 1 })
                    }
                  >
                    {cart[v.id]
                      ? `${cart[v.id]} added`
                      : v.inStock
                        ? "ADD"
                        : "Sold out"}
                    {v.inStock && <Icon name="plus" size={14} />}
                  </button>
                </div>
                <h4>{p.name}</h4>
                {p.variants.length > 1 ? (
                  <AnimatedSelect
                    ariaLabel={`${p.name} pack`}
                    variant="compact"
                    value={String(selected[p.id] ?? 0)}
                    onValueChange={(next) =>
                      setSelected({
                        ...selected,
                        [p.id]: Number(next),
                      })
                    }
                    options={p.variants.map((variant, index) => ({
                      value: String(index),
                      label: variant.label,
                    }))}
                  />
                ) : (
                  <p>{v.label}</p>
                )}
                <div className="price">
                  {v.displayPrice}{" "}
                  {v.displayOriginalPrice && (
                    <del>{v.displayOriginalPrice}</del>
                  )}
                </div>
                <span className={`stock-note ${v.inStock ? "available" : "unavailable"}`}>
                  {v.inStock ? "In stock" : "Currently unavailable"}
                </span>
              </motion.article>
              );
            })}
          </AnimatePresence>
        </div>
        {!visible.length && (
          <div className="storefront-empty" role="status">
            <strong>No products found</strong>
            <p>Try another search or category.</p>
          </div>
        )}
        <span className="sr-only" aria-live="polite">
          {Object.values(cart).reduce((sum, quantity) => sum + quantity, 0)} items added in this preview.
        </span>
        <p className="shop-note">
          Preview only. Adding an item does not place an order.
        </p>
        </>}
      </div>
    </div>
  );
}
