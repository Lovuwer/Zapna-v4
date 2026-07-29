import assert from "node:assert/strict";
import { createHash, generateKeyPairSync, sign } from "node:crypto";
import { spawnSync } from "node:child_process";
import { chmod, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { test } from "node:test";
import { tmpdir } from "node:os";
import { canonicalJSONString } from "../../tools/gate-runner/src/trusted-evidence.mjs";

const readiness = await import("./production-readiness-gate.ts");
const evidence = await import("./production-readiness-evidence.ts");
const pack = await import("./production-readiness-pack.ts");
const reviewAuthority = await import("./v2-029-independent-review.ts");

const EMPTY_DIRTY_PATHS_HASH = "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855";
const EMPTY_DIRTY_TREE_HASH = "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855";
const DIRTY_PATHS_HASH_ONE = "sha256:85bd03ff5da7452c77290c1a2656c57bcf822dc3fd260b20c4b35f68d9529343";
const DIRTY_TREE_HASH_ONE = "sha256:1c1dca3d444bc74e7455cbb12f0b14c0387aa6afdddb79970c01a9f3c8f86a35";
const DIRTY_TREE_HASH_TWO = "sha256:90afd807c4f2bca6c6d54cc70ee2191eea7fe5b33f47df9bf4eb75ea35f4bb1c";
const V2_004_TEST_ROLLBACK_CONTROLS = [
  "api.route_registration.enabled_operation_ids",
  "api.generated_client.publication_state",
  "api.openapi.exposure_policy",
  "api.rate_limit_policy_version",
  "api.webhook_dispatch_enabled.razorpay",
];

test("V2-029 immutable pack is deterministic and records complete rename/delete/add identities", async () => {
  const fixture = await v2029GitFixture();
  const first = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const second = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));

  assert.deepEqual(first, second);
  assert.equal(first.ledger.target_sha, fixture.targetSha);
  assert.equal(first.ledger.base_sha, fixture.targetSha);
  assert.equal(first.ledger.reviewed_implementation_sha, fixture.reviewedSha);
  assert.deepEqual(first.ledger.manifest.map((entry) => entry.status), ["A", "D", "A", "R100"]);
  const rename = first.ledger.manifest.find((entry) => entry.status === "R100");
  assert.equal(rename.old_path, "old-name.txt");
  assert.equal(rename.new_path, "new-name.txt");
  assert.match(rename.old.sha256, /^sha256:[a-f0-9]{64}$/);
  assert.equal(rename.old.sha256, rename.new.sha256);
  assert.match(first.packet.ledger_sha256, /^sha256:[a-f0-9]{64}$/);
  assert.equal((await pack.verifyV2029ImmutableArtifacts(v2029PackOptions(fixture), first)).ok, true);
});

test("V2-029 immutable pack rejects injected command evidence without an exact committed S0 source", async () => {
  const fixture = await v2029GitFixture({ commitEvidenceSource: false });
  await assert.rejects(
    pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture)),
    /committed.*verification|evidence source|exact S0/i,
  );
});

test("V2-029 immutable pack rejects divergent target and dishonest base", async () => {
  const fixture = await v2029GitFixture();
  const divergent = v2029Git(fixture.root, ["checkout", "--orphan", "other"]);
  assert.equal(divergent.status, 0);
  await writeFixture(fixture.root, "other.txt", "other\n");
  v2029Git(fixture.root, ["add", "other.txt"]);
  v2029Git(fixture.root, ["commit", "-m", "other"]);
  const otherSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();
  v2029Git(fixture.root, ["checkout", fixture.reviewedSha]);

  await assert.rejects(
    pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture, { targetSha: otherSha, baseSha: otherSha })),
    /ancestor|merge base/i,
  );
  await assert.rejects(
    pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture, { baseSha: fixture.reviewedSha })),
    /base.*target|merge base/i,
  );
});

test("V2-029 immutable pack verifier rejects omitted and stale manifest entries", async () => {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const omitted = structuredClone(artifacts);
  omitted.ledger.manifest.pop();
  const stale = structuredClone(artifacts);
  stale.ledger.reviewed_implementation_sha = fixture.targetSha;

  assert.equal((await pack.verifyV2029ImmutableArtifacts(v2029PackOptions(fixture), omitted)).ok, false);
  assert.equal((await pack.verifyV2029ImmutableArtifacts(v2029PackOptions(fixture), stale)).ok, false);
});

test("V2-029 atomic pack publishes only the packet and ledger and leaves neither on staging failure", async () => {
  const fixture = await v2029GitFixture();
  const out = "artifacts/v2-029/packet.json";
  const ledgerOut = "artifacts/v2-029/ledger.json";
  await pack.writeV2029ImmutablePack(v2029PackOptions(fixture, { out, ledgerOut }));
  assert.deepEqual(v2029StatusPaths(fixture.root), [out, ledgerOut].sort());

  const blockedFixture = await v2029GitFixture();
  await writeFixture(blockedFixture.root, "blocked-parent", "not a directory\n");
  v2029Git(blockedFixture.root, ["add", "blocked-parent"]);
  v2029Git(blockedFixture.root, ["commit", "-m", "block parent"]);
  const blockedReviewedSha = v2029Git(blockedFixture.root, ["rev-parse", "HEAD"]).stdout.trim();
  await assert.rejects(pack.writeV2029ImmutablePack(v2029PackOptions(blockedFixture, {
    reviewedSha: blockedReviewedSha,
    out,
    ledgerOut: "blocked-parent/ledger.json",
  })));
  assert.equal(v2029StatusPaths(blockedFixture.root).includes(out), false);
});

test("V2-029 atomic pack never overwrites or deletes pre-existing output bytes", async () => {
  const fixture = await v2029GitFixture();
  const out = "artifacts/v2-029/existing-packet.json";
  const ledgerOut = "artifacts/v2-029/existing-ledger.json";
  await writeFixture(fixture.root, out, "original packet bytes\n");
  await writeFixture(fixture.root, ledgerOut, "original ledger bytes\n");
  await assert.rejects(
    pack.writeV2029ImmutablePack(v2029PackOptions(fixture, { out, ledgerOut })),
    /refuses to overwrite|pre-existing output/i,
  );
  assert.equal(await readFile(join(fixture.root, out), "utf8"), "original packet bytes\n");
  assert.equal(await readFile(join(fixture.root, ledgerOut), "utf8"), "original ledger bytes\n");
});

test("V2-029 atomic pack rejects incomplete reads and safely recovers an exact crash orphan", async () => {
  const fixture = await v2029GitFixture();
  const out = "artifacts/v2-029/crash-packet.json";
  const ledgerOut = "artifacts/v2-029/crash-ledger.json";
  await assert.rejects(
    pack.writeV2029ImmutablePack({ ...v2029PackOptions(fixture, { out, ledgerOut }), simulateCrashAfterFirstPublish: true }),
    /simulated process crash/i,
  );
  await assert.rejects(pack.loadV2029ImmutablePair({ root: fixture.root, out, ledgerOut }), /pair is incomplete/i);
  const recovered = await pack.writeV2029ImmutablePack(v2029PackOptions(fixture, { out, ledgerOut }));
  assert.equal(recovered.packet.generation_id, recovered.ledger.generation_id);
  const loaded = await pack.loadV2029ImmutablePair({ root: fixture.root, out, ledgerOut });
  assert.equal(loaded.packet.generation_id, loaded.ledger.generation_id);
});

test("V2-029 atomic pack preserves and rejects arbitrary malformed or wrong-generation one-sided files", async () => {
  for (const kind of ["arbitrary", "malformed", "wrong-generation"]) {
    const fixture = await v2029GitFixture();
    const out = `artifacts/v2-029/${kind}-packet.json`;
    const ledgerOut = `artifacts/v2-029/${kind}-ledger.json`;
    let bytes = kind === "arbitrary" ? "operator-owned bytes\n" : "{ malformed json\n";
    if (kind === "wrong-generation") {
      const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
      bytes = `${JSON.stringify({ ...artifacts.packet, generation_id: `sha256:${"f".repeat(64)}` }, null, 2)}\n`;
    }
    await writeFixture(fixture.root, out, bytes);

    await assert.rejects(
      pack.writeV2029ImmutablePack(v2029PackOptions(fixture, { out, ledgerOut })),
      /arbitrary pre-existing|not the exact recoverable generated artifact/i,
    );
    assert.equal(await readFile(join(fixture.root, out), "utf8"), bytes);
    await assert.rejects(readFile(join(fixture.root, ledgerOut), "utf8"), /ENOENT/);
  }
});

test("V2-029 pre-review binds the independently verified immutable pair", async () => {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const preReview = await readiness.evaluateV2029PreReview({
    root: fixture.root,
    packet: artifacts.packet,
    ledger: artifacts.ledger,
  });

  assert.equal(preReview.status, "pass");
  assert.equal(preReview.target_sha, fixture.targetSha);
  assert.equal(preReview.reviewed_implementation_sha, fixture.reviewedSha);
  assert.equal(preReview.packet_sha256, pack.sha256CanonicalJson(artifacts.packet));
  assert.equal(preReview.ledger_sha256, pack.sha256CanonicalJson(artifacts.ledger));
});

test("V2-029 pre-review fails closed on missing, failed, or stale command evidence", async () => {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const missing = structuredClone(artifacts);
  missing.ledger.verification_commands.pop();
  const failed = structuredClone(artifacts);
  failed.ledger.verification_commands[0].exit_code = 1;
  const stale = structuredClone(artifacts);
  stale.ledger.verification_commands[0].reviewed_implementation_sha = fixture.targetSha;

  await assert.rejects(readiness.evaluateV2029PreReview({ root: fixture.root, ...missing }), /missing.*command/i);
  await assert.rejects(readiness.evaluateV2029PreReview({ root: fixture.root, ...failed }), /exit_code|failed/i);
  await assert.rejects(readiness.evaluateV2029PreReview({ root: fixture.root, ...stale }), /stale|reviewed/i);
});

test("V2-029 final evaluation requires an exact verdict binding", async () => {
  const fixture = await v2029FinalFixture();
  const { artifacts, preReview, verdict, pairSha, trustedReviewAttestation, trustedReviewMetadata } = fixture;
  const evaluation = await readiness.evaluateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict, evaluationHeadSha: pairSha, trustedReviewAttestation, trustedReviewMetadata });
  assert.equal(evaluation.status, "pass");
  assert.equal(evaluation.verdict, "APPROVE_PRODUCTION_READY");

  const staleVerdict = { ...verdict, packet_sha256: `sha256:${"0".repeat(64)}` };
  await assert.rejects(
    readiness.evaluateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict: staleVerdict, evaluationHeadSha: pairSha, trustedReviewAttestation, trustedReviewMetadata }),
    /verdict.*packet|binding/i,
  );
});

test("V2-029 final evaluation cannot bypass the S1 review-artifact commit", async () => {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const preReview = await readiness.evaluateV2029PreReview({ root: fixture.root, ...artifacts });
  const verdict = v2029Verdict(artifacts, preReview);
  await assert.rejects(
    readiness.evaluateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict }),
    /S1|review-artifact/i,
  );
});

test("V2-029 final evaluation rejects a self-approved review template even when verdict JSON points at it", async () => {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const preReview = await readiness.evaluateV2029PreReview({ root: fixture.root, ...artifacts });
  const weakReview = v2029IndependentReview(artifacts, preReview, { reviewerSubject: "github-user:101:implementation-owner", implementationOwnerSubject: "github-user:101:implementation-owner" });
  const trustedAttestation = v2029TrustedReviewAttestation(artifacts, weakReview, { reviewerSubject: "github-user:101:implementation-owner", implementationOwnerSubject: "github-user:101:implementation-owner" });
  const trustedMetadata = v2029TrustedReviewMetadata(artifacts, trustedAttestation);
  const verdict = v2029Verdict(artifacts, preReview, weakReview, trustedAttestation, trustedMetadata);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/reviewer-packet.md", artifacts.packet);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/verification-commands.json", artifacts.ledger);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/pre-review-output.json", preReview);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/production-readiness-verdict.json", verdict);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/independent-review.md", weakReview);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/plan-09-verification.md", v2029Plan09S1Evidence(artifacts, preReview, verdict, weakReview, trustedAttestation, trustedMetadata));
  v2029Git(fixture.root, ["add", "docs/release/production-readiness/v2-029"]);
  v2029Git(fixture.root, ["commit", "-m", "weak review artifacts"]);
  const reviewSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();

  await assert.rejects(
    readiness.evaluateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict, evaluationHeadSha: reviewSha, trustedReviewAttestation: trustedAttestation, trustedReviewMetadata: trustedMetadata }),
    /independent review|substantive|binding|self-approved|trusted external/i,
  );
});

test("V2-029 final validation proves T0-S0-S1-S2 and rejects non-allowlisted deltas", async () => {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/reviewer-packet.md", artifacts.packet);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/verification-commands.json", artifacts.ledger);
  const preReview = await readiness.evaluateV2029PreReview({ root: fixture.root, ...artifacts });
  const independentReview = v2029IndependentReview(artifacts, preReview);
  const trustedAttestation = v2029TrustedReviewAttestation(artifacts, independentReview);
  const trustedMetadata = v2029TrustedReviewMetadata(artifacts, trustedAttestation);
  const verdict = v2029Verdict(artifacts, preReview, independentReview, trustedAttestation, trustedMetadata);
  const s1Evidence = v2029Plan09S1Evidence(artifacts, preReview, verdict, independentReview, trustedAttestation, trustedMetadata);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/pre-review-output.json", preReview);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/production-readiness-verdict.json", verdict);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/independent-review.md", independentReview);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/plan-09-verification.md", s1Evidence);
  v2029Git(fixture.root, ["add", "docs/release/production-readiness/v2-029"]);
  v2029Git(fixture.root, ["commit", "-m", "review artifacts"]);
  const reviewSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();

  const evaluation = await readiness.evaluateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict, evaluationHeadSha: reviewSha, trustedReviewAttestation: trustedAttestation, trustedReviewMetadata: trustedMetadata });
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/final-gate-evaluation.json", evaluation);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/plan-09-verification.md", v2029Plan09Evidence(s1Evidence, artifacts, preReview, verdict, evaluation, reviewSha));
  v2029Git(fixture.root, ["add", "docs/release/production-readiness/v2-029"]);
  v2029Git(fixture.root, ["commit", "-m", "evaluation"]);
  const resultSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();

  const validation = await readiness.validateV2029Final({
    root: fixture.root, ...artifacts, preReview, verdict, evaluation,
    pairSha: reviewSha, resultSha,
    eventBaseSha: fixture.targetSha,
    configuredTargetTipSha: fixture.targetSha,
    trustedReviewAttestation: trustedAttestation,
    trustedReviewMetadata: trustedMetadata,
  });
  assert.equal(validation.status, "pass");
  assert.equal(validation.result_sha, resultSha);

  v2029Git(fixture.root, ["checkout", "-b", "bad-result", reviewSha]);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/final-gate-evaluation.json", evaluation);
  await writeFixture(fixture.root, "services/core/unauthorized.go", "package core\n");
  v2029Git(fixture.root, ["add", "."]);
  v2029Git(fixture.root, ["commit", "-m", "unauthorized result delta"]);
  const badResultSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();
  await assert.rejects(
    readiness.validateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict, evaluation, pairSha: reviewSha, resultSha: badResultSha, eventBaseSha: fixture.targetSha, configuredTargetTipSha: fixture.targetSha, trustedReviewAttestation: trustedAttestation, trustedReviewMetadata: trustedMetadata }),
    /allowlist|delta/i,
  );
});

test("V2-029 final validation rejects a configured target that advanced beyond frozen T0", async () => {
  const fixture = await v2029FinalFixture();
  v2029Git(fixture.root, ["checkout", "-b", "advanced-target", fixture.validationOptions.ledger.target_sha]);
  await writeFixture(fixture.root, "target-advanced.txt", "new target tip\n");
  v2029Git(fixture.root, ["add", "target-advanced.txt"]);
  v2029Git(fixture.root, ["commit", "-m", "advance target"]);
  const advancedTargetSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();

  await assert.rejects(
    readiness.validateV2029Final({
      ...fixture.validationOptions,
      eventBaseSha: fixture.validationOptions.ledger.target_sha,
      configuredTargetTipSha: advancedTargetSha,
    }),
    /configured.*target.*tip|target.*drift/i,
  );
});

test("V2-029 final validation rejects missing committed evaluation and wholesale Plan09 rewrites", async () => {
  const fixture = await v2029FinalFixture();
  const { root, pairSha, evaluation, packet, ledger, preReview, verdict } = fixture.validationOptions;
  v2029Git(root, ["checkout", "-b", "missing-evaluation", pairSha]);
  await writeFixture(root, "docs/release/production-readiness/v2-029/plan-09-verification.md", "# Plan 09\n\nClaimed without evaluation.\n");
  v2029Git(root, ["add", "docs/release/production-readiness/v2-029/plan-09-verification.md"]);
  v2029Git(root, ["commit", "-m", "missing evaluation"]);
  const missingEvaluationSha = v2029Git(root, ["rev-parse", "HEAD"]).stdout.trim();
  await assert.rejects(
    readiness.validateV2029Final({ ...fixture.validationOptions, resultSha: missingEvaluationSha }),
    /commit final-gate-evaluation|missing.*evaluation/i,
  );

  v2029Git(root, ["checkout", "-b", "missing-plan09-evidence", pairSha]);
  await writeJson(root, "docs/release/production-readiness/v2-029/final-gate-evaluation.json", evaluation);
  v2029Git(root, ["add", "docs/release/production-readiness/v2-029/final-gate-evaluation.json"]);
  v2029Git(root, ["commit", "-m", "missing Plan09 evidence"]);
  const missingPlan09Sha = v2029Git(root, ["rev-parse", "HEAD"]).stdout.trim();
  await assert.rejects(
    readiness.validateV2029Final({ ...fixture.validationOptions, resultSha: missingPlan09Sha }),
    /substantive plan-09 verification evidence|required final evaluation section/i,
  );

  v2029Git(root, ["checkout", "-b", "wholesale-plan09", pairSha]);
  await writeJson(root, "docs/release/production-readiness/v2-029/final-gate-evaluation.json", evaluation);
  const s1Evidence = v2029Git(root, ["show", `${pairSha}:docs/release/production-readiness/v2-029/plan-09-verification.md`]).stdout;
  await writeFixture(root, "docs/release/production-readiness/v2-029/plan-09-verification.md", v2029Plan09Evidence(s1Evidence, { packet, ledger }, preReview, verdict, evaluation, pairSha));
  await writeFixture(root, "docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md", "# wholesale replacement\n- [x] everything\n");
  v2029Git(root, ["add", "docs/release/production-readiness/v2-029/final-gate-evaluation.json", "docs/release/production-readiness/v2-029/plan-09-verification.md", "docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md"]);
  v2029Git(root, ["commit", "-m", "wholesale Plan09 rewrite"]);
  const wholesaleSha = v2029Git(root, ["rev-parse", "HEAD"]).stdout.trim();
  await assert.rejects(
    readiness.validateV2029Final({ ...fixture.validationOptions, resultSha: wholesaleSha }),
    /checkbox-only|semantic transition/i,
  );
});

test("V2-029 workflow retains exact-head final validation artifact", async () => {
  const workflow = await readFile(join(process.cwd(), ".github/workflows/repo-baseline.yml"), "utf8");
  assert.match(workflow, /v2-029-final-validation/);
  assert.match(workflow, /--phase final --mode validate/);
  assert.match(workflow, /v2-029-final-gate-validation-\$\{\{ github\.sha \}\}/);
  assert.match(workflow, /gh run download/);
  assert.match(workflow, /--s2-validation/);
  assert.match(workflow, /git fetch --no-tags --force origin/);
  assert.match(workflow, /refs\/remotes\/v2-029-target\/current/);
  assert.match(workflow, /--configured-target-tip-sha/);
  assert.match(workflow, /retention-days:\s*30/);
});

test("V2-029 independent-review producer derives distinct subjects from protected GitHub API provenance", () => {
  const fixture = v2029GithubAuthorityFixture();
  const produced = reviewAuthority.createV2029IndependentReviewAuthority(fixture);

  assert.equal(produced.attestation.reviewer_subject, "github-user:202:independent-reviewer");
  assert.equal(produced.attestation.implementation_owner_subject, "github-user:101:implementation-owner");
  assert.equal(produced.attestation.pull_request_number, 3);
  assert.equal(produced.attestation.review_id, 8080);
  assert.equal(produced.attestation.protected_environment, "v2-029-independent-review");
  assert.equal(produced.apiMetadata.review.author.id, 202);
  assert.equal(produced.apiMetadata.pull_request.author.id, 101);
  assert.equal(produced.apiMetadata.workflow.path, ".github/workflows/v2-029-independent-review.yml");
  assert.match(produced.independentReview, /^APPROVE_PRODUCTION_READY\r?\n/);
});

test("V2-029 independent-review producer rejects self-authored, actor-mismatched, and unprotected provenance", () => {
  const selfAuthored = v2029GithubAuthorityFixture();
  selfAuthored.pullRequest.user = structuredClone(selfAuthored.review.user);
  assert.throws(() => reviewAuthority.createV2029IndependentReviewAuthority(selfAuthored), /independent|implementation owner|distinct/i);

  const actorMismatch = v2029GithubAuthorityFixture();
  actorMismatch.actor = { login: "different-actor", id: 303 };
  assert.throws(() => reviewAuthority.createV2029IndependentReviewAuthority(actorMismatch), /actor|reviewer/i);

  const unprotected = v2029GithubAuthorityFixture();
  unprotected.environment.protection_rules = [];
  assert.throws(() => reviewAuthority.createV2029IndependentReviewAuthority(unprotected), /protected environment|required reviewer/i);
});

test("V2-029 independent-review consumer re-verifies exact API run and artifact identity", () => {
  const fixture = v2029GithubAuthorityFixture();
  const produced = reviewAuthority.createV2029IndependentReviewAuthority(fixture);
  const verified = reviewAuthority.verifyV2029IndependentReviewAuthority({
    ...fixture,
    ...produced,
    workflowRun: {
      id: 9001,
      head_sha: fixture.workflow.sha,
      path: ".github/workflows/v2-029-independent-review.yml",
      event: "workflow_dispatch",
      run_attempt: 2,
      conclusion: "success",
    },
    artifact: {
      id: 7001,
      name: `v2-029-independent-review-${fixture.pullRequest.head.sha}`,
      expired: false,
      workflow_run: { id: 9001 },
    },
    trustedWorkflow: fixture.trustedWorkflow,
  });

  assert.equal(verified.review_artifact_id, "7001");
  assert.equal(verified.producer_api_metadata.review.author.id, 202);
  assert.equal(verified.producer_api_metadata.pull_request.author.id, 101);
  assert.equal(verified.attestation_sha256, pack.sha256CanonicalJson(produced.attestation));

  const forged = structuredClone(fixture);
  forged.review.user = { login: "forged-reviewer", id: 404 };
  assert.throws(() => reviewAuthority.verifyV2029IndependentReviewAuthority({
    ...forged,
    ...produced,
    workflowRun: { id: 9001, head_sha: fixture.workflow.sha, path: ".github/workflows/v2-029-independent-review.yml", event: "workflow_dispatch", run_attempt: 2, conclusion: "success" },
    artifact: { id: 7001, name: `v2-029-independent-review-${fixture.pullRequest.head.sha}`, expired: false, workflow_run: { id: 9001 } },
    trustedWorkflow: fixture.trustedWorkflow,
  }), /API metadata|reviewer|identity|actor|mismatch/i);
});

test("V2-029 independent-review authority rejects branch-selected and modified producer definitions", () => {
  const branchSelected = v2029GithubAuthorityFixture();
  branchSelected.workflow.ref = "Lovuwer/Zapna-v4/.github/workflows/v2-029-independent-review.yml@refs/heads/feature-branch";
  assert.throws(() => reviewAuthority.createV2029IndependentReviewAuthority(branchSelected), /default branch|workflow ref|refs\/heads\/main|provenance/i);

  const fixture = v2029GithubAuthorityFixture();
  const produced = reviewAuthority.createV2029IndependentReviewAuthority(fixture);
  const modifiedBlob = structuredClone(fixture.trustedWorkflow);
  modifiedBlob.blob_oid = "e".repeat(40);
  assert.throws(() => reviewAuthority.verifyV2029IndependentReviewAuthority({
    ...fixture,
    ...produced,
    trustedWorkflow: modifiedBlob,
    workflowRun: { id: 9001, head_sha: fixture.workflow.sha, path: ".github/workflows/v2-029-independent-review.yml", event: "workflow_dispatch", run_attempt: 2, conclusion: "success" },
    artifact: { id: 7001, name: `v2-029-independent-review-${fixture.pullRequest.head.sha}`, expired: false, workflow_run: { id: 9001 } },
  }), /blob|producer definition|trusted workflow/i);
});

test("V2-029 protected producer and documented final commands require external authority artifacts", async () => {
  const producer = await readFile(join(process.cwd(), ".github/workflows/v2-029-independent-review.yml"), "utf8");
  const baseline = await readFile(join(process.cwd(), ".github/workflows/repo-baseline.yml"), "utf8");
  const plan00 = await readFile(join(process.cwd(), "docs/plans/V2-029/V2-029-00-plan-index.md"), "utf8");
  const plan09 = await readFile(join(process.cwd(), "docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md"), "utf8");

  assert.match(producer, /environment:\s*v2-029-independent-review/);
  assert.match(producer, /scripts\/repo\/v2-029-independent-review\.ts produce/);
  assert.match(producer, /actions\/attest-build-provenance@[0-9a-f]{40}/);
  assert.match(producer, /name:\s*v2-029-independent-review-\$\{\{ steps\.authority\.outputs\.reviewed_sha \}\}/);
  assert.match(baseline, /scripts\/repo\/v2-029-independent-review\.ts verify/);
  assert.match(baseline, /--signer-workflow\s+"Lovuwer\/Zapna-v4\/\.github\/workflows\/v2-029-independent-review\.yml"/);
  assert.match(baseline, /--source-ref\s+"refs\/heads\/main"/);
  assert.match(baseline, /--signer-digest\s+"\$trusted_workflow_sha"/);
  assert.match(baseline, /--source-digest\s+"\$trusted_workflow_sha"/);
  assert.match(baseline, /--deny-self-hosted-runners/);
  assert.match(baseline, /git rev-parse "\$trusted_workflow_sha:\.github\/workflows\/v2-029-independent-review\.yml"/);
  assert.doesNotMatch(baseline, /reviewer_subject:a\.reviewer_subject/);
  assert.match(plan09, /--phase final --mode evaluate[^\n]*--trusted-attestation\s+[^\n]+--trusted-attestation-metadata\s+/);
  assert.match(plan09, /--phase final --mode validate[^\n]*--trusted-attestation\s+[^\n]+--trusted-attestation-metadata\s+/);
  assert.match(plan00, /Plan 09 is the sole authority for independent review[\s\S]*final evaluate\/validate commands/i);
  assert.doesNotMatch(plan00, /--phase final --mode (?:evaluate|validate)/);
  assert.match(plan09, /must first land unchanged on the trusted `main` default branch/i);
  assert.match(plan09, /current V2-029 PR remains draft/i);
  assert.match(plan09, /gh run download \$reviewRunId --name \$artifactName/);
  assert.match(plan09, /gh api "repos\/\$repository\/pulls\/\$prNumber\/reviews\/\$reviewId"/);
  assert.match(plan09, /v2-029-independent-review\.ts verify[^\n]*--trusted-workflow-blob-oid/);
});

test("V2-029 documented final evaluate arguments execute with external authority artifacts", async () => {
  const fixture = await v2029FinalFixture();
  v2029Git(fixture.root, ["checkout", "--detach", fixture.pairSha]);
  await writeJson(fixture.root, ".external/trusted-review-attestation.json", fixture.trustedReviewAttestation);
  await writeJson(fixture.root, ".external/trusted-review-metadata.json", fixture.trustedReviewMetadata);
  const cli = spawnSync(process.execPath, [
    "--experimental-strip-types",
    join(process.cwd(), "scripts/repo/production-readiness-gate.ts"),
    "--spec", "V2-029", "--phase", "final", "--mode", "evaluate",
    "--trusted-attestation", ".external/trusted-review-attestation.json",
    "--trusted-attestation-metadata", ".external/trusted-review-metadata.json",
    "--packet", "docs/release/production-readiness/v2-029/reviewer-packet.md",
    "--out", ".external/final-gate-evaluation.json", "--report", "json",
  ], { cwd: fixture.root, encoding: "utf8" });

  assert.equal(cli.status, 0, `${cli.stdout}\n${cli.stderr}`);
  const evaluation = JSON.parse(await readFile(join(fixture.root, ".external/final-gate-evaluation.json"), "utf8"));
  assert.equal(evaluation.mode, "evaluate");
  assert.equal(evaluation.evaluation_head_sha, fixture.pairSha);
});

