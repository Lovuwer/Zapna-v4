# V2-014 Plan 06: Google Provider Security, Privacy, And Failure Review

> **For reviewer:** read-only GPT-5.6 Luna `xhigh`. Use Ponytail full, `golang-context`, `golang-security`, `golang-testing`, `golang-observability`, `zapna-pii-scrubber-india`, `zapna-slice-review-verdict`, and `verification-before-completion`.

**Goal:** Independently attack the untrusted provider boundary and prove it cannot decide serviceability, leak sensitive input, amplify quota use, or escape its deadline.

**Evidence path:** `docs/release/production-readiness/v2-014/reviews/05-google-provider/review.md`

- [ ] Review constructor URL/host/redirect/key handling and exact outbound request formation.
- [ ] Exercise malicious query/token/coordinates, response-size/nesting/count/string bombs, invalid UTF-8/JSON/types/numbers, duplicate ambiguity, slow headers/body, cancellation, redirects, 429, and 5xx.
- [ ] Confirm one transport attempt only, bounded `Retry-After`, strict deadline ownership, bounded memory, and safe error classification.
- [ ] Search tests, fixtures, errors, telemetry, and evidence for keys, address text, queries, session tokens, provider references, raw body, or real PII.
- [ ] Confirm provider results are normalized candidates only and no call path reaches `DeliveryDecider`.
- [ ] Record P0–P3 findings with evidence and ownership.
- [ ] Return `APPROVE_SLICE_SCOPE` only with no valid P0–P2; always `BLOCK_NOT_PRODUCTION_READY`.

Valid material findings return to Plan 05 for a hostile failing test, minimum repair, fresh verification, and fresh independent review.
