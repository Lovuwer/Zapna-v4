# Phase 1 Fulfilment Milestone Checklist

> Historical filename retained to avoid broken links. The single-supermarket
> scope was superseded on 2026-08-03 by
> `docs/specs/00-phase1-workflow-map.md` and
> `docs/plans/phase1-execution-program.md`.

## Repository Scope

- [ ] Multiple independent supermarket tenants are supported.
- [ ] Every supermarket owns exactly one outlet and one exclusive service radius.
- [ ] Owner self-registration and protected Zapna activation are complete.
- [ ] Global customer identity/address facts resolve zero or one supermarket.
- [ ] One saved cart exists per customer/supermarket and never mixes stores.
- [ ] Upload -> scan -> parse -> taxonomy-aware map -> review -> apply is connected.
- [ ] Global two-level category IDs are shared; inactive categories remain visible
      but empty and cannot receive new mappings.
- [ ] COD order admission atomically commits order, stock, and capacity.
- [ ] Picker scan, actual-weight record, shortage, bounded substitution, pack,
      handoff, and offline replay are complete.
- [ ] Private FleetOps/VROOM assignment, grouping, route and tracking computation
      is integrated without taking Core authority.
- [ ] Rider route, tracking, POD, COD, failed delivery, return, fallback and
      replay are complete.
- [ ] Operator dashboard reads canonical Core projections for the entire flow.

## Authority Checks

- [ ] No donor runtime owns Zapna identity, customer, catalog, stock, order,
      payment, delivery state, API, or UI.
- [ ] No mobile app or dashboard calls FleetOps directly.
- [ ] All tenant tables use forced RLS and all platform actions use audited
      protected capabilities.
- [ ] Public routes and clients are published once through V2-050.
- [ ] Shared/generated files are changed only in the serialized integration lane.
- [ ] Every completed spec has a registered, hash-valid completion contract.

## Milestone Evidence

- [ ] One retained stack uses one authoritative Core and one Postgres database
      with all migrations and River queue tables.
- [ ] The real-workbook golden journey uses real API handoffs and persisted side
      effects rather than direct database fixture links.
- [ ] `OPERATOR_IMPORT_DASHBOARD_E2E_VERIFIED`
- [ ] `PICKER_ANDROID_E2E_VERIFIED`
- [ ] `RIDER_ANDROID_E2E_VERIFIED`
- [ ] `OPERATOR_WEB_E2E_VERIFIED`
- [ ] `CROSS_APP_JOURNEY_VERIFIED`
- [ ] FleetOps outage fallback and restart/replay produce no duplicate state.
- [ ] Retained-stack receipt is `VERIFIED` and bound to exact source, client,
      image, schema, manifest, and fixture hashes.

## Outside The Milestone

- Customer-app visual design/implementation.
- Multiple outlets per supermarket, chains, overlapping service areas, and
  cross-store worker pools.
- Platform-owner main dashboard UI.
- Live POS/ERP/Tally/Odoo/InvenTree/Enatega backend integration.
- Rider wallet/payout, tips, loyalty, promotions, weight-based repricing,
  automatic financial reconciliation, production deployment, and store
  publication.