test("V2-029 S3 validation verifies immutable S2 proof and status-only delta", async () => {
  const fixture = await v2029FinalFixture();
  const s2Validation = await readiness.validateV2029Final(fixture.validationOptions);
  const s2CommandMetadata = v2029S2CommandMetadata(fixture.resultSha, s2Validation.target_sha);
  const indexPath = "docs/plans/V2-029/V2-029-00-plan-index.md";
  const index = await readFile(join(fixture.root, indexPath), "utf8");
  await writeFixture(fixture.root, indexPath, index
    .replace("- [ ] V2-029 production ready", "- [x] V2-029 production ready")
    .concat(`- S2 validation artifact: v2-029-final-gate-validation-${fixture.resultSha}\n`));
  v2029Git(fixture.root, ["add", indexPath]);
  v2029Git(fixture.root, ["commit", "-m", "confirm production status"]);
  const statusSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();

  const statusValidation = await readiness.validateV2029StatusConfirmation({
    ...fixture.validationOptions,
    s2Validation,
    s2CommandMetadata,
    statusSha,
  });
  assert.equal(statusValidation.status, "pass");
  assert.equal(statusValidation.s2_validation_sha256, pack.sha256CanonicalJson(s2Validation));
  await assert.rejects(
    readiness.validateV2029StatusConfirmation({
      ...fixture.validationOptions,
      s2Validation,
      s2CommandMetadata: { ...s2CommandMetadata, exit_code: 1 },
      statusSha,
    }),
    /command.*metadata|exit/i,
  );

  await writeFixture(fixture.root, "unexpected.txt", "not status-only\n");
  v2029Git(fixture.root, ["add", "unexpected.txt"]);
  v2029Git(fixture.root, ["commit", "-m", "bad S3 delta"]);
  const badStatusSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();
  await assert.rejects(
    readiness.validateV2029StatusConfirmation({ ...fixture.validationOptions, s2Validation, s2CommandMetadata, statusSha: badStatusSha }),
    /S2.*S3|status.*delta/i,
  );
});

test("production readiness blocks unresolved reviewer findings", () => {
  const result = readiness.evaluateProductionReadiness({
    reviews: [
      { reviewer: "lead", verdict: "APPROVE_PRODUCTION_READY", blockers: [] },
      { reviewer: "security", verdict: "BLOCK_NOT_PRODUCTION_READY", blockers: ["CODEOWNERS unresolved"] },
    ],
    requiredReviewers: ["lead", "security"],
  });

  assert.equal(result.verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.equal(result.blockers.includes("security: CODEOWNERS unresolved"), true);
});

test("production readiness blockers are blocking checks, not report-only checks", () => {
  const checks = readiness.buildProductionReadinessChecks({
    verdict: "BLOCK_NOT_PRODUCTION_READY",
    blockers: ["security: CODEOWNERS unresolved"],
  });

  assert.equal(checks.length, 1);
  assert.equal(checks[0].status, "fail");
  assert.equal("report_only" in checks[0], false);
});

test("latest review wins when a reviewer has superseded findings", () => {
  const reviews = readiness.selectLatestReviews([
    { reviewer: "api-generated-client", verdict: "BLOCK_NOT_PRODUCTION_READY", blockers: ["stale"], mtimeMs: 1 },
    { reviewer: "api-generated-client", verdict: "APPROVE_PRODUCTION_READY", blockers: [], mtimeMs: 2 },
  ]);

  assert.equal(reviews.length, 1);
  assert.equal(reviews[0].verdict, "APPROVE_PRODUCTION_READY");
});

test("V2-050 review parser rejects conditional approvals", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-conditional-review-"));
  const reviewDir = "docs/release/production-readiness/v2-050/reviews";
  for (const reviewer of readiness.requiredReviewersForSpec("V2-050")) {
    await writeFixture(root, `${reviewDir}/v2-050-${reviewer}-review.md`, "APPROVE_PRODUCTION_READY\n\nConditional approval after live proof lands.\n");
  }

  const reviews = await readiness.loadReviews(root, "V2-050");
  const result = readiness.evaluateProductionReadiness({
    reviews,
    requiredReviewers: readiness.requiredReviewersForSpec("V2-050"),
  });

  assert.equal(result.verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.equal(result.blockers.some((blocker) => blocker.includes("conditional approval")), true);
});

test("V2-050 review parser rejects broad conditional approval wording", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-conditional-review-broad-"));
  const reviewDir = "docs/release/production-readiness/v2-050/reviews";
  for (const reviewer of readiness.requiredReviewersForSpec("V2-050")) {
    await writeFixture(root, `${reviewDir}/v2-050-${reviewer}-review.md`, "APPROVE_PRODUCTION_READY\n\nApproval is conditional on live proof.\n");
  }

  const reviews = await readiness.loadReviews(root, "V2-050");
  const result = readiness.evaluateProductionReadiness({
    reviews,
    requiredReviewers: readiness.requiredReviewersForSpec("V2-050"),
  });

  assert.equal(result.verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.equal(result.blockers.some((blocker) => blocker.includes("conditional approval")), true);
});

test("verification evidence reports missing required commands", () => {
  const result = evidence.validateVerificationEvidence(
    [{
      command: "corepack enable",
      exit_code: 0,
      result: "passed",
      status: "pass",
      summary: "enabled",
      started_at: "2026-06-29T00:00:00.000Z",
      ended_at: "2026-06-29T00:01:00.000Z",
      artifacts: [],
    }],
    ["corepack enable", "corepack pnpm install --frozen-lockfile"],
  );

  assert.deepEqual(result.missing_commands, ["corepack pnpm install --frozen-lockfile"]);
  assert.equal(result.invalid_entries.length, 0);
});

test("verification evidence rejects failed or untimestamped command entries", () => {
  const result = evidence.validateVerificationEvidence(
    [{
      command: "corepack enable",
      exit_code: 1,
      result: "failed",
      summary: "command failed",
      artifacts: [""],
    }],
    ["corepack enable"],
  );

  assert.equal(result.ok, false);
  assert.deepEqual(result.missing_commands, []);
  assert.equal(result.invalid_entries[0].problems.includes("exit_code must be 0"), true);
  assert.equal(result.invalid_entries[0].problems.includes("result must be passed"), true);
  assert.equal(result.invalid_entries[0].problems.includes("started_at must be an ISO timestamp"), true);
  assert.equal(result.invalid_entries[0].problems.includes("artifacts must contain only non-empty strings"), true);
});

test("V2-026 verification evidence requires actor, tool, and clean failed-count summaries", () => {
  const result = evidence.validateVerificationEvidence(
    [{
      command: "corepack enable",
      exit_code: 0,
      result: "passed",
      status: "pass",
      summary: "status=pass result=passed checks=3 failed=1",
      started_at: "2026-07-01T00:00:00.000Z",
      ended_at: "2026-07-01T00:01:00.000Z",
      artifacts: [],
    }],
    evidence.REQUIRED_V2_026_VERIFICATION_COMMANDS,
  );

  assert.equal(result.ok, false);
  assert.equal(result.invalid_entries[0].problems.includes("summary failed count must be 0"), true);
  assert.equal(result.invalid_entries[0].problems.includes("actor must be a non-empty string"), true);
  assert.equal(result.invalid_entries[0].problems.includes("tool must be a non-empty string"), true);
});

test("V2-050 verification commands do not accept env-only Api-Change trailer evidence", () => {
  assert.equal(
    evidence.REQUIRED_V2_050_VERIFICATION_COMMANDS.some((command) => command.includes("API_CHANGE_TRAILER")),
    false,
  );
  assert.equal(
    evidence.REQUIRED_V2_050_VERIFICATION_COMMANDS.some((command) => command.includes("API_GATE_BASE_REF") && command.includes("API_GATE_HEAD_REF") && command.includes("api:compat")),
    true,
  );
});

test("repo baseline workflow wires V2-050 release and production-readiness gates", async () => {
  const workflow = await readFile(join(process.cwd(), ".github/workflows/repo-baseline.yml"), "utf8");

  assert.match(workflow, /db:migration:check --report json --spec V2-050/);
  assert.match(workflow, /repo:expo -- --spec V2-050 --report json/);
  assert.match(workflow, /repo:observability -- --spec V2-050 --report json/);
  assert.match(workflow, /repo:release-dry-run -- --spec V2-050 --candidate v2-050-staging-candidate-001 --env staging --report json/);
  assert.match(workflow, /production-readiness:pack -- --spec V2-050 --out docs\/release\/production-readiness\/v2-050\/reviewer-packet\.md/);
  assert.match(workflow, /repo:production-ready -- --spec V2-050 --packet docs\/release\/production-readiness\/v2-050\/reviewer-packet\.md --report json/);
  assert.match(workflow, /docs\/release\/production-readiness\/v2-050\/evidence\/\*\*/);
});

test("V2-050 requires the production readiness review roles from the slice plan", () => {
  assert.deepEqual(readiness.requiredReviewersForSpec("V2-050"), [
    "security-privacy",
    "sre-release",
    "api-contract-client",
    "mobile-platform",
    "support-admin",
    "production-readiness-lead",
  ]);

  const result = readiness.evaluateProductionReadiness({
    reviews: readiness.requiredReviewersForSpec("V2-050").map((reviewer) => ({
      reviewer,
      verdict: "APPROVE_PRODUCTION_READY",
      blockers: [],
    })),
    requiredReviewers: readiness.requiredReviewersForSpec("V2-050"),
  });

  assert.equal(result.verdict, "APPROVE_PRODUCTION_READY");
});

test("V2-026 review parser rejects bare local approvals without trusted attestation", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-review-bare-approval-"));
  const reviewDir = "docs/release/production-readiness/v2-026/reviews";
  await writeFixture(root, `${reviewDir}/v2-026-independent-production-readiness-review.md`, "APPROVE_PRODUCTION_READY\n\nLooks good.\n");

  const reviews = await readiness.loadReviews(root, "V2-026");
  const result = readiness.evaluateProductionReadiness({
    reviews,
    requiredReviewers: readiness.requiredReviewersForSpec("V2-026"),
  });

  assert.equal(result.verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.equal(result.blockers.some((blocker) => blocker.includes("trusted attestation")), true);
});

test("V2-026 reviewer packet uses V2-026 evidence and review scope", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-packet-"));
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke());
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke());
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const result = await pack.buildReviewerPacket({ root, spec: "V2-026" });

  assert.equal(result.ok, true, result.errors?.join("\n"));
  assert.equal(result.out, "docs/release/production-readiness/v2-026/reviewer-packet.md");
  assert.equal(result.evidencePath, `${evidenceDir}/verification-commands.json`);
  assert.deepEqual(pack.requiredCommandsForSpec("V2-026"), evidence.REQUIRED_V2_026_VERIFICATION_COMMANDS);

  const packet = await readFile(join(root, result.out), "utf8");
  assert.match(packet, /# V2-026 Production Readiness Reviewer Packet/);
  assert.match(packet, /auth-provider-outage/);
  assert.match(packet, /auth-e2e\.v2-026-staging-candidate-001\.json/);
  assert.match(packet, /rate-limit-capacity\.v2-026-staging-candidate-001\.json/);
  assert.match(packet, /staging-provider-outage-drill\.json/);
  assert.match(packet, /Evidence Checkout: commit_sha=test-current dirty=false dirty_paths_sha256=sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 dirty_tree_sha256=sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 dirty_path_count=0/);
  assert.match(packet, /support recovery/i);
  assert.doesNotMatch(packet, /V2-001-01 workspace\/toolchain baseline/);
});

test("V2-026 reviewer packet rejects missing acceptance evidence files", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-packet-missing-evidence-"));
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());

  const result = await pack.buildReviewerPacket({ root, spec: "V2-026" });

  assert.equal(result.ok, false);
  assert.equal(result.errors.some((error) => error.includes("V2-026 DB gate evidence")), true);
  assert.equal(result.errors.some((error) => error.includes("V2-026 provider outage drill")), true);
});

test("V2-026 production readiness rejects incomplete security privacy evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-incomplete-security-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, "# packet\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, {
    ...v2026GateEvidence("security-gate"),
    checks: [{ code: "SEC-V2-026-SCANNER", status: "pass" }],
  });
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-SECURITY-GATE").status, "fail");
});

test("V2-026 production readiness rejects sensitive values in evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-sensitive-evidence-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, "# packet\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger({
    summaryOverride: "captured raw phone +919876543210 in command output",
  }));
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-VERIFICATION-COMMANDS-COVERAGE").status, "fail");
  assert.equal(byCode.get("V2-026-EVIDENCE-PRIVACY").status, "fail");
});

test("V2-026 production readiness rejects sensitive drill artifact fields", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-sensitive-artifacts-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, "# packet\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root, { sensitiveProviderArtifact: true });

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-PROVIDER-OUTAGE-DRILL").status, "fail");
  assert.equal(byCode.get("V2-026-EVIDENCE-PRIVACY").status, "fail");
});

test("V2-026 production readiness scans linked command-output artifacts for sensitive values", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-command-output-sensitive-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  const ledger = v2026VerificationLedger();
  ledger.commands[0].artifacts = [`${evidenceDir}/command-outputs/01-corepack-enable.log`];
  await writeFixture(root, packetPath, v2026PacketStamp());
  await writeJson(root, `${evidenceDir}/verification-commands.json`, ledger);
  await writeFixture(root, `${evidenceDir}/command-outputs/01-corepack-enable.log`, "provider said otp=123456\n");
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke());
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke());
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-EVIDENCE-PRIVACY").status, "fail");
});

test("V2-026 requires the single independent review artifact from the slice plan", () => {
  assert.deepEqual(readiness.requiredReviewersForSpec("V2-026"), [
    "v2-026-independent-production-readiness-review",
  ]);
});

test("V2-032 requires first-class production readiness commands and reviewer verdict", () => {
  assert.deepEqual(readiness.requiredReviewersForSpec("V2-032"), [
    "v2-032-independent-production-readiness-review",
  ]);
  assert.deepEqual(pack.requiredCommandsForSpec("V2-032"), evidence.REQUIRED_V2_032_VERIFICATION_COMMANDS);
  assert.equal(pack.defaultOutForSpecForTest?.("V2-032") ?? "docs/release/production-readiness/v2-032/reviewer-packet.md", "docs/release/production-readiness/v2-032/reviewer-packet.md");
});

test("V2-032 reviewer packet uses source-truth evidence and excludes V2-001 fallback scope", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-packet-"));
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2032VerificationLedger());
  await writeJson(root, `${evidenceDir}/source-truth-guardrail.json`, v2032GateEvidence("source-truth:guardrail", { passed: 421 }));
  await writeJson(root, `${evidenceDir}/source-truth-flow.json`, v2032GateEvidence("source-truth:flow", { passed: 23 }));
  await writeJson(root, `${evidenceDir}/source-truth-forbidden-scope.json`, v2032GateEvidence("source-truth:forbidden-scope", { passed: 266 }));
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, v2032GateEvidence("db:migration:check", { passed: 48 }));
  await writeJson(root, `${evidenceDir}/api-lint.json`, v2032GateEvidence("api:lint", { passed: 882 }));
  await writeJson(root, `${evidenceDir}/api-check-drift.json`, v2032GateEvidence("api:check-drift", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/api-compat.json`, v2032GateEvidence("api:compat", { passed: 2 }));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2032GateEvidence("repo:observability", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2032GateEvidence("repo:security", { passed: 35 }));
  await writeFixture(root, "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", v2032ForbiddenScopeChecklist());
  await writeFixture(root, "docs/release/production-readiness/v2-032/rollback-drill.md", v2032RollbackDrill());
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", v2032ReviewerVerdict("BLOCK_NOT_PRODUCTION_READY"));

  const result = await pack.buildReviewerPacket({ root, spec: "V2-032" });

  assert.equal(result.ok, true, result.errors?.join("\n"));
  assert.equal(result.out, "docs/release/production-readiness/v2-032/reviewer-packet.md");
  assert.equal(result.evidencePath, `${evidenceDir}/verification-commands.json`);

  const packet = await readFile(join(root, result.out), "utf8");
  assert.match(packet, /# V2-032 Production Readiness Reviewer Packet/);
  assert.match(packet, /source-truth guardrail/i);
  assert.match(packet, /source_truth\.guardrail_checks\.enabled/);
  assert.match(packet, /checkout\/order creation uses V2-024 published records only/i);
  assert.match(packet, /V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval/i);
  assert.match(packet, /forbidden-scope-checklist\.md/);
  assert.match(packet, /rollback-drill\.md/);
  assert.match(packet, /reviewer-verdict\.md/);
  assert.doesNotMatch(packet, /V2-001-01 workspace\/toolchain baseline/);
});

test("V2-024 reviewer packet requires catalog fixture evidence and remains independently blocked", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-packet-"));
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const packetPath = "docs/release/production-readiness/v2-024/reviewer-packet.md";
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger());
  await writeFixture(root, "services/core/internal/catalog/publish_test.go", "func TestCatalogPublishAppliesRowsLedgerAndSafeAudit() {}\nrepair_required\nrollback\n");
  await writeFixture(root, "services/core/internal/catalog/snapshot_test.go", "func TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot() {}\nfunc TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts() {}\nstock_unavailable\nstale_version\n");
  await writeFixture(root, "services/core/internal/catalog/visibility_test.go", "func TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit() {}\nfunc TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable() {}\naudit.write_unavailable\n");
  await writeFixture(root, "services/core/internal/catalog/read_handlers_test.go", "func TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor() {}\nfunc TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs() {}\npublished catalog authority\n");

  const missingArtifactChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(missingArtifactChecks.some((check) => check.code === "V2-024-API-LINT-EVIDENCE" && check.status === "fail"), true);

  await writeV2024GateEvidenceSet(root);
  const prePacketChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(prePacketChecks.every((check) => check.status === "pass"), true, JSON.stringify(prePacketChecks, null, 2));

  const failedUnitAndDigestlessLedger = JSON.parse(await readFile(join(root, `${evidenceDir}/verification-commands.json`), "utf8"));
  const unitEntry = failedUnitAndDigestlessLedger.commands.find((entry) => entry.command === "corepack pnpm repo:test:unit --report json");
  unitEntry.exit_code = 1;
  unitEntry.result = "failed";
  unitEntry.status = "fail";
  unitEntry.summary = "passed=1 failed=1";
  const lintEntry = failedUnitAndDigestlessLedger.commands.find((entry) => entry.command === "corepack pnpm api:lint --report json --spec V2-024");
  delete lintEntry.artifact_sha256;
  await writeJson(root, `${evidenceDir}/verification-commands.json`, failedUnitAndDigestlessLedger);
  const digestBlockedPacket = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(digestBlockedPacket.ok, false);
  assert.match(await readFile(join(root, packetPath), "utf8"), /must link DB, API, observability, and security commands to their required evidence artifacts/i);

  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger());
  await writeV2024GateEvidenceSet(root);

  const alteredLintEvidence = v2024GateEvidence("api:lint");
  alteredLintEvidence.correlation_id = "tampered-evidence-content";
  await writeJson(root, `${evidenceDir}/api-lint.json`, alteredLintEvidence);
  const alteredLintChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(alteredLintChecks.some((check) => check.code === "V2-024-VERIFICATION-ARTIFACT-LINKS" && check.status === "fail"), true);

  await writeV2024GateEvidenceSet(root);

  const incompleteDbEvidence = v2024GateEvidence("db:migration:check");
  incompleteDbEvidence.checks = incompleteDbEvidence.checks.filter((check) => check.code !== "DRIFT-DB-V2-024-LISTING-MRP");
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, incompleteDbEvidence);
  const incompleteDbChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(incompleteDbChecks.some((check) => check.code === "V2-024-DB-EVIDENCE" && check.status === "fail"), true);

  const incompleteApiEvidence = v2024GateEvidence("api:lint");
  incompleteApiEvidence.checks = incompleteApiEvidence.checks.filter((check) => check.code !== "API-LINT-V2-024-LEGACY-GUARD-REFERENCE");
  await writeJson(root, `${evidenceDir}/api-lint.json`, incompleteApiEvidence);
  const incompleteApiChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(incompleteApiChecks.some((check) => check.code === "V2-024-API-LINT-EVIDENCE" && check.status === "fail"), true);

  await writeV2024GateEvidenceSet(root);

  const duplicateRequiredApiEvidence = v2024GateEvidence("api:lint");
  duplicateRequiredApiEvidence.checks.push({ ...duplicateRequiredApiEvidence.checks[0] });
  duplicateRequiredApiEvidence.summary.passed = duplicateRequiredApiEvidence.checks.length;
  await writeJson(root, `${evidenceDir}/api-lint.json`, duplicateRequiredApiEvidence);
  const duplicateRequiredApiChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(duplicateRequiredApiChecks.some((check) => check.code === "V2-024-API-LINT-EVIDENCE" && check.status === "fail"), true);

  await writeV2024GateEvidenceSet(root);

  const notApplicableRequiredApiEvidence = v2024GateEvidence("api:lint");
  notApplicableRequiredApiEvidence.checks.find((check) => check.code === "API-LINT-V2-024-ROUTES").status = "not_applicable";
  notApplicableRequiredApiEvidence.summary.passed -= 1;
  await writeJson(root, `${evidenceDir}/api-lint.json`, notApplicableRequiredApiEvidence);
  const notApplicableRequiredApiChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(notApplicableRequiredApiChecks.some((check) => check.code === "V2-024-API-LINT-EVIDENCE" && check.status === "fail"), true);

  await writeV2024GateEvidenceSet(root);

  const result = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(result.ok, true, result.errors?.join("\n"));
  const packet = await readFile(join(root, packetPath), "utf8");
  assert.match(packet, /# V2-024 Production Readiness Reviewer Packet/);
  assert.match(packet, /\| Artifact SHA-256 \|/);
  assert.match(packet, /BLOCK_NOT_PRODUCTION_READY/);
  assert.match(packet, /catalog\.published_reads\.enabled/);
  assert.match(packet, /publish_test\.go/);
  assert.match(packet, /snapshot_test\.go/);
  assert.match(packet, /visibility_test\.go/);
  assert.match(packet, /no non-authority source/i);

  const completeLedger = JSON.parse(await readFile(join(root, `${evidenceDir}/verification-commands.json`), "utf8"));
  const packetCommand = "corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md";
  completeLedger.commands = completeLedger.commands.filter((entry) => entry.command !== packetCommand);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, completeLedger);
  const missingPacketCommandChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(missingPacketCommandChecks.some((check) => check.code === "V2-024-VERIFICATION-COMMANDS-COVERAGE" && check.status === "fail"), true);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger());

  const finalChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(finalChecks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), true);

  await writeFixture(root, "docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md", v2024ReviewerVerdict("APPROVE_PRODUCTION_READY", { packetContent: packet }));
  const attestedReviewChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(attestedReviewChecks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), false);

  const digestRewrittenLedger = JSON.parse(await readFile(join(root, `${evidenceDir}/verification-commands.json`), "utf8"));
  const digestRewrittenEntry = digestRewrittenLedger.commands.find((entry) => entry.command === "corepack pnpm api:lint --report json --spec V2-024");
  digestRewrittenEntry.artifact_sha256 = `sha256:${"a".repeat(64)}`;
  await writeJson(root, `${evidenceDir}/verification-commands.json`, digestRewrittenLedger);
  const digestRewrittenPacket = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(digestRewrittenPacket.ok, false);
  const packetWithAlteredDigest = await readFile(join(root, packetPath), "utf8");
  assert.match(packetWithAlteredDigest, new RegExp(digestRewrittenEntry.artifact_sha256));
  const alteredDigestReviewChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(alteredDigestReviewChecks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), true);

  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger());
  await writeV2024GateEvidenceSet(root);
  const restoredPacket = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(restoredPacket.ok, true, restoredPacket.errors?.join("\n"));

  const crlfEvidencePaths = [
    `${evidenceDir}/db-migration-check.json`,
    `${evidenceDir}/api-lint.json`,
    `${evidenceDir}/api-check-drift.json`,
    `${evidenceDir}/api-compat.json`,
    `${evidenceDir}/observability-gate.json`,
    `${evidenceDir}/security-gate.json`,
    packetPath,
  ];
  for (const path of crlfEvidencePaths) {
    const contents = await readFile(join(root, path), "utf8");
    await writeFixture(root, path, contents.replace(/\n/g, "\r\n"));
  }
  const crlfChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  const crlfCheckByCode = new Map(crlfChecks.map((check) => [check.code, check]));
  for (const code of [
    "V2-024-VERIFICATION-ARTIFACT-LINKS",
    "V2-024-DB-EVIDENCE",
    "V2-024-API-LINT-EVIDENCE",
    "V2-024-API-DRIFT-EVIDENCE",
    "V2-024-API-COMPAT-EVIDENCE",
    "V2-024-OBSERVABILITY-EVIDENCE",
    "V2-024-SECURITY-EVIDENCE",
    "V2-024-PACKET-VERIFICATION-LEDGER",
  ]) {
    assert.equal(crlfCheckByCode.get(code).status, "pass", `${code} must be line-ending independent`);
  }
  const crlfPacket = await readFile(join(root, packetPath), "utf8");
  await writeFixture(
    root,
    "docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md",
    v2024ReviewerVerdict("APPROVE_PRODUCTION_READY", { packetContent: crlfPacket.replace(/\r\n?/g, "\n") }),
  );
  const crlfAttestedReviewChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(crlfAttestedReviewChecks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), false, "reviewer packet attestations must be line-ending independent");
  await writeV2024GateEvidenceSet(root);
  const restoredPacketAfterCRLF = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(restoredPacketAfterCRLF.ok, true, restoredPacketAfterCRLF.errors?.join("\n"));

  await writeFixture(root, "docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md", v2024ReviewerVerdict("APPROVE_PRODUCTION_READY", { packetContent: "wrong packet" }));
  const mismatchedReviewChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(mismatchedReviewChecks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), true);

  const stalePacketLedger = v2024VerificationLedger();
  stalePacketLedger.commands[0].summary = "passed=0 failed=1";
  await writeJson(root, `${evidenceDir}/verification-commands.json`, stalePacketLedger);
  const stalePacketLedgerChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(stalePacketLedgerChecks.some((check) => check.code === "V2-024-PACKET-VERIFICATION-LEDGER" && check.status === "fail"), true);

  await writeFixture(root, `${evidenceDir}/unsafe-evidence.txt`, "support note contact ops@example.com with signed URL https://example.invalid/object?X-Amz-Signature=redacted\n");
  const unsafeEvidence = JSON.parse(JSON.stringify(v2024VerificationLedger()));
  unsafeEvidence.commands[0].artifacts.push(`${evidenceDir}/unsafe-evidence.txt`);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, unsafeEvidence);
  const privacyChecks = await readiness.buildV2024EvidenceChecks(root, { packetPath });
  assert.equal(privacyChecks.some((check) => check.code === "V2-024-EVIDENCE-PRIVACY" && check.status === "fail"), true);

  const blockedRoot = await mkdtemp(join(tmpdir(), "zapna-v2-024-blocked-packet-"));
  await writeJson(blockedRoot, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ failedCommand: "corepack pnpm repo:test:unit --report json" }));
  await writeFixture(blockedRoot, "services/core/internal/catalog/publish_test.go", "func TestCatalogPublishAppliesRowsLedgerAndSafeAudit() {}\nrepair_required\nrollback\n");
  await writeFixture(blockedRoot, "services/core/internal/catalog/snapshot_test.go", "func TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot() {}\nfunc TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts() {}\nstock_unavailable\nstale_version\n");
  await writeFixture(blockedRoot, "services/core/internal/catalog/visibility_test.go", "func TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit() {}\nfunc TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable() {}\naudit.write_unavailable\n");
  await writeFixture(blockedRoot, "services/core/internal/catalog/read_handlers_test.go", "func TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor() {}\nfunc TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs() {}\npublished catalog authority\n");
  await writeV2024GateEvidenceSet(blockedRoot);
  const blockedResult = await pack.buildReviewerPacket({ root: blockedRoot, spec: "V2-024" });
  assert.equal(blockedResult.ok, false);
  const blockedPacket = await readFile(join(blockedRoot, packetPath), "utf8");
  assert.match(blockedPacket, /BLOCK_NOT_PRODUCTION_READY/);
  assert.match(blockedPacket, /repo:test:unit/);
});

test("V2-024 readiness rejects incomplete gate artifacts and mismatched checkout evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-evidence-integrity-"));
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const packetPath = "docs/release/production-readiness/v2-024/reviewer-packet.md";
  const currentCheckout = v2024CheckoutStamp({ commitSha: "current-v2-024-checkout" });
  const staleCheckout = v2024CheckoutStamp({ commitSha: "stale-v2-024-checkout" });
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ reviewedCheckout: currentCheckout }));
  await writeV2024GateEvidenceSet(root, {
    checkoutForGate: (gate) => gate === "api:lint" ? staleCheckout : currentCheckout,
  });
  await writeFixture(root, packetPath, `Evidence Checkout: ${v2024CheckoutStampLine(currentCheckout)}\n`);

  let checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, currentCheckout });
  let byCode = new Map(checks.map((check) => [check.code, check]));
  assert.equal(byCode.get("V2-024-CURRENT-CHECKOUT-EVIDENCE").status, "fail");

  await writeJson(root, `${evidenceDir}/api-lint.json`, { gate: "api:lint", status: "pass" });
  checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  byCode = new Map(checks.map((check) => [check.code, check]));
  assert.equal(byCode.get("V2-024-API-LINT-EVIDENCE").status, "fail");

  const forgedLintEvidence = v2024GateEvidence("api:lint", { reviewedCheckout: currentCheckout });
  forgedLintEvidence.checks = [{ code: "FORGED-PASS", status: "pass" }];
  await writeJson(root, `${evidenceDir}/api-lint.json`, forgedLintEvidence);
  checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  byCode = new Map(checks.map((check) => [check.code, check]));
  assert.equal(byCode.get("V2-024-API-LINT-EVIDENCE").status, "fail");
});

test("V2-024 pack command succeeds after writing a blocked reviewer packet", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-blocked-pack-command-"));
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const packetPath = "docs/release/production-readiness/v2-024/reviewer-packet.md";
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ failedCommand: "corepack pnpm repo:test:unit --report json" }));
  await writeV2024GateEvidenceSet(root);
  await writeFixture(root, "services/core/internal/catalog/publish_test.go", "func TestCatalogPublishAppliesRowsLedgerAndSafeAudit() {}\nrepair_required\nrollback\n");
  await writeFixture(root, "services/core/internal/catalog/snapshot_test.go", "func TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot() {}\nfunc TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts() {}\nstock_unavailable\nstale_version\n");
  await writeFixture(root, "services/core/internal/catalog/visibility_test.go", "func TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit() {}\nfunc TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable() {}\naudit.write_unavailable\n");
  await writeFixture(root, "services/core/internal/catalog/read_handlers_test.go", "func TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor() {}\nfunc TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs() {}\npublished catalog authority\n");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", join(process.cwd(), "scripts/repo/production-readiness-pack.ts"), "--spec", "V2-024", "--out", packetPath], { cwd: root, encoding: "utf8" });
  assert.equal(result.status, 0, result.stderr || result.stdout);
  const output = JSON.parse(result.stdout);
  assert.equal(output.status, "pass");
  assert.match(await readFile(join(root, packetPath), "utf8"), /BLOCK_NOT_PRODUCTION_READY/);
});

test("V2-024 packet generation rejects stale checkout evidence before the packet exists", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-stale-packet-"));
  spawnSync("git", ["init"], { cwd: root });
  await writeFixture(root, "README.md", "v2-024 checkout binding\n");
  spawnSync("git", ["add", "README.md"], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "init"], { cwd: root });

  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const staleCheckout = v2024CheckoutStamp({ commitSha: "stale-v2-024-checkout" });
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ reviewedCheckout: staleCheckout }));
  await writeV2024GateEvidenceSet(root, { checkout: staleCheckout });
  await writeFixture(root, "services/core/internal/catalog/publish_test.go", "func TestCatalogPublishAppliesRowsLedgerAndSafeAudit() {}\nrepair_required\n");
  await writeFixture(root, "services/core/internal/catalog/snapshot_test.go", "func TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot() {}\nfunc TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts() {}\n");
  await writeFixture(root, "services/core/internal/catalog/visibility_test.go", "func TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit() {}\nfunc TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable() {}\n");
  await writeFixture(root, "services/core/internal/catalog/read_handlers_test.go", "func TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor() {}\nfunc TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs() {}\n");

  const result = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(result.ok, false);
  assert.equal(result.errors.some((error) => error.includes("must bind the verification ledger")), true, JSON.stringify(result));
});

test("V2-024 accepts a committed evidence-only descendant and rejects later source drift", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-evidence-commit-"));
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const packetPath = "docs/release/production-readiness/v2-024/reviewer-packet.md";
  spawnSync("git", ["init"], { cwd: root });
  await writeFixture(root, "README.md", "v2-024 source checkout\n");
  await writeFixture(root, "services/core/internal/catalog/publish_test.go", "func TestCatalogPublishAppliesRowsLedgerAndSafeAudit() {}\nrepair_required\nrollback\n");
  await writeFixture(root, "services/core/internal/catalog/snapshot_test.go", "func TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot() {}\nfunc TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts() {}\nstock_unavailable\nstale_version\n");
  await writeFixture(root, "services/core/internal/catalog/visibility_test.go", "func TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit() {}\nfunc TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable() {}\naudit.write_unavailable\n");
  await writeFixture(root, "services/core/internal/catalog/read_handlers_test.go", "func TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor() {}\nfunc TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs() {}\npublished catalog authority\n");
  spawnSync("git", ["add", "."], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "source"], { cwd: root });

  const sourceCheckout = await readiness.currentV2024ReviewedCheckout(root);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ reviewedCheckout: sourceCheckout }));
  await writeV2024GateEvidenceSet(root, { checkout: sourceCheckout });
  const packetResult = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(packetResult.ok, true, packetResult.errors?.join("\n"));
  const reviewedPacket = await readFile(join(root, packetPath), "utf8");
  await writeFixture(
    root,
    "docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md",
    v2024ReviewerVerdict("BLOCK_NOT_PRODUCTION_READY", { reviewedCheckout: sourceCheckout, packetContent: reviewedPacket }),
  );
  spawnSync("git", ["add", "docs/release/production-readiness/v2-024", "artifacts/security"], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "evidence"], { cwd: root });

  let checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-CURRENT-CHECKOUT-EVIDENCE" && check.status === "fail"), false, JSON.stringify(checks, null, 2));
  assert.equal(checks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), false, JSON.stringify(checks, null, 2));

  const attestedPacket = await readFile(join(root, packetPath), "utf8");
  const regeneratedPacket = await pack.buildReviewerPacket({ root, spec: "V2-024" });
  assert.equal(regeneratedPacket.ok, true, regeneratedPacket.errors?.join("\n"));
  assert.equal(await readFile(join(root, packetPath), "utf8"), attestedPacket, "rebuilding a committed V2-024 evidence packet must preserve its reviewer attestation");
  checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-INDEPENDENT-REVIEWER-VERDICT" && check.status === "fail"), false, JSON.stringify(checks, null, 2));

  spawnSync("git", ["checkout", "--orphan", "unrelated-evidence"], { cwd: root });
  spawnSync("git", ["add", "."], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "unrelated-evidence"], { cwd: root });
  checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-CURRENT-CHECKOUT-EVIDENCE" && check.status === "fail"), true);

  await writeFixture(root, "README.md", "v2-024 source drift\n");
  spawnSync("git", ["add", "README.md"], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "source-drift"], { cwd: root });
  checks = await readiness.buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-CURRENT-CHECKOUT-EVIDENCE" && check.status === "fail"), true);
});

test("V2-024 readiness scans nested gate artifacts and rejects missing linked files", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-nested-evidence-"));
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const checkout = v2024CheckoutStamp();
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ reviewedCheckout: checkout }));
  await writeV2024GateEvidenceSet(root, { checkout });
  const nestedApiEvidence = v2024GateEvidence("api:lint", { reviewedCheckout: checkout });
  nestedApiEvidence.artifacts = [{ path: "artifacts/security/nested-v2-024-evidence.json" }];
  await writeJson(root, `${evidenceDir}/api-lint.json`, nestedApiEvidence);
  await writeJson(root, "artifacts/security/nested-v2-024-evidence.json", { support_note: "redacted", contact: "ops@example.com" });

  let checks = await readiness.buildV2024EvidenceChecks(root, { allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-EVIDENCE-PRIVACY" && check.status === "fail"), true);

  await writeJson(root, "artifacts/security/nested-v2-024-evidence.json", { status: "redacted", idempotency_key_hash: "sha256:0123456789abcdef" });
  checks = await readiness.buildV2024EvidenceChecks(root, { allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-EVIDENCE-PRIVACY" && check.status === "fail"), false);

  const ledger = v2024VerificationLedger({ reviewedCheckout: checkout });
  ledger.commands[0].artifacts = ["artifacts/security/missing-v2-024-evidence.json"];
  await writeJson(root, `${evidenceDir}/verification-commands.json`, ledger);
  checks = await readiness.buildV2024EvidenceChecks(root, { allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-EVIDENCE-PRIVACY" && check.status === "fail"), true);
});

test("V2-024 readiness permits only approved confidential scanner reports to remain external", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-024-external-security-evidence-"));
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  const checkout = v2024CheckoutStamp();
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2024VerificationLedger({ reviewedCheckout: checkout }));
  await writeV2024GateEvidenceSet(root, { checkout, includeSecurityArtifacts: false });

  let checks = await readiness.buildV2024EvidenceChecks(root, { allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-EVIDENCE-PRIVACY" && check.status === "fail"), false, JSON.stringify(checks, null, 2));

  const securityGate = JSON.parse(await readFile(join(root, `${evidenceDir}/security-gate.json`), "utf8"));
  securityGate.artifacts.push({ path: "artifacts/security/unapproved-v2-024-evidence.json" });
  await writeJson(root, "artifacts/security/unapproved-v2-024-evidence.json", { status: "safe" });
  await writeJson(root, `${evidenceDir}/security-gate.json`, securityGate);
  checks = await readiness.buildV2024EvidenceChecks(root, { allowMissingPacket: true });
  assert.equal(checks.some((check) => check.code === "V2-024-EVIDENCE-PRIVACY" && check.status === "fail"), true, "unapproved scanner artifacts must be rejected even when a safe local file exists");
});

test("V2-032 production readiness rejects missing evidence, conditional approval, and sensitive packet data", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-ready-blockers-"));
  const packetPath = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  await writeFixture(root, packetPath, "# V2-032 packet\nraw phone +919876543210\n");
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", v2032ReviewerVerdict("APPROVE_PRODUCTION_READY", { conditional: true }));
  await writeJson(root, "docs/release/production-readiness/v2-032/evidence/verification-commands.json", v2032VerificationLedger({
    omitCommand: "corepack pnpm source-truth:guardrail -- --spec V2-032 --report json",
  }));

  const checks = await readiness.buildV2032EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-032-VERIFICATION-COMMANDS-COVERAGE").status, "fail");
  assert.equal(byCode.get("V2-032-SOURCE-TRUTH-GUARDRAIL").status, "fail");
  assert.equal(byCode.get("V2-032-EVIDENCE-PRIVACY").status, "fail");
  assert.equal(byCode.get("V2-032-REVIEWER-VERDICT").status, "fail");
});

test("V2-032 production readiness checks pass with attested blocking independent verdict and complete evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-ready-pass-"));
  const packetPath = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  const packet = v2032Packet();
  await writeFixture(root, packetPath, packet);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2032VerificationLedger());
  await writeJson(root, `${evidenceDir}/source-truth-guardrail.json`, v2032GateEvidence("source-truth:guardrail", { passed: 421 }));
  await writeJson(root, `${evidenceDir}/source-truth-flow.json`, v2032GateEvidence("source-truth:flow", { passed: 23 }));
  await writeJson(root, `${evidenceDir}/source-truth-forbidden-scope.json`, v2032GateEvidence("source-truth:forbidden-scope", { passed: 266 }));
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, v2032GateEvidence("db:migration:check", { passed: 48 }));
  await writeJson(root, `${evidenceDir}/api-lint.json`, v2032GateEvidence("api:lint", { passed: 882 }));
  await writeJson(root, `${evidenceDir}/api-check-drift.json`, v2032GateEvidence("api:check-drift", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/api-compat.json`, v2032GateEvidence("api:compat", { passed: 2 }));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2032GateEvidence("repo:observability", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2032GateEvidence("repo:security", { passed: 35 }));
  await writeFixture(root, "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", v2032ForbiddenScopeChecklist());
  await writeFixture(root, "docs/release/production-readiness/v2-032/rollback-drill.md", v2032RollbackDrill());
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", v2032ReviewerVerdict("BLOCK_NOT_PRODUCTION_READY", { packetContent: packet }));

  const checks = await readiness.buildV2032EvidenceChecks(root, { packetPath });
  assert.deepEqual(checks.filter((check) => check.status !== "pass"), []);
});

