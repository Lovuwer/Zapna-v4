# Historical salvage manifest — non-authoritative

This file name is retained only so old links do not silently break.

The former salvage manifest described how an earlier V5 bootstrap considered historical code. **It is not architecture guidance and must not be used to design, review, or implement V5.**

For all current V5 work:

- follow `v5/AGENTS.md`;
- follow current `docs/specs/V5-*` specifications;
- reason from current V5 domain language and current V5 code;
- do not port, preserve, or recreate historical services, persistence, APIs, auth architecture, workers, queues, repositories, adapters, module boundaries, concurrency patterns, or deployment topology merely because they existed before V5;
- when a product behavior is still required, specify and implement that behavior independently in V5.

No CLONE/PORT/REFERENCE/DEFER classification in an older revision of this document is current design authority.
