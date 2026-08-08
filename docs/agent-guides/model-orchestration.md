# Cost-Aware Agent Routing

The machine-readable authority is
`tools/repo-layout/config/agent-routing.v1.json`. Do not duplicate its model,
effort, risk, or call-limit tables in prompts or other guides.

Run:

```text
pnpm repo:context --intent "<task>" --mode plan|implement|review \
  [--spec V2-NNN] [--path <likely-path>]
```

The `agent-context.v2` result selects the lane, capsule requirement, exact
agent profiles and efforts, conditional skills, focused checks, and maximum
calls. Do not maintain a second routing table in prompts or guides.

High-risk work includes auth, authorization, RLS, tenant isolation, migrations,
payments, money, PII, destructive operations, atomic transactions, and release
safety. No workflow automatically uses `max` or `ultra`.

Luna is read-only. It cannot edit product code, select architecture, issue the
final review verdict, approve work, or spawn children. Give it exact paths,
one bounded question, an output shape, and a done condition.

## Agent Envelope

A normal task permits one Terra implementation, one Terra review, and at most
one Luna evidence call. A high-risk task substitutes one Sol review and may
receive one narrow P0/P1 rereview. Broad rereviews, speculative parallel
reviewers, and repeated Terra retries are outside the envelope.

Reviewers inspect the final meaningful diff. Findings require code proof or a
focused reproduction. Repair confirmed P0-P2 findings in one batch; narrowly
rereview P0/P1, directly confirm P2, and leave P3 nonblocking.

Repository concurrency is capped at two spawned threads. Split oversized work
instead of increasing effort. When the envelope is insufficient, stop and ask
for authority before another model call.

After one failed Terra attempt, rerun `repo:context` in `plan` mode with that
failure in the intent. It emits the single Sol-high adjudication route; do not
start another Terra retry loop.

## Promotion

Promotion from advisory to blocking is a configuration-only change. It requires
the context evaluation thresholds, the capped replay manifest at
`tools/repo-layout/fixtures/agent-model-replay.v1.json`, at least 25
advisory tasks, no material routing failure, and measured usage within the
recorded allowance targets. Use `/status` or the Codex usage dashboard for
weekly allowance measurements; repository tools cannot read that live value.

Record advisory calls with `agent-routing-evidence.schema.json`, starting from
the adjacent example. Validate the completed record with
`pnpm repo:routing-evidence:validate <evidence.json>`.