test("V2-032 production readiness rejects stale gate artifact checkout evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-ready-stale-artifact-"));
  const packetPath = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  const packet = v2032Packet();
  await writeFixture(root, packetPath, packet);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2032VerificationLedger());
  await writeJson(root, `${evidenceDir}/source-truth-guardrail.json`, v2032GateEvidence("source-truth:guardrail", { passed: 421 }));
  await writeJson(root, `${evidenceDir}/source-truth-flow.json`, v2032GateEvidence("source-truth:flow", {
    passed: 23,
    reviewedCheckout: v2032CheckoutStamp({ commitSha: "stale-artifact" }),
  }));
  await writeJson(root, `${evidenceDir}/source-truth-forbidden-scope.json`, v2032GateEvidence("source-truth:forbidden-scope", { passed: 266 }));
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, v2032GateEvidence("db:migration:check", { passed: 48 }));
  await writeJson(root, `${evidenceDir}/api-lint.json`, v2032GateEvidence("api:lint", { passed: 882 }));
  await writeJson(root, `${evidenceDir}/api-check-drift.json`, v2032GateEvidence("api:check-drift", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/api-compat.json`, v2032GateEvidence("api:compat", { passed: 2 }));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2032GateEvidence("repo:observability", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2032GateEvidence("repo:security", { passed: 35 }));
  await writeFixture(root, "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", v2032ForbiddenScopeChecklist());
  await writeFixture(root, "docs/release/production-readiness/v2-032/rollback-drill.md", v2032RollbackDrill());
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", v2032ReviewerVerdict("BLOCK_NOT_PRODUCTION_READY", { packetContent: packet }));

  const checks = await readiness.buildV2032EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-032-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-032 production readiness rejects internally consistent stale checkout evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-ready-stale-checkout-"));
  spawnSync("git", ["init"], { cwd: root });
  await writeFixture(root, "README.md", "v2-032 checkout binding\n");
  spawnSync("git", ["add", "README.md"], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "init"], { cwd: root });

  const packetPath = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  const staleCheckout = v2032CheckoutStamp({ commitSha: "stale-consistent-checkout" });
  const packet = v2032Packet({ reviewedCheckout: staleCheckout });
  await writeFixture(root, packetPath, packet);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2032VerificationLedger({ reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/source-truth-guardrail.json`, v2032GateEvidence("source-truth:guardrail", { passed: 421, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/source-truth-flow.json`, v2032GateEvidence("source-truth:flow", { passed: 23, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/source-truth-forbidden-scope.json`, v2032GateEvidence("source-truth:forbidden-scope", { passed: 266, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, v2032GateEvidence("db:migration:check", { passed: 48, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/api-lint.json`, v2032GateEvidence("api:lint", { passed: 882, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/api-check-drift.json`, v2032GateEvidence("api:check-drift", { passed: 5, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/api-compat.json`, v2032GateEvidence("api:compat", { passed: 2, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2032GateEvidence("repo:observability", { passed: 5, reviewedCheckout: staleCheckout }));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2032GateEvidence("repo:security", { passed: 35, reviewedCheckout: staleCheckout }));
  await writeFixture(root, "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", v2032ForbiddenScopeChecklist());
  await writeFixture(root, "docs/release/production-readiness/v2-032/rollback-drill.md", v2032RollbackDrill());
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", v2032ReviewerVerdict("BLOCK_NOT_PRODUCTION_READY", {
    packetContent: packet,
    reviewedCheckout: staleCheckout,
  }));

  const checks = await readiness.buildV2032EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-032-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-032 current checkout stamp includes scanned review evidence content", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-reviewed-evidence-content-"));
  spawnSync("git", ["init"], { cwd: root });
  await writeFixture(root, "README.md", "v2-032 checkout binding\n");
  spawnSync("git", ["add", "README.md"], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "init"], { cwd: root });

  const before = await readiness.currentV2032ReviewedCheckout(root);
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviews/v2-032-07-review-loop-findings.md", "# Review Findings\n\nNo active forbidden scope.\n");
  const after = await readiness.currentV2032ReviewedCheckout(root);

  assert.equal(before.dirty, false);
  assert.equal(after.dirty, false);
  assert.equal(before.dirty_path_count, 0);
  assert.equal(after.dirty_path_count, 0);
  assert.notEqual(after.dirty_tree_sha256, before.dirty_tree_sha256);
});

test("V2-032 production readiness rejects placeholder reviewer verdict evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-ready-placeholder-verdict-"));
  const packetPath = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  const packet = v2032Packet();
  await writeFixture(root, packetPath, packet);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2032VerificationLedger());
  await writeJson(root, `${evidenceDir}/source-truth-guardrail.json`, v2032GateEvidence("source-truth:guardrail", { passed: 421 }));
  await writeJson(root, `${evidenceDir}/source-truth-flow.json`, v2032GateEvidence("source-truth:flow", { passed: 23 }));
  await writeJson(root, `${evidenceDir}/source-truth-forbidden-scope.json`, v2032GateEvidence("source-truth:forbidden-scope", { passed: 266 }));
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, v2032GateEvidence("db:migration:check", { passed: 48 }));
  await writeJson(root, `${evidenceDir}/api-lint.json`, v2032GateEvidence("api:lint", { passed: 882 }));
  await writeJson(root, `${evidenceDir}/api-check-drift.json`, v2032GateEvidence("api:check-drift", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/api-compat.json`, v2032GateEvidence("api:compat", { passed: 2 }));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2032GateEvidence("repo:observability", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2032GateEvidence("repo:security", { passed: 35 }));
  await writeFixture(root, "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", v2032ForbiddenScopeChecklist());
  await writeFixture(root, "docs/release/production-readiness/v2-032/rollback-drill.md", v2032RollbackDrill());
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", `BLOCK_NOT_PRODUCTION_READY

Reviewer: v2-032-independent-production-readiness-review
Reviewer Actor: pending:gpt-5.4-review-loop
Reviewed At: 2026-07-09T00:30:00.000Z
Reviewed Packet SHA256: sha256:0000000000000000000000000000000000000000000000000000000000000000
Reviewed Checkout: commit_sha=local-uncommitted dirty=true dirty_paths_sha256=sha256:0000000000000000000000000000000000000000000000000000000000000000 dirty_tree_sha256=sha256:0000000000000000000000000000000000000000000000000000000000000000 dirty_path_count=0
Review Source: trusted_independent_review:pending
Independence Attestation: independent review has not yet approved production readiness
`);

  const checks = await readiness.buildV2032EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-032-REVIEWER-VERDICT").status, "fail");
});

test("V2-032 production readiness rejects missing release paths listed by forbidden-scope checklist", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-032-ready-missing-checklist-path-"));
  const packetPath = "docs/release/production-readiness/v2-032/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  const packet = v2032Packet();
  await writeFixture(root, packetPath, packet);
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2032VerificationLedger());
  await writeJson(root, `${evidenceDir}/source-truth-guardrail.json`, v2032GateEvidence("source-truth:guardrail", { passed: 421 }));
  await writeJson(root, `${evidenceDir}/source-truth-flow.json`, v2032GateEvidence("source-truth:flow", { passed: 23 }));
  await writeJson(root, `${evidenceDir}/source-truth-forbidden-scope.json`, v2032GateEvidence("source-truth:forbidden-scope", { passed: 266 }));
  await writeJson(root, `${evidenceDir}/db-migration-check.json`, v2032GateEvidence("db:migration:check", { passed: 48 }));
  await writeJson(root, `${evidenceDir}/api-lint.json`, v2032GateEvidence("api:lint", { passed: 882 }));
  await writeJson(root, `${evidenceDir}/api-check-drift.json`, v2032GateEvidence("api:check-drift", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/api-compat.json`, v2032GateEvidence("api:compat", { passed: 2 }));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2032GateEvidence("repo:observability", { passed: 5 }));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2032GateEvidence("repo:security", { passed: 35 }));
  await writeFixture(root, "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", `${v2032ForbiddenScopeChecklist()}

## Exact scanned files

- \`docs/release/production-readiness/v2-032/evidence/missing-gate.json\`
`);
  await writeFixture(root, "docs/release/production-readiness/v2-032/rollback-drill.md", v2032RollbackDrill());
  await writeFixture(root, "docs/release/production-readiness/v2-032/reviewer-verdict.md", v2032ReviewerVerdict("BLOCK_NOT_PRODUCTION_READY", { packetContent: packet }));

  const checks = await readiness.buildV2032EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-032-FORBIDDEN-SCOPE-CHECKLIST-PATHS").status, "fail");
});

test("V2-026 production readiness rejects fixture-derived staging smoke evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-fixture-derived-smoke-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, v2026PacketStamp());
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke({ fixtureDerived: true }));
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke({ fixtureDerived: true }));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill({ fixtureDerived: true }));
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill({ fixtureDerived: true }));
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-AUTH-E2E-SMOKE").status, "fail");
  assert.equal(byCode.get("V2-026-RATE-LIMIT-CAPACITY").status, "fail");
  assert.equal(byCode.get("V2-026-PROVIDER-OUTAGE-DRILL").status, "fail");
  assert.equal(byCode.get("V2-026-ROLLBACK-DRILL").status, "fail");
});

test("V2-026 production readiness checks require acceptance evidence files", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-missing-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  await writeFixture(root, packetPath, "# packet\n");

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-VERIFICATION-COMMANDS").status, "fail");
  assert.equal(byCode.get("V2-026-DB-GATE").status, "fail");
  assert.equal(byCode.get("V2-026-API-GATE").status, "fail");
  assert.equal(byCode.get("V2-026-OBSERVABILITY-GATE").status, "fail");
  assert.equal(byCode.get("V2-026-SECURITY-GATE").status, "fail");
  assert.equal(byCode.get("V2-026-AUTH-E2E-SMOKE").status, "fail");
  assert.equal(byCode.get("V2-026-RATE-LIMIT-CAPACITY").status, "fail");
  assert.equal(byCode.get("V2-026-PROVIDER-OUTAGE-DRILL").status, "fail");
  assert.equal(byCode.get("V2-026-ROLLBACK-DRILL").status, "fail");
});

test("V2-026 production readiness rejects failed auth E2E and rate-limit capacity staging smokes", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-failed-smokes-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, v2026PacketStamp());
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke({ result: "failed" }));
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke({ result: "failed" }));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-AUTH-E2E-SMOKE").status, "fail");
  assert.equal(byCode.get("V2-026-RATE-LIMIT-CAPACITY").status, "fail");
});

test("V2-026 production readiness rejects stale or unstamped checkout evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-checkout-stale-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, v2026PacketStamp({ commitSha: "old-current" }));
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger({
    reviewedCheckout: {
      commit_sha: "old-current",
      dirty: false,
      dirty_paths_sha256: EMPTY_DIRTY_PATHS_HASH,
      dirty_path_count: 0,
    },
  }));
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke());
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke());
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: true,
    dirtyPathsHash: "sha256:85bd03ff5da7452c77290c1a2656c57bcf822dc3fd260b20c4b35f68d9529343",
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-026 production readiness rejects dirty content changes when the dirty path list is unchanged", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-dirty-content-stale-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, v2026PacketStamp({
    dirty: true,
    dirtyPathsHash: DIRTY_PATHS_HASH_ONE,
    dirtyPathCount: 1,
    dirtyTreeHash: DIRTY_TREE_HASH_ONE,
  }));
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger({
    reviewedCheckout: {
      commit_sha: "test-current",
      dirty: true,
      dirty_paths_sha256: DIRTY_PATHS_HASH_ONE,
      dirty_tree_sha256: DIRTY_TREE_HASH_ONE,
      dirty_path_count: 1,
    },
  }));
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke());
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke());
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: true,
    dirtyPathsHash: DIRTY_PATHS_HASH_ONE,
    dirtyPathCount: 1,
    dirtyTreeHash: DIRTY_TREE_HASH_TWO,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-026 production readiness checks pass with required acceptance evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-complete-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, v2026PacketStamp());
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/auth-e2e.v2-026-staging-candidate-001.json`, v2026AuthE2ESmoke());
  await writeJson(root, `${evidenceDir}/rate-limit-capacity.v2-026-staging-candidate-001.json`, v2026RateLimitCapacitySmoke());
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());
  await writeV2026TrustedDrillArtifacts(root);

  const checks = await readiness.buildV2026EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
  });

  assert.equal(checks.every((check) => check.status === "pass"), true);
});

test("V2-026 production readiness rejects missing drill artifact content", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-missing-artifact-content-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, "# packet\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill());
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill());

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-PROVIDER-OUTAGE-DRILL").status, "fail");
  assert.equal(byCode.get("V2-026-ROLLBACK-DRILL").status, "fail");
});

test("V2-026 production readiness rejects placeholder drill artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-placeholder-artifacts-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, "# packet\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill({ placeholderArtifacts: true }));
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill({ placeholderArtifacts: true }));

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-PROVIDER-OUTAGE-DRILL").status, "fail");
  assert.equal(byCode.get("V2-026-ROLLBACK-DRILL").status, "fail");
});

test("V2-026 production readiness rejects drill queries not tied to declared metrics", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-026-ready-invalid-drill-queries-"));
  const packetPath = "docs/release/production-readiness/v2-026/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  await writeFixture(root, packetPath, "# packet\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2026VerificationLedger());
  await writeJson(root, `${evidenceDir}/db-gate.json`, v2026GateEvidence("db-gate"));
  await writeJson(root, `${evidenceDir}/api-gate.json`, v2026GateEvidence("api-gate"));
  await writeJson(root, `${evidenceDir}/observability-gate.json`, v2026GateEvidence("observability-gate"));
  await writeJson(root, `${evidenceDir}/security-gate.json`, v2026GateEvidence("security-gate"));
  await writeJson(root, `${evidenceDir}/staging-provider-outage-drill.json`, v2026ProviderOutageDrill({ invalidProviderMetricQuery: true }));
  await writeJson(root, `${evidenceDir}/staging-rollback-drill.json`, v2026RollbackDrill({ invalidRollbackMetricQuery: true }));
  await writeV2026TrustedDrillArtifacts(root, { invalidProviderMetricQuery: true, invalidRollbackMetricQuery: true });

  const checks = await readiness.buildV2026EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-026-PROVIDER-OUTAGE-DRILL").status, "fail");
  assert.equal(byCode.get("V2-026-ROLLBACK-DRILL").status, "fail");
});

test("V2-050 production readiness evidence checks block missing owner and rollback evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-missing-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  await writeFixture(root, packetPath, "# packet\n");

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-RELEASE-MANIFEST").status, "fail");
  assert.equal(byCode.get("V2-050-ROLLBACK-POINTER").status, "fail");
  assert.equal(byCode.get("V2-050-OWNER-APPROVALS").status, "fail");
});

test("V2-050 production readiness evidence checks reject stale commit evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-stale-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: old-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("old-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "old-sha" }));
  await writeJson(root, `${evidenceDir}/eas-rollout.fixture.json`, v2050EASRolloutFixture({ commitSha: "old-sha" }));
  await writeJson(root, `${evidenceDir}/mobile-release.fixture.json`, v2050MobileReleaseFixture({ commitSha: "old-sha" }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer());

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha" });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-050 production readiness evidence accepts immutable release candidate commit evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-immutable-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: rc-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("rc-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "rc-sha", immutableReleaseCandidate: true }));
  await writeJson(root, `${evidenceDir}/eas-rollout.fixture.json`, v2050EASRolloutFixture({ commitSha: "rc-sha" }));
  await writeJson(root, `${evidenceDir}/mobile-release.fixture.json`, v2050MobileReleaseFixture({ commitSha: "rc-sha" }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer({ commitSha: "rc-sha" }));

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha", checkoutDirty: true });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-CURRENT-CHECKOUT-EVIDENCE").status, "pass");
});

test("V2-050 checkout evidence rejects dirty working tree without immutable release candidate", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-dirty-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: current-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("current-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/mobile-release.fixture.json`, v2050MobileReleaseFixture({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/eas-rollout.fixture.json`, v2050EASRolloutFixture({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer({ commitSha: "current-sha" }));

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha", checkoutDirty: true });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-050 checkout evidence rejects stale material smoke and rollback artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-stale-material-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: current-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("current-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/owner-approvals.v2-050.json`, v2050OwnerApprovals("current-sha"));
  await writeJson(root, `${evidenceDir}/mobile-release.fixture.json`, v2050MobileReleaseFixture({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/eas-rollout.fixture.json`, v2050EASRolloutFixture({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/staging-smoke.v2-050-staging-candidate-001.json`, { spec_id: "V2-050", result: "passed", commit_sha: "old-sha" });
  await writeJson(root, `${evidenceDir}/rollback-drill.v2-050-staging-candidate-001.json`, { spec_id: "V2-050", result: "passed", commit_sha: "old-sha" });
  await writeJson(root, `${evidenceDir}/observability-smoke.fixture.json`, { commit_sha: "current-sha", privacy_classification: "internal_operational" });
  await writeJson(root, `${evidenceDir}/sunset-gate.fixture.json`, { commit_sha: "current-sha", privacy_threshold_met: true });
  await writeJson(root, `${evidenceDir}/admin-api.fixture.json`, { commit_sha: "current-sha", admin_api: true });
  await writeJson(root, `${evidenceDir}/audit-payload.fixture.json`, { commit_sha: "current-sha", audit_payload: true });
  await writeJson(root, `${evidenceDir}/api-ci-promotion.json`, v2050APIPromotion({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer({ commitSha: "current-sha" }));

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha" });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-CURRENT-CHECKOUT-EVIDENCE").status, "fail");
});

test("V2-050 production readiness evidence checks require independent owner approval evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-owner-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: current-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("current-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "current-sha", weakOwnerEvidence: true }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer());

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha" });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-OWNER-APPROVALS").status, "fail");
});

