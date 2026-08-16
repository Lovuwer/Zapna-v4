spec_id: V2-066
title: Phase 1 Safe Primary Product Image
status: Active manual-source gate; autonomous generation deferred
production_readiness: Not self-approved; requires customer catalog evidence
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-066: Phase 1 Safe Primary Product Image

## Phase 1 Rule

Every customer-visible listing has exactly one safe approved primary image.
The pilot operator supplies or selects the image through V2-029. It is scanned,
metadata-stripped, transformed using the existing safe image pipeline, reviewed
when needed, and attached to the approved V2-024 listing. An image cannot change
or invent product identity, quantity, claims, or price.

A listing without an approved image stays hidden. Generic placeholders do not
satisfy image readiness.

## Deferred

Autonomous image search, AI generation/regeneration, model/provider selection,
prompt engineering, confidence thresholds, visual similarity systems, rights
automation, background image-run orchestration, and mass curation are deferred.
Existing dormant implementation may remain, but the real catalog journey must
not depend on it.

## Acceptance

Tests cover unsafe upload rejection, metadata removal, product/listing binding,
replace/review behavior, tenant scope, and the no-image/no-visibility gate. The
golden journey shows the operator-approved image in the customer UI.
