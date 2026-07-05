# Persona Surface Map

Generated from spec titles, worker classifications, and surface keywords on 2026-06-13. Review each spec before final UI routing because this map is an integration index, not a replacement for the spec contract.

This support index does not mark any numbered spec production-ready, authorize engineering start, or override blocked/deferred gates in the shared rewrite contract. The integrator class labels are routing metadata only.

Coverage caveat: V2-064 is included below only as a support-index routing row from its candidate spec title, disabled-by-default status, and primary personas. Treat its merchant QR campaign, preferred-store suggestion, attribution, analytics, abuse, privacy, and app-link surfaces as gated by the owning spec's BLOCKED DECISION rows; this map row does not authorize production enablement or engineering start.

| Spec | Personas / surfaces | Title | Integrator Class |
| --- | --- | --- | --- |
| V2-001 | SRE/Release | V2-001: Repo Infrastructure and Release Engineering Baseline | ready_for_immediate_implementation |
| V2-002 | Integration/ERP future reference | V2-002: Bridge/Core Integration Spine | reserved_no_implementation_until_future_spec |
| V2-003 | Platform/Domain | V2-003: Reservation Saga Production Contract | dependency_or_open_question_gated |
| V2-004 | Operator/Store Staff | V2-004: Storefront API - Base Scaffold | ready_for_immediate_implementation |
| V2-005 | Operator/Store Staff | V2-005: Storefront API Realtime WebSocket Shim | dependency_or_open_question_gated |
| V2-006 | Tenant Owner | V2-006: Onboarding Act 0 - Are You Ready? Preflight | dependency_or_open_question_gated |
| V2-007 | Tenant Owner, SRE/Release | V2-007: First Tenant Internal End-to-End Integration Test Harness | dependency_or_open_question_gated |
| V2-008 | Operator/Store Staff future reference | V2-008: POSNext Fork - Minimum Viable Billing Session | reserved_no_implementation_until_future_spec |
| V2-009 | Operator/Store Staff | V2-009: Store Edge Service - In-Store Hardware Gateway | dependency_or_open_question_gated |
| V2-010 | Customer | V2-010: Customer Expo App Foundation and Commerce Journey | dependency_or_open_question_gated |
| V2-011 | Platform/Domain | V2-011: Notifications Module - MSG91, Twilio, FCM, and Mailgun | dependency_or_open_question_gated |
| V2-012 | Platform/Domain | V2-012: Razorpay Full Integration | dependency_or_open_question_gated |
| V2-013 | Operator/Store Staff | V2-013: Store Operations Console - Routes and Operational States | dependency_or_open_question_gated |
| V2-014 | Platform/Domain | V2-014: MapmyIndia Geocoding, OSRM Routing, Service-Area Zones, and Polygon Editor | dependency_or_open_question_gated |
| V2-015 | Rider | V2-015: Rider Expo App - Location, Assignment, OTP, and Battery-Safe Delivery | dependency_or_open_question_gated |
| V2-016 | Customer, Operator/Store Staff, Picker | V2-016: Picker Expo App - Device Pairing, Picking, Substitution, and Handoff | dependency_or_open_question_gated |
| V2-017 | Tenant Owner | V2-017: Onboarding Acts 1-6 and Reconciliation Gate | dependency_or_open_question_gated |
| V2-018 | Tenant Owner, Operator/Store Staff, Picker | V2-018: Catalog Search and Meilisearch Indexing Contract | ready_for_immediate_implementation |
| V2-019 | Rider | V2-019: 3PL Provider Integration Contract - Mode B | deferred_or_future_scope |
| V2-020 | Platform/Domain | V2-020: Mailgun Email Channel - Deleted and Merged into V2-011 | deleted_or_merged_tombstone |
| V2-021 | Tenant Owner | V2-021: Provisioning Module Graduation | dependency_or_open_question_gated |
| V2-022 | Platform/Domain | V2-022 AI Gateway and Magic List | deferred_or_future_scope |
| V2-023 | Platform/Domain | V2-023: Pilot Launch Readiness Gates | conditionally_ready_but_gated |
| V2-024 | Customer, Tenant Owner, Operator/Store Staff | V2-024: Universal Catalog, Listing, and Inventory Data Model | dependency_or_open_question_gated |
| V2-025 | Tenant Owner, Operator/Store Staff | V2-025: Catalog Ingestion, Moderation, and Dedup Contract | dependency_or_open_question_gated |
| V2-026 | Platform/Domain | V2-026: Auth Step-Up Hardening | ready_for_immediate_implementation |
| V2-027 | Tenant Owner, Rider, Support/DPO/Compliance | V2-027: DPDP Erasure Pipeline and Data Portability | dependency_or_open_question_gated |
| V2-028 | Rider | V2-028: Express Delivery and Scheduled Delivery | dependency_or_open_question_gated |
| V2-029 | Platform/Domain | V2-029: Upload Service | ready_for_immediate_implementation |
| V2-030 | Platform Admin | V2-030: Admin Dashboard, Platform Config UI, and Team Management | ready_for_immediate_implementation |
| V2-031 | Integration/ERP | V2-031: ONDC Seller App / NP-MSN | deferred_or_future_scope |
| V2-032 | Integration/ERP | V2-032: BYO ERP Integration Foundation - External System-of-Record Mode | deferred_or_future_scope |
| V2-033 | Integration/ERP | V2-033: ErpConnector Interface and Tally Read-Only Adapter | dependency_or_open_question_gated |
| V2-034 | Integration/ERP | V2-034: ERP Connector Agent On-Prem | deferred_or_future_scope |
| V2-035 | Operator/Store Staff, Integration/ERP | V2-035 - BYO ERP Gemini Mapping Pipeline | deferred_or_future_scope |
| V2-036 | SRE/Release, Integration/ERP | V2-036: BYO ERP Sync Engine and Reconciliation Report | deferred_or_future_scope |
| V2-037 | Tenant Owner, Integration/ERP | V2-037: BYO-ERP Onboarding Act - Connect Existing ERP | dependency_or_open_question_gated |
| V2-038 | Operator/Store Staff, Rider | V2-038: Post-Delivery Exceptions - Returns, RTO, Failed Delivery, and Refund Compensation | dependency_or_open_question_gated |
| V2-039 | Tenant Owner | V2-039: Pricing Engine, Promotions, Coupons, and Discounts | dependency_or_open_question_gated |
| V2-040 | Support/DPO/Compliance | V2-040: GST Invoicing, B2C Tax Invoice PDF, and IRP E-Invoice Integration | dependency_or_open_question_gated |
| V2-041 | Platform/Domain | V2-041: Localization Data Model - Product Names, Categories, Notifications, and UI Strings | dependency_or_open_question_gated |
| V2-042 | Customer, Support/DPO/Compliance, Integration/ERP | V2-042: Customer Support Integration (Freshdesk) and In-App Ticketing | dependency_or_open_question_gated |
| V2-043 | Tenant Owner, Platform Admin | V2-043: Fraud Detection, Risk Scoring, and Abuse Mitigation | ready_for_immediate_implementation |
| V2-044 | Customer, Tenant Owner, Support/DPO/Compliance | V2-044: Customer Wallet, Loyalty Credits, and Refund-to-Wallet | deferred_or_future_scope |
| V2-045 | Customer, Operator/Store Staff | V2-045: Subscription Orders - Daily Milk, Weekly Basket, Monthly Pantry | deferred_or_future_scope |
| V2-046 | Support/DPO/Compliance | V2-046: Age-Gating, Restricted SKUs, and State-Wise Sale Rules | deferred_or_future_scope |
| V2-047 | Tenant Owner, Operator/Store Staff | V2-047: SKU Velocity Analytics and Operator/Owner Reorder Hints | ready_but_deferred_scope |
| V2-048 | Platform Admin, SRE/Release | V2-048: Feature Flags, Kill Switches, and A/B Experimentation Framework | ready_for_immediate_implementation |
| V2-049 | Tenant Owner, Platform Admin | V2-049: Per-Tenant Cost Guards, Metered Provider Caps, and Quotas | ready_for_immediate_implementation |
| V2-050 | Support/DPO/Compliance, SRE/Release | V2-050: API Versioning Policy, Deprecation Lifecycle, and Mobile-App Long-Tail Support | ready_for_immediate_implementation |
| V2-051 | SRE/Release | V2-051: Outbox Event Schema Registry and Versioning | ready_for_immediate_implementation |
| V2-052 | Platform Admin, Support/DPO/Compliance | V2-052: Audit Log and Data Retention Matrix - Legal-Driven Per-Class TTLs | dependency_or_open_question_gated |
| V2-053 | Customer, Tenant Owner, Support/DPO/Compliance | V2-053: DPDP Section 11 Access Information and Customer Data Export | conditionally_ready_but_gated |
| V2-054 | Tenant Owner, Operator/Store Staff, SRE/Release | V2-054: Multi-Region Disaster Recovery - Mumbai Primary / Hyderabad Warm Standby | deferred_or_future_scope |
| V2-055 | Customer, Support/DPO/Compliance | V2-055: Phone Number Change Flow and Recycled-Number Guard | dependency_or_open_question_gated |
| V2-056 | Customer, Tenant Owner, Operator/Store Staff | V2-056: GST Rate Change Migration, Mid-Saga Rate Pinning, and Catalog Re-Slabbing | dependency_or_open_question_gated |
| V2-057 | Operator/Store Staff, Support/DPO/Compliance | V2-057: Inventory Reconciliation - Physical vs System Counts and Shrinkage Attribution | dependency_or_open_question_gated |
| V2-058 | Customer, Operator/Store Staff, Rider | V2-058: Rider Tipping | deferred_or_future_scope |
| V2-059 | Customer, Tenant Owner, Operator/Store Staff, Picker, Rider | V2-059: Substitution Policy and Cold-Chain SLA | ready_for_review_not_integrator_approved |
| V2-060 | Customer, Tenant Owner, Operator/Store Staff | V2-060: Surge Pricing Engine | deferred_or_future_scope |
| V2-061 | Customer, Tenant Owner, Operator/Store Staff, Support/DPO/Compliance | V2-061: Tenant Data Export and Portability | dependency_or_open_question_gated |
| V2-062 | Tenant Owner, Operator/Store Staff | V2-062: Multi-Outlet Per Tenant - Catalog, Inventory, and Order Routing | deferred_or_future_scope |
| V2-063 | Operator/Store Staff | V2-063: Overnight Prep and Cold Staging | deferred_or_future_scope |
| V2-064 | Customer, Tenant Owner, Operator/Store Staff, Platform Admin | V2-064: Merchant QR Campaign Attribution And Preferred Store Suggestion | dependency_or_open_question_gated |