test("V2-050 production readiness evidence rejects dry-run owner IDs without independent approval artifact", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-dry-run-owner-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: current-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("current-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "current-sha", dryRunMintedOwnerSignoffs: true }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer());

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha" });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-OWNER-APPROVALS").status, "fail");
});

test("V2-050 rollback preservation requires exact generated-client artifact identities", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-rollback-artifacts-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: current-sha\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2050VerificationLedger("current-sha"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "current-sha" }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer({
    commitSha: "current-sha",
    generatedClientArtifacts: ["fake-a", "fake-b", "fake-c"],
  }));

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "current-sha" });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-050-ROLLBACK-PRESERVATION").status, "fail");
});

test("V2-050 production readiness evidence checks pass with manifest, owner, smoke, and rollback proof", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-ready-complete-"));
  const packetPath = "docs/release/production-readiness/v2-050/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeFixture(root, packetPath, "# packet\n\nCommit SHA: test-current\n");
  await writeJson(root, `${evidenceDir}/verification-commands.json`, {
    schema_version: "verification-command-evidence.v1",
    commit_sha: "test-current",
    commands: evidence.REQUIRED_V2_050_VERIFICATION_COMMANDS.map((command) => ({
      command,
      exit_code: 0,
      result: "passed",
      summary: `${command} passed`,
      started_at: "2026-06-29T00:00:00.000Z",
      ended_at: "2026-06-29T00:01:00.000Z",
      artifacts: [],
    })),
  });
  await writeJson(root, `${evidenceDir}/staging-smoke.v2-050-staging-candidate-001.json`, { spec_id: "V2-050", result: "passed", commit_sha: "test-current" });
  await writeJson(root, `${evidenceDir}/rollback-drill.v2-050-staging-candidate-001.json`, { spec_id: "V2-050", result: "passed", commit_sha: "test-current" });
  await writeJson(root, `${evidenceDir}/mobile-release.fixture.json`, v2050MobileReleaseFixture());
  await writeJson(root, `${evidenceDir}/eas-rollout.fixture.json`, v2050EASRolloutFixture());
  await writeJson(root, `${evidenceDir}/observability-smoke.fixture.json`, { commit_sha: "test-current", privacy_classification: "internal_operational" });
  await writeJson(root, `${evidenceDir}/sunset-gate.fixture.json`, { commit_sha: "test-current", privacy_threshold_met: true });
  await writeJson(root, `${evidenceDir}/admin-api.fixture.json`, { commit_sha: "test-current", admin_api: true });
  await writeJson(root, `${evidenceDir}/audit-payload.fixture.json`, { commit_sha: "test-current", audit_payload: true });
  await writeJson(root, `${evidenceDir}/api-ci-promotion.json`, v2050APIPromotion({ commitSha: "test-current" }));
  await writeJson(root, `${evidenceDir}/owner-approvals.v2-050.json`, v2050OwnerApprovals("test-current"));
  await writeJson(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`, v2050Manifest({ commitSha: "test-current" }));
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`, v2050RollbackPointer());

  const checks = await readiness.buildV2050EvidenceChecks(root, { packetPath, currentCommit: "test-current" });

  assert.equal(checks.every((check) => check.status === "pass"), true);
});

test("V2-050 release dry-run writes manifest and rollback pointer artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-050-dry-run-"));
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  await writeJson(root, `${evidenceDir}/staging-smoke.v2-050-staging-candidate-001.json`, { spec_id: "V2-050", result: "passed" });
  await writeJson(root, `${evidenceDir}/rollback-drill.v2-050-staging-candidate-001.json`, { spec_id: "V2-050", result: "passed" });
  await writeJson(root, `${evidenceDir}/rollback-drill.fixture.json`, v2050RollbackPointer());
  await writeJson(root, `${evidenceDir}/mobile-release.fixture.json`, { releases: [{ app: "customer", platform: "android", update_channel: "production", status: "production_active", store_url: "https://example.invalid/customer" }] });
  await writeJson(root, `${evidenceDir}/eas-rollout.fixture.json`, v2050EASRolloutFixture());
  await writeJson(root, `${evidenceDir}/observability-smoke.fixture.json`, { privacy_classification: "internal_operational" });
  await writeJson(root, `${evidenceDir}/sunset-gate.fixture.json`, { privacy_threshold_met: true });
  await writeJson(root, `${evidenceDir}/admin-api.fixture.json`, { admin_api: true });
  await writeJson(root, `${evidenceDir}/audit-payload.fixture.json`, { audit_payload: true });
  await writeJson(root, `${evidenceDir}/api-ci-promotion.json`, v2050APIPromotion());

  const result = spawnSync(process.execPath, [
    "--experimental-strip-types",
    join(process.cwd(), "scripts/repo/release-dry-run.ts"),
    "--spec",
    "V2-050",
    "--candidate",
    "v2-050-staging-candidate-001",
    "--env",
    "staging",
    "--report",
    "json",
  ], { cwd: root, encoding: "utf8" });

  assert.equal(result.status, 0, result.stdout || result.stderr);
  const manifest = JSON.parse(await readFile(join(root, `${evidenceDir}/release-manifest.v2-050-staging-candidate-001.json`), "utf8"));
  const pointer = JSON.parse(await readFile(join(root, `${evidenceDir}/rollback-pointer.v2-050-staging-candidate-001.json`), "utf8"));

  assert.equal(manifest.spec_id, "V2-050");
  assert.equal(pointer.commit_sha, manifest.commit_sha);
  assert.equal(manifest.production_enablement.status, "gated");
  assert.equal(manifest.production_enablement.evidence_scope, "dry_run_fixture");
  assert.equal(manifest.production_enablement.live_eas_device_lab_evidence_required, true);
  assert.equal(manifest.owner_signoffs.some((signoff) => signoff.role === "api_platform_owner" && signoff.status === "approved"), false);
  assert.equal(manifest.owner_signoffs.some((signoff) => signoff.role === "release_owner" && signoff.status === "approved"), false);
  assert.equal(manifest.owner_approval_evidence.path, "docs/release/production-readiness/v2-050/evidence/owner-approvals.v2-050.json");
  assert.equal(pointer.spec_id, "V2-050");
  assert.equal(pointer.preserved_evidence_tables.includes("api_compatibility_observation"), true);
});

test("V2-004 production readiness evidence rejects fixture-only staging smoke and rollback proof", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-ready-fixture-only-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  const evidenceDir = "docs/release/production-readiness/v2-004/evidence";
  await writeFixture(root, packetPath, v2004PacketStamp());
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2004VerificationLedger());
  await writeJson(root, `${evidenceDir}/smoke.fixture-v2-004-dashboard.dashboard.json`, v2004SmokeArtifact("dashboard"));
  await writeJson(root, `${evidenceDir}/smoke.fixture-v2-004-rollback.rollback.json`, v2004SmokeArtifact("rollback"));
  await writeJson(root, `${evidenceDir}/release-manifest.fixture-v2-004.json`, v2004ReleaseManifest());
  await writeJson(root, `${evidenceDir}/rollback-pointer.fixture-v2-004.json`, v2004RollbackPointer());

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-STAGING-SMOKE")?.status, "fail");
  assert.equal(byCode.get("V2-004-ROLLBACK-DRILL")?.status, "fail");
  assert.match(byCode.get("V2-004-STAGING-SMOKE")?.message ?? "", /trusted staging/i);
});

test("V2-004 requires the client platform reviewer identity from the slice plan", () => {
  assert.deepEqual(readiness.requiredReviewersForSpec("V2-004"), [
    "production-readiness-lead",
    "security-privacy",
    "sre-release",
    "client-platform",
    "commerce-platform",
  ]);
});

test("V2-004 review parser maps client platform review file without api-generated-client masking", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-client-platform-review-"));
  const reviewDir = "docs/release/production-readiness/v2-004/reviews";
  await writeFixture(root, `${reviewDir}/v2-004-client-platform-review.md`, "BLOCK_NOT_PRODUCTION_READY\n\n- [P0] client platform blocker\n");
  await writeFixture(root, `${reviewDir}/v2-004-api-generated-client-review.md`, "APPROVE_PRODUCTION_READY\n\nReviewer: api-generated-client\n");

  const reviews = await readiness.loadReviews(root, "V2-004");
  const clientPlatform = reviews.find((review) => review.reviewer === "client-platform");

  assert.equal(clientPlatform?.verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.equal(clientPlatform?.blockers.includes("client platform blocker"), true);
});

test("V2-004 required verification commands use trusted staging candidate names", () => {
  const commands = evidence.REQUIRED_V2_004_VERIFICATION_COMMANDS.join("\n");

  assert.match(commands, /repo:observability -- --spec V2-004 --report json --out docs\/release\/production-readiness\/v2-004\/evidence\/observability-gate\.json/);
  assert.match(commands, /launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode dashboard .*--request-id req_v2_004_dashboard_001/);
  assert.match(commands, /launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode rollback .*--request-id req_v2_004_rollback_001/);
  assert.match(commands, /repo:release-dry-run -- --spec V2-004 --candidate v2-004-staging-candidate-001 --env staging --report json/);
  assert.doesNotMatch(commands, /fixture-v2-004|fixture_v2_004/);
  assert.doesNotMatch(commands, /production-readiness:pack/);
});

test("V2-004 observability command writes the required deterministic artifact", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-observability-out-"));
  const outPath = "docs/release/production-readiness/v2-004/evidence/observability-gate.json";
  const script = join(process.cwd(), "scripts/repo/observability-gate.ts");

  const result = spawnSync(process.execPath, [
    "--experimental-strip-types",
    script,
    "--spec", "V2-004",
    "--report", "json",
    "--out", outPath,
  ], {
    cwd: root,
    encoding: "utf8",
  });

  const output = JSON.parse(result.stdout);
  const artifact = JSON.parse(await readFile(join(root, outPath), "utf8"));

  assert.deepEqual(artifact, output);
  assert.equal(output.spec_id, "V2-004");
  assert.equal(typeof output.reviewed_checkout, "object");
  assert.equal(result.status, output.status === "fail" ? 1 : 0);
});

test("V2-004 checkout stamp ignores first-time observability artifact carrier", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-observability-carrier-"));
  spawnSync("git", ["init"], { cwd: root });
  await writeFixture(root, "README.md", "carrier test\n");
  spawnSync("git", ["add", "README.md"], { cwd: root });
  spawnSync("git", ["-c", "user.name=Zapna Test", "-c", "user.email=zapna-test@example.invalid", "commit", "-m", "init"], { cwd: root });

  const before = await readiness.currentV2004ReviewedCheckout(root);
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/observability-gate.json", {
    schema_version: "gate-output.v1",
    gate: "repo:observability",
    status: "pass",
    result: "passed",
    reviewed_checkout: before,
  });
  const after = await readiness.currentV2004ReviewedCheckout(root);

  assert.deepEqual(after, before);
});

test("V2-004 reviewer packet does not require prior packet-build evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-pack-bootstrap-"));
  const evidenceDir = "docs/release/production-readiness/v2-004/evidence";
  const ledger = v2004VerificationLedger({
    commands: pack.requiredCommandsForSpec("V2-004")
      .filter((command) => !command.includes("production-readiness:pack")),
  });
  await writeJson(root, `${evidenceDir}/verification-commands.json`, ledger);

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
});

test("V2-004 reviewer packet ignores stale non-required packet-build ledger rows", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-pack-stale-extra-"));
  const evidenceDir = "docs/release/production-readiness/v2-004/evidence";
  const ledger = v2004VerificationLedger();
  ledger.commands.push({
    command: "corepack pnpm production-readiness:pack -- --spec V2-004 --out docs/release/production-readiness/v2-004/reviewer-packet.md",
    exit_code: 1,
    result: "failed",
    summary: "stale self-attestation row from an older ledger",
    artifacts: [],
  });
  await writeJson(root, `${evidenceDir}/verification-commands.json`, ledger);

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
});

test("V2-004 reviewer packet prompts the plan-required client platform reviewer", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-packet-client-platform-"));
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/verification-commands.json", v2004VerificationLedger());

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
  const packet = await readFile(join(root, result.out), "utf8");
  assert.match(packet, /- client-platform:/);
  assert.doesNotMatch(packet, /- api-generated-client:/);
});

test("V2-004 reviewer packet points reviewers at trusted candidate evidence instead of fixture-era proof", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-packet-candidate-evidence-"));
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/verification-commands.json", v2004VerificationLedger());

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
  const packet = await readFile(join(root, result.out), "utf8");
  assert.match(packet, /Staging dashboard smoke: docs\/release\/production-readiness\/v2-004\/evidence\/smoke\.req_v2_004_dashboard_001\.dashboard\.json/);
  assert.match(packet, /Staging rollback smoke: docs\/release\/production-readiness\/v2-004\/evidence\/smoke\.req_v2_004_rollback_001\.rollback\.json/);
  assert.match(packet, /Rollback drill: docs\/release\/production-readiness\/v2-004\/evidence\/rollback-drill\.v2-004-staging-candidate-001\.json/);
  assert.match(packet, /Release dry-run manifest: docs\/release\/production-readiness\/v2-004\/evidence\/release-manifest\.v2-004-staging-candidate-001\.json/);
  assert.match(packet, /Rollback pointer: docs\/release\/production-readiness\/v2-004\/evidence\/rollback-pointer\.v2-004-staging-candidate-001\.json/);
  assert.doesNotMatch(packet, /Smoke fixture|Rollback fixture|fixture drill evidence|fixture-v2-004|release-manifest\.fixture-v2-004|rollback-pointer\.fixture-v2-004|staging-smoke\.fixture|rollback-drill\.fixture/);
});

test("V2-004 reviewer packet renders failed trusted staging commands as blocking evidence", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-packet-failed-staging-evidence-"));
  const ledger = v2004VerificationLedger();
  for (const entry of ledger.commands) {
    if (entry.command.includes("launch:smoke")) {
      entry.exit_code = 1;
      entry.result = "failed";
      entry.status = "fail";
      entry.summary = "Failed: trusted staging evidence is still missing.";
      entry.artifacts.push("docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json");
      entry.artifacts.push("docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json");
    }
  }
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/verification-commands.json", ledger);

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
  const packet = await readFile(join(root, result.out), "utf8");
  assert.match(packet, /\| `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_004_dashboard_001` \| 1 \| failed \| Failed: trusted staging evidence is still missing\./);
  assert.match(packet, /\| `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_004_rollback_001` \| 1 \| failed \| Failed: trusted staging evidence is still missing\./);
  assert.match(packet, /smoke\.req_v2_004_dashboard_001\.dashboard\.json/);
  assert.match(packet, /smoke\.req_v2_004_rollback_001\.rollback\.json/);
  assert.doesNotMatch(packet, /staging-smoke\.fixture|rollback-drill\.fixture/);
  assert.doesNotMatch(packet, /Dashboard smoke passed|Rollback smoke passed/);
});

test("V2-004 reviewer packet omits legacy fixture evidence paths from git file lists", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-packet-git-list-filter-"));
  spawnSync("git", ["init"], { cwd: root });
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/verification-commands.json", v2004VerificationLedger());
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json", { stale: true });
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/smoke.fixture-v2-004-dashboard.dashboard.json", { stale: true });
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json", { stale: true });

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
  const packet = await readFile(join(root, result.out), "utf8");
  assert.match(packet, /smoke\.req_v2_004_dashboard_001\.dashboard\.json/);
  assert.match(packet, /release-manifest\.v2-004-staging-candidate-001\.json/);
  assert.doesNotMatch(packet, /staging-smoke\.fixture|smoke\.fixture-v2-004|release-manifest\.fixture-v2-004/);
});

test("V2-004 production readiness rejects stale checkout stamps on material evidence artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-ready-stale-material-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  await writeV2004CandidateEvidenceSet(root, {
    artifactCommitSha: "stale-sha",
    artifactReviewedCheckout: v2004CheckoutStamp({ commitSha: "stale-sha" }),
  });

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-CURRENT-CHECKOUT-EVIDENCE")?.status, "fail");
});

test("V2-004 production readiness scans material evidence, packet, and reviews for sensitive values", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-ready-sensitive-evidence-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  await writeV2004CandidateEvidenceSet(root, {
    packetContent: `${v2004PacketStamp()}\nSynthetic support line leaked +919876543210 and bearer token Bearer test_token_1234567890\n`,
    observabilityOverrides: { raw_otp: "otp=123456" },
    manifestOverrides: { payment_identifier: "pay_test_29QQoUBi66xm2f" },
  });
  await writeFixture(
    root,
    "docs/release/production-readiness/v2-004/reviews/v2-004-security-privacy-review.md",
    "BLOCK_NOT_PRODUCTION_READY\n\nfull_address: 12 MG Road, Bengaluru 560001\n",
  );

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-EVIDENCE-PRIVACY")?.status, "fail");
});

test("V2-004 privacy scan permits loopback addresses in local verification commands", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-ready-loopback-evidence-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  await writeV2004CandidateEvidenceSet(root);

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-EVIDENCE-PRIVACY")?.status, "pass");
});

test("V2-004 production readiness rejects staging-looking smoke without backing export artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-ready-missing-export-artifacts-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  await writeV2004CandidateEvidenceSet(root, { writeTrustedBackingArtifacts: false });

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-STAGING-SMOKE")?.status, "fail");
  assert.equal(byCode.get("V2-004-ROLLBACK-DRILL")?.status, "fail");
});

test("V2-004 production readiness consumes repo observability gate output artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-repo-observability-artifact-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  await writeV2004CandidateEvidenceSet(root, {
    observabilityOverrides: {
      schema_version: "gate-output.v1",
      gate: "repo:observability",
      gate_id: "repo-observability",
      command: "node scripts/repo/observability-gate.ts -- --spec V2-004 --report json --out docs/release/production-readiness/v2-004/evidence/observability-gate.json",
    },
  });

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-OBSERVABILITY-GATE")?.status, "pass");
});

test("V2-004 approval reviews require exact first-line verdict and trusted attestation", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-review-attestation-"));
  const reviewDir = "docs/release/production-readiness/v2-004/reviews";
  await writeFixture(root, `${reviewDir}/v2-004-security-privacy-review.md`, [
    "APPROVE_PRODUCTION_READY",
    "",
    "Reviewer: security-privacy",
    "Reviewer Actor: independent-reviewer",
    "Reviewed At: 2026-07-01T00:00:00.000Z",
    "Reviewed Packet SHA256: sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "Review Source: local_fixture_review",
    "Independence Attestation: independent reviewer",
    "",
  ].join("\n"));

  const reviews = await readiness.loadReviews(root, "V2-004");
  const result = readiness.evaluateProductionReadiness({
    reviews,
    requiredReviewers: ["security-privacy"],
  });

  assert.equal(result.verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.equal(result.blockers.some((blocker) => blocker.includes("trusted attestation")), true);
});

test("V2-004 reviewer packet stays base-only and excludes V2-050 meta route scope", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-packet-base-only-"));
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/verification-commands.json", v2004VerificationLedger());

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });

  assert.equal(result.ok, true, result.errors.join("\n"));
  const packet = await readFile(join(root, result.out), "utf8");
  assert.doesNotMatch(packet, /\/v1\/_meta/);
  assert.doesNotMatch(packet, /V2-050 \/v1\/_meta/);
});

test("V2-004 pack-generated reviewer packet satisfies checkout evidence binding", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-004-packet-checkout-binding-"));
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  await writeV2004CandidateEvidenceSet(root);

  const result = await pack.buildReviewerPacket({ root, spec: "V2-004" });
  assert.equal(result.ok, true, result.errors.join("\n"));

  const checks = await readiness.buildV2004EvidenceChecks(root, {
    packetPath,
    currentCommit: "test-current",
    checkoutDirty: false,
    dirtyPathsHash: EMPTY_DIRTY_PATHS_HASH,
    dirtyTreeHash: EMPTY_DIRTY_TREE_HASH,
    dirtyPathCount: 0,
  });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  assert.equal(byCode.get("V2-004-CURRENT-CHECKOUT-EVIDENCE")?.status, "pass");
});

test("V2-033 readiness fails closed for every production prerequisite", async () => {
  const cases = new Map([
    ["pilot-csv", "V2-033-PILOT-CSV"],
    ["pilot-xlsx", "V2-033-PILOT-XLSX"],
    ["v2-029", "V2-033-V2-029-PRODUCTION-READINESS"],
    ["roles", "V2-033-V2-004-ROLE-PROVISIONING"],
    ["paired-reviews", "V2-033-PAIRED-REVIEWS"],
    ["integration", "V2-033-INTEGRATION-EVIDENCE"],
    ["rls-atomicity", "V2-033-RLS-ATOMICITY"],
    ["xlsx", "V2-033-XLSX-SAFETY"],
    ["contracts", "V2-033-API-CONTRACTS"],
    ["privacy", "V2-033-PRIVACY"],
    ["rollback", "V2-033-ROLLBACK"],
    ["forbidden", "V2-033-FORBIDDEN-SCOPE"],
    ["final-review", "V2-033-FINAL-REVIEW"],
  ]);

  for (const [missing, expectedCode] of cases) {
    const root = await mkdtemp(join(tmpdir(), `zapna-v2033-${missing}-`));
    const fixture = await writeV2033ReadinessFixture(root, { missing });
    const checks = await readiness.buildV2033EvidenceChecks(root, {
      packetPath: fixture.packetPath,
      currentCheckout: fixture.checkout,
      ...fixture.authorityOptions,
    });
    assert.equal(checks.find((check) => check.code === expectedCode)?.status, "fail", `${missing} must fail closed`);
  }
});

