spec_id: V2-015
title: Phase 1 Online Rider Android App
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires the cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-015: Phase 1 Online Rider Android App

## Purpose

`apps/rider-app` is a thin online adapter over V2-028. It helps an individually
authenticated pilot rider claim one packed order, navigate with Google Maps,
collect the exact COD amount, and complete or fail delivery.

## Required Screens And Actions

- MSG91 sign-in and current session.
- Available packed delivery tasks for the sole outlet.
- Atomic self-claim with a visible conflict if another rider wins.
- Claimed task detail with order-bound receiver/address facts and exact COD due.
- Open external Google Maps navigation.
- Record pickup/out-for-delivery.
- Record exact COD collection, then delivered; or record delivery failed with
  an allowlisted reason.
- Resume authoritative task state after refresh/relaunch and poll while active.

The app uses `packages/api-client-ts`; it does not calculate totals, infer
transitions, expose a customer directory, or mark delivery complete without
the server's COD precondition.

## Deferred

Background/live location, route optimization, multiple-stop manifests, push,
offline queues, proof photos/signatures/OTP, barcode scanning, device pairing,
battery telemetry, cash-custody settlement, return-to-store workflows,
dispatcher assignment, and FleetOps are deferred.

## Acceptance

Agent Device proves login, task visibility, concurrent-claim denial, external
navigation handoff, pickup, exact COD collection, delivery, failure, refresh,
and customer/operator status propagation using the same real order.
