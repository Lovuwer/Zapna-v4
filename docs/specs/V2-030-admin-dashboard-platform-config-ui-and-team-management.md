spec_id: V2-030
title: Standalone Platform Admin Dashboard Tombstone
status: Retired for Phase 1
production_readiness: Not applicable
updated_at: 2026-08-10

# V2-030: Standalone Platform Admin Dashboard — Retired

Phase 1 has no `apps/admin-dashboard`, `/admin/*`, or general `/v1/admin/*`
product. Useful pilot operator behavior belongs to V2-013. The sole initial
owner invitation and activation/pause operations belong to V2-074 and may be
performed by private deployment-authority commands.

Existing internal/admin onboarding route code may remain dormant for later but
is not current UI, launch evidence, or a dependency of the pilot. Do not build
platform team management, tenant queues, impersonation, broad configuration,
analytics, approval workflows, or role-design systems during Phase 1.

If a platform-admin product becomes necessary after real pilot operation, it
requires a new accepted current spec with explicit authority and tenant-safety
boundaries.
