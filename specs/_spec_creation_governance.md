# Spec Creation Governance

This file is normative for new active `specs/**` specifications, including
numbered V2 specs using `specs/V2-<NNN>-<slug>.md`. Spec authors and agents
must apply this governance before choosing whether a capability is built
internally, forked from open source, adapted from an open-source package, or
delegated to a vendor reference implementation.

Existing active numbered specs currently run from V2-001 through V2-064. This
governance does not make every numbered spec implementation-ready: deferred,
default-off, legal/commercial-gated, owner-review-gated, release-gated, and
evidence-gated specs remain gated until their own named requirements are met.
Legacy `specs_v2/**`, worker directories, `rewritten_spec.md`,
`readiness.json`, and `docs/specs/**` are provenance-only unless a specific
archived migration task says otherwise.

## OSS/Vendor-First Rule

Before writing a new spec, the author must perform targeted research for the spec's problem area:

- Search for open-source repositories, packages, standards implementations, and vendor reference implementations that already replicate the needed behavior.
- Review candidates before proposing adoption. Public availability, GitHub stars, or package popularity is not production approval.
- If a suitable OSS or vendor reference implementation exists, the spec must prefer use, fork, adapter integration, or build-on-top after license, legal, security, provenance, dependency, vulnerability, data-privacy, and maintenance review.
- If no suitable OSS or vendor reference exists, the spec may require an internal build.
- If an internal build is still better despite suitable candidates, the spec must document the engineering, security, privacy, product, compliance, operational, or ownership reason.

Targeted research is required per spec. Broad one-time web research for every future category is not sufficient evidence for a new spec.

## Decision Record Template

Every new spec must include an `OSS/vendor research and build-vs-fork decision` section using this structure:

| Field | Required content |
|---|---|
| Problem area | The concrete behavior, protocol, workflow, UI pattern, data model, or integration being evaluated. |
| Searched repositories/packages/vendors | Search terms, ecosystems, registries, vendor docs, GitHub organizations, package managers, and date searched. |
| Candidates | For each candidate: URL, license, stars/activity if available, last release or commit, language/runtime, security posture, maintenance status, and data/privacy posture. |
| Fork/adapt/build decision | One of: use as dependency, fork, adapt behind wrapper, vendor reference implementation, build internally, or defer. |
| Reason for rejecting candidates | Specific mismatch, risk, missing behavior, license issue, security issue, maintenance issue, privacy issue, operational issue, or product ownership concern. |
| License/legal/security approval | Required approval evidence or named remaining human gate before implementation or production use. |
| Provenance/dependency/SBOM scan requirements | Required source provenance evidence, lockfile/dependency review, SBOM generation, vulnerability scan, malware/advisory scan, and license-policy result. |
| Abstraction boundary/wrapper requirement | Interface, adapter, wrapper, or anti-corruption layer that prevents direct coupling to the candidate and preserves replacement options. |
| Rollback/replace plan | How the implementation can be disabled, rolled back, migrated, or replaced if the dependency/fork/vendor path fails. |
| Test fixture/adaptation plan | Fixtures, golden tests, contract tests, conformance tests, migration tests, and upstream-behavior preservation tests needed for adaptation. |
| Owner approval evidence | Product/domain owner, engineering owner, security owner, privacy owner, legal/compliance owner, and SRE/release approval evidence required by risk. |

## Review Requirements

A candidate is suitable only when all applicable review gates are explicit:

- License/legal: license family, obligations, NOTICE/COPYRIGHT handling, attribution, redistribution constraints, copyleft/network-copyleft risk, patent clauses, trademark constraints, and compatibility with Zapna distribution and deployment.
- Security: known advisories, open vulnerability posture, security policy, maintainer response pattern, dependency tree, install scripts/build steps, privileged code paths, secrets handling, and sandboxing needs.
- Provenance: official upstream URL, release artifact integrity where available, package registry identity, maintainer identity signals, fork lineage, vendored code origin, and reproducible source reference.
- Dependency/SBOM: direct and transitive dependency inventory, SBOM generation, lockfile capture, scanner output, suppressions with expiry, and release artifact linkage.
- Data/privacy: data processed by the candidate, telemetry/network behavior, personal data exposure, retention behavior, subprocessor/vendor status, data residency implications, and opt-out or disable controls.
- Maintenance: release cadence, last commit/release, open issue/PR health, bus factor signals, compatibility with required runtime, migration path, and replaceability.

Fork/adapt/build decisions must remain reversible. Specs must define an explicit wrapper or interface boundary for any third-party or forked behavior unless the candidate is a build-time-only tool with no runtime/product coupling.

## Internal Build Rule

Internal build is allowed when:

- no suitable OSS/vendor implementation exists;
- candidates fail license, security, privacy, provenance, maintenance, runtime, data ownership, or product-fit review;
- the owned implementation materially improves safety, auditability, operability, compliance, tenant isolation, or replaceability;
- or the cost of adapting a candidate exceeds the cost and risk of an internal implementation.

When internal build is chosen over viable candidates, the spec must document the reason in the decision record.

## Over-Engineering Boundary

Over-engineering is acceptable and preferred when it improves long-term maintainability and production safety. In specs, this means explicit interfaces, testable boundaries, auditability, monitoring, rollback controls, migration paths, dependency isolation, fixture coverage, and replaceability.

Over-engineering does not mean uncontrolled scope creep, speculative product behavior, unbounded abstraction, premature platform commitments, or extra user-facing features without acceptance criteria.

## Minimum Definition of Done for New Specs

A new spec is not implementation-ready until:

- the `OSS/vendor research and build-vs-fork decision` section is complete;
- the decision is tied to concrete owner approvals or named remaining human gates;
- fork/adapt/use paths include license, legal, security, provenance, dependency, SBOM, vulnerability, data-privacy, and maintenance review requirements;
- internal build decisions over viable candidates include an explicit reason;
- abstraction, rollback/replace, and test fixture plans are specified;
- and the spec's acceptance criteria require the selected path to pass the defined review gates before production use.
