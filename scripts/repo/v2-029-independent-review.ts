import { mkdir, readFile, writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

import { sha256CanonicalJson } from "./production-readiness-pack.ts";

const REPOSITORY = "Lovuwer/Zapna-v4";
const PRODUCER_WORKFLOW = ".github/workflows/v2-029-independent-review.yml";
const PROTECTED_ENVIRONMENT = "v2-029-independent-review";
const DEFAULT_BRANCH = "main";
const PRODUCER_WORKFLOW_REF = `${REPOSITORY}/${PRODUCER_WORKFLOW}@refs/heads/${DEFAULT_BRANCH}`;
const VERDICTS = new Set(["APPROVE_PRODUCTION_READY", "BLOCK_NOT_PRODUCTION_READY"]);
const SHA1 = /^[a-f0-9]{40}$/;
const SHA256 = /^sha256:[a-f0-9]{64}$/;

export function createV2029IndependentReviewAuthority(input) {
  const facts = authorityFacts(input);
  const reviewFields = colonFields(input.review.body);
  for (const [name, expected] of [
    ["Target SHA", facts.targetSha],
    ["Base SHA", facts.baseSha],
    ["Reviewed Implementation SHA", facts.reviewedSha],
  ]) {
    if (reviewFields.get(name) !== expected) throw new Error(`GitHub review binding mismatch for ${name}.`);
  }
  for (const name of ["Packet SHA-256", "Ledger SHA-256", "Pre-Review Output SHA-256"]) {
    if (!SHA256.test(reviewFields.get(name) ?? "")) throw new Error(`GitHub review requires exact ${name}.`);
  }
  const scope = "security privacy tenant isolation idempotency ownership failure behavior operations rollback forbidden scope";
  if (reviewFields.get("Scope") !== scope) throw new Error("GitHub review scope binding is incomplete.");

  const apiMetadata = {
    schema_version: "v2-029-independent-review-api-metadata.v1",
    source: "github-api-protected-independent-review",
    repository: { id: facts.repositoryId, full_name: REPOSITORY },
    pull_request: {
      number: facts.pullRequestNumber,
      url: input.pullRequest.html_url,
      author: facts.implementationOwner,
      head_sha: facts.reviewedSha,
      head_repository: input.pullRequest.head.repo.full_name,
      base_sha: facts.targetSha,
      base_ref: input.pullRequest.base.ref,
      base_repository: input.pullRequest.base.repo.full_name,
      merge_base_sha: facts.baseSha,
    },
    review: {
      id: facts.reviewId,
      url: input.review.html_url,
      author: facts.reviewer,
      commit_id: input.review.commit_id,
      state: input.review.state,
      submitted_at: input.review.submitted_at,
      verdict: facts.verdict,
      body_sha256: sha256CanonicalJson(input.review.body),
    },
    actor: facts.actor,
    protected_environment: {
      name: PROTECTED_ENVIRONMENT,
      required_reviewer_rule_count: requiredReviewerRuleCount(input.environment),
    },
    workflow: {
      path: PRODUCER_WORKFLOW,
      ref: input.workflow.ref,
      sha: input.workflow.sha,
      blob_oid: input.workflow.blobOid,
      content_sha256: input.workflow.contentSha256,
      run_id: facts.runId,
      run_attempt: facts.runAttempt,
      event_name: "workflow_dispatch",
      artifact_name: facts.artifactName,
    },
  };

  const independentReview = renderIndependentReview(input.review.body, facts, scope);
  const attestation = {
    schema_version: "v2-029-trusted-review-attestation.v2",
    source: "github-protected-independent-review",
    repository: REPOSITORY,
    repository_id: facts.repositoryId,
    pull_request_number: facts.pullRequestNumber,
    target_sha: facts.targetSha,
    base_sha: facts.baseSha,
    reviewed_implementation_sha: facts.reviewedSha,
    packet_sha256: reviewFields.get("Packet SHA-256"),
    ledger_sha256: reviewFields.get("Ledger SHA-256"),
    pre_review_output_sha256: reviewFields.get("Pre-Review Output SHA-256"),
    verdict: facts.verdict,
    review_id: facts.reviewId,
    github_review_body_sha256: apiMetadata.review.body_sha256,
    independent_review_sha256: sha256CanonicalJson(independentReview),
    reviewer_subject: githubSubject(facts.reviewer),
    implementation_owner_subject: githubSubject(facts.implementationOwner),
    protected_environment: PROTECTED_ENVIRONMENT,
    workflow_path: PRODUCER_WORKFLOW,
    workflow_ref: input.workflow.ref,
    workflow_sha: input.workflow.sha,
    workflow_blob_oid: input.workflow.blobOid,
    workflow_content_sha256: input.workflow.contentSha256,
    review_run_id: facts.runId,
    review_run_attempt: facts.runAttempt,
    artifact_name: facts.artifactName,
    api_metadata_sha256: sha256CanonicalJson(apiMetadata),
  };
  return { attestation, apiMetadata, independentReview };
}

export function verifyV2029IndependentReviewAuthority(input) {
  const reproduced = createV2029IndependentReviewAuthority(input);
  if (sha256CanonicalJson(input.attestation) !== sha256CanonicalJson(reproduced.attestation)) {
    throw new Error("Trusted attestation does not match fresh GitHub API identity and review provenance.");
  }
  if (sha256CanonicalJson(input.apiMetadata) !== sha256CanonicalJson(reproduced.apiMetadata)) {
    throw new Error("Downloaded API metadata does not match fresh GitHub API identity and review provenance.");
  }
  const run = input.workflowRun;
  if (String(run?.id) !== reproduced.attestation.review_run_id
    || run?.head_sha !== reproduced.attestation.workflow_sha
    || run?.path !== PRODUCER_WORKFLOW
    || run?.event !== "workflow_dispatch"
    || Number(run?.run_attempt) !== Number(reproduced.attestation.review_run_attempt)
    || run?.conclusion !== "success") {
    throw new Error("Independent-review workflow run API provenance mismatch.");
  }
  const artifact = input.artifact;
  if (!positiveInteger(artifact?.id) || artifact?.name !== reproduced.attestation.artifact_name
    || artifact?.expired !== false || String(artifact?.workflow_run?.id) !== reproduced.attestation.review_run_id) {
    throw new Error("Independent-review artifact API provenance mismatch.");
  }
  const trustedWorkflow = input.trustedWorkflow;
  if (trustedWorkflow?.default_branch !== DEFAULT_BRANCH
    || trustedWorkflow?.ref !== `refs/heads/${DEFAULT_BRANCH}`
    || trustedWorkflow?.commit_sha !== reproduced.attestation.workflow_sha
    || trustedWorkflow?.path !== PRODUCER_WORKFLOW
    || trustedWorkflow?.blob_oid !== reproduced.attestation.workflow_blob_oid
    || trustedWorkflow?.content_sha256 !== reproduced.attestation.workflow_content_sha256) {
    throw new Error("Fetched trusted workflow commit/blob does not match the attested producer definition.");
  }
  return {
    schema_version: "v2-029-trusted-review-metadata.v2",
    verification_source: "github-api-attestation-protected-workflow",
    repository: REPOSITORY,
    workflow_path: PRODUCER_WORKFLOW,
    review_run_id: reproduced.attestation.review_run_id,
    review_run_attempt: reproduced.attestation.review_run_attempt,
    review_artifact_id: String(artifact.id),
    artifact_name: artifact.name,
    run_head_sha: run.head_sha,
    trusted_default_branch: trustedWorkflow.default_branch,
    trusted_workflow_sha: trustedWorkflow.commit_sha,
    trusted_workflow_blob_oid: trustedWorkflow.blob_oid,
    trusted_workflow_content_sha256: trustedWorkflow.content_sha256,
    pull_request_number: reproduced.attestation.pull_request_number,
    review_id: reproduced.attestation.review_id,
    verdict: reproduced.attestation.verdict,
    producer_api_metadata: input.apiMetadata,
    producer_api_metadata_sha256: sha256CanonicalJson(input.apiMetadata),
    attestation_sha256: sha256CanonicalJson(input.attestation),
  };
}

function authorityFacts(input) {
  if (input?.repository?.full_name !== REPOSITORY || input.repository.default_branch !== DEFAULT_BRANCH || !positiveInteger(input.repository.id)) {
    throw new Error(`Independent review must run for exact repository ${REPOSITORY}.`);
  }
  const repositoryId = Number(input.repository.id);
  const pullRequestNumber = Number(input?.pullRequest?.number);
  if (!positiveInteger(pullRequestNumber) || input.pullRequest.base?.repo?.full_name !== REPOSITORY
    || input.pullRequest.head?.repo?.full_name !== REPOSITORY) {
    throw new Error("Independent review requires an exact same-repository pull request.");
  }
  const targetSha = exactSha(input.pullRequest.base?.sha, "pull request target SHA");
  const reviewedSha = exactSha(input.pullRequest.head?.sha, "pull request reviewed SHA");
  const baseSha = exactSha(input.mergeBaseSha, "merge-base SHA");
  if (baseSha !== targetSha) throw new Error("Independent review requires B0 to equal T0.");
  if (input.review?.commit_id !== reviewedSha || !positiveInteger(input.review?.id)) {
    throw new Error("GitHub review must bind the exact S0 commit and review ID.");
  }
  const verdict = firstLine(input.review.body);
  if (!VERDICTS.has(verdict)) throw new Error("GitHub review must begin with an exact production-readiness verdict.");
  if ((verdict === "APPROVE_PRODUCTION_READY" && input.review.state !== "APPROVED")
    || (verdict === "BLOCK_NOT_PRODUCTION_READY" && input.review.state !== "CHANGES_REQUESTED")) {
    throw new Error("GitHub review state does not match its exact production-readiness verdict.");
  }
  const reviewer = githubUser(input.review.user, "reviewer");
  const implementationOwner = githubUser(input.pullRequest.user, "implementation owner");
  const actor = githubUser(input.actor, "workflow actor");
  if (reviewer.id === implementationOwner.id || reviewer.login === implementationOwner.login) {
    throw new Error("Independent reviewer and implementation owner must be distinct GitHub identities.");
  }
  if (actor.id !== reviewer.id || actor.login !== reviewer.login) {
    throw new Error("Protected workflow actor must match the GitHub API review author.");
  }
  if (input.environment?.name !== PROTECTED_ENVIRONMENT || requiredReviewerRuleCount(input.environment) < 1) {
    throw new Error("Independent review requires the protected environment and a required reviewer rule.");
  }
  if (input.workflow?.path !== PRODUCER_WORKFLOW || input.workflow?.eventName !== "workflow_dispatch"
    || input.workflow.ref !== PRODUCER_WORKFLOW_REF || !SHA1.test(input.workflow.sha ?? "")
    || !SHA1.test(input.workflow.blobOid ?? "") || !SHA256.test(input.workflow.contentSha256 ?? "")
    || !positiveInteger(input.workflow.runId) || !positiveInteger(input.workflow.runAttempt)) {
    throw new Error("Independent review workflow provenance is missing or untrusted.");
  }
  const runId = String(input.workflow.runId);
  const runAttempt = Number(input.workflow.runAttempt);
  return {
    repositoryId, pullRequestNumber, targetSha, baseSha, reviewedSha, verdict,
    reviewer, implementationOwner, actor, reviewId: Number(input.review.id), runId, runAttempt,
    artifactName: `v2-029-independent-review-${reviewedSha}`,
  };
}

function renderIndependentReview(body, facts, scope) {
  const fields = colonFields(body);
  return `${facts.verdict}\nReviewer: ${githubSubject(facts.reviewer)}\nIndependence Attestation: independent reviewer separate from implementation owner\nTrusted Review Source: github-protected-independent-review\nReviewer Subject: ${githubSubject(facts.reviewer)}\nImplementation Owner Subject: ${githubSubject(facts.implementationOwner)}\nReview Run ID: ${facts.runId}\nPull Request Number: ${facts.pullRequestNumber}\nGitHub Review ID: ${facts.reviewId}\nTarget SHA: ${facts.targetSha}\nBase SHA: ${facts.baseSha}\nReviewed Implementation SHA: ${facts.reviewedSha}\nPacket SHA-256: ${fields.get("Packet SHA-256")}\nLedger SHA-256: ${fields.get("Ledger SHA-256")}\nPre-Review Output SHA-256: ${fields.get("Pre-Review Output SHA-256")}\nScope: ${scope}\n`;
}

function colonFields(body) {
  const fields = new Map();
  for (const line of String(body ?? "").split(/\r?\n/).slice(1)) {
    const separator = line.indexOf(":");
    if (separator > 0) fields.set(line.slice(0, separator).trim(), line.slice(separator + 1).trim());
  }
  return fields;
}

function githubUser(value, label) {
  const login = String(value?.login ?? "").toLowerCase();
  const id = Number(value?.id);
  if (!/^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/.test(login) || !positiveInteger(id)) {
    throw new Error(`GitHub API ${label} identity is invalid.`);
  }
  return { login, id };
}

function githubSubject(user) {
  return `github-user:${user.id}:${user.login}`;
}

function requiredReviewerRuleCount(environment) {
  return (environment?.protection_rules ?? []).filter((rule) =>
    rule?.type === "required_reviewers" && Array.isArray(rule.reviewers) && rule.reviewers.length > 0).length;
}

function firstLine(value) {
  return String(value ?? "").split(/\r?\n/, 1)[0].trim();
}

function exactSha(value, label) {
  if (!SHA1.test(value ?? "")) throw new Error(`Independent review ${label} is invalid.`);
  return value;
}

function positiveInteger(value) {
  return Number.isSafeInteger(Number(value)) && Number(value) > 0;
}

function nonEmpty(value) {
  return typeof value === "string" && value.trim() !== "";
}

async function readJson(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index < 0 ? undefined : process.argv[index + 1];
}

function workflowContext() {
  return {
    path: PRODUCER_WORKFLOW,
    ref: process.env.GITHUB_WORKFLOW_REF,
    sha: process.env.GITHUB_WORKFLOW_SHA,
    blobOid: process.env.V2_029_WORKFLOW_BLOB_OID,
    contentSha256: process.env.V2_029_WORKFLOW_CONTENT_SHA256,
    runId: process.env.GITHUB_RUN_ID,
    runAttempt: process.env.GITHUB_RUN_ATTEMPT,
    eventName: process.env.GITHUB_EVENT_NAME,
  };
}

async function commonCliInput() {
  return {
    repository: await readJson(valueAfter("--repository-json")),
    pullRequest: await readJson(valueAfter("--pull-request-json")),
    review: await readJson(valueAfter("--review-json")),
    actor: await readJson(valueAfter("--actor-json")),
    environment: await readJson(valueAfter("--environment-json")),
    mergeBaseSha: valueAfter("--merge-base-sha"),
    workflow: workflowContext(),
  };
}

async function main() {
  const mode = process.argv[2];
  const input = await commonCliInput();
  const outDir = valueAfter("--out-dir");
  if (!outDir) throw new Error("--out-dir is required.");
  await mkdir(outDir, { recursive: true });
  if (mode === "produce") {
    const result = createV2029IndependentReviewAuthority(input);
    await writeFile(join(outDir, "trusted-review-attestation.json"), `${JSON.stringify(result.attestation, null, 2)}\n`);
    await writeFile(join(outDir, "trusted-review-api-metadata.json"), `${JSON.stringify(result.apiMetadata, null, 2)}\n`);
    await writeFile(join(outDir, "independent-review.md"), result.independentReview);
    process.stdout.write(`reviewed_sha=${result.attestation.reviewed_implementation_sha}\nartifact_name=${result.attestation.artifact_name}\n`);
    return;
  }
  if (mode === "verify") {
    const apiMetadata = await readJson(valueAfter("--api-metadata"));
    const result = verifyV2029IndependentReviewAuthority({
      ...input,
      workflow: {
        path: apiMetadata.workflow?.path,
        ref: apiMetadata.workflow?.ref,
        sha: apiMetadata.workflow?.sha,
        blobOid: apiMetadata.workflow?.blob_oid,
        contentSha256: apiMetadata.workflow?.content_sha256,
        runId: apiMetadata.workflow?.run_id,
        runAttempt: apiMetadata.workflow?.run_attempt,
        eventName: apiMetadata.workflow?.event_name,
      },
      attestation: await readJson(valueAfter("--attestation")),
      apiMetadata,
      workflowRun: await readJson(valueAfter("--workflow-run-json")),
      artifact: await readJson(valueAfter("--artifact-json")),
      trustedWorkflow: {
        default_branch: valueAfter("--trusted-default-branch"),
        ref: valueAfter("--trusted-workflow-ref"),
        commit_sha: valueAfter("--trusted-workflow-sha"),
        path: PRODUCER_WORKFLOW,
        blob_oid: valueAfter("--trusted-workflow-blob-oid"),
        content_sha256: valueAfter("--trusted-workflow-content-sha256"),
      },
    });
    await writeFile(join(outDir, "trusted-review-metadata.json"), `${JSON.stringify(result, null, 2)}\n`);
    return;
  }
  throw new Error("Mode must be produce or verify.");
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    console.error(error instanceof Error ? error.message : String(error));
    process.exitCode = 1;
  });
}