test("V2-033 readiness rejects conditional self-review and stale checkout binding", async () => {
  const conditionalRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-conditional-"));
  const conditional = await writeV2033ReadinessFixture(conditionalRoot, { conditionalReview: true });
  let checks = await readiness.buildV2033EvidenceChecks(conditionalRoot, {
    packetPath: conditional.packetPath,
    currentCheckout: conditional.checkout,
    ...conditional.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-FINAL-REVIEW")?.status, "fail");

  const selfRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-self-review-"));
  const self = await writeV2033ReadinessFixture(selfRoot, { selfReview: true });
  checks = await readiness.buildV2033EvidenceChecks(selfRoot, {
    packetPath: self.packetPath,
    currentCheckout: self.checkout,
    ...self.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-FINAL-REVIEW")?.status, "fail");

  const staleRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-stale-checkout-"));
  const stale = await writeV2033ReadinessFixture(staleRoot);
  checks = await readiness.buildV2033EvidenceChecks(staleRoot, {
    packetPath: stale.packetPath,
    currentCheckout: { ...stale.checkout, commit_sha: "different-head" },
    ...stale.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-CURRENT-CHECKOUT-EVIDENCE")?.status, "fail");
});

test("V2-033 readiness accepts a complete checkout-bound trusted evidence set", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-complete-"));
  const fixture = await writeV2033ReadinessFixture(root);
  const checks = await readiness.buildV2033EvidenceChecks(root, {
    packetPath: fixture.packetPath,
    currentCheckout: fixture.checkout,
    ...fixture.authorityOptions,
  });

  assert.deepEqual(checks.filter((check) => check.status === "fail"), []);
});

test("V2-033 signed final review binds the ledger and gate artifacts", async () => {
  for (const target of ["ledger", "gate-and-ledger"]) {
    const root = await mkdtemp(join(tmpdir(), `zapna-v2033-signed-${target}-`));
    const fixture = await writeV2033ReadinessFixture(root);
    const ledgerPath = "docs/release/production-readiness/v2-033/verification-commands.json";
    const ledger = JSON.parse(await readFile(join(root, ledgerPath), "utf8"));

    if (target === "ledger") {
      ledger.commands[0].summary = "changed after independent review with failed=0";
    } else {
      const gatePath = "docs/release/production-readiness/v2-033/evidence/observability-gate.json";
      const gate = JSON.parse(await readFile(join(root, gatePath), "utf8"));
      gate.checks[0].message = "Changed after independent review.";
      await writeJson(root, gatePath, gate);
      const entry = ledger.commands.find((candidate) => candidate.command.includes("repo:observability"));
      entry.artifact_sha256 = `sha256:${createHash("sha256").update(await readFile(join(root, gatePath))).digest("hex")}`;
    }
    await writeJson(root, ledgerPath, ledger);

    const checks = await readiness.buildV2033EvidenceChecks(root, {
      packetPath: fixture.packetPath,
      currentCheckout: fixture.checkout,
      ...fixture.authorityOptions,
    });
    assert.equal(checks.find((check) => check.code === "V2-033-FINAL-REVIEW")?.status, "fail", target);
  }
});

test("V2-033 checkout stamp ignores only the signed packet digest cycle", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-checkout-cycle-"));
  for (const args of [
    ["init"],
    ["config", "user.email", "test@example.invalid"],
    ["config", "user.name", "Zapna Test"],
  ]) {
    const result = spawnSync("git", args, { cwd: root, encoding: "utf8" });
    assert.equal(result.status, 0, result.stderr);
  }
  await writeFixture(root, "seed.txt", "seed\n");
  for (const args of [["add", "seed.txt"], ["commit", "-m", "seed"]]) {
    const result = spawnSync("git", args, { cwd: root, encoding: "utf8" });
    assert.equal(result.status, 0, result.stderr);
  }

  const reviewPath = "docs/release/production-readiness/v2-033/reviews/21-production-readiness/review.md";
  const review = (packetDigest, reviewer = "reviewer:v2-033-independent") => `# V2-033 Final Review

Reviewer Actor: ${reviewer}
Implementation Owner: implementation-owner:v2-033
Reviewed Packet SHA256: sha256:${packetDigest}
Verdict: APPROVE_PRODUCTION_READY
`;
  await writeFixture(root, reviewPath, review("a".repeat(64)));
  const first = await readiness.currentV2033ReviewedCheckout(root);
  await writeFixture(root, reviewPath, review("b".repeat(64)));
  const second = await readiness.currentV2033ReviewedCheckout(root);
  assert.equal(second.dirty_tree_sha256, first.dirty_tree_sha256);

  await writeFixture(root, reviewPath, review("b".repeat(64), "reviewer:changed"));
  const changedReviewer = await readiness.currentV2033ReviewedCheckout(root);
  assert.notEqual(changedReviewer.dirty_tree_sha256, second.dirty_tree_sha256);
});

test("V2-033 stage-use override writes a blocked packet instead of certifying production", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-stage-override-"));
  const result = await pack.buildReviewerPacket({ root, spec: "V2-033" });

  assert.equal(result.ok, false);
  assert.equal(result.packetWritten, true);
  const packetContent = await readFile(join(root, result.out), "utf8");
  assert.match(packetContent, /BLOCK_NOT_PRODUCTION_READY/);
  assert.match(packetContent, /stage-use override/i);
  assert.match(packetContent, /does not authorize production/i);
  assert.match(packetContent, /Representative pilot CSV evidence requires the protected signed external manifest/i);
  assert.match(packetContent, /stage-use override does not replace protected signed independent V2-029 production-readiness proof/i);
});

test("V2-033 readiness rejects self-authored authority, hostile signed evidence, stale artifact digests, and fabricated review", async () => {
  const selfAuthoredRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-self-authored-evidence-"));
  const selfAuthored = await writeV2033ReadinessFixture(selfAuthoredRoot, { omitExternalAuthority: true });
  let checks = await readiness.buildV2033EvidenceChecks(selfAuthoredRoot, {
    packetPath: selfAuthored.packetPath,
    currentCheckout: selfAuthored.checkout,
    ...selfAuthored.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-PILOT-CSV")?.status, "fail");

  for (const options of [
    { externalManifestExtra: { email: "operator@example.com" } },
    { externalArtifactExtra: { operator_email: "operator@example.com" } },
    { wrongExternalKey: true },
    { wrongExternalDigest: true },
  ]) {
    const root = await mkdtemp(join(tmpdir(), "zapna-v2033-hostile-authority-"));
    const fixture = await writeV2033ReadinessFixture(root, options);
    checks = await readiness.buildV2033EvidenceChecks(root, {
      packetPath: fixture.packetPath,
      currentCheckout: fixture.checkout,
      ...fixture.authorityOptions,
    });
    assert.equal(checks.find((check) => check.code === "V2-033-PILOT-CSV")?.status, "fail");
  }

  const changedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-changed-gate-evidence-"));
  const changed = await writeV2033ReadinessFixture(changedRoot);
  await writeJson(changedRoot, "docs/release/production-readiness/v2-033/evidence/observability-gate.json", {
    schema_version: "gate-output.v1",
    spec_id: "V2-033",
    gate: "observability",
    status: "pass",
    result: "passed",
    summary: { passed: 2, failed: 0 },
    checks: [{ code: "OBSERVABILITY-PASS", status: "pass" }],
    reviewed_checkout: changed.checkout,
  });
  checks = await readiness.buildV2033EvidenceChecks(changedRoot, {
    packetPath: changed.packetPath,
    currentCheckout: changed.checkout,
    ...changed.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-REPOSITORY-EVIDENCE-DIGESTS")?.status, "fail");
  const changedLedgerPath = "docs/release/production-readiness/v2-033/verification-commands.json";
  const changedLedger = JSON.parse(await readFile(join(changedRoot, changedLedgerPath), "utf8"));
  const changedObservability = await readFile(join(changedRoot, "docs/release/production-readiness/v2-033/evidence/observability-gate.json"));
  const observabilityEntry = changedLedger.commands.find((entry) => entry.command.includes("repo:observability"));
  observabilityEntry.artifact_sha256 = `sha256:${createHash("sha256").update(changedObservability).digest("hex")}`;
  await writeJson(changedRoot, changedLedgerPath, changedLedger);
  checks = await readiness.buildV2033EvidenceChecks(changedRoot, {
    packetPath: changed.packetPath,
    currentCheckout: changed.checkout,
    ...changed.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-REPOSITORY-EVIDENCE-DIGESTS")?.status, "pass");
  assert.equal(checks.find((check) => check.code === "V2-033-PRIVACY")?.status, "fail");

  const fabricatedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-fabricated-review-"));
  const fabricated = await writeV2033ReadinessFixture(fabricatedRoot, { omitReviewAuthority: true });
  checks = await readiness.buildV2033EvidenceChecks(fabricatedRoot, {
    packetPath: fabricated.packetPath,
    currentCheckout: fabricated.checkout,
    ...fabricated.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-FINAL-REVIEW")?.status, "fail");

  const changedPacketRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-changed-review-packet-"));
  const changedPacket = await writeV2033ReadinessFixture(changedPacketRoot);
  await writeFixture(changedPacketRoot, changedPacket.packetPath, "# replaced after protected review\n");
  checks = await readiness.buildV2033EvidenceChecks(changedPacketRoot, {
    packetPath: changedPacket.packetPath,
    currentCheckout: changedPacket.checkout,
    ...changedPacket.authorityOptions,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-FINAL-REVIEW")?.status, "fail");

  for (const options of [
    { wrongReviewKey: true },
    { wrongReviewDigest: true },
    { sameReviewTrustRoot: true },
  ]) {
    const root = await mkdtemp(join(tmpdir(), "zapna-v2033-hostile-review-"));
    const fixture = await writeV2033ReadinessFixture(root, options);
    checks = await readiness.buildV2033EvidenceChecks(root, {
      packetPath: fixture.packetPath,
      currentCheckout: fixture.checkout,
      ...fixture.authorityOptions,
    });
    assert.equal(checks.find((check) => check.code === "V2-033-FINAL-REVIEW")?.status, "fail");
  }
});

test("V2-033 pack command succeeds when it writes an explicit blocked packet", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-blocked-pack-command-"));
  const packetPath = "docs/release/production-readiness/v2-033/reviewer-packet.md";
  const result = spawnSync(process.execPath, [
    "--experimental-strip-types",
    join(process.cwd(), "scripts/repo/production-readiness-pack.ts"),
    "--spec", "V2-033",
    "--out", packetPath,
  ], { cwd: root, encoding: "utf8" });

  assert.equal(result.status, 0, result.stderr || result.stdout);
  assert.equal(JSON.parse(result.stdout).status, "pass");
  assert.match(await readFile(join(root, packetPath), "utf8"), /BLOCK_NOT_PRODUCTION_READY/);
});

test("V2-033 packet generation does not require its own future pack and final-gate ledger rows", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-pre-review-pack-"));
  const fixture = await writeV2033ReadinessFixture(root, { prePacketLedger: true });
  const result = await pack.buildReviewerPacket({
    root,
    spec: "V2-033",
    out: fixture.packetPath,
    v2033Authority: fixture.authorityOptions,
  });

  assert.equal(result.ok, true, result.errors.join("\n"));
  assert.match(await readFile(join(root, fixture.packetPath), "utf8"), /READY_FOR_INDEPENDENT_REVIEW/);
});

test("V2-033 compatibility classifies only protected evidence as production-only", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-"));
  const fixture = await writeV2033CompatibilityFixture(root);
  const checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, {
    currentCheckout: fixture.checkout,
  });
  const result = readiness.classifyV2033CompatibilityChecks(checks);

  assert.equal(result.slice_scope_verdict, "APPROVE_SLICE_SCOPE");
  assert.equal(result.production_readiness_verdict, "BLOCK_NOT_PRODUCTION_READY");
  assert.deepEqual(result.slice_blockers, []);
  assert.deepEqual(result.production_only_blockers.sort(), [
    "V2-033-FINAL-ATTESTATION",
    "V2-033-PILOT-CSV",
    "V2-033-PILOT-XLSX",
    "V2-033-ROLLBACK",
    "V2-033-V2-004-ROLE-PROVISIONING",
    "V2-033-V2-029-PRODUCTION-READINESS",
  ].sort());
});

test("V2-033 compatibility rejects missing paired reviews, wrong groups, self-review, stale contracts, and non-allowlisted blockers", async () => {
  for (const review of ["23", "25", "26", "28", "30"]) {
    const root = await mkdtemp(join(tmpdir(), `zapna-v2033-compatibility-review-${review}-`));
    const fixture = await writeV2033CompatibilityFixture(root, { omitReview: review });
    const checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, { currentCheckout: fixture.checkout });
    assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE", review);
  }

  for (const options of [
    { wrongReviewGroup: true },
    { selfReview: true },
    { mismatchedRuntimeEnum: true },
    { onlyOneFixtureKind: true },
    { verdictBlockers: ["V2-033-REPOSITORY-RELABELLED"] },
  ]) {
    const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-hostile-"));
    const fixture = await writeV2033CompatibilityFixture(root, options);
    const checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, { currentCheckout: fixture.checkout });
    assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE", JSON.stringify(options));
  }
});

test("V2-033 compatibility requires exact reviewer models, xhigh effort, and non-empty identities", async () => {
  const validForensic = { model: "codex-auto-review", effort: "xhigh", actor: "reviewer:forensic" };
  const validAuthority = { model: "gpt-5.6-terra", effort: "xhigh", actor: "reviewer:authority" };
  const hostile = [
    { forensicReviewer: { ...validForensic, model: "gpt-5.6-sol" } },
    { forensicReviewer: { effort: "xhigh", actor: validForensic.actor } },
    { forensicReviewer: { ...validForensic, effort: "high" } },
    { forensicReviewer: { model: validForensic.model, actor: validForensic.actor } },
    { authorityReviewer: { ...validAuthority, model: "gpt-5.6-sol" } },
    { authorityReviewer: { effort: "xhigh", actor: validAuthority.actor } },
    { authorityReviewer: { ...validAuthority, effort: "high" } },
    { authorityReviewer: { model: validAuthority.model, actor: validAuthority.actor } },
    { forensicReviewer: { ...validForensic, actor: "" } },
    { forensicReviewer: { model: validForensic.model, effort: validForensic.effort } },
    { authorityReviewer: { ...validAuthority, actor: "" } },
    { authorityReviewer: { model: validAuthority.model, effort: validAuthority.effort } },
    { implementationOwner: "" },
    { implementationOwner: undefined },
  ];
  for (const options of hostile) {
    const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-reviewer-hostile-"));
    const fixture = await writeV2033CompatibilityFixture(root, options);
    const checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, { currentCheckout: fixture.checkout });
    assert.equal(checks.find((check) => check.code === "V2-033-COMPATIBILITY-FINAL-REVIEW")?.status, "fail", JSON.stringify(options));
    assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE", JSON.stringify(options));
  }
});

test("V2-033 compatibility reads Plan 32 and does not fall back to stale Plan 21", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-plan32-"));
  const fixture = await writeV2033CompatibilityFixture(root, { writeStalePlan21: true });
  let checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, { currentCheckout: fixture.checkout });
  assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "APPROVE_SLICE_SCOPE");

  await writeFixture(root, "docs/release/production-readiness/v2-033/reviews/32-import-kind-final/review.md", "BLOCK_SLICE_SCOPE\n");
  checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, { currentCheckout: fixture.checkout });
  assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE");
});

test("V2-033 compatibility requires a packet bound to the current checkout and ledger", async () => {
  for (const mutation of ["missing", "stale-checkout", "stale-ledger"]) {
    const root = await mkdtemp(join(tmpdir(), `zapna-v2033-compatibility-packet-${mutation}-`));
    const fixture = await writeV2033CompatibilityFixture(root);
    const packetPath = "docs/release/production-readiness/v2-033/reviewer-packet.md";
    if (mutation === "missing") {
      await rm(join(root, packetPath));
    } else if (mutation === "stale-checkout") {
      const packet = await readFile(join(root, packetPath), "utf8");
      await writeFixture(root, packetPath, packet.replace(
        v2032CheckoutStampLine(fixture.checkout),
        v2032CheckoutStampLine({ ...fixture.checkout, commit_sha: "b".repeat(40) }),
      ));
    } else {
      const ledgerPath = "docs/release/production-readiness/v2-033/verification-commands.json";
      const ledger = JSON.parse(await readFile(join(root, ledgerPath), "utf8"));
      ledger.commands[0].summary = "fresh successful evidence with failed=0";
      await writeJson(root, ledgerPath, ledger);
    }
    const checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, {
      packetPath,
      currentCheckout: fixture.checkout,
    });
    assert.equal(checks.find((check) => check.code === "V2-033-COMPATIBILITY-PACKET")?.status, "fail", mutation);
    assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE", mutation);
  }
});

test("V2-033 compatibility packet allows only the independent-review self-cycle to remain pending", async () => {
  const pendingRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-pending-"));
  await writeV2033CompatibilityFixture(pendingRoot, { omitPlan32: true });
  let result = await pack.buildReviewerPacket({
    root: pendingRoot,
    spec: "V2-033",
    scope: "current-spec-compatibility",
  });
  assert.equal(result.ok, true, result.errors.join("\n"));
  assert.match(await readFile(join(pendingRoot, result.out), "utf8"), /Slice Scope Verdict: PENDING_INDEPENDENT_REVIEW/);

  const blockedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-packet-blocked-"));
  await writeV2033CompatibilityFixture(blockedRoot, { verdictBlockers: ["V2-033-REPOSITORY-RELABELLED"] });
  result = await pack.buildReviewerPacket({
    root: blockedRoot,
    spec: "V2-033",
    scope: "current-spec-compatibility",
  });
  assert.equal(result.ok, false);
  assert.match(await readFile(join(blockedRoot, result.out), "utf8"), /Slice Scope Verdict: BLOCK_SLICE_SCOPE/);

  for (const options of [
    { sliceScopeVerdict: "BLOCK_SLICE_SCOPE" },
    { unresolvedFindings: { P0: 0, P1: 0, P2: 1 } },
  ]) {
    const reviewedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-packet-negative-review-"));
    await writeV2033CompatibilityFixture(reviewedRoot, options);
    result = await pack.buildReviewerPacket({
      root: reviewedRoot,
      spec: "V2-033",
      scope: "current-spec-compatibility",
    });
    assert.equal(result.ok, false, JSON.stringify(options));
    const packet = await readFile(join(reviewedRoot, result.out), "utf8");
    assert.match(packet, /Slice Scope Verdict: BLOCK_SLICE_SCOPE/);
    assert.doesNotMatch(packet, /Slice Scope Verdict: PENDING_INDEPENDENT_REVIEW/);
  }
});

test("V2-033 compatibility packet bootstraps without only its own command while the final gate requires it", async () => {
  const packetCommand = evidence.REQUIRED_V2_033_COMPATIBILITY_COMMANDS.at(-1);
  const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-packet-bootstrap-"));
  const fixture = await writeV2033CompatibilityFixture(root, { omitVerificationCommand: packetCommand });
  const packetPath = "docs/release/production-readiness/v2-033/reviewer-packet.md";
  await rm(join(root, packetPath));

  let checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, {
    packetPath,
    currentCheckout: fixture.checkout,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-COMPATIBILITY-PACKET")?.status, "fail");

  const result = await pack.buildReviewerPacket({
    root,
    spec: "V2-033",
    scope: "current-spec-compatibility",
  });
  assert.equal(result.ok, true, result.errors.join("\n"));

  checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, {
    packetPath: result.out,
    currentCheckout: fixture.checkout,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-COMPATIBILITY-PACKET")?.status, "pass");
  assert.equal(checks.find((check) => check.code === "V2-033-COMPATIBILITY-VERIFICATION")?.status, "fail");
  assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE");
});

test("V2-033 compatibility packet rejects every omitted non-self command", async () => {
  for (const command of evidence.REQUIRED_V2_033_COMPATIBILITY_PRE_PACKET_COMMANDS) {
    const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-packet-hostile-"));
    await writeV2033CompatibilityFixture(root, { omitVerificationCommand: command });
    const result = await pack.buildReviewerPacket({
      root,
      spec: "V2-033",
      scope: "current-spec-compatibility",
    });
    assert.equal(result.ok, false, command);
    assert.equal(result.classification.slice_blockers.includes("V2-033-COMPATIBILITY-VERIFICATION"), true, command);
  }
});

test("V2-033 compatibility requires supplied detached attestation semantics to match Plan 32", async () => {
  const matchingRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-attestation-matching-"));
  const matchingFixture = await writeV2033CompatibilityFixture(matchingRoot);
  const matchingPacketPath = "docs/release/production-readiness/v2-033/reviewer-packet.md";
  await writeFixture(matchingRoot, matchingPacketPath, "# compatibility packet\n");
  const matchingAuthority = await writeV2033CompatibilityReviewAuthority(matchingRoot, matchingPacketPath);
  let checks = await readiness.buildV2033CompatibilityEvidenceChecks(matchingRoot, {
    packetPath: matchingPacketPath,
    currentCheckout: matchingFixture.checkout,
    finalReviewAuthority: matchingAuthority.config,
  });
  assert.equal(checks.find((check) => check.code === "V2-033-FINAL-ATTESTATION-INTEGRITY")?.status, "pass");

  for (const manifestOverride of [
    { reviewer_subject: "reviewer:contradictory" },
    { implementation_owner_subject: "implementation-owner:other" },
    { forensic_reviewer_model: "gpt-5.6-sol" },
    { forensic_reviewer_effort: "high" },
    { authority_reviewer_model: "gpt-5.6-sol" },
    { authority_reviewer_effort: "high" },
    { slice_scope_verdict: "BLOCK_SLICE_SCOPE" },
    { production_readiness_verdict: "APPROVE_PRODUCTION_READY" },
    { production_only_blockers: ["V2-033-PILOT-CSV"] },
  ]) {
    const root = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-attestation-mismatch-"));
    const fixture = await writeV2033CompatibilityFixture(root);
    const packetPath = "docs/release/production-readiness/v2-033/reviewer-packet.md";
    await writeFixture(root, packetPath, "# compatibility packet\n");
    const authority = await writeV2033CompatibilityReviewAuthority(root, packetPath, manifestOverride);
    checks = await readiness.buildV2033CompatibilityEvidenceChecks(root, {
      packetPath,
      currentCheckout: fixture.checkout,
      finalReviewAuthority: authority.config,
    });
    assert.equal(checks.find((check) => check.code === "V2-033-FINAL-ATTESTATION-INTEGRITY")?.status, "fail", JSON.stringify(manifestOverride));
    assert.equal(readiness.classifyV2033CompatibilityChecks(checks).slice_scope_verdict, "BLOCK_SLICE_SCOPE");
  }
});

async function writeFixture(root, path, content) {
  await mkdir(join(root, path, ".."), { recursive: true });
  await writeFile(join(root, path), content);
}

async function writeJson(root, path, value) {
  await writeFixture(root, path, `${JSON.stringify(value, null, 2)}\n`);
}

async function writeV2033CompatibilityFixture(root, options = {}) {
  const sourceRoot = process.cwd();
  const checkout = v2032CheckoutStamp({ commitSha: "a".repeat(40) });
  const copiedPaths = [
    "scripts/repo/production-readiness-gate.ts",
    "services/core/internal/importparser/types.go",
    "packages/api-client-ts/src/generated/core.ts",
    "packages/api-contracts/openapi/core-service.v1.openapi.json",
    "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
    "docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json",
    "services/core/internal/importparser/testdata/csv/manifest.json",
    "services/core/internal/importparser/testdata/xlsx/manifest.json",
    "services/core/internal/importparser/testdata/csv/stock_kind.csv",
    "services/core/internal/importparser/testdata/csv/fresh_produce_kind.csv",
    "services/core/internal/importparser/testdata/xlsx/stock_kind.xlsx",
    "services/core/internal/importparser/testdata/xlsx/fresh_produce_kind.xlsx",
  ];
  for (const path of copiedPaths) {
    await writeFixture(root, path, await readFile(join(sourceRoot, path)));
  }
  if (options.wrongReviewGroup) {
    const path = "scripts/repo/production-readiness-gate.ts";
    const source = await readFile(join(root, path), "utf8");
    const marker = "const V2_033_REVIEW_GROUPS = {";
    const boundary = "const V2_033_COMPATIBILITY_REVIEW_PATHS";
    const start = source.indexOf(marker);
    const end = source.indexOf(boundary, start);
    const registry = source.slice(start, end).replace(
      "reviews/30-import-kind-evidence/review.md",
      "reviews/28-import-kind-contracts/review.md",
    );
    await writeFixture(root, path, `${source.slice(0, start)}${registry}${source.slice(end)}`);
  }
  if (options.mismatchedRuntimeEnum) {
    const path = "services/core/internal/importparser/types.go";
    const source = await readFile(join(root, path), "utf8");
    await writeFixture(root, path, source.replace(
      'ImportKindFreshProduceSheet ImportKind = "fresh_produce_sheet"',
      'ImportKindFreshProduceSheet ImportKind = "fresh_sheet"',
    ));
  }
  if (options.onlyOneFixtureKind) {
    const path = "docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json";
    const ledger = JSON.parse(await readFile(join(root, path), "utf8"));
    ledger.cases = ledger.cases.filter((entry) => entry.import_kind === "stock_sheet");
    await writeJson(root, path, ledger);
  }
  const reviewIds = ["23", "25", "26", "28", "30"];
  const reviewNames = {
    "23": "23-import-kind-template",
    "25": "25-import-kind-persistence",
    "26": "26-import-kind-runtime",
    "28": "28-import-kind-contracts",
    "30": "30-import-kind-evidence",
  };
  for (const id of reviewIds) {
    if (options.omitReview === id) continue;
    const base = `docs/release/production-readiness/v2-033/reviews/${reviewNames[id]}`;
    await writeFixture(root, `${base}/review.md`, "Final slice verdict: `APPROVE_SLICE_SCOPE`.\n");
    await writeJson(root, `${base}/finding-resolution.json`, {
      slice_scope_verdict: "APPROVE_SLICE_SCOPE",
      unresolved_findings: { P0: 0, P1: 0, P2: 0 },
    });
  }
  const verdictBlockers = options.verdictBlockers ?? [
    "V2-033-PILOT-CSV",
    "V2-033-PILOT-XLSX",
    "V2-033-V2-029-PRODUCTION-READINESS",
    "V2-033-V2-004-ROLE-PROVISIONING",
    "V2-033-ROLLBACK",
    "V2-033-FINAL-ATTESTATION",
  ];
  const sliceScopeVerdict = options.sliceScopeVerdict ?? "APPROVE_SLICE_SCOPE";
  const productionReadinessVerdict = options.productionReadinessVerdict ?? "BLOCK_NOT_PRODUCTION_READY";
  const unresolvedFindings = options.unresolvedFindings ?? { P0: 0, P1: 0, P2: 0 };
  if (!options.omitPlan32) {
    await writeFixture(root, "docs/release/production-readiness/v2-033/reviews/32-import-kind-final/review.md", `${sliceScopeVerdict}\n`);
    await writeJson(root, "docs/release/production-readiness/v2-033/reviews/32-import-kind-final/verdict.json", {
      schema_version: "v2-033.current-spec-compatibility-verdict.v1",
      spec_id: "V2-033",
      plan_id: "V2-033-32",
      slice_scope_verdict: sliceScopeVerdict,
      production_readiness_verdict: productionReadinessVerdict,
      reviewed_head: checkout.commit_sha,
      forensic_reviewer: options.forensicReviewer ?? {
        model: "codex-auto-review",
        effort: "xhigh",
        actor: options.selfReview ? "implementation-owner:v2-033" : "reviewer:forensic",
      },
      authority_reviewer: options.authorityReviewer ?? { model: "gpt-5.6-terra", effort: "xhigh", actor: "reviewer:authority" },
      implementation_owner: Object.hasOwn(options, "implementationOwner")
        ? options.implementationOwner
        : "implementation-owner:v2-033",
      unresolved_findings: unresolvedFindings,
      production_only_blockers: verdictBlockers,
    });
  }
  if (options.writeStalePlan21) {
    await writeFixture(root, "docs/release/production-readiness/v2-033/reviews/21-production-readiness/review.md", "APPROVE_PRODUCTION_READY\n");
  }
  const verification = {
    schema_version: "verification-command-evidence.v1",
    spec_id: "V2-033",
    reviewed_checkout: checkout,
    commands: readiness.REQUIRED_V2_033_COMPATIBILITY_COMMANDS
      .filter((command) => command !== options.omitVerificationCommand)
      .map((command, index) => ({
        command,
        exit_code: 0,
        result: "passed",
        status: "pass",
        summary: `${command} passed with failed=0`,
        started_at: `2026-07-29T00:${String(index).padStart(2, "0")}:00.000Z`,
        ended_at: `2026-07-29T00:${String(index).padStart(2, "0")}:30.000Z`,
        actor: "codex",
        tool: "zapna-cloud-worker",
        artifacts: [],
      })),
  };
  await writeJson(root, "docs/release/production-readiness/v2-033/verification-commands.json", verification);
  await writeFixture(
    root,
    "docs/release/production-readiness/v2-033/reviewer-packet.md",
    `# V2-033 Current-Spec Import-Kind Compatibility Reviewer Packet

Evidence Checkout: ${v2032CheckoutStampLine(checkout)}

## Evidence

- Verification ledger: docs/release/production-readiness/v2-033/verification-commands.json
- Fixture ledger: docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json
- Paired reviews: Plans 23, 25, 27, 29, and 31
- Final bounded review: docs/release/production-readiness/v2-033/reviews/32-import-kind-final/review.md

${evidence.formatEvidenceMarkdown(verification.commands)}

## Classification Checks
`,
  );
  return { checkout };
}

async function writeV2033CompatibilityReviewAuthority(root, packetPath, manifestOverride = {}) {
  const protectedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-compatibility-review-authority-"));
  if (process.platform !== "win32") await chmod(protectedRoot, 0o700);
  const base = "docs/release/production-readiness/v2-033";
  const verdict = JSON.parse(await readFile(join(root, `${base}/reviews/32-import-kind-final/verdict.json`), "utf8"));
  const artifacts = [];
  for (const [kind, path] of [
    ["review", `${base}/reviews/32-import-kind-final/review.md`],
    ["verdict", `${base}/reviews/32-import-kind-final/verdict.json`],
    ["packet", packetPath],
    ["verification_ledger", `${base}/verification-commands.json`],
    ["fixture_ledger", `${base}/import-kind-fixture-ledger.json`],
  ]) {
    const bytes = await readFile(join(root, path));
    artifacts.push({
      kind,
      path: join(root, path),
      sha256: `sha256:${createHash("sha256").update(bytes).digest("hex")}`,
    });
  }
  const manifest = {
    schema_version: "zapna.trusted-review-attestation.v1",
    spec_id: "V2-033",
    purpose: "current_spec_compatibility_review",
    checkout: v2032CheckoutStamp({ commitSha: verdict.reviewed_head }),
    issued_at: "2026-07-29T00:30:00.000Z",
    artifacts,
    reviewer_subject: verdict.authority_reviewer.actor,
    implementation_owner_subject: verdict.implementation_owner,
    forensic_reviewer_model: verdict.forensic_reviewer.model,
    forensic_reviewer_effort: verdict.forensic_reviewer.effort,
    authority_reviewer_model: verdict.authority_reviewer.model,
    authority_reviewer_effort: verdict.authority_reviewer.effort,
    slice_scope_verdict: verdict.slice_scope_verdict,
    production_readiness_verdict: verdict.production_readiness_verdict,
    production_only_blockers: verdict.production_only_blockers,
    ...manifestOverride,
  };
  const keyPair = generateKeyPairSync("ed25519");
  const manifestPath = join(protectedRoot, "compatibility-attestation.json");
  const signaturePath = join(protectedRoot, "compatibility-attestation.sig");
  const payload = Buffer.from(`${canonicalJSONString(manifest)}\n`);
  await writeFile(manifestPath, payload);
  await writeFile(signaturePath, `${sign(null, payload, keyPair.privateKey).toString("base64")}\n`);
  if (process.platform !== "win32") {
    await chmod(manifestPath, 0o600);
    await chmod(signaturePath, 0o600);
  }
  return {
    config: {
      manifestPath,
      signaturePath,
      publicKeyBase64: keyPair.publicKey.export({ format: "der", type: "spki" }).toString("base64"),
    },
  };
}

async function writeV2033ReadinessFixture(root, options = {}) {
  const checkout = v2032CheckoutStamp({ commitSha: "v2033-reviewed-head" });
  const base = "docs/release/production-readiness/v2-033";
  const packetPath = `${base}/reviewer-packet.md`;
  const evidenceDir = `${base}/evidence`;
  const reviewPaths = {
    "paired-reviews": [
      `${base}/reviews/01d-raw-privileges/review.md`,
      `${base}/reviews/01h-sql-contract/review.md`,
      `${base}/reviews/02b-current-source-verifier/review.md`,
      `${base}/reviews/03-domain/review.md`,
      `${base}/reviews/05-csv/review.md`,
      `${base}/reviews/09-parse-start/review.md`,
      `${base}/reviews/13-read-apis/review.md`,
    ],
    "rls-atomicity": [`${base}/reviews/02-schema-umbrella/review.md`, `${base}/reviews/11-worker/review.md`],
    xlsx: [`${base}/reviews/07-xlsx/review.md`],
    contracts: [`${base}/reviews/17-contracts/review.md`],
    privacy: [`${base}/reviews/15-handoffs/review.md`, `${base}/reviews/19-operations/review.md`],
  };
  const packetContent = `# V2-033 Production Readiness Reviewer Packet

Status: BLOCK_NOT_PRODUCTION_READY
Evidence Checkout: ${v2032CheckoutStampLine(checkout)}
Stage-use override does not authorize production approval.
`;
  await writeFixture(root, packetPath, packetContent);
  const verification = {
    schema_version: "verification-command-evidence.v1",
    spec_id: "V2-033",
    reviewed_checkout: checkout,
    commands: readiness.REQUIRED_V2_033_VERIFICATION_COMMANDS
      .filter((command) => !options.prePacketLedger
        || (!command.includes("production-readiness:pack -- --spec V2-033")
          && !command.includes("repo:production-ready -- --spec V2-033")))
      .map((command, index) => ({
      command,
      exit_code: 0,
      result: "passed",
      status: "pass",
      summary: `${command} passed with failed=0`,
      started_at: `2026-07-19T00:${String(index).padStart(2, "0")}:00.000Z`,
      ended_at: `2026-07-19T00:${String(index).padStart(2, "0")}:30.000Z`,
      actor: "codex",
      tool: "shell",
      artifacts: [],
    })),
  };
  const externalArtifacts = new Map();

  for (const [format, missing] of [["csv", "pilot-csv"], ["xlsx", "pilot-xlsx"]]) {
    const value = {
      schema_version: "v2-033.pilot-fixture.v1",
      spec_id: "V2-033",
      format,
      status: options.missing === missing ? "fail" : "pass",
      evidence_source: "trusted_pilot_fixture",
      import_kinds: ["stock_sheet", "fresh_produce_sheet"],
      artifact_path: `protected:v2-033/pilot/${format}.json`,
      artifact_sha256: `sha256:${createHash("sha256").update(`v2-033-${format}-pilot-artifact`).digest("hex")}`,
      protected_execution_subject: "serviceAccount:zapna-parser-pilot-staging",
      environment: "staging",
      fixture_sha256: `sha256:${createHash("sha256").update(`v2-033-${format}-pilot-fixture`).digest("hex")}`,
      oracle_sha256: `sha256:${createHash("sha256").update(`v2-033-${format}-pilot-oracle`).digest("hex")}`,
      reviewed_checkout: checkout,
      ...(format === "csv" ? options.externalArtifactExtra : undefined),
    };
    externalArtifacts.set(`pilot_${format}`, value);
    await writeJson(root, `${evidenceDir}/pilot-${format}.json`, value);
  }
  const upstream = {
    schema_version: "v2-033.upstream-readiness.v1",
    spec_id: "V2-029",
    verdict: options.missing === "v2-029" ? "BLOCK_NOT_PRODUCTION_READY" : "APPROVE_PRODUCTION_READY",
    evidence_source: "trusted_independent_review",
    commit_sha: "v2-029-production-ready-head",
    reviewed_checkout: checkout,
  };
  externalArtifacts.set("v2_029_readiness", upstream);
  await writeJson(root, `${evidenceDir}/v2-029-readiness.json`, upstream);
  const roles = {
    schema_version: "v2-033.role-provisioning.v1",
    spec_id: "V2-004",
    status: options.missing === "roles" ? "fail" : "pass",
    evidence_source: "trusted_staging_database_catalog",
    roles: ["zapna_core_runtime", "zapna_import_parser_raw_executor", "zapna_import_parser_maintenance"],
    reviewed_checkout: checkout,
  };
  externalArtifacts.set("v2_004_role_provisioning", roles);
  await writeJson(root, `${evidenceDir}/v2-004-role-provisioning.json`, roles);
  if (options.missing !== "integration") {
    await writeJson(root, `${base}/reviews/v2-029-integration/finding-resolution.json`, {
      schema_version: "finding-resolution.v1",
      spec_id: "V2-033",
      plan_id: "V2-029-integration-gate",
      aggregate_status: "REVIEW_FINDINGS_RESOLVED",
      open_p0_p2_finding_count: 0,
      findings: [{ status: "resolved" }],
      reviewed_checkout: checkout,
    });
  }
  for (const [category, paths] of Object.entries(reviewPaths)) {
    if (options.missing === category) continue;
    for (const path of paths) {
      await writeFixture(root, path, `# V2-033 Slice Review

Historical superseded review: \`BLOCK_SLICE_SCOPE\`.

Final slice verdict: \`APPROVE_SLICE_SCOPE\`.
`);
    }
  }
  for (const [name, path] of [
    ["observability", `${evidenceDir}/observability-gate.json`],
    ["security", `${evidenceDir}/security-gate.json`],
    ["forbidden", `${evidenceDir}/source-truth-forbidden-scope.json`],
  ]) {
    if (options.missing === name) continue;
    await writeJson(root, path, v2033GateEvidence(name, checkout));
  }
  for (const [commandPart, path, missingName] of [
    ["repo:observability", `${evidenceDir}/observability-gate.json`, "observability"],
    ["repo:security", `${evidenceDir}/security-gate.json`, "security"],
    ["source-truth:forbidden-scope", `${evidenceDir}/source-truth-forbidden-scope.json`, "forbidden"],
  ]) {
    const entry = verification.commands.find((candidate) => candidate.command.includes(commandPart));
    if (entry && options.missing !== missingName) {
      const bytes = await readFile(join(root, path));
      entry.artifacts = [path];
      entry.artifact_sha256 = `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
    }
  }
  await writeJson(root, `${base}/verification-commands.json`, verification);
  if (options.missing !== "rollback") {
    const rollback = {
      schema_version: "v2-033.parser-rollback.v1",
      spec_id: "V2-033",
      window: "v2-033-staging-candidate-001",
      environment: "staging",
      actor_role: "role:sre_oncall",
      evidence_source: "trusted_staging_parser_rollback",
      source_system_id: "zapna-staging-smoke-runner",
      protected_execution_subject: "serviceAccount:zapna-parser-rollback-staging",
      drill_execution_id: "drill_v2_033_parser_rollback_001",
      executed_at: "2026-07-19T00:00:00.000Z",
      import_kinds: ["stock_sheet", "fresh_produce_sheet"],
      artifact_path: "protected:v2-033/staging/parser-rollback.json",
      artifact_sha256: `sha256:${createHash("sha256").update("protected-v2-033-staging-parser-rollback").digest("hex")}`,
      privacy_classification: "internal_operational",
      reviewed_checkout: checkout,
      assertions: ["stock_sheet", "fresh_produce_sheet"].flatMap((importKind) =>
        v2033RollbackAssertionNames().map((assertion) => ({
          import_kind: importKind,
          assertion,
          status: "pass",
          source: "staging_database_and_api_probe",
          observed_at: "2026-07-19T00:00:00.000Z",
        }))),
    };
    externalArtifacts.set("rollback", rollback);
    await writeJson(root, `${evidenceDir}/smoke.req_v2_033_rollback_001.parser-rollback.json`, {
      schema_version: "production-smoke-result.v1",
      spec_id: "V2-033",
      mode: "parser-rollback",
      environment: "staging",
      result: "passed",
      evidence_source: "protected_signed_external_manifest",
      source_system_id: "zapna-staging-smoke-runner",
      drill_execution_id: "drill_v2_033_parser_rollback_001",
      executed_at: "2026-07-19T00:00:00.000Z",
      reviewed_checkout: checkout,
      checks: [{ code: "V2-033-ROLLBACK-TRUSTED-STAGING", status: "pass" }],
    });
    await writeFixture(root, `${base}/rollback-drill.md`, [
      "# V2-033 Parser Rollback Drill",
      "Trusted staging proves new parse starts blocked and in-flight workers cancelled at checkpoints.",
      "Partial handoff remains absent; staged evidence and audit remain readable.",
      "Published V2-024 reads and existing orders continue.",
      "Controlled recovery was verified.",
    ].join("\n"));
  } else {
    externalArtifacts.set("rollback", {
      schema_version: "v2-033.parser-rollback.v1",
      spec_id: "V2-033",
      status: "fail",
    });
  }
  if (options.missing !== "final-review") {
    const reviewerActor = options.selfReview ? "implementation-owner:v2-033" : "reviewer:v2-033-independent";
    await writeFixture(root, `${base}/reviews/21-production-readiness/review.md`, `APPROVE_PRODUCTION_READY

Reviewer: v2-033-independent-production-readiness-review
Reviewer Actor: ${reviewerActor}
Implementation Owner: implementation-owner:v2-033
Reviewed At: 2026-07-19T00:30:00.000Z
Reviewed Packet SHA256: sha256:${createHash("sha256").update(packetContent).digest("hex")}
Reviewed Checkout: ${v2032CheckoutStampLine(checkout)}
Review Source: trusted_independent_review:v2-033
Independence Attestation: independent reviewer, separate from implementation owner

${options.conditionalReview ? "Approval is conditional on later evidence." : "All declared production prerequisites were reviewed."}
`);
  }
  const externalAuthority = options.omitExternalAuthority
    ? undefined
    : await writeV2033ExternalAuthority(root, checkout, externalArtifacts, options);
  if (externalAuthority && options.missing !== "rollback") {
    const smokePath = `${evidenceDir}/smoke.req_v2_033_rollback_001.parser-rollback.json`;
    const smoke = JSON.parse(await readFile(join(root, smokePath), "utf8"));
    Object.assign(smoke, {
      external_manifest_sha256: externalAuthority.manifestSHA256,
      external_rollback_sha256: externalAuthority.artifactSHA256.get("rollback"),
      external_trust_root_sha256: externalAuthority.trustRootSHA256,
    });
    await writeJson(root, smokePath, smoke);
  }
  const reviewAuthority = options.omitReviewAuthority || options.missing === "forbidden" || options.missing === "final-review"
    ? undefined
    : await writeV2033ReviewAuthority(root, checkout, packetPath, {
      ...options,
      externalSigningKey: externalAuthority?.signingKey,
    });
  return {
    checkout,
    packetPath,
    authorityOptions: {
      externalEvidenceAuthority: externalAuthority?.config,
      finalReviewAuthority: reviewAuthority?.config,
    },
  };
}

async function writeV2033ExternalAuthority(root, checkout, values, options) {
  const protectedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-protected-readiness-"));
  if (process.platform !== "win32") await chmod(protectedRoot, 0o700);
  const artifacts = [];
  const artifactSHA256 = new Map();
  for (const kind of ["pilot_csv", "pilot_xlsx", "v2_029_readiness", "v2_004_role_provisioning", "rollback"]) {
    const path = join(protectedRoot, `${kind}.json`);
    const bytes = Buffer.from(`${canonicalJSONString(values.get(kind))}\n`);
    const digest = `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
    await writeFile(path, bytes);
    if (process.platform !== "win32") await chmod(path, 0o600);
    artifacts.push({
      kind,
      path,
      sha256: options.wrongExternalDigest && kind === "pilot_csv" ? `sha256:${"0".repeat(64)}` : digest,
    });
    artifactSHA256.set(kind, digest);
  }
  const manifest = {
    schema_version: "zapna.trusted-evidence-manifest.v1",
    spec_id: "V2-033",
    purpose: "production_evidence",
    checkout,
    issued_at: "2026-07-19T00:00:00.000Z",
    artifacts,
    ...options.externalManifestExtra,
  };
  const signingKey = generateKeyPairSync("ed25519");
  const wrongKey = generateKeyPairSync("ed25519");
  const manifestPath = join(protectedRoot, "manifest.json");
  const signaturePath = join(protectedRoot, "manifest.sig");
  const payload = Buffer.from(`${canonicalJSONString(manifest)}\n`);
  await writeFile(manifestPath, payload);
  await writeFile(signaturePath, `${sign(null, payload, signingKey.privateKey).toString("base64")}\n`);
  if (process.platform !== "win32") {
    await chmod(manifestPath, 0o600);
    await chmod(signaturePath, 0o600);
  }
  const trustKey = options.wrongExternalKey ? wrongKey : signingKey;
  const publicKeyDER = trustKey.publicKey.export({ format: "der", type: "spki" });
  return {
    config: {
      manifestPath,
      signaturePath,
      publicKeyBase64: publicKeyDER.toString("base64"),
    },
    manifestSHA256: `sha256:${createHash("sha256").update(payload).digest("hex")}`,
    trustRootSHA256: `sha256:${createHash("sha256").update(publicKeyDER).digest("hex")}`,
    artifactSHA256,
    signingKey,
  };
}

async function writeV2033ReviewAuthority(root, checkout, packetPath, options) {
  const protectedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-protected-review-"));
  if (process.platform !== "win32") await chmod(protectedRoot, 0o700);
  const artifacts = [];
  for (const [kind, path] of [
    ["review", "docs/release/production-readiness/v2-033/reviews/21-production-readiness/review.md"],
    ["packet", packetPath],
    ["verification_ledger", "docs/release/production-readiness/v2-033/verification-commands.json"],
    ["observability_gate", "docs/release/production-readiness/v2-033/evidence/observability-gate.json"],
    ["security_gate", "docs/release/production-readiness/v2-033/evidence/security-gate.json"],
    ["forbidden_scope_gate", "docs/release/production-readiness/v2-033/evidence/source-truth-forbidden-scope.json"],
  ]) {
    const bytes = await readFile(join(root, path));
    artifacts.push({
      kind,
      path: join(root, path),
      sha256: options.wrongReviewDigest && kind === "review"
        ? `sha256:${"0".repeat(64)}`
        : `sha256:${createHash("sha256").update(bytes).digest("hex")}`,
    });
  }
  const reviewerSubject = options.selfReview
    ? "implementation-owner:v2-033"
    : "reviewer:v2-033-independent";
  const manifest = {
    schema_version: "zapna.trusted-review-attestation.v1",
    spec_id: "V2-033",
    purpose: "independent_final_review",
    checkout,
    issued_at: "2026-07-19T00:30:00.000Z",
    artifacts,
    reviewer_subject: reviewerSubject,
    implementation_owner_subject: "implementation-owner:v2-033",
    verdict: options.conditionalReview ? "BLOCK_NOT_PRODUCTION_READY" : "APPROVE_PRODUCTION_READY",
  };
  const signingKey = options.sameReviewTrustRoot
    ? options.externalSigningKey
    : generateKeyPairSync("ed25519");
  const wrongKey = generateKeyPairSync("ed25519");
  const manifestPath = join(protectedRoot, "review-attestation.json");
  const signaturePath = join(protectedRoot, "review-attestation.sig");
  const payload = Buffer.from(`${canonicalJSONString(manifest)}\n`);
  await writeFile(manifestPath, payload);
  await writeFile(signaturePath, `${sign(null, payload, signingKey.privateKey).toString("base64")}\n`);
  if (process.platform !== "win32") {
    await chmod(manifestPath, 0o600);
    await chmod(signaturePath, 0o600);
  }
  return {
    config: {
      manifestPath,
      signaturePath,
      publicKeyBase64: (options.wrongReviewKey ? wrongKey : signingKey)
        .publicKey.export({ format: "der", type: "spki" }).toString("base64"),
    },
  };
}

function v2033RollbackAssertionNames() {
  return [
    "new_parse_starts_blocked",
    "in_flight_cancelled_at_checkpoint",
    "partial_handoff_absent",
    "staged_evidence_readable",
    "audit_readable",
    "published_v2_024_reads_available",
    "existing_orders_available",
    "controlled_recovery_verified",
  ];
}

function v2033GateEvidence(name, checkout) {
  const commands = {
    observability: "node scripts/repo/observability-gate.ts -- --spec V2-033 --report json",
    security: "node tools/gate-runner/src/security-cli.mjs -- --spec V2-033 --report json",
    forbidden: "node scripts/repo/source-truth-forbidden-scope-gate.ts -- --spec V2-033 --report json",
  };
  const profile = readiness.V2_033_GATE_PROFILES[name];
  const checks = Object.entries(profile.checkCounts).flatMap(([code, count]) =>
    Array.from({ length: count }, (_, index) => ({
      code,
      status: "pass",
      message: `${code} fixture ${index + 1} passed.`,
      owner: profile.owner,
      action: "No action required.",
      paths: [`fixture/${name}/${index + 1}`],
    }))
  );
  const timestamp = "2026-07-19T00:00:00.000Z";
  return {
    schema_version: "gate-output.v1",
    spec_id: "V2-033",
    gate: profile.gate,
    gate_id: profile.gate.replaceAll(":", "-"),
    status_check_name: profile.gate.replaceAll(":", "-"),
    command: commands[name],
    exit_code: 0,
    result: "passed",
    mode: "blocking",
    status: "pass",
    generated_at: timestamp,
    started_at: timestamp,
    ended_at: timestamp,
    duration_ms: 0,
    commit_sha: checkout.commit_sha,
    owner: profile.owner,
    errors: [],
    summary: { passed: checks.length, failed: 0, warnings: 0 },
    checks,
  };
}

function v2026VerificationLedger(options = {}) {
  return {
    schema_version: "verification-command-evidence.v1",
    spec_id: "V2-026",
    commit_sha: "test-current",
    reviewed_checkout: options.reviewedCheckout ?? {
      commit_sha: "test-current",
      dirty: false,
      dirty_paths_sha256: EMPTY_DIRTY_PATHS_HASH,
      dirty_tree_sha256: EMPTY_DIRTY_TREE_HASH,
      dirty_path_count: 0,
    },
    commands: evidence.REQUIRED_V2_026_VERIFICATION_COMMANDS.map((command) => ({
      command,
      exit_code: 0,
      result: "passed",
      status: "pass",
      summary: options.summaryOverride ?? `${command} passed`,
      started_at: "2026-07-01T00:00:00.000Z",
      ended_at: "2026-07-01T00:01:00.000Z",
      actor: "codex",
      tool: "shell",
      artifacts: [],
    })),
  };
}

function v2024VerificationLedger(options = {}) {
  const checkout = options.reviewedCheckout ?? v2024CheckoutStamp();
  const commands = [
    'node --experimental-strip-types --test scripts/repo/api-gate.test.mjs --test-name-pattern "V2-024"',
    'node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"',
    'node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs --test-name-pattern "V2-024"',
    "corepack pnpm api:generate --report json --spec V2-024",
    "corepack pnpm api:lint --report json --spec V2-024",
    "corepack pnpm api:check-drift --report json --spec V2-024",
    "corepack pnpm api:compat --report json --spec V2-024",
    "corepack pnpm db:migration:check --report json --spec V2-024",
    "corepack pnpm repo:observability -- --spec V2-024 --report json",
    "corepack pnpm repo:security -- --spec V2-024 --report json",
    "corepack pnpm repo:test:unit --report json",
    "corepack pnpm repo:typecheck --report json",
  ];
  return {
    schema_version: "verification-commands.v1",
    spec_id: "V2-024",
    commit_sha: checkout.commit_sha,
    reviewed_checkout: checkout,
    commands: commands
      .filter((command) => command !== options.omitCommand)
      .map((command) => ({
        command,
        exit_code: command === options.failedCommand ? 1 : 0,
        result: command === options.failedCommand ? "failed" : "passed",
        status: command === options.failedCommand ? "fail" : "pass",
        started_at: "2026-07-10T00:00:00Z",
        ended_at: "2026-07-10T00:01:00Z",
        summary: command === options.failedCommand ? "passed=1 failed=1" : "passed=1 failed=0",
        artifacts: v2024ArtifactsForCommand(command),
        actor: "role:catalog_release_engineer",
        tool: "codex",
      })),
  };
}

function v2024GateArtifacts() {
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  return {
    [`${evidenceDir}/db-migration-check.json`]: "db:migration:check",
    [`${evidenceDir}/api-lint.json`]: "api:lint",
    [`${evidenceDir}/api-check-drift.json`]: "api:check-drift",
    [`${evidenceDir}/api-compat.json`]: "api:compat",
    [`${evidenceDir}/observability-gate.json`]: "repo:observability",
    [`${evidenceDir}/security-gate.json`]: "repo:security",
  };
}

const V2_024_TEST_GATE_CHECK_CODES = {
  "db:migration:check": ["DRIFT-DB-V2-024-CATALOG-TABLES", "DRIFT-DB-V2-024-CATALOG-RLS", "DRIFT-DB-V2-024-MONEY-QUANTITY", "DRIFT-DB-V2-024-LISTING-MRP", "DRIFT-DB-V2-024-PUBLISHED-PRICE", "DRIFT-DB-V2-024-PUBLISH-LEDGER", "DRIFT-DB-V2-024-PUBLISH-APPROVAL-EVIDENCE", "DRIFT-DB-V2-024-CATALOG-INDEXES"],
  "api:lint": ["API-LINT-V2-024-ROUTES", "API-LINT-V2-024-PROBLEM-CODES", "API-LINT-V2-024-IDEMPOTENCY", "API-LINT-V2-024-PAISE-QUANTITY", "API-LINT-V2-024-GENERATED-CLIENT", "API-LINT-V2-024-GUARD-REGISTRY", "API-LINT-V2-024-LEGACY-GUARD-REFERENCE", "API-LINT-V2-024-FORBIDDEN-SCOPE"],
  "api:check-drift": ["DRIFT-OPENAPI-SNAPSHOT", "DRIFT-OPENAPI-LEGACY-ALIAS", "DRIFT-OPENAPI-COMPAT-ALIAS", "DRIFT-API-CLIENT", "DRIFT-API-MANIFEST"],
  "api:compat": ["DRIFT-API-COMPAT", "DRIFT-OLD-CLIENT-COMPAT-FIXTURES"],
  "repo:observability": [...Array(7).fill("OBS-V2-024-METRIC"), ...Array(7).fill("OBS-V2-024-RUNTIME-METRIC"), "OBS-V2-024-BOUNDED-LABELS"],
  "repo:security": Array(10).fill("V2-001-POLICY-SECURITY-SCANNER"),
};
const V2_024_TEST_SECURITY_ARTIFACTS = [
  "artifacts/security/gitleaks.json",
  "artifacts/security/osv-scanner.json",
  "artifacts/security/pnpm-audit.json",
  "artifacts/security/license-policy.json",
  "artifacts/security/syft.cyclonedx.json",
  "artifacts/security/grype.json",
  "artifacts/security/gosec.json",
  "artifacts/security/actionlint.json",
  "artifacts/security/zizmor.json",
];

async function writeV2024GateEvidenceSet(root, { checkout, checkoutForGate, includeSecurityArtifacts = true } = {}) {
  for (const [path, gate] of Object.entries(v2024GateArtifacts())) {
    const reviewedCheckout = checkoutForGate?.(gate) ?? checkout ?? v2024CheckoutStamp();
    await writeJson(root, path, v2024GateEvidence(gate, { reviewedCheckout }));
  }
  if (includeSecurityArtifacts) {
    for (const path of V2_024_TEST_SECURITY_ARTIFACTS) {
      await writeJson(root, path, { result: "redacted" });
    }
  }
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  try {
    const ledgerPath = `${evidenceDir}/verification-commands.json`;
    const ledger = JSON.parse(await readFile(join(root, ledgerPath), "utf8"));
    for (const entry of ledger.commands ?? []) {
      const artifactPath = entry.artifacts?.[0];
      if (typeof artifactPath !== "string" || !artifactPath.startsWith(`${evidenceDir}/`)) continue;
      entry.artifact_sha256 = `sha256:${createHash("sha256").update(await readFile(join(root, artifactPath))).digest("hex")}`;
    }
    await writeJson(root, ledgerPath, ledger);
  } catch {
    // Tests that deliberately omit the ledger exercise missing-evidence failures.
  }
}

function v2024GateEvidence(gate, { reviewedCheckout = v2024CheckoutStamp() } = {}) {
  const checks = V2_024_TEST_GATE_CHECK_CODES[gate].map((code) => ({ code, status: "pass" }));
  const commands = {
    "db:migration:check": "C:\\fixture\\scripts\\repo\\db-gate.ts --report json --spec V2-024",
    "api:lint": "C:\\fixture\\scripts\\repo\\api-gate.ts lint --report json --spec V2-024",
    "api:check-drift": "C:\\fixture\\scripts\\repo\\api-gate.ts check-drift --report json --spec V2-024",
    "api:compat": "C:\\fixture\\scripts\\repo\\api-gate.ts compat --report json --spec V2-024",
    "repo:observability": "C:\\fixture\\scripts\\repo\\observability-gate.ts --spec V2-024 --report json",
    "repo:security": "C:\\fixture\\tools\\gate-runner\\src\\security-cli.mjs --spec V2-024 --report json",
  };
  return {
    schema_version: "gate-output.v1",
    spec_id: "V2-024",
    gate,
    gate_id: gate.replace(/[^A-Za-z0-9]+/g, "-"),
    commit_sha: reviewedCheckout.commit_sha,
    reviewed_checkout: reviewedCheckout,
    status: "pass",
    result: "passed",
    exit_code: 0,
    command: commands[gate],
    generated_at: "2026-07-10T00:00:00.000Z",
    started_at: "2026-07-10T00:00:00.000Z",
    ended_at: "2026-07-10T00:00:00.000Z",
    duration_ms: 0,
    summary: { passed: checks.length, failed: 0, warnings: 0 },
    checks,
    artifacts: gate === "repo:security"
      ? V2_024_TEST_SECURITY_ARTIFACTS.map((path) => ({ path }))
      : [],
  };
}

function v2024ArtifactsForCommand(command) {
  const evidenceDir = "docs/release/production-readiness/v2-024/evidence";
  if (command.includes("db:migration:check")) return [`${evidenceDir}/db-migration-check.json`];
  if (command.includes("api:lint")) return [`${evidenceDir}/api-lint.json`];
  if (command.includes("api:check-drift")) return [`${evidenceDir}/api-check-drift.json`];
  if (command.includes("api:compat")) return [`${evidenceDir}/api-compat.json`];
  if (command.includes("repo:observability")) return [`${evidenceDir}/observability-gate.json`];
  if (command.includes("repo:security")) return [`${evidenceDir}/security-gate.json`];
  return [];
}

function v2024CheckoutStamp(options = {}) {
  return v2032CheckoutStamp(options);
}

function v2024CheckoutStampLine(stamp) {
  return v2032CheckoutStampLine(stamp);
}

function v2032VerificationLedger(options = {}) {
  const checkout = options.reviewedCheckout ?? v2032CheckoutStamp();
  return {
    schema_version: "verification-command-evidence.v1",
    spec_id: "V2-032",
    commit_sha: checkout.commit_sha,
    reviewed_checkout: checkout,
    commands: evidence.REQUIRED_V2_032_VERIFICATION_COMMANDS
      .filter((command) => command !== options.omitCommand)
      .map((command, index) => ({
        command,
        exit_code: 0,
        result: "passed",
        status: "pass",
        summary: `${command} passed with failed=0`,
        started_at: `2026-07-09T00:${String(index).padStart(2, "0")}:00.000Z`,
        ended_at: `2026-07-09T00:${String(index).padStart(2, "0")}:30.000Z`,
        actor: "codex",
        tool: "shell",
        artifacts: v2032ArtifactsForCommand(command),
      })),
  };
}

function v2032CheckoutStamp({ commitSha = "test-current" } = {}) {
  return {
    commit_sha: commitSha,
    dirty: false,
    dirty_paths_sha256: EMPTY_DIRTY_PATHS_HASH,
    dirty_tree_sha256: EMPTY_DIRTY_TREE_HASH,
    dirty_path_count: 0,
  };
}

function v2032CheckoutStampLine(stamp) {
  return `commit_sha=${stamp.commit_sha} dirty=${stamp.dirty} dirty_paths_sha256=${stamp.dirty_paths_sha256} dirty_tree_sha256=${stamp.dirty_tree_sha256} dirty_path_count=${stamp.dirty_path_count}`;
}

function v2032ArtifactsForCommand(command) {
  const evidenceDir = "docs/release/production-readiness/v2-032/evidence";
  if (command.includes("source-truth:guardrail")) return [`${evidenceDir}/source-truth-guardrail.json`];
  if (command.includes("source-truth:flow")) return [`${evidenceDir}/source-truth-flow.json`];
  if (command.includes("source-truth:forbidden-scope")) return [`${evidenceDir}/source-truth-forbidden-scope.json`];
  if (command.includes("db:migration:check")) return [`${evidenceDir}/db-migration-check.json`];
  if (command.includes("api:lint")) return [`${evidenceDir}/api-lint.json`];
  if (command.includes("api:check-drift")) return [`${evidenceDir}/api-check-drift.json`];
  if (command.includes("api:compat")) return [`${evidenceDir}/api-compat.json`];
  if (command.includes("repo:observability")) return [`${evidenceDir}/observability-gate.json`];
  if (command.includes("repo:security")) return [`${evidenceDir}/security-gate.json`];
  if (command.includes("production-readiness:pack")) return ["docs/release/production-readiness/v2-032/reviewer-packet.md"];
  if (command.includes("repo:production-ready")) return ["docs/release/production-readiness/v2-032/reviewer-verdict.md"];
  if (command.includes("flags:contract")) return ["specs/_feature_flag_registry.md"];
  if (command.includes("sourcetruth")) return ["services/core/internal/sourcetruth"];
  return [];
}

function v2032GateEvidence(gate, { passed = 1, reviewedCheckout = v2032CheckoutStamp() } = {}) {
  return {
    schema_version: "gate-output.v1",
    spec_id: "V2-032",
    gate,
    commit_sha: reviewedCheckout.commit_sha,
    reviewed_checkout: reviewedCheckout,
    result: "passed",
    status: "pass",
    exit_code: 0,
    privacy_classification: "internal_operational",
    summary: { passed, failed: 0, warnings: 0 },
    checks: [
      { code: `${gate.toUpperCase().replace(/[^A-Z0-9]+/g, "-")}-PASS`, status: "pass", message: `${gate} passed.` },
    ],
  };
}

function v2032Packet(options = {}) {
  const checkout = options.reviewedCheckout ?? v2032CheckoutStamp();
  return `# V2-032 Production Readiness Reviewer Packet

Commit SHA: ${checkout.commit_sha}
Evidence Checkout: ${v2032CheckoutStampLine(checkout)}

## Implemented Scope

- V2-032 source-truth guardrail evidence only.
- checkout/order creation uses V2-024 published records only.
- Checkout/order authority does not read upload files, staged rows, AI suggestions, POS files, search projections, caches, or support diagnostics.
- V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval.
- source_truth.guardrail_checks.enabled, source_truth.import_emergency_pause, and source_truth.diagnostics.enabled are canonical.
- Legacy byo_erp.* feature flags are not active V2-032 runtime guardrails.
- source_truth.import_emergency_pause blocks unsafe new actions while preserving existing published reads, audit/event history, support diagnostics where case-bound, and repair paths.
- Detailed forbidden-scope exclusions are carried by the checklist artifact; excluded runtime and storage-readiness surfaces are absent.

## Evidence

- docs/release/production-readiness/v2-032/rollback-drill.md
- docs/release/production-readiness/v2-032/reviewer-verdict.md
- docs/release/production-readiness/v2-032/forbidden-scope-checklist.md
`;
}

function v2032RollbackDrill() {
  return `# V2-032 Rollback Drill

Verdict: passed

- Disable source_truth.guardrail_checks.enabled to stop new source-truth guardrail assertions from allowing unsafe upload/parse/map/approve/apply actions.
- Disable source_truth.diagnostics.enabled to close support diagnostics while preserving existing guardrail events.
- Existing published V2-024 reads, existing orders, audit records, support repair paths, and source_truth_guardrail_event history remain readable.
- Re-enable requires the same approval gate and independent review as rollout.
- No raw stock rows, raw prompts, provider payloads, object keys, signed URLs, phone numbers, emails, addresses, or payment identifiers are included.
`;
}

function v2032ForbiddenScopeChecklist() {
  return `# V2-032 Forbidden Scope Checklist

- live POS/ERP transport: absent from active implementation
- local-agent integration: absent from active implementation
- Frappe/ERPNext/POSNext runtime scaffold: absent from active implementation
- connector marketplace: absent from active implementation
- POS writeback and ERP stock mutation: absent from active implementation
- object-lock/KMS/sealed-download readiness claim: absent from V2-032 implementation
- AI direct publish: absent from active implementation
`;
}

function v2032ReviewerVerdict(verdict, options = {}) {
  const checkout = options.reviewedCheckout ?? v2032CheckoutStamp();
  const packetSha = options.packetContent
    ? `sha256:${createHash("sha256").update(options.packetContent).digest("hex")}`
    : "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";
  return `${verdict}

Reviewer: v2-032-independent-production-readiness-review
Reviewer Actor: reviewer:v2-032-independent
Reviewed At: 2026-07-09T00:30:00.000Z
Reviewed Packet SHA256: ${packetSha}
Reviewed Checkout: ${v2032CheckoutStampLine(checkout)}
Review Source: trusted_independent_review:v2-032
Independence Attestation: independent reviewer, separate from implementation agent

${options.conditional ? "Approval is conditional on later evidence." : "No production readiness approval is granted when the verdict blocks."}
`;
}

function v2024ReviewerVerdict(verdict, options = {}) {
  const checkout = options.reviewedCheckout ?? v2024CheckoutStamp();
  const packetSha = options.packetContent
    ? `sha256:${createHash("sha256").update(options.packetContent).digest("hex")}`
    : "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";
  return `${verdict}

Reviewer: v2-024-independent-production-readiness-review
Reviewer Actor: reviewer:v2-024-independent
Reviewed At: 2026-07-10T00:30:00.000Z
Reviewed Packet SHA256: ${packetSha}
Reviewed Checkout: ${v2024CheckoutStampLine(checkout)}
Review Source: trusted_independent_review:v2-024
Independence Attestation: independent reviewer, separate from implementation agent
`;
}

function v2004VerificationLedger(options = {}) {
  const commitSha = options.commitSha ?? "test-current";
  const commands = options.commands ?? pack.requiredCommandsForSpec("V2-004");
  return {
    schema_version: "verification-command-evidence.v1",
    spec_id: "V2-004",
    commit_sha: commitSha,
    reviewed_checkout: options.reviewedCheckout ?? v2004CheckoutStamp({ commitSha }),
    commands: commands.map((command) => ({
      command,
      exit_code: 0,
      result: "passed",
      status: "pass",
      summary: options.summaryOverride ?? `${command} passed`,
      started_at: "2026-07-01T00:00:00.000Z",
      ended_at: "2026-07-01T00:01:00.000Z",
      artifacts: v2004ArtifactsForCommand(command),
    })),
  };
}

function v2004ArtifactsForCommand(command) {
  if (command.includes("--mode dashboard")) {
    return ["docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json"];
  }
  if (command.includes("--mode rollback")) {
    return ["docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json"];
  }
  if (command.includes("repo:release-dry-run")) {
    return [
      "docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json",
      "docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json",
    ];
  }
  if (command.includes("repo:observability")) {
    return ["docs/release/production-readiness/v2-004/evidence/observability-gate.json"];
  }
  return [];
}

function v2004CheckoutStamp(options = {}) {
  return {
    commit_sha: options.commitSha ?? "test-current",
    dirty: options.dirty ?? false,
    dirty_paths_sha256: options.dirtyPathsHash ?? EMPTY_DIRTY_PATHS_HASH,
    dirty_tree_sha256: options.dirtyTreeHash ?? EMPTY_DIRTY_TREE_HASH,
    dirty_path_count: options.dirtyPathCount ?? 0,
  };
}

function v2004PacketStamp(options = {}) {
  const stamp = options.reviewedCheckout ?? v2004CheckoutStamp(options);
  return `# packet
Commit SHA: ${stamp.commit_sha}
Evidence Checkout: commit_sha=${stamp.commit_sha} dirty=${stamp.dirty} dirty_paths_sha256=${stamp.dirty_paths_sha256} dirty_tree_sha256=${stamp.dirty_tree_sha256} dirty_path_count=${stamp.dirty_path_count}
`;
}

function v2004SmokeArtifact(mode) {
  return {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-004",
    window: "fixture-v2-004",
    environment: "staging",
    mode,
    actor_role: "role:sre_oncall",
    request_id: `fixture-v2-004-${mode}`,
    result: "passed",
    evidence_source: "local_fixture_smoke",
    smoke_execution_id: `fixture_v2_004_${mode}`,
    source_system_id: "repo-fixture",
    checked_at: "2026-06-28T00:00:00.000Z",
    artifact_path: `docs/release/production-readiness/v2-004/evidence/smoke.fixture-v2-004-${mode}.${mode}.json`,
    artifacts: [`docs/release/production-readiness/v2-004/evidence/smoke.fixture-v2-004-${mode}.${mode}.json`],
    checks: [{ code: "V2-004-SMOKE-MODE", status: "pass" }],
  };
}

function v2004ReleaseManifest() {
  return {
    schema_version: "release-manifest.v1",
    spec_id: "V2-004",
    release_candidate_id: "fixture-v2-004",
    environment: "staging",
    commit_sha: "test-current",
    production_enablement: { status: "gated", evidence_scope: "fixture_self_attested" },
  };
}

function v2004RollbackPointer() {
  return {
    schema_version: "rollback-pointer.v1",
    spec_id: "V2-004",
    release_candidate_id: "fixture-v2-004",
    commit_sha: "test-current",
    controls: [
      "api.route_registration.enabled_operation_ids",
      "api.generated_client.publication_state",
      "api.openapi.exposure_policy",
      "api.rate_limit_policy_version",
      "api.webhook_dispatch_enabled.razorpay",
    ],
    preserved_evidence_tables: ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"],
  };
}

async function writeV2004CandidateEvidenceSet(root, options = {}) {
  const evidenceDir = "docs/release/production-readiness/v2-004/evidence";
  const packetPath = "docs/release/production-readiness/v2-004/reviewer-packet.md";
  const artifactCommitSha = options.artifactCommitSha ?? "test-current";
  const artifactReviewedCheckout = options.artifactReviewedCheckout ?? v2004CheckoutStamp({ commitSha: artifactCommitSha });
  await writeFixture(root, packetPath, options.packetContent ?? v2004PacketStamp());
  await writeJson(root, `${evidenceDir}/verification-commands.json`, v2004VerificationLedger());
  await writeJson(root, `${evidenceDir}/observability-gate.json`, {
    ...v2004CandidateArtifactBase({
      schema_version: "v2-004.production-readiness-gate-evidence.v1",
      gate: "observability-gate",
      status: "pass",
      result: "passed",
      commitSha: artifactCommitSha,
      reviewedCheckout: artifactReviewedCheckout,
    }),
    checks: [{ code: "V2-004-OBSERVABILITY", status: "pass" }],
    ...(options.observabilityOverrides ?? {}),
  });
  await writeJson(root, `${evidenceDir}/smoke.req_v2_004_dashboard_001.dashboard.json`, v2004TrustedSmokeArtifact("dashboard", {
    commitSha: artifactCommitSha,
    reviewedCheckout: artifactReviewedCheckout,
  }));
  await writeJson(root, `${evidenceDir}/smoke.req_v2_004_rollback_001.rollback.json`, v2004TrustedSmokeArtifact("rollback", {
    commitSha: artifactCommitSha,
    reviewedCheckout: artifactReviewedCheckout,
  }));
  await writeJson(root, `${evidenceDir}/rollback-drill.v2-004-staging-candidate-001.json`, v2004TrustedRollbackDrill({
    commitSha: artifactCommitSha,
    reviewedCheckout: artifactReviewedCheckout,
  }));
  if (options.writeTrustedBackingArtifacts !== false) {
    await writeV2004TrustedBackingArtifacts(root, {
      commitSha: artifactCommitSha,
      reviewedCheckout: artifactReviewedCheckout,
    });
  }
  await writeJson(root, `${evidenceDir}/release-manifest.v2-004-staging-candidate-001.json`, {
    ...v2004CandidateArtifactBase({
      schema_version: "release-manifest.v1",
      release_candidate_id: "v2-004-staging-candidate-001",
      environment: "staging",
      commitSha: artifactCommitSha,
      reviewedCheckout: artifactReviewedCheckout,
    }),
    production_enablement: {
      status: "gated",
      trusted_staging_smoke_required: true,
      trusted_rollback_drill_required: true,
      fixture_evidence_allowed_as_production_ready: false,
    },
    ...(options.manifestOverrides ?? {}),
  });
  await writeJson(root, `${evidenceDir}/rollback-pointer.v2-004-staging-candidate-001.json`, {
    ...v2004CandidateArtifactBase({
      schema_version: "rollback-pointer.v1",
      release_candidate_id: "v2-004-staging-candidate-001",
      commitSha: artifactCommitSha,
      reviewedCheckout: artifactReviewedCheckout,
    }),
    controls: [
      "api.route_registration.enabled_operation_ids",
      "api.generated_client.publication_state",
      "api.openapi.exposure_policy",
      "api.rate_limit_policy_version",
      "api.webhook_dispatch_enabled.razorpay",
    ],
    preserved_evidence_tables: ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"],
  });
}

function v2004CandidateArtifactBase({ schema_version, gate, release_candidate_id, environment, status, result, commitSha, reviewedCheckout }) {
  return {
    schema_version,
    spec_id: "V2-004",
    ...(gate ? { gate } : {}),
    ...(release_candidate_id ? { release_candidate_id } : {}),
    environment: environment ?? "staging",
    ...(status ? { status } : {}),
    ...(result ? { result } : {}),
    commit_sha: commitSha,
    reviewed_checkout: reviewedCheckout,
    privacy_classification: "internal_operational",
  };
}

function v2004TrustedSmokeArtifact(mode, { commitSha, reviewedCheckout }) {
  const exportPath = `docs/release/production-readiness/v2-004/evidence/staging-${mode}-export.v2-004.json`;
  return {
    ...v2004CandidateArtifactBase({
      schema_version: "production-smoke-result.v1",
      environment: "staging",
      commitSha,
      reviewedCheckout,
    }),
    window: "v2-004-staging-candidate-001",
    mode,
    actor_role: "role:sre_oncall",
    request_id: `req_v2_004_${mode}_001`,
    result: "passed",
    evidence_source: `staging_${mode}_smoke_runner`,
    smoke_execution_id: `smoke_v2_004_${mode}_001`,
    source_system_id: "zapna-staging-smoke-runner",
    checked_at: "2026-07-01T00:00:00.000Z",
    artifact_path: exportPath,
    artifacts: [exportPath],
    checks: [{ code: "V2-004-SMOKE-MODE", status: "pass" }],
  };
}

function v2004TrustedRollbackDrill({ commitSha, reviewedCheckout }) {
  const controls = [
    "api.route_registration.enabled_operation_ids",
    "api.generated_client.publication_state",
    "api.openapi.exposure_policy",
    "api.rate_limit_policy_version",
    "api.webhook_dispatch_enabled.razorpay",
  ];
  return {
    ...v2004CandidateArtifactBase({
      schema_version: "v2-004.rollback-drill.v1",
      environment: "staging",
      commitSha,
      reviewedCheckout,
    }),
    window: "v2-004-staging-candidate-001",
    result: "passed",
    evidence_source: "staging_rollback_drill",
    drill_execution_id: "drill_v2_004_rollback_001",
    source_system_id: "zapna-staging-rollback-runner",
    operator_role: "role:sre_oncall",
    executed_at: "2026-07-01T00:00:00.000Z",
    controls: controls.map((control, index) => ({
      control,
      status: "pass",
      drill_execution_id: "drill_v2_004_rollback_001",
      operator_role: "role:sre_oncall",
      executed_at: "2026-07-01T00:00:00.000Z",
      artifacts: [`docs/release/production-readiness/v2-004/evidence/rollback-control-${index + 1}.v2-004.json`],
    })),
    preserved_evidence_tables: ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"],
  };
}

async function writeV2004TrustedBackingArtifacts(root, { commitSha, reviewedCheckout }) {
  for (const mode of ["dashboard", "rollback"]) {
    await writeJson(root, `docs/release/production-readiness/v2-004/evidence/staging-${mode}-export.v2-004.json`, {
      ...v2004CandidateArtifactBase({
        schema_version: "v2-004.staging-smoke-export.v1",
        environment: "staging",
        commitSha,
        reviewedCheckout,
      }),
      window: "v2-004-staging-candidate-001",
      mode,
      status: "pass",
      result: "passed",
      evidence_source: `staging_${mode}_smoke_runner`,
      smoke_execution_id: `smoke_v2_004_${mode}_001`,
      source_system_id: "zapna-staging-smoke-runner",
      observed_at: "2026-07-01T00:00:00.000Z",
    });
  }
  for (const [index, control] of V2_004_TEST_ROLLBACK_CONTROLS.entries()) {
    await writeJson(root, `docs/release/production-readiness/v2-004/evidence/rollback-control-${index + 1}.v2-004.json`, {
      ...v2004CandidateArtifactBase({
        schema_version: "v2-004.rollback-control-export.v1",
        environment: "staging",
        commitSha,
        reviewedCheckout,
      }),
      window: "v2-004-staging-candidate-001",
      control,
      status: "pass",
      result: "passed",
      evidence_source: "staging_rollback_drill",
      drill_execution_id: "drill_v2_004_rollback_001",
      source_system_id: "zapna-staging-rollback-runner",
      operator_role: "role:sre_oncall",
      observed_at: "2026-07-01T00:00:00.000Z",
    });
  }
}

function v2026PacketStamp(options = {}) {
  const commitSha = options.commitSha ?? "test-current";
  const dirty = options.dirty ?? false;
  const dirtyPathsHash = options.dirtyPathsHash ?? EMPTY_DIRTY_PATHS_HASH;
  const dirtyTreeHash = options.dirtyTreeHash ?? EMPTY_DIRTY_TREE_HASH;
  const dirtyPathCount = options.dirtyPathCount ?? 0;
  return `# packet
Commit SHA: ${commitSha}
Evidence Checkout: commit_sha=${commitSha} dirty=${dirty} dirty_paths_sha256=${dirtyPathsHash} dirty_tree_sha256=${dirtyTreeHash} dirty_path_count=${dirtyPathCount}
`;
}

function v2026GateEvidence(gate) {
  const checks = gate === "security-gate"
    ? v2026RequiredSecurityGateCodes().map((code) => ({ code, status: "pass" }))
    : [{ code: `${gate.toUpperCase()}-FIXTURE`, status: "pass" }];
  return {
    schema_version: "v2-026.production-readiness-gate-evidence.v1",
    spec_id: "V2-026",
    gate,
    status: "pass",
    result: "passed",
    generated_at: "2026-07-01T00:00:00.000Z",
    privacy_classification: "internal_operational",
    checks,
  };
}

function v2026RequiredSecurityGateCodes() {
  return [
    "SEC-V2-026-NO-RAW-OTP",
    "SEC-V2-026-NO-RAW-TOKEN",
    "SEC-V2-026-NO-RAW-PHONE",
    "SEC-V2-026-NO-FULL-IP",
    "SEC-V2-026-NO-RAW-KRATOS-SESSION",
    "SEC-V2-026-NO-REFRESH-TOKEN",
    "SEC-V2-026-NO-BEARER-TOKEN",
    "SEC-V2-026-NO-COOKIES",
    "SEC-V2-026-NO-WEBAUTHN-PAYLOAD",
    "SEC-V2-026-NO-TOTP-SECRET",
    "SEC-V2-026-NO-PROVIDER-SECRET",
    "SEC-V2-026-NO-PRIVATE-KEY",
    "SEC-V2-026-NO-FULL-ADDRESS",
    "SEC-V2-026-NO-PROVIDER-PAYLOAD",
    "SEC-V2-026-NO-REQUEST-RESPONSE-BODY",
  ];
}

async function writeV2026TrustedDrillArtifacts(root, options = {}) {
  const artifactDir = "docs/release/production-readiness/v2-026/evidence/artifacts";
  for (const component of [
    "otp_provider",
    "number_intelligence",
    "twilio_whatsapp",
    "kratos",
    "audit_writer",
    "redis",
    "kms",
  ]) {
    const query = options.invalidProviderMetricQuery
      ? `sum(rate(auth_provider_outage_drill_total{component="${component}"}[5m]))`
      : v2026ProviderOutageMetricQuery(component);
    await writeJson(root, `${artifactDir}/provider-outage-${component.replaceAll("_", "-")}.json`, {
      schema_version: "v2-026.staging-export-artifact.v1",
      export_id: `export_provider_outage_${component}`,
      source: "staging_provider_outage_drill",
      source_system_id: "grafana-prometheus-staging",
      captured_at: "2026-07-01T00:04:30.000Z",
      query_window: { start: "2026-07-01T00:00:00.000Z", end: "2026-07-01T00:05:00.000Z" },
      component,
      query_results: [v2026StagingQueryResult(`provider_outage_${component}`, query)],
      observed_values: {
        fail_closed: true,
        no_downstream_mutation: true,
        audit_written: true,
        audit_events: 1,
        metric_written: true,
        metric_samples: 3,
        dashboard_checked: true,
        alert_rule_evaluated: true,
      },
      evidence_records: v2026ProviderOutageEvidenceRecords(component),
      ...(options.sensitiveProviderArtifact && component === "otp_provider"
        ? { raw_phone: "+919876543210" }
        : {}),
    });
  }
  for (const { action, actionKey } of v2026RollbackActions()) {
    const query = options.invalidRollbackMetricQuery
      ? `sum(rate(auth_step_up_denied_total{action="${action}"}[5m]))`
      : v2026RollbackMetricQuery(actionKey);
    await writeJson(root, `${artifactDir}/rollback-${action.replaceAll(".", "-").replaceAll("_", "-")}.json`, {
      schema_version: "v2-026.staging-export-artifact.v1",
      export_id: `export_rollback_${action.replaceAll(".", "_")}`,
      source: "staging_auth_rollback_drill",
      source_system_id: "grafana-prometheus-staging",
      captured_at: "2026-07-01T00:04:30.000Z",
      query_window: { start: "2026-07-01T00:00:00.000Z", end: "2026-07-01T00:05:00.000Z" },
      action,
      query_results: [v2026StagingQueryResult(`rollback_${action.replaceAll(".", "_")}`, query)],
      observed_values: {
        no_downstream_mutation: true,
        audit_written: true,
        audit_events: 1,
        metric_written: true,
        metric_samples: 3,
        dashboard_checked: true,
        alert_rule_evaluated: true,
        support_dashboard_visible_within_minutes: 5,
        reenable_requires_same_approval_gate: true,
      },
      evidence_records: v2026RollbackEvidenceRecords(action),
    });
  }
}

function v2026ProviderOutageDrill(options = {}) {
  const fixtureDerived = options.fixtureDerived === true;
  return {
    schema_version: "v2-026.provider-outage-drill.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    result: "passed",
    evidence_source: fixtureDerived ? "local_fixture_provider_outage_drill" : "staging_provider_outage_drill",
    drill_execution_id: fixtureDerived ? "fixture_provider_outage_001" : "drill_v2_026_provider_outage_001",
    source_system_id: "grafana-prometheus-staging",
    operator_role: "role:sre_oncall",
    executed_at: "2026-07-01T00:00:00.000Z",
    artifacts: fixtureDerived ? ["docs/release/production-readiness/v2-026/evidence/provider-outage.fixture.json"] : [],
    privacy_classification: "internal_operational",
    scenarios: [
      "otp_provider",
      "number_intelligence",
      "twilio_whatsapp",
      "kratos",
      "audit_writer",
      "redis",
      "kms",
    ].map((component) => ({
      component,
      status: "pass",
      fail_closed: true,
      no_downstream_mutation: true,
      audit_written: true,
      metric_written: true,
      problem_code: "auth.step_up_unavailable",
      staging_export_id: `export_provider_outage_${component}`,
      dashboard_checked: true,
      alert_rule_evaluated: true,
      query_results: [v2026StagingQueryResult(
        `provider_outage_${component}`,
        options.invalidProviderMetricQuery
          ? `sum(rate(auth_provider_outage_drill_total{component="${component}"}[5m]))`
          : v2026ProviderOutageMetricQuery(component),
      )],
      artifacts: [options.placeholderArtifacts
        ? `trace://v2-026/provider-outage/${component}`
        : `docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-${component.replaceAll("_", "-")}.json`],
    })),
  };
}

function v2026RollbackDrill(options = {}) {
  const fixtureDerived = options.fixtureDerived === true;
  return {
    schema_version: "v2-026.rollback-drill.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    result: "passed",
    evidence_source: fixtureDerived ? "local_fixture_rollback_drill" : "staging_auth_rollback_drill",
    drill_execution_id: fixtureDerived ? "fixture_rollback_001" : "drill_v2_026_rollback_001",
    source_system_id: "grafana-prometheus-staging",
    operator_role: "role:sre_oncall",
    executed_at: "2026-07-01T00:00:00.000Z",
    artifacts: fixtureDerived ? ["docs/release/production-readiness/v2-026/evidence/rollback-drill.fixture.json"] : [],
    privacy_classification: "internal_operational",
    disabled_action_behavior: v2026RollbackActions().map(({ action, actionKey }) => ({
      action,
      status: "pass",
      problem_code: "auth.step_up_action_disabled",
      no_downstream_mutation: true,
      audit_written: true,
      metric_written: true,
      support_dashboard_visible_within_minutes: 5,
      reenable_requires_same_approval_gate: true,
      staging_export_id: `export_rollback_${action.replaceAll(".", "_")}`,
      dashboard_checked: true,
      alert_rule_evaluated: true,
      query_results: [v2026StagingQueryResult(
        `rollback_${action.replaceAll(".", "_")}`,
        options.invalidRollbackMetricQuery
          ? `sum(rate(auth_step_up_denied_total{action="${action}"}[5m]))`
          : v2026RollbackMetricQuery(actionKey),
      )],
      artifacts: [options.placeholderArtifacts
        ? `trace://v2-026/rollback/${action}`
        : `docs/release/production-readiness/v2-026/evidence/artifacts/rollback-${action.replaceAll(".", "-").replaceAll("_", "-")}.json`],
    })),
  };
}

function v2026AuthE2ESmoke(options = {}) {
  const result = options.result ?? "passed";
  const fixtureDerived = options.fixtureDerived === true;
  return {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    mode: "auth-e2e",
    actor_role: "role:sre_oncall",
    request_id: "req_v2_026_e2e_001",
    result,
    evidence_source: fixtureDerived ? "local_fixture_auth_e2e" : "staging_auth_e2e_smoke",
    smoke_execution_id: fixtureDerived ? "fixture_auth_e2e_001" : "smoke_v2_026_auth_e2e_001",
    source_system_id: "zapna-staging-smoke-runner",
    checked_at: "2026-07-01T00:05:00.000Z",
    artifact_path: "docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json",
    artifacts: fixtureDerived ? [
      "docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json",
      "docs/release/production-readiness/v2-026/evidence/auth-e2e.fixture.json",
    ] : [
      "docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json",
    ],
    checks: [
      { code: "V2-026-AUTH-E2E-PROVENANCE", status: result === "passed" ? "pass" : "fail", message: "Auth E2E staging smoke provenance is present." },
      ...[
        "customer_login",
        "phone_timing_parity",
        "account_deletion_fresh_proof",
        "payment_method_target_mismatch",
        "payout_config_second_approver",
        "staff_compliance_query",
        "recycled_number_support_review",
        "support_recovery_rollback",
      ].map((scenario) => ({
        code: "V2-026-AUTH-E2E-SCENARIO",
        status: result === "passed" ? "pass" : "fail",
        message: result === "passed"
          ? `${scenario} auth E2E proof passed.`
          : `${scenario} must pass with expected problem/audit evidence and at least one artifact.`,
      })),
    ],
  };
}

function v2026RateLimitCapacitySmoke(options = {}) {
  const result = options.result ?? "passed";
  const fixtureDerived = options.fixtureDerived === true;
  const status = result === "passed" ? "pass" : "fail";
  return {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    mode: "auth-rate-limit-capacity",
    actor_role: "role:sre_oncall",
    request_id: "req_v2_026_rate_limit_capacity_001",
    result,
    evidence_source: fixtureDerived ? "local_fixture_rate_limit_capacity" : "staging_rate_limit_capacity_drill",
    drill_execution_id: fixtureDerived ? "fixture_rate_limit_capacity_001" : "drill_v2_026_rate_limit_capacity_001",
    source_system_id: "zapna-staging-load-runner",
    checked_at: "2026-07-01T00:05:00.000Z",
    artifact_path: "docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json",
    artifacts: fixtureDerived ? [
      "docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json",
      "docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.fixture.json",
    ] : [
      "docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json",
    ],
    checks: [
      { code: "V2-026-RATE-LIMIT-CAPACITY-PROVENANCE", status, message: "Rate-limit capacity drill provenance is present." },
      { code: "V2-026-RATE-LIMIT-CAPACITY-OTP", status, message: "OTP send capacity drill passed at 500/min for 15 minutes." },
      { code: "V2-026-RATE-LIMIT-CAPACITY-CHALLENGE", status, message: "Step-up challenge capacity drill passed at 100/min for 15 minutes." },
      { code: "V2-026-RATE-LIMIT-CAPACITY-ADAPTER", status, message: "Identity adapter context capacity drill passed at 200/min for 15 minutes." },
    ],
  };
}

function v2026ProviderOutageMetricQuery(component) {
  const queries = {
    otp_provider: 'sum(rate(auth_proof_send_total{channel="sms",outcome="provider_unavailable"}[5m]))',
    number_intelligence: 'sum(rate(auth_number_intelligence_check_total{outcome="provider_unavailable"}[5m]))',
    twilio_whatsapp: 'sum(rate(auth_proof_send_total{channel="whatsapp",outcome="provider_unavailable"}[5m]))',
    kratos: 'sum(rate(auth_identity_adapter_context_total{reason_code="kratos_unavailable"}[5m]))',
    audit_writer: "sum(increase(auth_audit_write_failure_total[5m]))",
    redis: 'max_over_time(auth_rate_limit_postgres_fallback_active[10m]) or sum(rate(auth_rate_limit_denied_total{bucket="fail_closed"}[5m]))',
    kms: 'sum(rate(auth_step_up_denied_total{reason_code="kms_unavailable"}[5m]))',
  };
  return queries[component];
}

function v2026RollbackActions() {
  return [
    { action: "auth.account_delete", actionKey: "account_delete" },
    { action: "auth.payment_method_delete", actionKey: "payment_method_remove" },
    { action: "auth.payout_config_update", actionKey: "payout_config_change" },
  ];
}

function v2026RollbackMetricQuery(actionKey) {
  return `sum(rate(auth_step_up_denied_total{action_key="${actionKey}",reason_code="registry_disabled"}[5m]))`;
}

function v2026StagingQueryResult(query_id, query) {
  return {
    query_id,
    source: "prometheus_staging",
    query,
    executed_at: "2026-07-01T00:04:30.000Z",
    data_points: 3,
  };
}

function v2026ProviderOutageEvidenceRecords(component) {
  return [
    v2026EvidenceRecord("fail_closed", true, "staging_synthetic_probe"),
    v2026EvidenceRecord("no_downstream_mutation", true, "staging_database_audit"),
    v2026EvidenceRecord("audit_written", true, "staging_audit_log"),
    v2026EvidenceRecord("audit_events", 1, "staging_audit_log", "count"),
    v2026EvidenceRecord("metric_written", true, "prometheus_staging"),
    v2026EvidenceRecord("metric_samples", 3, "prometheus_staging", "count"),
    v2026EvidenceRecord("dashboard_checked", true, "grafana_staging"),
    v2026EvidenceRecord("alert_rule_evaluated", true, "alertmanager_staging"),
  ].map((record) => ({ ...record, component }));
}

function v2026RollbackEvidenceRecords(action) {
  return [
    v2026EvidenceRecord("no_downstream_mutation", true, "staging_database_audit"),
    v2026EvidenceRecord("audit_written", true, "staging_audit_log"),
    v2026EvidenceRecord("audit_events", 1, "staging_audit_log", "count"),
    v2026EvidenceRecord("metric_written", true, "prometheus_staging"),
    v2026EvidenceRecord("metric_samples", 3, "prometheus_staging", "count"),
    v2026EvidenceRecord("dashboard_checked", true, "grafana_staging"),
    v2026EvidenceRecord("alert_rule_evaluated", true, "alertmanager_staging"),
    v2026EvidenceRecord("support_dashboard_visible_within_minutes", 5, "support_dashboard_staging"),
    v2026EvidenceRecord("reenable_requires_same_approval_gate", true, "change_management_staging"),
  ].map((record) => ({ ...record, action }));
}

function v2026EvidenceRecord(assertion, value, source, valueKey = "value") {
  return {
    assertion,
    source,
    status: "pass",
    observed_at: "2026-07-01T00:04:30.000Z",
    [valueKey]: value,
  };
}

function v2050VerificationLedger(commitSha = "test-current") {
  return {
    schema_version: "verification-command-evidence.v1",
    commit_sha: commitSha,
    commands: evidence.REQUIRED_V2_050_VERIFICATION_COMMANDS.map((command) => ({
      command,
      exit_code: 0,
      result: "passed",
      status: "pass",
      summary: `${command} passed`,
      started_at: "2026-06-29T00:00:00.000Z",
      ended_at: "2026-06-29T00:01:00.000Z",
      artifacts: [],
    })),
  };
}

function v2050Manifest({ commitSha = "test-current", weakOwnerEvidence = false, dryRunMintedOwnerSignoffs = false, immutableReleaseCandidate = false } = {}) {
  const status = dryRunMintedOwnerSignoffs || !weakOwnerEvidence ? "approved" : "pending_independent_artifact";
  return {
    schema_version: "release-manifest.v1",
    release_candidate_id: "v2-050-staging-candidate-001",
    spec_id: "V2-050",
    environment: "staging",
    commit_sha: commitSha,
    release_candidate: immutableReleaseCandidate
      ? {
          commit_sha: commitSha,
          immutable: true,
          sealed_at: "2026-06-29T00:00:00.000Z",
          artifact_digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
        }
      : undefined,
    owner_approval_evidence: { path: "docs/release/production-readiness/v2-050/evidence/owner-approvals.v2-050.json" },
    owner_signoffs: [
      {
        role: "api_platform_owner",
        status,
        approved_by: "role:api_platform_owner",
        approved_at: "2026-06-29T00:00:00.000Z",
        approval_id: weakOwnerEvidence ? undefined : dryRunMintedOwnerSignoffs ? "approval-api-platform-v2-050-dry-run" : "approval-api-platform-v2-050",
        evidence_path: weakOwnerEvidence ? undefined : "docs/release/production-readiness/v2-050/evidence/owner-approvals.v2-050.json",
      },
      {
        role: "release_owner",
        status,
        approved_by: "role:release_owner",
        approved_at: "2026-06-29T00:00:00.000Z",
        approval_id: weakOwnerEvidence ? undefined : dryRunMintedOwnerSignoffs ? "approval-release-v2-050-dry-run" : "approval-release-v2-050",
        evidence_path: weakOwnerEvidence ? undefined : "docs/release/production-readiness/v2-050/evidence/owner-approvals.v2-050.json",
      },
    ],
    production_enablement: { status: "gated", evidence_scope: "dry_run_fixture", live_eas_device_lab_evidence_required: true },
    rollback_pointer: { path: "docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json" },
  };
}

function v2050OwnerApprovals(commitSha = "test-current") {
  return {
    schema_version: "owner-approval-evidence.v1",
    spec_id: "V2-050",
    release_candidate_id: "v2-050-staging-candidate-001",
    commit_sha: commitSha,
    approvals: [
      {
        role: "api_platform_owner",
        status: "approved",
        approval_id: "approval-api-platform-v2-050",
        approved_by_actor_id: "00000000-0000-0000-0000-000000000501",
        approved_at: "2026-06-29T00:00:00.000Z",
        evidence_source: "independent_owner_approval_artifact",
      },
      {
        role: "release_owner",
        status: "approved",
        approval_id: "approval-release-v2-050",
        approved_by_actor_id: "00000000-0000-0000-0000-000000000502",
        approved_at: "2026-06-29T00:00:00.000Z",
        evidence_source: "independent_owner_approval_artifact",
      },
    ],
  };
}

function v2050MobileReleaseFixture({ commitSha = "test-current" } = {}) {
  return {
    commit_sha: commitSha,
    releases: [{ app: "customer", platform: "android", update_channel: "production", status: "production_active", store_url: "https://example.invalid/customer" }],
  };
}

function v2050EASRolloutFixture({ commitSha = "test-current" } = {}) {
  return {
    commit_sha: commitSha,
    evidence_class: "dry_run_fixture",
    production_enablement_status: "gated_until_live_eas_device_lab_evidence",
    covered_surfaces: ["customer", "picker", "rider"].flatMap((app) => ["android", "ios"].map((platform) => ({
      app,
      platform,
      staging_smoke_id: `smoke_fixture_${app}_${platform}`,
      production_rollout_evidence_id: `dryrun_fixture_${app}_${platform}`,
      device_lab_evidence_status: "required_before_production_enablement",
    }))),
    decisions: [{ approved_by_actor_id: "role:release_owner" }, { decision: "revert_update", approved_by_actor_id: "role:release_owner" }],
  };
}

function v2050APIPromotion({ commitSha = "test-current" } = {}) {
  return {
    schema_version: "api-ci-promotion.v1",
    spec_id: "V2-050",
    commit_sha: commitSha,
    warning_mode_started_at: "2026-06-15T00:00:00.000Z",
    blocking_promoted_at: "2026-06-29T00:00:00.000Z",
    zero_blocking_warnings_business_days: 10,
    generated_client_diff_clean: true,
    old_client_fixtures_passing: true,
    non_blocking_flaky_warning_rate: 0,
    no_request_or_response_bodies: true,
    signoffs: {
      api_platform_owner: { approved: true },
      release_owner: { approved: true },
    },
  };
}

function v2050RollbackPointer({ commitSha = "test-current", generatedClientArtifacts } = {}) {
  return {
    schema_version: "rollback-pointer.v1",
    spec_id: "V2-050",
    release_candidate_id: "v2-050-staging-candidate-001",
    commit_sha: commitSha,
    controls: [
      "api.route_deprecation_rollback",
      "api.route_sunset_rollback",
      "api.mobile_policy_rollback",
      "api.force_upgrade_rollback",
      "api.eas_update_revert",
      "api.eas_update_republish",
      "api.eas_rollout_decision_rollback_evidence",
      "api.generated_client_rollback",
    ],
    preserved_evidence_tables: [
      "api_route_version",
      "api_audit_log",
      "api_compatibility_observation",
      "eas_rollout_decision",
      "api_generated_client_artifact",
    ],
    generated_client_artifacts: generatedClientArtifacts ?? [
      "packages/api-client-ts/openapi-client-manifest.json",
      "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
      "packages/api-client-ts/src/generated/core.ts",
    ],
  };
}

async function v2029GitFixture({ commitEvidenceSource = true } = {}) {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-029-readiness-"));
  v2029Git(root, ["init", "--initial-branch=main"]);
  v2029Git(root, ["config", "user.email", "fixture@example.invalid"]);
  v2029Git(root, ["config", "user.name", "V2-029 Fixture"]);
  await writeFixture(root, "docs/specs/V2-029-upload-service.md", "# V2-029\n");
  await writeFixture(root, "docs/plans/V2-029/V2-029-00-plan-index.md", "# Index\n\n- [ ] V2-029 production ready for the declared scope: requires approval.\n");
  await writeFixture(root, "docs/plans/V2-029/V2-029-08-observability-privacy-rollback-evidence.md", "# Plan 08\n");
  await writeFixture(root, "docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md", "# Plan 09\n\n- [ ] Review procedure complete.\n");
  await writeFixture(root, "docs/release/production-readiness/v2-029/rollback-drill.md", "# Rollback\n");
  await writeFixture(root, "old-name.txt", "rename-content\n");
  await writeFixture(root, "delete-me.txt", "delete-content\n");
  v2029Git(root, ["add", "."]);
  v2029Git(root, ["commit", "-m", "target"]);
  const targetSha = v2029Git(root, ["rev-parse", "HEAD"]).stdout.trim();
  v2029Git(root, ["mv", "old-name.txt", "new-name.txt"]);
  await writeFixture(root, "added.txt", "added-content\n");
  v2029Git(root, ["rm", "delete-me.txt"]);
  v2029Git(root, ["add", "."]);
  v2029Git(root, ["commit", "-m", "reviewed implementation"]);
  const implementationSha = v2029Git(root, ["rev-parse", "HEAD"]).stdout.trim();
  if (commitEvidenceSource) {
    await writeJson(root, "docs/release/production-readiness/v2-029/evidence/verification-commands.json", {
      schema_version: "verification-command-evidence.v1",
      spec_id: "V2-029",
      commands: v2029VerificationEvidence(implementationSha),
    });
    v2029Git(root, ["add", "docs/release/production-readiness/v2-029/evidence/verification-commands.json"]);
    v2029Git(root, ["commit", "-m", "verification evidence"]);
  }
  const reviewedSha = v2029Git(root, ["rev-parse", "HEAD"]).stdout.trim();
  return { root, targetSha, reviewedSha };
}

async function v2029FinalFixture() {
  const fixture = await v2029GitFixture();
  const artifacts = await pack.createV2029ImmutableArtifacts(v2029PackOptions(fixture));
  const preReview = await readiness.evaluateV2029PreReview({ root: fixture.root, ...artifacts });
  const independentReview = v2029IndependentReview(artifacts, preReview);
  const trustedAttestation = v2029TrustedReviewAttestation(artifacts, independentReview);
  const trustedMetadata = v2029TrustedReviewMetadata(artifacts, trustedAttestation);
  const verdict = v2029Verdict(artifacts, preReview, independentReview, trustedAttestation, trustedMetadata);
  const s1Evidence = v2029Plan09S1Evidence(artifacts, preReview, verdict, independentReview, trustedAttestation, trustedMetadata);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/reviewer-packet.md", artifacts.packet);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/verification-commands.json", artifacts.ledger);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/pre-review-output.json", preReview);
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/production-readiness-verdict.json", verdict);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/independent-review.md", independentReview);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/plan-09-verification.md", s1Evidence);
  v2029Git(fixture.root, ["add", "docs/release/production-readiness/v2-029"]);
  v2029Git(fixture.root, ["commit", "-m", "review artifacts"]);
  const pairSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();
  const evaluation = await readiness.evaluateV2029Final({ root: fixture.root, ...artifacts, preReview, verdict, evaluationHeadSha: pairSha, trustedReviewAttestation: trustedAttestation, trustedReviewMetadata: trustedMetadata });
  await writeJson(fixture.root, "docs/release/production-readiness/v2-029/final-gate-evaluation.json", evaluation);
  await writeFixture(fixture.root, "docs/release/production-readiness/v2-029/plan-09-verification.md", v2029Plan09Evidence(s1Evidence, artifacts, preReview, verdict, evaluation, pairSha));
  v2029Git(fixture.root, ["add", "docs/release/production-readiness/v2-029"]);
  v2029Git(fixture.root, ["commit", "-m", "evaluation"]);
  const resultSha = v2029Git(fixture.root, ["rev-parse", "HEAD"]).stdout.trim();
  return {
    root: fixture.root,
    resultSha,
    pairSha,
    artifacts,
    preReview,
    verdict,
    trustedReviewAttestation: trustedAttestation,
    trustedReviewMetadata: trustedMetadata,
    validationOptions: {
      root: fixture.root, ...artifacts, preReview, verdict, evaluation, pairSha, resultSha, trustedReviewAttestation: trustedAttestation, trustedReviewMetadata: trustedMetadata,
      eventBaseSha: artifacts.ledger.target_sha,
      configuredTargetTipSha: artifacts.ledger.target_sha,
    },
  };
}

function v2029PackOptions(fixture, overrides = {}) {
  const reviewedSha = overrides.reviewedSha ?? fixture.reviewedSha;
  return {
    root: fixture.root,
    targetSha: overrides.targetSha ?? fixture.targetSha,
    baseSha: overrides.baseSha ?? fixture.targetSha,
    reviewedSha,
    out: overrides.out ?? "docs/release/production-readiness/v2-029/reviewer-packet.md",
    ledgerOut: overrides.ledgerOut ?? "docs/release/production-readiness/v2-029/verification-commands.json",
  };
}

function v2029VerificationEvidence(reviewedSha) {
  return evidence.REQUIRED_V2_029_VERIFICATION_COMMANDS.map((command, index) => ({
    command,
    exit_code: 0,
    result: "passed",
    status: "pass",
    summary: `${command} passed with failed=0`,
    started_at: `2026-07-12T00:${String(index).padStart(2, "0")}:00.000Z`,
    ended_at: `2026-07-12T00:${String(index).padStart(2, "0")}:30.000Z`,
    actor: "fixture:verification-runner",
    tool: "fixture-shell",
    artifacts: [],
    reviewed_implementation_sha: reviewedSha,
  }));
}

function v2029Git(root, args) {
  const result = spawnSync("git", args, { cwd: root, encoding: "utf8" });
  if (result.status !== 0 && !args.includes("checkout")) {
    assert.fail(`git ${args.join(" ")} failed: ${result.stderr}`);
  }
  return result;
}

function v2029StatusPaths(root) {
  return v2029Git(root, ["status", "--porcelain", "-z", "--untracked-files=all"]).stdout
    .split("\0")
    .filter(Boolean)
    .map((entry) => entry.slice(3).replaceAll("\\", "/"))
    .sort();
}

function v2029Verdict(artifacts, preReview, independentReview, trustedAttestation, trustedMetadata) {
  return {
    schema_version: "v2-029-production-readiness-verdict.v1",
    spec_id: "V2-029",
    verdict: "APPROVE_PRODUCTION_READY",
    target_sha: artifacts.ledger.target_sha,
    base_sha: artifacts.ledger.base_sha,
    reviewed_implementation_sha: artifacts.ledger.reviewed_implementation_sha,
    packet_sha256: pack.sha256CanonicalJson(artifacts.packet),
    ledger_sha256: pack.sha256CanonicalJson(artifacts.ledger),
    pre_review_output_sha256: pack.sha256CanonicalJson(preReview),
    reviewer: "github-user:202:independent-reviewer",
    independence_attestation: "independent reviewer separate from implementation owner",
    independent_review_sha256: independentReview ? pack.sha256CanonicalJson(independentReview) : undefined,
    trusted_review_attestation_sha256: trustedAttestation ? pack.sha256CanonicalJson(trustedAttestation) : undefined,
    trusted_review_metadata_sha256: trustedMetadata ? pack.sha256CanonicalJson(trustedMetadata) : undefined,
    review_run_id: trustedAttestation?.review_run_id,
    review_artifact_id: trustedMetadata?.review_artifact_id,
  };
}

function v2029IndependentReview(artifacts, preReview, options = {}) {
  const reviewerSubject = options.reviewerSubject ?? "github-user:202:independent-reviewer";
  const implementationOwnerSubject = options.implementationOwnerSubject ?? "github-user:101:implementation-owner";
  return `APPROVE_PRODUCTION_READY
Reviewer: ${reviewerSubject}
Independence Attestation: independent reviewer separate from implementation owner
Trusted Review Source: github-protected-independent-review
Reviewer Subject: ${reviewerSubject}
Implementation Owner Subject: ${implementationOwnerSubject}
Review Run ID: 9001
Pull Request Number: 3
GitHub Review ID: 8080
Target SHA: ${artifacts.ledger.target_sha}
Base SHA: ${artifacts.ledger.base_sha}
Reviewed Implementation SHA: ${artifacts.ledger.reviewed_implementation_sha}
Packet SHA-256: ${pack.sha256CanonicalJson(artifacts.packet)}
Ledger SHA-256: ${pack.sha256CanonicalJson(artifacts.ledger)}
Pre-Review Output SHA-256: ${pack.sha256CanonicalJson(preReview)}
Scope: security privacy tenant isolation idempotency ownership failure behavior operations rollback forbidden scope
`;
}

function v2029TrustedReviewAttestation(artifacts, independentReview, options = {}) {
  const reviewerSubject = options.reviewerSubject ?? "github-user:202:independent-reviewer";
  const implementationOwnerSubject = options.implementationOwnerSubject ?? "github-user:101:implementation-owner";
  const reviewer = v2029TestGithubUser(reviewerSubject);
  const implementationOwner = v2029TestGithubUser(implementationOwnerSubject);
  const reviewFields = new Map(independentReview.split(/\r?\n/).slice(1).map((line) => {
    const separator = line.indexOf(":");
    return separator > 0 ? [line.slice(0, separator).trim(), line.slice(separator + 1).trim()] : [line, ""];
  }));
  const apiMetadata = {
    schema_version: "v2-029-independent-review-api-metadata.v1",
    source: "github-api-protected-independent-review",
    repository: { id: 4242, full_name: "Lovuwer/Zapna-v4" },
    pull_request: {
      number: 3, url: "https://github.com/Lovuwer/Zapna-v4/pull/3", author: implementationOwner,
      head_sha: artifacts.ledger.reviewed_implementation_sha, head_repository: "Lovuwer/Zapna-v4",
      base_sha: artifacts.ledger.target_sha, base_ref: "main", base_repository: "Lovuwer/Zapna-v4",
      merge_base_sha: artifacts.ledger.base_sha,
    },
    review: {
      id: 8080, url: "https://github.com/Lovuwer/Zapna-v4/pull/3#pullrequestreview-8080", author: reviewer,
      commit_id: artifacts.ledger.reviewed_implementation_sha, state: "APPROVED",
      submitted_at: "2026-07-13T12:00:00Z", verdict: "APPROVE_PRODUCTION_READY",
      body_sha256: `sha256:${"4".repeat(64)}`,
    },
    actor: reviewer,
    protected_environment: { name: "v2-029-independent-review", required_reviewer_rule_count: 1 },
    workflow: {
      path: ".github/workflows/v2-029-independent-review.yml",
      ref: "Lovuwer/Zapna-v4/.github/workflows/v2-029-independent-review.yml@refs/heads/main",
      sha: "c".repeat(40), blob_oid: "d".repeat(40), content_sha256: `sha256:${"5".repeat(64)}`,
      run_id: "9001", run_attempt: 2, event_name: "workflow_dispatch",
      artifact_name: `v2-029-independent-review-${artifacts.ledger.reviewed_implementation_sha}`,
    },
  };
  return {
    schema_version: "v2-029-trusted-review-attestation.v2",
    source: "github-protected-independent-review",
    repository: "Lovuwer/Zapna-v4",
    repository_id: 4242,
    pull_request_number: 3,
    target_sha: artifacts.ledger.target_sha,
    base_sha: artifacts.ledger.base_sha,
    reviewed_implementation_sha: artifacts.ledger.reviewed_implementation_sha,
    packet_sha256: pack.sha256CanonicalJson(artifacts.packet),
    ledger_sha256: pack.sha256CanonicalJson(artifacts.ledger),
    pre_review_output_sha256: reviewFields.get("Pre-Review Output SHA-256"),
    verdict: "APPROVE_PRODUCTION_READY",
    review_id: 8080,
    github_review_body_sha256: apiMetadata.review.body_sha256,
    independent_review_sha256: pack.sha256CanonicalJson(independentReview),
    reviewer_subject: reviewerSubject,
    implementation_owner_subject: implementationOwnerSubject,
    protected_environment: "v2-029-independent-review",
    workflow_path: ".github/workflows/v2-029-independent-review.yml",
    workflow_ref: apiMetadata.workflow.ref,
    workflow_sha: apiMetadata.workflow.sha,
    workflow_blob_oid: apiMetadata.workflow.blob_oid,
    workflow_content_sha256: apiMetadata.workflow.content_sha256,
    review_run_id: "9001",
    review_run_attempt: 2,
    artifact_name: apiMetadata.workflow.artifact_name,
    api_metadata_sha256: pack.sha256CanonicalJson(apiMetadata),
    _apiMetadata: apiMetadata,
  };
}

function v2029TrustedReviewMetadata(artifacts, attestation) {
  const apiMetadata = attestation._apiMetadata;
  delete attestation._apiMetadata;
  return {
    schema_version: "v2-029-trusted-review-metadata.v2",
    verification_source: "github-api-attestation-protected-workflow",
    repository: "Lovuwer/Zapna-v4",
    workflow_path: ".github/workflows/v2-029-independent-review.yml",
    review_run_id: attestation.review_run_id,
    review_run_attempt: attestation.review_run_attempt,
    review_artifact_id: "7001",
    artifact_name: attestation.artifact_name,
    run_head_sha: attestation.workflow_sha,
    trusted_default_branch: "main",
    trusted_workflow_sha: attestation.workflow_sha,
    trusted_workflow_blob_oid: attestation.workflow_blob_oid,
    trusted_workflow_content_sha256: attestation.workflow_content_sha256,
    pull_request_number: attestation.pull_request_number,
    review_id: attestation.review_id,
    verdict: attestation.verdict,
    producer_api_metadata: apiMetadata,
    producer_api_metadata_sha256: pack.sha256CanonicalJson(apiMetadata),
    attestation_sha256: pack.sha256CanonicalJson(attestation),
  };
}

function v2029TestGithubUser(subject) {
  const match = /^github-user:(\d+):([a-z0-9-]+)$/.exec(subject);
  return match ? { login: match[2], id: Number(match[1]) } : { login: "invalid-subject", id: 999 };
}

function v2029GithubAuthorityFixture() {
  const targetSha = "a".repeat(40);
  const reviewedSha = "b".repeat(40);
  const reviewer = { login: "independent-reviewer", id: 202 };
  return {
    repository: { full_name: "Lovuwer/Zapna-v4", id: 4242, default_branch: "main" },
    pullRequest: {
      number: 3,
      html_url: "https://github.com/Lovuwer/Zapna-v4/pull/3",
      user: { login: "implementation-owner", id: 101 },
      head: { sha: reviewedSha, repo: { full_name: "Lovuwer/Zapna-v4", id: 4242 } },
      base: { sha: targetSha, ref: "main", repo: { full_name: "Lovuwer/Zapna-v4", id: 4242 } },
    },
    review: {
      id: 8080,
      html_url: "https://github.com/Lovuwer/Zapna-v4/pull/3#pullrequestreview-8080",
      user: reviewer,
      commit_id: reviewedSha,
      state: "APPROVED",
      submitted_at: "2026-07-13T12:00:00Z",
      body: `APPROVE_PRODUCTION_READY
Target SHA: ${targetSha}
Base SHA: ${targetSha}
Reviewed Implementation SHA: ${reviewedSha}
Packet SHA-256: sha256:${"1".repeat(64)}
Ledger SHA-256: sha256:${"2".repeat(64)}
Pre-Review Output SHA-256: sha256:${"3".repeat(64)}
Scope: security privacy tenant isolation idempotency ownership failure behavior operations rollback forbidden scope
`,
    },
    actor: reviewer,
    environment: {
      name: "v2-029-independent-review",
      protection_rules: [{
        type: "required_reviewers",
        reviewers: [{ type: "User", reviewer: { login: "release-approver", id: 303 } }],
      }],
    },
    mergeBaseSha: targetSha,
    workflow: {
      path: ".github/workflows/v2-029-independent-review.yml",
      ref: "Lovuwer/Zapna-v4/.github/workflows/v2-029-independent-review.yml@refs/heads/main",
      sha: "c".repeat(40),
      blobOid: "d".repeat(40),
      contentSha256: `sha256:${"5".repeat(64)}`,
      runId: "9001",
      runAttempt: "2",
      eventName: "workflow_dispatch",
    },
    trustedWorkflow: {
      default_branch: "main",
      ref: "refs/heads/main",
      commit_sha: "c".repeat(40),
      path: ".github/workflows/v2-029-independent-review.yml",
      blob_oid: "d".repeat(40),
      content_sha256: `sha256:${"5".repeat(64)}`,
    },
  };
}

function v2029Plan09S1Evidence(artifacts, preReview, verdict, independentReview, trustedAttestation, trustedMetadata) {
  return `# V2-029 Plan 09 Verification

## Independent Review Evidence

schema_version: v2-029-plan-09-verification.v1
target_sha: ${artifacts.ledger.target_sha}
base_sha: ${artifacts.ledger.base_sha}
reviewed_implementation_sha: ${artifacts.ledger.reviewed_implementation_sha}
packet_sha256: ${pack.sha256CanonicalJson(artifacts.packet)}
ledger_sha256: ${pack.sha256CanonicalJson(artifacts.ledger)}
pre_review_output_sha256: ${pack.sha256CanonicalJson(preReview)}
reviewer: ${verdict.reviewer}
verdict: ${verdict.verdict}
independent_review_sha256: ${pack.sha256CanonicalJson(independentReview)}
trusted_review_attestation_sha256: ${pack.sha256CanonicalJson(trustedAttestation)}
trusted_review_metadata_sha256: ${pack.sha256CanonicalJson(trustedMetadata)}
review_run_id: ${trustedAttestation.review_run_id}
review_artifact_id: ${trustedMetadata.review_artifact_id}
pre_review_command: repo:production-ready --spec V2-029 --phase pre-review
pre_review_exit_code: 0
blockers: none
`;
}

function v2029Plan09Evidence(s1Evidence, artifacts, preReview, verdict, evaluation, reviewArtifactSha) {
  return `${s1Evidence.trimEnd()}

## Final Evaluation Evidence

review_artifact_sha: ${reviewArtifactSha}
evaluation_sha256: ${pack.sha256CanonicalJson(evaluation)}
reviewer: ${verdict.reviewer}
verdict: ${verdict.verdict}
command: repo:production-ready --spec V2-029 --phase final --mode evaluate
exit_code: ${evaluation.status === "pass" ? 0 : 1}
`;
}

function v2029S2CommandMetadata(resultSha, targetSha) {
  return {
    schema_version: "v2-029-final-validation-command.v1",
    command: "repo:production-ready --spec V2-029 --phase final --mode validate",
    exit_code: 0,
    target_sha: targetSha,
    event_base_sha: targetSha,
    configured_target_tip_sha: targetSha,
    result_sha: resultSha,
  };
}
