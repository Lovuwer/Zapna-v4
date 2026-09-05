# 02: Store configuration and admission control

**What to build:** The Owner can remotely configure the pilot store, including Google place/map-assisted Outlet address and confirmed Outlet pin, a visually previewed Delivery radius, commercial terms, Delivery windows/capacity, Ordering mode and Delivery Run stop limit; customer checkout uses those persisted server-owned facts.

**Blocked by:** 01: Real COD Order tracer

**Status:** ready-for-agent

**Binding Golden Runs:** 04, 11–14, 42–47, 61, 64–70

- [ ] Existing Operator settings UI is backed by real v5 routes.
- [ ] Raw latitude/longitude fields are removed from the Owner UX; remote setup uses place/address search, a confirmable/movable map pin, separately editable structured address, optional current-location shortcut and a visible radius.
- [ ] The confirmed Outlet pin is server-owned serviceability/Rider-pickup geography; provider suggestions and current device location never become authority without Owner confirmation.
- [ ] Owner can test an address/pin against the proposed radius using the same server-side geographic-distance rule used by customer checkout.
- [ ] Outlet-pin changes are Owner-only, explicitly confirmed and step-up protected; ordinary radius changes are Owner-only and confirmed without requiring fresh step-up.
- [ ] Provider outage keeps an existing confirmed policy usable but blocks first-time activation visibly; no coordinate-entry or guessed-location fallback appears.
- [ ] Open/Busy/Pause have the accepted admission semantics.
- [ ] Window capacity is consumed/released atomically with legal Order transitions.
- [ ] Customer can list only currently eligible Delivery windows.
