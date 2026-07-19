spec_id: V2-070
title: Phase 1 Customer Google Location Selection
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-070: Phase 1 Customer Google Location Selection

## Purpose

Define the customer-app flow for Google place search, draggable map pin,
reverse-geocoded suggestion, structured address correction, confirmation, and
Zapna serviceability result.

## Flow

```text
search place
-> inspect suggested pin/address
-> move pin or edit address
-> confirm
-> save V2-067 address
-> request V2-014 serviceability decision
```

- Google output is a suggestion only.
- Customer confirmation is required before persistence.
- Delivery checkout uses the saved address/pin version and current Zapna
  decision.
- Pickup checkout skips address/serviceability but retains authenticated
  customer context.

## UI Contract

- Android/English only.
- Search, current-map region, pin adjustment, structured address fields,
  loading, empty, provider-error, serviceable, and unserviceable states.
- No route/ETA, polygon, live rider, or client-computed serviceability UI.
- Network failure cannot save/confirm offline.

## Privacy

No raw query, coordinate, address, place detail, or map screenshot is logged or
sent to analytics. Only the confirmed address/pin enters V2-067 retention and
account-deletion policy.

## Verification Evidence Required

- Search/session/detail/reverse-geocode adapter tests.
- Pin/address correction and explicit confirmation tests.
- Serviceable/unserviceable/override-version UX tests.
- Pickup bypass and online-only tests.
- Accessibility and PII-log-scrub tests.

## Definition Of Done

- Customer can confirm an accurate Google-assisted address.
- V2-014, not Google or the app, returns order eligibility.
- No OSRM, ETA, polygon, live map, or offline location mutation is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-070 customer location UI.
- Uses V2-014 provider/serviceability and V2-067 confirmed address authority.
- Forbidden/deferred: OSRM, route/ETA, live tracking, offline writes,
  multi-outlet, and V2-048.
- New foundation introduced: No.
