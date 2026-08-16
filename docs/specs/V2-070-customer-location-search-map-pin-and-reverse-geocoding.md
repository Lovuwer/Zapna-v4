spec_id: V2-070
title: Phase 1 Customer Google Location Selection
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires customer journey evidence
updated_for: single-supermarket delivery pilot
updated_at: 2026-08-10

# V2-070: Phase 1 Customer Google Location Selection

## Purpose

Wire the existing donor-designed location, search, map-pin, and address-detail
screens to real Google and Zapna contracts. Fixture places, fake geocoding, and
synthetic coordinates are not allowed in the pilot journey.

## Flow

```text
search Google place
→ inspect result on map
→ move or correct pin
→ reverse-geocode suggestion
→ edit structured address fields
→ explicitly confirm
→ save versioned V2-067 address
→ resolve V2-014 serviceability
→ select for cart
```

The customer may also start from current-device location after platform
permission, but the actual device fix must be used and the pin must still be
confirmed. Permission denial has a manual search path.

## Rules

- Generated clients mediate provider-facing server routes and Zapna writes.
- Google suggestions are never persisted as confirmed addresses until the user
  confirms the pin and structured fields.
- The server, not map bounds or client distance, decides serviceability.
- A provider or network failure is explicit and retryable; no fake success.
- Address text, coordinates, provider identifiers, and search input are PII.
- Delivery is the only Phase 1 fulfilment mode; pickup bypass is deferred.

## Deferred

Offline maps, saved-map tiles, route ETA, live rider location, multiple-store
choice, automatic pin acceptance, pickup location selection, and background
location are deferred.

## Acceptance

Agent Device drives the donor-derived Android screens through search, pin move,
address correction, save, in-radius success, and out-of-radius failure. The
accepted address identifier/version must then appear unchanged in the admitted
order and rider task evidence.
