# V2-033 Plan 13 Read API Implementation Progress

Plan 13 implementation is complete and locally verified for slice scope. It
adds safe parse summaries, staged-only signed row pagination, default raw-value
omission, tenant-operator raw authorization, dedicated raw-executor database
authority, public route metadata, production wiring, and bounded audit events.

The implementation reuses the existing V2-033 SQLC safe/raw projections,
V2-004 tenant transaction and audit boundaries, V2-026 capabilities and parser
guards, and V2-050 signed pagination. It does not add a support-case adapter:
support raw access fails closed until V2-026 accepts a parse-run-to-case
contract. It does not regenerate OpenAPI or generated clients; Plan 17 owns
combined generation.

The distinct-role PostgreSQL test uses disposable test infrastructure. Its raw
login is provisioned outside product migrations with only membership in
`zapna_import_parser_raw_executor`, and the test asserts the login is not
superuser, `BYPASSRLS`, `CREATEROLE`, or a member of runtime/maintenance roles.

This is implementation evidence, not Plan 14 approval. Independent Plan 14
review found one confirmed P1: production configuration allowed the shared
pagination secret to be missing or shorter than the read service's 32-byte
minimum when catalog reads were disabled. The existing shared runtime validator
now fails closed whenever the upload runtime will configure the parse reader,
and focused red/green plus affected production tests pass.

A Luna staged-state TOCTOU hypothesis was adjudicated as a non-finding by
Terra: the request linearizes at the successful staged authorization read,
staged rows are immutable, and later requests recheck state and fail closed.
No SQLC, generated output, or manifest change was made. Terra R2, Luna
privacy/RLS R2, and Luna pagination/API R2 found no unresolved P0-P2 findings
and each returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`.
Plans 13-14 are review-clean and Plan 15 may begin. Production readiness remains
blocked pending all Plan 21 prerequisites.
